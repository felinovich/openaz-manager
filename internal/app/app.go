// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/felinovich/openaz-manager/internal/azure"
	"github.com/felinovich/openaz-manager/internal/demo"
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
	mu          sync.RWMutex
	ctx         context.Context
	cliente     *azure.Cliente
	adaptadores map[string]azure.Adaptador
	trabajos    *jobs.Motor
	almacen     *store.Store
	demo        bool
}

type Opciones struct {
	Runner *azure.Runner
	Store  *store.Store
	Demo   bool
}

func New(opciones ...Opciones) *App {
	var opts Opciones
	if len(opciones) > 0 {
		opts = opciones[0]
	}
	var adaptadores map[string]azure.Adaptador
	var cliente *azure.Cliente
	if opts.Demo {
		fake := &demo.Adaptador{}
		adaptadores = map[string]azure.Adaptador{
			"demo": fake, "grupos": fake, "appservice": fake, "functions": fake,
			"containerapps": fake, "storage": fake, "vm": fake, "network": fake,
			"keyvault": fake, "databases": fake, "monitor": fake, "costos": fake,
		}
	} else if opts.Runner != nil {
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
		cliente: cliente, adaptadores: adaptadores, almacen: opts.Store, demo: opts.Demo,
	}
	a.trabajos = jobs.Nuevo(adaptadores, opts.Store)
	a.trabajos.SetDemo(opts.Demo)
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
		trabajos, _ := a.almacen.Trabajos(context.Background(), 100)
		for _, trabajo := range trabajos {
			if trabajo.Estado == models.TrabajoPendiente || trabajo.Estado == models.TrabajoEjecutando ||
				trabajo.Estado == models.TrabajoCancelacionPedida {
				p := models.NuevoError(
					"estado_reconciliado",
					"El trabajo quedó pendiente al cerrar la aplicación. No se relanzó; comprueba el estado en Azure.",
					nil,
					true,
				).Problema
				trabajo.Estado = models.TrabajoEstadoIncierto
				trabajo.Problema = &p
				_ = a.almacen.GuardarTrabajo(context.Background(), trabajo, trabajo.PlanID)
			}
		}
	}
}

func (a *App) Cerrar() error {
	if a.almacen != nil {
		return a.almacen.Close()
	}
	return nil
}

func (a *App) DiagnosticarAzure() models.DiagnosticoAzure {
	if a.demo {
		return demo.Diagnostico()
	}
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
	if a.demo {
		return demo.Cuentas(), nil
	}
	if a.cliente == nil {
		return nil, a.errorCliente()
	}
	return a.cliente.Cuentas(a.contexto())
}

func (a *App) IniciarSesion(codigoDispositivo bool) (models.DiagnosticoAzure, error) {
	if a.demo {
		return demo.Diagnostico(), nil
	}
	if a.cliente == nil {
		return models.DiagnosticoAzure{}, a.errorCliente()
	}
	args := []string{"login", "--output", "json", "--only-show-errors"}
	if codigoDispositivo {
		args = []string{"login", "--use-device-code", "--output", "json", "--only-show-errors"}
	}
	var salida []any
	if err := a.cliente.Runner.JSON(a.contexto(), args, &salida); err != nil {
		return models.DiagnosticoAzure{}, err
	}
	return a.cliente.Diagnostico(a.contexto()), nil
}

