// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

func TestKuduListaYEscribeConTokenYETag(t *testing.T) {
	var llamadas int
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		if r.Header.Get("Authorization") != "Bearer local-token" {
			t.Errorf("faltó el token en memoria: %q", r.Header.Get("Authorization"))
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/vfs/site/wwwroot/":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `[{"name":"config.json","path":"/site/wwwroot/config.json","dir":false,"size":12,"modified_time":"2026-12-28T20:00:00Z","etag":"v1"}]`)
		case r.Method == http.MethodPut && r.URL.Path == "/api/vfs/site/wwwroot/config.json":
			if r.Header.Get("If-Match") != `"v1"` {
				t.Errorf("If-Match incorrecto: %q", r.Header.Get("If-Match"))
			}
			datos, _ := io.ReadAll(r.Body)
			if string(datos) != `{"ok":true}` {
				t.Errorf("contenido inesperado: %s", datos)
			}
			w.Header().Set("ETag", `"v2"`)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer servidor.Close()
	kudu := NuevoKudu(nil)
	kudu.cliente = servidor.Client()
	kudu.resolver = func(context.Context, models.ContextoAzure) (destinoKudu, error) {
		return destinoKudu{BaseURL: servidor.URL, Token: "local-token"}, nil
	}
	contexto := models.ContextoAzure{
		SuscripcionID: "sub-prueba",
		Grupo:         "rg-prueba",
		RecursoID:     "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba",
	}
	entradas, err := kudu.Listar(context.Background(), contexto, "/site/wwwroot")
	if err != nil {
		t.Fatal(err)
	}
	if len(entradas) != 1 || entradas[0].Nombre != "config.json" ||
		entradas[0].Ruta != "/site/wwwroot/config.json" || entradas[0].ETag != "v1" ||
		!entradas[0].ModificadoUTC.Equal(time.Date(2026, 12, 28, 20, 0, 0, 0, time.UTC)) {
		t.Fatalf("listado Kudu incorrecto: %#v", entradas)
	}

	etag, err := kudu.Escribir(context.Background(), contexto, "/site/wwwroot/config.json", strings.NewReader(`{"ok":true}`), 11, "v1")
	if err != nil {
		t.Fatal(err)
	}
	if etag != "v2" || llamadas != 2 {
		t.Fatalf("escritura Kudu no comprobada: ETag=%q llamadas=%d", etag, llamadas)
	}
}

func TestKuduExponeConflicto412(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusPreconditionFailed)
	}))
	defer servidor.Close()
	kudu := NuevoKudu(nil)
	kudu.cliente = servidor.Client()
	kudu.resolver = func(context.Context, models.ContextoAzure) (destinoKudu, error) {
		return destinoKudu{BaseURL: servidor.URL, Token: "local"}, nil
	}
	_, err := kudu.Escribir(
		context.Background(),
		models.ContextoAzure{SuscripcionID: "sub"},
		"/site/wwwroot/config.json", strings.NewReader("{}"), 2, "v1",
	)
	if err == nil || models.ComoProblema(err).Codigo != "archivo_modificado" {
		t.Fatalf("el 412 no se tradujo como conflicto versionado: %v", err)
	}
}

func TestKuduRechazaRutaTraversalYTokenNoSeRedirige(t *testing.T) {
	_, err := urlKudu("https://sitio.scm.azurewebsites.net", "/site/wwwroot/../secreto", true)
	if err == nil {
		t.Fatal("se admitió una ruta con traversal remoto")
	}
	if _, err := urlKudu("http://sitio.example.invalid", "/site/wwwroot", true); err == nil {
		t.Fatal("se admitió un host Kudu externo por HTTP")
	}
	if _, err := urlKudu("https://sitio.scm.azurewebsites.net.evil.invalid", "/site/wwwroot", true); err == nil {
		t.Fatal("se admitió un host HTTPS con sufijo SCM malicioso")
	}
	for _, host := range []string{
		"app.scm.azurewebsites.net.evil.invalid",
		"app.scm.azurewebsites.net@evil.invalid",
		"app.evil.invalid",
		"scm.azurewebsites.net",
	} {
		if hostKuduOficial(host) {
			t.Fatalf("se aceptó un dominio malicioso o inválido: %q", host)
		}
	}
}

