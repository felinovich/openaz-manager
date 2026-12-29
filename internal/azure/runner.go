// SPDX-License-Identifier: GPL-3.0-only

package azure

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

const timeoutPredeterminado = 2 * time.Minute

type Ejecutable struct {
	Ruta       string
	Argumentos []string
	Nombre     string
}

func (e Ejecutable) Comando() *exec.Cmd {
	return exec.Command(e.Ruta, e.Argumentos...)
}

func DetectarAz() (Ejecutable, error) {
	return detectarAzConEntorno(os.Getenv)
}

func detectarAzConEntorno(getenv func(string) string) (Ejecutable, error) {
	var candidatos []string
	if valor := strings.TrimSpace(getenv("OPENAZ_AZ_PATH")); valor != "" {
		candidatos = append(candidatos, valor)
	}
	if ruta, err := exec.LookPath("az"); err == nil {
		candidatos = append(candidatos, ruta)
	}
	if runtime.GOOS == "windows" {
		raizPrograma := getenv("ProgramFiles")
		local := getenv("LOCALAPPDATA")
		candidatos = append(candidatos,
			filepath.Join(raizPrograma, `Microsoft SDKs\Azure\CLI2\wbin\az.cmd`),
			filepath.Join(local, `Programs\Microsoft Azure CLI\bin\az.cmd`),
		)
	} else {
		candidatos = append(candidatos,
			"/opt/homebrew/bin/az",
			"/usr/local/bin/az",
			"/opt/az/bin/az",
		)
	}
	seen := map[string]bool{}
	for _, candidato := range candidatos {
		if candidato == "" || seen[candidato] {
			continue
		}
		seen[candidato] = true
		info, err := os.Stat(candidato)
		if err != nil || info.IsDir() || info.Mode().Perm()&0111 == 0 {
			continue
		}
		return resolverEjecutable(candidato)
	}
	return Ejecutable{}, models.NuevoError(
		"az_no_encontrado",
		"No se encontró Azure CLI. Instala az o configura OPENAZ_AZ_PATH.",
		nil,
		false,
	)
}

func resolverEjecutable(ruta string) (Ejecutable, error) {
	nombre := filepath.Base(ruta)
	ext := strings.ToLower(filepath.Ext(ruta))
	if ext == ".cmd" || ext == ".bat" {
		raizCLI := filepath.Clean(filepath.Join(filepath.Dir(ruta), ".."))
		python := filepath.Join(raizCLI, "python.exe")
		script := filepath.Join(raizCLI, "Lib", "site-packages", "azure", "cli", "__main__.py")
		if _, err := os.Stat(script); err == nil {
			if _, err := os.Stat(python); err == nil {
				return Ejecutable{Ruta: python, Argumentos: []string{script}, Nombre: nombre}, nil
			}
		}
		return Ejecutable{}, models.NuevoError(
			"az_windows_no_seguro",
			"No se pudo localizar la instalación de Azure CLI sin usar un intérprete de comandos.",
			fmt.Errorf("no se halló Python de Azure CLI junto a %s", ruta),
			false,
		)
	}
	return Ejecutable{Ruta: ruta, Nombre: nombre}, nil
}

type ResultadoCLI struct {
	Stdout   []byte
	Stderr   string
	Args     []string
	Duracion time.Duration
}

type Runner struct {
	Ejecutable Ejecutable
	Entorno    []string
	Timeout    time.Duration
}

func NuevoRunner(e Ejecutable) *Runner {
	return &Runner{Ejecutable: e, Timeout: timeoutPredeterminado}
}

func (r *Runner) Version(ctx context.Context) (map[string]any, error) {
	var salida map[string]any
	err := r.JSON(ctx, []string{"version", "--output", "json", "--only-show-errors"}, &salida)
	return salida, err
}

func (r *Runner) JSON(ctx context.Context, args []string, destino any) error {
	res, err := r.Ejecutar(ctx, args)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(res.Stdout)) == 0 {
		return models.NuevoError("az_respuesta_vacia", "Azure CLI devolvió una respuesta vacía.", nil, false)
	}
	if err := json.Unmarshal(res.Stdout, destino); err != nil {
		return models.NuevoError(
			"az_json_invalido",
			"Azure CLI devolvió datos que no se pudieron interpretar.",
			fmt.Errorf("%w: %s", err, models.Depurar(string(res.Stdout))),
			false,
		)
	}
	return nil
}

