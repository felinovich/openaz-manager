// SPDX-License-Identifier: GPL-3.0-only

package models

import "strings"

func (c ContextoAzure) ValidoPersistencia() error {
	if strings.TrimSpace(c.SuscripcionID) == "" || strings.TrimSpace(c.RecursoID) == "" {
		return NuevoError("contexto_incompleto", "Faltan la suscripción o el recurso.", nil, false)
	}
	return nil
}
