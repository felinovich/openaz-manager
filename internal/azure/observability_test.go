// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felinovich/openaz-manager/internal/models"
)

func TestObservabilidadLeeRespuestasLocalesSinAzure(t *testing.T) {
	ruta := falsoAz(t, `
printf '%s\n' "$@" > "$OPENAZ_ARGS"
case "$1" in
  cloud) printf '{"name":"AzureCloud","endpoints":{"resourceManager":"https://management.azure.com/"}}' ;;
  monitor) cat "$OPENAZ_METRICAS" ;;
  rest) cat "$OPENAZ_COSTES" ;;
  webapp) cat "$OPENAZ_LOGS" ;;
  resource) printf '{"id":"demo","sinSecretos":true}' ;;
  *) exit 2 ;;
esac`)
	raiz := filepath.Dir(ruta)
	metricas := filepath.Join(raiz, "metricas.json")
	costes := filepath.Join(raiz, "costes.json")
	registros := filepath.Join(raiz, "registros.json")
	args := filepath.Join(raiz, "args.txt")
	archivos := map[string]string{
		metricas:  `{"value":[{"name":{"value":"CpuPercentage"},"unit":"Percent","timeseries":[{"data":[{"timeStamp":"2026-12-28T20:00:00Z","average":24.5},{"timeStamp":"2026-12-28T20:05:00Z","average":null}]}]}]}`,
		costes:    `{"properties":{"columns":[{"name":"Cost"},{"name":"BillingPeriod"},{"name":"ResourceGroupName"},{"name":"Currency"}],"rows":[[42.5,"2026-12-01","rg-prueba","EUR"]]}}`,
		registros: `[{"id":"123","status":"failed","message":"Error depurado","start_time":"2026-12-28T20:00:00Z"}]`,
	}
	for nombre, contenido := range archivos {
		if err := os.WriteFile(nombre, []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}

	cliente := NuevoCliente(NuevoRunner(Ejecutable{Ruta: ruta}))
	cliente.Runner.Entorno = []string{
		"OPENAZ_METRICAS=" + metricas,
		"OPENAZ_COSTES=" + costes,
		"OPENAZ_LOGS=" + registros,
		"OPENAZ_ARGS=" + args,
	}
	contexto := models.UIResourceContext{
		Account: "prueba", Tenant: "tenant", Subscription: "Prueba", SubscriptionID: "sub-prueba",
		ResourceGroup: "rg-prueba",
		ResourceID:    "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba",
		ResourceType:  "Microsoft.Web/sites",
		ResourceKind:  "app,linux",
		Environment:   "Pruebas",
	}

	serie, err := cliente.MetricasUI(context.Background(), models.UIMetricsRequest{
		Context: contexto, Metric: "cpu", Range: "1h",
	})
	if err != nil {
		t.Fatal(err)
	}
	if serie.Unit != "%" || len(serie.Points) != 1 || serie.Points[0].Value != 24.5 {
		t.Fatalf("métrica no convertida: %#v", serie)
	}
	argumentos, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(argumentos)
	if !strings.Contains(texto, "monitor\nmetrics\nlist") || !strings.Contains(texto, "--resource\n"+contexto.ResourceID) {
		t.Fatalf("consulta de métricas sin contexto completo: %s", texto)
	}

	coste, err := cliente.CostesUI(context.Background(), contexto)
	if err != nil {
		t.Fatal(err)
	}
	if coste.Currency != "EUR" || coste.Current == nil || *coste.Current != 42.5 ||
		len(coste.Groups) != 1 || coste.Groups[0].Name != "rg-prueba" {
		t.Fatalf("coste no convertido: %#v", coste)
	}

	logs, err := cliente.RegistrosUI(context.Background(), contexto)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Level != "error" || logs[0].Message != "Error depurado" {
		t.Fatalf("registros no convertidos: %#v", logs)
	}

	consulta, err := cliente.ConsultaSegura(context.Background(), models.UIQueryRequest{
		Context: contexto, Query: "resource-show",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(consulta.Command, "az resource show --ids "+contexto.ResourceID) ||
		!strings.Contains(consulta.Output, `"sinSecretos":true`) {
		t.Fatalf("consulta segura incorrecta: %#v", consulta)
	}
	if _, err := cliente.ConsultaSegura(context.Background(), models.UIQueryRequest{
		Context: contexto, Query: "rm -rf /",
	}); err == nil {
		t.Fatal("se admitió una consulta arbitraria")
	}
}

func TestCostesUsanResourceManagerValidadoDeLaNube(t *testing.T) {
	ruta := falsoAz(t, `
printf '%s\n' "$@" > "$OPENAZ_ARGS"
case "$1" in
  cloud) cat "$OPENAZ_CLOUD" ;;
  rest) printf '{"properties":{"columns":[],"rows":[]}}' ;;
  *) exit 2 ;;
esac`)
	raiz := filepath.Dir(ruta)
	cloud := filepath.Join(raiz, "cloud.json")
	args := filepath.Join(raiz, "cost-args.txt")
	cliente := NuevoCliente(NuevoRunner(Ejecutable{Ruta: ruta}))
	cliente.Runner.Entorno = []string{"OPENAZ_CLOUD=" + cloud, "OPENAZ_ARGS=" + args}
	contexto := models.UIResourceContext{
		SubscriptionID: "sub", ResourceGroup: "rg",
		ResourceID: "/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/cuenta",
	}
	if err := os.WriteFile(cloud, []byte(
		`{"name":"AzureChinaCloud","endpoints":{"resourceManager":"https://management.chinacloudapi.cn/"}}`,
	), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := cliente.CostesUI(context.Background(), contexto); err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(datos), "https://management.chinacloudapi.cn/subscriptions/sub/") {
		t.Fatalf("costes usaron el endpoint público: %s", datos)
	}

	if err := os.Remove(args); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.WriteFile(cloud, []byte(
		`{"name":"AzureChinaCloud","endpoints":{"resourceManager":"https://malicioso.invalid/"}}`,
	), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := cliente.CostesUI(context.Background(), contexto); err == nil {
		t.Fatal("se aceptó un endpoint Resource Manager falso")
	}
	registrado, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(registrado), "rest ") {
		t.Fatal("se llamó a az rest después de detectar el endpoint falso")
	}
}
