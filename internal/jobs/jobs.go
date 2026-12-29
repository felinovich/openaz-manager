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
	ahora       func() time.Time
}

type controlTrabajo struct {
	snapshot models.TrabajoSnapshot
	cancel   context.CancelFunc
}

type ActualizacionTrabajo struct {
	Hito       string
	Mensaje    string
	Porcentaje *float64
	Bytes      int64
	TotalBytes int64
}

type EjecutarTarea func(context.Context, func(ActualizacionTrabajo)) error

func Nuevo(adaptadores map[string]azure.Adaptador, almacen *store.Store) *Motor {
	return &Motor{
		planes:      make(map[string]models.OperacionPlan),
		trabajos:    make(map[string]*controlTrabajo),
		adaptadores: adaptadores,
		store:       almacen,
		ahora:       func() time.Time { return time.Now().UTC() },
	}
}

func (m *Motor) SetHandler(handler EventoHandler) {
	m.mu.Lock()
	m.handler = handler
	m.mu.Unlock()
}

func (m *Motor) Restaurar(trabajos []models.TrabajoSnapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, trabajo := range trabajos {
		trabajo.Cancelable = false
		if trabajo.ID == "" {
			continue
		}
		if trabajo.Estado == models.TrabajoPendiente ||
			trabajo.Estado == models.TrabajoEjecutando ||
			trabajo.Estado == models.TrabajoCancelacionPedida {
			p := models.NuevoError(
				"estado_reconciliado",
				"El trabajo quedó pendiente al cerrar la aplicación. No se relanzó; comprueba el estado en Azure.",
				nil,
				true,
			).Problema
			trabajo.Estado = models.TrabajoEstadoIncierto
			trabajo.Problema = &p
			trabajo.Porcentaje = nil
			trabajo.ActualizadoUTC = m.ahora()
		}
		m.trabajos[trabajo.ID] = &controlTrabajo{
			snapshot: copiarSnapshot(trabajo),
			cancel:   func() {},
		}
	}
}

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
			"texto_confirmacion",
			"Escribe exactamente «"+plan.Impacto.RequiereTexto+"» para confirmar esta operación.",
			nil,
			false,
		)
	}
	id, err := nuevoID("job")
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	ahora := m.ahora()
	trabajo := models.TrabajoSnapshot{
		ID: id, PlanID: plan.ID, Tipo: plan.Request.Accion, Contexto: plan.Request.Contexto,
		Estado: models.TrabajoPendiente, Hito: "confirmado", Mensaje: "Operación preparada.",
		CreadoUTC: ahora, ActualizadoUTC: ahora, Secuencia: 1, Cancelable: true,
	}
	execCtx, cancel := context.WithCancel(ctx)
	control := &controlTrabajo{snapshot: trabajo, cancel: cancel}
	m.mu.Lock()
	m.trabajos[id] = control
	m.mu.Unlock()
	m.publicar(trabajo)

	adaptador := m.adaptadores[plan.Request.Familia]
	go m.ejecutar(execCtx, cancel, plan, control, adaptador)
	return trabajo, nil
}

// IniciarTarea registra una canalización local compleja que el navegador no
// puede construir: el ejecutor está cerrado dentro de Go y se limita a las
// herramientas y destinos preparados por la aplicación.
func (m *Motor) IniciarTarea(
	ctx context.Context,
	tipo string,
	contexto models.ContextoAzure,
	ejecutor EjecutarTarea,
) (models.TrabajoSnapshot, error) {
	if err := contexto.Validar(); err != nil {
		return models.TrabajoSnapshot{}, err
	}
	if ejecutor == nil {
		return models.TrabajoSnapshot{}, models.NuevoError("tarea_incompleta", "La tarea no tiene un ejecutor.", nil, false)
	}
	id, err := nuevoID("job")
	if err != nil {
		return models.TrabajoSnapshot{}, err
	}
	ahora := m.ahora()
	trabajo := models.TrabajoSnapshot{
		ID: id, PlanID: "tarea_" + id, Tipo: tipo, Contexto: contexto,
		Estado: models.TrabajoPendiente, Hito: "confirmado",
		Mensaje:   "Tarea confirmada. Preparando la primera etapa.",
		CreadoUTC: ahora, ActualizadoUTC: ahora, Secuencia: 1, Cancelable: true,
	}
	execCtx, cancel := context.WithCancel(ctx)
	control := &controlTrabajo{snapshot: trabajo, cancel: cancel}
	m.mu.Lock()
	m.trabajos[id] = control
	m.mu.Unlock()
	m.publicar(trabajo)
	go m.ejecutarTarea(execCtx, cancel, control, ejecutor)
	return trabajo, nil
}

