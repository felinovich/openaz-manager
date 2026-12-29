// SPDX-License-Identifier: GPL-3.0-only

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
	_ "modernc.org/sqlite"
)

const versionActual = 1

type Store struct {
	db   *sql.DB
	ruta string
}

func Abrir(ruta string) (*Store, error) {
	if ruta == "" {
		return nil, models.NuevoError("almacen_incompleto", "No se indicó la ubicación del almacén local.", nil, false)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
		return nil, models.NuevoError("almacen_directorio", "No se pudo crear el directorio privado de datos.", err, false)
	}
	db, err := sql.Open("sqlite", ruta+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, models.NuevoError("almacen_abrir", "No se pudo abrir el almacén local.", err, false)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, ruta: ruta}
	if err := s.migrar(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func RutaPredeterminada() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "OpenAzManager", "datos.db"), nil
}

func (s *Store) Ruta() string { return s.ruta }
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrar(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS migraciones (version INTEGER PRIMARY KEY, aplicada TEXT NOT NULL)`); err != nil {
		return err
	}
	var version int
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM migraciones`).Scan(&version)
	if err != nil {
		return err
	}
	if version < 1 {
		sentencias := []string{
			`CREATE TABLE preferencias (clave TEXT PRIMARY KEY, valor TEXT NOT NULL, actualizado_utc TEXT NOT NULL)`,
			`CREATE TABLE favoritos (
				identidad TEXT NOT NULL, suscripcion_id TEXT NOT NULL, recurso_id TEXT NOT NULL,
				fecha_utc TEXT NOT NULL, PRIMARY KEY (identidad, suscripcion_id, recurso_id))`,
			`CREATE TABLE recientes (
				identidad TEXT NOT NULL, suscripcion_id TEXT NOT NULL, recurso_id TEXT NOT NULL,
				fecha_utc TEXT NOT NULL, PRIMARY KEY (identidad, suscripcion_id, recurso_id))`,
			`CREATE TABLE perfiles (
				id TEXT PRIMARY KEY, identidad TEXT NOT NULL, nombre TEXT NOT NULL, contenido TEXT NOT NULL,
				actualizado_utc TEXT NOT NULL)`,
			`CREATE TABLE operaciones (
				id TEXT PRIMARY KEY, plan_id TEXT NOT NULL, identidad TEXT NOT NULL, suscripcion_id TEXT NOT NULL,
				recurso_id TEXT NOT NULL, tipo TEXT NOT NULL, estado TEXT NOT NULL, contenido TEXT NOT NULL,
				creado_utc TEXT NOT NULL, actualizado_utc TEXT NOT NULL)`,
			`CREATE TABLE eventos (
				id INTEGER PRIMARY KEY AUTOINCREMENT, operacion_id TEXT NOT NULL, secuencia INTEGER NOT NULL,
				contenido TEXT NOT NULL, fecha_utc TEXT NOT NULL,
				UNIQUE (operacion_id, secuencia))`,
			`CREATE INDEX eventos_fecha_idx ON eventos(fecha_utc)`,
			`CREATE TABLE transferencias (
				id TEXT PRIMARY KEY, operacion_id TEXT NOT NULL, direccion TEXT NOT NULL, origen TEXT NOT NULL,
				destino TEXT NOT NULL, contenido TEXT NOT NULL, estado TEXT NOT NULL, actualizado_utc TEXT NOT NULL)`,
		}
		for _, sentencia := range sentencias {
			if _, err := tx.ExecContext(ctx, sentencia); err != nil {
				return fmt.Errorf("migración %d: %w", versionActual, err)
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO migraciones(version, aplicada) VALUES(?, ?)`, versionActual, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (s *Store) ObtenerPreferencia(ctx context.Context, clave string) (string, error) {
	clave = strings.TrimSpace(clave)
	var valor string
	err := s.db.QueryRowContext(ctx, `SELECT valor FROM preferencias WHERE clave = ?`, clave).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return valor, err
}

func (s *Store) GuardarPreferencia(ctx context.Context, clave, valor string) error {
	clave = strings.TrimSpace(clave)
	if clave == "" || len(clave) > 128 || contieneSensible(clave+" "+valor) {
		return models.NuevoError("preferencia_invalida", "La preferencia no es válida o contiene datos sensibles.", nil, false)
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO preferencias(clave, valor, actualizado_utc) VALUES(?, ?, ?)
		ON CONFLICT(clave) DO UPDATE SET valor=excluded.valor, actualizado_utc=excluded.actualizado_utc`,
		clave, valor, utc())
	return err
}

func (s *Store) AlternarFavorito(ctx context.Context, contexto models.ContextoAzure, activo bool) error {
	if err := contexto.ValidoPersistencia(); err != nil {
		return err
	}
	if activo {
		_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO favoritos VALUES(?, ?, ?, ?)`,
			identidad(contexto), contexto.SuscripcionID, contexto.RecursoID, utc())
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM favoritos WHERE identidad=? AND suscripcion_id=? AND recurso_id=?`,
		identidad(contexto), contexto.SuscripcionID, contexto.RecursoID)
	return err
}

func (s *Store) RegistrarReciente(ctx context.Context, contexto models.ContextoAzure) error {
	if err := contexto.ValidoPersistencia(); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO recientes VALUES(?, ?, ?, ?)`,
		identidad(contexto), contexto.SuscripcionID, contexto.RecursoID, utc())
	return err
}

func (s *Store) Favoritos(ctx context.Context, identidadCuenta, suscripcion string) ([]string, error) {
	return s.listarReferencias(ctx, "favoritos", identidadCuenta, suscripcion, 100)
}

func (s *Store) Recientes(ctx context.Context, identidadCuenta, suscripcion string) ([]string, error) {
	return s.listarReferencias(ctx, "recientes", identidadCuenta, suscripcion, 50)
}

func (s *Store) listarReferencias(ctx context.Context, tabla, identidadCuenta, suscripcion string, limite int) ([]string, error) {
	// El nombre de tabla procede exclusivamente de una constante interna.
	query := "SELECT recurso_id FROM " + tabla + " WHERE identidad=? AND suscripcion_id=? ORDER BY fecha_utc DESC LIMIT ?"
	filas, err := s.db.QueryContext(ctx, query, identidadCuenta, suscripcion, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var ids []string
	for filas.Next() {
		var id string
		if err := filas.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, filas.Err()
}

func (s *Store) GuardarPerfil(ctx context.Context, perfil models.PerfilPublicacion) error {
	if perfil.ID == "" || perfil.Nombre == "" {
		return models.NuevoError("perfil_incompleto", "El perfil necesita un identificador y un nombre.", nil, false)
	}
	if contieneSensible(perfil.ID + perfil.Nombre + perfil.Proyecto) {
		return models.NuevoError("perfil_sensible", "El perfil no puede contener credenciales ni secretos.", nil, false)
	}
	contenido, err := json.Marshal(perfil)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO perfiles(id, identidad, nombre, contenido, actualizado_utc) VALUES(?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET identidad=excluded.identidad, nombre=excluded.nombre,
			contenido=excluded.contenido, actualizado_utc=excluded.actualizado_utc`,
		perfil.ID, identidad(perfil.Contexto), perfil.Nombre, string(contenido), utc())
	return err
}

