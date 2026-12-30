// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"

	"github.com/felinovich/openaz-manager/internal/azure"
	"github.com/felinovich/openaz-manager/internal/deploy"
	"github.com/felinovich/openaz-manager/internal/files"
	"github.com/felinovich/openaz-manager/internal/jobs"
	"github.com/felinovich/openaz-manager/internal/models"
	"github.com/felinovich/openaz-manager/internal/store"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App contiene únicamente la API tipada que enlaza Wails con Go. No expone un
// intérprete de comandos ni recibe órdenes construidas por la interfaz.
type App struct {
	mu            sync.RWMutex
	ctx           context.Context
	cliente       *azure.Cliente
	kudu          *azure.Kudu
	adaptadores   map[string]azure.Adaptador
	trabajos      *jobs.Motor
	almacen       *store.Store
	raizLocal     string
	proyectoLocal string
	almacenError  error
}

type Opciones struct {
	Runner    *azure.Runner
	Store     *store.Store
	RaizLocal string
}

func New(opciones ...Opciones) *App {
	var opts Opciones
	if len(opciones) > 0 {
		opts = opciones[0]
	}
	var adaptadores map[string]azure.Adaptador
	var cliente *azure.Cliente
	if opts.Runner != nil {
		cliente = azure.NuevoCliente(opts.Runner)
		adaptadores = azure.NuevosAdaptadores(opts.Runner)
	} else {
		ejecutable, err := azure.DetectarAz()
		if err == nil {
			runner := azure.NuevoRunner(ejecutable)
			cliente = azure.NuevoCliente(runner)
			adaptadores = azure.NuevosAdaptadores(runner)
		} else {
			adaptadores = map[string]azure.Adaptador{}
		}
	}
	a := &App{
		cliente: cliente, adaptadores: adaptadores, almacen: opts.Store,
	}
	if opts.RaizLocal != "" {
		raiz, err := filepath.Abs(opts.RaizLocal)
		if err == nil {
			if canonica, symlinkErr := filepath.EvalSymlinks(raiz); symlinkErr == nil {
				a.raizLocal = canonica
				a.proyectoLocal = canonica
			}
		}
	}
	if cliente != nil {
		a.kudu = azure.NuevoKudu(cliente.Runner)
	}
	a.trabajos = jobs.Nuevo(adaptadores, opts.Store)
	return a
}

func (a *App) Startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()
	a.trabajos.SetHandler(func(evento models.EventoTrabajo) {
		a.emitirEvento(evento)
	})
	if a.almacen != nil {
		if err := a.almacen.Rotar(ctx, 200, 5000); err != nil {
			a.registrarErrorAlmacen(err)
		}
		trabajos, err := a.almacen.Trabajos(context.Background(), 100)
		if err == nil {
			a.trabajos.Restaurar(trabajos)
		} else {
			a.registrarErrorAlmacen(err)
		}
	}
}

func (a *App) Cerrar() error {
	if a.almacen != nil {
		return a.almacen.Close()
	}
	return nil
}

func (a *App) AlmacenDisponible() bool {
	return a.almacen != nil
}

func (a *App) registrarErrorAlmacen(err error) {
	if err == nil {
		return
	}
	a.mu.Lock()
	a.almacenError = err
	a.mu.Unlock()
}

func (a *App) rotarAlmacen() error {
	if a.almacen == nil {
		return a.errorAlmacen()
	}
	if err := a.almacen.Rotar(a.contexto(), 200, 5000); err != nil {
		a.registrarErrorAlmacen(err)
		return models.NuevoError(
			"almacen_rotacion",
			"La rotación local de SQLite no terminó; revisa el almacenamiento antes de continuar.",
			err,
			true,
		)
	}
	a.mu.Lock()
	a.almacenError = nil
	a.mu.Unlock()
	return nil
}

func (a *App) RotarAlmacen() error {
	return a.rotarAlmacen()
}

func (a *App) AdvertenciaAlmacen() *models.Problema {
	a.mu.RLock()
	err := a.almacenError
	a.mu.RUnlock()
	if err == nil {
		return nil
	}
	p := models.NuevoError(
		"almacen_degradado",
		"El almacenamiento local presentó un fallo; el historial puede estar incompleto.",
		err,
		true,
	).Problema
	return &p
}

func (a *App) errorAlmacen() error {
	return models.NuevoError(
		"almacen_no_disponible",
		"El almacén local SQLite no está disponible; la aplicación sigue en estado degradado y bloquea las operaciones que requieren persistencia.",
		nil,
		false,
	)
}

func (a *App) ElegirCarpetaProyecto() (string, error) {
	ruta, err := runtime.OpenDirectoryDialog(a.contexto(), runtime.OpenDialogOptions{
		Title:                "Seleccionar carpeta del proyecto",
		DefaultDirectory:     "",
		ShowHiddenFiles:      false,
		CanCreateDirectories: false,
	})
	if err != nil || ruta == "" {
		return ruta, err
	}
	canonica, err := filepath.EvalSymlinks(ruta)
	if err != nil {
		return "", models.NuevoError("raiz_local", "La carpeta seleccionada no es accesible.", err, false)
	}
	a.mu.Lock()
	a.raizLocal = canonica
	a.proyectoLocal = canonica
	a.mu.Unlock()
	return canonica, nil
}

func (a *App) DiagnosticarAzure() models.DiagnosticoAzure {
	if a.cliente == nil {
		p := models.NuevoError(
			"az_no_encontrado",
			"No se encontró Azure CLI. Instálalo desde la guía oficial y reintenta.",
			nil,
			false,
		).Problema
		return models.DiagnosticoAzure{Problema: &p}
	}
	return a.cliente.Diagnostico(a.contexto())
}

// DetectEnvironment mantiene el contrato directo esperado por el cliente TS.
func (a *App) DetectEnvironment() models.DiagnosticoAzure {
	return a.DiagnosticarAzure()
}

func (a *App) ListarCuentas() ([]models.Cuenta, error) {
	if a.cliente == nil {
		return nil, a.errorCliente()
	}
	return a.cliente.Cuentas(a.contexto())
}

func (a *App) IniciarSesion(codigoDispositivo bool) (models.DiagnosticoAzure, error) {
	if a.cliente == nil {
		return models.DiagnosticoAzure{}, a.errorCliente()
	}
	args := []string{"login", "--output", "json", "--only-show-errors"}
	if codigoDispositivo {
		args = []string{"login", "--use-device-code", "--output", "json", "--only-show-errors"}
	}
	var salida []any
	res, err := a.cliente.Runner.EjecutarStream(a.contexto(), args, func(linea string, esError bool) {
		if !esError || linea == "" {
			return
		}
		ctx := a.contexto()
		if ctx != context.Background() {
			runtime.EventsEmit(ctx, "auth:update", models.Depurar(linea))
		}
	})
	if err != nil {
		return models.DiagnosticoAzure{}, err
	}
	if err := json.Unmarshal(res.Stdout, &salida); err != nil {
		return models.DiagnosticoAzure{}, models.NuevoError(
			"az_json_invalido", "Azure CLI devolvió una respuesta de inicio de sesión no válida.", err, false)
	}
	return a.cliente.Diagnostico(a.contexto()), nil
}

func (a *App) CerrarSesion(usuario string) error {
	if strings.TrimSpace(usuario) == "" {
		return models.NuevoError(
			"cuenta_requerida", "Selecciona la cuenta que quieres cerrar en Azure CLI.", nil, false)
	}
	if a.cliente == nil {
		return a.errorCliente()
	}
	_, err := a.cliente.Runner.Ejecutar(a.contexto(), []string{
		"logout", "--username", usuario, "--only-show-errors",
	})
	return err
}

