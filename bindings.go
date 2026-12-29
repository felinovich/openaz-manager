// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/deploy"
	"github.com/felinovich/openaz-manager/internal/models"
)

func (a *App) DetectEnvironment() models.UIEnvironment {
	diagnostico := a.nucleo.DetectEnvironment()
	resultado := models.UIEnvironment{
		Mode: "wails", State: "connected", AZVersion: diagnostico.Version,
		Message: "Azure CLI está disponible.",
	}

	if diagnostico.Demostracion {
		resultado.Mode = "demo"
		resultado.Message = "Modo de demostración. No se conectará ni modificará Azure."
		return resultado
	}
	if diagnostico.Problema != nil {
		resultado.State = "az-missing"
		if diagnostico.Problema.Codigo == "sesion_vencida" {
			resultado.State = "signed-out"
		}
		resultado.Message = diagnostico.Problema.Mensaje
		return resultado
	}
	cuentas, err := a.nucleo.ListarCuentas()
	if err != nil || len(cuentas) == 0 {
		resultado.State = "signed-out"
		resultado.Message = "Azure CLI está instalado, pero no hay una sesión utilizable. Inicia sesión."
		return resultado
	}
	for _, cuenta := range cuentas {
		if cuenta.Predeterminada {
			resultado.Account = cuenta.Nombre
			resultado.Tenant = cuenta.TenantID
			break
		}
	}
	suscripciones, err := a.nucleo.ListarSuscripciones(models.PaginaRequest{Limite: 1})
	if err != nil || len(suscripciones.Elementos) == 0 {
		resultado.State = "signed-out"
		resultado.Message = "La sesión no tiene suscripciones disponibles para OpenAz Manager."
		return resultado
	}
	resultado.Subscription = suscripciones.Elementos[0].Nombre
	resultado.SubscriptionID = suscripciones.Elementos[0].ID
	return resultado
}

func (a *App) Login(useDeviceCode bool) (models.UIEnvironment, error) {
	if _, err := a.nucleo.IniciarSesion(useDeviceCode); err != nil {
		return models.UIEnvironment{}, err
	}
	return a.DetectEnvironment(), nil
}

func (a *App) Logout(account string) error {
	return a.nucleo.CerrarSesion(account)
}

func (a *App) RunQuery(req models.UIQueryRequest) (models.UIQueryResult, error) {
	return a.nucleo.ConsultaUI(req)
}

func (a *App) ListResources() ([]models.UIResource, error) {
	suscripciones, err := a.nucleo.ListarSuscripciones(models.PaginaRequest{Limite: 200})
	if err != nil {
		return nil, err
	}
	cuentas, _ := a.nucleo.ListarCuentas()
	cuenta, tenant := "", ""
	for _, item := range cuentas {
		if item.Predeterminada {
			cuenta, tenant = item.Nombre, item.TenantID
			break
		}
	}
	resultado := []models.UIResource{}
	var ultimo error
	for _, suscripcion := range suscripciones.Elementos {
		token := ""
		for {
			pagina, consultaErr := a.nucleo.ListarRecursos(models.PaginaRequest{
				SuscripcionID: suscripcion.ID, Limite: 200, Continuacion: token,
			})
			if consultaErr != nil {
				ultimo = consultaErr
				break
			}
			for _, recurso := range pagina.Elementos {
				resultado = append(resultado, convertirRecurso(recurso, suscripcion, cuenta, tenant))
			}
			if pagina.Continuacion == "" {
				break
			}
			token = pagina.Continuacion
		}
	}
	if len(resultado) == 0 && ultimo != nil {
		return nil, ultimo
	}
	return resultado, nil
}

