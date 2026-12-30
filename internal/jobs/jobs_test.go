// SPDX-License-Identifier: GPL-3.0-only

package jobs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/felinovich/openaz-manager/internal/azure"
	"github.com/felinovich/openaz-manager/internal/models"
	"github.com/felinovich/openaz-manager/internal/store"
)

type adaptadorFalso struct {
	inicio chan struct{}
}

func (a *adaptadorFalso) Familia() string                 { return "falso" }
func (a *adaptadorFalso) Capacidades() []models.Capacidad { return nil }
func (a *adaptadorFalso) Listar(context.Context, models.ContextoAzure, models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	return models.Pagina[models.Recurso]{}, nil
}
func (a *adaptadorFalso) Preparar(models.OperacionRequest) (models.Impacto, []string, error) {
	return models.Impacto{Descripcion: "Prueba"}, []string{"version"}, nil
}
func (a *adaptadorFalso) Ejecutar(ctx context.Context, _ models.OperacionRequest) error {
	select {
	case a.inicio <- struct{}{}:
	default:
	}
	<-ctx.Done()
	return ctx.Err()
}

type adaptadorExitoTrasCancelar struct {
	inicio chan struct{}
}

func (a *adaptadorExitoTrasCancelar) Familia() string                 { return "falso" }
func (a *adaptadorExitoTrasCancelar) Capacidades() []models.Capacidad { return nil }
func (a *adaptadorExitoTrasCancelar) Listar(context.Context, models.ContextoAzure, models.PaginaRequest) (models.Pagina[models.Recurso], error) {
	return models.Pagina[models.Recurso]{}, nil
}
func (a *adaptadorExitoTrasCancelar) Preparar(models.OperacionRequest) (models.Impacto, []string, error) {
	return models.Impacto{Descripcion: "Prueba"}, []string{"version"}, nil
}
func (a *adaptadorExitoTrasCancelar) Ejecutar(ctx context.Context, _ models.OperacionRequest) error {
	select {
	case a.inicio <- struct{}{}:
	default:
	}
	<-ctx.Done()
	return nil
}

func TestIniciarExigeConfirmacionExplicitaYUnSoloUso(t *testing.T) {
	fake := &adaptadorFalso{inicio: make(chan struct{}, 1)}
	motor := Nuevo(map[string]azure.Adaptador{"falso": fake}, nil)
	req := models.OperacionRequest{
		Accion: "crear", Familia: "falso",
		Contexto: models.ContextoAzure{SuscripcionID: "sub"},
	}
	plan, err := motor.Preparar(req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := motor.Iniciar(context.Background(), models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion,
	}); err == nil {
		t.Fatal("la operación se ejecutó sin confirmación")
	}
	// El plan inválido se consume y no puede reutilizarse.
	if _, err := motor.Iniciar(context.Background(), models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion, Confirmado: true,
	}); err == nil {
		t.Fatal("se reutilizó un plan rechazado")
	}
}

