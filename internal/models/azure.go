// SPDX-License-Identifier: GPL-3.0-only

package models

import (
	"fmt"
	"strings"
	"time"
)

type DiagnosticoAzure struct {
	Disponible      bool      `json:"disponible"`
	Ruta            string    `json:"ruta,omitempty"`
	Version         string    `json:"version,omitempty"`
	Actualizaciones []string  `json:"actualizaciones,omitempty"`
	Problema        *Problema `json:"problema,omitempty"`
}

type Cuenta struct {
	ID             string `json:"id"`
	Nombre         string `json:"nombre"`
	TenantID       string `json:"tenantId"`
	TenantNombre   string `json:"tenantNombre,omitempty"`
	Predeterminada bool   `json:"predeterminada"`
	Estado         string `json:"estado,omitempty"`
}

type Suscripcion struct {
	ID             string `json:"id"`
	Nombre         string `json:"nombre"`
	TenantID       string `json:"tenantId"`
	CuentaID       string `json:"cuentaId,omitempty"`
	Estado         string `json:"estado,omitempty"`
	Predeterminada bool   `json:"predeterminada"`
	Entorno        string `json:"entorno,omitempty"`
}

type PaginaRequest struct {
	Limite        int    `json:"limite,omitempty"`
	Continuacion  string `json:"continuacion,omitempty"`
	Busqueda      string `json:"busqueda,omitempty"`
	SuscripcionID string `json:"suscripcionId,omitempty"`
	Grupo         string `json:"grupo,omitempty"`
}

type Pagina[T any] struct {
	Elementos    []T        `json:"elementos"`
	Continuacion string     `json:"continuacion,omitempty"`
	Total        int        `json:"total"`
	Advertencias []Problema `json:"advertencias,omitempty"`
}

type ContextoAzure struct {
	CuentaID      string `json:"cuentaId"`
	TenantID      string `json:"tenantId"`
	SuscripcionID string `json:"suscripcionId"`
	Grupo         string `json:"grupo,omitempty"`
	RecursoID     string `json:"recursoId,omitempty"`
	TipoRecurso   string `json:"resourceType,omitempty"`
	KindRecurso   string `json:"resourceKind,omitempty"`
	Entorno       string `json:"entorno,omitempty"`
}

func (c ContextoAzure) Validar() error {
	if strings.TrimSpace(c.SuscripcionID) == "" {
		return NuevoError("contexto_incompleto", "Selecciona una suscripción antes de continuar.", nil, false)
	}
	if c.RecursoID != "" {
		segmentos := strings.Split(strings.Trim(c.RecursoID, "/"), "/")
		indiceSuscripcion := -1
		indiceGrupo := -1
		for i, segmento := range segmentos {
			switch strings.ToLower(segmento) {
			case "subscriptions":
				indiceSuscripcion = i
			case "resourcegroups":
				indiceGrupo = i
			}
		}
		if indiceSuscripcion < 0 || indiceSuscripcion+1 >= len(segmentos) ||
			!strings.EqualFold(segmentos[indiceSuscripcion+1], c.SuscripcionID) {
			return NuevoError("recurso_invalido", "El identificador del recurso no pertenece a la suscripción indicada.", nil, false)
		}
		if c.Grupo != "" && (indiceGrupo < 0 || indiceGrupo+1 >= len(segmentos) ||
			!strings.EqualFold(segmentos[indiceGrupo+1], c.Grupo)) {
			return NuevoError("recurso_grupo_invalido", "El identificador del recurso no pertenece al grupo indicado.", nil, false)
		}
	}
	return nil
}

type Recurso struct {
	Contexto    ContextoAzure     `json:"contexto"`
	ID          string            `json:"id"`
	Nombre      string            `json:"nombre"`
	Tipo        string            `json:"tipo"`
	Ubicacion   string            `json:"ubicacion,omitempty"`
	Grupo       string            `json:"grupo,omitempty"`
	Kind        string            `json:"kind,omitempty"`
	Etiquetas   map[string]string `json:"etiquetas,omitempty"`
	Plan        string            `json:"plan,omitempty"`
	URL         string            `json:"url,omitempty"`
	Estado      string            `json:"estado,omitempty"`
	Actualizado *time.Time        `json:"actualizado,omitempty"`
}

type Capacidad struct {
	Accion       string `json:"accion"`
	Nombre       string `json:"nombre"`
	Escritura    bool   `json:"escritura"`
	Destructiva  bool   `json:"destructiva"`
	Confirmacion string `json:"confirmacion,omitempty"`
	Disponible   bool   `json:"disponible"`
	Razon        string `json:"razon,omitempty"`
}

func IDFamilia(tipo string) string {
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	switch {
	case tipo == "microsoft.resources/resourcegroups":
		return "grupos"
	case tipo == "microsoft.web/sites", strings.HasPrefix(tipo, "microsoft.web/sites/"):
		partes := strings.Split(tipo, "/")
		for _, parte := range partes[2:] {
			segmentos := strings.Split(parte, ",")
			for _, segmento := range segmentos {
				if segmento == "functionapp" {
					return "functions"
				}
			}
		}
		for _, parte := range partes[2:] {
			for _, segmento := range strings.Split(parte, ",") {
				if segmento == "app" {
					return "appservice"
				}
			}
		}
		if tipo == "microsoft.web/sites" {
			return "appservice"
		}
		if strings.HasPrefix(tipo, "microsoft.web/sites/functionapp") {
			return "functions"
		}
		return "desconocido"
	case strings.HasPrefix(tipo, "microsoft.app/containerapps"):
		return "containerapps"
	case strings.HasPrefix(tipo, "microsoft.storage/"):
		return "storage"
	case strings.HasPrefix(tipo, "microsoft.compute/"):
		return "vm"
	case strings.HasPrefix(tipo, "microsoft.network/"):
		return "network"
	case strings.HasPrefix(tipo, "microsoft.keyvault/"):
		return "keyvault"
	case strings.HasPrefix(tipo, "microsoft.dbforpostgresql/"),
		strings.HasPrefix(tipo, "microsoft.dbformysql/"),
		strings.HasPrefix(tipo, "microsoft.sql/"):
		return "databases"
	case strings.HasPrefix(tipo, "microsoft.insights/"):
		return "monitor"
	default:
		return "desconocido"
	}
}

func RecursoCompleto(r string) error {
	partes := strings.Split(strings.Trim(r, "/"), "/")
	if len(partes) < 8 || !strings.EqualFold(partes[0], "subscriptions") {
		return fmt.Errorf("el identificador no tiene forma ARM")
	}
	return nil
}
