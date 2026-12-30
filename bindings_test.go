// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	nucleo "github.com/felinovich/openaz-manager/internal/app"
	"github.com/felinovich/openaz-manager/internal/azure"
	"github.com/felinovich/openaz-manager/internal/models"
	"github.com/felinovich/openaz-manager/internal/store"
)

func appLocal(t *testing.T) (*App, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("El doble POSIX cubre este recorrido en macOS/Linux.")
	}
	raiz, err := os.MkdirTemp(".", ".bindings-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	raizProyecto := filepath.Join(raiz, "proyecto")
	if err := os.MkdirAll(raizProyecto, 0700); err != nil {
		t.Fatal(err)
	}
	az := filepath.Join(raiz, "az-falso")
	contenido := `#!/bin/sh
case "$1:$2" in
  version:--output) printf '{"azure-cli":"2.test"}' ;;
  account:show) printf '{"id":"sub-prueba","tenantId":"tenant-prueba","user":{"name":"prueba@local.invalid"}}' ;;
  account:list) printf '[{"id":"sub-prueba","name":"Prueba","tenantId":"tenant-prueba","user":{"name":"prueba@local.invalid"},"state":"Enabled","isDefault":true,"environmentName":"AzureCloud"}]' ;;
  group:list) printf '[{"id":"/subscriptions/sub-prueba/resourceGroups/rg-prueba","name":"rg-prueba","location":"westeurope","tags":{}}]' ;;
  resource:list) printf '[{"id":"/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba","name":"app-prueba","type":"Microsoft.Web/sites","resourceGroup":"rg-prueba","location":"westeurope","kind":"app,linux","tags":{"environment":"Pruebas"}}]' ;;
  resource:show) if [ -n "$OPENAZ_RESOURCE_DELAY" ]; then sleep "$OPENAZ_RESOURCE_DELAY"; fi; if [ -n "$OPENAZ_RESOURCE_ERROR" ]; then echo 'detalle temporal no disponible' >&2; exit 3; fi; for argumento in "$@"; do case "$argumento" in */slots/staging) printf '{"id":"%s","name":"staging","type":"Microsoft.Web/sites/slots","resourceGroup":"rg-prueba","location":"westeurope","kind":"app,linux","tags":{"environment":"Pruebas"}}' "$argumento"; exit 0 ;; esac; done; printf '{"id":"/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba","name":"app-prueba","type":"Microsoft.Web/sites","resourceGroup":"rg-prueba","location":"westeurope","kind":"app,linux","tags":{"environment":"Pruebas"}}' ;;
  webapp:start) if [ -n "$OPENAZ_OPERACION" ]; then printf '%s\n' "$@" > "$OPENAZ_OPERACION"; fi; printf '{}' ;;
  webapp:create) if [ -n "$OPENAZ_OPERACION" ]; then printf '%s\n' "$@" > "$OPENAZ_OPERACION"; fi; printf '{}' ;;
  webapp:deploy) if [ -n "$OPENAZ_OPERACION" ]; then printf '%s\n' "$@" > "$OPENAZ_OPERACION"; fi; if [ -n "$OPENAZ_DEPLOY_DELAY" ]; then sleep "$OPENAZ_DEPLOY_DELAY"; fi; printf '{}' ;;
  webapp:show) printf '{"name":"app-prueba","state":"Running","defaultHostName":"app-prueba.example.invalid"}' ;;
  functionapp:create) if [ -n "$OPENAZ_OPERACION" ]; then printf '%s\n' "$@" > "$OPENAZ_OPERACION"; fi; printf '{}' ;;
  functionapp:show) printf '{"name":"funcion-prueba","state":"Running"}' ;;
  *) printf 'orden inesperada: %s %s\n' "$1" "$2" >&2; exit 2 ;;
esac
`
	if err := os.WriteFile(az, []byte(contenido), 0700); err != nil {
		t.Fatal(err)
	}
	almacen, err := store.Abrir(filepath.Join(raiz, "datos.db"))
	if err != nil {
		t.Fatal(err)
	}
	aplicacion := &App{nucleo: nucleo.New(nucleo.Opciones{
		Runner: azure.NuevoRunner(azure.Ejecutable{Ruta: az}), Store: almacen, RaizLocal: raizProyecto,
	})}
	t.Cleanup(func() { _ = aplicacion.nucleo.Cerrar() })
	return aplicacion, raizProyecto
}

