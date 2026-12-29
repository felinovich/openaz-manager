// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	nucleo "github.com/felinovich/openaz-manager/internal/app"
	"github.com/felinovich/openaz-manager/internal/models"
)

func appDemo(t *testing.T) *App {
	t.Helper()
	return &App{nucleo: nucleo.New(nucleo.Opciones{Demo: true})}
}

func TestBindingsDemoNoAccedeAAzure(t *testing.T) {
	aplicacion := appDemo(t)
	entorno := aplicacion.DetectEnvironment()
	if entorno.Mode != "demo" || entorno.State != "connected" {
		t.Fatalf("diagnóstico demo inesperado: %#v", entorno)
	}
	recursos, err := aplicacion.ListResources()
	if err != nil {
		t.Fatal(err)
	}
	if len(recursos) != 2 {
		t.Fatalf("se esperaban grupo y App Service de demo, no %#v", recursos)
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
		t.Fatalf("la operación demo no terminó: %#v", operacion)
	}
}

func TestBindingsListanSoloRaizLocalYRechazanRemotoNoDisponible(t *testing.T) {
	aplicacion := appDemo(t)
	raiz := t.TempDir()
	if err := os.WriteFile(filepath.Join(raiz, "archivo.txt"), []byte("prueba"), 0600); err != nil {
		t.Fatal(err)
	}
	entradas, err := aplicacion.ListFiles(models.UIFileListRequest{
		Side: "local", Path: raiz,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(entradas) != 1 || entradas[0].Name != "archivo.txt" {
		t.Fatalf("listado local inesperado: %#v", entradas)
	}
	_, err = aplicacion.ListFiles(models.UIFileListRequest{Side: "remote", Path: "/site/wwwroot"})
	if err == nil {
		t.Fatal("el remoto no disponible se ocultó como resultado vacío")
	}
}

func TestPublicacionDemoEmpaquetaProyectoSinEjecutarlo(t *testing.T) {
	aplicacion := appDemo(t)
	raiz := t.TempDir()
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
			Account: "demo", Tenant: "demo", Subscription: "Demo",
			SubscriptionID: "00000000-0000-0000-0000-000000000001",
			ResourceGroup:  "rg-amaalquilar",
			ResourceID:     "/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-amaalquilar/providers/Microsoft.Web/sites/amaalquilar-api",
			Environment:    "Demostración",
		},
		Profile: "Prueba", ProjectPath: raiz, Language: "Go",
		BuildCommand: "orden no ejecutable", Verify: true, VerificationPath: "/salud",
	})
	if err != nil {
		t.Fatal(err)
	}
	if operacion.ID == "" || operacion.Kind != "publish" {
		t.Fatalf("publicación no iniciada: %#v", operacion)
	}
}
