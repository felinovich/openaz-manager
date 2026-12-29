// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/felinovich/openaz-manager/internal/models"
)

type Cliente struct {
	Runner *Runner
}

func NuevoCliente(r *Runner) *Cliente {
	return &Cliente{Runner: r}
}

func (c *Cliente) Diagnostico(ctx context.Context) models.DiagnosticoAzure {
	if c == nil || c.Runner == nil {
		p := models.NuevoError("az_no_encontrado", "No se encontró Azure CLI.", nil, false).Problema
		return models.DiagnosticoAzure{Problema: &p}
	}
	var version struct {
		AzureCLI        string            `json:"azure-cli"`
		Actualizaciones map[string]string `json:"updates"`
	}
	res, err := c.Runner.Ejecutar(ctx, []string{"version", "--output", "json", "--only-show-errors"})
	if err != nil {
		p := models.ComoProblema(err)
		return models.DiagnosticoAzure{Disponible: false, Ruta: c.Runner.Ejecutable.Ruta, Problema: &p}
	}
	if err := json.Unmarshal(res.Stdout, &version); err != nil {
		p := models.NuevoError("az_version_invalida", "No se pudo interpretar la versión de Azure CLI.", err, false).Problema
		return models.DiagnosticoAzure{Problema: &p, Ruta: c.Runner.Ejecutable.Ruta}
	}
	actualizaciones := make([]string, 0, len(version.Actualizaciones))
	for nombre, estado := range version.Actualizaciones {
		actualizaciones = append(actualizaciones, nombre+": "+estado)
	}
	return models.DiagnosticoAzure{
		Disponible:      true,
		Ruta:            c.Runner.Ejecutable.Ruta,
		Version:         version.AzureCLI,
		Actualizaciones: actualizaciones,
	}
}

func (c *Cliente) Cuentas(ctx context.Context) ([]models.Cuenta, error) {
	var crudas []struct {
		Name string `json:"name"`
		User struct {
			Name string `json:"name"`
		} `json:"user"`
		TenantID     string `json:"tenantId"`
		HomeTenantID string `json:"homeTenantId"`
		IsDefault    bool   `json:"isDefault"`
		State        string `json:"state"`
	}
	if err := c.Runner.JSON(ctx, []string{
		"account", "list", "--all", "--output", "json", "--only-show-errors",
	}, &crudas); err != nil {
		return nil, err
	}
	cuentas := make([]models.Cuenta, 0, len(crudas))
	porID := map[string]bool{}
	for _, cruda := range crudas {
		tenant := cruda.TenantID
		if tenant == "" {
			tenant = cruda.HomeTenantID
		}
		id := cruda.User.Name + "@" + tenant
		if id == "@" || porID[id] {
			continue
		}
		porID[id] = true
		nombre := cruda.User.Name
		if nombre == "" {
			nombre = cruda.Name
		}
		cuentas = append(cuentas, models.Cuenta{
			ID: id, Nombre: nombre, TenantID: tenant,
			Predeterminada: cruda.IsDefault, Estado: cruda.State,
		})
	}
	return cuentas, nil
}

func (c *Cliente) Suscripciones(ctx context.Context, req models.PaginaRequest) (models.Pagina[models.Suscripcion], error) {
	var crudas []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		TenantID string `json:"tenantId"`
		User     struct {
			Name string `json:"name"`
		} `json:"user"`
		State           string `json:"state"`
		IsDefault       bool   `json:"isDefault"`
		EnvironmentName string `json:"environmentName"`
	}
	if err := c.Runner.JSON(ctx, []string{
		"account", "list", "--all", "--output", "json", "--only-show-errors",
	}, &crudas); err != nil {
		return models.Pagina[models.Suscripcion]{}, err
	}
	inicio := decodificarContinuacion(req.Continuacion)
	busqueda := strings.ToLower(strings.TrimSpace(req.Busqueda))
	todas := make([]models.Suscripcion, 0, len(crudas))
	for _, s := range crudas {
		if busqueda != "" && !strings.Contains(strings.ToLower(s.Name+" "+s.ID), busqueda) {
			continue
		}
		todas = append(todas, models.Suscripcion{
			ID: s.ID, Nombre: s.Name, TenantID: s.TenantID,
			CuentaID: s.User.Name + "@" + s.TenantID, Estado: s.State,
			Predeterminada: s.IsDefault, Entorno: s.EnvironmentName,
		})
	}
	return paginar(todas, inicio, req.Limite), nil
}