func (m *Motor) ejecutarTarea(ctx context.Context, cancel context.CancelFunc, control *controlTrabajo, ejecutar EjecutarTarea) {
	defer cancel()
	actualizar := func(actualizacion ActualizacionTrabajo) {
		m.actualizarDetalle(control, models.TrabajoEjecutando, actualizacion)
	}
	m.actualizar(control, models.TrabajoEjecutando, "inicio", "La canalización real ha comenzado.", nil)
	if err := ejecutar(ctx, actualizar); err != nil {
		estado := models.TrabajoFallido
		p := models.ComoProblema(err)
		if errors.Is(err, context.Canceled) || p.Codigo == "operacion_cancelada" {
			estado = models.TrabajoEstadoIncierto
			p = models.NuevoError(
				"cancelacion_local",
				"Se interrumpió la espera local. La operación remota puede haber continuado.",
				err,
				false,
			).Problema
		}
		m.actualizar(control, estado, m.hito(control), p.Mensaje, &p)
		return
	}
	if err := contextoCancelado(ctx); err != nil {
		p := models.NuevoError(
			"cancelacion_local",
			"Se interrumpió la espera local. La operación remota puede haber continuado.",
			err,
			false,
		).Problema
		m.actualizar(control, models.TrabajoEstadoIncierto, m.hito(control), p.Mensaje, &p)
		return
	}
	m.actualizar(control, models.TrabajoCompletado, "verificacion", "Canalización completada con resultado comprobado.", nil)
}

func (m *Motor) ejecutar(ctx context.Context, cancel context.CancelFunc, plan models.OperacionPlan, control *controlTrabajo, adaptador azure.Adaptador) {
	defer cancel()
	m.actualizar(control, models.TrabajoEjecutando, "ejecucion", "Ejecutando con Azure CLI.", nil)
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
	if err := contextoCancelado(ctx); err != nil {
		p := models.NuevoError(
			"cancelacion_local",
			"Se interrumpió la espera local. La acción puede haber continuado en Azure.",
			err,
			false,
		).Problema
		m.actualizar(control, models.TrabajoEstadoIncierto, "final", p.Mensaje, &p)
		return
	}
	m.actualizar(control, models.TrabajoCompletado, "verificacion", "Operación completada.", nil)
}

func (m *Motor) actualizar(control *controlTrabajo, estado models.EstadoTrabajo, hito, mensaje string, problema *models.Problema) {
	m.mu.Lock()
	if control.snapshot.Estado == models.TrabajoCancelacionPedida {
		switch estado {
		case models.TrabajoPendiente, models.TrabajoEjecutando, models.TrabajoCompletado:
			estado = models.TrabajoEstadoIncierto
			hito = "final"
			mensaje = "La cancelación no puede confirmar el resultado remoto."
			p := models.NuevoError(
				"cancelacion_no_confirmada",
				"La cancelación fue local; comprueba en Azure antes de repetir la operación.",
				nil,
				true,
			).Problema
			problema = &p
		}
	}
	control.snapshot.Estado = estado
	if estado == models.TrabajoCompletado {
		completo := 100.0
		control.snapshot.Porcentaje = &completo
	} else if estado == models.TrabajoEstadoIncierto {
		control.snapshot.Porcentaje = nil
	}
	control.snapshot.Hito = hito
	control.snapshot.Mensaje = models.Depurar(mensaje)
	control.snapshot.Problema = problema
	control.snapshot.ActualizadoUTC = m.ahora()
	control.snapshot.Secuencia++
	control.snapshot.Cancelable = estado == models.TrabajoEjecutando || estado == models.TrabajoPendiente
	copia := copiarSnapshot(control.snapshot)
	m.mu.Unlock()
	m.publicar(copia)
}

func (m *Motor) actualizarDetalle(control *controlTrabajo, estado models.EstadoTrabajo, cambio ActualizacionTrabajo) {
	m.mu.Lock()
	if control.snapshot.Estado == models.TrabajoCancelacionPedida {
		m.mu.Unlock()
		return
	}
	control.snapshot.Estado = estado
	if cambio.Hito != "" {
		control.snapshot.Hito = cambio.Hito
	}
	control.snapshot.Mensaje = models.Depurar(cambio.Mensaje)
	if cambio.Porcentaje != nil {
		porcentaje := *cambio.Porcentaje
		control.snapshot.Porcentaje = &porcentaje
	} else {
		control.snapshot.Porcentaje = nil
	}
	if cambio.Bytes >= 0 {
		control.snapshot.Bytes = cambio.Bytes
	}
	if cambio.TotalBytes >= 0 {
		control.snapshot.TotalBytes = cambio.TotalBytes
	}
	control.snapshot.ActualizadoUTC = m.ahora()
	control.snapshot.Secuencia++
	control.snapshot.Cancelable = estado == models.TrabajoEjecutando
	copia := copiarSnapshot(control.snapshot)
	m.mu.Unlock()
	m.publicar(copia)
}