func (s *Store) ListarPerfiles(ctx context.Context, identidadCuenta string) ([]models.PerfilPublicacion, error) {
	filas, err := s.db.QueryContext(ctx, `SELECT contenido FROM perfiles WHERE identidad=? ORDER BY actualizado_utc DESC`, identidadCuenta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var perfiles []models.PerfilPublicacion
	for filas.Next() {
		var contenido []byte
		if err := filas.Scan(&contenido); err != nil {
			return nil, err
		}
		var perfil models.PerfilPublicacion
		if err := json.Unmarshal(contenido, &perfil); err != nil {
			return nil, err
		}
		perfiles = append(perfiles, perfil)
	}
	return perfiles, filas.Err()
}

func (s *Store) ObtenerPerfil(ctx context.Context, id string) (models.PerfilPublicacion, error) {
	var contenido []byte
	err := s.db.QueryRowContext(ctx, `SELECT contenido FROM perfiles WHERE id=?`, id).Scan(&contenido)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PerfilPublicacion{}, models.NuevoError(
			"perfil_no_disponible",
			"El perfil de publicación ya no está disponible.",
			nil,
			false,
		)
	}
	if err != nil {
		return models.PerfilPublicacion{}, err
	}
	var perfil models.PerfilPublicacion
	if err := json.Unmarshal(contenido, &perfil); err != nil {
		return models.PerfilPublicacion{}, err
	}
	return perfil, nil
}

