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
	Demostracion    bool      `json:"demostracion"`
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
	Entorno       string `json:"entorno,omitempty"`
}

func (c ContextoAzure) Validar() error {
	if strings.TrimSpace(c.SuscripcionID) == "" {
		return NuevoError("contexto_incompleto", "Selecciona una suscripción antes de continuar.", nil, false)
	}
	if c.RecursoID != "" && !strings.HasPrefix(strings.ToLower(c.RecursoID), "/subscriptions/") {
		return NuevoError("recurso_invalido", "El identificador del recurso no es válido.", nil, false)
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
	tipo = strings.ToLower(tipo)
	switch {
	case tipo == "microsoft.resources/resourcegroups":
		return "grupos"
	case strings.HasPrefix(tipo, "microsoft.web/sites"):
		if strings.Contains(tipo, "function") {
			return "functions"
		}
		return "appservice"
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
