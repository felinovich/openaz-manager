// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

func (c *Cliente) MetricasUI(ctx context.Context, req models.UIMetricsRequest) (models.UIMetricSeries, error) {
	if err := req.Context.Azure().Validar(); err != nil {
		return models.UIMetricSeries{}, err
	}
	metrica, intervalo, desde := parametrosMetrica(req.Metric, req.Range)
	hasta := time.Now().UTC()
	var respuesta struct {
		Value []struct {
			Name struct {
				Valor string `json:"value"`
			} `json:"name"`
			Unit       string `json:"unit"`
			TimeSeries []struct {
				Data []struct {
					TimeStamp string   `json:"timeStamp"`
					Average   *float64 `json:"average"`
					Maximum   *float64 `json:"maximum"`
					Total     *float64 `json:"total"`
				} `json:"data"`
			} `json:"timeseries"`
		} `json:"value"`
	}
	err := c.Runner.JSON(ctx, []string{
		"monitor", "metrics", "list",
		"--resource", req.Context.ResourceID,
		"--metric", metrica,
		"--aggregation", "Average", "Total",
		"--interval", intervalo,
		"--start-time", desde.Format(time.RFC3339),
		"--end-time", hasta.Format(time.RFC3339),
		"--subscription", req.Context.SubscriptionID,
		"--output", "json", "--only-show-errors",
	}, &respuesta)
	if err != nil {
		return models.UIMetricSeries{}, err
	}
	serie := models.UIMetricSeries{
		Unit: unidadUI(metrica, req.Metric), Points: []models.UIMetricPoint{},
		UpdatedAt: hasta,
	}
	if len(respuesta.Value) == 0 {
		return serie, nil
	}
	serie.Unit = unidadUI(respuesta.Value[0].Unit, req.Metric)
	for _, serieCruda := range respuesta.Value {
		for _, serieTiempo := range serieCruda.TimeSeries {
			for _, dato := range serieTiempo.Data {
				valor := dato.Average
				if valor == nil {
					valor = dato.Total
				}
				if valor == nil {
					valor = dato.Maximum
				}
				if valor == nil {
					continue
				}
				fecha, errorFecha := time.Parse(time.RFC3339, dato.TimeStamp)
				etiqueta := dato.TimeStamp
				if errorFecha == nil {
					etiqueta = fecha.Local().Format("15:04")
				}
				serie.Points = append(serie.Points, models.UIMetricPoint{Label: etiqueta, Value: *valor})
			}
		}
	}
	return serie, nil
}

