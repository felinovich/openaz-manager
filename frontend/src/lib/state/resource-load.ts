// SPDX-License-Identifier: GPL-3.0-only

import type { AzureResource, ResourceContext } from '#lib/client/types';

export interface ResourceLoadRequest {
  generation: number;
  resourceId: string;
  context: ResourceContext;
}

export function captureResourceLoad(
  resource: AzureResource,
  generation: number
): ResourceLoadRequest {
  return {
    generation,
    resourceId: resource.id,
    context: {
      account: resource.account,
      tenant: resource.tenant,
      subscription: resource.subscription,
      subscriptionId: resource.subscriptionId,
      resourceGroup: resource.resourceGroup,
      resourceId: resource.id,
      resourceType: resource.type,
      resourceKind: resource.runtime,
      environment: resource.environment
    }
  };
}

export function resourceLoadResponseIsCurrent(
  request: ResourceLoadRequest,
  generation: number,
  resource: AzureResource | null
): boolean {
  if (request.generation !== generation || resource === null || request.resourceId !== resource.id) {
    return false;
  }
  const current = captureResourceLoad(resource, request.generation).context;
  return request.context.account === current.account &&
    request.context.tenant === current.tenant &&
    request.context.subscription === current.subscription &&
    request.context.subscriptionId === current.subscriptionId &&
    request.context.resourceGroup === current.resourceGroup &&
    request.context.resourceType === current.resourceType &&
    request.context.resourceKind === current.resourceKind &&
    request.context.environment === current.environment;
}
