// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

func falsoAz(t *testing.T, cuerpo string) string {
	t.Helper()
	raiz, err := os.MkdirTemp(".", ".az-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	ruta := filepath.Join(raiz, "az-falso")
	contenido := "#!/bin/sh\n" + cuerpo + "\n"
	if runtime.GOOS == "windows" {
		t.Skip("El doble ejecutable POSIX cubre esta prueba en Unix; Windows usa resolución sin cmd.")
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0700); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestRunnerConservaArgumentosSeparadosYJSON(t *testing.T) {
	ruta := falsoAz(t, `printf '%s\n' "$@" > "$OPENAZ_ARGS"; printf '{"azure-cli":"2.test"}'`)
	argsFile := filepath.Join(filepath.Dir(ruta), "args.txt")
	r := NuevoRunner(Ejecutable{Ruta: ruta})
	r.Entorno = []string{"OPENAZ_ARGS=" + argsFile}
	var salida map[string]string
	valor := "grupo; echo INYECCION $(id)"
	if err := r.JSON(context.Background(), []string{"group", "list", "--resource-group", valor, "--output", "json"}, &salida); err != nil {
		t.Fatal(err)
	}
	if salida["azure-cli"] != "2.test" {
		t.Fatalf("versión inesperada: %#v", salida)
	}
	datos, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != "group\nlist\n--resource-group\n"+valor+"\n--output\njson\n" {
		t.Fatalf("los argumentos fueron modificados: %q", datos)
	}
}

func TestRunnerRechazaOrdenNoAdmitidaYSaltos(t *testing.T) {
	r := NuevoRunner(Ejecutable{Ruta: "no-se-ejecuta"})
	if _, err := r.Ejecutar(context.Background(), []string{"shell", "echo"}); err == nil {
		t.Fatal("se admitió una orden arbitraria")
	}
	if _, err := r.Ejecutar(context.Background(), []string{"group", "list\nrm -rf /"}); err == nil {
		t.Fatal("se admitió un salto de línea")
	}
}

func TestRunnerEntregaCuerpoPorStdin(t *testing.T) {
	ruta := falsoAz(t, `test "$3" = "@-" || exit 7; cat > "$OPENAZ_CUERPO"; printf '{}'`)
	raiz, err := os.MkdirTemp(".", ".runner-stdin-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	destino := filepath.Join(raiz, "cuerpo.json")
	r := NuevoRunner(Ejecutable{Ruta: ruta})
	r.Entorno = []string{"OPENAZ_CUERPO=" + destino}
	_, err = r.EjecutarConEntrada(context.Background(), []string{
		"rest", "--body", "@-", "--only-show-errors",
	}, bytes.NewBufferString(`{"secret":"solo-stdin"}`))
	if err != nil {
		t.Fatal(err)
	}
	contenido, err := os.ReadFile(destino)
	if err != nil {
		t.Fatal(err)
	}
	if string(contenido) != `{"secret":"solo-stdin"}` {
		t.Fatalf("stdin incorrecto: %s", contenido)
	}
}

func TestRunnerCancelaContexto(t *testing.T) {
	ruta := falsoAz(t, `sleep 2; echo "{}"`)
	r := NuevoRunner(Ejecutable{Ruta: ruta})
	r.Timeout = time.Second
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := r.Ejecutar(ctx, []string{"version"})
	if err == nil {
		t.Fatal("la cancelación no se propagó")
	}
	if problema := models.ComoProblema(err); problema.Codigo != "operacion_cancelada" {
		t.Fatalf("la cancelación fue reclasificada como %q", problema.Codigo)
	}
}

func TestRunnerTraduceErroresDelProveedor(t *testing.T) {
	casos := map[string]string{
		"status: 401 unauthorized":              "sesion_vencida",
		"status: 403 AuthorizationFailed":       "sin_permiso",
		"status: 404 ResourceNotFound":          "recurso_no_encontrado",
		"status: 409 conflict":                  "conflicto_azure",
		"status: 412 PreconditionFailed":        "version_modificada",
		"status: 429 too many requests":         "limite_azure",
		"status: 503 Internal Server Error":     "azure_temporal",
		"not recognized as an az command":       "extension_ausente",
		"salida de Azure no catalogada todavía": "az_fallo",
	}
	for entrada, codigo := range casos {
		t.Run(codigo, func(t *testing.T) {
			actual, _, _ := clasificarErrorCLI(entrada)
			if actual != codigo {
				t.Fatalf("se obtuvo %q, se esperaba %q", actual, codigo)
			}
		})
	}
}

func TestPaginacionYContextoAislado(t *testing.T) {
	ruta := falsoAz(t, `cat "$OPENAZ_JSON"`)
	raiz := filepath.Dir(ruta)
	datos := `[
		{"id":"/subscriptions/sub-a/resourceGroups/rg/providers/Microsoft.Web/sites/app","name":"mismo","type":"Microsoft.Web/sites","resourceGroup":"rg","location":"one"},
		{"id":"/subscriptions/sub-a/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/otro","name":"otro","type":"Microsoft.Storage/storageAccounts","resourceGroup":"rg","location":"two"}
	]`
	jsonFile := filepath.Join(raiz, "respuesta.json")
	if err := os.WriteFile(jsonFile, []byte(datos), 0600); err != nil {
		t.Fatal(err)
	}
	r := NuevoRunner(Ejecutable{Ruta: ruta})
	r.Entorno = []string{"OPENAZ_JSON=" + jsonFile}
	cliente := NuevoCliente(r)
	pagina, err := cliente.Recursos(context.Background(), models.PaginaRequest{SuscripcionID: "sub-a", Limite: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(pagina.Elementos) != 1 || pagina.Total != 2 || pagina.Continuacion == "" {
		t.Fatalf("paginación incorrecta: %#v", pagina)
	}
	segunda, err := cliente.Recursos(context.Background(), models.PaginaRequest{
		SuscripcionID: "sub-a", Continuacion: pagina.Continuacion, Limite: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(segunda.Elementos) != 1 || segunda.Elementos[0].Contexto.SuscripcionID != "sub-a" ||
		!strings.Contains(segunda.Elementos[0].ID, "sub-a") {
		t.Fatalf("se mezcló el contexto: %#v", segunda.Elementos[0])
	}
}

func TestPaginacionSuscripcionesYGruposNoPierdeElementos(t *testing.T) {
	ruta := falsoAz(t, `cat "$OPENAZ_JSON"`)
	raiz := filepath.Dir(ruta)
	cliente := NuevoCliente(NuevoRunner(Ejecutable{Ruta: ruta}))
	t.Run("suscripciones", func(t *testing.T) {
		elementos := make([]map[string]any, 201)
		for i := range elementos {
			elementos[i] = map[string]any{"id": fmt.Sprintf("sub-%03d", i), "name": fmt.Sprintf("sub-%03d", i)}
		}
		datos, _ := json.Marshal(elementos)
		rutaJSON := filepath.Join(raiz, "suscripciones.json")
		if err := os.WriteFile(rutaJSON, datos, 0600); err != nil {
			t.Fatal(err)
		}
		runner := cliente.Runner
		runner.Entorno = []string{"OPENAZ_JSON=" + rutaJSON}
		primera, err := cliente.Suscripciones(context.Background(), models.PaginaRequest{Limite: 200})
		if err != nil {
			t.Fatal(err)
		}
		segunda, err := cliente.Suscripciones(context.Background(), models.PaginaRequest{
			Limite: 200, Continuacion: primera.Continuacion,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(primera.Elementos)+len(segunda.Elementos) != 201 || segunda.Continuacion != "" {
			t.Fatalf("paginación de suscripciones incompleta: primera=%d segunda=%d", len(primera.Elementos), len(segunda.Elementos))
		}
	})
	t.Run("grupos", func(t *testing.T) {
		elementos := make([]map[string]any, 201)
		for i := range elementos {
			elementos[i] = map[string]any{"id": fmt.Sprintf("rg-%03d", i), "name": fmt.Sprintf("rg-%03d", i)}
		}
		datos, _ := json.Marshal(elementos)
		rutaJSON := filepath.Join(raiz, "grupos.json")
		if err := os.WriteFile(rutaJSON, datos, 0600); err != nil {
			t.Fatal(err)
		}
		cliente.Runner.Entorno = []string{"OPENAZ_JSON=" + rutaJSON}
		primera, err := cliente.Grupos(context.Background(), models.PaginaRequest{
			SuscripcionID: "sub", Limite: 200,
		})
		if err != nil {
			t.Fatal(err)
		}
		segunda, err := cliente.Grupos(context.Background(), models.PaginaRequest{
			SuscripcionID: "sub", Limite: 200, Continuacion: primera.Continuacion,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(primera.Elementos)+len(segunda.Elementos) != 201 || segunda.Continuacion != "" {
			t.Fatalf("paginación de grupos incompleta: primera=%d segunda=%d", len(primera.Elementos), len(segunda.Elementos))
		}
	})
}
