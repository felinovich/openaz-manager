// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felinovich/openaz-manager/internal/models"
)

<<<<<<< HEAD
func TestConfiguracionSeEnviaEnArchivoPrivadoSinSecretosEnArgumentos(t *testing.T) {
=======
func TestConfiguracionSeEnviaPorStdinSinSecretosEnArgumentosNiFicheros(t *testing.T) {
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	ruta := falsoAz(t, `
printf '%s\n' "$@" > "$OPENAZ_ARGS"
case "$1" in
  webapp) printf '[{"name":"EXISTENTE","value":"secreto-anterior","slotSetting":false}]' ;;
  rest)
    anterior=
    for argumento in "$@"; do
      if [ "$anterior" = "--body" ]; then
<<<<<<< HEAD
        cat "${argumento#@}" > "$OPENAZ_CUERPO"
=======
        [ "$argumento" = "@-" ] || exit 7
        cat > "$OPENAZ_CUERPO"
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
        break
      fi
      anterior="$argumento"
    done
    printf '{}'
    ;;
  *) exit 2 ;;
esac`)
	raiz, err := os.MkdirTemp(".", ".configuracion-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	args := filepath.Join(raiz, "args.txt")
	cuerpo := filepath.Join(raiz, "cuerpo.json")
	runner := NuevoRunner(Ejecutable{Ruta: ruta})
	runner.Entorno = []string{"OPENAZ_ARGS=" + args, "OPENAZ_CUERPO=" + cuerpo}
	cliente := NuevoCliente(runner)
	_, err = cliente.ActualizarConfiguracionApp(
		context.Background(),
		models.ContextoAzure{
			SuscripcionID: "sub-prueba",
			Grupo:         "rg-prueba",
			RecursoID:     "/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/app-prueba",
		},
		map[string]string{"API_SECRET": "valor-super-secreto"},
		nil,
		nil,
<<<<<<< HEAD
		raiz,
=======
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	)
	if err != nil {
		t.Fatal(err)
	}
	argumentos, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(argumentos), "valor-super-secreto") {
		t.Fatalf("el secreto apareció en los argumentos: %s", argumentos)
	}
	datos, err := os.ReadFile(cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	var enviado struct {
		Properties map[string]string `json:"properties"`
	}
	if err := json.Unmarshal(datos, &enviado); err != nil {
		t.Fatal(err)
	}
	if enviado.Properties["EXISTENTE"] != "secreto-anterior" ||
		enviado.Properties["API_SECRET"] != "valor-super-secreto" {
		t.Fatalf("la actualización no conservó variables no modificadas: %#v", enviado)
	}
<<<<<<< HEAD
=======
	coincidencias, err := filepath.Glob(filepath.Join(raiz, "cuerpo-configuracion-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(coincidencias) != 0 {
		t.Fatalf("la configuración dejó un cuerpo temporal: %v", coincidencias)
	}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
}
