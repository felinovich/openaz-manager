// SPDX-License-Identifier: GPL-3.0-only

package deploy

import (
	"bufio"
	"context"
<<<<<<< HEAD
=======
	"crypto/sha256"
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
<<<<<<< HEAD
=======
	"sort"
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	"strings"

	"github.com/felinovich/openaz-manager/internal/models"
)

type PasoBuild struct {
<<<<<<< HEAD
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

=======
	Nombre          string
	Ejecutable      string
	Argumentos      []string
	Directorio      string
	Entorno         []string
	Salida          string
	Remoto          bool
	Script          string
	EjecutaProyecto bool
}

type PlanBuild struct {
	Tecnologia       string
	Salida           string
	Pasos            []PasoBuild
	Advertencias     []string
	huellaManifiesto string
}

const LimitacionSandbox = "El proceso local usa árbol aislado por control de procesos, pero no aplica un sandbox completo del sistema operativo: debe ejecutarse en una cuenta sin privilegios administrativos y con aislamiento de red/archivos externo."

>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
func PrepararBuild(raiz, tecnologia, destino string) (PlanBuild, error) {
	return PrepararBuildConContexto(context.Background(), raiz, tecnologia, destino)
}

func PrepararBuildConContexto(ctx context.Context, raiz, tecnologia, destino string) (PlanBuild, error) {
	inspeccion, err := InspeccionarConContexto(ctx, raiz)
	if err != nil {
		return PlanBuild{}, err
	}
<<<<<<< HEAD
=======
	destino, err = filepath.Abs(destino)
	if err != nil {
		return PlanBuild{}, err
	}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
=======
	if datosManifiesto, err := os.ReadFile(absManifiesto); err == nil {
		plan.huellaManifiesto = fmt.Sprintf("%x", sha256.Sum256(datosManifiesto))
	}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
			Nombre:     "dotnet publish",
			Ejecutable: "dotnet",
			Argumentos: []string{"publish", absManifiesto, "-c", "Release", "-o", directorioSalida, "--runtime", "linux-x64", "--self-contained", "false"},
			Directorio: subproyecto,
=======
			Nombre:          "dotnet publish",
			Ejecutable:      "dotnet",
			Argumentos:      []string{"publish", absManifiesto, "-c", "Release", "-o", directorioSalida, "--runtime", "linux-x64", "--self-contained", "false"},
			Directorio:      subproyecto,
			EjecutaProyecto: true,
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
		plan.Pasos = []PasoBuild{{Nombre: nombre, Ejecutable: ejecutable, Argumentos: args, Directorio: subproyecto}}
=======
		plan.Pasos = []PasoBuild{{
			Nombre: nombre, Ejecutable: ejecutable, Argumentos: args,
			Directorio: subproyecto, EjecutaProyecto: true,
		}}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	case segun == "flutter":
		plan.Salida = normalizarSalida(seleccionada.Salida)
		plan.Pasos = []PasoBuild{{
			Nombre: "flutter build web", Ejecutable: "flutter",
			Argumentos: []string{"build", "web", "--release"}, Directorio: subproyecto,
<<<<<<< HEAD
=======
			EjecutaProyecto: true,
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
=======

>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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

<<<<<<< HEAD
func EjecutarBuild(ctx context.Context, plan PlanBuild, log func(string)) error {
	for _, paso := range plan.Pasos {
=======
func (p PlanBuild) Revision() models.RevisionBuild {
	pasos := make([]string, 0, len(p.Pasos))
	var canon strings.Builder
	canon.WriteString(strings.ToLower(strings.TrimSpace(p.Tecnologia)))
	canon.WriteString("\nmanifiesto\x00")
	canon.WriteString(p.huellaManifiesto)
	requiereScript := false
	for _, paso := range p.Pasos {
		linea := paso.Ejecutable
		argumentos := make([]string, 0, len(paso.Argumentos))
		for _, argumento := range paso.Argumentos {
			normalizado := argumento
			if filepath.IsAbs(argumento) {
				normalizado = "<ruta>/" + filepath.Base(argumento)
			}
			argumentos = append(argumentos, normalizado)
		}
		if len(argumentos) > 0 {
			linea += " " + strings.Join(argumentos, " ")
		}
		pasos = append(pasos, linea)
		canon.WriteByte('\n')
		canon.WriteString(paso.Ejecutable)
		canon.WriteByte('\n')
		canon.WriteString(strings.Join(argumentos, "\x00"))
		if paso.Script != "" || paso.EjecutaProyecto {
			requiereScript = true
		}
		if paso.Script != "" {
			pasos = append(pasos, "script de package.json: "+models.Depurar(paso.Script))
			canon.WriteString("\nscript\x00")
			canon.WriteString(paso.Script)
		}
	}
	huella := fmt.Sprintf("%x", sha256.Sum256([]byte(canon.String())))
	return models.RevisionBuild{
		Tecnologia: p.Tecnologia, Salida: "<salida privada verificada>", Pasos: pasos,
		Advertencias: append([]string(nil), p.Advertencias...), Huella: huella,
		RequiereScript: requiereScript, LimitacionSandbox: LimitacionSandbox,
	}
}

func entornoBuild(explicito []string) []string {
	permitidas := map[string]bool{
		"PATH": true, "HOME": true, "TMPDIR": true, "TMP": true, "TEMP": true,
		"LANG": true, "LC_ALL": true, "SYSTEMROOT": true, "WINDIR": true,
		"COMSPEC": true, "PATHEXT": true, "USERPROFILE": true, "APPDATA": true,
		"LOCALAPPDATA": true, "HOMEDRIVE": true, "HOMEPATH": true,
	}
	permitidasExplicitas := map[string]bool{"CI": true, "GOOS": true, "GOARCH": true, "CGO_ENABLED": true}
	claves := make([]string, 0, len(permitidas)+len(explicito))
	valores := map[string]string{}
	for clave := range permitidas {
		if valor, ok := os.LookupEnv(clave); ok && valor != "" {
			valores[clave] = valor
			claves = append(claves, clave)
		}
	}
	if valores["HOME"] == "" && valores["USERPROFILE"] != "" {
		valores["HOME"] = valores["USERPROFILE"]
		claves = append(claves, "HOME")
	}
	for _, entrada := range explicito {
		clave, valor, ok := strings.Cut(entrada, "=")
		clave = strings.TrimSpace(clave)
		if !ok || !permitidasExplicitas[clave] || strings.ContainsAny(valor, "\r\n\x00") {
			continue
		}
		if _, existe := valores[clave]; !existe {
			claves = append(claves, clave)
		}
		valores[clave] = valor
	}
	sort.Strings(claves)
	resultado := make([]string, 0, len(claves))
	for _, clave := range claves {
		resultado = append(resultado, clave+"="+valores[clave])
	}
	return resultado
}

func validarPasoBuild(paso PasoBuild) error {
	ejecutable := strings.TrimSpace(paso.Ejecutable)
	if ejecutable == "" || filepath.Base(ejecutable) != ejecutable ||
		!map[string]bool{
			"go": true, "dotnet": true, "npm": true, "pnpm": true, "yarn": true,
			"mvn": true, "gradle": true, "flutter": true,
		}[ejecutable] {
		return models.NuevoError("build_ejecutable", "La estrategia intenta ejecutar una herramienta local no admitida.", nil, false)
	}
	if strings.TrimSpace(paso.Directorio) == "" || !filepath.IsAbs(paso.Directorio) {
		return models.NuevoError("build_directorio", "La estrategia no tiene una raíz de trabajo absoluta y revisable.", nil, false)
	}
	for _, argumento := range paso.Argumentos {
		if argumento == "" || strings.ContainsAny(argumento, "\r\n\x00") {
			return models.NuevoError("build_argumento", "La estrategia contiene un argumento no válido.", nil, false)
		}
	}
	valido := false
	switch ejecutable {
	case "go":
		valido = len(paso.Argumentos) == 5 && paso.Argumentos[0] == "build" &&
			paso.Argumentos[1] == "-trimpath" && paso.Argumentos[2] == "-o" && paso.Argumentos[4] == "."
	case "dotnet":
		valido = len(paso.Argumentos) == 10 && paso.Argumentos[0] == "publish" &&
			paso.Argumentos[2] == "-c" && paso.Argumentos[3] == "Release" &&
			paso.Argumentos[4] == "-o" && paso.Argumentos[6] == "--runtime" &&
			paso.Argumentos[7] == "linux-x64" && paso.Argumentos[8] == "--self-contained" &&
			paso.Argumentos[9] == "false"
	case "npm":
		valido = secuenciaBuildExacta(paso.Argumentos, "run", "build") ||
			secuenciaBuildExacta(paso.Argumentos, "install", "--ignore-scripts") ||
			secuenciaBuildExacta(paso.Argumentos, "ci", "--ignore-scripts")
	case "pnpm", "yarn":
		valido = secuenciaBuildExacta(paso.Argumentos, "run", "build") ||
			secuenciaBuildExacta(paso.Argumentos, "install", "--frozen-lockfile", "--ignore-scripts")
	case "mvn":
		valido = secuenciaBuildExacta(paso.Argumentos, "--batch-mode", "package", "-DskipTests")
	case "gradle":
		valido = secuenciaBuildExacta(paso.Argumentos, "build")
	case "flutter":
		valido = secuenciaBuildExacta(paso.Argumentos, "build", "web", "--release")
	}
	if !valido {
		return models.NuevoError("build_comando", "La combinación de herramienta y argumentos no coincide con una estrategia permitida.", nil, false)
	}
	return nil
}

func secuenciaBuild(actual []string, esperada ...string) bool {
	if len(actual) < len(esperada) {
		return false
	}
	return strings.Join(actual[:len(esperada)], "\x00") == strings.Join(esperada, "\x00")
}

func secuenciaBuildExacta(actual []string, esperada ...string) bool {
	return len(actual) == len(esperada) && secuenciaBuild(actual, esperada...)
}

func EjecutarBuild(ctx context.Context, plan PlanBuild, log func(string)) error {
	for _, paso := range plan.Pasos {
		if err := validarPasoBuild(paso); err != nil {
			return err
		}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
		cmd.Env = append(os.Environ(), paso.Entorno...)
		salida, err := cmd.StdoutPipe()
		if err != nil {
=======
		cmd.Env = entornoBuild(paso.Entorno)
		control, err := prepararControlProceso(cmd)
		if err != nil {
			return err
		}
		cmd.Cancel = control.Cancelar
		salida, err := cmd.StdoutPipe()
		if err != nil {
			control.Cerrar()
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
			return err
		}
		errores, err := cmd.StderrPipe()
		if err != nil {
<<<<<<< HEAD
			return err
		}
		if err := cmd.Start(); err != nil {
=======
			control.Cerrar()
			return err
		}
		if err := cmd.Start(); err != nil {
			control.Cerrar()
			return err
		}
		if err := control.Vincular(cmd); err != nil {
			_ = control.Cancelar()
			_ = cmd.Wait()
			control.Cerrar()
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
=======
		control.Cerrar()
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
	instalar := []string{"install"}
=======
	instalar := []string{"install", "--ignore-scripts"}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
<<<<<<< HEAD
		},
	}, salida, []string{
		"El script «build» de package.json se ejecutará de forma explícita después de la revisión: " + script,
=======
			Script:  script, EjecutaProyecto: true,
		},
	}, salida, []string{
		"El script «build» de package.json se ejecutará de forma explícita después de la revisión del plan derivado.",
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	}, nil
}

func existe(ruta string) bool {
	_, err := os.Stat(ruta)
	return err == nil
}

func nombreEjecutable() string {
	return "app"
}
