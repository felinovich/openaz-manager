// SPDX-License-Identifier: GPL-3.0-only

package files

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/felinovich/openaz-manager/internal/models"
)

const MaximoVistaTexto = 2 << 20

var nombresReservados = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// RutaCanonical valida la ruta respecto a una raíz elegida por el usuario. No
// permite vínculos simbólicos, aunque apunten dentro de la raíz.
func RutaCanonica(raiz, rutaRelativa string) (string, error) {
	raiz, err := filepath.Abs(raiz)
	if err != nil {
		return "", models.NuevoError("ruta_raiz", "No se pudo validar la carpeta local.", err, false)
	}
	raiz, err = filepath.EvalSymlinks(raiz)
	if err != nil {
		return "", models.NuevoError("ruta_raiz", "La carpeta local no existe o no es accesible.", err, false)
	}
	rel, err := normalizarRelativa(rutaRelativa)
	if err != nil {
		return "", err
	}
	destino := filepath.Join(raiz, rel)
	if !dentro(raiz, destino) {
		return "", models.NuevoError("ruta_fuera_raiz", "La ruta sale de la carpeta autorizada.", nil, false)
	}
	actual := destino
	for {
		info, err := os.Lstat(actual)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return "", models.NuevoError("ruta_enlace", "Los enlaces simbólicos no están permitidos en este explorador.", nil, false)
			}
			if actual == raiz {
				break
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", models.NuevoError("ruta_inaccesible", "No se pudo comprobar la ruta local.", err, false)
		}
		padre := filepath.Dir(actual)
		if padre == actual {
			break
		}
		actual = padre
	}
	return destino, nil
}

func normalizarRelativa(ruta string) (string, error) {
	if strings.ContainsRune(ruta, '\x00') {
		return "", models.NuevoError("ruta_invalida", "La ruta contiene caracteres no válidos.", nil, false)
	}
	ruta = filepath.Clean(filepath.FromSlash(ruta))
	if filepath.IsAbs(ruta) || ruta == ".." || strings.HasPrefix(ruta, ".."+string(os.PathSeparator)) {
		return "", models.NuevoError("ruta_fuera_raiz", "La ruta debe ser relativa a la carpeta elegida.", nil, false)
	}
	for _, parte := range strings.Split(ruta, string(os.PathSeparator)) {
		nombre := strings.TrimSuffix(strings.ToLower(parte), filepath.Ext(parte))
		if runtime.GOOS == "windows" && (nombresReservados[nombre] || strings.HasSuffix(parte, ".")) {
			return "", models.NuevoError("ruta_reservada", "La ruta contiene un nombre reservado por el sistema.", nil, false)
		}
	}
	return ruta, nil
}

