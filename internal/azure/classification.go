// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"strings"

	"github.com/felinovich/openaz-manager/internal/models"
)

// ClasificarRecurso clasifica un recurso con los metadatos reales de Azure.
// En particular, no usa el nombre ni el identificador ARM para distinguir
// App Service de Functions.
func ClasificarRecurso(recurso models.Recurso) (string, error) {
	tipo := strings.ToLower(strings.TrimSpace(recurso.Tipo))
	kind := strings.ToLower(strings.TrimSpace(recurso.Kind))
	if tipo == "microsoft.web/sites" || tipo == "microsoft.web/sites/slots" {
		tokens := map[string]bool{}
		for _, token := range strings.FieldsFunc(kind, func(r rune) bool {
			return r == ',' || r == ';' || r == ' '
		}) {
			tokens[strings.TrimSpace(token)] = true
		}
		switch {
		case tokens["functionapp"] || tokens["functionapp,workflowapp"]:
			return "functions", nil
		case tokens["app"] || tokens["api"]:
			return "appservice", nil
		default:
			return "", models.NuevoError(
				"recurso_tipo_no_determinado",
				"Azure no indicó si este sitio es App Service o Functions. Se mantiene incompatible con las operaciones específicas.",
				nil,
				false,
			)
		}
	}
	if strings.HasPrefix(tipo, "microsoft.web/sites/") {
		return "", models.NuevoError(
			"recurso_tipo_no_admitido",
			"App Service y Functions usan Microsoft.Web/sites; la familia se distingue mediante kind.",
			nil,
			false,
		)
	}
	familia := models.IDFamilia(tipo)
	if familia == "desconocido" {
		return "", models.NuevoError(
			"recurso_tipo_no_admitido",
			"Este tipo de recurso no tiene un contrato de operaciones admitido.",
			nil,
			false,
		)
	}
	return familia, nil
}

func ClasificarContexto(contexto models.ContextoAzure) (string, error) {
	return ClasificarRecurso(models.Recurso{
		ID: contexto.RecursoID, Tipo: contexto.TipoRecurso, Kind: contexto.KindRecurso,
	})
}
