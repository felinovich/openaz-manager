// SPDX-License-Identifier: GPL-3.0-only

package files

import (
	"os"
	"path/filepath"
	"testing"
)

func raizPrueba(t *testing.T) string {
	t.Helper()
	raiz, err := os.MkdirTemp(".", ".archivos-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	abs, err := filepath.Abs(raiz)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func TestRutaCanonicaBloqueaEscapeYEnlaces(t *testing.T) {
	raiz := raizPrueba(t)
	externo := filepath.Join(filepath.Dir(raiz), "externo-openaz-prueba.txt")
	if err := os.WriteFile(externo, []byte("privado"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(externo) })
	enlace := filepath.Join(raiz, "salida")
	if err := os.Symlink(externo, enlace); err != nil {
		t.Skipf("no se pudieron crear enlaces: %v", err)
	}
	if _, err := RutaCanonica(raiz, "../externo-openaz-prueba.txt"); err == nil {
		t.Fatal("se permitió salir de la raíz")
	}
	if _, err := RutaCanonica(raiz, "salida"); err == nil {
		t.Fatal("se permitió seguir un enlace simbólico")
	}
}

func TestCopiarAtomicoDetectaColisionConcurrente(t *testing.T) {
	raiz := raizPrueba(t)
	origen := filepath.Join(raiz, "origen.txt")
	destino := filepath.Join(raiz, "destino.txt")
	if err := os.WriteFile(origen, []byte("nuevo"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destino, []byte("anterior"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CopiarAtomico(origen, destino, 0600, "version-incorrecta"); err == nil {
		t.Fatal("no se detectó la colisión concurrente")
	}
	datos, err := os.ReadFile(destino)
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != "anterior" {
		t.Fatal("la colisión modificó el destino")
	}
}
