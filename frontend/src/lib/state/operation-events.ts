// SPDX-License-Identifier: GPL-3.0-only

import type { Environment, Operation, OperationKind, OperationState } from '#lib/client/types';

interface JobProblem {
  codigo: string;
  mensaje: string;
  detalle?: string;
  reintento: boolean;
}

interface JobSnapshot {
  id: string;
  tipo: string;
  contexto: {
    cuentaId: string;
    tenantId: string;
    suscripcionId: string;
    grupo?: string;
    recursoId?: string;
    resourceType?: string;
    resourceKind?: string;
    entorno?: string;
  };
  estado: string;
  hito?: string;
  porcentaje?: number;
  bytes?: number;
  totalBytes?: number;
  advertencias?: JobProblem[];
  mensaje?: string;
  problema?: JobProblem;
  creadoUtc: string;
  actualizadoUtc: string;
  secuencia: number;
}

export interface JobUpdateEvent {
  tipo: 'jobs:update';
  trabajo: JobSnapshot;
  fechaUtc: string;
}

const operationKinds: OperationKind[] = [
  'start', 'stop', 'restart', 'refresh', 'upload', 'download', 'delete', 'publish', 'create'
];

export function operationFromJobUpdate(value: unknown): Operation | null {
  const event = value as Partial<JobUpdateEvent> | null;
  const trabajo = event?.trabajo;
  if (
    event?.tipo !== 'jobs:update' ||
    typeof trabajo?.id !== 'string' ||
    !operationKinds.includes(trabajo.tipo as OperationKind) ||
    typeof trabajo.creadoUtc !== 'string' ||
    typeof trabajo.actualizadoUtc !== 'string'
  ) {
    return null;
  }

  const states: Record<string, OperationState> = {
    pendiente: 'queued',
    ejecutando: 'running',
    completado: 'completed',
    fallido: 'failed',
    cancelacion_pedida: 'cancel-requested',
    incierto: 'unknown',
    cancelado: 'unknown'
  };
  const steps: Record<string, number> = {
    inicio: 1,
    compilacion: 1,
    empaquetado: 2,
    transferencia: 3,
    ejecucion: 4,
    implementacion: 4,
    verificacion: 5,
    final: 5
  };
  const state = states[trabajo.estado] ?? 'queued';
  const message = trabajo.mensaje ?? '';
  const problem = trabajo.problema ?? trabajo.advertencias?.at(-1);
  const level = state === 'completed' ? 'success' : state === 'failed' || state === 'unknown' ? 'error' : 'info';
  const eventTime = operationTime(event.fechaUtc, trabajo.actualizadoUtc);

  return {
    id: trabajo.id,
    kind: trabajo.tipo as OperationKind,
    target: trabajo.contexto?.recursoId ?? '',
    state,
    progress: trabajo.porcentaje,
    currentStep: steps[trabajo.hito ?? ''] ?? 0,
    message,
    events: message ? [{ time: eventTime, message, level }] : [],
    startedAt: trabajo.creadoUtc,
    bytes: trabajo.bytes,
    totalBytes: trabajo.totalBytes,
    problem,
    sequence: trabajo.secuencia
  };
}

export function operationEventIsForEnvironment(
  value: unknown,
  environment: Environment
): boolean {
  const event = value as Partial<JobUpdateEvent> | null;
  const context = event?.trabajo?.contexto;
  if (!context) return false;
  return (!context.suscripcionId || context.suscripcionId === environment.subscriptionId) &&
    (!context.tenantId || context.tenantId === environment.tenant) &&
    (!context.cuentaId || context.cuentaId === environment.account);
}

function operationTime(primary: string | undefined, fallback: string): string {
  const timestamp = primary || fallback;
  if (timestamp.length >= 19 && timestamp[10] === 'T') {
    return timestamp.slice(11, 19);
  }
  const parsed = new Date(timestamp);
  return Number.isNaN(parsed.getTime()) ? timestamp : parsed.toISOString().slice(11, 19);
}