func (c *Cliente) Recursos(ctx context.Context, req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	args := []string{"resource", "list", "--subscription", req.SuscripcionID, "--output", "json", "--only-show-errors"}
	if req.Grupo != "" {
		args = append(args, "--resource-group", req.Grupo)
	}
	var crudos []struct {
		ID            string            `json:"id"`
		Name          string            `json:"name"`
		Type          string            `json:"type"`
		Location      string            `json:"location"`
		ResourceGroup string            `json:"resourceGroup"`
		Kind          string            `json:"kind"`
		Tags          map[string]string `json:"tags"`
		ChangedTime   *string           `json:"changedTime"`
	}
	if err := c.Runner.JSON(ctx, args, &crudos); err != nil {
		return models.Pagina[models.Recurso]{}, err
	}
	busqueda := strings.ToLower(strings.TrimSpace(req.Busqueda))
	todos := make([]models.Recurso, 0, len(crudos))
	for _, r := range crudos {
		if busqueda != "" && !strings.Contains(strings.ToLower(r.Name+" "+r.Type+" "+r.ResourceGroup), busqueda) {
			continue
		}
		todos = append(todos, models.Recurso{
			ID: r.ID, Nombre: r.Name, Tipo: r.Type, Grupo: r.ResourceGroup,
			Ubicacion: r.Location, Kind: r.Kind, Etiquetas: r.Tags,
			Contexto: models.ContextoAzure{SuscripcionID: req.SuscripcionID, Grupo: r.ResourceGroup, RecursoID: r.ID},
		})
	}
	return paginar(todos, decodificarContinuacion(req.Continuacion), req.Limite), nil
}

func (c *Cliente) Grupos(ctx context.Context, req models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	var crudos []struct {
		ID       string            `json:"id"`
		Name     string            `json:"name"`
		Location string            `json:"location"`
		Tags     map[string]string `json:"tags"`
	}
	if err := c.Runner.JSON(ctx, []string{
		"group", "list", "--subscription", req.SuscripcionID, "--output", "json", "--only-show-errors",
	}, &crudos); err != nil {
		return models.Pagina[models.Recurso]{}, err
	}
	todos := make([]models.Recurso, 0, len(crudos))
	for _, g := range crudos {
		todos = append(todos, models.Recurso{
			ID: g.ID, Nombre: g.Name, Tipo: "Microsoft.Resources/resourceGroups",
			Grupo: g.Name, Ubicacion: g.Location, Etiquetas: g.Tags,
			Contexto: models.ContextoAzure{SuscripcionID: req.SuscripcionID, Grupo: g.Name, RecursoID: g.ID},
		})
	}
	return paginar(todos, decodificarContinuacion(req.Continuacion), req.Limite), nil
}

func (c *Cliente) Recurso(ctx context.Context, contexto models.ContextoAzure) (models.Recurso, error) {
	if err := contexto.Validar(); err != nil {
		return models.Recurso{}, err
	}
	if contexto.RecursoID == "" {
		return models.Recurso{}, models.NuevoError("recurso_incompleto", "Selecciona un recurso.", nil, false)
	}
	var r struct {
		ID            string            `json:"id"`
		Name          string            `json:"name"`
		Type          string            `json:"type"`
		Location      string            `json:"location"`
		ResourceGroup string            `json:"resourceGroup"`
		Kind          string            `json:"kind"`
		Tags          map[string]string `json:"tags"`
	}
	err := c.Runner.JSON(ctx, []string{
		"resource", "show", "--ids", contexto.RecursoID, "--subscription", contexto.SuscripcionID,
		"--output", "json", "--only-show-errors",
	}, &r)
	if err != nil {
		return models.Recurso{}, err
	}
	return models.Recurso{
		Contexto: contexto, ID: r.ID, Nombre: r.Name, Tipo: r.Type, Ubicacion: r.Location,
		Grupo: r.ResourceGroup, Kind: r.Kind, Etiquetas: r.Tags,
	}, nil
}

func paginar[T any](elementos []T, inicio, limite int) models.Pagina[T] {
	if inicio < 0 || inicio > len(elementos) {
		inicio = 0
	}
	if limite <= 0 || limite > 200 {
		limite = 100
	}
	fin := inicio + limite
	if fin > len(elementos) {
		fin = len(elementos)
	}
	continuacion := ""
	if fin < len(elementos) {
		continuacion = codificarContinuacion(fin)
	}
	copia := append([]T(nil), elementos[inicio:fin]...)
	return models.Pagina[T]{Elementos: copia, Continuacion: continuacion, Total: len(elementos)}
}

func codificarContinuacion(pos int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(pos)))
}

func decodificarContinuacion(token string) int {
	if token == "" {
		return 0
	}
	datos, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0
	}
	pos, err := strconv.Atoi(string(datos))
	if err != nil || pos < 0 {
		return 0
	}
	return pos
}

func (c *Cliente) VersionString() string {
	if c == nil || c.Runner == nil {
		return fmt.Sprintf("%s", "no disponible")
	}
	return c.Runner.Ejecutable.Nombre
}
