// SPDX-License-Identifier: GPL-3.0-only

import type { AzureResource } from '#lib/client/types';

export interface CapabilityRequest {
  generation: number;
  resourceId: string;
  resourceType: string;
  resourceKind: string;
}

export function capabilityRequest(
  resource: AzureResource,
  generation: number
): CapabilityRequest {
  return {
    generation,
    resourceId: resource.id,
    resourceType: resource.type,
    resourceKind: resource.runtime ?? ''
  };
}

export function capabilityResponseIsCurrent(
  request: CapabilityRequest,
  generation: number,
  resource: AzureResource | null
): boolean {
  return request.generation === generation &&
    resource !== null &&
    request.resourceId === resource.id &&
    request.resourceType === resource.type &&
    request.resourceKind === (resource.runtime ?? '');
}
