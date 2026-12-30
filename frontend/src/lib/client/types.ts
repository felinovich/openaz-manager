// SPDX-License-Identifier: GPL-3.0-only

export type EnvironmentMode = 'wails';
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
  | 'Grupos de recursos'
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
  resourceType: string;
  resourceKind?: string;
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

export interface ResourceInventory {
  resources: AzureResource[];
  warnings: Array<{
    codigo: string;
    mensaje: string;
    detalle?: string;
    reintento: boolean;
  }>;
}

export interface FileEntry {
  name: string;
  kind: 'folder' | 'file';
  path: string;
  etag?: string;
  size?: number;
  modified: string;
  icon?: string;
}

export interface FileListRequest {
  context: ResourceContext;
  side: 'local' | 'remote';
  path: string;
}

export interface AppSetting {
  name: string;
  value: string;
  secret: boolean;
  slotSetting?: boolean;
}

export interface SettingsUpdate {
  context: ResourceContext;
  changes: Record<string, string>;
  deleted?: string[];
  slotSettings?: Record<string, boolean>;
  productionPhrase?: string;
}

export type OperationKind = 'start' | 'stop' | 'restart' | 'refresh' | 'upload' | 'download' | 'delete' | 'publish' | 'create';
export type OperationState = 'queued' | 'running' | 'completed' | 'failed' | 'cancel-requested' | 'unknown';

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
  bytes?: number;
  totalBytes?: number;
  sequence?: number;
  resource?: AzureResource;
  problem?: {
    codigo: string;
    mensaje: string;
    detalle?: string;
    reintento: boolean;
  };
}

export interface OperationRequest {
  kind: OperationKind;
  context: ResourceContext;
  payload?: Record<string, string | number | boolean>;
}

export interface PublicationRequest {
  context: ResourceContext;
  profile: string;
  profileId?: string;
  projectPath: string;
  language: string;
  target: string;
  buildCommand: string;
  verify: boolean;
  verificationPath: string;
  family?: 'appservice' | 'functions';
  slot?: string;
  expectedResponse?: string;
  productionPhrase?: string;
  buildFingerprint?: string;
  buildReviewed?: boolean;
}

export interface BuildReview {
  tecnologia: string;
  salida: string;
  pasos: string[];
  advertencias?: string[];
  huella: string;
  requiereScript: boolean;
  limitacionSandbox: string;
}

export interface PublicationProfile {
  id: string;
  nombre: string;
  proyecto: string;
  tecnologia: string;
  contexto: {
    cuentaId: string;
    tenantId: string;
    suscripcionId: string;
    grupo?: string;
    recursoId?: string;
    entorno?: string;
  };
  familia: string;
  slot?: string;
  entorno?: string;
  salida?: string;
  exclusiones?: string[];
  verificarSalud?: boolean;
  rutaSalud?: string;
  respuestaSaludEsperada?: string;
  actualizadoUtc: string;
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

export interface AzureAccount {
  id: string;
  nombre: string;
  tenantId: string;
  tenantNombre?: string;
  predeterminada: boolean;
  estado?: string;
}

export interface AzureSubscription {
  id: string;
  nombre: string;
  tenantId: string;
  cuentaId?: string;
  estado?: string;
  predeterminada: boolean;
  entorno?: string;
}

export interface AzureOptions {
  accounts: AzureAccount[];
  subscriptions: AzureSubscription[];
  selectedAccount?: string;
  selectedTenant?: string;
  selectedSubscriptionId?: string;
}

export interface Capability {
  accion: string;
  nombre: string;
  escritura: boolean;
  destructiva: boolean;
  confirmacion?: string;
  disponible: boolean;
  razon?: string;
}

export interface OpenAzClient {
  readonly mode: EnvironmentMode;
  detectEnvironment(): Promise<Environment>;
  login(useDeviceCode: boolean): Promise<Environment>;
  logout(account: string): Promise<void>;
  listAzureOptions(): Promise<AzureOptions>;
  selectSubscription(id: string): Promise<Environment>;
  runQuery(request: QueryRequest): Promise<QueryResult>;
  listResources(): Promise<ResourceInventory>;
  reviewPublication(request: PublicationRequest): Promise<BuildReview>;
  listFiles(request: FileListRequest): Promise<FileEntry[]>;
  runOperation(request: OperationRequest): Promise<Operation>;
  startPublication(request: PublicationRequest): Promise<Operation>;
  getOperation(id: string): Promise<Operation>;
  cancelOperation(id: string): Promise<Operation>;
  listOperations(): Promise<Operation[]>;
  listCapabilities(context: ResourceContext): Promise<Capability[]>;
  openExternalURL(url: string, context: ResourceContext): Promise<void>;
  listLogs(context: ResourceContext): Promise<LogEntry[]>;
  getMetrics(request: MetricsRequest): Promise<MetricSeries>;
  getCosts(context: ResourceContext): Promise<CostSummary>;
  listAppSettings(context: ResourceContext): Promise<AppSetting[]>;
  updateAppSettings(request: SettingsUpdate): Promise<AppSetting[]>;
  selectProjectDirectory(): Promise<string>;
  getPreference(key: string): Promise<string>;
  setPreference(key: string, value: string): Promise<void>;
  savePublicationProfile(profile: PublicationProfile): Promise<void>;
  listPublicationProfiles(identity: string): Promise<PublicationProfile[]>;
  deletePublicationProfile(id: string, identity: string): Promise<void>;
  listFavorites(context: ResourceContext): Promise<string[]>;
  listRecent(context: ResourceContext): Promise<string[]>;
  toggleFavorite(context: ResourceContext, active: boolean): Promise<void>;
  registerRecent(context: ResourceContext): Promise<void>;
}
