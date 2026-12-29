// SPDX-License-Identifier: GPL-3.0-only

declare global {
  interface Window {
    go?: {
      main?: {
        App?: WailsOpenAzBindings;
      };
    };
  }

  interface WailsOpenAzBindings {
    DetectEnvironment(): Promise<import('#lib/client/types').Environment>;
    Login(useDeviceCode: boolean): Promise<import('#lib/client/types').Environment>;
    Logout(account: string): Promise<void>;
    ListAzureOptions(): Promise<import('#lib/client/types').AzureOptions>;
    SelectSubscription(id: string): Promise<import('#lib/client/types').Environment>;
    RunQuery(request: import('#lib/client/types').QueryRequest): Promise<import('#lib/client/types').QueryResult>;
    ListResources(): Promise<import('#lib/client/types').ResourceInventory>;
    ListFiles(request: import('#lib/client/types').FileListRequest): Promise<import('#lib/client/types').FileEntry[]>;
    RunOperation(request: import('#lib/client/types').OperationRequest): Promise<import('#lib/client/types').Operation>;
    ReviewPublication(request: import('#lib/client/types').PublicationRequest): Promise<import('#lib/client/types').BuildReview>;
    StartPublication(request: import('#lib/client/types').PublicationRequest): Promise<import('#lib/client/types').Operation>;
    GetOperation(id: string): Promise<import('#lib/client/types').Operation>;
    CancelOperation(id: string): Promise<import('#lib/client/types').Operation>;
    ListOperations(): Promise<import('#lib/client/types').Operation[]>;
    ListCapabilities(context: import('#lib/client/types').ResourceContext): Promise<import('#lib/client/types').Capability[]>;
    OpenExternalURL(url: string, context: import('#lib/client/types').ResourceContext): Promise<void>;
    ListLogs(context: import('#lib/client/types').ResourceContext): Promise<import('#lib/client/types').LogEntry[]>;
    GetMetrics(request: import('#lib/client/types').MetricsRequest): Promise<import('#lib/client/types').MetricSeries>;
    GetCosts(context: import('#lib/client/types').ResourceContext): Promise<import('#lib/client/types').CostSummary>;
    ListAppSettings(context: import('#lib/client/types').ResourceContext): Promise<import('#lib/client/types').AppSetting[]>;
    UpdateAppSettings(request: import('#lib/client/types').SettingsUpdate): Promise<import('#lib/client/types').AppSetting[]>;
    SelectProjectDirectory(): Promise<string>;
    GetPreference(key: string): Promise<string>;
    SetPreference(key: string, value: string): Promise<void>;
    SavePublicationProfile(profile: import('#lib/client/types').PublicationProfile): Promise<void>;
    ListPublicationProfiles(identity: string): Promise<import('#lib/client/types').PublicationProfile[]>;
    DeletePublicationProfile(id: string, identity: string): Promise<void>;
    ListFavorites(context: import('#lib/client/types').ResourceContext): Promise<string[]>;
    ListRecent(context: import('#lib/client/types').ResourceContext): Promise<string[]>;
    ToggleFavorite(context: import('#lib/client/types').ResourceContext, active: boolean): Promise<void>;
    RegisterRecent(context: import('#lib/client/types').ResourceContext): Promise<void>;
  }
}

export {};
