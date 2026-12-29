// SPDX-License-Identifier: GPL-3.0-only

package deploy

import (
	"archive/zip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
<<<<<<< HEAD
=======
	"runtime"
	"strconv"
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	"strings"
	"testing"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

func proyectoPrueba(t *testing.T) (string, string) {
	t.Helper()
	base, err := os.MkdirTemp(".", ".proyecto-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	raiz := filepath.Join(base, "proyecto")
	if err := os.Mkdir(raiz, 0700); err != nil {
		t.Fatal(err)
	}
	return base, raiz
}

func TestInspeccionarYEmpaquetarSinEjecutarProyecto(t *testing.T) {
	base, raiz := proyectoPrueba(t)
	base, _ = filepath.Abs(base)
	raiz, _ = filepath.Abs(raiz)
	archivos := map[string]string{
		"go.mod":             "module prueba\n",
		"main.go":            "package main\nfunc main(){ panic(\"no ejecutar\") }\n",
		".env":               "SECRETO=sintetico\n",
		".git/config":        "[core]\n",
		"public/archivo.txt": "contenido",
	}
	for nombre, contenido := range archivos {
		ruta := filepath.Join(raiz, filepath.FromSlash(nombre))
		if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	inspeccion, err := Inspeccionar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(inspeccion.Tecnologias) == 0 || inspeccion.Tecnologias[0].Nombre != "Go" {
		t.Fatalf("detección incorrecta: %#v", inspeccion)
	}
	salida := filepath.Join(base, "paquete.zip")
	paquete, err := Empaquetar(models.EmpaquetarRequest{Raiz: raiz, Salida: salida}, nil)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(paquete.Ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		switch f.Name {
		case ".env", ".git/config":
			t.Fatalf("se incluyó un secreto o metadato: %s", f.Name)
		}
		if filepath.IsAbs(f.Name) || filepath.Clean(f.Name) == ".." {
			t.Fatalf("ruta ZIP insegura: %s", f.Name)
		}
	}
}

func TestPrepararBuildCopiaProyectoAUnaRaizPrivada(t *testing.T) {
	_, raiz := proyectoPrueba(t)
	paqueteJSON := `{"scripts":{"build":"mkdir -p dist && echo prueba > dist/index.html"}}`
	if err := os.WriteFile(filepath.Join(raiz, "package.json"), []byte(paqueteJSON), 0600); err != nil {
		t.Fatal(err)
	}
	privado := filepath.Join(filepath.Dir(raiz), "privado")
<<<<<<< HEAD
=======
	privado, _ = filepath.Abs(privado)
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
	plan, err := PrepararBuild(raiz, "Node.js", privado)
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(filepath.Clean(privado), plan.Salida)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		t.Fatalf("la salida no está aislada: %q", plan.Salida)
	}
	for _, paso := range plan.Pasos {
		rel, err := filepath.Rel(raiz, paso.Directorio)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			t.Fatalf("el build puede escribir en la fuente del usuario: %q", paso.Directorio)
		}
	}
	if _, err := os.Stat(filepath.Join(raiz, "dist")); !os.IsNotExist(err) {
		t.Fatal("la preparación creó artefactos dentro del proyecto")
	}
}

func TestVerificarSaludUsaOrigenLocalYDetecta503(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/salud" {
			t.Fatalf("ruta inesperada: %s", r.URL.Path)
		}
		http.Error(w, "no disponible", http.StatusServiceUnavailable)
	}))
	defer servidor.Close()
	verificador := NuevoVerificador(servidor.Client())
	verificador.PermitirHTTP = true
	resultado, err := verificador.Verificar(context.Background(), servidor.URL, "/salud", "")
	if err != nil {
		t.Fatal(err)
	}
	if resultado.Estado != "fallida" || resultado.HTTP != 503 || resultado.Problema == nil {
		t.Fatalf("salud incorrecta: %#v", resultado)
	}
}

func TestVerificarSaludBloqueaRedireccionDeOrigen(t *testing.T) {
	verificador := NuevoVerificador(nil)
	verificador.PermitirHTTP = true
	_, err := verificador.Verificar(context.Background(), "http://127.0.0.1:1", "https://otro.example.invalid/salud", "")
	if err == nil {
		t.Fatal("se admitió una URL absoluta y externa")
	}
}

func TestVerificarSaludPropagaCancelacion(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	verificador := NuevoVerificador(nil)
	verificador.PermitirHTTP = true
	_, err := verificador.Verificar(ctx, "http://127.0.0.1:1", "/", "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("la cancelación no se conservó: %v", err)
	}
}

