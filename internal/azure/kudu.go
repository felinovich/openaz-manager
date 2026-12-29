// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
<<<<<<< HEAD
	"net/http"
	"net/url"
	"path"
=======
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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

<<<<<<< HEAD
=======
type cloudAzure struct {
	Nombre              string
	ScmSuffix           string
	ResourceManagerBase string
}

var cloudsAzure = map[string]cloudAzure{
	"azurecloud": {
		Nombre: "AzureCloud", ScmSuffix: "azurewebsites.net",
		ResourceManagerBase: "https://management.azure.com/",
	},
	"azurechinacloud": {
		Nombre: "AzureChinaCloud", ScmSuffix: "chinacloudsites.cn",
		ResourceManagerBase: "https://management.chinacloudapi.cn/",
	},
	"azureusgovernment": {
		Nombre: "AzureUSGovernment", ScmSuffix: "azurewebsites.us",
		ResourceManagerBase: "https://management.usgovcloudapi.net/",
	},
	"azuregermancloud": {
		Nombre: "AzureGermanCloud", ScmSuffix: "azurewebsites.de",
		ResourceManagerBase: "https://management.microsoftazure.de/",
	},
}

var nombreDNS = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
	partes := strings.Split(strings.Trim(contexto.RecursoID, "/"), "/")
	nombre, ranura := "", ""
	for i, parte := range partes {
		switch {
		case strings.EqualFold(parte, "sites") && i+1 < len(partes):
			nombre = partes[i+1]
		case strings.EqualFold(parte, "slots") && i+1 < len(partes):
			ranura = partes[i+1]
		}
	}
	if nombre == "" {
		return destinoKudu{}, models.NuevoError("recurso_incompleto", "Selecciona una aplicación de App Service.", nil, false)
	}
	args := []string{
		"webapp", "show",
		"--subscription", contexto.SuscripcionID,
		"--resource-group", contexto.Grupo,
		"--name", nombre,
		"--output", "json", "--only-show-errors",
	}
	if ranura != "" {
		args = append(args, "--slot", ranura)
	}
	var sitio struct {
		DefaultHostName string   `json:"defaultHostName"`
		EnabledHosts    []string `json:"enabledHostNames"`
		RepositorySite  string   `json:"repositorySiteName"`
	}
	if err := k.runner.JSON(ctx, args, &sitio); err != nil {
		return destinoKudu{}, err
	}
	host := ""
	for _, candidato := range sitio.EnabledHosts {
		if strings.Contains(strings.ToLower(candidato), ".scm.") {
			host = candidato
			break
		}
	}
	if host == "" && sitio.RepositorySite != "" {
		host = sitio.RepositorySite
		if !strings.Contains(host, ".") {
			host += ".scm.azurewebsites.net"
		}
	}
	if host == "" {
		base := sitio.DefaultHostName
		partes := strings.SplitN(base, ".", 2)
		if len(partes) != 2 {
			return destinoKudu{}, models.NuevoError(
				"kudu_host_no_disponible",
				"Azure no informó el host de administración del sitio.",
				nil,
				false,
			)
		}
		host = partes[0] + ".scm." + partes[1]
	}
	base := "https://" + strings.TrimSuffix(host, "/")
	token, err := k.runner.Token(ctx, contexto.SuscripcionID, "https://management.azure.com/")
	if err != nil {
		return destinoKudu{}, err
	}
	return destinoKudu{BaseURL: base, Token: token}, nil
=======
	var nube struct {
		Name      string `json:"name"`
		Endpoints struct {
			ResourceManager string `json:"resourceManager"`
		} `json:"endpoints"`
	}
	if err := k.runner.JSON(ctx, []string{"cloud", "show", "--output", "json", "--only-show-errors"}, &nube); err != nil {
		return destinoKudu{}, err
	}
	cloud, ok := cloudsAzure[strings.ToLower(strings.TrimSpace(nube.Name))]
	if !ok {
		return destinoKudu{}, models.NuevoError(
			"kudu_cloud_no_admitido",
			"La nube activa de Azure no tiene un host Kudu oficial permitido por OpenAz Manager.",
			nil,
			false,
		)
	}
	manager := strings.TrimSuffix(strings.TrimSpace(nube.Endpoints.ResourceManager), "/") + "/"
	if !strings.EqualFold(manager, cloud.ResourceManagerBase) {
		return destinoKudu{}, models.NuevoError(
			"kudu_cloud_incoherente",
			"La configuración de Azure no coincide con el endpoint oficial del cloud activo.",
			nil,
			false,
		)
	}
	host, err := hostKuduARM(contexto.RecursoID, cloud)
	if err != nil {
		return destinoKudu{}, err
	}
	token, err := k.runner.Token(ctx, contexto.SuscripcionID, cloud.ResourceManagerBase)
	if err != nil {
		return destinoKudu{}, err
	}
	return destinoKudu{BaseURL: "https://" + host, Token: token}, nil
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
=======
	} else if metodo == http.MethodPut {
		req.Header.Set("If-None-Match", "*")
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	}
	res, err := k.cliente.Do(req)
	if err != nil {
		return nil, models.NuevoError("kudu_conexion", "No fue posible conectar con Kudu.", err, true)
	}
	return res, nil
}

func urlKudu(base, ruta string, directorio bool) (string, error) {
	baseURL, err := url.Parse(base)
<<<<<<< HEAD
	if err != nil || baseURL.Scheme != "https" && baseURL.Hostname() != "127.0.0.1" {
=======
	if err != nil || baseURL.User != nil {
		return "", models.NuevoError("kudu_url", "La dirección de Kudu no es válida.", nil, false)
	}
	host := strings.ToLower(baseURL.Hostname())
	loopback := (baseURL.Scheme == "http" && net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback())
	oficial := baseURL.Scheme == "https" && baseURL.Port() == "" && hostKuduOficial(host)
	if !loopback && !oficial {
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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

<<<<<<< HEAD
=======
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
	if !hostKuduOficial(host) {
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
	etiqueta := ""
	sufijo := ""
	for _, cloud := range cloudsAzure {
		marca := ".scm." + cloud.ScmSuffix
		if strings.HasSuffix(host, marca) {
			etiqueta, sufijo = strings.TrimSuffix(host, marca), cloud.ScmSuffix
			break
		}
	}
	if etiqueta == "" || suffixHostValido(sufijo) == false ||
		strings.Contains(etiqueta, ".") || !nombreDNS.MatchString(etiqueta) {
		return false
	}
	return true
}

func suffixHostValido(sufijo string) bool {
	switch sufijo {
	case "azurewebsites.net", "chinacloudsites.cn", "azurewebsites.us", "azurewebsites.de":
		return true
	default:
		return false
	}
}

>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