func convertirRecurso(recurso models.Recurso, suscripcion models.Suscripcion, cuenta, tenant string) models.UIResource {
	tipoFamilia := recurso.Tipo
	if recurso.Kind != "" {
		tipoFamilia += "/" + recurso.Kind
	}
	environment := recurso.Contexto.Entorno
	if environment == "" {
		environment = "Sin especificar"
	}
	estado := "unknown"
	switch strings.ToLower(recurso.Estado) {
	case "running", "succeeded", "active":
		estado = "running"
	case "stopped", "deallocated":
		estado = "stopped"
	case "failed", "degraded":
		estado = "degraded"
	}
	return models.UIResource{
		ID: recurso.ID, Name: recurso.Nombre, Type: recurso.Tipo, Family: familiaUI(tipoFamilia),
		Location: recurso.Ubicacion, ResourceGroup: recurso.Grupo, Subscription: suscripcion.Nombre,
		SubscriptionID: suscripcion.ID, Account: cuenta, Tenant: tenant, State: estado,
		Environment: environment, URL: recurso.URL, Plan: recurso.Plan,
		Runtime: recurso.Kind, Tags: recurso.Etiquetas,
	}
}

func familiaUI(tipo string) string {
	switch models.IDFamilia(tipo) {
	case "appservice":
		return "App Services"
	case "functions":
		return "Functions"
	case "containerapps":
		return "Container Apps"
	case "vm":
		return "Máquinas virtuales"
	case "databases":
		return "Bases de datos"
	case "storage":
		return "Almacenamiento"
	case "network":
		return "Redes"
	case "keyvault":
		return "Key Vault"
	default:
		return "Otros"
	}
}

func (a *App) ListFiles(req models.UIFileListRequest) ([]models.UIFileEntry, error) {
	if req.Side != "local" {
		return nil, models.NuevoError(
			"archivos_remotos_no_disponibles",
			"Este proveedor todavía no ofrece un adaptador de archivos remotos. Consulta su documentación o publica una nueva versión.",
			nil,
			false,
		)
	}
	raiz, err := expandirRuta(req.Path)
	if err != nil {
		return nil, err
	}
	if raiz == "" {
		return nil, models.NuevoError(
			"raiz_local_requerida",
			"Selecciona una carpeta local antes de explorar archivos.",
			nil,
			false,
		)
	}
	entradas, err := a.nucleo.ListarArchivos(models.ListarArchivosRequest{Raiz: raiz, RutaRelativa: "."})
	if err != nil {
		return nil, err
	}
	resultado := make([]models.UIFileEntry, 0, len(entradas))
	for _, entrada := range entradas {
		kind, icono := "file", ""
		if entrada.EsDirectorio {
			kind = "folder"
		} else {
			icono = iconoArchivo(entrada.Nombre)
		}
		resultado = append(resultado, models.UIFileEntry{
			Name: entrada.Nombre, Kind: kind, Size: entrada.Tamano,
			Modified: entrada.ModificadoUTC.Format("02/01/2006 15:04"), Icon: icono,
		})
	}
	return resultado, nil
}

func expandirRuta(valor string) (string, error) {
	valor = strings.TrimSpace(valor)
	if valor == "" {
		return "", nil
	}
	if valor == "~" || strings.HasPrefix(valor, "~"+string(os.PathSeparator)) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		valor = filepath.Join(home, strings.TrimPrefix(valor, "~"+string(os.PathSeparator)))
	}
	return filepath.Clean(valor), nil
}

func iconoArchivo(nombre string) string {
	switch strings.ToLower(filepath.Ext(nombre)) {
	case ".json", ".jsonc":
		return "json"
	case ".go", ".ts", ".js", ".py", ".cs", ".php", ".java":
		return "code"
	default:
		return "binary"
	}
}

