// SPDX-License-Identifier: GPL-3.0-only

import { derived, writable } from 'svelte/store';
import type {
  AzureResource,
  CostSummary,
  Environment,
  FileEntry,
  LogEntry,
  MetricSeries,
  Operation,
  PublicationProfile,
  ResourceContext,
  ResourceFamily
} from '#lib/client/types';

export type MainTab = 'Resumen' | 'Archivos' | 'Configuración' | 'Publicaciones' | 'Registros' | 'Métricas' | 'Costos';
export type PanelTab = 'Transferencias' | 'Salida' | 'Terminal' | 'Operaciones';
export type DialogName = 'search' | 'publish' | 'progress' | 'create' | 'preferences' | 'notifications' | 'error' | null;
export type Theme = 'system' | 'light' | 'dark';

export interface Transfer {
  id: string;
  name: string;
  size: number;
  direction: 'subida' | 'descarga';
  progress: number;
  state: 'preparando' | 'en curso' | 'completado' | 'error';
}

export interface ErrorDetail {
  code: string;
  message: string;
  detail: string;
  retry?: () => Promise<void>;
}

export interface AppState {
  ready: boolean;
  environment: Environment;
  resources: AzureResource[];
  selectedResourceId: string | null;
  mainTab: MainTab;
  panelTab: PanelTab;
  favorites: string[];
  recent: string[];
  expandedFamilies: ResourceFamily[];
  explorerOpen: boolean;
  panelOpen: boolean;
  dialog: DialogName;
  previousDialogFocus: HTMLElement | null;
  search: string;
  operations: Operation[];
  activeOperationId: string | null;
  publicationProfile: PublicationProfile | null;
  localFiles: FileEntry[];
  remoteFiles: FileEntry[];
  selectedLocal: string[];
  selectedRemote: string[];
  transfers: Transfer[];
  logs: LogEntry[];
  metrics: Record<'cpu' | 'memory' | 'requests' | 'errors', MetricSeries | null>;
  costs: CostSummary | null;
  theme: Theme;
  compactMode: boolean;
  notificationsEnabled: boolean;
  autoScroll: boolean;
  loading: boolean;
  message: string | null;
  error: ErrorDetail | null;
}

const initialEnvironment: Environment = {
  mode: 'wails',
  state: 'ready',
  message: 'Preparando el entorno…'
};

export const initialState: AppState = {
  ready: false,
  environment: initialEnvironment,
  resources: [],
  selectedResourceId: null,
  mainTab: 'Resumen',
  panelTab: 'Salida',
  favorites: [],
  recent: [],
  expandedFamilies: ['App Services', 'Bases de datos'],
  explorerOpen: true,
  panelOpen: true,
  dialog: null,
  previousDialogFocus: null,
  search: '',
  operations: [],
  activeOperationId: null,
  publicationProfile: null,
  localFiles: [],
  remoteFiles: [],
  selectedLocal: [],
  selectedRemote: [],
  transfers: [],
  logs: [],
  metrics: { cpu: null, memory: null, requests: null, errors: null },
  costs: null,
  theme: 'system',
  compactMode: false,
  notificationsEnabled: true,
  autoScroll: true,
  loading: true,
  message: null,
  error: null
};

export type AppAction =
  | { type: 'environment-loaded'; environment: Environment; resources: AzureResource[] }
  | { type: 'select-resource'; id: string }
  | { type: 'select-tab'; tab: MainTab }
  | { type: 'select-panel'; tab: PanelTab }
  | { type: 'toggle-favorite'; id: string }
  | { type: 'set-favorites'; ids: string[] }
  | { type: 'set-recent'; ids: string[] }
  | { type: 'toggle-family'; family: ResourceFamily }
  | { type: 'toggle-explorer' }
  | { type: 'toggle-panel' }
  | { type: 'open-dialog'; dialog: Exclude<DialogName, null>; focus?: HTMLElement | null }
  | { type: 'close-dialog' }
  | { type: 'set-search'; value: string }
  | { type: 'set-files'; side: 'local' | 'remote'; files: FileEntry[] }
  | { type: 'select-files'; side: 'local' | 'remote'; names: string[] }
  | { type: 'set-loading'; loading: boolean }
  | { type: 'set-message'; message: string | null }
  | { type: 'add-operation'; operation: Operation }
  | { type: 'replace-operation'; operation: Operation }
  | { type: 'set-active-operation'; id: string }
  | { type: 'set-publication-profile'; profile: PublicationProfile | null }
  | { type: 'set-logs'; logs: LogEntry[] }
  | { type: 'set-metric'; metric: 'cpu' | 'memory' | 'requests' | 'errors'; series: MetricSeries }
  | { type: 'set-costs'; costs: CostSummary }
  | { type: 'add-transfer'; transfer: Transfer }
  | { type: 'set-transfer'; id: string; progress: number; state: Transfer['state'] }
  | { type: 'set-theme'; theme: Theme }
  | { type: 'set-compact'; compact: boolean }
  | { type: 'set-notifications'; enabled: boolean }
  | { type: 'set-autoscroll'; enabled: boolean }
  | { type: 'set-error'; error: ErrorDetail | null };

