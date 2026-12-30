// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"testing"

	"github.com/felinovich/openaz-manager/internal/models"
)

func TestClasificarRecursoWebUsaTipoYKindReales(t *testing.T) {
	for _, caso := range []struct {
		nombre, kind, esperado string
	}{
		{"function-app", "app,linux", "appservice"},
		{"app-normal", "functionapp,linux", "functions"},
		{"contains-function", "app,linux", "appservice"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			familia, err := ClasificarRecurso(models.Recurso{
				Nombre: caso.nombre,
				Grupo:  "rg-function-production",
				ID: "/subscriptions/sub/resourceGroups/rg-function-production/providers/" +
					"Microsoft.Web/sites/" + caso.nombre,
				Tipo: "Microsoft.Web/sites",
				Kind: caso.kind,
			})
			if err != nil {
				t.Fatal(err)
			}
			if familia != caso.esperado {
				t.Fatalf("familia=%q, se esperaba %q", familia, caso.esperado)
			}
		})
	}
}

func TestClasificarRecursoWebDesconocidoNoEligeFunctions(t *testing.T) {
	_, err := ClasificarRecurso(models.Recurso{
		Nombre: "function-default",
		ID:     "/subscriptions/sub/resourceGroups/function-rg/providers/Microsoft.Web/sites/function-default",
		Tipo:   "Microsoft.Web/sites",
	})
	if err == nil {
		t.Fatal("un sitio sin kind conocido se clasificó por nombre o ARM")
	}
}
func TestClasificarRecursoRechazaSubtipoWebFunctionapp(t *testing.T) {
	_, err := ClasificarRecurso(models.Recurso{
		Nombre: "function-default",
		ID:     "/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Web/sites/functionapp/function-default",
		Tipo:   "Microsoft.Web/sites/functionapp",
		Kind:   "functionapp,linux",
	})
	if err == nil {
		t.Fatal("se aceptó Microsoft.Web/sites/functionapp como tipo ARM")
	}
}
