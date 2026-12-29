// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/azure"
	"github.com/felinovich/openaz-manager/internal/models"
)

func (a *App) DetectEnvironment() models.UIEnvironment {
	diagnostico := a.nucleo.DetectEnvironment()
	resultado := models.UIEnvironment{
		Mode: "wails", State: "connected", AZVersion: diagnostico.Version,
		Message: "Azure CLI está disponible.",
	}

	if diagnostico.Problema != nil {
		resultado.State = "az-missing"
		if diagnostico.Problema.Codigo == "sesion_vencida" {
			resultado.State = "signed-out"
		}
		resultado.Message = diagnostico.Problema.Mensaje
		return resultado
	}
	opciones, err := a.nucleo.OpcionesAzure()
	if err != nil {
		resultado.State = "signed-out"
		resultado.Message = "Azure CLI está instalado, pero no hay una sesión utilizable. Inicia sesión."
		return resultado
	}
	if len(opciones.Subscriptions) == 0 || opciones.SelectedSubscriptionID == "" {
		resultado.State = "signed-out"
		if len(opciones.Subscriptions) > 0 {
			resultado.Message = "Selecciona una cuenta, directorio y suscripción disponibles en Preferencias."
		} else {
			resultado.Message = "La sesión no tiene suscripciones disponibles para OpenAz Manager."
		}
		return resultado
	}
	for _, suscripcion := range opciones.Subscriptions {
		if strings.EqualFold(suscripcion.ID, opciones.SelectedSubscriptionID) {
			resultado.Subscription = suscripcion.Nombre
			resultado.SubscriptionID = suscripcion.ID
			break
		}
	}
	resultado.Account = opciones.SelectedAccount
	resultado.Tenant = opciones.SelectedTenant
	if !a.nucleo.AlmacenDisponible() {
		resultado.State = "degraded"
		resultado.Message = "Azure está conectado, pero el almacén local SQLite no está disponible; se bloquean las operaciones que requieren persistencia."
	} else if problema := a.nucleo.AdvertenciaAlmacen(); problema != nil {
		resultado.State = "degraded"
		resultado.Message = problema.Mensaje
	}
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

func (a *App) ListAzureOptions() (models.UIAzureOptions, error) {
	return a.nucleo.OpcionesAzure()
}

func (a *App) SelectSubscription(id string) (models.UIEnvironment, error) {
	if _, err := a.nucleo.SeleccionarSuscripcion(id); err != nil {
		return models.UIEnvironment{}, err
	}
	// La selección se vuelve a consultar antes de exponer el nuevo contexto.
	entorno := a.DetectEnvironment()
	if entorno.SubscriptionID == "" || !strings.EqualFold(entorno.SubscriptionID, id) {
		return models.UIEnvironment{}, models.NuevoError(
			"suscripcion_no_validada",
			"No se pudo validar de nuevo la suscripción seleccionada.",
			nil,
			true,
		)
	}
	return entorno, nil
}

func (a *App) RunQuery(req models.UIQueryRequest) (models.UIQueryResult, error) {
	return a.nucleo.ConsultaUI(req)
}

func (a *App) ListResources() (models.UIInventory, error) {
	inventario := models.UIInventory{Resources: []models.UIResource{}, Warnings: []models.Problema{}}
	seleccion, cuentaSeleccionada, err := a.nucleo.SuscripcionSeleccionada()
	if err != nil {
		return inventario, err
	}
	suscripciones := []models.Suscripcion{seleccion}
	ids := map[string]bool{}
	for _, suscripcion := range suscripciones {
		cuenta, tenant := cuentaSeleccionada.Nombre, suscripcion.TenantID
		for token := ""; ; {
			pagina, errorGrupos := a.nucleo.ListarGrupos(models.PaginaRequest{
				SuscripcionID: suscripcion.ID, Limite: 200, Continuacion: token,
			})
			if errorGrupos != nil {
				inventario.Warnings = append(inventario.Warnings, problemaInventario(
					"inventario_grupos",
					"No se pudieron leer todos los grupos de la suscripción "+suscripcion.Nombre+".",
					errorGrupos,
				))
				break
			}
			for _, grupo := range pagina.Elementos {
				if !ids[grupo.ID] {
					inventario.Resources = append(inventario.Resources, convertirRecurso(grupo, suscripcion, cuenta, tenant))
					ids[grupo.ID] = true
				}
			}
			if pagina.Continuacion == "" {
				break
			}
			token = pagina.Continuacion
		}
		for token := ""; ; {
			pagina, consultaErr := a.nucleo.ListarRecursos(models.PaginaRequest{
				SuscripcionID: suscripcion.ID, Limite: 200, Continuacion: token,
			})
			if consultaErr != nil {
				inventario.Warnings = append(inventario.Warnings, problemaInventario(
					"inventario_recursos",
					"No se pudieron leer todos los recursos de la suscripción "+suscripcion.Nombre+".",
					consultaErr,
				))
				break
			}
			for _, recurso := range pagina.Elementos {
				web := strings.EqualFold(recurso.Tipo, "Microsoft.Web/sites") ||
					strings.EqualFold(recurso.Tipo, "Microsoft.Web/sites/slots")
				if web {
					if detalle, errorDetalle := a.nucleo.ObtenerRecurso(recurso.Contexto); errorDetalle == nil {
						recurso = detalle
					} else {
						inventario.Warnings = append(inventario.Warnings, problemaInventario(
							"inventario_detalle",
							"No se pudo actualizar el detalle de "+recurso.Nombre+"; se conserva el dato parcial sin inventar su estado.",
							errorDetalle,
						))
					}
				}
				if !ids[recurso.ID] {
					inventario.Resources = append(inventario.Resources, convertirRecurso(recurso, suscripcion, cuenta, tenant))
					ids[recurso.ID] = true
				}
			}
			if pagina.Continuacion == "" {
				break
			}
			token = pagina.Continuacion
		}
	}
	return inventario, nil
}

func problemaInventario(codigo, mensaje string, err error) models.Problema {
	problema := models.ComoProblema(err)
	if problema.Codigo == "error_interno" {
		problema.Codigo = codigo
	}
	problema.Mensaje = mensaje
	return problema
}

func convertirRecurso(recurso models.Recurso, suscripcion models.Suscripcion, cuenta, tenant string) models.UIResource {
	familia := "desconocido"
	if clasificada, err := azure.ClasificarRecurso(recurso); err == nil {
		familia = clasificada
	}
	environment := entornoDesdeEtiquetasUI(recurso.Etiquetas)
	if environment == "" {
		environment = recurso.Contexto.Entorno
	}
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
	etiquetas := recurso.Etiquetas
	if etiquetas == nil {
		etiquetas = map[string]string{}
	}
	return models.UIResource{
		ID: recurso.ID, Name: recurso.Nombre, Type: recurso.Tipo, Family: familiaUI(familia),
		Location: recurso.Ubicacion, ResourceGroup: recurso.Grupo, Subscription: suscripcion.Nombre,
		SubscriptionID: suscripcion.ID, Account: cuenta, Tenant: tenant, State: estado,
		Environment: environment, URL: recurso.URL, Plan: recurso.Plan,
		Runtime: recurso.Kind, Tags: etiquetas,
	}
}

func familiaUI(familia string) string {
	switch familia {
	case "grupos":
		return "Grupos de recursos"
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
		entradas, err := a.nucleo.ListarArchivosRemotos(req.Context, req.Path)
		if err != nil {
			return nil, err
		}
		return convertirEntradasUI(entradas), nil
	}
	entradas, err := a.nucleo.ListarArchivos(models.ListarArchivosRequest{
		Raiz: req.Path, RutaRelativa: ".",
	})
	if err != nil {
		return nil, err
	}
	return convertirEntradasUI(entradas), nil
}

func convertirEntradasUI(entradas []models.EntradaArchivo) []models.UIFileEntry {
	resultado := make([]models.UIFileEntry, 0, len(entradas))
	for _, entrada := range entradas {
		kind, icono := "file", ""
		if entrada.EsDirectorio {
			kind = "folder"
		} else {
			icono = iconoArchivo(entrada.Nombre)
		}
		resultado = append(resultado, models.UIFileEntry{
			Name: entrada.Nombre, Kind: kind, Path: entrada.RutaRelativa, ETag: entrada.ETag, Size: entrada.Tamano,
			Modified: entrada.ModificadoUTC.Format("02/01/2006 15:04"), Icon: icono,
		})
	}
	return resultado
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
	kind := strings.TrimSpace(strings.ToLower(req.Kind))
	if _, ok := accionesUI[kind]; !ok {
		return models.UIOperation{}, models.NuevoError(
			"accion_no_admitida", "La acción solicitada no está admitida.", nil, false)
	}
	requiereRecurso := kind != "create"
	contexto, familia, err := a.nucleo.ResolverContextoOperacion(req.Context.Azure(), requiereRecurso)
	if err != nil {
		return models.UIOperation{}, err
	}
	req.Context = contextoUIBinding(contexto, req.Context.Subscription)
	if !requiereRecurso {
		tipo := payloadString(req.Payload, "type")
		familiaDeclarada := payloadString(req.Payload, "family")
		if !strings.EqualFold(tipo, req.Context.ResourceType) {
			return models.UIOperation{}, models.NuevoError(
				"creacion_tipo_incoherente",
				"El tipo del recurso no coincide con el contexto preparado.",
				nil,
				false,
			)
		}
		familiaTipo, err := azure.ClasificarContexto(req.Context.Azure())
		if err != nil {
			return models.UIOperation{}, err
		}
		if familiaTipo == "desconocido" || familiaDeclarada == "" ||
			!strings.EqualFold(familiaTipo, familiaDeclarada) {
			return models.UIOperation{}, models.NuevoError(
				"creacion_contrato",
				"El tipo y la familia de creación no forman un contrato válido.",
				nil,
				false,
			)
		}
		familia = familiaTipo
		esperado := fmt.Sprintf(
			"/subscriptions/%s/resourceGroups/%s/providers/%s/%s",
			contexto.SuscripcionID, contexto.Grupo, tipo, ultimoSegmento(contexto.RecursoID),
		)
		if familiaTipo == "grupos" {
			esperado = fmt.Sprintf(
				"/subscriptions/%s/resourceGroups/%s",
				contexto.SuscripcionID, contexto.Grupo,
			)
		}
		if !strings.EqualFold(contexto.RecursoID, esperado) {
			return models.UIOperation{}, models.NuevoError(
				"creacion_destino",
				"El destino de creación no coincide con el tipo y nombre seleccionados.",
				nil,
				false,
			)
		}
	}
	if err := validarPayloadOperacion(kind, familia, req.Payload); err != nil {
		return models.UIOperation{}, err
	}
	accion := kind
	if kind == "upload" || kind == "download" {
		origen := strings.TrimSpace(payloadString(req.Payload, "sourcePath"))
		destino := strings.TrimSpace(payloadString(req.Payload, "targetPath"))
		if origen == "" || destino == "" {
			return models.UIOperation{}, models.NuevoError(
				"transferencia_incompleta",
				"Indica un origen y un destino para la transferencia.",
				nil,
				false,
			)
		}
		trabajo, err := a.nucleo.IniciarTransferencia(models.TransferenciaRequest{
			Direccion:         map[string]string{"upload": "subida", "download": "descarga"}[kind],
			Origen:            origen,
			Destino:           destino,
			Contexto:          contexto,
			Confirmado:        true,
			VersionBase:       payloadString(req.Payload, "versionBase"),
			FraseConfirmacion: payloadString(req.Payload, "productionPhrase"),
		})
		if err != nil {
			return models.UIOperation{}, err
		}
		operacion := a.convertirTrabajoConEventos(trabajo, kind)
		anotarRotacion(&operacion, a.nucleo.RotarAlmacen())
		return operacion, nil
	}
	parametros := map[string]string{}
	exigir := ""
	if kind == "create" {
		accion, parametros, err = contratoCreacion(familia, req.Payload)
		if err != nil {
			return models.UIOperation{}, err
		}
		exigir = "CREAR " + ultimoSegmento(contexto.RecursoID)
	} else if requiereConfirmacionReforzadaBinding(contexto.Entorno) {
		nombre := ultimoSegmento(contexto.RecursoID)
		if sitio, _ := sitioYSlot(contexto.RecursoID); sitio != "" {
			nombre = sitio
		}
		exigir = "CONFIRMAR " + nombre
	}
	switch kind {
	case "delete":
		accion = "delete"
		if familia == "grupos" {
			exigir = ultimoSegmento(contexto.RecursoID)
		}
		if familia == "grupos" && payloadString(req.Payload, "confirmationPhrase") == "" {
			return models.UIOperation{}, models.NuevoError(
				"nombre_confirmacion", "Escribe el nombre exacto del grupo para confirmar su eliminación.", nil, false)
		}
	case "refresh":
		recurso, err := a.nucleo.ObtenerRecurso(contexto)
		if err != nil {
			return models.UIOperation{}, err
		}
		recursoUI := convertirRecurso(
			recurso, models.Suscripcion{ID: contexto.SuscripcionID, Nombre: req.Context.Subscription},
			contexto.CuentaID, contexto.TenantID,
		)
		return models.UIOperation{
			ID: "consulta_" + fmt.Sprint(time.Now().UnixNano()), Kind: kind,
			Target: req.Context.ResourceID, State: "completed", Progress: puntero(100),
			CurrentStep: 5, Message: "El recurso se volvió a consultar correctamente en Azure.",
			Events: []models.UIOperationEvent{{
				Time: time.Now().Format("15:04:05"), Message: "Consulta real completada.", Level: "success",
			}},
			StartedAt: time.Now().UTC(), Resource: &recursoUI,
		}, nil
	}
	nombreOperacion := ultimoSegmento(contexto.RecursoID)
	slotOperacion := slotAplicacion(contexto.RecursoID)
	if sitio, _ := sitioYSlot(contexto.RecursoID); sitio != "" {
		nombreOperacion = sitio
	}
	plan, err := a.nucleo.PrepararOperacion(models.OperacionRequest{
		Accion: accion, Familia: familia, Contexto: contexto,
		Nombre: nombreOperacion, Parametros: parametros,
		Slot:         slotOperacion,
		ExigirNombre: exigir,
	})
	if err != nil {
		return models.UIOperation{}, err
	}
	confirmacion := models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion, Confirmado: true,
		FraseConfirmacion: payloadString(req.Payload, "confirmationPhrase"),
	}
	if payloadString(req.Payload, "productionPhrase") != "" {
		confirmacion.FraseConfirmacion = payloadString(req.Payload, "productionPhrase")
	}
	trabajo, err := a.nucleo.IniciarOperacion(confirmacion)
	if err != nil {
		return models.UIOperation{}, err
	}
	operacion := a.convertirTrabajoConEventos(trabajo, kind)
	anotarRotacion(&operacion, a.nucleo.RotarAlmacen())
	return operacion, nil
}