func TestBindingsUsanSoloAdaptadorLocal(t *testing.T) {
	aplicacion, _ := appLocal(t)
	entorno := aplicacion.DetectEnvironment()
	if entorno.Mode != "wails" || entorno.State != "connected" {
		t.Fatalf("diagnóstico inesperado: %#v", entorno)
	}
	inventario, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	recursos := inventario.Resources
	if len(recursos) != 2 {
		t.Fatalf("se esperaban grupo y App Service del doble local, no %#v", recursos)
	}
	for _, recurso := range recursos {
		if recurso.Tags == nil {
			t.Fatalf("las etiquetas de %q no conservan el contrato objeto de la interfaz", recurso.Name)
		}
	}
	servicio := recursos[1]
	operacion, err := aplicacion.RunOperation(models.UIOperationRequest{
		Kind: "start", Context: servicio.Context(),
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for operacion.State != "completed" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		operacion, err = aplicacion.GetOperation(operacion.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if operacion.State != "completed" {
		t.Fatalf("la operación local no terminó: %#v", operacion)
	}
}

func TestBindingsListanSoloRaizLocalYRechazanRemotoNoDisponible(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	if err := os.WriteFile(filepath.Join(raiz, "archivo.txt"), []byte("prueba"), 0600); err != nil {
		t.Fatal(err)
	}
	entradas, err := aplicacion.ListFiles(models.UIFileListRequest{
		Side: "local", Path: raiz,
	})
	if err != nil {
		t.Fatal(err)
	}
	encontrado := false
	for _, entrada := range entradas {
		if entrada.Name == "archivo.txt" {
			encontrado = true
		}
	}
	if !encontrado {
		t.Fatalf("listado local inesperado: %#v", entradas)
	}
	_, err = aplicacion.ListFiles(models.UIFileListRequest{Side: "remote", Path: "/site/wwwroot"})
	if err == nil {
		t.Fatal("el remoto no disponible se ocultó como resultado vacío")
	}
}

func TestBindingsRechazanPayloadReservadoYConfirmed(t *testing.T) {
	aplicacion, _ := appLocal(t)
	inventario, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	recursos := inventario.Resources
	servicio := recursos[1]
	for _, payload := range []map[string]any{
		{"name": "otro"},
		{"subscription": "sub-otra"},
		{"output": "table"},
		{"confirmed": true},
		{"--only-show-errors": true},
	} {
		_, err := aplicacion.RunOperation(models.UIOperationRequest{
			Kind: "start", Context: servicio.Context(), Payload: payload,
		})
		if err == nil {
			t.Fatalf("se aceptó un payload reservado: %#v", payload)
		}
	}
}

func TestBindingsSeparanSitioYRanuraEnAcciones(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	archivoArgs := filepath.Join(raiz, "operacion-args.txt")
	t.Setenv("OPENAZ_OPERACION", archivoArgs)
	contexto := models.UIResourceContext{
		Account: "prueba@local.invalid", Tenant: "tenant-prueba",
		Subscription: "Prueba", SubscriptionID: "sub-prueba", ResourceGroup: "rg-prueba",
		ResourceID:  "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba/slots/staging",
		Environment: "Pruebas",
	}
	operacion, err := aplicacion.RunOperation(models.UIOperationRequest{Kind: "start", Context: contexto})
	if err != nil {
		t.Fatal(err)
	}
	for operacion.State == "queued" || operacion.State == "running" {
		time.Sleep(10 * time.Millisecond)
		operacion, err = aplicacion.GetOperation(operacion.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	argumentos, err := os.ReadFile(archivoArgs)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(argumentos)
	if !strings.Contains(texto, "--name\napp-prueba\n") ||
		!strings.Contains(texto, "--slot\nstaging\n") ||
		strings.Contains(texto, "--name\nstaging\n") {
		t.Fatalf("la acción no separó sitio y ranura: %s", texto)
	}
}

func TestBindingsPaginanInventarioYDevuelvenAdvertenciasParciales(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("El doble CLI de inventario usa POSIX.")
	}
	raiz, err := os.MkdirTemp(".", ".inventario-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	az := filepath.Join(raiz, "az")
	script := `#!/bin/sh
	case "$1:$2" in
	  version:--output) printf '{"azure-cli":"2.test"}' ;;
	  account:list) cat "$OPENAZ_SUBS" ;;
	  group:list) cat "$OPENAZ_GRUPOS" ;;
	  resource:list) printf '[{"id":"/subscriptions/sub-000/resourceGroups/rg-000/providers/Microsoft.Web/sites/app","name":"app","type":"Microsoft.Web/sites","resourceGroup":"rg-000"}]' ;;
	  resource:show) echo 'detalle no disponible' >&2; exit 3 ;;
	  *) printf '[]' ;;
	esac
	`
	if err := os.WriteFile(az, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	type cuenta struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		TenantID  string `json:"tenantId"`
		IsDefault bool   `json:"isDefault"`
		User      struct {
			Name string `json:"name"`
		} `json:"user"`
	}
	suscripciones := make([]cuenta, 1)
	suscripciones[0].ID = "sub-000"
	suscripciones[0].Name = "sub-000"
	suscripciones[0].TenantID = "tenant"
	suscripciones[0].User.Name = "cuenta@local.invalid"
	suscripciones[0].IsDefault = true
	grupos := make([]map[string]any, 201)
	for i := range grupos {
		id := fmt.Sprintf("rg-%03d", i)
		grupos[i] = map[string]any{
			"id":   "/subscriptions/sub-000/resourceGroups/" + id,
			"name": id, "location": "westeurope", "tags": map[string]string{},
		}
	}
	subBytes, _ := json.Marshal(suscripciones)
	gruposBytes, _ := json.Marshal(grupos)
	subPath := filepath.Join(raiz, "suscripciones.json")
	gruposPath := filepath.Join(raiz, "grupos.json")
	if err := os.WriteFile(subPath, subBytes, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(gruposPath, gruposBytes, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENAZ_SUBS", subPath)
	t.Setenv("OPENAZ_GRUPOS", gruposPath)
	almacen, err := store.Abrir(filepath.Join(raiz, "datos.db"))
	if err != nil {
		t.Fatal(err)
	}
	aplicacion := &App{nucleo: nucleo.New(nucleo.Opciones{
		Runner: azure.NuevoRunner(azure.Ejecutable{Ruta: az}), Store: almacen,
	})}
	t.Cleanup(func() { _ = aplicacion.nucleo.Cerrar() })
	inventario, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	if len(inventario.Resources) != 202 {
		t.Fatalf("no se recorrieron todas las páginas o el detalle parcial: %d recursos", len(inventario.Resources))
	}
	if len(inventario.Warnings) == 0 {
		t.Fatal("se ocultó un error parcial de suscripción")
	}
}

func TestEstadoDesconocidoNoSeConvierteEnDetenido(t *testing.T) {
	recurso := convertirRecurso(models.Recurso{
		ID: "id", Nombre: "sin-estado", Tipo: "Microsoft.Web/sites", Estado: "",
	}, models.Suscripcion{ID: "sub", Nombre: "Prueba"}, "", "")
	if recurso.State != "unknown" {
		t.Fatalf("el estado ausente se convirtió en %q", recurso.State)
	}
}

func TestConversionArchivoConservaRutaYETag(t *testing.T) {
	entradas := convertirEntradasUI([]models.EntradaArchivo{{
		Nombre: "config.json", RutaRelativa: "/site/wwwroot/config.json",
		ETag: "v7", Tamano: 42, ModificadoUTC: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	}})
	if len(entradas) != 1 || entradas[0].Path != "/site/wwwroot/config.json" || entradas[0].ETag != "v7" {
		t.Fatalf("la entrada perdió la versión remota: %#v", entradas)
	}
}

func TestPersistenciaSinSQLiteDevuelveErrorEstable(t *testing.T) {
	aplicacion := nucleo.New(nucleo.Opciones{})
	for nombre, operar := range map[string]func() error{
		"historial":   func() error { _, err := aplicacion.ListLogs("job_inexistente"); return err },
		"preferencia": func() error { _, err := aplicacion.ObtenerPreferencia("tema"); return err },
		"favorito": func() error {
			return aplicacion.AlternarFavorito(models.ContextoAzure{
				CuentaID: "cuenta", TenantID: "tenant", SuscripcionID: "sub", RecursoID: "recurso",
			}, true)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			err := operar()
			if err == nil || models.ComoProblema(err).Codigo != "almacen_no_disponible" {
				t.Fatalf("se devolvió éxito vacío: %v", err)
			}
		})
	}
}

func TestPublicacionRechazaRutaNoSeleccionada(t *testing.T) {
	aplicacion, _ := appLocal(t)
	inventario, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	recursos := inventario.Resources
	externa, err := os.MkdirTemp(".", ".bindings-ruta-externa-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(externa) })
	if err := os.WriteFile(filepath.Join(externa, "go.mod"), []byte("module externo.invalid/prueba\n\ngo 1.25\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = aplicacion.StartPublication(models.UIPublicationRequest{
		Context: recursos[1].Context(), Profile: "Ruta externa", ProjectPath: externa,
		Language: "Go", Target: recursos[1].Name, Verify: false,
	})
	if err == nil {
		t.Fatal("se autorizó una ruta escrita desde Wails")
	}
}

func TestPublicacionCompilaYDespliegaConResultadoComprobado(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	archivos := map[string]string{
		"go.mod":  "module ejemplo.test/demo\n\ngo 1.25\n",
		"main.go": "package main\nfunc main() {}\n",
	}
	for nombre, contenido := range archivos {
		if err := os.WriteFile(filepath.Join(raiz, nombre), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	operacion, err := aplicacion.StartPublication(models.UIPublicationRequest{
		Context: models.UIResourceContext{
			Account: "prueba@local.invalid", Tenant: "tenant-prueba", Subscription: "Prueba",
			SubscriptionID: "sub-prueba", ResourceGroup: "rg-prueba",
			ResourceID:  "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba",
			Environment: "Pruebas",
		},
		Profile: "Prueba", ProjectPath: raiz, Language: "Go",
		BuildCommand: "no se ejecuta desde la interfaz", Verify: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if operacion.ID == "" || operacion.Kind != "publish" {
		t.Fatalf("publicación no iniciada: %#v", operacion)
	}
	deadline := time.Now().Add(10 * time.Second)
	for operacion.State != "completed" && operacion.State != "failed" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		operacion, err = aplicacion.GetOperation(operacion.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if operacion.State != "completed" {
		t.Fatalf("la publicación real no llegó a un resultado comprobado: %#v", operacion)
	}
	entradas, err := os.ReadDir(filepath.Join(filepath.Dir(raiz), "publicaciones"))
	if err == nil && len(entradas) != 0 {
		t.Fatalf("quedaron artefactos temporales de publicación: %#v", entradas)
	}
}

func TestPublicacionSeparaSitioYRanuraDesdeARM(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	if err := os.WriteFile(filepath.Join(raiz, "go.mod"), []byte("module ejemplo.test/slot\n\ngo 1.25\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "main.go"), []byte("package main\nfunc main() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	archivoArgs := filepath.Join(raiz, "deploy-slot.txt")
	t.Setenv("OPENAZ_OPERACION", archivoArgs)
	operacion, err := aplicacion.StartPublication(models.UIPublicationRequest{
		Context: models.UIResourceContext{
			Account: "prueba@local.invalid", Tenant: "tenant-prueba", Subscription: "Prueba",
			SubscriptionID: "sub-prueba", ResourceGroup: "rg-prueba",
			ResourceID:  "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba/slots/staging",
			Environment: "Pruebas",
		},
		Profile: "Ranura", ProjectPath: raiz, Language: "Go",
		Target: "staging", Verify: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for operacion.State != "completed" && operacion.State != "failed" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		operacion, err = aplicacion.GetOperation(operacion.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if operacion.State != "completed" {
		t.Fatalf("la publicación de ranura no terminó: %#v", operacion)
	}
	argumentos, err := os.ReadFile(archivoArgs)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(argumentos)
	if !strings.Contains(texto, "--name\napp-prueba\n") ||
		!strings.Contains(texto, "--slot\nstaging\n") ||
		strings.Contains(texto, "--name\nstaging\n") {
		t.Fatalf("la publicación no separó sitio y ranura: %s", texto)
	}
}

func TestPublicacionExigeRevisionBackendDelScriptNode(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	if err := os.WriteFile(
		filepath.Join(raiz, "package.json"),
		[]byte(`{"scripts":{"build":"echo construccion > dist.txt"}}`),
		0600,
	); err != nil {
		t.Fatal(err)
	}
	req := models.UIPublicationRequest{
		Context: models.UIResourceContext{
			Account: "prueba@local.invalid", Tenant: "tenant-prueba", Subscription: "Prueba",
			SubscriptionID: "sub-prueba", ResourceGroup: "rg-prueba",
			ResourceID:  "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba",
			Environment: "Pruebas",
		},
		Profile: "Revisión Node", ProjectPath: raiz, Language: "Node.js",
		Target: "app-prueba", Verify: false,
	}
	_, err := aplicacion.StartPublication(req)
	if err == nil || models.ComoProblema(err).Codigo != "build_revision_requerida" {
		t.Fatalf("se aceptó un script sin revisión previa: %v", err)
	}
	revision, err := aplicacion.ReviewPublication(req)
	if err != nil {
		t.Fatal(err)
	}
	if !revision.RequiereScript || revision.Huella == "" {
		t.Fatalf("la revisión no describió el script: %#v", revision)
	}
}

func TestPerfilDePublicacionRechazaDestinoSeleccionadoDistinto(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	inventario, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	recursos := inventario.Resources
	servicio := recursos[1]
	perfil := models.PerfilPublicacion{
		ID: "perfil-destino", Nombre: "Perfil fijo", Proyecto: raiz, Tecnologia: "Go",
		Contexto: servicio.Context().Azure(), Familia: "appservice",
		VerificarSalud: false,
	}
	if err := aplicacion.SavePublicationProfile(perfil); err != nil {
		t.Fatal(err)
	}
	otro := servicio.Context()
	otro.ResourceID = "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/otro"
	_, err = aplicacion.StartPublication(models.UIPublicationRequest{
		Context: otro, ProfileID: perfil.ID, Profile: perfil.Nombre,
		ProjectPath: raiz, Language: "Go", Target: "otro", Family: "appservice",
		Verify: false,
	})
	if err == nil {
		t.Fatal("el perfil publicó silenciosamente en el recurso seleccionado")
	}
}

func TestRefreshConsultaAzureYPropagaRetrasoYFallo(t *testing.T) {
	aplicacion, _ := appLocal(t)
	inventario, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	contexto := inventario.Resources[1].Context()
	t.Setenv("OPENAZ_RESOURCE_DELAY", "0.15")
	inicio := time.Now()
	operacion, err := aplicacion.RunOperation(models.UIOperationRequest{
		Kind: "refresh", Context: contexto,
	})
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(inicio) < 150*time.Millisecond || operacion.Resource == nil ||
		operacion.Resource.ID != contexto.ResourceID {
		t.Fatalf("la recarga devolvió éxito sin la consulta real: duración=%s operación=%#v", time.Since(inicio), operacion)
	}
	t.Setenv("OPENAZ_RESOURCE_ERROR", "1")
	if _, err := aplicacion.RunOperation(models.UIOperationRequest{
		Kind: "refresh", Context: contexto,
	}); err == nil {
		t.Fatal("la recarga ocultó el fallo real del adaptador")
	}
}

func TestSeleccionDeSuscripcionPersisteSinCambiarCuentaGlobal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("El doble CLI usa POSIX.")
	}
	raiz, err := os.MkdirTemp(".", ".seleccion-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	az := filepath.Join(raiz, "az")
	log := filepath.Join(raiz, "ordenes.txt")
	script := `#!/bin/sh
printf '%s\n' "$*" >> "$OPENAZ_LOG"
case "$1:$2" in
  version:--output) printf '{"azure-cli":"2.test"}' ;;
  account:list) printf '[{"id":"sub-a","name":"A","tenantId":"tenant-a","user":{"name":"a@local.invalid"},"isDefault":true},{"id":"sub-b","name":"B","tenantId":"tenant-b","user":{"name":"b@local.invalid"},"state":"Enabled"}]' ;;
  account:show) sub=sub-a; for argumento in "$@"; do anterior=$actual; actual=$argumento; if [ "$anterior" = "--subscription" ]; then sub=$argumento; fi; done; if [ "$sub" = sub-b ]; then printf '{"id":"sub-b","name":"B","tenantId":"tenant-b","user":{"name":"b@local.invalid"},"state":"Enabled","environmentName":"AzureCloud"}'; else printf '{"id":"sub-a","name":"A","tenantId":"tenant-a","user":{"name":"a@local.invalid"},"state":"Enabled","environmentName":"AzureCloud"}'; fi ;;
  group:list) sub=sub-a; for argumento in "$@"; do anterior=$actual; actual=$argumento; if [ "$anterior" = "--subscription" ]; then sub=$argumento; fi; done; printf '[{"id":"/subscriptions/%s/resourceGroups/rg-%s","name":"rg-%s","location":"westeurope"}]' "$sub" "$sub" "$sub" ;;
  resource:list) printf '[]' ;;
  *) printf 'orden inesperada %s %s\n' "$1" "$2" >&2; exit 2 ;;
esac
`
	if err := os.WriteFile(az, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	almacen, err := store.Abrir(filepath.Join(raiz, "datos.db"))
	if err != nil {
		t.Fatal(err)
	}
	runner := azure.NuevoRunner(azure.Ejecutable{Ruta: az})
	runner.Entorno = []string{"OPENAZ_LOG=" + log}
	aplicacion := &App{nucleo: nucleo.New(nucleo.Opciones{Runner: runner, Store: almacen})}
	t.Cleanup(func() { _ = aplicacion.nucleo.Cerrar() })
	entorno, err := aplicacion.SelectSubscription("sub-b")
	if err != nil {
		t.Fatal(err)
	}
	if entorno.SubscriptionID != "sub-b" || entorno.Account != "b@local.invalid" {
		t.Fatalf("selección no validada: %#v", entorno)
	}
	inventario, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	if len(inventario.Resources) != 1 || !strings.Contains(inventario.Resources[0].ID, "/sub-b/") {
		t.Fatalf("el inventario no quedó aislado a sub-b: %#v", inventario.Resources)
	}
	ordenes, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ordenes), "account set") {
		t.Fatalf("la selección mutó la cuenta global: %s", ordenes)
	}
}

func TestOpcionesYSeleccionRecorrenMasDeCienSuscripciones(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("El doble CLI de paginación usa POSIX.")
	}
	raiz, err := os.MkdirTemp(".", ".suscripciones-muchas-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	az := filepath.Join(raiz, "az")
	subPath := filepath.Join(raiz, "suscripciones.json")
	logPath := filepath.Join(raiz, "ordenes.txt")
	script := `#!/bin/sh
printf '%s\n' "$*" >> "$OPENAZ_LOG"
case "$1:$2" in
  version:--output) printf '{"azure-cli":"2.test"}' ;;
  account:list) cat "$OPENAZ_SUBS" ;;
  account:show)
    sub=
    anterior=
    for argumento in "$@"; do
      if [ "$anterior" = "--subscription" ]; then sub=$argumento; fi
      anterior=$argumento
    done
    printf '{"id":"%s","name":"%s","tenantId":"tenant","user":{"name":"cuenta@local.invalid"},"state":"Enabled","environmentName":"AzureCloud"}' "$sub" "$sub"
    ;;
  group:list|resource:list) printf '[]' ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(az, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	suscripciones := make([]map[string]any, 151)
	for i := range suscripciones {
		id := fmt.Sprintf("sub-%03d", i)
		suscripciones[i] = map[string]any{
			"id": id, "name": id, "tenantId": "tenant",
			"user":  map[string]string{"name": "cuenta@local.invalid"},
			"state": "Enabled", "environmentName": "AzureCloud",
			"isDefault": i == 150,
		}
	}
	datos, _ := json.Marshal(suscripciones)
	if err := os.WriteFile(subPath, datos, 0600); err != nil {
		t.Fatal(err)
	}
	almacen, err := store.Abrir(filepath.Join(raiz, "datos.db"))
	if err != nil {
		t.Fatal(err)
	}
	runner := azure.NuevoRunner(azure.Ejecutable{Ruta: az})
	runner.Entorno = []string{
		"OPENAZ_SUBS=" + subPath, "OPENAZ_LOG=" + logPath,
	}
	aplicacion := &App{nucleo: nucleo.New(nucleo.Opciones{Runner: runner, Store: almacen})}
	t.Cleanup(func() { _ = aplicacion.nucleo.Cerrar() })

	opciones, err := aplicacion.ListAzureOptions()
	if err != nil {
		t.Fatal(err)
	}
	if len(opciones.Subscriptions) != 151 ||
		opciones.SelectedSubscriptionID != "sub-150" {
		t.Fatalf("las opciones truncaron o ignoraron el default con token: seleccion=%q total=%d",
			opciones.SelectedSubscriptionID, len(opciones.Subscriptions))
	}
	seleccionada, _, err := aplicacion.nucleo.SuscripcionSeleccionada()
	if err != nil {
		t.Fatal(err)
	}
	if seleccionada.ID != "sub-150" {
		t.Fatalf("se eligió la primera suscripción en vez de la predeterminada: %q", seleccionada.ID)
	}
	_, err = aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := aplicacion.SelectSubscription("sub-149"); err != nil {
		opciones, _ := aplicacion.ListAzureOptions()
		diagnostico := aplicacion.DetectEnvironment()
		t.Fatalf("selección no validada: %v; entorno=%s:%s seleccion=%q total=%d",
			err, diagnostico.State, diagnostico.Message,
			diagnostico.SubscriptionID+" / "+opciones.SelectedSubscriptionID, len(opciones.Subscriptions))
	}
	guardada, _, err := aplicacion.nucleo.SuscripcionSeleccionada()
	if err != nil {
		t.Fatal(err)
	}
	if guardada.ID != "sub-149" {
		t.Fatalf("la preferencia directa no se resolvió más allá de la primera página: %q", guardada.ID)
	}
	if _, err := aplicacion.ListResources(); err != nil {
		t.Fatal(err)
	}
	ordenes, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ordenes), "group list --subscription sub-149") {
		t.Fatalf("el inventario no usó la selección guardada: %s", ordenes)
	}
}

func TestCapacidadesOcultanAccionesDeEstadoPorFamilia(t *testing.T) {
	aplicacion, _ := appLocal(t)
	for _, caso := range []struct {
		tipo     string
		accion   string
		presente bool
	}{
		{"Microsoft.Resources/resourceGroups", "create", true},
		{"Microsoft.Resources/resourceGroups", "start", false},
		{"Microsoft.Storage/storageAccounts", "start", false},
		{"Microsoft.Network/virtualNetworks", "stop", false},
		{"Microsoft.KeyVault/vaults", "restart", false},
	} {
		kind := ""
		if caso.tipo == "Microsoft.Web/sites" {
			kind = "app,linux"
		}
		capacidades, err := aplicacion.ListCapabilities(models.UIResourceContext{
			ResourceType: caso.tipo, ResourceKind: kind,
		})
		if err != nil {
			t.Fatal(err)
		}
		encontrada := false
		for _, capacidad := range capacidades {
			if capacidad.Accion == caso.accion && capacidad.Disponible {
				encontrada = true
			}
		}
		if encontrada != caso.presente {
			t.Fatalf("%s capacidad %s: presente=%v, esperado=%v", caso.tipo, caso.accion, encontrada, caso.presente)
		}
	}
}

func TestCreacionWebMantieneTipoARMYKindDeFamilia(t *testing.T) {
	aplicacion, _ := appLocal(t)
	base := models.UIResourceContext{
		Account: "prueba@local.invalid", Tenant: "tenant-prueba",
		Subscription: "Prueba", SubscriptionID: "sub-prueba",
		ResourceGroup: "rg-prueba", ResourceType: "Microsoft.Web/sites",
		Environment: "Pruebas",
	}
	esperados := []struct {
		nombre, kind, familia string
		payload               map[string]any
	}{
		{
			nombre: "funcion-prueba", kind: "functionapp", familia: "functions",
			payload: map[string]any{
				"type": "Microsoft.Web/sites", "family": "functions",
				"location": "westeurope", "storage-account": "storageprueba",
				"runtime": "node",
			},
		},
		{
			nombre: "app-prueba", familia: "appservice",
			payload: map[string]any{
				"type": "Microsoft.Web/sites", "family": "appservice",
				"location": "westeurope", "plan": "plan-prueba", "runtime": "NODE:22-lts",
			},
		},
	}
	for _, caso := range esperados {
		contexto := base
		contexto.ResourceID = fmt.Sprintf(
			"/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/%s",
			caso.nombre,
		)
		contexto.ResourceKind = caso.kind
		caso.payload["confirmationPhrase"] = "CREAR " + caso.nombre
		operacion, err := aplicacion.RunOperation(models.UIOperationRequest{
			Kind: "create", Context: contexto, Payload: caso.payload,
		})
		if err != nil {
			t.Fatalf("%s no preparó la creación: %v", caso.familia, err)
		}
		if operacion.Target != contexto.ResourceID {
			t.Fatalf("destino ARM incorrecto para %s: %q", caso.familia, operacion.Target)
		}
		deadline := time.Now().Add(time.Second)
		for operacion.State != "completed" && operacion.State != "failed" && time.Now().Before(deadline) {
			operacion, err = aplicacion.GetOperation(operacion.ID)
			if err != nil {
				t.Fatal(err)
			}
			time.Sleep(5 * time.Millisecond)
		}
		if operacion.State != "completed" {
			t.Fatalf("la creación local de %s no se verificó: %#v", caso.familia, operacion)
		}
	}

	invalido := base
	invalido.ResourceID = "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/functionapp/funcion-prueba"
	invalido.ResourceType = "Microsoft.Web/sites/functionapp"
	invalido.ResourceKind = "functionapp"
	_, err := aplicacion.RunOperation(models.UIOperationRequest{
		Kind: "create", Context: invalido, Payload: map[string]any{
			"type": "Microsoft.Web/sites/functionapp", "family": "functions",
			"location": "westeurope", "storage-account": "storageprueba",
			"runtime": "node", "confirmationPhrase": "CREAR funcion-prueba",
		},
	})
	if err == nil {
		t.Fatal("se aceptó el tipo ARM anidado Microsoft.Web/sites/functionapp")
	}
}
func TestValidarURLExternaRechazaEsquemasYHostsNoVerificados(t *testing.T) {
	for _, raw := range []string{
		"javascript:alert(1)",
		"http://portal.azure.com",
		"https://portal.azure.com.example.invalid",
		"https://app-prueba.azurewebsites.net.evil.invalid",
		"https://portal.azure.com:8443",
	} {
		if _, err := validarURLExterna(raw, []string{"app-prueba.azurewebsites.net"}); err == nil {
			t.Fatalf("se aceptó una URL externa maliciosa: %s", raw)
		}
	}
	for _, raw := range []string{
		"https://portal.azure.com/#@tenant/resource/sub",
		"https://learn.microsoft.com/cli/azure/install-azure-cli",
		"https://app-prueba.azurewebsites.net/ruta",
	} {
		if _, err := validarURLExterna(raw, []string{"app-prueba.azurewebsites.net"}); err != nil {
			t.Fatalf("se rechazó un enlace permitido %s: %v", raw, err)
		}
	}
}

func TestPublicacionSoloPublicaPorcentajeRealOFinalConfirmado(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	t.Setenv("OPENAZ_DEPLOY_DELAY", "0.2")
	for nombre, contenido := range map[string]string{
		"go.mod":  "module ejemplo.test/progreso\n\ngo 1.25\n",
		"main.go": "package main\nfunc main() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(raiz, nombre), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	operacion, err := aplicacion.StartPublication(models.UIPublicationRequest{
		Context: models.UIResourceContext{
			Account: "prueba@local.invalid", Tenant: "tenant-prueba", Subscription: "Prueba",
			SubscriptionID: "sub-prueba", ResourceGroup: "rg-prueba",
			ResourceID:  "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba",
			Environment: "Pruebas",
		},
		Profile: "Progreso", ProjectPath: raiz, Language: "Go", Verify: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[int]bool{}
	deadline := time.Now().Add(10 * time.Second)
	for {
		operacion, err = aplicacion.GetOperation(operacion.ID)
		if err != nil {
			t.Fatal(err)
		}
		vistos[operacion.CurrentStep] = true
		if operacion.Progress != nil {
			switch {
			case operacion.CurrentStep == 2 && operacion.TotalBytes > 0:
				esperado := float64(operacion.Bytes) * 100 / float64(operacion.TotalBytes)
				if *operacion.Progress < esperado-1 || *operacion.Progress > esperado+1 {
					t.Fatalf("progreso de paquete no deriva de bytes: %#v", operacion)
				}
			case operacion.State == "completed":
				if *operacion.Progress != 100 {
					t.Fatalf("el resultado confirmado no terminó en 100: %#v", operacion)
				}
			default:
				t.Fatalf("porcentaje arbitrario fuera del empaquetado confirmado: %#v", operacion)
			}
		}
		if operacion.State == "completed" || operacion.State == "failed" || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if operacion.State != "completed" || !vistos[1] || !vistos[4] {
		t.Fatalf("no se observaron los hitos reales de publicación: vistos=%v operación=%#v", vistos, operacion)
	}
}
