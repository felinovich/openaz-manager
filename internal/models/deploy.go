// SPDX-License-Identifier: GPL-3.0-only

package models

import "time"

type TecnologiaProyecto struct {
	Nombre     string   `json:"nombre"`
	Manifiesto string   `json:"manifiesto"`
	Comando    string   `json:"comando,omitempty"`
	Argumentos []string `json:"argumentos,omitempty"`
	Salida     string   `json:"salida,omitempty"`
}

type InspeccionProyecto struct {
	Raiz              string               `json:"raiz"`
	Tecnologias       []TecnologiaProyecto `json:"tecnologias"`
	Ambiguo           bool                 `json:"ambiguo"`
	Advertencias      []string             `json:"advertencias"`
	ArchivosExcluidos int                  `json:"archivosExcluidos"`
	BytesEstimados    int64                `json:"bytesEstimados"`
	InspeccionadoUTC  time.Time            `json:"inspeccionadoUtc"`
}

type PerfilPublicacion struct {
	ID                     string        `json:"id"`
	Nombre                 string        `json:"nombre"`
	Proyecto               string        `json:"proyecto"`
	Tecnologia             string        `json:"tecnologia"`
	Contexto               ContextoAzure `json:"contexto"`
	Familia                string        `json:"familia"`
	Slot                   string        `json:"slot,omitempty"`
	Entorno                string        `json:"entorno,omitempty"`
	Salida                 string        `json:"salida,omitempty"`
	Exclusiones            []string      `json:"exclusiones,omitempty"`
	VerificarSalud         bool          `json:"verificarSalud,omitempty"`
	RutaSalud              string        `json:"rutaSalud,omitempty"`
	RespuestaSaludEsperada string        `json:"respuestaSaludEsperada,omitempty"`
	ActualizadoUTC         time.Time     `json:"actualizadoUtc"`
}

type EmpaquetarRequest struct {
	Raiz        string   `json:"raiz"`
	Salida      string   `json:"salida"`
	Exclusiones []string `json:"exclusiones,omitempty"`
	MaximoBytes int64    `json:"maximoBytes,omitempty"`
}

type Paquete struct {
	Ruta      string    `json:"ruta"`
	Bytes     int64     `json:"bytes"`
	Archivos  int       `json:"archivos"`
	SHA256    string    `json:"sha256"`
	CreadoUTC time.Time `json:"creadoUtc"`
}

type VerificacionSalud struct {
	Estado        string    `json:"estado"`
	HTTP          int       `json:"http,omitempty"`
	Respuesta     string    `json:"respuesta,omitempty"`
	VerificadaUTC time.Time `json:"verificadaUtc"`
	Problema      *Problema `json:"problema,omitempty"`
}

type RevisionBuild struct {
	Tecnologia        string   `json:"tecnologia"`
	Salida            string   `json:"salida,omitempty"`
	Pasos             []string `json:"pasos"`
	Advertencias      []string `json:"advertencias,omitempty"`
	Huella            string   `json:"huella"`
	RequiereScript    bool     `json:"requiereScript"`
	LimitacionSandbox string   `json:"limitacionSandbox"`
}
