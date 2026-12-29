// SPDX-License-Identifier: GPL-3.0-only

package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/felinovich/openaz-manager/internal/azure"
	"github.com/felinovich/openaz-manager/internal/models"
	"github.com/felinovich/openaz-manager/internal/store"
)

type EventoHandler func(models.EventoTrabajo)

type Operacion struct {
	Plan   models.OperacionPlan
	Cancel context.CancelFunc
}

type Motor struct {
	mu          sync.RWMutex
	planes      map[string]models.OperacionPlan
	trabajos    map[string]*controlTrabajo
	adaptadores map[string]azure.Adaptador
	store       *store.Store
	handler     EventoHandler
	demo        bool
	ahora       func() time.Time
}

type controlTrabajo struct {
	snapshot models.TrabajoSnapshot
	cancel   context.CancelFunc
	remoto   bool
}

func Nuevo(adaptadores map[string]azure.Adaptador, almacen *store.Store) *Motor {
	return &Motor{
		planes:      make(map[string]models.OperacionPlan),
		trabajos:    make(map[string]*controlTrabajo),
		adaptadores: adaptadores,
		store:       almacen,
		ahora:       func() time.Time { return time.Now().UTC() },
	}
}

func (m *Motor) SetHandler(handler EventoHandler) { m.handler = handler }
func (m *Motor) SetDemo(demo bool)                { m.demo = demo }

func (m *Motor) RegistrarPlan(plan models.OperacionPlan) {
	m.mu.Lock()
	m.planes[plan.ID] = plan
	m.mu.Unlock()
}

func (m *Motor) Preparar(req models.OperacionRequest) (models.OperacionPlan, error) {
	if err := req.Contexto.Validar(); err != nil {
		return models.OperacionPlan{}, err
	}
	adaptador, ok := m.adaptadores[req.Familia]
	if !ok {
		return models.OperacionPlan{}, models.NuevoError(
			"familia_no_admitida", "No existe un adaptador seguro para este tipo de recurso.", nil, false)
	}
	impacto, args, err := adaptador.Preparar(req)
	if err != nil {
		return models.OperacionPlan{}, err
	}
	id, err := nuevoID("plan")
	if err != nil {
		return models.OperacionPlan{}, err
	}
	token, err := tokenAleatorio()
	if err != nil {
		return models.OperacionPlan{}, err
	}
	plan := models.OperacionPlan{
		ID: id, Request: req, Impacto: impacto, TokenConfirmacion: token,
		Caduca: m.ahora().Add(10 * time.Minute), ComandoSeguro: azure.ComandoVisible(args),
		CapacidadDisponible: true,
	}
	m.mu.Lock()
	m.planes[plan.ID] = plan
	m.mu.Unlock()
	return plan, nil
}

func (m *Motor) Iniciar(ctx context.Context, req models.IniciarOperacionRequest) (models.TrabajoSnapshot, error) {
	m.mu.Lock()
	plan, ok := m.planes[req.PlanID]
	if ok {
		delete(m.planes, req.PlanID)
	}
	m.mu.Unlock()
	if !ok {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"plan_no_encontrado", "La revisión caducó o ya se usó. Prepara la operación de nuevo.", nil, false)
	}
	if m.ahora().After(plan.Caduca) || req.TokenConfirmacion != plan.TokenConfirmacion {
		return models.TrabajoSnapshot{}, models.NuevoError("confirmacion_invalida", "La confirmación de la operación no es válida.", nil, false)
	}
	if !req.Confirmado {
		return models.TrabajoSnapshot{}, models.NuevoError("confirmacion_requerida", "Confirma explícitamente la operación antes de ejecutarla.", nil, false)
	}
	if plan.Impacto.RequiereTexto != "" && req.FraseConfirmacion != plan.Impacto.RequiereTexto {
		return models.TrabajoSnapshot{}, models.NuevoError(
			"nombre_confirmacion", "Escribe el nombre exacto del grupo para confirmar su eliminación.", nil, false)
	}
	id, err := nuevoID("job")
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	ahora := m.ahora()
	trabajo := models.TrabajoSnapshot{
		ID: id, PlanID: plan.ID, Tipo: plan.Request.Accion, Contexto: plan.Request.Contexto,
		Estado: models.TrabajoPendiente, Hito: "confirmado", Mensaje: "Operación preparada.",
		CreadoUTC: ahora, ActualizadoUTC: ahora, Secuencia: 1, Cancelable: true, Demostracion: m.demo,
	}
	execCtx, cancel := context.WithCancel(ctx)
	control := &controlTrabajo{snapshot: trabajo, cancel: cancel}
	m.mu.Lock()
	m.trabajos[id] = control
	m.mu.Unlock()
	m.publicar(control.snapshot)

	adaptador := m.adaptadores[plan.Request.Familia]
	go m.ejecutar(execCtx, cancel, plan, control, adaptador)
	return trabajo, nil
}