func (a *App) StartPublication(req models.UIPublicationRequest) (models.UIOperation, error) {
	trabajo, err := a.nucleo.IniciarPublicacion(req)
	if err != nil {
		return models.UIOperation{}, err
	}
	operacion := a.convertirTrabajoConEventos(trabajo, "publish")
	anotarRotacion(&operacion, a.nucleo.RotarAlmacen())
	return operacion, nil
}

func (a *App) ReviewPublication(req models.UIPublicationRequest) (models.RevisionBuild, error) {
	return a.nucleo.RevisarPublicacion(req)
}

func (a *App) GetOperation(id string) (models.UIOperation, error) {
	trabajo, err := a.nucleo.ObtenerTrabajo(id)
	if err != nil {
		return models.UIOperation{}, err
	}
	return a.convertirTrabajoConEventos(trabajo, trabajo.Tipo), nil
}

func (a *App) ListOperations() ([]models.UIOperation, error) {
	seleccion, cuenta, err := a.nucleo.SuscripcionSeleccionada()
	if err != nil {
		return nil, err
	}
	trabajos := a.nucleo.ListarTrabajos()
	sort.Slice(trabajos, func(i, j int) bool {
		return trabajos[i].ActualizadoUTC.After(trabajos[j].ActualizadoUTC)
	})
	resultado := make([]models.UIOperation, 0, len(trabajos))
	for _, trabajo := range trabajos {
		if !strings.EqualFold(trabajo.Contexto.SuscripcionID, seleccion.ID) ||
			!strings.EqualFold(trabajo.Contexto.TenantID, seleccion.TenantID) ||
			!strings.EqualFold(trabajo.Contexto.CuentaID, cuenta.Nombre) {
			continue
		}
		resultado = append(resultado, a.convertirTrabajoConEventos(trabajo, trabajo.Tipo))
	}
	return resultado, nil
}

