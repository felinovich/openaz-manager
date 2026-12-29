// SPDX-License-Identifier: GPL-3.0-only

package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Problema es el contrato estable de error presentado a la interfaz.
type Problema struct {
	Codigo    string `json:"codigo"`
	Mensaje   string `json:"mensaje"`
	Detalle   string `json:"detalle,omitempty"`
	Reintento bool   `json:"reintento"`
}

// ErrorAplicacion conserva una causa interna sin incluirla en las respuestas.
type ErrorAplicacion struct {
	Problema
	Causa error `json:"-"`
}

func (e *ErrorAplicacion) Error() string {
	return e.Mensaje
}

func (e *ErrorAplicacion) Unwrap() error {
	return e.Causa
}

// MarshalJSON evita exponer la causa técnica al serializar errores.
func (e ErrorAplicacion) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.Problema)
}

func NuevoError(codigo, mensaje string, causa error, reintento bool) *ErrorAplicacion {
	detalle := ""
	if causa != nil {
		detalle = Depurar(causa.Error())
	}
	return &ErrorAplicacion{
		Problema: Problema{
			Codigo:    codigo,
			Mensaje:   mensaje,
			Detalle:   detalle,
			Reintento: reintento,
		},
		Causa: causa,
	}
}

// ComoProblema traduce errores desconocidos sin filtrar información sensible.
func ComoProblema(err error) Problema {
	if err == nil {
		return Problema{}
	}
	var appErr *ErrorAplicacion
	if e, ok := err.(*ErrorAplicacion); ok {
		appErr = e
	}
	if appErr == nil {
		return Problema{
			Codigo:  "error_interno",
			Mensaje: "No se pudo completar la operación.",
		}
	}
	return appErr.Problema
}

const maximoTextoDepurado = 4096

// Depurar elimina patrones habituales de credenciales y limita tamaños.
func Depurar(texto string) string {
	texto = strings.TrimSpace(texto)
	if len(texto) > maximoTextoDepurado {
		texto = texto[:maximoTextoDepurado] + "…"
	}
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	lineas := strings.Split(texto, "\n")
	for i, linea := range lineas {
		lower := strings.ToLower(linea)
		switch {
		case strings.Contains(lower, "accesstoken"),
			strings.Contains(lower, "access_token"),
			strings.Contains(lower, "refresh_token"),
			strings.Contains(lower, "client_secret"),
			strings.Contains(lower, "password="),
			strings.Contains(lower, "accountkey="),
			strings.Contains(lower, "sig="),
			strings.Contains(lower, "authorization: bearer"),
			strings.HasPrefix(lower, "bearer "):
			lineas[i] = "[dato sensible omitido]"
		}
	}
	texto = strings.Join(lineas, "\n")
	if !utf8.ValidString(texto) {
		texto = strings.ToValidUTF8(texto, "�")
	}
	return fmt.Sprintf("%s", texto)
}
