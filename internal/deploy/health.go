// SPDX-License-Identifier: GPL-3.0-only

package deploy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

type VerificadorSalud struct {
	Cliente      *http.Client
	PermitirHTTP bool
	Timeout      time.Duration
}

func NuevoVerificador(cliente *http.Client) *VerificadorSalud {
	if cliente == nil {
		cliente = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	return &VerificadorSalud{Cliente: cliente, Timeout: 15 * time.Second}
}

func (v *VerificadorSalud) Verificar(ctx context.Context, origen, ruta, esperado string) (models.VerificacionSalud, error) {
	base, err := url.Parse(origen)
	if err != nil || base.Scheme == "" || base.Host == "" || base.User != nil {
		return models.VerificacionSalud{}, models.NuevoError("salud_origen", "El origen de salud no es válido.", err, false)
	}
	if base.Scheme != "https" && !(v.PermitirHTTP && (base.Hostname() == "127.0.0.1" || base.Hostname() == "localhost")) {
		return models.VerificacionSalud{}, models.NuevoError("salud_https", "La comprobación de salud solo admite HTTPS.", nil, false)
	}
	rel, err := url.Parse(ruta)
	if err != nil || rel.IsAbs() || rel.Host != "" || rel.User != nil {
		return models.VerificacionSalud{}, models.NuevoError("salud_ruta", "La ruta de salud no es válida.", err, false)
	}
	destino := base.ResolveReference(rel)
	if destino.Scheme != base.Scheme || destino.Host != base.Host {
		return models.VerificacionSalud{}, models.NuevoError("salud_origen", "La comprobación intenta salir del origen autorizado.", nil, false)
	}
	verCtx, cancel := context.WithTimeout(ctx, v.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(verCtx, http.MethodGet, destino.String(), nil)
	if err != nil {
		return models.VerificacionSalud{}, err
	}
	resp, err := v.Cliente.Do(req)
	ahora := time.Now().UTC()
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return models.VerificacionSalud{}, ctx.Err()
		}
		if errors.Is(verCtx.Err(), context.Canceled) && ctx.Err() == nil {
			p := models.NuevoError(
				"salud_tiempo_agotado",
				"La comprobación de salud agotó el tiempo disponible.",
				verCtx.Err(),
				true,
			).Problema
			return models.VerificacionSalud{Estado: "incierto", Problema: &p, VerificadaUTC: ahora}, nil
		}
		p := models.NuevoError("salud_acceso", "No se pudo acceder a la ruta de salud.", err, true).Problema
		return models.VerificacionSalud{Estado: "incierto", Problema: &p, VerificadaUTC: ahora}, nil
	}
	defer resp.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	if err != nil {
		return models.VerificacionSalud{}, err
	}
	respuesta := strings.TrimSpace(string(datos))
	estado := "correcta"
	var problema *models.Problema
	if resp.StatusCode < 200 || resp.StatusCode >= 300 ||
		(esperado != "" && respuesta != esperado) {
		estado = "fallida"
		p := models.NuevoError("salud_fallida", "La aplicación no devolvió la respuesta de salud esperada.", nil, false).Problema
		problema = &p
	}
	return models.VerificacionSalud{
		Estado: estado, HTTP: resp.StatusCode, Respuesta: respuesta,
		VerificadaUTC: ahora, Problema: problema,
	}, nil
}
