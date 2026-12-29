// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"strings"
	"testing"

	"github.com/felinovich/openaz-manager/internal/models"
)

func TestAdaptadorRechazaOpcionesDeDestinoRepetidas(t *testing.T) {
	adaptador := &AdaptadorCLI{
		Nombre: "appservice",
		Comando: map[string][]string{
			"start": {"webapp", "start"},
		},
	}
	for _, clave := range []string{"subscription", "resource-group", "name", "output", "only-show-errors"} {
		_, _, err := adaptador.Preparar(models.OperacionRequest{
			Accion: "start", Familia: "appservice",
			Contexto:   models.ContextoAzure{SuscripcionID: "sub-segura", Grupo: "rg-seguro"},
			Nombre:     "app-segura",
			Parametros: map[string]string{clave: "sustitucion"},
		})
		if err == nil {
			t.Fatalf("se aceptó la opción reservada %q", clave)
		}
	}
}

func TestAdaptadorConservaSeleccionTipadaDeVM(t *testing.T) {
	adaptador := NuevosAdaptadores(nil)["vm"]
	_, args, err := adaptador.Preparar(models.OperacionRequest{
		Accion: "create", Familia: "vm",
		Contexto: models.ContextoAzure{
			SuscripcionID: "sub", Grupo: "rg",
			RecursoID: "/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Compute/virtualMachines/vm-prueba",
		},
		Nombre: "vm-prueba",
		Parametros: map[string]string{
<<<<<<< HEAD
			"location": "westeurope",
			"image":    "Ubuntu2404",
			"size":     "Standard_D2s_v5",
=======
			"location":       "westeurope",
			"image":          "Ubuntu2404",
			"size":           "Standard_D2s_v5",
			"admin-username": "openazadmin",
			"ssh-key-values": "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEprueba openaz@local",
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	visible := strings.Join(args, " ")
<<<<<<< HEAD
	for _, esperado := range []string{"--image Ubuntu2404", "--size Standard_D2s_v5", "--location westeurope"} {
=======
	for _, esperado := range []string{
		"--image Ubuntu2404", "--size Standard_D2s_v5", "--location westeurope",
		"--admin-username openazadmin", "--ssh-key-values ssh-ed25519",
	} {
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
		if !strings.Contains(visible, esperado) {
			t.Fatalf("la selección no llegó al comando: %s", visible)
		}
	}
}
<<<<<<< HEAD
=======

func TestAdaptadorVMExigeClavePublicaExplicita(t *testing.T) {
	adaptador := NuevosAdaptadores(nil)["vm"]
	_, _, err := adaptador.Preparar(models.OperacionRequest{
		Accion: "create", Familia: "vm",
		Contexto: models.ContextoAzure{SuscripcionID: "sub", Grupo: "rg"},
		Nombre:   "vm-prueba",
		Parametros: map[string]string{
			"location": "westeurope", "image": "Ubuntu2404", "size": "Standard_B2s",
		},
	})
	if err == nil {
		t.Fatal("la VM aceptó credenciales SSH implícitas")
	}
}

func TestAdaptadorBaseDeDatosNoMarcaCreacionEntregable(t *testing.T) {
	adaptador := NuevosAdaptadores(nil)["databases"]
	_, _, err := adaptador.Preparar(models.OperacionRequest{
		Accion: "create-postgres", Familia: "databases",
		Contexto: models.ContextoAzure{SuscripcionID: "sub", Grupo: "rg"},
		Nombre:   "db-prueba", Parametros: map[string]string{"location": "westeurope"},
	})
	if err == nil {
		t.Fatal("la base de datos se creó sin canal de entrega de credencial")
	}
	for _, capacidad := range adaptador.Capacidades() {
		if strings.HasPrefix(strings.ToLower(capacidad.Accion), "crear") && capacidad.Disponible {
			t.Fatalf("la capacidad %q aparece disponible: %#v", capacidad.Accion, capacidad)
		}
	}
}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
