// SPDX-License-Identifier: GPL-3.0-only

import type {
  AzureResource,
  BuildReview,
  CostSummary,
  Environment,
  FileEntry,
  FileListRequest,
  LogEntry,
  MetricSeries,
  MetricsRequest,
  Operation,
  OperationRequest,
  PublicationRequest,
  QueryRequest,
  QueryResult,
  ResourceContext,
  ResourceInventory
} from './types';

const account = 'cuenta.demo@felmabit.example';
const tenant = 'Directorio de demostración';
const subscription = 'Suscripción de demostración';
const subscriptionId = '00000000-0000-0000-0000-00000000DEMO';

export const demoResources: AzureResource[] = [
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-amaalquilar/providers/Microsoft.Web/sites/amaalquilar-api`,
    name: 'amaalquilar-api',
    type: 'Microsoft.Web/sites',
    family: 'App Services',
    location: 'Este de EE. UU.',
    resourceGroup: 'rg-amaalquilar',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Producción',
    url: 'https://amaalquilar-api.azurewebsites.net',
    plan: 'Premium v3',
    runtime: 'Linux',
    tags: { proyecto: 'amaalquilar', propietario: 'equipo-api' }
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-amaalquilar/providers/Microsoft.Web/sites/amaalquilar-web`,
    name: 'amaalquilar-web',
    type: 'Microsoft.Web/sites',
    family: 'App Services',
    location: 'Oeste de Europa',
    resourceGroup: 'rg-amaalquilar',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Producción',
    url: 'https://amaalquilar-web.azurewebsites.net',
    plan: 'Standard S1',
    runtime: 'Linux',
    tags: { proyecto: 'amaalquilar' }
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-administracion/providers/Microsoft.Web/sites/adomin-api`,
    name: 'adomin-api',
    type: 'Microsoft.Web/sites',
    family: 'App Services',
    location: 'Oeste de Europa',
    resourceGroup: 'rg-administracion',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'stopped',
    environment: 'Desarrollo',
    url: 'https://adomin-api.azurewebsites.net',
    plan: 'Basic B1',
    runtime: 'Linux',
    tags: { proyecto: 'adomin' }
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-amaalquilar/providers/Microsoft.Web/sites/pagos-func`,
    name: 'pagos-func',
    type: 'Microsoft.Web/sites (functionapp)',
    family: 'Functions',
    location: 'Este de EE. UU.',
    resourceGroup: 'rg-amaalquilar',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Producción',
    tags: {}
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-amaalquilar/providers/Microsoft.App/containerApps/catalogo-api`,
    name: 'catalogo-api',
    type: 'Microsoft.App/containerApps',
    family: 'Container Apps',
    location: 'Este de EE. UU.',
    resourceGroup: 'rg-amaalquilar',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Pruebas',
    tags: {}
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-datos/providers/Microsoft.DBforPostgreSQL/flexibleServers/amaalquilar-db`,
    name: 'amaalquilar-db',
    type: 'Microsoft.DBforPostgreSQL/flexibleServers',
    family: 'Bases de datos',
    location: 'Oeste de Europa',
    resourceGroup: 'rg-datos',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Producción',
    tags: {}
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-amaalquilar/providers/Microsoft.Storage/storageAccounts/amaalquilerdata`,
    name: 'amaalquilerdata',
    type: 'Microsoft.Storage/storageAccounts',
    family: 'Almacenamiento',
    location: 'Este de EE. UU.',
    resourceGroup: 'rg-amaalquilar',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Producción',
    tags: {}
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-red/providers/Microsoft.Network/virtualNetworks/vnet-openaz`,
    name: 'vnet-openaz',
    type: 'Microsoft.Network/virtualNetworks',
    family: 'Redes',
    location: 'Oeste de Europa',
    resourceGroup: 'rg-red',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Producción',
    tags: {}
  },
  {
    id: `/subscriptions/${subscriptionId}/resourceGroups/rg-seguridad/providers/Microsoft.KeyVault/vaults/kv-openaz`,
    name: 'kv-openaz',
    type: 'Microsoft.KeyVault/vaults',
    family: 'Key Vault',
    location: 'Oeste de Europa',
    resourceGroup: 'rg-seguridad',
    subscription,
    subscriptionId,
    account,
    tenant,
    state: 'running',
    environment: 'Producción',
    tags: {}
  }
];

const cloneFiles = (entries: FileEntry[]): FileEntry[] => entries.map((entry) => ({ ...entry }));

export class DemoClient {
  readonly mode = 'demo' as const;
  private readonly operations = new Map<string, Operation>();

  async detectEnvironment(): Promise<Environment> {
    return {
      mode: 'demo',
      state: 'ready',
      account,
      tenant,
      subscription,
      subscriptionId,
      azVersion: 'demostración local',
      message: 'Modo de demostración exclusivo para pruebas. No se conectará ni modificará Azure.'
    } as unknown as Environment;
  }

  async login(_useDeviceCode: boolean): Promise<Environment> {
    return this.detectEnvironment();
  }

  async logout(_account: string): Promise<void> {
    return;
  }

  async runQuery(request: QueryRequest): Promise<QueryResult> {
    return {
      command: `az ${request.query} --subscription ${request.context.subscriptionId} --output json`,
      output: JSON.stringify({ modo: 'demostración', azureModificado: false }, null, 2)
    };
  }

  async listResources(): Promise<ResourceInventory> {
    return {
      resources: demoResources.map((resource) => ({ ...resource, tags: { ...resource.tags } })),
      warnings: []
    };
  }

  async reviewPublication(_request: PublicationRequest): Promise<BuildReview> {
    return {
      tecnologia: 'Prueba local', salida: '<salida privada verificada>', pasos: ['go build'],
      advertencias: [], huella: 'doble-local', requiereScript: false,
      limitacionSandbox: 'El doble no ejecuta código ni modifica Azure.'
    };
  }