func (a *App) HostExternoRecurso(contexto models.ContextoAzure) (string, error) {
	if a.cliente == nil {
		return "", a.errorCliente()
	}
	familia, err := azure.ClasificarContexto(contexto)
	if err != nil {
		return "", err
	}
	if familia != "appservice" && familia != "functions" {
		return "", models.NuevoError(
			"host_recurso_no_disponible",
			"Este tipo de recurso no expone un host verificado para navegación externa.",
			nil,
			false,
		)
	}
	raw, err := a.cliente.URLApp(a.contexto(), contexto)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" {
		return "", models.NuevoError(
			"url_recurso_invalida",
			"Azure no devolvió una dirección HTTPS verificable para el recurso.",
			nil,
			false,
		)
	}
	return strings.ToLower(u.Hostname()), nil
}

func (a *App) AbrirURLExterna(rawURL string) error {
	ctx := a.contexto()
	if ctx == context.Background() {
		return models.NuevoError(
			"entorno_escritorio_no_iniciado",
			"La ventana de Wails todavía no está disponible para abrir el enlace.",
			nil,
			false,
		)
	}
	runtime.BrowserOpenURL(ctx, rawURL)
	return nil
}

func (a *App) ListarSuscripciones(req models.PaginaRequest) (models.Pagina[models.Suscripcion], error) {
	if a.cliente == nil {
		return models.Pagina[models.Suscripcion]{}, a.errorCliente()
	}
	return a.cliente.Suscripciones(a.contexto(), req)
}

func (a *App) OpcionesAzure() (models.UIAzureOptions, error) {
	if a.cliente == nil {
		return models.UIAzureOptions{}, a.errorCliente()
	}
	cuentas, err := a.cliente.Cuentas(a.contexto())
	if err != nil {
		return models.UIAzureOptions{}, err
	}
	suscripciones, err := a.todasSuscripciones()
	if err != nil {
		return models.UIAzureOptions{}, err
	}
	opciones := models.UIAzureOptions{
		Accounts: cuentas, Subscriptions: suscripciones,
	}
	seleccion, cuenta, err := a.seleccionActual(suscripciones, cuentas)
	if err != nil {
		codigo := models.ComoProblema(err).Codigo
		if codigo != "suscripcion_guardada_no_disponible" &&
			codigo != "suscripciones_no_disponibles" &&
			codigo != "cuenta_no_disponible" {
			return models.UIAzureOptions{}, err
		}
		// La lista sigue siendo útil para corregir una preferencia caducada:
		// el contexto activo solo queda vacío hasta que el usuario seleccione.
		return opciones, nil
	}
	opciones.SelectedSubscriptionID = seleccion.ID
	opciones.SelectedTenant = seleccion.TenantID
	opciones.SelectedAccount = cuenta.Nombre
	return opciones, nil
}

func (a *App) SeleccionarSuscripcion(id string) (models.Suscripcion, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.Suscripcion{}, models.NuevoError(
			"suscripcion_requerida", "Selecciona una suscripción disponible.", nil, false)
	}
	if a.cliente == nil {
		return models.Suscripcion{}, a.errorCliente()
	}
	confirmada, err := a.cliente.ValidarSuscripcion(a.contexto(), id)
	if err != nil {
		return models.Suscripcion{}, err
	}
	if a.almacen == nil {
		return models.Suscripcion{}, a.errorAlmacen()
	}
	if err := a.almacen.GuardarPreferencia(
		a.contexto(), "azure.subscription.id", confirmada.ID,
	); err != nil {
		return models.Suscripcion{}, err
	}
	if err := a.rotarAlmacen(); err != nil {
		return models.Suscripcion{}, err
	}
	return confirmada, nil
}

func (a *App) SuscripcionSeleccionada() (models.Suscripcion, models.Cuenta, error) {
	if a.cliente == nil {
		return models.Suscripcion{}, models.Cuenta{}, a.errorCliente()
	}
	cuentas, err := a.cliente.Cuentas(a.contexto())
	if err != nil {
		return models.Suscripcion{}, models.Cuenta{}, err
	}
	preferencia, err := a.preferenciaSuscripcion()
	if err != nil {
		return models.Suscripcion{}, models.Cuenta{}, err
	}
	var suscripcion models.Suscripcion
	if preferencia != "" {
		suscripcion, err = a.cliente.ValidarSuscripcion(a.contexto(), preferencia)
		if err != nil {
			return models.Suscripcion{}, models.Cuenta{}, models.NuevoError(
				"suscripcion_guardada_no_disponible",
				"La suscripción guardada ya no está disponible. Selecciónala de nuevo en Preferencias.",
				err,
				false,
			)
		}
	} else {
		for token := ""; ; {
			pagina, paginaErr := a.cliente.Suscripciones(a.contexto(), models.PaginaRequest{
				Limite: 100, Continuacion: token,
			})
			if paginaErr != nil {
				return models.Suscripcion{}, models.Cuenta{}, paginaErr
			}
			for _, candidata := range pagina.Elementos {
				if candidata.Predeterminada {
					suscripcion = candidata
					break
				}
			}
			if suscripcion.ID != "" || pagina.Continuacion == "" {
				break
			}
			token = pagina.Continuacion
		}
		if suscripcion.ID == "" {
			return models.Suscripcion{}, models.Cuenta{}, models.NuevoError(
				"suscripcion_predeterminada_no_disponible",
				"Azure CLI no indicó una suscripción predeterminada. Selecciona una suscripción en Preferencias.",
				nil,
				false,
			)
		}
	}
	return a.cuentaDeSuscripcion(suscripcion, cuentas)
}

func (a *App) seleccionActual(
	suscripciones []models.Suscripcion,
	cuentas []models.Cuenta,
) (models.Suscripcion, models.Cuenta, error) {
	preferencia := ""
	valor, err := a.preferenciaSuscripcion()
	if err != nil {
		return models.Suscripcion{}, models.Cuenta{}, err
	}
	preferencia = valor
	var seleccion *models.Suscripcion
	for i := range suscripciones {
		if preferencia != "" && strings.EqualFold(suscripciones[i].ID, preferencia) {
			seleccion = &suscripciones[i]
			break
		}
	}
	if seleccion == nil && preferencia != "" {
		return models.Suscripcion{}, models.Cuenta{}, models.NuevoError(
			"suscripcion_guardada_no_disponible",
			"La suscripción guardada ya no está disponible. Selecciónala de nuevo en Preferencias.",
			nil,
			false,
		)
	}
	if seleccion == nil {
		for i := range suscripciones {
			if suscripciones[i].Predeterminada {
				seleccion = &suscripciones[i]
				break
			}
		}
	}
	if seleccion == nil {
		return models.Suscripcion{}, models.Cuenta{}, models.NuevoError(
			"suscripciones_no_disponibles",
			"No hay suscripciones disponibles para la sesión actual.",
			nil,
			false,
		)
	}
	return a.cuentaDeSuscripcion(*seleccion, cuentas)
}

func (a *App) preferenciaSuscripcion() (string, error) {
	if a.almacen == nil {
		return "", nil
	}
	return a.almacen.ObtenerPreferencia(a.contexto(), "azure.subscription.id")
}

func (a *App) cuentaDeSuscripcion(
	seleccion models.Suscripcion,
	cuentas []models.Cuenta,
) (models.Suscripcion, models.Cuenta, error) {
	for i := range cuentas {
		if strings.EqualFold(cuentas[i].ID, seleccion.CuentaID) {
			return seleccion, cuentas[i], nil
		}
	}
	for i := range cuentas {
		if strings.EqualFold(cuentas[i].TenantID, seleccion.TenantID) {
			return seleccion, cuentas[i], nil
		}
	}
	return models.Suscripcion{}, models.Cuenta{}, models.NuevoError(
		"cuenta_no_disponible",
		"No se pudo asociar la suscripción seleccionada con una identidad de Azure CLI.",
		nil,
		false,
	)
}

func (a *App) todasSuscripciones() ([]models.Suscripcion, error) {
	resultado := []models.Suscripcion{}
	for token := ""; ; {
		pagina, err := a.cliente.Suscripciones(a.contexto(), models.PaginaRequest{
			Limite: 100, Continuacion: token,
		})
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, pagina.Elementos...)
		if pagina.Continuacion == "" {
			return resultado, nil
		}
		token = pagina.Continuacion
	}
}

