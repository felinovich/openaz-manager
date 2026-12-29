// SPDX-License-Identifier: GPL-3.0-only

import type {
  BuildReview,
  AppSetting,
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
  PublicationProfile,
  QueryRequest,
  QueryResult,
  ResourceContext,
  ResourceInventory,
  SettingsUpdate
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

  listAzureOptions() {
    return this.app().ListAzureOptions();
  }

  selectSubscription(id: string): Promise<Environment> {
    return this.app().SelectSubscription(id);
  }

  runQuery(request: QueryRequest): Promise<QueryResult> {
    return this.app().RunQuery(request);
  }

  listResources(): Promise<ResourceInventory> {
    return this.app().ListResources();
  }

  reviewPublication(request: PublicationRequest): Promise<BuildReview> {
    return this.app().ReviewPublication(request);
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

  cancelOperation(id: string): Promise<Operation> {
    return this.app().CancelOperation(id);
  }

  listOperations(): Promise<Operation[]> {
    return this.app().ListOperations();
  }

  listCapabilities(context: ResourceContext) {
    return this.app().ListCapabilities(context);
  }

  openExternalURL(url: string, context: ResourceContext): Promise<void> {
    return this.app().OpenExternalURL(url, context);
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

  listAppSettings(context: ResourceContext): Promise<AppSetting[]> {
    return this.app().ListAppSettings(context);
  }

  updateAppSettings(request: SettingsUpdate): Promise<AppSetting[]> {
    return this.app().UpdateAppSettings(request);
  }

  selectProjectDirectory(): Promise<string> {
    return this.app().SelectProjectDirectory();
  }

  getPreference(key: string): Promise<string> {
    return this.app().GetPreference(key);
  }

  setPreference(key: string, value: string): Promise<void> {
    return this.app().SetPreference(key, value);
  }

  savePublicationProfile(profile: PublicationProfile): Promise<void> {
    return this.app().SavePublicationProfile(profile);
  }

  listPublicationProfiles(identity: string): Promise<PublicationProfile[]> {
    return this.app().ListPublicationProfiles(identity);
  }

  deletePublicationProfile(id: string, identity: string): Promise<void> {
    return this.app().DeletePublicationProfile(id, identity);
  }

  listFavorites(context: ResourceContext): Promise<string[]> {
    return this.app().ListFavorites(context);
  }

  listRecent(context: ResourceContext): Promise<string[]> {
    return this.app().ListRecent(context);
  }

  toggleFavorite(context: ResourceContext, active: boolean): Promise<void> {
    return this.app().ToggleFavorite(context, active);
  }

  registerRecent(context: ResourceContext): Promise<void> {
    return this.app().RegisterRecent(context);
  }
}
