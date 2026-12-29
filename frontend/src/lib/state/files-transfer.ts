// SPDX-License-Identifier: GPL-3.0-only

import type { AzureResource, FileEntry, ResourceContext } from '#lib/client/types';
import { resourceContext } from './app';

export interface FrozenTransfer {
  resourceId: string;
  context: ResourceContext;
  entry: FileEntry;
  versionBase: string;
  localPath: string;
  remotePath: string;
}

export function freezeTransfer(
  resource: AzureResource,
  entry: FileEntry,
  localPath: string,
  remotePath: string,
  remoteEntries: FileEntry[],
  direction: 'subida' | 'descarga'
): FrozenTransfer {
  const frozenEntry = { ...entry };
  const remoteEntry = remoteEntries.find((candidate) =>
    candidate.name === frozenEntry.name ||
    candidate.path.replace(/\/+$/, '') === `${remotePath}/${frozenEntry.name}`
      .replaceAll('//', '/')
      .replace(/\/+$/, '')
  );
  return {
    resourceId: resource.id,
    context: resourceContext(resource),
    entry: frozenEntry,
    versionBase: direction === 'subida' ? remoteEntry?.etag ?? '' : frozenEntry.etag ?? '',
    localPath,
    remotePath
  };
}

export function transferSelectionIsCurrent(
  transfer: FrozenTransfer,
  selectedResourceId: string | null
): boolean {
  return transfer.resourceId === selectedResourceId;
}
