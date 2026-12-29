// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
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

type AdaptadorCLI struct {
	Nombre  string
	Runner  *Runner
	Leer    []models.Capacidad
	Comando map[string][]string
}

func (a *AdaptadorCLI) Familia() string { return a.Nombre }
func (a *AdaptadorCLI) Capacidades() []models.Capacidad {
	return append([]models.Capacidad(nil), a.Leer...)
}

func (a *AdaptadorCLI) Listar(ctx context.Context, c models.ContextoAzure, req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	cliente := NuevoCliente(a.Runner)
	return cliente.Recursos(ctx, req)
}

func (a *AdaptadorCLI) Preparar(req models.OperacionRequest) (models.Impacto, []string, error) {
	base, ok := a.Comando[req.Accion]
	if !ok {
		return models.Impacto{}, nil, models.NuevoError(
			"accion_no_admitida",
			"La acción no está admitida para este tipo de recurso.",
			nil,
			false,
		)
	}
	args := construirArgs(base, req)
	impacto := impactoPredeterminado(req)
	return impacto, args, nil
}

func (a *AdaptadorCLI) Ejecutar(ctx context.Context, req models.OperacionRequest) error {
	_, args, err := a.Preparar(req)
	if err != nil {
		return err
	}
	_, err = a.Runner.Ejecutar(ctx, args)
	return err
}

func construirArgs(base []string, req models.OperacionRequest) []string {
	args := append([]string(nil), base...)
	args = append(args, "--subscription", req.Contexto.SuscripcionID)
	if req.Contexto.Grupo != "" {
		args = append(args, "--resource-group", req.Contexto.Grupo)
	}
	if req.Nombre != "" && !tieneNombre(args) {
		args = append(args, "--name", req.Nombre)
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
		if claveLimpia == "" || strings.HasPrefix(claveLimpia, "-") {
			continue
		}
		args = append(args, "--"+claveLimpia, req.Parametros[clave])
	}
	args = append(args, "--output", "json", "--only-show-errors")
	return args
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
	return models.Impacto{
		Descripcion:      descripcion,
		Advertencias:     advertencias,
		Destructiva:      destructiva,
		Produccion:       produccion,
		RequiereTexto:    requiere,
		CosteDesconocido: req.Accion == "create",
	}
}

func capacidades(prefix string, acciones ...string) []models.Capacidad {
	resultado := make([]models.Capacidad, 0, len(acciones))
	for _, accion := range acciones {
		destructiva := accion == "eliminar" || accion == "delete" || accion == "intercambiar"
		resultado = append(resultado, models.Capacidad{
			Accion: accion, Nombre: strings.TrimSpace(prefix + " " + accion),
			Escritura: true, Destructiva: destructiva, Disponible: true,
			Confirmacion: "Confirmación explícita requerida",
		})
	}
	return resultado
}

func NuevosAdaptadores(r *Runner) map[string]Adaptador {
	return map[string]Adaptador{
		"grupos": nuevoAdaptador(r, "grupos", map[string][]string{
			"create": {"group", "create"}, "delete": {"group", "delete", "--yes"},
			"tag": {"group", "update"},
		}, "crear", "eliminar", "etiquetar"),
		"appservice": nuevoAdaptador(r, "appservice", map[string][]string{
			"create": {"webapp", "create"}, "start": {"webapp", "start"},
			"stop": {"webapp", "stop"}, "restart": {"webapp", "restart"},
			"deploy": {"webapp", "deploy"}, "delete": {"webapp", "delete"},
		}, "crear", "iniciar", "detener", "reiniciar", "publicar", "eliminar"),
		"functions": nuevoAdaptador(r, "functions", map[string][]string{
			"create": {"functionapp", "create"}, "start": {"functionapp", "start"},
			"stop": {"functionapp", "stop"}, "restart": {"functionapp", "restart"},
			"deploy": {"functionapp", "deployment", "source", "config-zip"},
		}, "crear", "iniciar", "detener", "reiniciar", "publicar"),
		"containerapps": nuevoAdaptador(r, "containerapps", map[string][]string{
			"create": {"containerapp", "create"}, "restart": {"containerapp", "revision", "restart"},
			"update": {"containerapp", "update"}, "delete": {"containerapp", "delete", "--yes"},
		}, "crear", "actualizar", "reiniciar", "eliminar"),
		"storage": nuevoAdaptador(r, "storage", map[string][]string{
			"create": {"storage", "account", "create"}, "update": {"storage", "account", "update"},
			"delete": {"storage", "account", "delete", "--yes"},
		}, "crear", "actualizar", "eliminar"),
		"vm": nuevoAdaptador(r, "vm", map[string][]string{
			"create": {"vm", "create"}, "start": {"vm", "start"}, "restart": {"vm", "restart"},
			"stop": {"vm", "stop"}, "deallocate": {"vm", "deallocate"}, "delete": {"vm", "delete", "--yes"},
		}, "crear", "iniciar", "reiniciar", "detener", "desasignar", "eliminar"),
		"network": nuevoAdaptador(r, "network", map[string][]string{
			"create": {"network", "vnet", "create"}, "update": {"network", "vnet", "update"},
			"delete": {"network", "vnet", "delete"},
		}, "crear", "actualizar", "eliminar"),
		"keyvault": nuevoAdaptador(r, "keyvault", map[string][]string{
			"create": {"keyvault", "create"}, "update": {"keyvault", "update"},
			"delete": {"keyvault", "delete", "--yes"},
		}, "crear", "actualizar", "eliminar"),
		"databases": nuevoAdaptador(r, "databases", map[string][]string{
			"create-postgres": {"postgres", "flexible-server", "create"},
			"create-mysql":    {"mysql", "flexible-server", "create"},
			"create-sql":      {"sql", "server", "create"}, "delete-postgres": {"postgres", "flexible-server", "delete", "--yes"},
		}, "crear-postgresql", "crear-mysql", "crear-sql", "eliminar"),
		"monitor": nuevoAdaptador(r, "monitor", map[string][]string{
			"metrics": {"monitor", "metrics", "list"},
		}, "consultar"),
		"costos": nuevoAdaptador(r, "costos", map[string][]string{
			"query": {"costmanagement", "query", "--type", "Usage"},
		}, "consultar"),
	}
}

func nuevoAdaptador(r *Runner, familia string, comandos map[string][]string, acciones ...string) Adaptador {
	return &AdaptadorCLI{
		Nombre: familia, Runner: r,
		Leer:    capacidades(familia, acciones...),
		Comando: comandos,
	}
}
