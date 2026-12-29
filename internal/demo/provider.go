// SPDX-License-Identifier: GPL-3.0-only

// Paquete demo ofrece datos ficticios deliberadamente aislados. No construye un
// Runner de Azure CLI y nunca puede alcanzar una suscripción real.
package demo

import (
	"context"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

var contexto = models.ContextoAzure{
	CuentaID: "demo@openaz.local", TenantID: "demo-tenant",
	SuscripcionID: "00000000-0000-0000-0000-000000000001",
	Entorno:       "Demostración",
}

func Contexto() models.ContextoAzure { return contexto }

func Diagnostico() models.DiagnosticoAzure {
	return models.DiagnosticoAzure{
		Disponible: true, Version: "demostración", Demostracion: true,
	}
}

func Cuentas() []models.Cuenta {
	return []models.Cuenta{{
		ID: contexto.CuentaID, Nombre: "OpenAz (demostración)",
		TenantID: contexto.TenantID, Predeterminada: true, Estado: "Demo",
	}}
}

func Metricas(req models.UIMetricsRequest) models.UIMetricSeries {
	base := 24.0
	unidad := "solicitudes"
	if req.Metric == "memory" {
		base, unidad = 48, "%"
	} else if req.Metric == "cpu" {
		unidad = "%"
	} else if req.Metric == "errors" {
		base, unidad = 3, "errores"
	}
	return models.UIMetricSeries{
		Unit: unidad, Points: []models.UIMetricPoint{
			{Label: "10:00", Value: base + 1},
			{Label: "10:15", Value: base - 2},
			{Label: "10:30", Value: base + 3},
			{Label: "10:45", Value: base},
			{Label: "11:00", Value: base + 1},
		},
		UpdatedAt: time.Now().UTC(),
	}
}

func Costes(contexto models.UIResourceContext) models.UICostSummary {
	actual, anterior, prevision := 184.32, 201.17, 179.40
	return models.UICostSummary{
		Currency: "EUR", Current: &actual, Previous: &anterior, Forecast: &prevision,
		UpdatedAt: time.Now().UTC(), Groups: []models.UICostGroup{
			{Name: contexto.ResourceGroup, Amount: actual},
		},
	}
}

func Registros(models.UIResourceContext) []models.UILogEntry {
	return []models.UILogEntry{{
		Time: time.Now().UTC().Format(time.RFC3339), Level: "info",
		Message: "Registros de demostración. Azure no fue consultado.",
	}}
}

func Suscripciones() []models.Suscripcion {
	return []models.Suscripcion{{
		ID: contexto.SuscripcionID, Nombre: "Suscripción de prueba",
		TenantID: contexto.TenantID, CuentaID: contexto.CuentaID,
		Estado: "Demo", Predeterminada: true, Entorno: "Demostración",
	}}
}

func Recursos(req models.PaginaRequest) models.Pagina[models.Recurso] {
	todos := []models.Recurso{
		{
			Contexto: contexto, ID: "/subscriptions/" + contexto.SuscripcionID + "/resourceGroups/rg-amaalquilar",
			Nombre: "rg-amaalquilar", Tipo: "Microsoft.Resources/resourceGroups",
			Grupo: "rg-amaalquilar", Ubicacion: "westeurope", Estado: "Sin errores",
		},
		{
			Contexto: contexto, ID: "/subscriptions/" + contexto.SuscripcionID + "/resourceGroups/rg-amaalquilar/providers/Microsoft.Web/sites/amaalquilar-api",
			Nombre: "amaalquilar-api", Tipo: "Microsoft.Web/sites", Kind: "app,linux",
			Grupo: "rg-amaalquilar", Ubicacion: "West Europe",
			URL: "https://amaalquilar-api.example.invalid", Estado: "En ejecución",
		},
	}
	if req.Busqueda != "" {
		q := strings.ToLower(req.Busqueda)
		filtrados := todos[:0]
		for _, recurso := range todos {
			if strings.Contains(strings.ToLower(recurso.Nombre+" "+recurso.Tipo), q) {
				filtrados = append(filtrados, recurso)
			}
		}
		todos = filtrados
	}
	return models.Pagina[models.Recurso]{Elementos: todos, Total: len(todos)}
}

type Adaptador struct {
	Retardo time.Duration
}

func (a *Adaptador) Familia() string { return "demo" }
func (a *Adaptador) Capacidades() []models.Capacidad {
	return []models.Capacidad{{Accion: "simular", Nombre: "Simular operación", Disponible: true}}
}
func (a *Adaptador) Listar(context.Context, models.ContextoAzure, models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	return Recursos(models.PaginaRequest{}), nil
}
func (a *Adaptador) Preparar(req models.OperacionRequest) (models.Impacto, []string, error) {
	return models.Impacto{
		Descripcion:  "Simular una operación sin acceder a Azure.",
		Advertencias: []string{"Modo de demostración: no se modifica ningún recurso real."},
	}, []string{"version", "--output", "json"}, nil
}
func (a *Adaptador) Ejecutar(ctx context.Context, req models.OperacionRequest) error {
	retardo := a.Retardo
	if retardo <= 0 {
		retardo = 50 * time.Millisecond
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(retardo):
		return nil
	}
}
