// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/felinovich/openaz-manager/internal/models"
)

func TestReclamarDescargaNoReemplazaDestinoExistente(t *testing.T) {
	raiz, err := os.MkdirTemp(".", ".descarga-atomica-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	parcial := filepath.Join(raiz, "archivo.openaz-partial")
	destino := filepath.Join(raiz, "archivo.txt")
	if err := os.WriteFile(parcial, []byte("nuevo"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destino, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	err = reclamarDescarga(parcial, destino)
	if err == nil || models.ComoProblema(err).Codigo != "archivo_destino_existe" {
		t.Fatalf("la colisión atómica no se tradujo: %v", err)
	}
	contenido, err := os.ReadFile(destino)
	if err != nil {
		t.Fatal(err)
	}
	if string(contenido) != "original" {
		t.Fatalf("el destino existente se reemplazó: %q", contenido)
	}
	if _, err := os.Stat(parcial); !os.IsNotExist(err) {
		t.Fatalf("el archivo parcial no se limpió después de la colisión: %v", err)
	}
}
