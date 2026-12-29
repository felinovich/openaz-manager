// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

const maximoArchivoKudu = 25 << 20

type EntradaKudu struct {
	Nombre        string
	Ruta          string
	EsDirectorio  bool
	Tamano        int64
	ModificadoUTC time.Time
	ETag          string
}

type destinoKudu struct {
	BaseURL string
	Token   string
}

var nombreDNS = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

type Kudu struct {
	cliente  *http.Client
	runner   *Runner
	resolver func(context.Context, models.ContextoAzure) (destinoKudu, error)
}

func NuevoKudu(r *Runner) *Kudu {
	k := &Kudu{
		runner: r,
		cliente: &http.Client{
			Timeout: 5 * time.Minute,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
	k.resolver = k.resolverReal
	return k
}

func (k *Kudu) resolverReal(ctx context.Context, contexto models.ContextoAzure) (destinoKudu, error) {
	if err := contexto.Validar(); err != nil {
		return destinoKudu{}, err
	}
	familia, err := ClasificarContexto(contexto)
	if err != nil || (familia != "appservice" && familia != "functions") {
		return destinoKudu{}, models.NuevoError(
			"kudu_no_admitido",
			"Este tipo de recurso no expone un endpoint Kudu compatible.",
			err,
			false,
		)
	}
	cloud, err := nubeActiva(ctx, k.runner)
	if err != nil {
		return destinoKudu{}, err
	}
	host, err := k.hostKuduAzure(ctx, contexto, familia, cloud)
	if err != nil {
		return destinoKudu{}, err
	}
	token, err := k.runner.Token(ctx, contexto.SuscripcionID, cloud.ResourceManagerBase)
	if err != nil {
		return destinoKudu{}, err
	}
	return destinoKudu{BaseURL: "https://" + host, Token: token}, nil
}

func (k *Kudu) hostKuduAzure(
	ctx context.Context,
	contexto models.ContextoAzure,
	familia string,
	cloud cloudAzure,
) (string, error) {
	comando := "webapp"
	if familia == "functions" {
		comando = "functionapp"
	}
	nombre, ranura := nombreApp(contexto.RecursoID), ranuraApp(contexto.RecursoID)
	args := []string{
		comando, "show",
		"--subscription", contexto.SuscripcionID,
		"--resource-group", contexto.Grupo,
		"--name", nombre,
		"--output", "json", "--only-show-errors",
	}
	if ranura != "" {
		args = append(args, "--slot", ranura)
	}
	var sitio struct {
		ScmHostName        string   `json:"scmHostName"`
		ScmURI             string   `json:"scmUri"`
		RepositorySiteName string   `json:"repositorySiteName"`
		DefaultHostName    string   `json:"defaultHostName"`
		EnabledHostNames   []string `json:"enabledHostNames"`
		HostNames          []string `json:"hostNames"`
		HostNameSSLStates  []struct {
			Name string `json:"name"`
		} `json:"hostNameSslStates"`
		Properties *struct {
			ScmHostName        string   `json:"scmHostName"`
			ScmURI             string   `json:"scmUri"`
			RepositorySiteName string   `json:"repositorySiteName"`
			DefaultHostName    string   `json:"defaultHostName"`
			EnabledHostNames   []string `json:"enabledHostNames"`
			HostNames          []string `json:"hostNames"`
		} `json:"properties"`
	}
	if err := k.runner.JSON(ctx, args, &sitio); err != nil {
		return "", err
	}
	esperado := nombre
	if ranura != "" {
		esperado += "-" + ranura
	}
	esperado = strings.ToLower(esperado)
	candidatos := []string{
		sitio.ScmHostName, sitio.ScmURI, sitio.DefaultHostName,
	}
	candidatos = append(candidatos, sitio.EnabledHostNames...)
	candidatos = append(candidatos, sitio.HostNames...)
	for _, estado := range sitio.HostNameSSLStates {
		candidatos = append(candidatos, estado.Name)
	}
	repositorio := sitio.RepositorySiteName
	if sitio.Properties != nil {
		candidatos = append(candidatos,
			sitio.Properties.ScmHostName,
			sitio.Properties.ScmURI,
			sitio.Properties.DefaultHostName,
		)
		candidatos = append(candidatos, sitio.Properties.EnabledHostNames...)
		candidatos = append(candidatos, sitio.Properties.HostNames...)
		if repositorio == "" {
			repositorio = sitio.Properties.RepositorySiteName
		}
	}
	encontroSCM := false
	for _, candidato := range candidatos {
		host, contieneSCM, err := normalizarHostSCM(candidato)
		if err != nil {
			return "", err
		}
		if !contieneSCM {
			continue
		}
		encontroSCM = true
		if !validarHostSCMCloud(host, esperado, cloud) {
			return "", models.NuevoError(
				"kudu_host_no_admitido",
				"Azure devolvió un host SCM que no coincide con el recurso ni con la allowlist de la nube activa.",
				fmt.Errorf("host SCM %q, recurso %q", host, esperado),
				false,
			)
		}
		return host, nil
	}
	if encontroSCM {
		return "", models.NuevoError(
			"kudu_host_no_admitido",
			"No fue posible validar el host SCM indicado por Azure.",
			nil,
			false,
		)
	}
	if repositorio != "" {
		repositorio = strings.ToLower(strings.TrimSpace(repositorio))
		if !strings.EqualFold(repositorio, esperado) {
			return "", models.NuevoError(
				"kudu_host_incoherente",
				"El nombre SCM comunicado por Azure no coincide con el sitio y la ranura preparados.",
				nil,
				false,
			)
		}
		host := repositorio + ".scm." + cloud.ScmSuffix
		if validarHostSCMCloud(host, esperado, cloud) {
			return host, nil
		}
	}
	return hostKuduARM(contexto.RecursoID, cloud)
}

func normalizarHostSCM(raw string) (string, bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false, nil
	}
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.User != nil || u.Host == "" || u.Port() != "" {
			return "", true, models.NuevoError(
				"kudu_host_no_admitido",
				"Azure devolvió una dirección SCM que no es un endpoint HTTPS estándar.",
				err,
				false,
			)
		}
		raw = u.Hostname()
	}
	host := strings.ToLower(strings.TrimSuffix(raw, "."))
	return host, strings.Contains(host, ".scm."), nil
}