func (s *Store) EliminarPerfil(ctx context.Context, id, identidadCuenta string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM perfiles WHERE id=? AND identidad=?`, id, identidadCuenta)
	return err
}

func (s *Store) GuardarTrabajo(ctx context.Context, trabajo models.TrabajoSnapshot, planID string) error {
	contenido, err := json.Marshal(trabajo)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO operaciones(id, plan_id, identidad, suscripcion_id, recurso_id, tipo, estado, contenido, creado_utc, actualizado_utc)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET estado=excluded.estado, contenido=excluded.contenido, actualizado_utc=excluded.actualizado_utc`,
		trabajo.ID, planID, identidad(trabajo.Contexto), trabajo.Contexto.SuscripcionID,
		trabajo.Contexto.RecursoID, trabajo.Tipo, string(trabajo.Estado), string(contenido),
		trabajo.CreadoUTC.Format(time.RFC3339Nano), trabajo.ActualizadoUTC.Format(time.RFC3339Nano))
	return err
}

func (s *Store) GuardarEvento(ctx context.Context, evento models.EventoTrabajo) error {
	contenido, err := json.Marshal(evento)
	if err != nil {
		return err
	}
	if contieneSensible(string(contenido)) {
		return models.NuevoError("evento_sensible", "No se guardaron datos sensibles en el registro local.", nil, false)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO eventos(operacion_id, secuencia, contenido, fecha_utc) VALUES(?, ?, ?, ?)`,
		evento.Trabajo.ID, evento.Trabajo.Secuencia, string(contenido), evento.FechaUTC.Format(time.RFC3339Nano))
	return err
}

func (s *Store) Eventos(ctx context.Context, operacionID string, limite int) ([]models.EventoTrabajo, error) {
	if limite <= 0 || limite > 5000 {
		limite = 500
	}
	filas, err := s.db.QueryContext(ctx, `
		SELECT contenido FROM eventos WHERE operacion_id=? ORDER BY secuencia ASC LIMIT ?`,
		operacionID, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	resultado := []models.EventoTrabajo{}
	for filas.Next() {
		var contenido []byte
		if err := filas.Scan(&contenido); err != nil {
			return nil, err
		}
		var evento models.EventoTrabajo
		if err := json.Unmarshal(contenido, &evento); err != nil {
			return nil, err
		}
		resultado = append(resultado, evento)
	}
	return resultado, filas.Err()
}

func (s *Store) Trabajos(ctx context.Context, limite int) ([]models.TrabajoSnapshot, error) {
	if limite <= 0 || limite > 500 {
		limite = 100
	}
	filas, err := s.db.QueryContext(ctx, `SELECT contenido FROM operaciones ORDER BY actualizado_utc DESC LIMIT ?`, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var resultado []models.TrabajoSnapshot
	for filas.Next() {
		var contenido []byte
		if err := filas.Scan(&contenido); err != nil {
			return nil, err
		}
		var trabajo models.TrabajoSnapshot
		if err := json.Unmarshal(contenido, &trabajo); err != nil {
			return nil, err
		}
		resultado = append(resultado, trabajo)
	}
	return resultado, filas.Err()
}

func (s *Store) Trabajo(ctx context.Context, id string) (models.TrabajoSnapshot, error) {
	var contenido []byte
	err := s.db.QueryRowContext(ctx, `SELECT contenido FROM operaciones WHERE id=?`, id).Scan(&contenido)
	if errors.Is(err, sql.ErrNoRows) {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"trabajo_no_encontrado", "No se encontró el trabajo en el historial local.", nil, false)
	}
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	var trabajo models.TrabajoSnapshot
	if err := json.Unmarshal(contenido, &trabajo); err != nil {
		return models.TrabajoSnapshot{}, err
	}
	return trabajo, nil
}

func (s *Store) Rotar(ctx context.Context, maxOperaciones, maxEventos int) error {
	if maxOperaciones <= 0 {
		maxOperaciones = 200
	}
	if maxEventos <= 0 {
		maxEventos = 5000
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		DELETE FROM eventos WHERE id NOT IN (SELECT id FROM eventos ORDER BY id DESC LIMIT ?)`, maxEventos)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		DELETE FROM operaciones WHERE id NOT IN (
			SELECT id FROM operaciones ORDER BY actualizado_utc DESC LIMIT ?)`, maxOperaciones)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func identidad(c models.ContextoAzure) string {
	return c.CuentaID + "@" + c.TenantID
}

func utc() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func contieneSensible(texto string) bool {
	t := strings.ToLower(texto)
	return strings.Contains(t, "accesstoken") ||
		strings.Contains(t, "access_token") ||
		strings.Contains(t, "refresh_token") ||
		strings.Contains(t, "client_secret") ||
		strings.Contains(t, "accountkey") ||
		strings.Contains(t, "sharedaccesssignature") ||
		strings.Contains(t, "sig=")
}