export function reduceApp(state: AppState, action: AppAction): AppState {
  switch (action.type) {
    case 'environment-loaded':
      return {
        ...state,
        ready: true,
        loading: false,
        environment: action.environment,
        resources: action.resources,
        selectedResourceId: action.resources.some((item) => item.id === state.selectedResourceId)
          ? state.selectedResourceId
          : action.resources[0]?.id ?? null,
        recent: action.resources[0] ? [action.resources[0].id] : []
      };
    case 'select-resource': {
      if (!state.resources.some((item) => item.id === action.id)) return state;
      return {
        ...state,
        selectedResourceId: action.id,
        recent: [action.id, ...state.recent.filter((id) => id !== action.id)].slice(0, 5)
      };
    }
    case 'select-tab':
      return { ...state, mainTab: action.tab };
    case 'select-panel':
      return { ...state, panelTab: action.tab, panelOpen: true };
    case 'toggle-favorite':
      return {
        ...state,
        favorites: state.favorites.includes(action.id)
          ? state.favorites.filter((id) => id !== action.id)
          : [...state.favorites, action.id]
      };
    case 'set-favorites':
      return { ...state, favorites: action.ids.filter((id) => state.resources.some((item) => item.id === id)) };
    case 'set-recent':
      return { ...state, recent: action.ids.filter((id) => state.resources.some((item) => item.id === id)) };
    case 'toggle-family':
      return {
        ...state,
        expandedFamilies: state.expandedFamilies.includes(action.family)
          ? state.expandedFamilies.filter((family) => family !== action.family)
          : [...state.expandedFamilies, action.family]
      };
    case 'toggle-explorer':
      return { ...state, explorerOpen: !state.explorerOpen };
    case 'toggle-panel':
      return { ...state, panelOpen: !state.panelOpen };
    case 'open-dialog':
      return { ...state, dialog: action.dialog, previousDialogFocus: action.focus ?? state.previousDialogFocus };
    case 'close-dialog':
      return { ...state, dialog: null, error: state.dialog === 'error' ? null : state.error };
    case 'set-search':
      return { ...state, search: action.value };
    case 'set-files':
      return action.side === 'local'
        ? { ...state, localFiles: action.files }
        : { ...state, remoteFiles: action.files };
    case 'select-files':
      return action.side === 'local'
        ? { ...state, selectedLocal: action.names }
        : { ...state, selectedRemote: action.names };
    case 'set-loading':
      return { ...state, loading: action.loading };
    case 'set-message':
      return { ...state, message: action.message };
    case 'add-operation':
      return {
        ...state,
        operations: [action.operation, ...state.operations.filter((item) => item.id !== action.operation.id)],
        activeOperationId: action.operation.id
      };
    case 'replace-operation':
      return {
        ...state,
        operations: state.operations.map((item) => (item.id === action.operation.id ? action.operation : item))
      };
    case 'set-active-operation':
      return { ...state, activeOperationId: action.id };
    case 'set-publication-profile':
      return { ...state, publicationProfile: action.profile };
    case 'set-logs':
      return { ...state, logs: action.logs };
    case 'set-metric':
      return { ...state, metrics: { ...state.metrics, [action.metric]: action.series } };
    case 'set-costs':
      return { ...state, costs: action.costs };
    case 'add-transfer':
      return { ...state, transfers: [action.transfer, ...state.transfers] };
    case 'set-transfer':
      return {
        ...state,
        transfers: state.transfers.map((transfer) =>
          transfer.id === action.id
            ? { ...transfer, progress: action.progress, state: action.state }
            : transfer
        )
      };
    case 'set-theme':
      return { ...state, theme: action.theme };
    case 'set-compact':
      return { ...state, compactMode: action.compact };
    case 'set-notifications':
      return { ...state, notificationsEnabled: action.enabled };
    case 'set-autoscroll':
      return { ...state, autoScroll: action.enabled };
    case 'set-error':
      return { ...state, error: action.error, dialog: action.error ? 'error' : state.dialog };
  }
}

const stateStore = writable<AppState>(structuredClone(initialState));

export function dispatch(action: AppAction): void {
  stateStore.update((state) => reduceApp(state, action));
}

export const appState = { subscribe: stateStore.subscribe };
export const selectedResource = derived(appState, ($state) =>
  $state.resources.find((resource) => resource.id === $state.selectedResourceId) ?? null
);
export const activeOperation = derived(appState, ($state) =>
  $state.operations.find((operation) => operation.id === $state.activeOperationId) ?? null
);

export function resourceContext(resource: AzureResource): ResourceContext {
  return {
    account: resource.account,
    tenant: resource.tenant,
    subscription: resource.subscription,
    subscriptionId: resource.subscriptionId,
    resourceGroup: resource.resourceGroup,
    resourceId: resource.id,
    environment: resource.environment
  };
}