func TestVerificarSaludDistingue200EsperaAgotadaYRespuestaInesperada(t *testing.T) {
	t.Run("200 esperado", func(t *testing.T) {
		servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("OK"))
		}))
		defer servidor.Close()
		verificador := NuevoVerificador(servidor.Client())
		verificador.PermitirHTTP = true
		resultado, err := verificador.Verificar(context.Background(), servidor.URL, "/salud", "OK")
		if err != nil || resultado.Estado != "correcta" || resultado.HTTP != http.StatusOK {
			t.Fatalf("salud 200 incorrecta: resultado=%#v error=%v", resultado, err)
		}
	})
	t.Run("respuesta inesperada", func(t *testing.T) {
		servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("degradada"))
		}))
		defer servidor.Close()
		verificador := NuevoVerificador(servidor.Client())
		verificador.PermitirHTTP = true
		resultado, err := verificador.Verificar(context.Background(), servidor.URL, "/salud", "OK")
		if err != nil || resultado.Estado != "fallida" || resultado.Problema == nil {
			t.Fatalf("respuesta inesperada no se distinguió: resultado=%#v error=%v", resultado, err)
		}
	})
	t.Run("espera agotada", func(t *testing.T) {
		servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer servidor.Close()
		verificador := NuevoVerificador(servidor.Client())
		verificador.PermitirHTTP = true
		verificador.Timeout = 10 * time.Millisecond
		resultado, err := verificador.Verificar(context.Background(), servidor.URL, "/salud", "")
		if err != nil || resultado.Estado != "incierto" || resultado.Problema == nil {
			t.Fatalf("espera agotada no se distinguió: resultado=%#v error=%v", resultado, err)
		}
	})
}

func TestBuildNoHeredaSecretosYConservaEntornoMinimo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("El doble de proceso usa scripts POSIX.")
	}
	base, raiz := proyectoPrueba(t)
	base, _ = filepath.Abs(base)
	raiz, _ = filepath.Abs(raiz)
	bin := filepath.Join(base, "bin")
	if err := os.MkdirAll(bin, 0700); err != nil {
		t.Fatal(err)
	}
	goFalso := filepath.Join(bin, "go")
	if err := os.WriteFile(goFalso, []byte("#!/bin/sh\n[ -n \"$PATH\" ] && [ -n \"$HOME\" ] && [ -z \"$SECRETO_BUILD\" ]\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SECRETO_BUILD", "no-heredar")
	plan := PlanBuild{Tecnologia: "Go", Pasos: []PasoBuild{{
		Nombre: "go build", Ejecutable: "go", Argumentos: []string{"build", "-trimpath", "-o", filepath.Join(base, "app"), "."},
		Directorio: raiz,
	}}}
	if err := EjecutarBuild(context.Background(), plan, nil); err != nil {
		t.Fatal(err)
	}
}

func TestBuildCancelaArbolCompletoEnUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("La terminación Job Object se valida por compilación cruzada.")
	}
	base, raiz := proyectoPrueba(t)
	base, _ = filepath.Abs(base)
	raiz, _ = filepath.Abs(raiz)
	bin := filepath.Join(base, "bin")
	if err := os.MkdirAll(bin, 0700); err != nil {
		t.Fatal(err)
	}
	goFalso := filepath.Join(bin, "go")
	script := "#!/bin/sh\n/bin/sleep 30 &\necho \"HIJO:$!\"\nwait\n"
	if err := os.WriteFile(goFalso, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, cancel := context.WithCancel(context.Background())
	hijo := make(chan int, 1)
	errBuild := make(chan error, 1)
	go func() {
		errBuild <- EjecutarBuild(ctx, PlanBuild{Tecnologia: "Go", Pasos: []PasoBuild{{
			Nombre: "go build", Ejecutable: "go",
			Argumentos: []string{"build", "-trimpath", "-o", filepath.Join(base, "app"), "."},
			Directorio: raiz,
		}}}, func(linea string) {
			if strings.HasPrefix(linea, "go build: HIJO:") {
				pid, err := strconv.Atoi(strings.TrimPrefix(linea, "go build: HIJO:"))
				if err == nil {
					hijo <- pid
					cancel()
				}
			}
		})
	}()
	pid := <-hijo
	if err := <-errBuild; err == nil {
		t.Fatal("la cancelación del build se informó como éxito")
	}
	deadline := time.Now().Add(time.Second)
	for procesoActivo(pid) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if procesoActivo(pid) {
		t.Fatalf("el proceso hijo %d sobrevivió a la cancelación", pid)
	}
}

func TestRevisionBuildDetectaCambioDelScript(t *testing.T) {
	_, raiz := proyectoPrueba(t)
	paquete := filepath.Join(raiz, "package.json")
	if err := os.WriteFile(paquete, []byte(`{"scripts":{"build":"echo uno"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	plan1, err := PrepararBuild(raiz, "Node.js", filepath.Join(filepath.Dir(raiz), "revision-1"))
	if err != nil {
		t.Fatal(err)
	}
	if !plan1.Revision().RequiereScript {
		t.Fatal("no se señaló que la compilación ejecuta un script del proyecto")
	}
	if err := os.WriteFile(paquete, []byte(`{"scripts":{"build":"echo dos"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	plan2, err := PrepararBuild(raiz, "Node.js", filepath.Join(filepath.Dir(raiz), "revision-2"))
	if err != nil {
		t.Fatal(err)
	}
	if plan1.Revision().Huella == plan2.Revision().Huella {
		t.Fatal("la huella no detectó el cambio del script")
	}
}