func anotarRotacion(operacion *models.UIOperation, err error) {
	if err == nil {
		return
	}
	p := models.ComoProblema(err)
	operacion.Problem = &p
	operacion.Events = append(operacion.Events, models.UIOperationEvent{
		Time: time.Now().Format("15:04:05"), Message: p.Mensaje, Level: "warning",
	})
}

func (a *App) ListCapabilities(contexto models.UIResourceContext) ([]models.Capacidad, error) {
	if strings.TrimSpace(contexto.ResourceType) == "" {
		return nil, models.NuevoError("capacidad_tipo", "Indica el tipo del recurso.", nil, false)
	}
	familia, err := azure.ClasificarContexto(contexto.Azure())
	if err != nil {
		return a.nucleo.Capacidades("desconocido"), nil
	}
	return a.nucleo.Capacidades(familia), nil
}

func (a *App) CancelOperation(id string) (models.UIOperation, error) {
	trabajo, err := a.nucleo.SolicitarCancelacion(id)
	if err != nil {
		return models.UIOperation{}, err
	}
	return a.convertirTrabajoConEventos(trabajo, trabajo.Tipo), nil
}

func (a *App) ListLogs(contexto models.UIResourceContext) ([]models.UILogEntry, error) {
	resultado, err := a.nucleo.RegistrosUI(contexto)
	if err != nil {
		return nil, err
	}
	for _, trabajo := range a.nucleo.ListarTrabajos() {
		if !strings.EqualFold(trabajo.Contexto.RecursoID, contexto.ResourceID) ||
			!strings.EqualFold(trabajo.Contexto.SuscripcionID, contexto.SubscriptionID) ||
			!strings.EqualFold(trabajo.Contexto.TenantID, contexto.Tenant) ||
			!strings.EqualFold(trabajo.Contexto.CuentaID, contexto.Account) {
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

func (a *App) ListAppSettings(contexto models.UIResourceContext) ([]models.UIAppSetting, error) {
	return a.nucleo.ListarConfiguracionApp(contexto)
}

func (a *App) SelectProjectDirectory() (string, error) {
	return a.nucleo.ElegirCarpetaProyecto()
}

func (a *App) GetPreference(key string) (string, error) {
	return a.nucleo.ObtenerPreferencia(key)
}

func (a *App) SetPreference(key, value string) error {
	return a.nucleo.GuardarPreferencia(key, value)
}

func (a *App) SavePublicationProfile(profile models.PerfilPublicacion) error {
	return a.nucleo.GuardarPerfil(profile)
}

func (a *App) ListPublicationProfiles(identity string) ([]models.PerfilPublicacion, error) {
	return a.nucleo.ListarPerfiles(identity)
}

func (a *App) DeletePublicationProfile(id, identity string) error {
	return a.nucleo.EliminarPerfil(id, identity)
}

func (a *App) ListFavorites(contexto models.UIResourceContext) ([]string, error) {
	return a.nucleo.ListarFavoritos(contexto.Azure())
}

func (a *App) ListRecent(contexto models.UIResourceContext) ([]string, error) {
	return a.nucleo.ListarRecientes(contexto.Azure())
}

func (a *App) ToggleFavorite(contexto models.UIResourceContext, active bool) error {
	return a.nucleo.AlternarFavorito(contexto.Azure(), active)
}

func (a *App) RegisterRecent(contexto models.UIResourceContext) error {
	return a.nucleo.RegistrarReciente(contexto.Azure())
}

func (a *App) UpdateAppSettings(req models.UISettingsUpdate) ([]models.UIAppSetting, error) {
	return a.nucleo.ActualizarConfiguracionApp(req)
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
		if trabajo.Estado == models.TrabajoEstadoIncierto {
			estado = "unknown"
		} else {
			estado = "failed"
		}
	case models.TrabajoCancelacionPedida:
		estado = "cancel-requested"
	}

	paso := 0
	switch trabajo.Hito {
	case "inicio", "compilacion":
		paso = 1
	case "empaquetado":
		paso = 2
	case "transferencia":
		paso = 3
	case "ejecucion", "implementacion":
		paso = 4
	case "verificacion", "final":
		paso = 5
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
	operacion := models.UIOperation{
		ID: trabajo.ID, Kind: kind, Target: trabajo.Contexto.RecursoID, State: estado,
		Progress: trabajo.Porcentaje, CurrentStep: paso, Message: trabajo.Mensaje,
		Events: eventos, StartedAt: trabajo.CreadoUTC,
		Bytes: trabajo.Bytes, TotalBytes: trabajo.TotalBytes,
		Problem: trabajo.Problema,
	}
	if operacion.Problem == nil && len(trabajo.Advertencias) > 0 {
		operacion.Problem = &trabajo.Advertencias[len(trabajo.Advertencias)-1]
	}
	return operacion
}

func (a *App) OpenExternalURL(rawURL string, contexto models.UIResourceContext) error {
	if permitida, err := validarURLExterna(rawURL, nil); err == nil {
		return a.nucleo.AbrirURLExterna(permitida.String())
	}
	verificados := []string{}
	if strings.TrimSpace(contexto.ResourceID) != "" {
		resuelto, familia, err := a.nucleo.ResolverContextoOperacion(contexto.Azure(), true)
		if err != nil {
			return err
		}
		if host, err := a.nucleo.HostExternoRecurso(resuelto); err == nil {
			verificados = append(verificados, host)
		} else if familia != "appservice" && familia != "functions" {
			// Los recursos sin host de aplicación siguen pudiendo abrir destinos
			// oficiales, pero no aceptan hosts arbitrarios.
		} else {
			return err
		}
	}
	permitida, err := validarURLExterna(rawURL, verificados)
	if err != nil {
		return err
	}
	return a.nucleo.AbrirURLExterna(permitida.String())
}

func validarURLExterna(rawURL string, hostsVerificados []string) (*url.URL, error) {
	permitida, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(permitida.Scheme, "https") ||
		permitida.User != nil || permitida.Host == "" ||
		(permitida.Port() != "" && permitida.Port() != "443") {
		return nil, models.NuevoError(
			"url_externa_no_admitida",
			"Solo se pueden abrir direcciones HTTPS permitidas desde OpenAz Manager.",
			nil,
			false,
		)
	}
	host := strings.ToLower(permitida.Hostname())
	permitidos := map[string]bool{
		"portal.azure.com": true, "learn.microsoft.com": true,
		"docs.microsoft.com": true, "azure.microsoft.com": true,
	}
	for _, verificado := range hostsVerificados {
		permitidos[strings.ToLower(strings.TrimSpace(verificado))] = true
	}
	if !permitidos[host] {
		return nil, models.NuevoError(
			"url_externa_no_admitida",
			"El host solicitado no pertenece a la lista oficial ni al recurso Azure verificado.",
			nil,
			false,
		)
	}
	return permitida, nil
}

func (a *App) convertirTrabajoConEventos(trabajo models.TrabajoSnapshot, kind string) models.UIOperation {
	operacion := convertirTrabajo(trabajo, kind)
	eventos, err := a.nucleo.ListLogs(trabajo.ID)
	if err != nil {
		return operacion
	}
	operacion.Events = make([]models.UIOperationEvent, 0, len(eventos))
	ultimoMensaje := ""
	for _, evento := range eventos {
		nivel := "info"
		switch evento.Trabajo.Estado {
		case models.TrabajoCompletado:
			nivel = "success"
		case models.TrabajoFallido, models.TrabajoEstadoIncierto:
			nivel = "error"
		}
		mensaje := evento.Trabajo.Mensaje
		if mensaje == "" || mensaje == ultimoMensaje {
			continue
		}
		ultimoMensaje = mensaje
		operacion.Events = append(operacion.Events, models.UIOperationEvent{
			Time: evento.FechaUTC.Format("15:04:05"), Message: mensaje, Level: nivel,
		})
	}
	return operacion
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

var accionesUI = map[string]bool{
	"start": true, "stop": true, "restart": true, "refresh": true,
	"upload": true, "download": true, "delete": true, "create": true,
}

func validarPayloadOperacion(kind, familia string, payload map[string]any) error {
	permitidas := map[string]bool{}
	switch kind {
	case "upload", "download":
		for _, clave := range []string{"sourcePath", "targetPath", "versionBase", "productionPhrase"} {
			permitidas[clave] = true
		}
	case "create":
		for _, clave := range []string{"type", "family", "location", "confirmationPhrase"} {
			permitidas[clave] = true
		}
		extras := map[string][]string{
			"appservice":    {"plan", "runtime"},
			"functions":     {"storage-account", "runtime"},
			"containerapps": {"environment", "image"},
			"vm":            {"image", "size", "admin-username", "ssh-key-values"},
			"databases":     {"engine", "capacity"},
			"storage":       {"sku"},
			"network":       {"address-prefix"},
			"keyvault":      {},
		}
		for _, clave := range extras[familia] {
			permitidas[clave] = true
		}
	case "delete":
		permitidas["confirmationPhrase"] = true
		permitidas["productionPhrase"] = true
	case "start", "stop", "restart":
		permitidas["productionPhrase"] = true
	}
	reservadas := map[string]bool{
		"subscription": true, "subscription-id": true, "resource-group": true, "resourcegroup": true,
		"name": true, "output": true, "only-show-errors": true, "yes": true, "ids": true,
		"slot": true, "target": true, "command": true, "executable": true, "confirmed": true,
		"tenant": true, "resource-id": true, "resource": true,
	}
	for clave, valor := range payload {
		normalizada := strings.ToLower(strings.TrimSpace(clave))
		if strings.HasPrefix(normalizada, "-") || reservadas[normalizada] {
			return models.NuevoError(
				"parametro_reservado",
				fmt.Sprintf("La opción %q está reservada y no puede venir de la interfaz.", clave),
				nil,
				false,
			)
		}
		if !permitidas[clave] {
			return models.NuevoError(
				"parametro_no_admitido",
				fmt.Sprintf("El parámetro %q no está admitido para esta acción.", clave),
				nil,
				false,
			)
		}
		switch valor.(type) {
		case string, float64, int, bool:
		default:
			return models.NuevoError(
				"parametro_invalido",
				"Los parámetros de la operación deben usar valores escalares.",
				nil,
				false,
			)
		}
		texto := fmt.Sprint(valor)
		if strings.ContainsAny(texto, "\r\n\x00") {
			return models.NuevoError(
				"parametro_invalido",
				"Un parámetro contiene caracteres no válidos.",
				nil,
				false,
			)
		}
	}
	return nil
}

func contratoCreacion(familia string, payload map[string]any) (string, map[string]string, error) {
	ubicacion, err := parametroCreacion(payload, "location")
	if err != nil {
		return "", nil, err
	}
	parametros := map[string]string{"location": ubicacion}
	accion := "create"
	switch familia {
	case "grupos":
		// La ubicación es el único valor adicional del contrato del grupo.
	case "appservice":
		plan, err := parametroCreacion(payload, "plan")
		if err != nil {
			return "", nil, err
		}
		runtimeValue, err := parametroCreacion(payload, "runtime")
		if err != nil {
			return "", nil, err
		}
		parametros["plan"], parametros["runtime"] = plan, runtimeValue
	case "functions":
		storage, err := parametroCreacion(payload, "storage-account")
		if err != nil {
			return "", nil, err
		}
		runtimeValue, err := parametroCreacion(payload, "runtime")
		if err != nil {
			return "", nil, err
		}
		parametros["storage-account"] = storage
		parametros["consumption-plan-location"] = ubicacion
		parametros["runtime"] = runtimeValue
	case "containerapps":
		environment, err := parametroCreacion(payload, "environment")
		if err != nil {
			return "", nil, err
		}
		image, err := parametroCreacion(payload, "image")
		if err != nil {
			return "", nil, err
		}
		parametros["environment"], parametros["image"] = environment, image
	case "vm":
		image, err := parametroCreacion(payload, "image")
		if err != nil {
			return "", nil, err
		}
		size, err := parametroCreacion(payload, "size")
		if err != nil {
			return "", nil, err
		}
		if !valorPermitido(image, "Ubuntu2404", "Ubuntu2204") {
			return "", nil, models.NuevoError("vm_imagen", "Selecciona una imagen Linux admitida.", nil, false)
		}
		if !valorPermitido(size, "Standard_B2s", "Standard_D2s_v5") {
			return "", nil, models.NuevoError("vm_tamano", "Selecciona un tamaño de VM admitido.", nil, false)
		}
		usuario, err := parametroCreacion(payload, "admin-username")
		if err != nil {
			return "", nil, err
		}
		clave, err := parametroCreacion(payload, "ssh-key-values")
		if err != nil {
			return "", nil, err
		}
		if strings.ContainsAny(usuario, " \t\r\n") ||
			(!strings.HasPrefix(clave, "ssh-ed25519 ") &&
				!strings.HasPrefix(clave, "ssh-rsa ") &&
				!strings.HasPrefix(clave, "ecdsa-sha2-")) {
			return "", nil, models.NuevoError(
				"vm_credencial_ssh",
				"Indica un usuario sin espacios y una clave pública SSH completa.",
				nil,
				false,
			)
		}
		parametros["image"], parametros["size"] = image, size
		parametros["admin-username"], parametros["ssh-key-values"] = usuario, clave
	case "databases":
		return "", nil, models.NuevoError(
			"base_datos_credencial_no_entregable",
			"La creación está bloqueada hasta disponer de un canal seguro para entregar una contraseña de una sola vez. Crea la base desde Azure y vuelve a administrarla en modo de solo lectura.",
			nil,
			false,
		)
	case "storage":
		sku, err := parametroCreacion(payload, "sku")
		if err != nil {
			return "", nil, err
		}
		if !valorPermitido(sku, "Standard_LRS", "Standard_ZRS", "Standard_GRS") {
			return "", nil, models.NuevoError("storage_sku", "Selecciona una redundancia admitida.", nil, false)
		}
		parametros["sku"] = sku
	case "network":
		prefix, err := parametroCreacion(payload, "address-prefix")
		if err != nil {
			return "", nil, err
		}
		parametros["address-prefix"] = prefix
	case "keyvault":
		// La ubicación es el único valor de creación configurable en este contrato.
	default:
		return "", nil, models.NuevoError(
			"creacion_no_admitida", "No existe un contrato de creación para esta familia.", nil, false)
	}
	return accion, parametros, nil
}

func parametroCreacion(payload map[string]any, clave string) (string, error) {
	valor := strings.TrimSpace(payloadString(payload, clave))
	if valor == "" || strings.ContainsAny(valor, "\r\n\x00") || strings.HasPrefix(valor, "-") {
		return "", models.NuevoError(
			"creacion_incompleta",
			"Selecciona un valor para «"+clave+"» antes de crear el recurso.",
			nil,
			false,
		)
	}
	return valor, nil
}

func valorPermitido(valor string, permitidos ...string) bool {
	for _, permitido := range permitidos {
		if valor == permitido {
			return true
		}
	}
	return false
}

func contextoUIBinding(contexto models.ContextoAzure, suscripcion string) models.UIResourceContext {
	return models.UIResourceContext{
		Account: contexto.CuentaID, Tenant: contexto.TenantID, Subscription: suscripcion,
		SubscriptionID: contexto.SuscripcionID, ResourceGroup: contexto.Grupo,
		ResourceID: contexto.RecursoID, ResourceType: contexto.TipoRecurso,
		ResourceKind: contexto.KindRecurso, Environment: contexto.Entorno,
	}
}

func requiereConfirmacionReforzadaBinding(entorno string) bool {
	normalizado := strings.ToLower(strings.TrimSpace(entorno))
	return normalizado == "" || normalizado == "sin especificar" || strings.HasPrefix(normalizado, "prod")
}

func entornoDesdeEtiquetasUI(etiquetas map[string]string) string {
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
	return ""
}

func ultimoSegmento(valor string) string {
	segmentos := strings.Split(strings.Trim(valor, "/"), "/")
	if len(segmentos) == 0 {
		return valor
	}
	return segmentos[len(segmentos)-1]
}

func sitioYSlot(id string) (string, string) {
	partes := strings.Split(strings.Trim(id, "/"), "/")
	sitio, slot := "", ""
	for i, parte := range partes {
		switch {
		case strings.EqualFold(parte, "sites") && i+1 < len(partes):
			sitio = partes[i+1]
		case strings.EqualFold(parte, "slots") && i+1 < len(partes):
			slot = partes[i+1]
		}
	}
	return sitio, slot
}

func slotAplicacion(id string) string {
	_, slot := sitioYSlot(id)
	return slot
}

func puntero(valor float64) *float64 { return &valor }
