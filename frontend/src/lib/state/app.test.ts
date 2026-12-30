// SPDX-License-Identifier: GPL-3.0-only

import { describe, expect, it } from 'vitest';
import { demoResources } from '../client/demo.test-fixture';
import { initialState, reduceApp, resourceContext, resourceDataScope } from './app';
import { capabilityRequest, capabilityResponseIsCurrent } from './capabilities';
import { captureResourceLoad, resourceLoadResponseIsCurrent } from './resource-load';
import {
  operationEventIsForEnvironment,
  operationFromJobUpdate
} from './operation-events';
import { creationResourceIdentity } from './creation';

describe('estado de OpenAz Manager', () => {
  it('selecciona solo recursos existentes y conserva recientes sin duplicados', () => {
    const loaded = reduceApp(initialState, {
      type: 'environment-loaded',
      environment: { mode: 'wails', state: 'ready', message: 'Prueba local' },
      resources: demoResources
    });
    const first = demoResources[0];
    const second = demoResources[1];
    const withRecent = reduceApp(loaded, { type: 'set-recent', ids: [first.id] });
    const selected = reduceApp(reduceApp(withRecent, { type: 'select-resource', id: second.id }), {
      type: 'select-resource',
      id: second.id
    });

    expect(selected.selectedResourceId).toBe(second.id);
    expect(selected.recent).toEqual([second.id, first.id]);
    expect(reduceApp(selected, { type: 'select-resource', id: 'inexistente' })).toBe(selected);
  });

  it('mantiene el contexto completo y aislado por recurso', () => {
    const contexts = demoResources.slice(0, 2).map(resourceContext);

    expect(contexts[0].resourceId).not.toBe(contexts[1].resourceId);
    expect(contexts[0]).toMatchObject({
      account: demoResources[0].account,
      tenant: demoResources[0].tenant,
      subscriptionId: demoResources[0].subscriptionId,
      resourceGroup: demoResources[0].resourceGroup,
      environment: demoResources[0].environment
    });
  });

  it('no conserva datos inventados al cargar un entorno conectado sin recursos', () => {
    const state = reduceApp(
      reduceApp(initialState, {
        type: 'environment-loaded',
        environment: { mode: 'wails', state: 'ready', message: 'Prueba local' },
        resources: demoResources
      }),
      {
        type: 'environment-loaded',
        environment: { mode: 'wails', state: 'connected', message: 'Conectado' },
        resources: []
      }
    );

    expect(state.resources).toEqual([]);
    expect(state.selectedResourceId).toBeNull();
    expect(state.recent).toEqual([]);
  });

  it('añade y reemplaza operaciones sin duplicarlas', () => {
    const operation = {
      id: 'operacion-1',
      kind: 'publish' as const,
      target: 'recurso',
      state: 'running' as const,
      progress: 50,
      currentStep: 3,
      message: 'En curso',
      events: [],
      startedAt: '2026-12-28T20:00:00Z'
    };
    const added = reduceApp(initialState, { type: 'add-operation', operation });
    const replaced = reduceApp(added, {
      type: 'replace-operation',
      operation: { ...operation, progress: 100, state: 'completed' }
    });

    expect(replaced.operations).toHaveLength(1);
    expect(replaced.operations[0].state).toBe('completed');
  });

  it('restaura historial incierto sin marcarlo como ejecución', () => {
    const restored = {
      id: 'restaurada',
      kind: 'publish' as const,
      target: '/subscriptions/sub/recurso',
      state: 'unknown' as const,
      currentStep: 5,
      message: 'No se relanzó; comprueba Azure.',
      events: [],
      startedAt: '2026-12-28T20:00:00Z'
    };
    const state = reduceApp(initialState, { type: 'set-operations', operations: [restored] });

    expect(state.operations).toEqual([restored]);
    expect(state.activeOperationId).toBeNull();
  });

  it('limpia inventario, operaciones y referencias visibles al cerrar sesión', () => {
    const populated = reduceApp(
      reduceApp(initialState, {
        type: 'environment-loaded',
        environment: { mode: 'wails', state: 'connected', message: 'Conectado' },
        resources: demoResources
      }),
      { type: 'set-operations', operations: [] }
    );
    const cleared = reduceApp(populated, {
      type: 'clear-context',
      environment: { mode: 'wails', state: 'signed-out', message: 'Sesión cerrada' }
    });

    expect(cleared.resources).toEqual([]);
    expect(cleared.operations).toEqual([]);
    expect(cleared.favorites).toEqual([]);
    expect(cleared.recent).toEqual([]);
  });

  it('limita Kudu y métricas a App Service y Functions', () => {
    expect(resourceDataScope('App Services').appService).toBe(true);
    expect(resourceDataScope('Functions').appService).toBe(true);
    expect(resourceDataScope('Almacenamiento').appService).toBe(false);
    expect(resourceDataScope('Redes').appService).toBe(false);
    expect(resourceDataScope('Otros').appService).toBe(false);
  });

  it('descarta capacidades tardías aunque cambie A, B y vuelva A', () => {
    const [a, b] = demoResources;
    const solicitudA = capabilityRequest(a, 1);

    expect(capabilityResponseIsCurrent(solicitudA, 1, a)).toBe(true);
    expect(capabilityResponseIsCurrent(solicitudA, 2, b)).toBe(false);
    expect(capabilityResponseIsCurrent(solicitudA, 3, a)).toBe(false);
  });
  it('descarta cargas tardías aunque vuelva el mismo recurso', () => {
    const [a, b] = demoResources;
    const request = captureResourceLoad(a, 1);

    expect(resourceLoadResponseIsCurrent(request, 1, a)).toBe(true);
    expect(resourceLoadResponseIsCurrent(request, 2, a)).toBe(false);
    expect(resourceLoadResponseIsCurrent(request, 1, b)).toBe(false);
    expect(resourceLoadResponseIsCurrent(request, 1, { ...a })).toBe(true);
  });

  it('convierte eventos de trabajo y conserva una sola operación global', () => {
    const event = {
      tipo: 'jobs:update' as const,
      fechaUtc: '2026-12-29T20:00:02Z',
      trabajo: {
        id: 'job-evento',
        tipo: 'publish',
        contexto: {
          cuentaId: demoResources[0].account,
          tenantId: demoResources[0].tenant,
          suscripcionId: demoResources[0].subscriptionId,
          recursoId: demoResources[0].id
        },
        estado: 'ejecutando',
        hito: 'transferencia',
        porcentaje: 64,
        mensaje: 'Transferencia en curso.',
        creadoUtc: '2026-12-29T20:00:00Z',
        actualizadoUtc: '2026-12-29T20:00:02Z',
        secuencia: 3
      }
    };
    const operation = operationFromJobUpdate(event);
    const environment = {
      mode: 'wails' as const,
      state: 'connected' as const,
      account: demoResources[0].account,
      tenant: demoResources[0].tenant,
      subscriptionId: demoResources[0].subscriptionId,
      message: 'Conectado'
    };

    expect(operation).toMatchObject({
      id: 'job-evento',
      state: 'running',
      currentStep: 3,
      progress: 64
    });
    expect(operationEventIsForEnvironment(event, environment)).toBe(true);
    const withEvent = reduceApp(
      reduceApp(initialState, { type: 'upsert-operation', operation: operation! }),
      { type: 'upsert-operation', operation: operation! }
    );
    const loaded = reduceApp(withEvent, {
      type: 'set-operations',
      operations: [
        { ...operation!, state: 'queued', sequence: 1 },
        { ...operation!, state: 'queued', sequence: 1 }
      ]
    });
    expect(loaded.operations).toHaveLength(1);
    expect(loaded.operations[0].state).toBe('running');
    expect(loaded.operations[0].events).toHaveLength(1);
  });

  it('mantiene Functions en un ID ARM de Microsoft.Web/sites con kind explícito', () => {
    const identity = creationResourceIdentity(
      'Functions',
      'sub-prueba',
      'rg-prueba',
      'funcion-prueba'
    );

    expect(identity).toEqual({
      type: 'Microsoft.Web/sites',
      resourceKind: 'functionapp',
      resourceId: '/subscriptions/sub-prueba/resourceGroups/rg-prueba/providers/Microsoft.Web/sites/funcion-prueba'
    });
    expect(identity?.resourceId).not.toContain('/sites/functionapp/');
    expect(creationResourceIdentity(
      'App Services',
      'sub-prueba',
      'rg-prueba',
      'app-prueba'
    )?.resourceKind).toBeUndefined();
  });
});
