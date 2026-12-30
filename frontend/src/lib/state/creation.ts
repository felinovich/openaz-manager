// SPDX-License-Identifier: GPL-3.0-only

import type { ResourceFamily } from '#lib/client/types';

export interface CreationResourceIdentity {
  type: string;
  resourceKind?: string;
  resourceId: string;
}

const resourceTypes: Partial<Record<ResourceFamily, string>> = {
  'Grupos de recursos': 'Microsoft.Resources/resourceGroups',
  'App Services': 'Microsoft.Web/sites',
  Functions: 'Microsoft.Web/sites',
  'Container Apps': 'Microsoft.App/containerApps',
  'Máquinas virtuales': 'Microsoft.Compute/virtualMachines',
  'Bases de datos': 'Microsoft.DBforPostgreSQL/flexibleServers',
  Almacenamiento: 'Microsoft.Storage/storageAccounts',
  Redes: 'Microsoft.Network/virtualNetworks',
  'Key Vault': 'Microsoft.KeyVault/vaults'
};

export function creationResourceIdentity(
  family: ResourceFamily,
  subscriptionId: string,
  resourceGroup: string,
  name: string,
  databaseEngine: 'postgresql' | 'mysql' = 'postgresql'
): CreationResourceIdentity | null {
  let type = resourceTypes[family];
  if (family === 'Bases de datos' && databaseEngine === 'mysql') {
    type = 'Microsoft.DBforMySQL/flexibleServers';
  }
  if (!type) return null;
  if (family === 'Grupos de recursos') {
    return {
      type,
      resourceId: `/subscriptions/${subscriptionId}/resourceGroups/${name}`
    };
  }
  return {
    type,
    resourceKind: family === 'Functions' ? 'functionapp' : undefined,
    resourceId: `/subscriptions/${subscriptionId}/resourceGroups/${resourceGroup}/providers/${type}/${name}`
  };
}
