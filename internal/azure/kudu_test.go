// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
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
	if len(entradas) != 1 || entradas[0].Nombre != "config.json" || !entradas[0].ModificadoUTC.Equal(time.Date(2026, 12, 28, 20, 0, 0, 0, time.UTC)) {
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

func TestKuduRechazaRutaTraversalYTokenNoSeRedirige(t *testing.T) {
	_, err := urlKudu("https://sitio.scm.azurewebsites.net", "/site/wwwroot/../secreto", true)
	if err == nil {
		t.Fatal("se admitió una ruta con traversal remoto")
	}
	if _, err := urlKudu("http://sitio.example.invalid", "/site/wwwroot", true); err == nil {
		t.Fatal("se admitió un host Kudu externo por HTTP")
	}
}
