// SPDX-License-Identifier: GPL-3.0-only

package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/felinovich/openaz-manager/internal/models"
)

func almacenPrueba(t *testing.T) *Store {
	t.Helper()
	dir, err := os.MkdirTemp(".", ".store-prueba-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	s, err := Abrir(filepath.Join(dir, "datos.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestMigracionesPerfilesFavoritosYTrabajos(t *testing.T) {
	s := almacenPrueba(t)
	ctx := context.Background()
	contexto := models.ContextoAzure{
		CuentaID: "cuenta", TenantID: "tenant", SuscripcionID: "sub",
		Grupo: "grupo", RecursoID: "/subscriptions/sub/resourceGroups/grupo/providers/Microsoft.Web/sites/app",
	}
	if err := s.GuardarPreferencia(ctx, "tema", "oscuro"); err != nil {
		t.Fatal(err)
	}
	tema, err := s.ObtenerPreferencia(ctx, "tema")
	if err != nil || tema != "oscuro" {
		t.Fatalf("preferencia: %q, %v", tema, err)
	}
	if err := s.AlternarFavorito(ctx, contexto, true); err != nil {
		t.Fatal(err)
	}
	favoritos, err := s.Favoritos(ctx, "cuenta@tenant", "sub")
	if err != nil || len(favoritos) != 1 {
		t.Fatalf("favoritos: %#v, %v", favoritos, err)
	}
	perfil := models.PerfilPublicacion{ID: "perfil", Nombre: "Producción", Contexto: contexto}
	if err := s.GuardarPerfil(ctx, perfil); err != nil {
		t.Fatal(err)
	}
	perfiles, err := s.ListarPerfiles(ctx, "cuenta@tenant")
	if err != nil || len(perfiles) != 1 {
		t.Fatalf("perfiles: %#v, %v", perfiles, err)
	}
	trabajo := models.TrabajoSnapshot{
		ID: "job_test", PlanID: "plan_test", Tipo: "deploy", Contexto: contexto,
		Estado: models.TrabajoCompletado, CreadoUTC: time.Now().UTC(), ActualizadoUTC: time.Now().UTC(),
		Secuencia: 2,
	}
	if err := s.GuardarTrabajo(ctx, trabajo, trabajo.PlanID); err != nil {
		t.Fatal(err)
	}
	trabajos, err := s.Trabajos(ctx, 10)
	if err != nil || len(trabajos) != 1 {
		t.Fatalf("trabajos: %#v, %v", trabajos, err)
	}
}

func TestNoGuardaSecretosEnPreferenciasOEventos(t *testing.T) {
	s := almacenPrueba(t)
	if err := s.GuardarPreferencia(context.Background(), "token", "access_token=secreto-sintetico"); err == nil {
		t.Fatal("se aceptó un dato sensible")
	}
	evento := models.EventoTrabajo{
		Trabajo: models.TrabajoSnapshot{
			ID: "job_test", Secuencia: 1, Mensaje: "SharedAccessSignature=sintetica",
		},
	}
	if err := s.GuardarEvento(context.Background(), evento); err == nil {
		t.Fatal("se aceptó un evento sensible")
	}
}

func TestRotarAplicaLimitesNoSensibles(t *testing.T) {
	s := almacenPrueba(t)
	ctx := context.Background()
	ahora := time.Now().UTC()
	for i := 0; i < 3; i++ {
		trabajo := models.TrabajoSnapshot{
			ID: "job_" + string(rune('a'+i)), PlanID: "plan_" + string(rune('a'+i)),
			Estado: models.TrabajoCompletado, Contexto: models.ContextoAzure{SuscripcionID: "sub"},
			CreadoUTC:      ahora.Add(time.Duration(i) * time.Second),
			ActualizadoUTC: ahora.Add(time.Duration(i) * time.Second),
			Secuencia:      uint64(i + 1),
		}
		if err := s.GuardarTrabajo(ctx, trabajo, trabajo.PlanID); err != nil {
			t.Fatal(err)
		}
		if err := s.GuardarEvento(ctx, models.EventoTrabajo{
			Tipo: "jobs:update", Trabajo: trabajo, FechaUTC: trabajo.ActualizadoUTC,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Rotar(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	trabajos, err := s.Trabajos(ctx, 10)
	if err != nil || len(trabajos) != 1 || trabajos[0].ID != "job_c" {
		t.Fatalf("la rotación no conservó solo la operación más reciente: %#v, %v", trabajos, err)
	}
	var eventos int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM eventos`).Scan(&eventos); err != nil {
		t.Fatal(err)
	}
	if eventos != 2 {
		t.Fatalf("la rotación conservó %d eventos, se esperaban 2", eventos)
	}
}
