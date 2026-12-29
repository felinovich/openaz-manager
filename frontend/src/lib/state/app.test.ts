// SPDX-License-Identifier: GPL-3.0-only

import { describe, expect, it } from 'vitest';
import { demoResources } from '../client/demo.test-fixture';
import { initialState, reduceApp, resourceContext } from './app';

describe('estado de OpenAz Manager', () => {
  it('selecciona solo recursos existentes y conserva recientes sin duplicados', () => {
    const loaded = reduceApp(initialState, {
      type: 'environment-loaded',
      environment: { mode: 'wails', state: 'ready', message: 'Prueba local' },
      resources: demoResources
    });
    const first = demoResources[0];
    const second = demoResources[1];
    const selected = reduceApp(reduceApp(loaded, { type: 'select-resource', id: second.id }), {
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
});
