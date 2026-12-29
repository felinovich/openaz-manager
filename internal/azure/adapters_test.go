// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"reflect"
	"strings"
	"testing"

	"github.com/felinovich/openaz-manager/internal/models"
)

func TestConstruirArgsGrupoOmiteResourceGroup(t *testing.T) {
	for _, accion := range []string{"create", "delete", "tag"} {
		t.Run(accion, func(t *testing.T) {
			args, err := construirArgs(NuevosAdaptadores(nil)["grupos"].(*AdaptadorCLI).Comando[accion], models.OperacionRequest{
				Accion: accion, Familia: "grupos", Nombre: "rg-prueba",
				Contexto: models.ContextoAzure{
					SuscripcionID: "sub-prueba", Grupo: "rg-prueba",
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			base := NuevosAdaptadores(nil)["grupos"].(*AdaptadorCLI).Comando[accion]
			esperados := append([]string(nil), base...)
			esperados = append(esperados,
				"--subscription", "sub-prueba", "--name", "rg-prueba",
				"--output", "json", "--only-show-errors",
			)
			if !reflect.DeepEqual(args, esperados) {
				t.Fatalf("argumentos de grupo inesperados:\nobtenidos: %#v\nesperados: %#v", args, esperados)
			}
			for i, argumento := range args {
				if argumento == "--resource-group" {
					t.Fatalf("la operación de grupos incluyó --resource-group en %d: %#v", i, args)
				}
			}
		})
	}
}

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
			"location":       "westeurope",
			"image":          "Ubuntu2404",
			"size":           "Standard_D2s_v5",
			"admin-username": "openazadmin",
			"ssh-key-values": "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEprueba openaz@local",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	visible := strings.Join(args, " ")
	for _, esperado := range []string{
		"--image Ubuntu2404", "--size Standard_D2s_v5", "--location westeurope",
		"--admin-username openazadmin", "--ssh-key-values ssh-ed25519",
	} {
		if !strings.Contains(visible, esperado) {
			t.Fatalf("la selección no llegó al comando: %s", visible)
		}
	}
}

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
		if strings.HasPrefix(strings.ToLower(capacidad.Accion), "create") && capacidad.Disponible {
			t.Fatalf("la capacidad %q aparece disponible: %#v", capacidad.Accion, capacidad)
		}
	}
}

func TestCapacidadesUsanContratosEstablesPorFamilia(t *testing.T) {
	grupos := NuevosAdaptadores(nil)["grupos"].Capacidades()
	acciones := map[string]bool{}
	for _, capacidad := range grupos {
		acciones[capacidad.Accion] = true
	}
	for _, accion := range []string{"view-summary", "view-costs", "create", "delete", "tag"} {
		if !acciones[accion] {
			t.Fatalf("falta la capacidad estable %q: %#v", accion, grupos)
		}
	}
	for _, accion := range []string{"start", "stop", "restart"} {
		if acciones[accion] {
			t.Fatalf("la familia grupos expuso una acción de estado %q", accion)
		}
	}
}