func TestKuduConsultaYValidaHostSCMDeAzure(t *testing.T) {
	ruta := falsoAz(t, `
case "$1:$2" in
  cloud:show) printf '{"name":"AzureCloud","endpoints":{"resourceManager":"https://management.azure.com/"}}' ;;
  account:get-access-token) printf '{"accessToken":"token-kudu-local"}' ;;
  webapp:show) printf '{"defaultHostName":"personalizado.example","enabledHostNames":["app-prueba-staging.scm.azurewebsites.net"]}' ;;
  *) exit 8 ;;
esac`)
	kudu := NuevoKudu(NuevoRunner(Ejecutable{Ruta: ruta}))
	contexto := models.ContextoAzure{
		SuscripcionID: "sub-prueba", Grupo: "rg-prueba",
		RecursoID:   "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba/slots/staging",
		TipoRecurso: "Microsoft.Web/sites/slots", KindRecurso: "app,linux",
	}
	destino, err := kudu.resolver(context.Background(), contexto)
	if err != nil {
		t.Fatal(err)
	}
	if destino.BaseURL != "https://app-prueba-staging.scm.azurewebsites.net" || destino.Token != "token-kudu-local" {
		t.Fatalf("destino Kudu inesperado: %#v", destino)
	}
}

func TestKuduAceptaHostASEOficialComunicadoPorAzure(t *testing.T) {
	ruta := falsoAz(t, `
case "$1:$2" in
  cloud:show) printf '{"name":"AzureCloud","endpoints":{"resourceManager":"https://management.azure.com/"}}' ;;
  account:get-access-token) printf '{"accessToken":"token"}' ;;
  functionapp:show) printf '{"enabledHostNames":["function-prueba.scm.ase-segura.p.azurewebsites.net"]}' ;;
  *) exit 8 ;;
esac`)
	kudu := NuevoKudu(NuevoRunner(Ejecutable{Ruta: ruta}))
	destino, err := kudu.resolver(context.Background(), models.ContextoAzure{
		SuscripcionID: "sub", Grupo: "rg",
		RecursoID:   "/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Web/sites/function-prueba",
		TipoRecurso: "Microsoft.Web/sites", KindRecurso: "functionapp,linux",
	})
	if err != nil {
		t.Fatal(err)
	}
	if destino.BaseURL != "https://function-prueba.scm.ase-segura.p.azurewebsites.net" {
		t.Fatalf("host ASE oficial rechazado o alterado: %#v", destino)
	}
}

func TestKuduRechazaHostSCMAtacanteYNoUsaNombrePersonalizado(t *testing.T) {
	for _, caso := range []struct {
		nombre, salida string
	}{
		{"host atacante", `{"enabledHostNames":["app-prueba.scm.evil.invalid"]}`},
		{"nombre personalizado", `{"defaultHostName":"app-prueba.scm.evil.invalid"}`},
		{"sitio distinto", `{"enabledHostNames":["otro.scm.azurewebsites.net"]}`},
		{"repositorio distinto", `{"repositorySiteName":"app-otro"}`},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			ruta := falsoAz(t, `
case "$1:$2" in
  cloud:show) printf '{"name":"AzureCloud","endpoints":{"resourceManager":"https://management.azure.com/"}}' ;;
  webapp:show) cat "$OPENAZ_SHOW" ;;
  *) exit 8 ;;
esac`)
			archivo := filepath.Join(filepath.Dir(ruta), "show.json")
			if err := os.WriteFile(archivo, []byte(caso.salida), 0600); err != nil {
				t.Fatal(err)
			}
			runner := NuevoRunner(Ejecutable{Ruta: ruta})
			runner.Entorno = []string{"OPENAZ_SHOW=" + archivo}
			kudu := NuevoKudu(runner)
			_, err := kudu.resolver(context.Background(), models.ContextoAzure{
				SuscripcionID: "sub", Grupo: "rg",
				RecursoID:   "/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Web/sites/app-prueba",
				TipoRecurso: "Microsoft.Web/sites", KindRecurso: "app,linux",
			})
			if err == nil {
				t.Fatalf("se aceptó un host no autoritativo: %s", caso.salida)
			}
		})
	}
}

func TestKuduNuevoArchivoExigeNoExistencia(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") != "*" {
			t.Errorf("faltó If-None-Match en PUT nuevo: %q", r.Header.Get("If-None-Match"))
		}
		if r.Header.Get("If-Match") != "" {
			t.Errorf("PUT nuevo incluyó If-Match: %q", r.Header.Get("If-Match"))
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer servidor.Close()
	kudu := NuevoKudu(nil)
	kudu.cliente = servidor.Client()
	kudu.resolver = func(context.Context, models.ContextoAzure) (destinoKudu, error) {
		return destinoKudu{BaseURL: servidor.URL, Token: "local"}, nil
	}
	_, err := kudu.Escribir(
		context.Background(),
		models.ContextoAzure{SuscripcionID: "sub"},
		"/site/wwwroot/nuevo.json", strings.NewReader("{}"), 2, "",
	)
	if err != nil {
		t.Fatal(err)
	}
}