func (a *App) ListarGrupos(req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	if a.cliente == nil {
		return models.Pagina[models.Recurso]{}, a.errorCliente()
	}
	return a.cliente.Grupos(a.contexto(), req)
}

func (a *App) ListarRecursos(req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	if a.cliente == nil {
		return models.Pagina[models.Recurso]{}, a.errorCliente()
	}
	return a.cliente.Recursos(a.contexto(), req)
}

// ListResources es el enlace estable de inventario para el frontend.
func (a *App) ListResources(req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	return a.ListarRecursos(req)
}

func (a *App) ObtenerRecurso(contexto models.ContextoAzure) (models.Recurso, error) {
	if a.cliente == nil {
		return models.Recurso{}, a.errorCliente()
	}
	return a.cliente.Recurso(a.contexto(), contexto)
}

func (a *App) Capacidades(tipo string) []models.Capacidad {
	familia := tipo
	if familia == "" {
		familia = "desconocido"
	} else if strings.Contains(tipo, ".") {
		familia = models.IDFamilia(tipo)
	}
	adaptador := a.adaptadores[familia]
	if adaptador == nil {
		return []models.Capacidad{
			{
				Accion: "view-summary", Nombre: "Ver resumen", Disponible: true,
				Razon: "Vista ARM de solo lectura.",
			},
			{
				Accion: "view-costs", Nombre: "Ver costos", Disponible: true,
				Razon: "La consulta de costos se limita a la suscripción o al grupo.",
			},
		}
	}
	return adaptador.Capacidades()
}

func (a *App) PrepararOperacion(req models.OperacionRequest) (models.OperacionPlan, error) {
	return a.trabajos.Preparar(req)
}

func (a *App) IniciarOperacion(req models.IniciarOperacionRequest) (models.TrabajoSnapshot, error) {
	return a.trabajos.Iniciar(a.contexto(), req)
}

func (a *App) RunOperation(req models.IniciarOperacionRequest) (models.TrabajoSnapshot, error) {
	return a.IniciarOperacion(req)
}

func (a *App) ObtenerTrabajo(id string) (models.TrabajoSnapshot, error) {
	return a.trabajos.Snapshot(id)
}

func (a *App) GetOperation(id string) (models.TrabajoSnapshot, error) {
	return a.ObtenerTrabajo(id)
}

func (a *App) ListarTrabajos() []models.TrabajoSnapshot {
	return a.trabajos.Snapshots()
}

func (a *App) TieneTrabajosActivos() bool {
	return a.trabajos.TieneTrabajosActivos()
}

func (a *App) SolicitarCancelacion(id string) (models.TrabajoSnapshot, error) {
	return a.trabajos.Cancelar(id)
}

func (a *App) ListarArchivos(req models.ListarArchivosRequest) ([]models.EntradaArchivo, error) {
	raiz, rutaRelativa, err := a.rutaLocalAutorizada(req.Raiz, req.RutaRelativa)
	if err != nil {
		return nil, err
	}
	req.Raiz = raiz
	req.RutaRelativa = rutaRelativa
	return files.Listar(req)
}

func (a *App) ListarArchivosRemotos(ctx models.UIResourceContext, ruta string) ([]models.EntradaArchivo, error) {
	contexto, familia, err := a.ResolverContextoOperacion(ctx.Azure(), true)
	if err != nil {
		return nil, err
	}
	if familia != "appservice" && familia != "functions" {
		return nil, models.NuevoError(
			"kudu_no_admitido",
			"El explorador Kudu solo está disponible para App Service y Functions.",
			nil,
			false,
		)
	}
	if a.kudu == nil {
		return nil, a.errorCliente()
	}
	entradas, err := a.kudu.Listar(a.contexto(), contexto, ruta)
	if err != nil {
		return nil, err
	}
	resultado := make([]models.EntradaArchivo, 0, len(entradas))
	for _, entrada := range entradas {
		resultado = append(resultado, models.EntradaArchivo{
			Nombre: entrada.Nombre, RutaRelativa: entrada.Ruta,
			EsDirectorio: entrada.EsDirectorio, Tamano: entrada.Tamano,
			ModificadoUTC: entrada.ModificadoUTC, ETag: entrada.ETag,
		})
	}
	return resultado, nil
}

func (a *App) IniciarTransferencia(req models.TransferenciaRequest) (models.TrabajoSnapshot, error) {
	if err := req.Contexto.Validar(); err != nil {
		return models.TrabajoSnapshot{}, err
	}
	contexto, _, err := a.ResolverContextoOperacion(req.Contexto, true)
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	req.Contexto = contexto
	if a.kudu == nil {
		return models.TrabajoSnapshot{}, a.errorCliente()
	}
	if !req.Confirmado {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"transferencia_confirmacion",
			"Confirma la transferencia antes de iniciar el acceso al sistema de archivos.",
			nil,
			false,
		)
	}
	if requiereConfirmacionReforzada(req.Contexto.Entorno) {
		frase := "TRANSFERIR " + ultimoSegmento(req.Contexto.RecursoID)
		if req.FraseConfirmacion != frase {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"produccion_confirmacion",
				"Escribe «"+frase+"» para transferir archivos en Producción.",
				nil,
				false,
			)
		}
	}
	switch req.Direccion {
	case "subida":
		raiz, rel, err := a.rutaLocalAutorizada(req.Origen, "")
		if err != nil {
			return models.TrabajoSnapshot{}, err
		}
		local, err := files.RutaCanonica(raiz, rel)
		if err != nil {
			return models.TrabajoSnapshot{}, err
		}
		info, err := os.Stat(local)
		if err != nil || !info.Mode().IsRegular() {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"archivo_local_invalido", "Selecciona un archivo local regular.", err, false)
		}
		remoto := req.Destino
		entradas, err := a.kudu.Listar(a.contexto(), req.Contexto, path.Dir(remoto))
		if err != nil {
			return models.TrabajoSnapshot{}, err
		}
		existente := false
		for _, entrada := range entradas {
			if entrada.Nombre != path.Base(remoto) && !strings.EqualFold(entrada.Ruta, remoto) {
				continue
			}
			existente = true
			if req.VersionBase == "" {
				return models.TrabajoSnapshot{}, models.NuevoError(
					"colision_remota",
					"El destino remoto ya existe. Vuelve a leerlo y confirma una versión base antes de sobrescribir.",
					nil,
					false,
				)
			}
			if strings.TrimSpace(entrada.ETag) == "" ||
				!strings.EqualFold(strings.Trim(entrada.ETag, "\""), strings.Trim(req.VersionBase, "\"")) {
				return models.TrabajoSnapshot{}, models.NuevoError(
					"archivo_modificado",
					"El archivo remoto cambió desde la última lectura. Actualiza el listado antes de sobrescribir.",
					nil,
					true,
				)
			}
		}
		if !existente && req.VersionBase != "" {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"archivo_modificado",
				"El archivo de versión base ya no existe. Actualiza el listado antes de sobrescribir.",
				nil,
				true,
			)
		}
		return a.trabajos.IniciarTarea(a.contexto(), "upload", req.Contexto, func(
			ctx context.Context,
			actualizar func(jobs.ActualizacionTrabajo),
		) error {
			archivo, err := os.Open(local)
			if err != nil {
				return err
			}
			defer archivo.Close()
			lector := &progresoLector{
				Reader: archivo, total: info.Size(),
				actualizar: func(bytes, total int64) {
					porcentaje := float64(100)
					if total > 0 {
						porcentaje = float64(bytes) * 100 / float64(total)
					}
					actualizar(jobs.ActualizacionTrabajo{
						Hito: "transferencia", Mensaje: "Subiendo " + info.Name(),
						Porcentaje: &porcentaje, Bytes: bytes, TotalBytes: total,
					})
				},
			}
			etag, err := a.kudu.Escribir(ctx, req.Contexto, remoto, lector, info.Size(), req.VersionBase)
			if err != nil {
				return err
			}
			actualizar(jobs.ActualizacionTrabajo{
				Hito: "verificacion", Mensaje: "Subida verificada. ETag remoto: " + etag,
				Porcentaje: nil, Bytes: info.Size(), TotalBytes: info.Size(),
			})
			return nil
		})
	case "descarga":
		raiz, rel, err := a.rutaLocalAutorizada(req.Destino, "")
		if err != nil {
			return models.TrabajoSnapshot{}, err
		}
		local, err := files.RutaCanonica(raiz, rel)
		if err != nil {
			return models.TrabajoSnapshot{}, err
		}
		if _, err := os.Stat(local); err == nil {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"archivo_destino_existe",
				"El archivo local ya existe. Cambia el destino para evitar una sobrescritura inesperada.",
				nil,
				false,
			)
		}
		return a.trabajos.IniciarTarea(a.contexto(), "download", req.Contexto, func(
			ctx context.Context,
			actualizar func(jobs.ActualizacionTrabajo),
		) error {
			if err := os.MkdirAll(filepath.Dir(local), 0700); err != nil {
				return err
			}
			sufijoParcial, err := idAleatorio("parcial")
			if err != nil {
				return err
			}
			parcial := filepath.Join(
				filepath.Dir(local),
				"."+filepath.Base(local)+"."+sufijoParcial+".openaz-partial",
			)
			archivo, err := os.OpenFile(parcial, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			limpiar := true
			defer func() {
				_ = archivo.Close()
				if limpiar {
					_ = os.Remove(parcial)
				}
			}()
			bytes, _, err := a.kudu.Descargar(ctx, req.Contexto, req.Origen, archivo, 1<<30, func(bytes, total int64) {
				var porcentaje *float64
				if total > 0 {
					valor := float64(bytes) * 100 / float64(total)
					porcentaje = &valor
				}
				actualizar(jobs.ActualizacionTrabajo{
					Hito: "transferencia", Mensaje: "Descargando " + path.Base(req.Origen),
					Porcentaje: porcentaje, Bytes: bytes, TotalBytes: total,
				})
			})
			if err != nil {
				return err
			}
			if err := archivo.Close(); err != nil {
				return err
			}
			if err := reclamarDescarga(parcial, local); err != nil {
				return err
			}
			limpiar = false
			actualizar(jobs.ActualizacionTrabajo{
				Hito: "verificacion", Mensaje: "Descarga finalizada en la raíz local autorizada.",
				Porcentaje: nil, Bytes: bytes, TotalBytes: bytes,
			})
			return nil
		})
	default:
		return models.TrabajoSnapshot{}, models.NuevoError(
			"transferencia_direccion", "La dirección de transferencia no está admitida.", nil, false)
	}
}

