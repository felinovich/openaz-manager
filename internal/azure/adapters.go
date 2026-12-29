// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/felinovich/openaz-manager/internal/models"
)

type Adaptador interface {
	Familia() string
	Capacidades() []models.Capacidad
	Preparar(models.OperacionRequest) (models.Impacto, []string, error)
	Listar(context.Context, models.ContextoAzure, models.PaginaRequest) (models.Pagina[models.Recurso], error)
	Ejecutar(context.Context, models.OperacionRequest) error
}

type AdaptadorConSalida interface {
	Adaptador
	EjecutarConSalida(context.Context, models.OperacionRequest, func(string, bool)) error
}

type AdaptadorCLI struct {
	Nombre     string
	Runner     *Runner
	Leer       []models.Capacidad
	Comando    map[string][]string
	Bloqueadas map[string]string
}

func (a *AdaptadorCLI) Familia() string { return a.Nombre }
func (a *AdaptadorCLI) Capacidades() []models.Capacidad {
	resultado := append([]models.Capacidad(nil), a.Leer...)
	for i := range resultado {
		accion := normalizarAccionCapacidad(resultado[i].Accion)
		if motivo := a.Bloqueadas[accion]; motivo != "" {
			resultado[i].Disponible = false
			resultado[i].Razon = motivo
		}
	}
	return resultado
}

func (a *AdaptadorCLI) Listar(ctx context.Context, c models.ContextoAzure, req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	cliente := NuevoCliente(a.Runner)
	return cliente.Recursos(ctx, req)
}

func (a *AdaptadorCLI) Preparar(req models.OperacionRequest) (models.Impacto, []string, error) {
	if motivo := a.Bloqueadas[req.Accion]; motivo != "" {
		return models.Impacto{}, nil, models.NuevoError(
			"operacion_credencial_no_entregable",
			motivo,
			nil,
			false,
		)
	}
	if req.Familia == "vm" && req.Accion == "create" {
		usuario := strings.TrimSpace(req.Parametros["admin-username"])
		clave := strings.TrimSpace(req.Parametros["ssh-key-values"])
		if usuario == "" || strings.ContainsAny(usuario, " \t\r\n\x00") ||
			(!strings.HasPrefix(clave, "ssh-ed25519 ") &&
				!strings.HasPrefix(clave, "ssh-rsa ") &&
				!strings.HasPrefix(clave, "ecdsa-sha2-")) {
			return models.Impacto{}, nil, models.NuevoError(
				"vm_credencial_ssh",
				"Indica un usuario administrador y una clave pública SSH completa; OpenAz no genera claves de acceso implícitas.",
				nil,
				false,
			)
		}
	}
	base, ok := a.Comando[req.Accion]
	if !ok {
		return models.Impacto{}, nil, models.NuevoError(
			"accion_no_admitida",
			"La acción no está admitida para este tipo de recurso.",
			nil,
			false,
		)
	}
	args, err := construirArgs(base, req)
	if err != nil {
		return models.Impacto{}, nil, err
	}
	impacto := impactoPredeterminado(req)
	return impacto, args, nil
}

func (a *AdaptadorCLI) Ejecutar(ctx context.Context, req models.OperacionRequest) error {
	return a.EjecutarConSalida(ctx, req, nil)
}

func (a *AdaptadorCLI) EjecutarConSalida(
	ctx context.Context,
	req models.OperacionRequest,
	callback func(string, bool),
) error {
	if err := a.verificarSesion(ctx, req.Contexto); err != nil {
		return err
	}
	_, args, err := a.Preparar(req)
	if err != nil {
		return err
	}
	_, err = a.Runner.EjecutarStream(ctx, args, callback)
	if err != nil {
		return err
	}
	return a.verificar(ctx, req)
}

