// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"github.com/felinovich/openaz-manager/internal/models"
)

type cloudAzure struct {
	Nombre              string
	ScmSuffix           string
	ScmASESuffixes      []string
	ResourceManagerBase string
}

var cloudsAzure = map[string]cloudAzure{
	"azurecloud": {
		Nombre: "AzureCloud", ScmSuffix: "azurewebsites.net",
		ScmASESuffixes:      []string{"p.azurewebsites.net", "appserviceenvironment.net"},
		ResourceManagerBase: "https://management.azure.com/",
	},
	"azurechinacloud": {
		Nombre: "AzureChinaCloud", ScmSuffix: "chinacloudsites.cn",
		ScmASESuffixes:      []string{"p.chinacloudsites.cn", "appserviceenvironment.cn"},
		ResourceManagerBase: "https://management.chinacloudapi.cn/",
	},
	"azureusgovernment": {
		Nombre: "AzureUSGovernment", ScmSuffix: "azurewebsites.us",
		ScmASESuffixes:      []string{"p.azurewebsites.us", "appserviceenvironment.us"},
		ResourceManagerBase: "https://management.usgovcloudapi.net/",
	},
	"azuregermancloud": {
		Nombre: "AzureGermanCloud", ScmSuffix: "azurewebsites.de",
		ScmASESuffixes:      []string{"p.azurewebsites.de", "appserviceenvironment.de"},
		ResourceManagerBase: "https://management.microsoftazure.de/",
	},
}

func validarHostSCMCloud(rawHost, nombreSitio string, cloud cloudAzure) bool {
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(rawHost), "."))
	nombreSitio = strings.ToLower(strings.TrimSpace(nombreSitio))
	if !nombreDNS.MatchString(nombreSitio) {
		return false
	}
	if host == nombreSitio+".scm."+cloud.ScmSuffix {
		return true
	}
	prefijo := nombreSitio + ".scm."
	resto := strings.TrimPrefix(host, prefijo)
	if resto == host || strings.Contains(resto, "..") {
		return false
	}
	partes := strings.Split(resto, ".")
	if len(partes) < 2 || !nombreDNS.MatchString(partes[0]) {
		return false
	}
	return slices.Contains(cloud.ScmASESuffixes, strings.Join(partes[1:], "."))
}

func nubeActiva(ctx context.Context, runner *Runner) (cloudAzure, error) {
	var nube struct {
		Name      string `json:"name"`
		Endpoints struct {
			ResourceManager string `json:"resourceManager"`
		} `json:"endpoints"`
	}
	if err := runner.JSON(ctx, []string{"cloud", "show", "--output", "json", "--only-show-errors"}, &nube); err != nil {
		return cloudAzure{}, err
	}
	cloud, ok := cloudsAzure[strings.ToLower(strings.TrimSpace(nube.Name))]
	if !ok {
		return cloudAzure{}, models.NuevoError(
			"nube_no_admitida",
			"La nube activa de Azure no tiene endpoints oficiales permitidos por OpenAz Manager.",
			nil,
			false,
		)
	}
	manager := strings.TrimSuffix(strings.TrimSpace(nube.Endpoints.ResourceManager), "/") + "/"
	if !strings.EqualFold(manager, cloud.ResourceManagerBase) {
		return cloudAzure{}, models.NuevoError(
			"nube_incoherente",
			"La nube activa de Azure no coincide con su endpoint Resource Manager oficial.",
			nil,
			false,
		)
	}
	return cloud, nil
}

func endpointResourceManager(cloud cloudAzure, ruta string) (string, error) {
	base, err := url.Parse(cloud.ResourceManagerBase)
	if err != nil || base.Scheme != "https" || base.Host == "" {
		return "", models.NuevoError(
			"nube_endpoint_invalido",
			"El endpoint Resource Manager de la nube activa no es válido.",
			nil,
			false,
		)
	}
	ref, err := url.Parse(strings.TrimPrefix(ruta, "/"))
	if err != nil || ref.IsAbs() || ref.Host != "" {
		return "", models.NuevoError(
			"arm_ruta_invalida",
			"La ruta de Resource Manager solicitada no es válida.",
			nil,
			false,
		)
	}
	return base.ResolveReference(ref).String(), nil
}
