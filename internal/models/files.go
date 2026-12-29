// SPDX-License-Identifier: GPL-3.0-only

package models

import "time"

type EntradaArchivo struct {
	Nombre        string    `json:"nombre"`
	RutaRelativa  string    `json:"rutaRelativa"`
	EsDirectorio  bool      `json:"esDirectorio"`
	Tamano        int64     `json:"tamano,omitempty"`
	ModificadoUTC time.Time `json:"modificadoUtc,omitempty"`
	ETag          string    `json:"etag,omitempty"`
	SoloLectura   bool      `json:"soloLectura,omitempty"`
}

type ListarArchivosRequest struct {
	Raiz         string `json:"raiz"`
	RutaRelativa string `json:"rutaRelativa"`
	Busqueda     string `json:"busqueda,omitempty"`
}

type LeerArchivoRequest struct {
	Raiz             string `json:"raiz"`
	RutaRelativa     string `json:"rutaRelativa"`
	VerificarLectura bool   `json:"verificarLectura,omitempty"`
	MaximoBytes      int64  `json:"maximoBytes,omitempty"`
}

type TextoArchivo struct {
	Contenido    string `json:"contenido"`
	Version      string `json:"version,omitempty"`
	Tamano       int64  `json:"tamano"`
	Codificacion string `json:"codificacion"`
}

type TransferenciaRequest struct {
	Direccion         string        `json:"direccion"`
	Origen            string        `json:"origen"`
	Destino           string        `json:"destino"`
	Contexto          ContextoAzure `json:"contexto"`
	Colision          string        `json:"colision,omitempty"`
	Confirmado        bool          `json:"confirmado"`
	VersionBase       string        `json:"versionBase,omitempty"`
	FraseConfirmacion string        `json:"fraseConfirmacion,omitempty"`
}
