// SPDX-License-Identifier: GPL-3.0-only

package models

import "time"

type OperacionRequest struct {
	Accion       string            `json:"accion"`
	Familia      string            `json:"familia"`
	Contexto     ContextoAzure     `json:"contexto"`
	Nombre       string            `json:"nombre,omitempty"`
	Slot         string            `json:"slot,omitempty"`
	Parametros   map[string]string `json:"parametros,omitempty"`
	ExigirNombre string            `json:"exigirNombre,omitempty"`
	Origen       string            `json:"origen,omitempty"`
}

type Impacto struct {
	Descripcion      string   `json:"descripcion"`
	Advertencias     []string `json:"advertencias,omitempty"`
	Destructiva      bool     `json:"destructiva"`
	Produccion       bool     `json:"produccion"`
	RequiereTexto    string   `json:"requiereTexto,omitempty"`
	CosteDesconocido bool     `json:"costeDesconocido,omitempty"`
}

type OperacionPlan struct {
	ID                  string           `json:"id"`
	Request             OperacionRequest `json:"request"`
	Impacto             Impacto          `json:"impacto"`
	TokenConfirmacion   string           `json:"tokenConfirmacion"`
	Caduca              time.Time        `json:"caduca"`
	ComandoSeguro       string           `json:"comandoSeguro,omitempty"`
	CapacidadDisponible bool             `json:"capacidadDisponible"`
}

type IniciarOperacionRequest struct {
	PlanID            string `json:"planId"`
	TokenConfirmacion string `json:"tokenConfirmacion"`
	Confirmado        bool   `json:"confirmado"`
	FraseConfirmacion string `json:"fraseConfirmacion,omitempty"`
}

type EstadoTrabajo string

const (
	TrabajoPreparado         EstadoTrabajo = "preparado"
	TrabajoPendiente         EstadoTrabajo = "pendiente"
	TrabajoEjecutando        EstadoTrabajo = "ejecutando"
	TrabajoCompletado        EstadoTrabajo = "completado"
	TrabajoFallido           EstadoTrabajo = "fallido"
	TrabajoCancelacionPedida EstadoTrabajo = "cancelacion_pedida"
	TrabajoCancelado         EstadoTrabajo = "cancelado"
	TrabajoEstadoIncierto    EstadoTrabajo = "incierto"
)

type TrabajoSnapshot struct {
	ID             string        `json:"id"`
	PlanID         string        `json:"planId"`
	Tipo           string        `json:"tipo"`
	Contexto       ContextoAzure `json:"contexto"`
	Estado         EstadoTrabajo `json:"estado"`
	Hito           string        `json:"hito,omitempty"`
	Porcentaje     *float64      `json:"porcentaje,omitempty"`
	Bytes          int64         `json:"bytes,omitempty"`
	TotalBytes     int64         `json:"totalBytes,omitempty"`
	Advertencias   []Problema    `json:"advertencias,omitempty"`
	Mensaje        string        `json:"mensaje,omitempty"`
	Problema       *Problema     `json:"problema,omitempty"`
	CreadoUTC      time.Time     `json:"creadoUtc"`
	ActualizadoUTC time.Time     `json:"actualizadoUtc"`
	Secuencia      uint64        `json:"secuencia"`
	Cancelable     bool          `json:"cancelable"`
}

type EventoTrabajo struct {
	Tipo     string          `json:"tipo"`
	Trabajo  TrabajoSnapshot `json:"trabajo"`
	FechaUTC time.Time       `json:"fechaUtc"`
}
