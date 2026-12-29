// SPDX-License-Identifier: GPL-3.0-only

package deploy

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/felinovich/openaz-manager/internal/models"
)

type PasoBuild struct {
	Nombre     string
	Ejecutable string
	Argumentos []string
	Directorio string
	Entorno    []string
	Salida     string
	Remoto     bool
}

type PlanBuild struct {
	Tecnologia   string
	Salida       string
	Pasos        []PasoBuild
	Advertencias []string
}

func PrepararBuild(raiz, tecnologia, destino string) (PlanBuild, error) {
	return PrepararBuildConContexto(context.Background(), raiz, tecnologia, destino)
}

func PrepararBuildConContexto(ctx context.Context, raiz, tecnologia, destino string) (PlanBuild, error) {
	inspeccion, err := InspeccionarConContexto(ctx, raiz)
	if err != nil {
		return PlanBuild{}, err
	}
	seleccionada, err := tecnologiaParaBuild(inspeccion, tecnologia)
	if err != nil {
		return PlanBuild{}, err
	}
	raizTrabajo := filepath.Join(destino, "fuente")
	if err := copiarFuente(ctx, inspeccion.Raiz, raizTrabajo); err != nil {
		return PlanBuild{}, err
	}
	directorioSalida := filepath.Join(destino, "build")
	plan := PlanBuild{Tecnologia: seleccionada.Nombre, Salida: seleccionada.Salida}
	absManifiesto := filepath.Join(raizTrabajo, filepath.FromSlash(seleccionada.Manifiesto))
	subproyecto := filepath.Dir(absManifiesto)
	normalizarSalida := func(valor string) string {
		return filepath.Clean(filepath.Join(subproyecto, filepath.FromSlash(valor)))
	}
	segun := strings.ToLower(seleccionada.Nombre)
	switch {
	case segun == "go":
		plan.Salida = directorioSalida
		plan.Pasos = []PasoBuild{{
			Nombre:     "go build",
			Ejecutable: "go",
			Argumentos: []string{"build", "-trimpath", "-o", filepath.Join(directorioSalida, nombreEjecutable()), "."},
			Directorio: subproyecto,
			Entorno:    []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0"},
		}}
	case segun == ".net":
		plan.Salida = directorioSalida
		plan.Pasos = []PasoBuild{{
			Nombre:     "dotnet publish",
			Ejecutable: "dotnet",
			Argumentos: []string{"publish", absManifiesto, "-c", "Release", "-o", directorioSalida, "--runtime", "linux-x64", "--self-contained", "false"},
			Directorio: subproyecto,
		}}
	case segun == "node.js":
		comandos, salida, advertencias, err := buildNode(subproyecto)
		if err != nil {
			return PlanBuild{}, err
		}
		plan.Salida = normalizarSalida(salida)
		plan.Pasos = comandos
		plan.Advertencias = append(plan.Advertencias, advertencias...)
	case strings.HasPrefix(segun, "java/"):
		plan.Salida = normalizarSalida(seleccionada.Salida)
		ejecutable := "mvn"
		args := []string{"--batch-mode", "package", "-DskipTests"}
		nombre := "Maven package"
		if strings.Contains(segun, "gradle") {
			ejecutable, args, nombre = "gradle", []string{"build"}, "Gradle build"
		}
		plan.Pasos = []PasoBuild{{Nombre: nombre, Ejecutable: ejecutable, Argumentos: args, Directorio: subproyecto}}
	case segun == "flutter":
		plan.Salida = normalizarSalida(seleccionada.Salida)
		plan.Pasos = []PasoBuild{{
			Nombre: "flutter build web", Ejecutable: "flutter",
			Argumentos: []string{"build", "web", "--release"}, Directorio: subproyecto,
		}}
	case segun == "html estático":
		plan.Salida = subproyecto
		plan.Pasos = nil
	case segun == "python" || segun == "php":
		plan.Salida = subproyecto
		plan.Pasos = nil
		plan.Advertencias = append(plan.Advertencias,
			"La restauración de dependencias se delega a la compilación remota admitida por App Service; OpenAz no ejecuta scripts del proyecto.")
	case segun == "docker":
		return PlanBuild{}, models.NuevoError(
			"docker_no_admitido_zip",
			"Docker requiere publicar una imagen y actualizar el destino por referencia; esta ruta ZIP no ejecuta Dockerfiles.",
			nil,
			false,
		)
	default:
		return PlanBuild{}, models.NuevoError("tecnologia_no_admitida", "No hay una estrategia de compilación segura para esta tecnología.", nil, false)
	}
	if err := os.MkdirAll(directorioSalida, 0700); err != nil {
		return PlanBuild{}, err
	}
	return plan, nil
}