func (m *Motor) publicar(trabajo models.TrabajoSnapshot) {
	evento := models.EventoTrabajo{Tipo: "jobs:update", Trabajo: trabajo, FechaUTC: m.ahora()}
	if m.store != nil {
		if err := m.store.GuardarTrabajo(context.Background(), trabajo, trabajo.PlanID); err != nil {
			trabajo.Advertencias = append(trabajo.Advertencias, problemaPersistencia(err))
		}
		if esEstadoFinal(trabajo.Estado) {
			if err := m.store.Rotar(context.Background(), 200, 5000); err != nil {
				trabajo.Advertencias = append(trabajo.Advertencias, problemaPersistencia(err))
			}
		}
		evento.Trabajo = trabajo
		if err := m.store.GuardarEvento(context.Background(), evento); err != nil {
			trabajo.Advertencias = append(trabajo.Advertencias, problemaPersistencia(err))
		}
	}
	if len(trabajo.Advertencias) > 0 {
		m.mu.Lock()
		if control := m.trabajos[trabajo.ID]; control != nil {
			control.snapshot.Advertencias = append([]models.Problema(nil), trabajo.Advertencias...)
		}
		m.mu.Unlock()
		evento.Trabajo = trabajo
	}
	m.mu.RLock()
	handler := m.handler
	m.mu.RUnlock()
	if handler != nil {
		handler(evento)
	}
}

func esEstadoFinal(estado models.EstadoTrabajo) bool {
	switch estado {
	case models.TrabajoCompletado, models.TrabajoFallido, models.TrabajoCancelado, models.TrabajoEstadoIncierto:
		return true
	default:
		return false
	}
}

func problemaPersistencia(err error) models.Problema {
	return models.NuevoError(
		"almacen_degradado",
		"El resultado del trabajo no se pudo conservar o rotar completamente en SQLite.",
		err,
		true,
	).Problema
}

func (m *Motor) Snapshot(id string) (models.TrabajoSnapshot, error) {
	m.mu.RLock()
	control, ok := m.trabajos[id]
	var resultado models.TrabajoSnapshot
	if ok {
		resultado = copiarSnapshot(control.snapshot)
	}
	almacen := m.store
	m.mu.RUnlock()
	if !ok {
		if almacen != nil {
			return almacen.Trabajo(context.Background(), id)
		}
		return models.TrabajoSnapshot{}, models.NuevoError("trabajo_no_encontrado", "No se encontró el trabajo.", nil, false)
	}
	return resultado, nil
}

func (m *Motor) Snapshots() []models.TrabajoSnapshot {
	m.mu.RLock()
	resultado := make([]models.TrabajoSnapshot, 0, len(m.trabajos))
	presentes := make(map[string]bool, len(m.trabajos))
	for _, control := range m.trabajos {
		resultado = append(resultado, copiarSnapshot(control.snapshot))
		presentes[control.snapshot.ID] = true
	}
	almacen := m.store
	m.mu.RUnlock()
	if almacen != nil {
		historicos, err := almacen.Trabajos(context.Background(), 100)
		if err == nil {
			for _, trabajo := range historicos {
				if !presentes[trabajo.ID] {
					resultado = append(resultado, trabajo)
				}
			}
		}
	}
	return resultado
}

func (m *Motor) TieneTrabajosActivos() bool {
	return TieneTrabajosActivos(m.Snapshots())
}

func TieneTrabajosActivos(trabajos []models.TrabajoSnapshot) bool {
	for _, trabajo := range trabajos {
		switch trabajo.Estado {
		case models.TrabajoPendiente, models.TrabajoEjecutando, models.TrabajoCancelacionPedida:
			return true
		}
	}
	return false
}

func (m *Motor) Cancelar(id string) (models.TrabajoSnapshot, error) {
	m.mu.Lock()
	control, ok := m.trabajos[id]
	if !ok {
		m.mu.Unlock()
		return models.TrabajoSnapshot{}, models.NuevoError("trabajo_no_encontrado", "No se encontró el trabajo.", nil, false)
	}
	if !control.snapshot.Cancelable {
		copia := copiarSnapshot(control.snapshot)
		m.mu.Unlock()
		return copia, nil
	}
	control.snapshot.Estado = models.TrabajoCancelacionPedida
	control.snapshot.Mensaje = "Cancelación local solicitada."
	control.snapshot.ActualizadoUTC = m.ahora()
	control.snapshot.Secuencia++
	control.snapshot.Cancelable = false
	copia := copiarSnapshot(control.snapshot)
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

func (m *Motor) hito(control *controlTrabajo) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return control.snapshot.Hito
}

func copiarSnapshot(trabajo models.TrabajoSnapshot) models.TrabajoSnapshot {
	copia := trabajo
	if trabajo.Porcentaje != nil {
		porcentaje := *trabajo.Porcentaje
		copia.Porcentaje = &porcentaje
	}
	if trabajo.Problema != nil {
		problema := *trabajo.Problema
		copia.Problema = &problema
	}
	if trabajo.Advertencias != nil {
		copia.Advertencias = append([]models.Problema(nil), trabajo.Advertencias...)
	}
	return copia
}

func contextoCancelado(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func IdentificadorValido(valor string) bool {
	valor = strings.TrimSpace(valor)
	return strings.HasPrefix(valor, "job_") || strings.HasPrefix(valor, "plan_")
}