func (a *App) CerrarSesion(usuario string) error {
	if a.demo {
		return nil
	}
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

func (a *App) ListarSuscripciones(req models.PaginaRequest) (models.Pagina[models.Suscripcion], error) {
	if a.demo {
		return models.Pagina[models.Suscripcion]{Elementos: demo.Suscripciones(), Total: 1}, nil
	}
	if a.cliente == nil {
		return models.Pagina[models.Suscripcion]{}, a.errorCliente()
	}
	return a.cliente.Suscripciones(a.contexto(), req)
}

func (a *App) ListarGrupos(req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	if a.demo {
		return demo.Recursos(req), nil
	}
	if a.cliente == nil {
		return models.Pagina[models.Recurso]{}, a.errorCliente()
	}
	return a.cliente.Grupos(a.contexto(), req)
}

func (a *App) ListarRecursos(req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	if a.demo {
		return demo.Recursos(req), nil
	}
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
	if a.demo {
		return demo.Recursos(models.PaginaRequest{}).Elementos[1], nil
	}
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
		return []models.Capacidad{{
			Accion: "ver", Nombre: "Ver en modo de solo lectura", Disponible: true,
			Razon: "No hay adaptador de escritura para este tipo de recurso.",
		}}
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

func (a *App) SolicitarCancelacion(id string) (models.TrabajoSnapshot, error) {
	return a.trabajos.Cancelar(id)
}

func (a *App) ListarArchivos(req models.ListarArchivosRequest) ([]models.EntradaArchivo, error) {
	return files.Listar(req)
}

func (a *App) ListFiles(req models.ListarArchivosRequest) ([]models.EntradaArchivo, error) {
	return a.ListarArchivos(req)
}

func (a *App) LeerArchivo(req models.LeerArchivoRequest) (models.TextoArchivo, error) {
	return files.LeerTexto(req)
}

func (a *App) InspeccionarProyecto(ruta string) (models.InspeccionProyecto, error) {
	return deploy.Inspeccionar(ruta)
}

func (a *App) EmpaquetarProyecto(req models.EmpaquetarRequest) (models.Paquete, error) {
	return deploy.Empaquetar(req, nil)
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
		return []models.EventoTrabajo{}, nil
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
	if a.demo {
		return demo.Metricas(req), nil
	}
	if a.cliente == nil {
		return models.UIMetricSeries{}, a.errorCliente()
	}
	return a.cliente.MetricasUI(a.contexto(), req)
}

func (a *App) CostesUI(contexto models.UIResourceContext) (models.UICostSummary, error) {
	if a.demo {
		return demo.Costes(contexto), nil
	}
	if a.cliente == nil {
		return models.UICostSummary{}, a.errorCliente()
	}
	return a.cliente.CostesUI(a.contexto(), contexto)
}

func (a *App) RegistrosUI(contexto models.UIResourceContext) ([]models.UILogEntry, error) {
	if a.demo {
		return demo.Registros(contexto), nil
	}
	if a.cliente == nil {
		return nil, a.errorCliente()
	}
	return a.cliente.RegistrosUI(a.contexto(), contexto)
}

func (a *App) ConsultaUI(req models.UIQueryRequest) (models.UIQueryResult, error) {
	if a.demo {
		return models.UIQueryResult{
			Command: "az " + req.Query + " --subscription demo --output json",
			Output:  "{\n  \"modo\": \"demostración\",\n  \"azureModificado\": false\n}",
		}, nil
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
	if perfil.ID == "" {
		id, err := idAleatorio("perfil")
		if err != nil {
			return err
		}
		perfil.ID = id
	}
	return a.almacen.GuardarPerfil(a.contexto(), perfil)
}

func (a *App) ListarPerfiles(identidadCuenta string) ([]models.PerfilPublicacion, error) {
	if a.almacen == nil {
		return []models.PerfilPublicacion{}, nil
	}
	return a.almacen.ListarPerfiles(a.contexto(), identidadCuenta)
}

func (a *App) EliminarPerfil(id, identidadCuenta string) error {
	if a.almacen == nil {
		return models.NuevoError("almacen_no_disponible", "El almacén local no está disponible.", nil, false)
	}
	return a.almacen.EliminarPerfil(a.contexto(), id, identidadCuenta)
}

func (a *App) ObtenerPreferencia(clave string) (string, error) {
	if a.almacen == nil {
		return "", nil
	}
	return a.almacen.ObtenerPreferencia(a.contexto(), clave)
}

func (a *App) GuardarPreferencia(clave, valor string) error {
	if a.almacen == nil {
		return models.NuevoError("almacen_no_disponible", "El almacén local no está disponible.", nil, false)
	}
	return a.almacen.GuardarPreferencia(a.contexto(), clave, valor)
}

func (a *App) AlternarFavorito(contexto models.ContextoAzure, activo bool) error {
	if a.almacen == nil {
		return nil
	}
	return a.almacen.AlternarFavorito(a.contexto(), contexto, activo)
}

func (a *App) RegistrarReciente(contexto models.ContextoAzure) error {
	if a.almacen == nil {
		return nil
	}
	return a.almacen.RegistrarReciente(a.contexto(), contexto)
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