func (k *Kudu) Listar(ctx context.Context, contexto models.ContextoAzure, ruta string) ([]EntradaKudu, error) {
	destino, err := k.resolver(ctx, contexto)
	if err != nil {
		return nil, err
	}
	u, err := urlKudu(destino.BaseURL, ruta, true)
	if err != nil {
		return nil, err
	}
	res, err := k.peticion(ctx, http.MethodGet, u, destino.Token, nil, "")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if err := estadoKudu(res); err != nil {
		return nil, err
	}
	var crudos []struct {
		Name     string `json:"name"`
		Path     string `json:"path"`
		Dir      bool   `json:"dir"`
		Size     int64  `json:"size"`
		Modified string `json:"modified_time"`
		ETag     string `json:"etag"`
		HRef     string `json:"href"`
	}
	dec := json.NewDecoder(io.LimitReader(res.Body, maximoArchivoKudu))
	if err := dec.Decode(&crudos); err != nil {
		return nil, models.NuevoError("kudu_respuesta", "Kudu devolvió un listado no válido.", err, true)
	}
	resultado := make([]EntradaKudu, 0, len(crudos))
	for _, item := range crudos {
		modificado, _ := time.Parse(time.RFC3339, item.Modified)
		rutaItem := item.Path
		if rutaItem == "" && item.HRef != "" {
			if referencia, errorURL := url.Parse(item.HRef); errorURL == nil {
				rutaItem = referencia.Path
			}
		}
		resultado = append(resultado, EntradaKudu{
			Nombre: item.Name, Ruta: rutaItem, EsDirectorio: item.Dir,
			Tamano: item.Size, ModificadoUTC: modificado, ETag: strings.Trim(item.ETag, "\""),
		})
	}
	return resultado, nil
}

