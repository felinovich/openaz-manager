// SPDX-License-Identifier: GPL-3.0-only

import { describe, expect, it } from 'vitest';
import { DemoClient, demoResources } from './demo.test-fixture';
import { resourceContext } from '#lib/state/app';

describe('cliente de demostración', () => {
  it('declara de forma explícita que el modo no conecta con Azure', async () => {
    const client = new DemoClient();

    const environment = await client.detectEnvironment();

    expect(String(client.mode)).toBe('demo');
    expect(String(environment.mode)).toBe('demo');
    expect(environment.message).toMatch(/no se conectará/i);
  });

  it('avanza una publicación local hasta cinco hitos', async () => {
    const client = new DemoClient();
    const operation = await client.startPublication({
      context: resourceContext(demoResources[0]),
      profile: 'Prueba',
      projectPath: '~/proyecto',
      language: 'Go',
      target: demoResources[0].name,
      buildCommand: 'go build',
      verify: true,
      verificationPath: '/salud'
    });
    let status = operation;
    for (let index = 0; index < 8 && status.state === 'running'; index += 1) {
      status = await client.getOperation(operation.id);
    }

    expect(status.state).toBe('completed');
    expect(status.currentStep).toBe(5);
    expect(status.progress).toBe(100);
    expect(status.events.some((event) => event.message.includes('demostración'))).toBe(true);
  });
});