func (a *App) RunOperation(req models.UIOperationRequest) (models.UIOperation, error) {
	if err := req.Context.Azure().Validar(); err != nil {
		return models.UIOperation{}, err
	}
	tipo := payloadString(req.Payload, "type")
	familia := payloadString(req.Payload, "family")
	if familia == "" {
		familia = models.IDFamilia(tipo)
	}
	if familia == "" || familia == "desconocido" {
		familia = familiaDesdeID(req.Context.ResourceID)
	}
	kind := strings.TrimSpace(strings.ToLower(req.Kind))
	accion := kind
	parametros := map[string]string{}
	switch kind {
	case "delete":
		accion = "delete"
		if familia == "grupos" && payloadString(req.Payload, "confirmationPhrase") == "" {
			return models.UIOperation{}, models.NuevoError(
				"nombre_confirmacion", "Escribe el nombre exacto del grupo para confirmar su eliminación.", nil, false)
		}
	case "refresh":
		return models.UIOperation{
			ID: "consulta_" + fmt.Sprint(time.Now().UnixNano()), Kind: kind,
			Target: req.Context.ResourceID, State: "completed", Progress: puntero(100),
			CurrentStep: 4, Message: "El inventario se vuelve a consultar desde la interfaz.",
			Events: []models.UIOperationEvent{{
				Time: time.Now().Format("15:04:05"), Message: "Consulta preparada.", Level: "success",
			}},
			StartedAt: time.Now().UTC(),
		}, nil
	}
	plan, err := a.nucleo.PrepararOperacion(models.OperacionRequest{
		Accion: accion, Familia: familia, Contexto: req.Context.Azure(),
		Nombre: ultimoSegmento(req.Context.ResourceID), Parametros: parametros,
	})
	if err != nil {
		return models.UIOperation{}, err
	}
	confirmacion := models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion, Confirmado: true,
		FraseConfirmacion: payloadString(req.Payload, "confirmationPhrase"),
	}
	trabajo, err := a.nucleo.IniciarOperacion(confirmacion)
	if err != nil {
		return models.UIOperation{}, err
	}
	return convertirTrabajo(trabajo, kind), nil
}

func (a *App) StartPublication(req models.UIPublicationRequest) (models.UIOperation, error) {
	if err := req.Context.Azure().Validar(); err != nil {
		return models.UIOperation{}, err
	}
	inspeccion, err := deploy.Inspeccionar(req.ProjectPath)
	if err != nil {
		return models.UIOperation{}, err
	}
	if len(inspeccion.Tecnologias) == 0 {
		return models.UIOperation{}, models.NuevoError(
			"proyecto_no_admitido", "No se reconoció una tecnología compatible en el proyecto.", nil, false)
	}
	temporal, err := os.MkdirTemp("", "openaz-publicacion-*")
	if err != nil {
		return models.UIOperation{}, err
	}
	paquete, err := deploy.Empaquetar(models.EmpaquetarRequest{
		Raiz: req.ProjectPath, Salida: filepath.Join(temporal, "publicacion.zip"), MaximoBytes: 1 << 30,
	}, nil)
	if err != nil {
		_ = os.RemoveAll(temporal)
		return models.UIOperation{}, err
	}
	familia := familiaDesdeID(req.Context.ResourceID)
	parametros := map[string]string{"src-path": paquete.Ruta}
	accion := "deploy"
	switch familia {
	case "appservice":
		parametros["type"] = "zip"
	case "functions":
		parametros = map[string]string{"src": paquete.Ruta}
	default:
		_ = os.RemoveAll(temporal)
		return models.UIOperation{}, models.NuevoError(
			"publicacion_no_admitida",
			"Este tipo de destino necesita un adaptador de publicación específico.",
			nil, false,
		)
	}
	plan, err := a.nucleo.PrepararOperacion(models.OperacionRequest{
		Accion: accion, Familia: familia, Contexto: req.Context.Azure(),
		Nombre: ultimoSegmento(req.Context.ResourceID), Parametros: parametros,
	})
	if err != nil {
		_ = os.RemoveAll(temporal)
		return models.UIOperation{}, err
	}
	trabajo, err := a.nucleo.IniciarOperacion(models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion, Confirmado: true,
	})
	if err != nil {
		_ = os.RemoveAll(temporal)
		return models.UIOperation{}, err
	}
	return convertirTrabajo(trabajo, "publish"), nil
}