func (k *Kudu) Leer(ctx context.Context, contexto models.ContextoAzure, ruta string, maximo int64) ([]byte, string, error) {
	if maximo <= 0 || maximo > maximoArchivoKudu {
		maximo = maximoArchivoKudu
	}
	destino, err := k.resolver(ctx, contexto)
	if err != nil {
		return nil, "", err
	}
	u, err := urlKudu(destino.BaseURL, ruta, false)
	if err != nil {
		return nil, "", err
	}
	res, err := k.peticion(ctx, http.MethodGet, u, destino.Token, nil, "")
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if err := estadoKudu(res); err != nil {
		return nil, "", err
	}
	datos, err := io.ReadAll(io.LimitReader(res.Body, maximo+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(datos)) > maximo {
		return nil, "", models.NuevoError("archivo_grande", "El archivo remoto supera el límite seguro.", nil, false)
	}
	return datos, strings.Trim(res.Header.Get("ETag"), "\""), nil
}

func (k *Kudu) Descargar(
	ctx context.Context,
	contexto models.ContextoAzure,
	ruta string,
	destino io.Writer,
	maximo int64,
	progreso func(int64, int64),
) (int64, string, error) {
	if maximo <= 0 || maximo > 1<<30 {
		maximo = maximoArchivoKudu
	}
	resolver, err := k.resolver(ctx, contexto)
	if err != nil {
		return 0, "", err
	}
	u, err := urlKudu(resolver.BaseURL, ruta, false)
	if err != nil {
		return 0, "", err
	}
	res, err := k.peticion(ctx, http.MethodGet, u, resolver.Token, nil, "")
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()
	if err := estadoKudu(res); err != nil {
		return 0, "", err
	}
	if res.ContentLength > maximo {
		return 0, "", models.NuevoError("archivo_grande", "El archivo remoto supera el límite de transferencia.", nil, false)
	}
	contador := &contadorLectura{Reader: res.Body, total: res.ContentLength, progreso: progreso}
	escritos, err := io.Copy(destino, io.LimitReader(contador, maximo+1))
	if err != nil {
		return escritos, "", err
	}
	if escritos > maximo {
		return escritos, "", models.NuevoError("archivo_grande", "El archivo remoto supera el límite de transferencia.", nil, false)
	}
	return escritos, strings.Trim(res.Header.Get("ETag"), "\""), nil
}

type contadorLectura struct {
	io.Reader
	leidos   int64
	total    int64
	progreso func(int64, int64)
}

func (c *contadorLectura) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p)
	c.leidos += int64(n)
	if n > 0 && c.progreso != nil {
		c.progreso(c.leidos, c.total)
	}
	return n, err
}

func (k *Kudu) Escribir(ctx context.Context, contexto models.ContextoAzure, ruta string, contenido io.Reader, tamaño int64, etag string) (string, error) {
	if tamaño < 0 || tamaño > 1<<30 {
		return "", models.NuevoError("transferencia_tamano", "El archivo supera el límite de transferencia configurado.", nil, false)
	}
	destino, err := k.resolver(ctx, contexto)
	if err != nil {
		return "", err
	}
	u, err := urlKudu(destino.BaseURL, ruta, false)
	if err != nil {
		return "", err
	}
	res, err := k.peticion(ctx, http.MethodPut, u, destino.Token, contenido, etag)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if err := estadoKudu(res); err != nil {
		return "", err
	}
	return strings.Trim(res.Header.Get("ETag"), "\""), nil
}

func (k *Kudu) CrearDirectorio(ctx context.Context, contexto models.ContextoAzure, ruta string) error {
	destino, err := k.resolver(ctx, contexto)
	if err != nil {
		return err
	}
	u, err := urlKudu(destino.BaseURL, ruta, true)
	if err != nil {
		return err
	}
	res, err := k.peticion(ctx, http.MethodPut, u, destino.Token, strings.NewReader(""), "")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return estadoKudu(res)
}

func (k *Kudu) Eliminar(ctx context.Context, contexto models.ContextoAzure, ruta string, directorio bool) error {
	destino, err := k.resolver(ctx, contexto)
	if err != nil {
		return err
	}
	u, err := urlKudu(destino.BaseURL, ruta, directorio)
	if err != nil {
		return err
	}
	res, err := k.peticion(ctx, http.MethodDelete, u, destino.Token, nil, "")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return estadoKudu(res)
}

func (k *Kudu) peticion(ctx context.Context, metodo, endpoint, token string, cuerpo io.Reader, etag string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, metodo, endpoint, cuerpo)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "OpenAz-Manager/0.1")
	if etag != "" {
		req.Header.Set("If-Match", `"`+strings.Trim(etag, "\"")+`"`)
	} else if metodo == http.MethodPut {
		req.Header.Set("If-None-Match", "*")
	}
	res, err := k.cliente.Do(req)
	if err != nil {
		return nil, models.NuevoError("kudu_conexion", "No fue posible conectar con Kudu.", err, true)
	}
	return res, nil
}

func urlKudu(base, ruta string, directorio bool) (string, error) {
	baseURL, err := url.Parse(base)
	if err != nil || baseURL.User != nil {
		return "", models.NuevoError("kudu_url", "La dirección de Kudu no es válida.", nil, false)
	}
	host := strings.ToLower(baseURL.Hostname())
	loopback := (baseURL.Scheme == "http" && net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback())
	oficial := baseURL.Scheme == "https" && baseURL.Port() == "" && hostKuduOficial(host)
	if !loopback && !oficial {
		return "", models.NuevoError("kudu_url", "La dirección de Kudu no usa HTTPS.", nil, false)
	}
	ruta, err = rutaRemotaSegura(ruta)
	if err != nil {
		return "", err
	}
	baseURL.Path = path.Join("/api/vfs", strings.TrimPrefix(ruta, "/"))
	if directorio && !strings.HasSuffix(baseURL.Path, "/") {
		baseURL.Path += "/"
	}
	baseURL.RawQuery = ""
	baseURL.Fragment = ""
	return baseURL.String(), nil
}