func (c *Cliente) CostesUI(ctx context.Context, contexto models.UIResourceContext) (models.UICostSummary, error) {
	azContexto := contexto.Azure()
	if err := azContexto.Validar(); err != nil {
		return models.UICostSummary{}, err
	}
	hasta := time.Now().UTC()
	desde := time.Date(hasta.Year(), hasta.Month()-1, 1, 0, 0, 0, 0, time.UTC)
	dataset := map[string]any{
		"granularity": "Monthly",
		"aggregation": map[string]any{
			"costeTotal": map[string]string{"name": "Cost", "function": "Sum"},
		},
		"grouping": []map[string]string{
			{"type": "Dimension", "name": "ResourceGroupName"},
		},
	}
	if strings.TrimSpace(contexto.ResourceGroup) != "" {
		dataset["filter"] = map[string]any{
			"dimensions": map[string]any{
				"name": "ResourceGroupName", "operator": "In", "values": []string{contexto.ResourceGroup},
			},
		}
	}
	cuerpo := map[string]any{
		"type":      "ActualCost",
		"timeframe": "Custom",
		"timePeriod": map[string]string{
			"from": desde.Format("2006-01-02"),
			"to":   hasta.Format("2006-01-02"),
		},
		"dataset": dataset,
	}
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return models.UICostSummary{}, err
	}
	cloud, err := nubeActiva(ctx, c.Runner)
	if err != nil {
		return models.UICostSummary{}, err
	}
	endpoint, err := endpointResourceManager(cloud, fmt.Sprintf(
		"subscriptions/%s/providers/Microsoft.CostManagement/query?api-version=2024-08-01",
		contexto.SubscriptionID,
	))
	if err != nil {
		return models.UICostSummary{}, err
	}
	var respuesta struct {
		Properties struct {
			Columns []struct {
				Name string `json:"name"`
			} `json:"columns"`
			Rows [][]any `json:"rows"`
		} `json:"properties"`
		Columns []struct {
			Name string `json:"name"`
		} `json:"columns"`
		Rows [][]any `json:"rows"`
	}
	err = c.Runner.JSONConEntrada(ctx, []string{
		"rest", "--method", "post", "--url", endpoint, "--body", "@-",
		"--subscription", contexto.SubscriptionID, "--output", "json", "--only-show-errors",
	}, bytes.NewReader(datos), &respuesta)
	if err != nil {
		return models.UICostSummary{}, err
	}
	columnas, filas := respuesta.Properties.Columns, respuesta.Properties.Rows
	if len(columnas) == 0 {
		columnas = respuesta.Columns
	}
	if len(filas) == 0 {
		filas = respuesta.Rows
	}
	indices := map[string]int{}
	for indice, columna := range columnas {
		indices[strings.ToLower(columna.Name)] = indice
	}
	indiceCoste := buscarIndice(indices, "cost", "pretaxcost", "usagecost", "costetotal")
	indiceGrupo := buscarIndice(indices, "resourcegroupname")
	indiceFecha := buscarIndice(indices, "billingperiod", "month", "usagedate")
	indiceMoneda := buscarIndice(indices, "currency")
	resultado := models.UICostSummary{Currency: "", UpdatedAt: hasta, Groups: []models.UICostGroup{}}
	periodos := map[string]float64{}
	grupos := map[string]float64{}
	for _, fila := range filas {
		coste, costeOK := numeroFila(fila, indiceCoste)
		if !costeOK {
			continue
		}
		periodo := textoFila(fila, indiceFecha)
		grupo := textoFila(fila, indiceGrupo)
		if periodo == "" {
			periodo = hasta.Format("2006-01")
		}
		periodos[periodo[:min(7, len(periodo))]] += coste
		if grupo != "" {
			grupos[grupo] += coste
		}
		if resultado.Currency == "" {
			resultado.Currency = textoFila(fila, indiceMoneda)
		}
	}
	if actual, ok := periodos[hasta.Format("2006-01")]; ok {
		resultado.Current = &actual
	}
	anteriorFecha := hasta.AddDate(0, -1, 0).Format("2006-01")
	if anterior, ok := periodos[anteriorFecha]; ok {
		resultado.Previous = &anterior
	}
	for nombre, importe := range grupos {
		resultado.Groups = append(resultado.Groups, models.UICostGroup{Name: nombre, Amount: importe})
	}
	return resultado, nil
}

func (c *Cliente) RegistrosUI(ctx context.Context, contexto models.UIResourceContext) ([]models.UILogEntry, error) {
	familia, err := ClasificarContexto(contexto.Azure())
	if err != nil {
		return nil, err
	}
	comando := []string{}
	switch familia {
	case "appservice":
		comando = []string{"webapp"}
	case "functions":
		comando = []string{"functionapp"}
	default:
		return []models.UILogEntry{}, nil
	}

	comando = append(comando,
		"log", "deployment", "list",
		"--subscription", contexto.SubscriptionID,
		"--resource-group", contexto.ResourceGroup,
		"--name", ultimoID(contexto.ResourceID),
		"--output", "json", "--only-show-errors",
	)
	var crudos []struct {
		ID          string `json:"id"`
		Status      string `json:"status"`
		Message     string `json:"message"`
		ReceivedAt  string `json:"received_time"`
		StartedAt   string `json:"start_time"`
		CompletedAt string `json:"end_time"`
	}
	if err := c.Runner.JSON(ctx, comando, &crudos); err != nil {
		return nil, err
	}
	resultado := make([]models.UILogEntry, 0, len(crudos))
	for _, entrada := range crudos {
		fecha := entrada.CompletedAt
		if fecha == "" {
			fecha = entrada.StartedAt
		}
		if fecha == "" {
			fecha = entrada.ReceivedAt
		}
		nivel := "info"
		switch strings.ToLower(entrada.Status) {
		case "failed", "error":
			nivel = "error"
		case "building", "pending", "progressing":
			nivel = "warning"
		}
		mensaje := entrada.Message
		if mensaje == "" {
			mensaje = fmt.Sprintf("Despliegue %s: %s", entrada.ID, entrada.Status)
		}
		resultado = append(resultado, models.UILogEntry{Time: fecha, Level: nivel, Message: models.Depurar(mensaje)})
	}
	return resultado, nil
}

