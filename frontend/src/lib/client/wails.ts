// SPDX-License-Identifier: GPL-3.0-only

import type {
  AzureResource,
  CostSummary,
  Environment,
  FileEntry,
  FileListRequest,
  LogEntry,
  MetricSeries,
  MetricsRequest,
  OpenAzClient,
  Operation,
  OperationRequest,
  PublicationRequest,
  QueryRequest,
  QueryResult,
  ResourceContext
} from './types';

type Binding = NonNullable<NonNullable<Window['go']>['main']>['App'];

export class WailsClient implements OpenAzClient {
  readonly mode = 'wails' as const;

  constructor(private readonly binding: Binding) {}

  private app(): NonNullable<Binding> {
    if (!this.binding) throw new Error('Los bindings de Wails todavía no están disponibles.');
    return this.binding;
  }

  detectEnvironment(): Promise<Environment> {
    return this.app().DetectEnvironment();
  }

  login(useDeviceCode: boolean): Promise<Environment> {
    return this.app().Login(useDeviceCode);
  }

  logout(account: string): Promise<void> {
    return this.app().Logout(account);
  }

  runQuery(request: QueryRequest): Promise<QueryResult> {
    return this.app().RunQuery(request);
  }

  listResources(): Promise<AzureResource[]> {
    return this.app().ListResources();
  }

  listFiles(request: FileListRequest): Promise<FileEntry[]> {
    return this.app().ListFiles(request);
  }

  runOperation(request: OperationRequest): Promise<Operation> {
    return this.app().RunOperation(request);
  }

  startPublication(request: PublicationRequest): Promise<Operation> {
    return this.app().StartPublication(request);
  }

  getOperation(id: string): Promise<Operation> {
    return this.app().GetOperation(id);
  }

  listLogs(context: ResourceContext): Promise<LogEntry[]> {
    return this.app().ListLogs(context);
  }

  getMetrics(request: MetricsRequest): Promise<MetricSeries> {
    return this.app().GetMetrics(request);
  }

  getCosts(context: ResourceContext): Promise<CostSummary> {
    return this.app().GetCosts(context);
  }
}
