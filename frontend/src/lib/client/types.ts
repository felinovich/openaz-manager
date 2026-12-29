// SPDX-License-Identifier: GPL-3.0-only

export type EnvironmentMode = 'demo' | 'wails';
export type EnvironmentState = 'ready' | 'az-missing' | 'signed-out' | 'connected' | 'degraded';

export interface Environment {
  mode: EnvironmentMode;
  state: EnvironmentState;
  account?: string;
  subscription?: string;
  subscriptionId?: string;
  tenant?: string;
  azVersion?: string;
  message: string;
}

export type ResourceFamily =
  | 'App Services'
  | 'Functions'
  | 'Container Apps'
  | 'Máquinas virtuales'
  | 'Bases de datos'
  | 'Almacenamiento'
  | 'Redes'
  | 'Key Vault'
  | 'Otros';

export interface ResourceContext {
  account: string;
  tenant: string;
  subscription: string;
  subscriptionId: string;
  resourceGroup: string;
  resourceId: string;
  environment: 'Producción' | 'Desarrollo' | 'Pruebas' | 'Sin especificar';
}

export interface AzureResource {
  id: string;
  name: string;
  type: string;
  family: ResourceFamily;
  location: string;
  resourceGroup: string;
  subscription: string;
  subscriptionId: string;
  account: string;
  tenant: string;
  state: 'running' | 'stopped' | 'degraded' | 'unknown';
  environment: ResourceContext['environment'];
  url?: string;
  plan?: string;
  runtime?: string;
  tags: Record<string, string>;
}

export interface FileEntry {
  name: string;
  kind: 'folder' | 'file';
  size?: number;
  modified: string;
  icon?: string;
}

export interface FileListRequest {
  context: ResourceContext;
  side: 'local' | 'remote';
  path: string;
}

export type OperationKind = 'start' | 'stop' | 'restart' | 'refresh' | 'upload' | 'download' | 'delete' | 'publish' | 'create';
export type OperationState = 'queued' | 'running' | 'completed' | 'failed' | 'cancel-requested';

export interface OperationEvent {
  time: string;
  message: string;
  level: 'info' | 'success' | 'warning' | 'error';
}

export interface Operation {
  id: string;
  kind: OperationKind;
  target: string;
  state: OperationState;
  progress?: number;
  currentStep: number;
  message: string;
  events: OperationEvent[];
  startedAt: string;
}

export interface OperationRequest {
  kind: OperationKind;
  context: ResourceContext;
  payload?: Record<string, string | number | boolean>;
}

export interface PublicationRequest {
  context: ResourceContext;
  profile: string;
  projectPath: string;
  language: string;
  target: string;
  buildCommand: string;
  verify: boolean;
  verificationPath: string;
}

export interface LogEntry {
  time: string;
  level: 'info' | 'warning' | 'error';
  message: string;
}

export interface MetricPoint {
  label: string;
  value: number;
}

export interface MetricsRequest {
  context: ResourceContext;
  metric: 'cpu' | 'memory' | 'requests' | 'errors';
  range: string;
}

export interface MetricSeries {
  unit: string;
  points: MetricPoint[];
  updatedAt: string;
}

export interface CostSummary {
  currency: string;
  current: number | null;
  previous: number | null;
  forecast: number | null;
  updatedAt: string;
  permissionDenied?: boolean;
  groups: Array<{ name: string; amount: number }>;
}

export interface QueryRequest {
  context: ResourceContext;
  query: 'account-show' | 'resource-show' | 'webapp-show';
}

export interface QueryResult {
  command: string;
  output: string;
}

export interface OpenAzClient {
  readonly mode: EnvironmentMode;
  detectEnvironment(): Promise<Environment>;
  login(useDeviceCode: boolean): Promise<Environment>;
  logout(account: string): Promise<void>;
  runQuery(request: QueryRequest): Promise<QueryResult>;
  listResources(): Promise<AzureResource[]>;
  listFiles(request: FileListRequest): Promise<FileEntry[]>;
  runOperation(request: OperationRequest): Promise<Operation>;
  startPublication(request: PublicationRequest): Promise<Operation>;
  getOperation(id: string): Promise<Operation>;
  listLogs(context: ResourceContext): Promise<LogEntry[]>;
  getMetrics(request: MetricsRequest): Promise<MetricSeries>;
  getCosts(context: ResourceContext): Promise<CostSummary>;
}