type progresoLector struct {
	io.Reader
	leidos     int64
	total      int64
	actualizar func(int64, int64)
}

func reclamarDescarga(parcial, final string) error {
	if err := os.Link(parcial, final); err != nil {
		_ = os.Remove(parcial)
		if os.IsExist(err) {
			return models.NuevoError(
				"archivo_destino_existe",
				"El archivo local apareció durante la descarga. No se reemplazó el destino.",
				nil,
				false,
			)
		}
		return err
	}
	return os.Remove(parcial)
}

func (p *progresoLector) Read(datos []byte) (int, error) {
	n, err := p.Reader.Read(datos)
	p.leidos += int64(n)
	if n > 0 && p.actualizar != nil {
		p.actualizar(p.leidos, p.total)
	}
	return n, err
}

func (a *App) rutaLocalAutorizada(solicitada, relativa string) (string, string, error) {
	a.mu.RLock()
	raiz := a.raizLocal
	a.mu.RUnlock()
	if raiz == "" {
		return "", "", models.NuevoError(
			"raiz_local_requerida",
			"Selecciona una carpeta local mediante el diálogo seguro antes de explorarla.",
			nil,
			false,
		)
	}
	relativa = strings.TrimSpace(relativa)
	if strings.TrimSpace(solicitada) != "" {
		abs, err := filepath.Abs(solicitada)
		if err != nil {
			return "", "", err
		}
		rel, err := filepath.Rel(raiz, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return "", "", models.NuevoError("ruta_fuera_raiz", "La carpeta solicitada no pertenece a la raíz autorizada.", nil, false)
		}
		relativa = rel
	} else if relativa == "" {
		relativa = "."
	}
	return raiz, relativa, nil
}

func (a *App) proyectoAutorizado(solicitada string) (string, error) {
	a.mu.RLock()
	raiz := a.raizLocal
	autorizado := a.proyectoLocal
	a.mu.RUnlock()
	if raiz == "" || autorizado == "" {
		return "", models.NuevoError(
			"proyecto_no_autorizado",
			"Selecciona la carpeta del proyecto con el diálogo seguro antes de compilar o publicar.",
			nil,
			false,
		)
	}
	abs, err := filepath.Abs(solicitada)
	if err != nil {
		return "", err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return "", models.NuevoError("proyecto_inaccesible", "La carpeta autorizada ya no está accesible.", err, false)
	}
	relRaiz, err := filepath.Rel(raiz, abs)
	if err != nil || relRaiz == ".." || strings.HasPrefix(relRaiz, ".."+string(os.PathSeparator)) {
		return "", models.NuevoError(
			"ruta_fuera_raiz",
			"El proyecto no pertenece a la raíz local autorizada.",
			nil,
			false,
		)
	}
	if !mismoPath(abs, autorizado) {
		return "", models.NuevoError(
			"proyecto_no_autorizado",
			"La carpeta fue modificada después del diálogo. Vuelve a seleccionarla en Go.",
			nil,
			false,
		)
	}
	return autorizado, nil
}

func (a *App) ListFiles(req models.ListarArchivosRequest) ([]models.EntradaArchivo, error) {
	return a.ListarArchivos(req)
}

func (a *App) LeerArchivo(req models.LeerArchivoRequest) (models.TextoArchivo, error) {
	return files.LeerTexto(req)
}

func (a *App) ListarConfiguracionApp(contexto models.UIResourceContext) ([]models.UIAppSetting, error) {
	resuelto, familia, err := a.ResolverContextoOperacion(contexto.Azure(), true)
	if err != nil {
		return nil, err
	}
	if familia != "appservice" && familia != "functions" {
		return nil, models.NuevoError(
			"configuracion_no_admitida",
			"Esta familia no admite configuración de App Service.",
			nil,
			false,
		)
	}
	if a.cliente == nil {
		return nil, a.errorCliente()
	}
	return a.cliente.ConfiguracionApp(a.contexto(), resuelto)
}

func (a *App) ActualizarConfiguracionApp(req models.UISettingsUpdate) ([]models.UIAppSetting, error) {
	if a.cliente == nil {
		return nil, a.errorCliente()
	}
	contexto, _, err := a.ResolverContextoOperacion(req.Context.Azure(), true)
	if err != nil {
		return nil, err
	}
	req.Context = contextoUIDesdeAzure(contexto, req.Context.Subscription)
	if requiereConfirmacionReforzada(req.Context.Environment) {
		esperada := "APLICAR " + ultimoSegmento(req.Context.ResourceID)
		if req.ProductionPhrase != esperada {
			return nil, models.NuevoError(
				"produccion_confirmacion",
				"Escribe «"+esperada+"» para confirmar el cambio en Producción.",
				nil,
				false,
			)
		}
	}
	return a.cliente.ActualizarConfiguracionApp(
		a.contexto(), contexto, req.Changes, req.Deleted, req.SlotSettings,
	)
}

func (a *App) InspeccionarProyecto(ruta string) (models.InspeccionProyecto, error) {
	autorizada, err := a.proyectoAutorizado(ruta)
	if err != nil {
		return models.InspeccionProyecto{}, err
	}
	return deploy.Inspeccionar(autorizada)
}

func (a *App) EmpaquetarProyecto(req models.EmpaquetarRequest) (models.Paquete, error) {
	return deploy.Empaquetar(req, nil)
}