func dentro(raiz, destino string) bool {
	rel, err := filepath.Rel(raiz, destino)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func Listar(req models.ListarArchivosRequest) ([]models.EntradaArchivo, error) {
	ruta, err := RutaCanonica(req.Raiz, req.RutaRelativa)
	if err != nil {
		return nil, err
	}
	entradas, err := os.ReadDir(ruta)
	if err != nil {
		return nil, models.NuevoError("archivos_listar", "No se pudo listar la carpeta.", err, false)
	}
	busqueda := strings.ToLower(strings.TrimSpace(req.Busqueda))
	resultado := make([]models.EntradaArchivo, 0, len(entradas))
	for _, entrada := range entradas {
		if busqueda != "" && !strings.Contains(strings.ToLower(entrada.Name()), busqueda) {
			continue
		}
		info, err := entrada.Info()
		if err != nil {
			return nil, models.NuevoError("archivo_inspeccionar", "No se pudo inspeccionar un elemento.", err, false)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		rel := filepath.Join(req.RutaRelativa, entrada.Name())
		resultado = append(resultado, models.EntradaArchivo{
			Nombre: entrada.Name(), RutaRelativa: filepath.ToSlash(rel),
			EsDirectorio: entrada.IsDir(), Tamano: info.Size(),
			ModificadoUTC: info.ModTime().UTC(), SoloLectura: info.Mode().Perm()&0200 == 0,
		})
	}
	sort.Slice(resultado, func(i, j int) bool {
		if resultado[i].EsDirectorio != resultado[j].EsDirectorio {
			return resultado[i].EsDirectorio
		}
		return strings.ToLower(resultado[i].Nombre) < strings.ToLower(resultado[j].Nombre)
	})
	return resultado, nil
}

func LeerTexto(req models.LeerArchivoRequest) (models.TextoArchivo, error) {
	ruta, err := RutaCanonica(req.Raiz, req.RutaRelativa)
	if err != nil {
		return models.TextoArchivo{}, err
	}
	info, err := os.Stat(ruta)
	if err != nil {
		return models.TextoArchivo{}, models.NuevoError("archivo_leer", "No se pudo abrir el archivo.", err, false)
	}
	if info.IsDir() {
		return models.TextoArchivo{}, models.NuevoError("archivo_directorio", "Selecciona un archivo, no una carpeta.", nil, false)
	}
	max := req.MaximoBytes
	if max <= 0 || max > MaximoVistaTexto {
		max = MaximoVistaTexto
	}
	archivo, err := os.Open(ruta)
	if err != nil {
		return models.TextoArchivo{}, models.NuevoError("archivo_leer", "No se pudo abrir el archivo.", err, false)
	}
	defer archivo.Close()
	datos, err := io.ReadAll(io.LimitReader(archivo, max+1))
	if err != nil {
		return models.TextoArchivo{}, err
	}
	if int64(len(datos)) > max {
		return models.TextoArchivo{}, models.NuevoError("archivo_grande", "La vista previa supera el límite seguro.", nil, false)
	}
	if !utf8.Valid(datos) {
		return models.TextoArchivo{}, models.NuevoError("archivo_binario", "El archivo no contiene texto UTF-8 válido.", nil, false)
	}
	suma := sha256.Sum256(datos)
	return models.TextoArchivo{
		Contenido: string(datos), Version: hex.EncodeToString(suma[:]),
		Tamano: info.Size(), Codificacion: "UTF-8",
	}, nil
}

func CopiarAtomico(origen, destino string, permiso os.FileMode, versionEsperada string) (int64, string, error) {
	entrada, err := os.Open(origen)
	if err != nil {
		return 0, "", err
	}
	defer entrada.Close()

	infoOrigen, err := entrada.Stat()
	if err != nil {
		return 0, "", err
	}
	if destino != "" {
		if actual, err := leerHash(destino); err == nil && versionEsperada != "" && actual != versionEsperada {
			return 0, "", models.NuevoError(
				"archivo_modificado", "El archivo cambió después de prepararse la transferencia.", nil, true)
		}
	}
	parcial := destino + ".openaz-partial"
	if err := os.MkdirAll(filepath.Dir(destino), 0750); err != nil {
		return 0, "", err
	}
	salida, err := os.OpenFile(parcial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return 0, "", err
	}
	hash := sha256.New()
	leidos, copiaErr := io.Copy(io.MultiWriter(salida, hash), entrada)
	cierreErr := salida.Close()
	if copiaErr != nil || cierreErr != nil {
		_ = os.Remove(parcial)
		return leidos, "", fmt.Errorf("copiar archivo: %w", errors.Join(copiaErr, cierreErr))
	}
	if permiso == 0 {
		permiso = infoOrigen.Mode().Perm()
	}
	if err := os.Chmod(parcial, permiso&^0111); err != nil {
		_ = os.Remove(parcial)
		return leidos, "", err
	}
	if err := os.Rename(parcial, destino); err != nil {
		_ = os.Remove(parcial)
		return leidos, "", err
	}
	return leidos, hex.EncodeToString(hash.Sum(nil)), nil
}

func leerHash(ruta string) (string, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