func (a *App) GetOperation(id string) (models.UIOperation, error) {
	trabajo, err := a.nucleo.ObtenerTrabajo(id)
	if err != nil {
		return models.UIOperation{}, err
	}
	return convertirTrabajo(trabajo, trabajo.Tipo), nil
}

func (a *App) ListLogs(contexto models.UIResourceContext) ([]models.UILogEntry, error) {
	resultado, err := a.nucleo.RegistrosUI(contexto)
	if err != nil {
		return nil, err
	}
	for _, trabajo := range a.nucleo.ListarTrabajos() {
		if !strings.EqualFold(trabajo.Contexto.RecursoID, contexto.ResourceID) {
			continue
		}
		nivel := "info"
		if trabajo.Estado == models.TrabajoFallido || trabajo.Estado == models.TrabajoEstadoIncierto {
			nivel = "error"
		}
		resultado = append(resultado, models.UILogEntry{
			Time: trabajo.ActualizadoUTC.Format(time.RFC3339), Level: nivel, Message: trabajo.Mensaje,
		})
	}
	return resultado, nil
}

func (a *App) GetMetrics(req models.UIMetricsRequest) (models.UIMetricSeries, error) {
	return a.nucleo.MetricasUI(req)
}

func (a *App) GetCosts(contexto models.UIResourceContext) (models.UICostSummary, error) {
	resultado, err := a.nucleo.CostesUI(contexto)
	if err != nil && models.ComoProblema(err).Codigo == "sin_permiso" {
		return models.UICostSummary{
			Currency: "", Groups: []models.UICostGroup{}, UpdatedAt: time.Now().UTC(),
			PermissionDenied: true,
		}, nil
	}
	return resultado, err
}

func convertirTrabajo(trabajo models.TrabajoSnapshot, kind string) models.UIOperation {
	estado := "queued"
	switch trabajo.Estado {
	case models.TrabajoEjecutando:
		estado = "running"
	case models.TrabajoCompletado:
		estado = "completed"
	case models.TrabajoFallido, models.TrabajoEstadoIncierto:
		estado = "failed"
	case models.TrabajoCancelacionPedida:
		estado = "cancel-requested"
	}
	paso := 0
	switch trabajo.Hito {
	case "ejecucion":
		paso = 3
	case "verificacion":
		paso = 4
	}
	eventos := []models.UIOperationEvent{}
	if trabajo.Mensaje != "" {
		nivel := "info"
		if estado == "completed" {
			nivel = "success"
		} else if estado == "failed" {
			nivel = "error"
		}
		eventos = append(eventos, models.UIOperationEvent{
			Time: trabajo.ActualizadoUTC.Format("15:04:05"), Message: trabajo.Mensaje, Level: nivel,
		})
	}
	return models.UIOperation{
		ID: trabajo.ID, Kind: kind, Target: trabajo.Contexto.RecursoID, State: estado,
		Progress: trabajo.Porcentaje, CurrentStep: paso, Message: trabajo.Mensaje,
		Events: eventos, StartedAt: trabajo.CreadoUTC,
	}
}

func payloadString(payload map[string]any, clave string) string {
	if payload == nil {
		return ""
	}
	valor, ok := payload[clave]
	if !ok {
		return ""
	}
	texto, ok := valor.(string)
	if ok {
		return texto
	}
	return fmt.Sprint(valor)
}

func familiaDesdeID(id string) string {
	normalizado := strings.ToLower(id)
	switch {
	case strings.Contains(normalizado, "/providers/microsoft.web/sites"):
		if strings.Contains(normalizado, "function") {
			return "functions"
		}
		return "appservice"
	default:
		return models.IDFamilia(normalizado)
	}
}

func ultimoSegmento(valor string) string {
	segmentos := strings.Split(strings.Trim(valor, "/"), "/")
	if len(segmentos) == 0 {
		return valor
	}
	return segmentos[len(segmentos)-1]
}

func puntero(valor float64) *float64 { return &valor }