func (a *App) RevisarPublicacion(req models.UIPublicationRequest) (models.RevisionBuild, error) {
	if a.almacen == nil {
		return models.RevisionBuild{}, a.errorAlmacen()
	}
	rutaProyecto, err := a.proyectoAutorizado(req.ProjectPath)
	if err != nil {
		return models.RevisionBuild{}, err
	}
	sufijo, err := idAleatorio("revision")
	if err != nil {
		return models.RevisionBuild{}, err
	}
	directorio := filepath.Join(filepath.Dir(a.almacen.Ruta()), "publicaciones", sufijo)
	defer os.RemoveAll(directorio)
	build, err := deploy.PrepararBuildConContexto(a.contexto(), rutaProyecto, req.Language, directorio)
	if err != nil {
		return models.RevisionBuild{}, err
	}
	return build.Revision(), nil
}

func (a *App) IniciarPublicacion(req models.UIPublicationRequest) (models.TrabajoSnapshot, error) {
	contextoPreparado := req.Context.Azure()
	if req.ProfileID != "" {
		if a.almacen == nil {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"perfil_no_disponible",
				"El perfil no está disponible porque no hay un almacén local.",
				nil,
				false,
			)
		}
		guardado, err := a.almacen.ObtenerPerfil(a.contexto(), req.ProfileID)
		if err != nil {
			return models.TrabajoSnapshot{}, err
		}
		if !uiContextoCoincideConPerfil(req.Context, guardado.Contexto) {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"perfil_destino_incoherente",
				"El perfil se consultó para otro destino. Selecciona el recurso guardado en el perfil.",
				nil,
				false,
			)
		}
		if req.Family != "" && !strings.EqualFold(req.Family, guardado.Familia) {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"perfil_familia_incoherente",
				"La familia enviada no coincide con la guardada en el perfil.",
				nil,
				false,
			)
		}
		if req.Slot != guardado.Slot {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"perfil_ranura_incoherente",
				"La ranura enviada no coincide con la guardada en el perfil.",
				nil,
				false,
			)
		}
		contextoPreparado = guardado.Contexto
		req.Family = guardado.Familia
		req.Slot = guardado.Slot
		req.Language = guardado.Tecnologia
		req.Verify = guardado.VerificarSalud
		req.VerificationPath = guardado.RutaSalud
		req.ExpectedResponse = guardado.RespuestaSaludEsperada
		req.Profile = guardado.Nombre
		if guardado.Proyecto != "" && !mismoPath(filepath.Clean(req.ProjectPath), filepath.Clean(guardado.Proyecto)) {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"perfil_proyecto_incoherente",
				"El proyecto seleccionado no coincide con el guardado en el perfil.",
				nil,
				false,
			)
		}
	}
	contexto, familiaReal, err := a.ResolverContextoOperacion(contextoPreparado, true)
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	req.Context = contextoUIDesdeAzure(contexto, req.Context.Subscription)
	familia := familiaReal
	if req.Family != "" && !strings.EqualFold(req.Family, familia) {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"perfil_familia_incoherente",
			"El tipo solicitado no coincide con el recurso resuelto en Azure.",
			nil,
			false,
		)
	}
	if familia != "appservice" && familia != "functions" {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"publicacion_no_admitida",
			"Este destino requiere una estrategia de publicación específica que aún no está disponible.",
			nil,
			false,
		)
	}
	nombreSitio, ranuraContexto := sitioYRanuraARM(contexto.RecursoID)
	if ranuraContexto != "" {
		if req.Slot != "" && !strings.EqualFold(req.Slot, ranuraContexto) {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"ranura_cambiada",
				"La ranura indicada no coincide con el destino ARM preparado.",
				nil,
				false,
			)
		}
		req.Slot = ranuraContexto
	}
	nombreDestino := ultimoSegmento(contexto.RecursoID)
	if nombreSitio != "" {
		nombreDestino = nombreSitio
	}
	if strings.TrimSpace(req.Target) != "" &&
		!strings.EqualFold(req.Target, nombreDestino) &&
		!strings.EqualFold(req.Target, ultimoSegmento(contexto.RecursoID)) {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"destino_cambiado",
			"El nombre de destino no coincide con el recurso preparado.",
			nil,
			false,
		)
	}
	if requiereConfirmacionReforzada(contexto.Entorno) {
		frase := "PUBLICAR " + ultimoSegmento(contexto.RecursoID)
		if req.ProductionPhrase != frase {
			return models.TrabajoSnapshot{}, models.NuevoError(
				"produccion_confirmacion",
				"Escribe «"+frase+"» para confirmar la publicación en Producción.",
				nil,
				false,
			)
		}
	}
	if a.almacen == nil {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"almacen_no_disponible",
			"El almacén local no está disponible para crear un paquete privado.",
			nil,
			false,
		)
	}
	rutaProyecto, err := a.proyectoAutorizado(req.ProjectPath)
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	sufijo, err := idAleatorio("publicacion")
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	directorio := filepath.Join(filepath.Dir(a.almacen.Ruta()), "publicaciones", sufijo)
	if err := os.MkdirAll(directorio, 0700); err != nil {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"publicacion_directorio",
			"No se pudo preparar la carpeta privada de publicación.",
			err,
			false,
		)
	}
	limpiarDirectorio := func() {
		_ = os.RemoveAll(directorio)
	}
	if strings.TrimSpace(req.BuildCommand) != "" {
		// La interfaz no define procesos. Este valor queda solo como contexto
		// del perfil; la estrategia revisable se deriva de los manifiestos.
		_ = req.BuildCommand
	}
	paqueteRuta := filepath.Join(directorio, "publicacion.zip")
	adaptador := a.adaptadores[familia]
	if adaptador == nil {
		limpiarDirectorio()
		return models.TrabajoSnapshot{}, models.NuevoError(
			"adaptador_no_disponible",
			"No hay un adaptador seguro para el destino.",
			nil,
			false,
		)
	}
	build, err := deploy.PrepararBuildConContexto(a.contexto(), rutaProyecto, req.Language, directorio)
	if err != nil {
		limpiarDirectorio()
		return models.TrabajoSnapshot{}, err
	}
	revision := build.Revision()
	if revision.RequiereScript &&
		(!req.BuildReviewed || req.BuildFingerprint == "" || req.BuildFingerprint != revision.Huella) {
		limpiarDirectorio()
		return models.TrabajoSnapshot{}, models.NuevoError(
			"build_revision_requerida",
			"Revisa la estrategia de compilación derivada por Go y confirma el script del proyecto antes de publicarlo.",
			nil,
			false,
		)
	}
	if req.BuildFingerprint != "" && req.BuildFingerprint != revision.Huella {
		limpiarDirectorio()
		return models.TrabajoSnapshot{}, models.NuevoError(
			"build_cambiado",
			"El proyecto o su estrategia de compilación cambió después de la revisión.",
			nil,
			false,
		)
	}
	operacion := models.OperacionRequest{
		Accion:   "deploy",
		Familia:  familia,
		Contexto: contexto,
		Nombre:   nombreDestino,
		Slot:     req.Slot,
	}
	contextoDestino := contexto
	if req.Slot != "" && !strings.Contains(strings.ToLower(contextoDestino.RecursoID), "/slots/") {
		contextoDestino.RecursoID = strings.TrimSuffix(contextoDestino.RecursoID, "/") + "/slots/" + req.Slot
	}
	trabajo, err := a.trabajos.IniciarTarea(a.contexto(), "publish", contexto, func(
		ctx context.Context,
		actualizar func(jobs.ActualizacionTrabajo),
	) error {
		defer limpiarDirectorio()
		actualizar(jobs.ActualizacionTrabajo{
			Hito: "compilacion", Mensaje: "Estrategia de compilación revisada: " + build.Tecnologia,
			Porcentaje: nil, Bytes: 0, TotalBytes: -1,
		})
		if err := deploy.EjecutarBuild(ctx, build, func(linea string) {
			actualizar(jobs.ActualizacionTrabajo{
				Hito: "compilacion", Mensaje: linea, Bytes: -1, TotalBytes: -1,
			})
		}); err != nil {
			return err
		}
		actualizar(jobs.ActualizacionTrabajo{
			Hito: "empaquetado", Mensaje: "Creando paquete ZIP desde la salida verificada.",
			Porcentaje: nil, Bytes: 0, TotalBytes: -1,
		})
		paquete, err := deploy.EmpaquetarConContexto(ctx, models.EmpaquetarRequest{
			Raiz: build.Salida, Salida: paqueteRuta, MaximoBytes: 1 << 30,
		}, func(bytes, total int64, ruta string) {
			var porcentaje *float64
			if total > 0 {
				valor := float64(bytes) * 100 / float64(total)
				porcentaje = &valor
			}
			actualizar(jobs.ActualizacionTrabajo{
				Hito: "empaquetado", Mensaje: "Añadido al paquete: " + ruta,
				Porcentaje: porcentaje, Bytes: bytes, TotalBytes: total,
			})
		})
		if err != nil {
			return err
		}
		actualizar(jobs.ActualizacionTrabajo{
			Hito: "transferencia", Mensaje: fmt.Sprintf("Paquete preparado: %d bytes, SHA-256 %s.", paquete.Bytes, paquete.SHA256),
			Porcentaje: nil, Bytes: 0, TotalBytes: paquete.Bytes,
		})
		operacion.Parametros = map[string]string{}
		if familia == "appservice" {
			operacion.Parametros["src-path"] = paquete.Ruta
			operacion.Parametros["type"] = "zip"
		} else {
			operacion.Parametros["src"] = paquete.Ruta
		}
		_, args, err := adaptador.Preparar(operacion)
		if err != nil {
			return err
		}
		actualizar(jobs.ActualizacionTrabajo{
			Hito: "implementacion", Mensaje: "Enviando el paquete mediante Azure CLI: " + azure.ComandoVisible(args),
			Porcentaje: nil, Bytes: 0, TotalBytes: paquete.Bytes,
		})
		if conSalida, ok := adaptador.(azure.AdaptadorConSalida); ok {
			err = conSalida.EjecutarConSalida(ctx, operacion, func(linea string, esError bool) {
				nivel := ""
				if esError {
					nivel = "stderr: "
				}
				actualizar(jobs.ActualizacionTrabajo{
					Hito: "implementacion", Mensaje: nivel + models.Depurar(linea),
					Porcentaje: nil, Bytes: paquete.Bytes, TotalBytes: paquete.Bytes,
				})
			})
		} else {
			err = adaptador.Ejecutar(ctx, operacion)
		}
		if err != nil {
			return err
		}
		actualizar(jobs.ActualizacionTrabajo{
			Hito: "verificacion", Mensaje: "Azure confirmó la operación; comprobando el destino remoto.",
			Porcentaje: nil, Bytes: paquete.Bytes, TotalBytes: paquete.Bytes,
		})
		recurso, err := a.cliente.Recurso(ctx, contextoDestino)
		if err != nil {
			return err
		}
		if req.Verify {
			origen, err := a.cliente.URLApp(ctx, contextoDestino)
			if err != nil {
				return err
			}
			verificador := deploy.NuevoVerificador(nil)
			verificacion, err := verificador.Verificar(ctx, origen, req.VerificationPath, req.ExpectedResponse)
			if err != nil {
				return err
			}
			if verificacion.Estado != "correcta" {
				detalle := fmt.Sprintf("estado %s, HTTP %d", verificacion.Estado, verificacion.HTTP)
				if verificacion.Problema != nil && verificacion.Problema.Detalle != "" {
					detalle = verificacion.Problema.Detalle
				}
				return models.NuevoError(
					"verificacion_salud",
					"La publicación terminó, pero la verificación HTTP no fue correcta.",
					errors.New(detalle),
					true,
				)
			}
		}
		actualizar(jobs.ActualizacionTrabajo{
			Hito:       "verificacion",
			Mensaje:    "Destino comprobado: " + recurso.ID,
			Porcentaje: nil, Bytes: paquete.Bytes, TotalBytes: paquete.Bytes,
		})
		return nil
	})
	if err != nil {
		limpiarDirectorio()
		return models.TrabajoSnapshot{}, err
	}
	return trabajo, nil
}