func (a *AdaptadorCLI) verificarSesion(ctx context.Context, contexto models.ContextoAzure) error {
	var sesion struct {
		ID       string `json:"id"`
		TenantID string `json:"tenantId"`
		User     struct {
			Name string `json:"name"`
		} `json:"user"`
	}
	if err := a.Runner.JSON(ctx, []string{
		"account", "show", "--subscription", contexto.SuscripcionID,
		"--output", "json", "--only-show-errors",
	}, &sesion); err != nil {
		return err
	}
	if sesion.ID != "" && !strings.EqualFold(sesion.ID, contexto.SuscripcionID) {
		return models.NuevoError(
			"contexto_cambiado",
			"La suscripción activa ya no coincide con la preparada. Vuelve a revisar la operación.",
			nil,
			false,
		)
	}
	if contexto.TenantID != "" && !strings.EqualFold(sesion.TenantID, contexto.TenantID) {
		return models.NuevoError(
			"directorio_cambiado",
			"El directorio de la sesión no coincide con el destino preparado.",
			nil,
			false,
		)
	}
	if contexto.CuentaID != "" && sesion.User.Name != "" && !strings.EqualFold(sesion.User.Name, contexto.CuentaID) {
		return models.NuevoError(
			"cuenta_cambiada",
			"La cuenta de Azure CLI cambió después de revisar la operación.",
			nil,
			false,
		)
	}
	return nil
}

func (a *AdaptadorCLI) verificar(ctx context.Context, req models.OperacionRequest) error {
	accionesSinDestino := map[string]bool{"tag": true, "update": true}
	if req.Accion == "delete" {
		return a.verificarEliminacion(ctx, req)
	}
	if req.Contexto.RecursoID == "" && !accionesSinDestino[req.Accion] {
		return models.NuevoError(
			"verificacion_incompleta",
			"Azure aceptó la orden, pero no hay un identificador de recurso para comprobar el resultado.",
			nil,
			true,
		)
	}
	if req.Accion == "scale" {
		plan := req.Nombre
		if req.Parametros["plan-name"] != "" {
			plan = req.Parametros["plan-name"]
		}
		_, err := a.Runner.Ejecutar(ctx, []string{
			"appservice", "plan", "show",
			"--subscription", req.Contexto.SuscripcionID,
			"--resource-group", req.Contexto.Grupo,
			"--name", plan,
			"--output", "json", "--only-show-errors",
		})
		return err
	}
	if req.Familia == "appservice" || req.Familia == "functions" {
		comando := "webapp"
		if req.Familia == "functions" {
			comando = "functionapp"
		}
		args := []string{
			comando, "show",
			"--subscription", req.Contexto.SuscripcionID,
			"--resource-group", req.Contexto.Grupo,
			"--name", req.Nombre,
			"--output", "json", "--only-show-errors",
		}
		if req.Slot != "" {
			args = append(args, "--slot", req.Slot)
		}
		res, err := a.Runner.Ejecutar(ctx, args)
		if err != nil {
			return err
		}
		if req.Accion == "start" || req.Accion == "stop" {
			var sitio struct {
				State string `json:"state"`
			}
			if err := json.Unmarshal(res.Stdout, &sitio); err != nil {
				return models.NuevoError("verificacion_invalida", "No fue posible interpretar el estado final de la aplicación.", err, true)
			}
			esperado := "running"
			if req.Accion == "stop" {
				esperado = "stopped"
			}
			if !strings.EqualFold(sitio.State, esperado) {
				return models.NuevoError(
					"estado_no_confirmado",
					"Azure aceptó la orden, pero el estado solicitado aún no está confirmado.",
					fmt.Errorf("estado actual %q, esperado %q", sitio.State, esperado),
					true,
				)
			}
		}
		return nil
	}
	_, err := a.Runner.Ejecutar(ctx, []string{
		"resource", "show", "--ids", req.Contexto.RecursoID,
		"--subscription", req.Contexto.SuscripcionID,
		"--output", "json", "--only-show-errors",
	})
	return err
}

func (a *AdaptadorCLI) verificarEliminacion(ctx context.Context, req models.OperacionRequest) error {
	args := []string{
		"resource", "list", "--subscription", req.Contexto.SuscripcionID,
		"--resource-group", req.Contexto.Grupo, "--name", req.Nombre,
		"--output", "json", "--only-show-errors",
	}
	if req.Familia == "grupos" {
		args = []string{
			"group", "list", "--subscription", req.Contexto.SuscripcionID,
			"--output", "json", "--only-show-errors",
		}
	}
	res, err := a.Runner.Ejecutar(ctx, args)
	if err != nil {
		return err
	}
	var recursos []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(res.Stdout, &recursos); err != nil {
		return models.NuevoError("verificacion_invalida", "No se pudo comprobar que el recurso se eliminó.", err, true)
	}
	for _, recurso := range recursos {
		if strings.EqualFold(recurso.Name, req.Nombre) {
			return models.NuevoError(
				"eliminacion_no_confirmada",
				"Azure aceptó la orden, pero el destino aún aparece en el inventario.",
				nil,
				true,
			)
		}
	}
	return nil
}