func copiarFuente(ctx context.Context, origen, destino string) error {
	origenAbs, err := filepath.Abs(origen)
	if err != nil {
		return err
	}
	destinoAbs, err := filepath.Abs(destino)
	if err != nil {
		return err
	}
	relacion, err := filepath.Rel(origenAbs, destinoAbs)
	if err == nil && (relacion == "." || (relacion != ".." &&
		!strings.HasPrefix(relacion, ".."+string(os.PathSeparator)))) {
		return models.NuevoError(
			"proyecto_directorio_privado",
			"El área privada de compilación no puede estar dentro del proyecto seleccionado.",
			nil,
			false,
		)
	}
	if err := os.MkdirAll(destino, 0700); err != nil {
		return err
	}
	return filepath.WalkDir(origen, func(ruta string, entrada os.DirEntry, err error) error {
		if contextoErr := ctx.Err(); contextoErr != nil {
			return contextoErr
		}
		if err != nil {
			return err
		}
		if ruta == origen {
			return nil
		}
		rel, err := filepath.Rel(origen, ruta)
		if err != nil {
			return err
		}
		relSegura := filepath.ToSlash(rel)
		if entrada.Type()&os.ModeSymlink != 0 {
			return models.NuevoError(
				"proyecto_enlace_no_admitido",
				"El proyecto contiene un enlace simbólico que no se puede copiar con seguridad.",
				nil,
				false,
			)
		}
		if Excluido(relSegura, exclusionesPredeterminadas) {
			if entrada.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		salida := filepath.Join(destino, rel)
		if entrada.IsDir() {
			return os.MkdirAll(salida, 0700)
		}
		info, err := entrada.Info()
		if err != nil {
			return err
		}
		archivoOrigen, err := os.Open(ruta)
		if err != nil {
			return err
		}
		archivoDestino, err := os.OpenFile(
			salida,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			info.Mode().Perm()|0600,
		)
		if err != nil {
			_ = archivoOrigen.Close()
			return err
		}
		_, copiaErr := io.Copy(archivoDestino, archivoOrigen)
		origenErr := archivoOrigen.Close()
		destinoErr := archivoDestino.Close()
		if copiaErr != nil {
			return copiaErr
		}
		if origenErr != nil {
			return origenErr
		}
		return destinoErr
	})
}

func EjecutarBuild(ctx context.Context, plan PlanBuild, log func(string)) error {
	for _, paso := range plan.Pasos {
		executable, err := exec.LookPath(paso.Ejecutable)
		if err != nil {
			return models.NuevoError(
				"herramienta_ausente",
				fmt.Sprintf("No se encontró %s, requerido para compilar el proyecto.", paso.Ejecutable),
				err,
				false,
			)
		}
		cmd := exec.CommandContext(ctx, executable, paso.Argumentos...)
		cmd.Dir = paso.Directorio
		cmd.Env = append(os.Environ(), paso.Entorno...)
		salida, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		errores, err := cmd.StderrPipe()
		if err != nil {
			return err
		}
		if err := cmd.Start(); err != nil {
			return err
		}
		hecho := make(chan struct{}, 2)
		consumir := func(r io.Reader) {
			scanner := bufio.NewScanner(r)
			scanner.Buffer(make([]byte, 4096), 1024*1024)
			for scanner.Scan() {
				if log != nil {
					log(models.Depurar(paso.Nombre + ": " + scanner.Text()))
				}
			}
			hecho <- struct{}{}
		}
		go consumir(salida)
		go consumir(errores)
		err = cmd.Wait()
		<-hecho
		<-hecho
		if err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				return models.NuevoError("compilacion_cancelada", "La compilación fue cancelada.", err, false)
			}
			return models.NuevoError("compilacion_fallida", "La compilación del proyecto terminó con un error.", err, false)
		}
	}
	return nil
}