// StartPublication prepara e inicia una publicación como un trabajo normal. La
// revisión previa y la confirmación explícita siguen siendo obligatorias.
func (a *App) StartPublication(plan models.OperacionPlan, confirmacion models.IniciarOperacionRequest) (models.TrabajoSnapshot, error) {
	a.trabajos.RegistrarPlan(plan)
	confirmacion.PlanID = plan.ID
	confirmacion.TokenConfirmacion = plan.TokenConfirmacion
	return a.IniciarOperacion(confirmacion)
}

func (a *App) ListLogs(id string) ([]models.EventoTrabajo, error) {
	if a.almacen == nil {
		return nil, a.errorAlmacen()
	}
	return a.almacen.Eventos(a.contexto(), id, 500)
}

type ConsultaMetricas struct {
	Contexto  models.ContextoAzure `json:"contexto"`
	Metricas  []string             `json:"metricas,omitempty"`
	Desde     string               `json:"desde,omitempty"`
	Hasta     string               `json:"hasta,omitempty"`
	Intervalo string               `json:"intervalo,omitempty"`
}

func (a *App) GetMetrics(req ConsultaMetricas) (models.Pagina[models.SerieMetrica], error) {
	adaptador := a.adaptadores["monitor"]
	if adaptador == nil {
		return models.Pagina[models.SerieMetrica]{Elementos: []models.SerieMetrica{}}, nil
	}
	_ = adaptador
	// Las métricas se obtienen con el adaptador dedicado; hasta conectar el
	// frontend, una colección vacía representa ausencia de datos, no ceros.
	return models.Pagina[models.SerieMetrica]{Elementos: []models.SerieMetrica{}, Total: 0}, nil
}

func (a *App) GetCosts(req models.ConsultaCoste) (models.CosteResultado, error) {
	adaptador := a.adaptadores["costos"]
	if adaptador == nil {
		return models.CosteResultado{Filas: []map[string]any{}}, nil
	}
	_ = adaptador
	return models.CosteResultado{Filas: []map[string]any{}}, nil
}

func (a *App) MetricasUI(req models.UIMetricsRequest) (models.UIMetricSeries, error) {
	contexto, familia, err := a.ResolverContextoOperacion(req.Context.Azure(), true)
	if err != nil {
		return models.UIMetricSeries{}, err
	}
	if familia != "appservice" && familia != "functions" {
		return models.UIMetricSeries{}, models.NuevoError(
			"metricas_no_admitidas",
			"Las métricas App Service solo se consultan para App Service y Functions.",
			nil,
			false,
		)
	}
	if a.cliente == nil {
		return models.UIMetricSeries{}, a.errorCliente()
	}
	req.Context = contextoUIDesdeAzure(contexto, req.Context.Subscription)
	return a.cliente.MetricasUI(a.contexto(), req)
}

func (a *App) CostesUI(contexto models.UIResourceContext) (models.UICostSummary, error) {
	if err := a.validarContextoVisible(contexto.Azure()); err != nil {
		return models.UICostSummary{}, err
	}
	if a.cliente == nil {
		return models.UICostSummary{}, a.errorCliente()
	}
	return a.cliente.CostesUI(a.contexto(), contexto)
}

func (a *App) RegistrosUI(contexto models.UIResourceContext) ([]models.UILogEntry, error) {
	resuelto, familia, err := a.ResolverContextoOperacion(contexto.Azure(), true)
	if err != nil {
		return nil, err
	}
	if familia != "appservice" && familia != "functions" {
		return []models.UILogEntry{}, nil
	}
	if a.cliente == nil {
		return nil, a.errorCliente()
	}
	return a.cliente.RegistrosUI(
		a.contexto(),
		contextoUIDesdeAzure(resuelto, contexto.Subscription),
	)
}