func construirArgs(base []string, req models.OperacionRequest) ([]string, error) {
	args := append([]string(nil), base...)
	args = append(args, "--subscription", req.Contexto.SuscripcionID)
	if req.Contexto.Grupo != "" && req.Familia != "grupos" {
		args = append(args, "--resource-group", req.Contexto.Grupo)
	}
	nombre := req.Nombre
	if req.Accion == "scale" && strings.TrimSpace(req.Parametros["plan-name"]) != "" {
		nombre = strings.TrimSpace(req.Parametros["plan-name"])
	}
	if nombre != "" && !tieneNombre(args) {
		args = append(args, "--name", nombre)
	}
	if req.Slot != "" {
		args = append(args, "--slot", req.Slot)
	}
	claves := make([]string, 0, len(req.Parametros))
	for clave := range req.Parametros {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	for _, clave := range claves {
		claveLimpia := strings.TrimSpace(clave)
		permitidos := parametrosPermitidos(req.Familia, req.Accion)
		claveCanonica := strings.ToLower(claveLimpia)
		if claveCanonica != clave {
			claveCanonica = strings.TrimSpace(strings.ToLower(clave))
		}
		if _, ok := permitidos[claveCanonica]; !ok {
			return nil, models.NuevoError(
				"parametro_no_admitido",
				fmt.Sprintf("El parámetro %q no está admitido para esta acción.", claveCanonica),
				nil,
				false,
			)
		}
		valor := strings.TrimSpace(req.Parametros[clave])
		if valor == "" || strings.ContainsAny(valor, "\r\n\x00") || strings.HasPrefix(valor, "-") {
			return nil, models.NuevoError(
				"parametro_invalido",
				"Uno de los valores seleccionados para la operación no es válido.",
				nil,
				false,
			)
		}
		if claveCanonica == "plan-name" {
			continue
		}
		args = append(args, "--"+claveCanonica, valor)
	}
	args = append(args, "--output", "json", "--only-show-errors")
	return args, nil
}

func parametrosPermitidos(familia, accion string) map[string]bool {
	permitidos := map[string][]string{
		"grupos:create":                 {"location"},
		"grupos:tag":                    {"set", "tags"},
		"appservice:create":             {"location", "plan", "runtime"},
		"appservice:deploy":             {"src-path", "type"},
		"appservice:scale":              {"plan-name", "sku", "number-of-workers"},
		"appservice:slot-swap":          {"target-slot", "action"},
		"appservice:slot-create":        {"configuration-source"},
		"appservice:hostname-add":       {"hostname"},
		"appservice:hostname-delete":    {"hostname"},
		"appservice:restriction-add":    {"rule-name", "priority", "action", "ip-address", "subnet"},
		"appservice:restriction-remove": {"rule-name", "action", "ip-address", "subnet"},
		"functions:create":              {"location", "storage-account", "consumption-plan-location", "runtime", "os-type"},
		"functions:deploy":              {"src"},
		"containerapps:create":          {"location", "environment", "image"},
		"containerapps:update":          {"image", "cpu", "memory", "min-replicas", "max-replicas"},
		"storage:create":                {"location", "sku", "kind"},
		"storage:update":                {"sku", "kind"},
		"vm:create":                     {"location", "image", "size", "admin-username", "ssh-key-values"},
		"network:create":                {"location", "address-prefix", "subnet-name", "subnet-prefix"},
		"network:update":                {"address-prefixes"},
		"keyvault:create":               {"location", "sku", "enable-rbac-authorization"},
		"databases:create":              {"location", "sku-name", "tier", "version", "admin-user"},
		"databases:create-postgres":     {"location", "sku-name", "tier", "version", "admin-user"},
		"databases:create-mysql":        {"location", "sku-name", "tier", "version", "admin-user"},
		"databases:create-sql":          {"location", "admin-user"},
	}
	resultado := map[string]bool{}
	for _, valor := range permitidos[familia+":"+accion] {
		resultado[valor] = true
	}
	return resultado
}

func tieneNombre(args []string) bool {
	for _, arg := range args {
		if arg == "--name" {
			return true
		}
	}
	return false
}

func impactoPredeterminado(req models.OperacionRequest) models.Impacto {
	destructiva := req.Accion == "delete" || req.Accion == "eliminar" || req.Accion == "swap"
	advertencias := []string{}
	if destructiva {
		advertencias = append(advertencias, "Esta acción modifica o elimina el destino de forma irreversible.")
	}
	produccion := strings.Contains(strings.ToLower(req.Contexto.Entorno), "prod") ||
		strings.TrimSpace(req.Slot) == ""
	requiere := ""
	descripcion := fmt.Sprintf("Ejecutar %s sobre el recurso seleccionado.", req.Accion)
	if req.Accion == "delete" && req.Familia == "grupos" {
		requiere = req.Nombre
		descripcion = "Eliminar el grupo y los recursos que contiene."
		advertencias = append(advertencias, "Elimina también todos los recursos del grupo.")
	}
	if strings.TrimSpace(req.ExigirNombre) != "" {
		requiere = strings.TrimSpace(req.ExigirNombre)
	}
	if strings.TrimSpace(req.Contexto.Entorno) == "" ||
		strings.EqualFold(strings.TrimSpace(req.Contexto.Entorno), "sin especificar") {
		produccion = true
		requiere = strings.TrimSpace(req.ExigirNombre)
	}
	return models.Impacto{
		Descripcion:      descripcion,
		Advertencias:     advertencias,
		Destructiva:      destructiva,
		Produccion:       produccion,
		RequiereTexto:    requiere,
		CosteDesconocido: req.Accion == "create",
	}
}

func capacidades(familia string, acciones ...string) []models.Capacidad {
	resultado := make([]models.Capacidad, 0, len(acciones))
	for _, accion := range acciones {
		lectura := strings.HasPrefix(accion, "view-")
		destructiva := accion == "delete" || accion == "slot-delete" || accion == "slot-swap"
		resultado = append(resultado, models.Capacidad{
			Accion: accion, Nombre: nombreCapacidad(familia, accion),
			Escritura: !lectura, Destructiva: destructiva, Disponible: true,
			Confirmacion: func() string {
				if lectura {
					return ""
				}
				return "Confirmación explícita requerida"
			}(),
		})
	}
	return resultado
}

func NuevosAdaptadores(r *Runner) map[string]Adaptador {
	return map[string]Adaptador{
		"grupos": nuevoAdaptador(r, "grupos", map[string][]string{
			"create": {"group", "create"}, "delete": {"group", "delete", "--yes"},
			"tag": {"group", "update"},
		}, "view-summary", "view-costs", "create", "delete", "tag"),
		"appservice": nuevoAdaptador(r, "appservice", map[string][]string{
			"create": {"webapp", "create"}, "start": {"webapp", "start"},
			"stop": {"webapp", "stop"}, "restart": {"webapp", "restart"},
			"deploy": {"webapp", "deploy"}, "delete": {"webapp", "delete"},
			"slot-create":        {"webapp", "deployment", "slot", "create"},
			"slot-delete":        {"webapp", "deployment", "slot", "delete"},
			"slot-swap":          {"webapp", "deployment", "slot", "swap"},
			"hostname-add":       {"webapp", "config", "hostname", "add"},
			"hostname-delete":    {"webapp", "config", "hostname", "delete"},
			"restriction-add":    {"webapp", "config", "access-restriction", "add"},
			"restriction-remove": {"webapp", "config", "access-restriction", "remove"},
			"scale":              {"appservice", "plan", "update"},
		}, "view-summary", "view-files", "view-config", "view-publications",
			"view-logs", "view-metrics", "view-costs", "create", "start", "stop",
			"restart", "deploy", "delete", "slot-create", "slot-delete", "slot-swap",
			"hostname-add", "hostname-delete", "restriction-add", "restriction-remove", "scale"),
		"functions": nuevoAdaptador(r, "functions", map[string][]string{
			"create": {"functionapp", "create"}, "start": {"functionapp", "start"},
			"stop": {"functionapp", "stop"}, "restart": {"functionapp", "restart"},
			"deploy": {"functionapp", "deployment", "source", "config-zip"},
		}, "view-summary", "view-files", "view-config", "view-publications",
			"view-logs", "view-metrics", "view-costs", "create", "start", "stop",
			"restart", "deploy"),
		"containerapps": nuevoAdaptador(r, "containerapps", map[string][]string{
			"create": {"containerapp", "create"}, "restart": {"containerapp", "revision", "restart"},
			"update": {"containerapp", "update"}, "delete": {"containerapp", "delete", "--yes"},
		}, "view-summary", "view-costs", "create", "update", "restart", "delete"),
		"storage": nuevoAdaptador(r, "storage", map[string][]string{
			"create": {"storage", "account", "create"}, "update": {"storage", "account", "update"},
			"delete": {"storage", "account", "delete", "--yes"},
		}, "view-summary", "view-costs", "create", "update", "delete"),
		"vm": nuevoAdaptador(r, "vm", map[string][]string{
			"create": {"vm", "create", "--authentication-type", "ssh"}, "start": {"vm", "start"}, "restart": {"vm", "restart"},
			"stop": {"vm", "stop"}, "deallocate": {"vm", "deallocate"}, "delete": {"vm", "delete", "--yes"},
		}, "view-summary", "view-costs", "create", "start", "restart", "stop",
			"deallocate", "delete"),
		"network": nuevoAdaptador(r, "network", map[string][]string{
			"create": {"network", "vnet", "create"}, "update": {"network", "vnet", "update"},
			"delete": {"network", "vnet", "delete"},
		}, "view-summary", "view-costs", "create", "update", "delete"),
		"keyvault": nuevoAdaptador(r, "keyvault", map[string][]string{
			"create": {"keyvault", "create"}, "update": {"keyvault", "update"},
			"delete": {"keyvault", "delete", "--yes"},
		}, "view-summary", "view-costs", "create", "update", "delete"),
		"databases": nuevoAdaptador(r, "databases", map[string][]string{
			"create":          {"postgres", "flexible-server", "create"},
			"create-postgres": {"postgres", "flexible-server", "create"},
			"create-mysql":    {"mysql", "flexible-server", "create"},
			"create-sql":      {"sql", "server", "create"}, "delete-postgres": {"postgres", "flexible-server", "delete", "--yes"},
		}, "view-summary", "view-costs", "create-postgres", "create-mysql",
			"create-sql", "delete-postgres"),
		"monitor": nuevoAdaptador(r, "monitor", map[string][]string{
			"metrics": {"monitor", "metrics", "list"},
		}, "view-metrics"),
		"costos": nuevoAdaptador(r, "costos", map[string][]string{
			"query": {"costmanagement", "query", "--type", "Usage"},
		}, "view-costs"),
	}
}

func nuevoAdaptador(r *Runner, familia string, comandos map[string][]string, acciones ...string) Adaptador {
	adaptador := &AdaptadorCLI{
		Nombre: familia, Runner: r,
		Leer:    capacidades(familia, acciones...),
		Comando: comandos,
	}
	if familia == "databases" {
		motivo := "La creación de bases de datos está bloqueada porque todavía no existe un canal de entrega de contraseña de una sola vez que conserve y confirme la credencial sin persistirla."
		adaptador.Bloqueadas = map[string]string{
			"create": motivo, "create-postgres": motivo,
			"create-mysql": motivo, "create-sql": motivo,
		}
	}
	return adaptador
}

func normalizarAccionCapacidad(accion string) string {
	return strings.ToLower(strings.TrimSpace(accion))
}

func nombreCapacidad(familia, accion string) string {
	nombres := map[string]string{
		"view-summary": "Ver resumen", "view-files": "Explorar archivos Kudu",
		"view-config": "Ver configuración", "view-publications": "Ver publicaciones",
		"view-logs": "Ver registros", "view-metrics": "Ver métricas",
		"view-costs": "Ver costos", "create": "Crear", "start": "Iniciar",
		"stop": "Detener", "restart": "Reiniciar", "deploy": "Publicar",
		"delete": "Eliminar", "update": "Actualizar configuración", "tag": "Editar etiquetas",
		"slot-create": "Crear ranura", "slot-delete": "Eliminar ranura",
		"slot-swap": "Intercambiar ranuras", "hostname-add": "Añadir dominio",
		"hostname-delete": "Eliminar dominio", "restriction-add": "Añadir restricción",
		"restriction-remove": "Eliminar restricción", "scale": "Escalar",
		"deallocate": "Desasignar", "create-postgres": "Crear PostgreSQL",
		"create-mysql": "Crear MySQL", "create-sql": "Crear Azure SQL",
		"delete-postgres": "Eliminar PostgreSQL",
	}
	if nombre := nombres[accion]; nombre != "" {
		return nombre
	}
	return strings.TrimSpace(familia + " " + accion)
}