  async listFiles(_request: FileListRequest): Promise<FileEntry[]> {
    return cloneFiles([
      { name: 'assets', path: '/site/wwwroot/assets', kind: 'folder', modified: '28 dic, 10:58' },
      { name: 'plantillas', path: '/site/wwwroot/plantillas', kind: 'folder', modified: '28 dic, 10:58' },
      { name: 'public', path: '/site/wwwroot/public', kind: 'folder', modified: '28 dic, 10:58' },
      { name: 'amaalquilar-api', path: '/site/wwwroot/amaalquilar-api', kind: 'file', size: 25_165_824, modified: '28 dic, 10:58', icon: 'binary' },
      { name: 'config.json', path: '/site/wwwroot/config.json', kind: 'file', size: 2048, modified: '28 dic, 10:58', icon: 'json' },
      { name: 'web.config', path: '/site/wwwroot/web.config', kind: 'file', size: 1024, modified: '28 dic, 10:58', icon: 'code' }
    ]);
  }

  async runOperation(request: OperationRequest): Promise<Operation> {
    const operation = this.createOperation(request.kind, request.context.resourceId.split('/').at(-1) ?? 'recurso');
    operation.events.push({
      time: this.time(),
      message: this.operationMessage(request.kind),
      level: 'success'
    });
    operation.state = 'completed';
    operation.progress = 100;
    this.operations.set(operation.id, operation);
    return structuredClone(operation);
  }

  async startPublication(request: PublicationRequest): Promise<Operation> {
    const operation = this.createOperation('publish', request.context.resourceId.split('/').at(-1) ?? 'destino');
    operation.state = 'running';
    operation.currentStep = 0;
    operation.message = 'Preparando publicación de demostración';
    operation.events = [{ time: this.time(), message: 'Publicación de demostración iniciada; Azure no se modificará.', level: 'info' }];
    this.operations.set(operation.id, operation);
    return structuredClone(operation);
  }

  async getOperation(id: string): Promise<Operation> {
    const operation = this.operations.get(id);
    if (!operation) throw new Error('La operación local de demostración ya no está disponible.');
    if (operation.kind === 'publish' && operation.state === 'running') {
      operation.currentStep = Math.min(operation.currentStep + 1, 5);
      operation.progress = [0, 20, 42, 75, 90, 100][operation.currentStep] ?? 100;
      const messages = [
        'Compilando proyecto…',
        'Creando paquete de publicación…',
        'Transferencia de demostración completada.',
        'Implementación simulada aplicada.',
        'Verificando /salud…',
        'Publicación de demostración completada.'
      ];
      operation.message = messages[operation.currentStep] ?? messages.at(-1)!;
      const level = operation.currentStep === 5 ? 'success' : 'info';
      operation.events.push({ time: this.time(), message: operation.message, level });
      if (operation.currentStep === 5) operation.state = 'completed';
    }
    return structuredClone(operation);
  }

  async listLogs(_context: ResourceContext): Promise<LogEntry[]> {
    return [
      { time: '10:58:02', level: 'info', message: 'Preparando paquete de publicación de amaalquilar-api' },
      { time: '10:58:05', level: 'info', message: 'Configuración cargada sin secretos expuestos' },
      { time: '10:58:21', level: 'info', message: 'GET /salud 200 OK' },
      { time: '10:58:22', level: 'info', message: 'Publicación local de demostración completada en 20 s' }
    ];
  }

  async getMetrics(request: MetricsRequest): Promise<MetricSeries> {
    const base = request.metric === 'cpu' ? 24 : request.metric === 'memory' ? 48 : 132;
    const values = [0, 3, -2, 8, -4, 4, 1, 6, -3, 7, -1, 5, 2, 9, -2, 3, 0, 4, -1, 2];
    return {
      unit: request.metric === 'cpu' || request.metric === 'memory' ? '%' : 'solicitudes',
      points: values.map((value, index) => ({
        label: `${10 + Math.floor((index * 3) / 5)}:${String((index * 12) % 60).padStart(2, '0')}`,
        value: Math.max(0, base + value)
      })),
      updatedAt: new Date().toISOString()
    };
  }

  async getCosts(_context: ResourceContext): Promise<CostSummary> {
    return {
      currency: 'EUR',
      current: 184.32,
      previous: 201.17,
      forecast: 179.4,
      updatedAt: new Date().toISOString(),
      groups: [
        { name: 'Proceso', amount: 92.5 },
        { name: 'Almacenamiento', amount: 31.28 },
        { name: 'Red', amount: 18.2 },
        { name: 'Base de datos', amount: 42.34 }
      ]
    };
  }

  private createOperation(kind: Operation['kind'], target: string): Operation {
    return {
      id: crypto.randomUUID(),
      kind,
      target,
      state: 'queued',
      currentStep: 0,
      message: 'Preparando operación',
      events: [],
      startedAt: new Date().toISOString()
    };
  }

  private operationMessage(kind: Operation['kind']): string {
    const messages: Record<Operation['kind'], string> = {
      start: 'Inicio simulado completado. Azure no se modificó.',
      stop: 'Detención simulada completada. Azure no se modificó.',
      restart: 'Reinicio simulado completado. Azure no se modificó.',
      refresh: 'Inventario local de demostración actualizado.',
      upload: 'Archivo de demostración transferido.',
      download: 'Descarga simulada completada.',
      delete: 'Elemento de demostración eliminado.',
      publish: 'Publicación simulada completada.',
      create: 'Recurso de demostración preparado; no se creó en Azure.'
    };
    return messages[kind];
  }

  private time(): string {
    return new Date().toLocaleTimeString('es-ES', { hour12: false });
  }
}