func (a *App) ConsultaUI(req models.UIQueryRequest) (models.UIQueryResult, error) {
	if err := a.validarContextoVisible(req.Context.Azure()); err != nil {
		return models.UIQueryResult{}, err
	}
	if a.cliente == nil {
		return models.UIQueryResult{}, a.errorCliente()
	}
	return a.cliente.ConsultaSegura(a.contexto(), req)
}

func (a *App) VerificarSalud(origen, ruta, esperado string) (models.VerificacionSalud, error) {
	verificador := deploy.NuevoVerificador(nil)
	return verificador.Verificar(a.contexto(), origen, ruta, esperado)
}

func (a *App) GuardarPerfil(perfil models.PerfilPublicacion) error {
	if a.almacen == nil {
		return models.NuevoError("almacen_no_disponible", "El almacén local no está disponible.", nil, false)
	}
	contexto, familia, err := a.ResolverContextoOperacion(perfil.Contexto, true)
	if err != nil {
		return err
	}
	if perfil.Familia != "" && !strings.EqualFold(perfil.Familia, familia) {
		return models.NuevoError(
			"perfil_familia_incoherente",
			"La familia guardada no coincide con el recurso real.",
			nil,
			false,
		)
	}
	perfil.Contexto = contexto
	perfil.Familia = familia
	perfil.Entorno = contexto.Entorno
	if perfil.ID == "" {
		id, err := idAleatorio("perfil")
		if err != nil {
			return err
		}
		perfil.ID = id
	}
	if err := a.almacen.GuardarPerfil(a.contexto(), perfil); err != nil {
		return err
	}
	return a.rotarAlmacen()
}

func (a *App) ListarPerfiles(identidadCuenta string) ([]models.PerfilPublicacion, error) {
	if a.almacen == nil {
		return nil, a.errorAlmacen()
	}
	seleccion, cuenta, err := a.SuscripcionSeleccionada()
	if err != nil {
		return nil, err
	}
	identidadReal := cuenta.Nombre + "@" + seleccion.TenantID
	if !strings.EqualFold(strings.TrimSpace(identidadCuenta), identidadReal) {
		return nil, models.NuevoError(
			"contexto_no_visible",
			"Los perfiles solicitados no pertenecen al contexto Azure seleccionado.",
			nil,
			false,
		)
	}
	perfiles, err := a.almacen.ListarPerfiles(a.contexto(), identidadReal)
	if err != nil {
		return nil, err
	}
	resultado := make([]models.PerfilPublicacion, 0, len(perfiles))
	for _, perfil := range perfiles {
		if strings.EqualFold(perfil.Contexto.SuscripcionID, seleccion.ID) {
			resultado = append(resultado, perfil)
		}
	}
	return resultado, nil
}

func (a *App) EliminarPerfil(id, identidadCuenta string) error {
	if a.almacen == nil {
		return models.NuevoError("almacen_no_disponible", "El almacén local no está disponible.", nil, false)
	}
	seleccion, _, err := a.SuscripcionSeleccionada()
	if err != nil {
		return err
	}
	perfil, err := a.almacen.ObtenerPerfil(a.contexto(), id)
	if err != nil {
		return err
	}
	if !strings.EqualFold(perfil.Contexto.SuscripcionID, seleccion.ID) {
		return models.NuevoError(
			"contexto_no_visible",
			"El perfil no pertenece a la suscripción seleccionada.",
			nil,
			false,
		)
	}
	return a.almacen.EliminarPerfil(a.contexto(), id, identidadCuenta)
}

func (a *App) ObtenerPreferencia(clave string) (string, error) {
	if a.almacen == nil {
		return "", a.errorAlmacen()
	}
	return a.almacen.ObtenerPreferencia(a.contexto(), clave)
}

func (a *App) GuardarPreferencia(clave, valor string) error {
	if a.almacen == nil {
		return models.NuevoError("almacen_no_disponible", "El almacén local no está disponible.", nil, false)
	}
	if err := a.almacen.GuardarPreferencia(a.contexto(), clave, valor); err != nil {
		return err
	}
	return a.rotarAlmacen()
}

func (a *App) AlternarFavorito(contexto models.ContextoAzure, activo bool) error {
	if a.almacen == nil {
		return a.errorAlmacen()
	}
	if err := a.validarContextoVisible(contexto); err != nil {
		return err
	}
	return a.almacen.AlternarFavorito(a.contexto(), contexto, activo)
}

func (a *App) ListarFavoritos(contexto models.ContextoAzure) ([]string, error) {
	if a.almacen == nil {
		return nil, a.errorAlmacen()
	}
	if err := a.validarContextoVisible(contexto); err != nil {
		return nil, err
	}
	return a.almacen.Favoritos(
		a.contexto(), contexto.CuentaID+"@"+contexto.TenantID, contexto.SuscripcionID,
	)
}

func (a *App) ListarRecientes(contexto models.ContextoAzure) ([]string, error) {
	if a.almacen == nil {
		return nil, a.errorAlmacen()
	}
	if err := a.validarContextoVisible(contexto); err != nil {
		return nil, err
	}
	return a.almacen.Recientes(
		a.contexto(), contexto.CuentaID+"@"+contexto.TenantID, contexto.SuscripcionID,
	)
}

func (a *App) RegistrarReciente(contexto models.ContextoAzure) error {
	if a.almacen == nil {
		return a.errorAlmacen()
	}
	if err := a.validarContextoVisible(contexto); err != nil {
		return err
	}
	return a.almacen.RegistrarReciente(a.contexto(), contexto)
}

func (a *App) validarContextoVisible(contexto models.ContextoAzure) error {
	seleccion, cuenta, err := a.SuscripcionSeleccionada()
	if err != nil {
		return err
	}
	if contexto.SuscripcionID == "" || !strings.EqualFold(contexto.SuscripcionID, seleccion.ID) {
		return models.NuevoError(
			"contexto_no_visible",
			"El recurso no pertenece a la suscripción seleccionada.",
			nil,
			false,
		)
	}
	if contexto.TenantID != "" && !strings.EqualFold(contexto.TenantID, seleccion.TenantID) {
		return models.NuevoError(
			"directorio_cambiado",
			"El directorio no coincide con la suscripción seleccionada.",
			nil,
			false,
		)
	}
	if contexto.CuentaID != "" && !strings.EqualFold(contexto.CuentaID, cuenta.Nombre) {
		return models.NuevoError(
			"cuenta_cambiada",
			"La cuenta no coincide con la selección vigente.",
			nil,
			false,
		)
	}
	return nil
}