func tecnologiaParaBuild(inspeccion models.InspeccionProyecto, elegida string) (models.TecnologiaProyecto, error) {
	normalizada := strings.ToLower(strings.TrimSpace(elegida))
	for _, tecnologia := range inspeccion.Tecnologias {
		if normalizada == "" || strings.EqualFold(tecnologia.Nombre, elegida) {
			return tecnologia, nil
		}
	}
	if normalizada != "" {
		return models.TecnologiaProyecto{}, models.NuevoError(
			"tecnologia_no_detectada",
			"La tecnología seleccionada no coincide con los manifiestos detectados.",
			nil,
			false,
		)
	}
	return models.TecnologiaProyecto{}, models.NuevoError(
		"proyecto_no_admitido",
		"No se detectó una tecnología admitida para el proyecto.",
		nil,
		false,
	)
}

func buildNode(raiz string) ([]PasoBuild, string, []string, error) {
	datos, err := os.ReadFile(filepath.Join(raiz, "package.json"))
	if err != nil {
		return nil, "", nil, err
	}
	var paquete struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(datos, &paquete); err != nil {
		return nil, "", nil, models.NuevoError("package_json_invalido", "package.json no es un JSON válido.", err, false)
	}
	script, ok := paquete.Scripts["build"]
	if !ok || strings.TrimSpace(script) == "" {
		return nil, "", nil, models.NuevoError("script_build_ausente", "package.json no declara el script de compilación «build».", nil, false)
	}
	gestor := "npm"
	instalar := []string{"install"}
	switch {
	case existe(filepath.Join(raiz, "package-lock.json")):
		gestor, instalar = "npm", []string{"ci", "--ignore-scripts"}
	case existe(filepath.Join(raiz, "pnpm-lock.yaml")):
		gestor, instalar = "pnpm", []string{"install", "--frozen-lockfile", "--ignore-scripts"}
	case existe(filepath.Join(raiz, "yarn.lock")):
		gestor, instalar = "yarn", []string{"install", "--frozen-lockfile", "--ignore-scripts"}
	}
	salida := "dist"
	for _, candidato := range []struct{ archivo, dir string }{
		{"vite.config.ts", "dist"}, {"vite.config.js", "dist"},
		{"angular.json", "dist"}, {"vue.config.js", "dist"},
		{"svelte.config.js", "build"},
	} {
		if existe(filepath.Join(raiz, candidato.archivo)) {
			salida = candidato.dir
			break
		}
	}
	return []PasoBuild{
		{
			Nombre:     "instalar dependencias",
			Ejecutable: gestor, Argumentos: instalar, Directorio: raiz,
			Entorno: []string{"CI=true"},
		},
		{
			Nombre:     "ejecutar script build",
			Ejecutable: gestor, Argumentos: []string{"run", "build"}, Directorio: raiz,
			Entorno: []string{"CI=true"},
		},
	}, salida, []string{
		"El script «build» de package.json se ejecutará de forma explícita después de la revisión: " + script,
	}, nil
}

func existe(ruta string) bool {
	_, err := os.Stat(ruta)
	return err == nil
}

func nombreEjecutable() string {
	return "app"
}
