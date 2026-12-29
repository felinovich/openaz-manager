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
    DetectEnvironment(): Promise<import('$lib/client/types').Environment>;
    Login(useDeviceCode: boolean): Promise<import('$lib/client/types').Environment>;
    Logout(account: string): Promise<void>;
    RunQuery(request: import('$lib/client/types').QueryRequest): Promise<import('$lib/client/types').QueryResult>;
    ListResources(): Promise<import('$lib/client/types').AzureResource[]>;
    ListFiles(request: import('$lib/client/types').FileListRequest): Promise<import('$lib/client/types').FileEntry[]>;
    RunOperation(request: import('$lib/client/types').OperationRequest): Promise<import('$lib/client/types').Operation>;
    StartPublication(request: import('$lib/client/types').PublicationRequest): Promise<import('$lib/client/types').Operation>;
    GetOperation(id: string): Promise<import('$lib/client/types').Operation>;
    ListLogs(context: import('$lib/client/types').ResourceContext): Promise<import('$lib/client/types').LogEntry[]>;
    GetMetrics(request: import('$lib/client/types').MetricsRequest): Promise<import('$lib/client/types').MetricSeries>;
    GetCosts(context: import('$lib/client/types').ResourceContext): Promise<import('$lib/client/types').CostSummary>;
  }
}

export {};