// ResolverContextoOperacion vuelve a obtener identidad, recurso y entorno desde
// Azure. Los valores del navegador solo se usan para detectar incoherencias.
func (a *App) ResolverContextoOperacion(
	contexto models.ContextoAzure,
	requiereRecurso bool,
) (models.ContextoAzure, string, error) {
	if err := contexto.Validar(); err != nil {
		return models.ContextoAzure{}, "", err
	}
	if a.cliente == nil {
		return models.ContextoAzure{}, "", a.errorCliente()
	}
	seleccionada, cuentaSeleccionada, err := a.SuscripcionSeleccionada()
	if err != nil {
		return models.ContextoAzure{}, "", err
	}
	if !strings.EqualFold(contexto.SuscripcionID, seleccionada.ID) {
		return models.ContextoAzure{}, "", models.NuevoError(
			"suscripcion_no_seleccionada",
			"El recurso no pertenece a la suscripción seleccionada. Vuelve a cargar el inventario.",
			nil,
			false,
		)
	}
	if contexto.CuentaID != "" && !strings.EqualFold(contexto.CuentaID, cuentaSeleccionada.Nombre) {
		return models.ContextoAzure{}, "", models.NuevoError(
			"cuenta_cambiada",
			"La cuenta preparada no coincide con la selección vigente.",
			nil,
			false,
		)
	}
	suscripcion := seleccionada
	cuenta := cuentaSeleccionada
	if contexto.CuentaID != "" && !strings.EqualFold(contexto.CuentaID, cuenta.Nombre) {
		return models.ContextoAzure{}, "", models.NuevoError(
			"cuenta_cambiada",
			"La cuenta preparada no coincide con la sesión activa de Azure CLI.",
			nil,
			false,
		)
	}
	if contexto.TenantID != "" && !strings.EqualFold(contexto.TenantID, suscripcion.TenantID) {
		return models.ContextoAzure{}, "", models.NuevoError(
			"directorio_cambiado",
			"El directorio preparado no coincide con la suscripción activa.",
			nil,
			false,
		)
	}
	if err := validarIDContexto(contexto.RecursoID, contexto.SuscripcionID, contexto.Grupo); err != nil {
		return models.ContextoAzure{}, "", err
	}
	resuelto := models.ContextoAzure{
		CuentaID: cuenta.Nombre, TenantID: suscripcion.TenantID,
		SuscripcionID: suscripcion.ID, Grupo: contexto.Grupo, RecursoID: contexto.RecursoID,
		TipoRecurso: contexto.TipoRecurso, KindRecurso: contexto.KindRecurso,
		Entorno: "Sin especificar",
	}
	if !requiereRecurso {
		if strings.EqualFold(resuelto.TipoRecurso, "Microsoft.Web/sites") &&
			strings.TrimSpace(resuelto.KindRecurso) == "" {
			return resuelto, "appservice", nil
		}
		familia, err := azure.ClasificarContexto(resuelto)
		if err != nil {
			return models.ContextoAzure{}, "", err
		}
		return resuelto, familia, nil
	}
	recurso, err := a.cliente.Recurso(a.contexto(), resuelto)
	if err != nil {
		return models.ContextoAzure{}, "", err
	}
	if !strings.EqualFold(recurso.ID, contexto.RecursoID) {
		return models.ContextoAzure{}, "", models.NuevoError(
			"recurso_cambiado",
			"El recurso preparado ya no coincide con el resultado real de Azure.",
			nil,
			false,
		)
	}
	if contexto.Grupo != "" && recurso.Grupo != "" && !strings.EqualFold(contexto.Grupo, recurso.Grupo) {
		return models.ContextoAzure{}, "", models.NuevoError(
			"grupo_cambiado",
			"El grupo del recurso cambió después de la selección.",
			nil,
			false,
		)
	}
	resuelto.Grupo = recurso.Grupo
	resuelto.RecursoID = recurso.ID
	resuelto.TipoRecurso = recurso.Tipo
	resuelto.KindRecurso = recurso.Kind
	resuelto.Entorno = entornoDesdeEtiquetas(recurso.Etiquetas)
	familia, err := azure.ClasificarRecurso(recurso)
	if err != nil {
		return models.ContextoAzure{}, "", err
	}
	return resuelto, familia, nil
}

func validarIDContexto(recursoID, suscripcionID, grupo string) error {
	segmentos := strings.Split(strings.Trim(recursoID, "/"), "/")
	indiceSuscripcion := indiceSegmento(segmentos, "subscriptions")
	if indiceSuscripcion < 0 || indiceSuscripcion+1 >= len(segmentos) ||
		!strings.EqualFold(segmentos[indiceSuscripcion+1], suscripcionID) {
		return models.NuevoError("contexto_id_incoherente", "El recurso no pertenece a la suscripción preparada.", nil, false)
	}
	indiceGrupo := indiceSegmento(segmentos, "resourcegroups")
	if indiceGrupo >= 0 && indiceGrupo+1 < len(segmentos) && grupo != "" &&
		!strings.EqualFold(segmentos[indiceGrupo+1], grupo) {
		return models.NuevoError("contexto_grupo_incoherente", "El recurso no pertenece al grupo preparado.", nil, false)
	}
	return nil
}

func indiceSegmento(segmentos []string, buscado string) int {
	for i, segmento := range segmentos {
		if strings.EqualFold(segmento, buscado) {
			return i
		}
	}
	return -1
}

func entornoDesdeEtiquetas(etiquetas map[string]string) string {
	for clave, valor := range etiquetas {
		switch strings.ToLower(strings.TrimSpace(clave)) {
		case "environment", "entorno", "env":
			normalizado := strings.ToLower(strings.TrimSpace(valor))
			switch normalizado {
			case "prod", "production", "produccion", "producción":
				return "Producción"
			case "dev", "development", "desarrollo":
				return "Desarrollo"
			case "test", "tests", "testing", "pruebas":
				return "Pruebas"
			}
		}
	}
	return "Sin especificar"
}

func uiContextoCoincideConPerfil(contexto models.UIResourceContext, perfil models.ContextoAzure) bool {
	return strings.EqualFold(contexto.Account, perfil.CuentaID) &&
		strings.EqualFold(contexto.Tenant, perfil.TenantID) &&
		strings.EqualFold(contexto.SubscriptionID, perfil.SuscripcionID) &&
		strings.EqualFold(contexto.ResourceGroup, perfil.Grupo) &&
		strings.EqualFold(contexto.ResourceID, perfil.RecursoID)
}

func contextoUIDesdeAzure(contexto models.ContextoAzure, suscripcion string) models.UIResourceContext {
	return models.UIResourceContext{
		Account: contexto.CuentaID, Tenant: contexto.TenantID,
		Subscription: suscripcion, SubscriptionID: contexto.SuscripcionID,
		ResourceGroup: contexto.Grupo, ResourceID: contexto.RecursoID,
		ResourceType: contexto.TipoRecurso, ResourceKind: contexto.KindRecurso,
		Environment: contexto.Entorno,
	}
}

func requiereConfirmacionReforzada(entorno string) bool {
	normalizado := strings.ToLower(strings.TrimSpace(entorno))
	return normalizado == "" ||
		normalizado == "sin especificar" ||
		strings.HasPrefix(normalizado, "prod")
}

func (a *App) contexto() context.Context {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func (a *App) errorCliente() error {
	return models.NuevoError(
		"az_no_disponible",
		"Azure CLI no está disponible. Abre el diagnóstico para instalarlo o configúralo.",
		nil,
		false,
	)
}

func (a *App) emitirEvento(evento models.EventoTrabajo) {
	ctx := a.contexto()
	if ctx == context.Background() {
		return
	}
	runtime.EventsEmit(ctx, evento.Tipo, evento)
}

func idAleatorio(prefijo string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefijo + "_" + hex.EncodeToString(b), nil
}

func ultimoSegmento(valor string) string {
	segmentos := strings.Split(strings.Trim(valor, "/"), "/")
	if len(segmentos) == 0 {
		return valor
	}
	return segmentos[len(segmentos)-1]
}

func sitioYRanuraARM(id string) (string, string) {
	partes := strings.Split(strings.Trim(id, "/"), "/")
	sitio, ranura := "", ""
	for i, parte := range partes {
		switch {
		case strings.EqualFold(parte, "sites") && i+1 < len(partes):
			sitio = partes[i+1]
		case strings.EqualFold(parte, "slots") && i+1 < len(partes):
			ranura = partes[i+1]
		}
	}
	return sitio, ranura
}

func mismoPath(a, b string) bool {
	if goruntime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// RutaDatosPrivados devuelve la ubicación privada, sin crearla ni incluir
// credenciales.
func RutaDatosPrivados() (string, error) {
	ruta, err := store.RutaPredeterminada()
	if err != nil {
		return "", fmt.Errorf("obtener configuración: %w", err)
	}
	return ruta, nil
}

func AsegurarAlmacen() (*store.Store, error) {
	ruta, err := RutaDatosPrivados()
	if err != nil {
		return nil, err
	}
	return store.Abrir(filepath.Clean(ruta))
}

var _ = os.ErrNotExist
var _ = errors.Is

func familiaRecurso(id string) string {
	normalizado := strings.ToLower(id)
	switch {
	case strings.Contains(normalizado, "/microsoft.web/sites") && strings.Contains(normalizado, "/slots/"):
		return "appservice"
	case strings.Contains(normalizado, "/microsoft.web/sites"):
		return models.IDFamilia(id)
	default:
		return models.IDFamilia(id)
	}
}

func puntero(valor float64) *float64 { return &valor }