func (c *Cliente) ConsultaSegura(ctx context.Context, req models.UIQueryRequest) (models.UIQueryResult, error) {
	args := []string{}
	switch req.Query {
	case "account-show":
		args = []string{"account", "show", "--subscription", req.Context.SubscriptionID, "--output", "json", "--only-show-errors"}
	case "resource-show":
		if err := req.Context.Azure().Validar(); err != nil {
			return models.UIQueryResult{}, err
		}
		args = []string{
			"resource", "show", "--ids", req.Context.ResourceID,
			"--subscription", req.Context.SubscriptionID, "--output", "json", "--only-show-errors",
		}
	case "webapp-show":
		if err := req.Context.Azure().Validar(); err != nil {
			return models.UIQueryResult{}, err
		}
		familia, err := ClasificarContexto(req.Context.Azure())
		if err != nil {
			return models.UIQueryResult{}, err
		}
		comando := "webapp"
		if familia == "functions" {
			comando = "functionapp"
		} else if familia != "appservice" {
			return models.UIQueryResult{}, models.NuevoError(
				"consulta_no_admitida",
				"La consulta seleccionada requiere un recurso App Service o Functions.",
				nil,
				false,
			)
		}
		args = []string{
			comando, "show", "--subscription", req.Context.SubscriptionID,
			"--resource-group", req.Context.ResourceGroup, "--name", nombreApp(req.Context.ResourceID),
			"--output", "json", "--only-show-errors",
		}
		if ranura := ranuraApp(req.Context.ResourceID); ranura != "" {
			args = append(args, "--slot", ranura)
		}
	default:
		return models.UIQueryResult{}, models.NuevoError(
			"consulta_no_admitida", "Esta consulta segura no está admitida.", nil, false)
	}
	resultado, err := c.Runner.Ejecutar(ctx, args)
	if err != nil {
		return models.UIQueryResult{}, err
	}
	return models.UIQueryResult{
		Command: ComandoVisible(args),
		Output:  models.Depurar(string(resultado.Stdout)),
	}, nil
}

func parametrosMetrica(metrica, rango string) (string, string, time.Time) {
	ahora := time.Now().UTC()
	nombre, duracion, intervalo := "Requests", time.Hour, "PT5M"
	switch metrica {
	case "cpu":
		nombre = "CpuPercentage"
	case "memory":
		nombre = "MemoryWorkingSet"
	case "errors":
		nombre = "Http5xx"
	}
	switch rango {
	case "24h":
		duracion, intervalo = 24*time.Hour, "PT15M"
	case "7d":
		duracion, intervalo = 7*24*time.Hour, "PT1H"
	case "30d":
		duracion, intervalo = 30*24*time.Hour, "PT6H"
	}
	return nombre, intervalo, ahora.Add(-duracion)
}

func unidadUI(unidad, metrica string) string {
	normalizada := strings.ToLower(unidad)
	if strings.Contains(normalizada, "percent") || metrica == "cpu" {
		return "%"
	}
	if metrica == "memory" {
		return "bytes"
	}
	if metrica == "errors" {
		return "errores"
	}
	return "solicitudes"
}

func buscarIndice(indices map[string]int, nombres ...string) int {
	for _, nombre := range nombres {
		if indice, ok := indices[strings.ToLower(nombre)]; ok {
			return indice
		}
	}
	return -1
}

func numeroFila(fila []any, indice int) (float64, bool) {
	if indice < 0 || indice >= len(fila) {
		return 0, false
	}
	switch valor := fila[indice].(type) {
	case float64:
		return valor, true
	case int:
		return float64(valor), true
	case string:
		decimal, err := strconv.ParseFloat(valor, 64)
		return decimal, err == nil
	default:
		return 0, false
	}
}

func textoFila(fila []any, indice int) string {
	if indice < 0 || indice >= len(fila) {
		return ""
	}
	return fmt.Sprint(fila[indice])
}

func ultimoID(id string) string {
	partes := strings.Split(strings.Trim(id, "/"), "/")
	return partes[len(partes)-1]
}