func (m *Motor) ejecutar(ctx context.Context, cancel context.CancelFunc, plan models.OperacionPlan, control *controlTrabajo, adaptador azure.Adaptador) {
	defer cancel()
	m.actualizar(control, models.TrabajoEjecutando, "ejecucion", "Ejecutando con Azure CLI.", nil)
	control.remoto = true
	if err := adaptador.Ejecutar(ctx, plan.Request); err != nil {
		estado := models.TrabajoFallido
		p := models.ComoProblema(err)
		if errors.Is(err, context.Canceled) || p.Codigo == "operacion_cancelada" {
			estado = models.TrabajoEstadoIncierto
			p = models.NuevoError(
				"cancelacion_local",
				"Se interrumpió la espera local. La acción puede haber continuado en Azure.",
				err,
				false,
			).Problema
		}
		m.actualizar(control, estado, "final", p.Mensaje, &p)
		return
	}
	m.actualizar(control, models.TrabajoCompletado, "verificacion", "Operación completada.", nil)
}

func (m *Motor) actualizar(control *controlTrabajo, estado models.EstadoTrabajo, hito, mensaje string, problema *models.Problema) {
	m.mu.Lock()
	control.snapshot.Estado = estado
	control.snapshot.Hito = hito
	control.snapshot.Mensaje = models.Depurar(mensaje)
	control.snapshot.Problema = problema
	control.snapshot.ActualizadoUTC = m.ahora()
	control.snapshot.Secuencia++
	control.snapshot.Cancelable = estado == models.TrabajoEjecutando || estado == models.TrabajoPendiente
	copia := control.snapshot
	m.mu.Unlock()
	m.publicar(copia)
}

func (m *Motor) publicar(trabajo models.TrabajoSnapshot) {
	evento := models.EventoTrabajo{Tipo: "jobs:update", Trabajo: trabajo, FechaUTC: m.ahora()}
	if m.store != nil {
		_ = m.store.GuardarTrabajo(context.Background(), trabajo, trabajo.PlanID)
		_ = m.store.GuardarEvento(context.Background(), evento)
	}
	if m.handler != nil {
		m.handler(evento)
	}
}

func (m *Motor) Snapshot(id string) (models.TrabajoSnapshot, error) {
	m.mu.RLock()
	control, ok := m.trabajos[id]
	m.mu.RUnlock()
	if !ok {
		return models.TrabajoSnapshot{}, models.NuevoError("trabajo_no_encontrado", "No se encontró el trabajo.", nil, false)
	}
	return control.snapshot, nil
}

func (m *Motor) Snapshots() []models.TrabajoSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	resultado := make([]models.TrabajoSnapshot, 0, len(m.trabajos))
	for _, control := range m.trabajos {
		resultado = append(resultado, control.snapshot)
	}
	return resultado
}

func (m *Motor) Cancelar(id string) (models.TrabajoSnapshot, error) {
	m.mu.Lock()
	control, ok := m.trabajos[id]
	if !ok {
		m.mu.Unlock()
		return models.TrabajoSnapshot{}, models.NuevoError("trabajo_no_encontrado", "No se encontró el trabajo.", nil, false)
	}
	if !control.snapshot.Cancelable {
		copia := control.snapshot
		m.mu.Unlock()
		return copia, nil
	}
	control.snapshot.Estado = models.TrabajoCancelacionPedida
	control.snapshot.Mensaje = "Cancelación local solicitada."
	control.snapshot.ActualizadoUTC = m.ahora()
	control.snapshot.Secuencia++
	control.snapshot.Cancelable = false
	copia := control.snapshot
	cancel := control.cancel
	m.mu.Unlock()
	cancel()
	m.publicar(copia)
	return copia, nil
}

func nuevoID(prefijo string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crear identificador: %w", err)
	}
	return prefijo + "_" + hex.EncodeToString(b), nil
}

func tokenAleatorio() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func IdentificadorValido(valor string) bool {
	valor = strings.TrimSpace(valor)
	return strings.HasPrefix(valor, "job_") || strings.HasPrefix(valor, "plan_")
}
