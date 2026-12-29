// SPDX-License-Identifier: GPL-3.0-only

package models

import "time"

type SerieMetrica struct {
	Nombre string         `json:"nombre"`
	Unidad string         `json:"unidad,omitempty"`
	Puntos []PuntoMetrica `json:"puntos"`
}

type PuntoMetrica struct {
	Fecha time.Time `json:"fecha"`
	Valor *float64  `json:"valor,omitempty"`
}

type ConsultaCoste struct {
	Contexto     ContextoAzure `json:"contexto"`
	Desde        time.Time     `json:"desde"`
	Hasta        time.Time     `json:"hasta"`
	Moneda       string        `json:"moneda,omitempty"`
	Granularidad string        `json:"granularidad,omitempty"`
}

type CosteResultado struct {
	Moneda       string           `json:"moneda,omitempty"`
	FechaDatoUTC *time.Time       `json:"fechaDatoUtc,omitempty"`
	Filas        []map[string]any `json:"filas"`
	Prevision    bool             `json:"prevision,omitempty"`
	Advertencias []Problema       `json:"advertencias,omitempty"`
}