func TestCancelarMarcaIncierreLocalAntesDeCompletar(t *testing.T) {
	fake := &adaptadorFalso{inicio: make(chan struct{}, 1)}
	motor := Nuevo(map[string]azure.Adaptador{"falso": fake}, nil)
	plan, err := motor.Preparar(models.OperacionRequest{
		Accion: "crear", Familia: "falso", Contexto: models.ContextoAzure{SuscripcionID: "sub"},
	})
	if err != nil {
		t.Fatal(err)
	}
	trabajo, err := motor.Iniciar(context.Background(), models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion, Confirmado: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-fake.inicio:
	case <-time.After(time.Second):
		t.Fatal("la operación no inició")
	}
	estado, err := motor.Cancelar(trabajo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if estado.Estado != models.TrabajoCancelacionPedida {
		t.Fatalf("estado esperado cancelación solicitada, fue %s", estado.Estado)
	}
	for {
		final, _ := motor.Snapshot(trabajo.ID)
		if final.Estado != models.TrabajoEjecutando && final.Estado != models.TrabajoCancelacionPedida {
			if !errors.Is(context.Canceled, context.Canceled) || final.Estado != models.TrabajoEstadoIncierto {
				t.Fatalf("estado final incorrecto: %s", final.Estado)
			}
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestCancelarNoSeSobrescribePorUnExitoPosterior(t *testing.T) {
	fake := &adaptadorExitoTrasCancelar{inicio: make(chan struct{}, 1)}
	motor := Nuevo(map[string]azure.Adaptador{"falso": fake}, nil)
	plan, err := motor.Preparar(models.OperacionRequest{
		Accion: "crear", Familia: "falso", Contexto: models.ContextoAzure{SuscripcionID: "sub"},
	})
	if err != nil {
		t.Fatal(err)
	}
	trabajo, err := motor.Iniciar(context.Background(), models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion, Confirmado: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	<-fake.inicio
	_, err = motor.Cancelar(trabajo.ID)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		final, _ := motor.Snapshot(trabajo.ID)
		if final.Estado != models.TrabajoEjecutando && final.Estado != models.TrabajoCancelacionPedida {
			if final.Estado != models.TrabajoEstadoIncierto {
				t.Fatalf("la cancelación fue sobrescrita: %s", final.Estado)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("la cancelación no llegó a un estado final")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestRestaurarCargaHistoricoSinReejecutar(t *testing.T) {
	raiz, err := os.MkdirTemp(".", ".jobs-restaurar-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(raiz) })
	almacen, err := store.Abrir(filepath.Join(raiz, "datos.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = almacen.Close() })
	ahora := time.Now().UTC()
	progreso := 77.0
	trabajo := models.TrabajoSnapshot{
		ID: "job_historico", PlanID: "plan_historico", Tipo: "deploy",
		Contexto: models.ContextoAzure{SuscripcionID: "sub"},
		Estado:   models.TrabajoEjecutando, Mensaje: "En curso antes del cierre",
		CreadoUTC: ahora, ActualizadoUTC: ahora, Secuencia: 3, Cancelable: true,
		Porcentaje: &progreso,
	}
	if err := almacen.GuardarTrabajo(context.Background(), trabajo, trabajo.PlanID); err != nil {
		t.Fatal(err)
	}
	ejecuciones := 0
	adaptador := &adaptadorFalso{inicio: make(chan struct{}, 1)}
	motor := Nuevo(map[string]azure.Adaptador{"falso": adaptador}, almacen)
	motor.Restaurar([]models.TrabajoSnapshot{trabajo})
	restaurado, err := motor.Snapshot(trabajo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restaurado.Estado != models.TrabajoEstadoIncierto || restaurado.Cancelable ||
		restaurado.Porcentaje != nil {
		t.Fatalf("snapshot histórico reejecutable o mal reconciliado: %#v", restaurado)
	}
	select {
	case <-adaptador.inicio:
		ejecuciones++
	default:
	}
	if ejecuciones != 0 {
		t.Fatal("la restauración reejecutó la operación")
	}
	segundo := Nuevo(map[string]azure.Adaptador{"falso": adaptador}, almacen)
	desdeStore, err := segundo.Snapshot(trabajo.ID)
	if err != nil || desdeStore.ID != trabajo.ID {
		t.Fatalf("la consulta no cayó a SQLite: snapshot=%#v error=%v", desdeStore, err)
	}
}

func TestTieneTrabajosActivosIncluyeCancelacionPedida(t *testing.T) {
	for _, estado := range []models.EstadoTrabajo{
		models.TrabajoPendiente, models.TrabajoEjecutando, models.TrabajoCancelacionPedida,
	} {
		if !TieneTrabajosActivos([]models.TrabajoSnapshot{{Estado: estado}}) {
			t.Fatalf("no se reconoció como activo el estado %s", estado)
		}
	}
	if TieneTrabajosActivos([]models.TrabajoSnapshot{
		{Estado: models.TrabajoCompletado},
		{Estado: models.TrabajoFallido},
		{Estado: models.TrabajoEstadoIncierto},
	}) {
		t.Fatal("se marcó un historial final como trabajo activo")
	}
}
func TestMotorPublicaContratoJobsUpdate(t *testing.T) {
	fake := &adaptadorFalso{inicio: make(chan struct{}, 1)}
	motor := Nuevo(map[string]azure.Adaptador{"falso": fake}, nil)
	eventos := make(chan models.EventoTrabajo, 8)
	motor.SetHandler(func(evento models.EventoTrabajo) {
		eventos <- evento
	})
	plan, err := motor.Preparar(models.OperacionRequest{
		Accion: "crear", Familia: "falso",
		Contexto: models.ContextoAzure{
			SuscripcionID: "sub", RecursoID: "/subscriptions/sub/recurso",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	trabajo, err := motor.Iniciar(context.Background(), models.IniciarOperacionRequest{
		PlanID: plan.ID, TokenConfirmacion: plan.TokenConfirmacion, Confirmado: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	evento := <-eventos
	if evento.Tipo != "jobs:update" || evento.Trabajo.ID != trabajo.ID ||
		evento.Trabajo.Secuencia == 0 || evento.FechaUTC.IsZero() {
		t.Fatalf("evento de trabajo inválido: %#v", evento)
	}
	<-fake.inicio
	_, err = motor.Cancelar(trabajo.ID)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		final, _ := motor.Snapshot(trabajo.ID)
		if final.Estado == models.TrabajoEstadoIncierto {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("el trabajo de prueba no terminó")
		}
		time.Sleep(time.Millisecond)
	}
}