func hostKuduARM(id string, cloud cloudAzure) (string, error) {
	partes := strings.Split(strings.Trim(id, "/"), "/")
	indiceProvider := -1
	for i, parte := range partes {
		if strings.EqualFold(parte, "providers") {
			indiceProvider = i
			break
		}
	}
	if indiceProvider < 0 || indiceProvider+3 >= len(partes) ||
		!strings.EqualFold(partes[indiceProvider+1], "Microsoft.Web") ||
		!strings.EqualFold(partes[indiceProvider+2], "sites") {
		return "", models.NuevoError(
			"kudu_recurso_invalido",
			"El recurso ARM seleccionado no es un sitio de App Service.",
			nil,
			false,
		)
	}
	nombre, ranura := partes[indiceProvider+3], ""
	resto := partes[indiceProvider+4:]
	switch {
	case len(resto) == 0:
	case len(resto) == 2 && strings.EqualFold(resto[0], "slots"):
		ranura = resto[1]
	default:
		return "", models.NuevoError(
			"kudu_recurso_invalido",
			"El identificador ARM no representa directamente un sitio o una ranura Kudu.",
			nil,
			false,
		)
	}
	nombre = strings.ToLower(strings.TrimSpace(nombre))
	ranura = strings.ToLower(strings.TrimSpace(ranura))
	etiqueta := nombre
	if ranura != "" {
		etiqueta += "-" + ranura
	}
	if !nombreDNS.MatchString(nombre) || (ranura != "" && !nombreDNS.MatchString(ranura)) ||
		!nombreDNS.MatchString(etiqueta) {
		return "", models.NuevoError(
			"kudu_host_invalido",
			"El identificador ARM no permite construir un host Kudu seguro.",
			nil,
			false,
		)
	}
	host := etiqueta + ".scm." + cloud.ScmSuffix
	if !validarHostSCMCloud(host, etiqueta, cloud) {
		return "", models.NuevoError(
			"kudu_host_invalido",
			"El host Kudu calculado no pertenece a un dominio oficial del cloud activo.",
			nil,
			false,
		)
	}
	return host, nil
}

func hostKuduOficial(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	indice := strings.Index(host, ".scm.")
	if indice <= 0 {
		return false
	}
	etiqueta := host[:indice]
	for _, cloud := range cloudsAzure {
		if validarHostSCMCloud(host, etiqueta, cloud) {
			return true
		}
	}
	return false
}

func rutaRemotaSegura(ruta string) (string, error) {
	ruta = strings.ReplaceAll(ruta, "\\", "/")
	if ruta == "" {
		ruta = "/site/wwwroot"
	}
	original := strings.Split(ruta, "/")
	for _, segmento := range original {
		if segmento == ".." || strings.ContainsRune(segmento, '\x00') {
			return "", models.NuevoError("ruta_remota_invalida", "La ruta remota no es válida.", nil, false)
		}
	}
	limpia := path.Clean("/" + strings.TrimPrefix(ruta, "/"))
	return limpia, nil
}

func estadoKudu(res *http.Response) error {
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}
	fragmento, _ := io.ReadAll(io.LimitReader(res.Body, 16<<10))
	cuerpo := models.Depurar(string(fragmento))
	switch res.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return models.NuevoError("kudu_permiso", "No hay permiso para acceder a Kudu.", fmt.Errorf("HTTP %d: %s", res.StatusCode, cuerpo), false)
	case http.StatusNotFound:
		return models.NuevoError("archivo_remoto_no_encontrado", "El archivo o carpeta remotos no existen.", nil, false)
	case http.StatusPreconditionFailed:
		return models.NuevoError("archivo_modificado", "El archivo remoto cambió desde la última lectura.", nil, true)
	case http.StatusConflict:
		return models.NuevoError("conflicto_archivo_remoto", "Kudu encontró un conflicto de escritura.", errors.New(cuerpo), false)
	case http.StatusTooManyRequests:
		return models.NuevoError("kudu_limite", "Kudu limitó temporalmente las solicitudes.", errors.New(cuerpo), true)
	default:
		return models.NuevoError("kudu_fallo", "Kudu no pudo completar la operación de archivos.", fmt.Errorf("HTTP %d: %s", res.StatusCode, cuerpo), res.StatusCode >= 500)
	}
}
