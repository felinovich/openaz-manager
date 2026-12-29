// SPDX-License-Identifier: GPL-3.0-only

import { describe, expect, it } from 'vitest';
import { demoResources } from '../client/demo.test-fixture';
import { freezeTransfer, transferSelectionIsCurrent } from './files-transfer';

describe('transferencias de archivos', () => {
  it('inmoviliza contexto, rutas, entrada y ETag', () => {
    const resource = demoResources[0];
    const entry = { name: 'config.json', kind: 'file' as const, path: 'config.json', modified: 'ahora' };
    const remote = [{ ...entry, path: '/site/wwwroot/config.json', etag: 'etag-a' }];
    const transfer = freezeTransfer(resource, entry, '/local', '/site/wwwroot', remote, 'subida');
    entry.name = 'otro.json';
    remote[0].etag = 'etag-b';

    expect(transfer.context.resourceId).toBe(resource.id);
    expect(transfer.entry.name).toBe('config.json');
    expect(transfer.versionBase).toBe('etag-a');
    expect(transfer.localPath).toBe('/local');
    expect(transfer.remotePath).toBe('/site/wwwroot');
  });

  it('cancela una transferencia cuando cambió el recurso seleccionado', () => {
    const resource = demoResources[0];
    const transfer = freezeTransfer(
      resource,
      { name: 'archivo', kind: 'file', path: '/site/wwwroot/archivo', modified: 'ahora' },
      '',
      '/site/wwwroot',
      [],
      'descarga'
    );

    expect(transferSelectionIsCurrent(transfer, resource.id)).toBe(true);
    expect(transferSelectionIsCurrent(transfer, demoResources[1].id)).toBe(false);
  });
});