func (r *Runner) Ejecutar(ctx context.Context, args []string) (ResultadoCLI, error) {
	if r == nil || r.Ejecutable.Ruta == "" {
		return ResultadoCLI{}, models.NuevoError("az_no_configurado", "Azure CLI no está configurado.", nil, false)
	}
	limpios, err := validarArgumentos(args)
	if err != nil {
		return ResultadoCLI{}, err
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = timeoutPredeterminado
	}
	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	todosArgs := append([]string{}, r.Ejecutable.Argumentos...)
	todosArgs = append(todosArgs, limpios...)
	cmd := exec.CommandContext(execCtx, r.Ejecutable.Ruta, todosArgs...)
	cmd.Env = append(os.Environ(), r.Entorno...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	inicio := time.Now()
	err = cmd.Run()
	resultado := ResultadoCLI{
		Stdout:   stdout.Bytes(),
		Stderr:   models.Depurar(stderr.String()),
		Args:     append([]string(nil), limpios...),
		Duracion: time.Since(inicio),
	}
	if err != nil {
		causa := err
		if execCtx.Err() != nil {
			causa = execCtx.Err()
		}
		mensaje := "Azure CLI no pudo completar la consulta."
		codigo := "az_fallo"
		reintento := false
		if errors.Is(causa, context.Canceled) {
			codigo, mensaje = "operacion_cancelada", "La operación fue cancelada."
		} else if errors.Is(causa, context.DeadlineExceeded) {
			codigo, mensaje, reintento = "az_tiempo_agotado", "Azure CLI no respondió a tiempo.", true
		}
		errores := stderr.String()
		if strings.Contains(strings.ToLower(errores), "az login") {
			codigo = "sesion_vencida"
			mensaje = "La sesión de Azure ha vencido. Inicia sesión de nuevo."
		} else {
			codigo, mensaje, reintento = clasificarErrorCLI(errores)
		}
		detalle := fmt.Errorf("%w; stderr: %s", causa, models.Depurar(errores))
		return resultado, models.NuevoError(codigo, mensaje, detalle, reintento)
	}
	return resultado, nil
}

func clasificarErrorCLI(stderr string) (string, string, bool) {
	texto := strings.ToLower(stderr)
	switch {
	case strings.Contains(texto, "status: 401"),
		strings.Contains(texto, "unauthorized"),
		strings.Contains(texto, "authentication token"):
		return "sesion_vencida", "La sesión de Azure ha vencido. Inicia sesión de nuevo.", false
	case strings.Contains(texto, "status: 403"),
		strings.Contains(texto, "authorizationfailed"),
		strings.Contains(texto, "forbidden"):
		return "sin_permiso", "La cuenta no tiene permisos para esta consulta u operación.", false
	case strings.Contains(texto, "status: 404"),
		strings.Contains(texto, "resourcenotfound"),
		strings.Contains(texto, "not found"):
		return "recurso_no_encontrado", "El destino ya no existe o cambió. Vuelve a consultarlo.", false
	case strings.Contains(texto, "status: 409"), strings.Contains(texto, "conflict"):
		return "conflicto_azure", "Azure informó un conflicto. Comprueba el estado antes de repetir una escritura.", false
	case strings.Contains(texto, "status: 412"), strings.Contains(texto, "preconditionfailed"):
		return "version_modificada", "El recurso cambió después de prepararse. Vuelve a revisar el impacto.", false
	case strings.Contains(texto, "status: 429"), strings.Contains(texto, "too many requests"):
		return "limite_azure", "Azure limitó temporalmente las solicitudes. Reintenta más tarde.", true
	case strings.Contains(texto, "status: 5"), strings.Contains(texto, "internal server error"):
		return "azure_temporal", "Azure no está disponible temporalmente. Puedes reintentar la consulta.", true
	case strings.Contains(texto, "not recognized as an az command"),
		strings.Contains(texto, "az extension add"):
		return "extension_ausente", "Falta una extensión de Azure CLI. Instálala manualmente tras revisar su procedencia.", false
	default:
		return "az_fallo", "Azure CLI no pudo completar la consulta.", false
	}
}

var comandosPermitidos = map[string]bool{
	"version": true, "login": true, "logout": true, "account": true, "group": true, "resource": true,
	"webapp": true, "functionapp": true, "containerapp": true,
	"storage": true, "vm": true, "network": true, "keyvault": true,
	"postgres": true, "mysql": true, "sql": true, "monitor": true,
	"consumption": true, "costmanagement": true, "rest": true,
}

func validarArgumentos(args []string) ([]string, error) {
	if len(args) == 0 || !comandosPermitidos[args[0]] {
		return nil, models.NuevoError(
			"comando_no_admitido",
			"Esta orden de Azure CLI no está admitida por OpenAz Manager.",
			nil,
			false,
		)
	}
	limpios := make([]string, len(args))
	copy(limpios, args)
	for _, arg := range limpios {
		if arg == "" || strings.ContainsRune(arg, '\x00') {
			return nil, models.NuevoError("argumento_invalido", "La orden contiene un argumento no válido.", nil, false)
		}
		if strings.ContainsAny(arg, "\r\n") {
			return nil, models.NuevoError("argumento_invalido", "Los argumentos no pueden contener saltos de línea.", nil, false)
		}
	}
	return limpios, nil
}

// ComandoVisible produce una representación únicamente para diagnosticar comandos
// sin secretos. Los adaptadores no aceptan parámetros de credenciales.
func ComandoVisible(args []string) string {
	ordenados := append([]string(nil), args...)
	partes := make([]string, 0, len(ordenados)+1)
	partes = append(partes, "az")
	for _, parte := range ordenados {
		parts := strings.SplitN(parte, "=", 2)
		if len(parts) == 2 && esSensible(parts[0]) {
			parte = parts[0] + "=***"
		}
		partes = append(partes, quoteVisible(parte))
	}
	return strings.Join(partes, " ")
}

func esSensible(clave string) bool {
	k := strings.ToLower(clave)
	return strings.Contains(k, "token") || strings.Contains(k, "secret") ||
		strings.Contains(k, "password") || strings.Contains(k, "key") ||
		strings.Contains(k, "signature")
}

func quoteVisible(valor string) string {
	if valor != "" && !strings.ContainsAny(valor, " \t'\"\\;$&|<>`()") {
		return valor
	}
	return "'" + strings.ReplaceAll(valor, "'", "'\"'\"'") + "'"
}

func ClavesOrdenadas(m map[string]any) []string {
	claves := make([]string, 0, len(m))
	for clave := range m {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	return claves
}
