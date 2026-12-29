// SPDX-License-Identifier: GPL-3.0-only

package deploy

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/files"
	"github.com/felinovich/openaz-manager/internal/models"
)

var exclusionesPredeterminadas = []string{
	".git", ".github", ".env", ".env.*", ".azure", ".vs", ".vscode",
	"node_modules", "bin", "obj", "dist", "build", "coverage",
	"__pycache__", ".venv", "venv", "target", "*.log",
	"*.db", "*.db-shm", "*.db-wal", "*.pem", "*.key", "*.pfx",
	"credentials.json", "service-account*.json",
}

type Deteccion struct {
	Archivo    string
	Nombre     string
	Comando    string
	Argumentos []string
	Salida     string
}

var detecciones = []Deteccion{
	{"go.mod", "Go", "go", []string{"build"}, "build"},
	{"*.csproj", ".NET", "dotnet", []string{"publish", "-c", "Release", "-o"}, "bin/Release/publish"},
	{"*.fsproj", ".NET", "dotnet", []string{"publish", "-c", "Release", "-o"}, "bin/Release/publish"},
	{"package.json", "Node.js", "", nil, "dist"},
	{"pyproject.toml", "Python", "", nil, ""},
	{"requirements.txt", "Python", "", nil, ""},
	{"composer.json", "PHP", "", nil, ""},
	{"pom.xml", "Java/Maven", "mvn", []string{"package"}, "target"},
	{"build.gradle", "Java/Gradle", "gradle", []string{"build"}, "build/libs"},
	{"build.gradle.kts", "Java/Gradle", "gradle", []string{"build"}, "build/libs"},
	{"pubspec.yaml", "Flutter", "", nil, "build/web"},
	{"Dockerfile", "Docker", "", nil, ""},
	{"index.html", "HTML estático", "", nil, "."},
}

// Inspeccionar no ejecuta código del proyecto. Solo lee nombres y metadatos.
func Inspeccionar(raiz string) (models.InspeccionProyecto, error) {
	return InspeccionarConContexto(context.Background(), raiz)
}

