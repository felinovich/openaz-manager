// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"runtime"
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
  resource:show) printf '{"id":"/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba","name":"app-prueba","type":"Microsoft.Web/sites","resourceGroup":"rg-prueba","location":"westeurope","kind":"app,linux","tags":{"environment":"Pruebas"}}' ;;
  webapp:start) printf '{}' ;;
  webapp:deploy) printf '{}' ;;
  webapp:show) printf '{"name":"app-prueba","state":"Running","defaultHostName":"app-prueba.example.invalid"}' ;;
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
	recursos, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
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
	recursos, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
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

func TestPublicacionRechazaRutaNoSeleccionada(t *testing.T) {
	aplicacion, _ := appLocal(t)
	recursos, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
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

func TestPerfilDePublicacionRechazaDestinoSeleccionadoDistinto(t *testing.T) {
	aplicacion, raiz := appLocal(t)
	recursos, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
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