func InspeccionarConContexto(ctx context.Context, raiz string) (models.InspeccionProyecto, error) {
	raizAbs, err := filepath.Abs(raiz)
	if err != nil {
		return models.InspeccionProyecto{}, err
	}
	raizAbs, err = filepath.EvalSymlinks(raizAbs)
	if err != nil {
		return models.InspeccionProyecto{}, models.NuevoError(
			"proyecto_inaccesible", "No se pudo abrir la carpeta del proyecto.", err, false)
	}
	info, err := os.Stat(raizAbs)
	if err != nil || !info.IsDir() {
		return models.InspeccionProyecto{}, models.NuevoError(
			"proyecto_invalido", "Selecciona una carpeta de proyecto válida.", err, false)
	}
	encontradas := []models.TecnologiaProyecto{}
	advertencias := []string{}
	excluidos := 0
	var bytesTotal int64
	seen := map[string]bool{}
	err = filepath.WalkDir(raizAbs, func(ruta string, d fs.DirEntry, err error) error {
		if contextoErr := ctx.Err(); contextoErr != nil {
			return contextoErr
		}
		if err != nil {
			return err
		}
		if ruta == raizAbs {
			return nil
		}
		rel, err := filepath.Rel(raizAbs, ruta)
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			advertencias = append(advertencias, "Se omitió un enlace simbólico: "+filepath.ToSlash(rel))
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if Excluido(rel, exclusionesPredeterminadas) {
				excluidos++
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if Excluido(rel, exclusionesPredeterminadas) {
			excluidos++
			return nil
		}
		bytesTotal += info.Size()
		for _, deteccion := range detecciones {
			coincide, _ := filepath.Match(deteccion.Archivo, d.Name())
			if coincide && strings.Count(rel, string(os.PathSeparator)) <= 1 && !seen[deteccion.Nombre+rel] {
				seen[deteccion.Nombre+rel] = true
				encontradas = append(encontradas, models.TecnologiaProyecto{
					Nombre: deteccion.Nombre, Manifiesto: filepath.ToSlash(rel),
					Comando: deteccion.Comando, Argumentos: append([]string(nil), deteccion.Argumentos...), Salida: deteccion.Salida,
				})
			}
		}
		return nil
	})
	if err != nil {
		return models.InspeccionProyecto{}, models.NuevoError("proyecto_inspeccionar", "No se pudo inspeccionar el proyecto.", err, false)
	}
	sort.Slice(encontradas, func(i, j int) bool { return encontradas[i].Manifiesto < encontradas[j].Manifiesto })
	if len(encontradas) == 0 {
		advertencias = append(advertencias, "No se encontró una tecnología admitida; revisa la carpeta seleccionada.")
	}
	return models.InspeccionProyecto{
		Raiz: raizAbs, Tecnologias: encontradas, Ambiguo: len(tiposUnicos(encontradas)) > 1,
		Advertencias: advertencias, ArchivosExcluidos: excluidos,
		BytesEstimados: bytesTotal, InspeccionadoUTC: time.Now().UTC(),
	}, nil
}

func tiposUnicos(tecnologias []models.TecnologiaProyecto) []string {
	seen := map[string]bool{}
	for _, tecnologia := range tecnologias {
		seen[tecnologia.Nombre] = true
	}
	res := make([]string, 0, len(seen))
	for nombre := range seen {
		res = append(res, nombre)
	}
	return res
}

func Empaquetar(req models.EmpaquetarRequest, progreso func(int64, int64, string)) (models.Paquete, error) {
	return EmpaquetarConContexto(context.Background(), req, progreso)
}

func EmpaquetarConContexto(ctx context.Context, req models.EmpaquetarRequest, progreso func(int64, int64, string)) (models.Paquete, error) {
	raiz, err := filepath.Abs(req.Raiz)
	if err != nil {
		return models.Paquete{}, err
	}
	raiz, err = filepath.EvalSymlinks(raiz)
	if err != nil {
		return models.Paquete{}, models.NuevoError("proyecto_inaccesible", "No se pudo abrir el proyecto.", err, false)
	}
	if req.Salida == "" {
		req.Salida = filepath.Join(raiz, "publicacion.zip")
	}
	salidaAbs, err := filepath.Abs(req.Salida)
	if err != nil {
		return models.Paquete{}, err
	}
	if salidaAbs == raiz || strings.HasPrefix(salidaAbs, raiz+string(os.PathSeparator)) {
		return models.Paquete{}, models.NuevoError(
			"paquete_fuera_proyecto", "Guarda el paquete fuera de la carpeta del proyecto para evitar colisiones.", nil, false)
	}
	coincideRaiz, err := files.RutaCanonica(filepath.Dir(salidaAbs), filepath.Base(salidaAbs))
	if err != nil {
		return models.Paquete{}, err
	}
	exclusiones := append([]string(nil), exclusionesPredeterminadas...)
	exclusiones = append(exclusiones, req.Exclusiones...)
	maximo := req.MaximoBytes
	if maximo <= 0 {
		maximo = 1 << 30
	}
	parcial := coincideRaiz + ".partial"
	archivo, err := os.OpenFile(parcial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return models.Paquete{}, err
	}
	limpiar := true
	defer func() {
		_ = archivo.Close()
		if limpiar {
			_ = os.Remove(parcial)
		}
	}()
	hash := sha256.New()
	zw := zip.NewWriter(io.MultiWriter(archivo, hash))
	contador := 0
	var total int64
	err = filepath.WalkDir(raiz, func(actual string, entrada fs.DirEntry, err error) error {
		if contextoErr := ctx.Err(); contextoErr != nil {
			return contextoErr
		}
		if err != nil {
			return err
		}
		if actual == raiz {
			return nil
		}
		rel, err := filepath.Rel(raiz, actual)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entrada.Type()&os.ModeSymlink != 0 {
			return errors.New("el proyecto contiene un enlace simbólico: " + rel)
		}
		if Excluido(rel, exclusiones) {
			if entrada.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entrada.IsDir() {
			_, err := zw.Create(rel + "/")
			return err
		}
		info, err := entrada.Info()
		if err != nil {
			return err
		}
		if info.Size() > maximo || total+info.Size() > maximo {
			return models.NuevoError("paquete_grande", "El paquete supera el límite configurado.", nil, false)
		}
		f, err := os.Open(actual)
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			f.Close()
			return err
		}
		header.Name = rel
		header.Method = zip.Deflate
		destino, err := zw.CreateHeader(header)
		if err == nil {
			var escritos int64
			escritos, err = io.Copy(destino, &lectorConContexto{Contexto: ctx, Reader: f})
			total += escritos
		}
		f.Close()
		if err != nil {
			return err
		}
		contador++
		if progreso != nil {
			progreso(total, maximo, rel)
		}
		return nil
	})
	if err != nil {
		_ = zw.Close()
		return models.Paquete{}, err
	}
	if err := zw.Close(); err != nil {
		return models.Paquete{}, err
	}
	if err := archivo.Close(); err != nil {
		return models.Paquete{}, err
	}
	info, err := os.Stat(parcial)
	if err != nil {
		return models.Paquete{}, err
	}
	if err := os.Rename(parcial, coincideRaiz); err != nil {
		return models.Paquete{}, err
	}
	if contextoErr := ctx.Err(); contextoErr != nil {
		_ = os.Remove(coincideRaiz)
		return models.Paquete{}, contextoErr
	}
	limpiar = false
	return models.Paquete{
		Ruta: coincideRaiz, Bytes: info.Size(), Archivos: contador,
		SHA256: hex.EncodeToString(hash.Sum(nil)), CreadoUTC: time.Now().UTC(),
	}, nil
}

type lectorConContexto struct {
	Contexto context.Context
	io.Reader
}

func (l *lectorConContexto) Read(datos []byte) (int, error) {
	if err := l.Contexto.Err(); err != nil {
		return 0, err
	}
	return l.Reader.Read(datos)
}

func Excluido(rel string, patrones []string) bool {
	rel = path.Clean(filepath.ToSlash(rel))
	base := path.Base(rel)
	for _, patron := range patrones {
		patron = filepath.ToSlash(strings.TrimSpace(patron))
		if patron == "" {
			continue
		}
		if strings.HasSuffix(patron, "/") {
			patron = strings.TrimSuffix(patron, "/")
		}
		coincide, _ := path.Match(patron, base)
		if coincide || rel == patron || strings.HasPrefix(rel, strings.TrimSuffix(patron, "/")+"/") {
			return true
		}
	}
	return false
}

func SistemaObjetivo() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}
