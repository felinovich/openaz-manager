<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import { onMount } from 'svelte';
  import TopBar from '#lib/components/TopBar.svelte';
  import Explorer from '#lib/components/Explorer.svelte';
  import ResourceHeader from '#lib/components/ResourceHeader.svelte';
  import BottomPanel from '#lib/components/BottomPanel.svelte';
  import Summary from '#lib/views/Summary.svelte';
  import Files from '#lib/views/Files.svelte';
  import Configuration from '#lib/views/Configuration.svelte';
  import Publications from '#lib/views/Publications.svelte';
  import Observability from '#lib/views/Observability.svelte';
  import SearchDialog from '#lib/components/SearchDialog.svelte';
  import PreferencesDialog from '#lib/components/PreferencesDialog.svelte';
  import CreateDialog from '#lib/components/CreateDialog.svelte';
  import PublishWizard from '#lib/components/PublishWizard.svelte';
  import ProgressDialog from '#lib/components/ProgressDialog.svelte';
  import Modal from '#lib/components/Modal.svelte';
  import EmptyState from '#lib/components/EmptyState.svelte';
  import Icon from '#lib/components/Icon.svelte';
  import { EventsOn } from '../lib/wailsjs/runtime/runtime';
  import { createClient } from '#lib/client';
  import type { AzureResource, OpenAzClient } from '#lib/client/types';
  import { appState, dispatch, selectedResource, resourceDataScope } from '#lib/state/app';
  import { captureResourceLoad, resourceLoadResponseIsCurrent } from '../lib/state/resource-load';
  import { operationEventIsForEnvironment, operationFromJobUpdate } from '../lib/state/operation-events';

  const client: OpenAzClient = createClient();
  let initialized = false;
  let resourceDataGeneration = 0;
  let resourceReferencesGeneration = 0;

  async function initialize(): Promise<void> {
    dispatch({ type: 'set-loading', loading: true });
    try {
      const environment = await client.detectEnvironment();
      const inventory = environment.state === 'az-missing' || environment.state === 'signed-out'
        ? { resources: [], warnings: [] }
        : await client.listResources();
      const resources = inventory.resources;
      dispatch({ type: 'environment-loaded', environment, resources });
      if (environment.state === 'connected' || environment.state === 'degraded') {
        try {
          const operaciones = await client.listOperations();
          dispatch({ type: 'set-operations', operations: operaciones });
        } catch (error) {
          dispatch({
            type: 'set-message',
            message: `No se pudo cargar el historial local: ${error instanceof Error ? error.message : String(error)}`
          });
        }
      }
      if (inventory.warnings.length > 0) {
        dispatch({
          type: 'set-message',
          message: `Inventario parcial: ${inventory.warnings.map((warning) => warning.mensaje).join(' ')}`
        });
      }
      if ($selectedResource) {
        await loadResourceData($selectedResource.id);
        await loadReferences($selectedResource);
      }
      initialized = true;
    } catch (error) {
      dispatch({ type: 'environment-loaded', environment: {
        mode: client.mode,
        state: 'degraded',
        message: 'OpenAz Manager está conectado a Wails, pero no pudo consultar Azure.'
      }, resources: [] });
      showError('ENTORNO_NO_DISPONIBLE', 'No se pudo preparar el entorno.', error, initialize);
    }
  }

  async function login(useDeviceCode = false): Promise<void> {
    dispatch({ type: 'set-loading', loading: true });
    try {
      const environment = await client.login(useDeviceCode);
      dispatch({ type: 'environment-loaded', environment, resources: [] });
      await initialize();
    } catch (error) {
      showError('INICIO_SESION_FALLIDO', 'No se pudo iniciar sesión en Azure CLI.', error);
    } finally {
      dispatch({ type: 'set-loading', loading: false });
    }
  }

  async function loadResourceData(resourceId: string): Promise<void> {
    const resource = $appState.resources.find((item) => item.id === resourceId);
    if (!resource) return;
    const request = captureResourceLoad(resource, ++resourceDataGeneration);
    const isCurrent = () =>
      resourceLoadResponseIsCurrent(request, resourceDataGeneration, $selectedResource);
    try {
      await client.registerRecent(request.context);
    } catch {
      // El recurso se puede usar aunque el historial local no se pueda guardar.
    }
    if (!isCurrent()) return;
    let rejected = false;
    async function commit<T>(promise: Promise<T>, apply: (value: T) => void): Promise<void> {
      try {
        const value = await promise;
        if (!isCurrent()) return;
        apply(value);
      } catch {
        if (isCurrent()) rejected = true;
      }
    }
    const webFamily = resourceDataScope(resource.family).appService;
    const pending: Promise<void>[] = [];
    if (webFamily) {
      pending.push(
        commit(client.listFiles({
          context: request.context, side: 'remote', path: '/site/wwwroot'
        }), (files) => dispatch({ type: 'set-files', side: 'remote', files })),
        commit(client.listLogs(request.context), (logs) => dispatch({ type: 'set-logs', logs })),
        commit(client.getMetrics({ context: request.context, metric: 'cpu', range: '1h' }),
          (series) => dispatch({ type: 'set-metric', metric: 'cpu', series })),
        commit(client.getMetrics({ context: request.context, metric: 'memory', range: '1h' }),
          (series) => dispatch({ type: 'set-metric', metric: 'memory', series })),
        commit(client.getMetrics({ context: request.context, metric: 'requests', range: '1h' }),
          (series) => dispatch({ type: 'set-metric', metric: 'requests', series })),
        commit(client.getMetrics({ context: request.context, metric: 'errors', range: '1h' }),
          (series) => dispatch({ type: 'set-metric', metric: 'errors', series }))
      );
    }
    pending.push(commit(client.getCosts(request.context),
      (costs) => dispatch({ type: 'set-costs', costs })));
    await Promise.all(pending);
    if (isCurrent() && rejected) {
      dispatch({
        type: 'set-message',
        message: 'Parte de este recurso no está disponible. Las consultas restantes se conservaron.'
      });
    }

  }

  async function loadReferences(resource: AzureResource): Promise<void> {
    const request = captureResourceLoad(resource, ++resourceReferencesGeneration);
    const isCurrent = () =>
      resourceLoadResponseIsCurrent(request, resourceReferencesGeneration, $selectedResource);
    const favorites = client.listFavorites(request.context);
    const recent = client.listRecent(request.context);
    await Promise.all([
      favorites.then((ids) => {
        if (isCurrent()) dispatch({ type: 'set-favorites', ids });
      }).catch(() => undefined),
      recent.then((ids) => {
        if (isCurrent()) dispatch({ type: 'set-recent', ids });
      }).catch(() => undefined)
    ]);
  }

  function showError(code: string, message: string, error: unknown, retry?: () => Promise<void>): void {
    dispatch({ type: 'set-error', error: { code, message, detail: error instanceof Error ? error.message : String(error), retry } });
  }

  function closeDialog(): void {
    const focus = $appState.previousDialogFocus;
    dispatch({ type: 'close-dialog' });
    requestAnimationFrame(() => focus?.focus());
  }

  function applyTheme(): void {
    const system = matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    document.documentElement.dataset.theme = $appState.theme === 'system' ? system : $appState.theme;
  }

  function copyDetail(): void {
    if (!$appState.error) return;
    const { code, message, detail } = $appState.error;
    void navigator.clipboard?.writeText(`${code}\n${message}\n\n${detail}`);
  }

  onMount(() => {
    void client.getPreference('ui.preferences.v1').then((raw) => {
      if (!raw) return;
      const preferences = JSON.parse(raw) as {
        theme?: 'system' | 'light' | 'dark';
        compactMode?: boolean;
        notificationsEnabled?: boolean;
        autoScroll?: boolean;
        explorerOpen?: boolean;
        panelOpen?: boolean;
        mainTab?: 'Resumen' | 'Archivos' | 'Configuración' | 'Publicaciones' | 'Registros' | 'Métricas' | 'Costos';
      };
      if (preferences.theme && ['system', 'light', 'dark'].includes(preferences.theme)) {
        dispatch({ type: 'set-theme', theme: preferences.theme });
      }
      if (typeof preferences.compactMode === 'boolean') {
        dispatch({ type: 'set-compact', compact: preferences.compactMode });
      }
      if (typeof preferences.notificationsEnabled === 'boolean') {
        dispatch({ type: 'set-notifications', enabled: preferences.notificationsEnabled });
      }
      if (typeof preferences.autoScroll === 'boolean') {
        dispatch({ type: 'set-autoscroll', enabled: preferences.autoScroll });
      }
      if (preferences.explorerOpen === false) dispatch({ type: 'toggle-explorer' });
      if (preferences.panelOpen === false) dispatch({ type: 'toggle-panel' });
      if (preferences.mainTab) dispatch({ type: 'select-tab', tab: preferences.mainTab });
    }).catch(() => {
      // La preferencia ausente o el almacén no disponible no bloquea el arranque.
    });
    applyTheme();
    void initialize();
    const media = matchMedia('(prefers-color-scheme: dark)');
    const themeChanged = () => applyTheme();
    media.addEventListener('change', themeChanged);

    const keydown = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault();
        dispatch({ type: 'open-dialog', dialog: 'search', focus: document.activeElement as HTMLElement });
      } else if (event.key === 'F5') {
        event.preventDefault();
        void initialize();
      } else if (event.key === 'Escape' && $appState.dialog) {
        closeDialog();
      }
    };
    window.addEventListener('keydown', keydown);
    const unsubscribeAuth = EventsOn('auth:update', (line: string) => {
      dispatch({ type: 'set-message', message: line });
    });
    const unsubscribeJobs = EventsOn('jobs:update', (event: unknown) => {
      const operation = operationFromJobUpdate(event);
      if (
        operation &&
        operationEventIsForEnvironment(event, $appState.environment)
      ) {
        dispatch({ type: 'upsert-operation', operation });
      }
    });
    return () => {
      media.removeEventListener('change', themeChanged);
      window.removeEventListener('keydown', keydown);
      unsubscribeAuth();
      unsubscribeJobs();
    };
  });

  $: if (initialized && $appState.theme) {
    applyTheme();
  }

  let previousResourceId = '';
  $: if ($selectedResource && $selectedResource.id !== previousResourceId) {
    previousResourceId = $selectedResource.id;
    if (initialized) {
      void loadResourceData($selectedResource.id);
      void loadReferences($selectedResource);
    }
  }
</script>

<svelte:head>
  <title>OpenAz Manager · {$selectedResource?.name ?? 'Recursos de Azure'}</title>
</svelte:head>

<div class:compact={$appState.compactMode} class="app-shell">
  <TopBar />
  <div class="workspace">
    <div class:collapsed={!$appState.explorerOpen} class="sidebar-shell"><Explorer {client} /></div>
    <main>
      {#if !$appState.explorerOpen}
        <button class="reopen-explorer" type="button" onclick={() => dispatch({ type: 'toggle-explorer' })}><Icon name="menu" size={18} /> Explorador</button>
      {/if}
      {#if $selectedResource}
        <ResourceHeader {client} />
        <div class="resource-content">
          {#if $appState.mainTab === 'Resumen'}<Summary {client} />
          {:else if $appState.mainTab === 'Archivos'}<Files {client} />
          {:else if $appState.mainTab === 'Configuración'}<Configuration {client} />
          {:else if $appState.mainTab === 'Publicaciones'}<Publications {client} />
          {:else}<Observability {client} tab={$appState.mainTab} />{/if}
        </div>
        <BottomPanel {client} />
      {:else if $appState.loading}
        <div class="loading-state"><span class="spinner"></span><h1>Preparando OpenAz Manager…</h1><p>Diagnóstico local, cuenta y recursos disponibles.</p></div>
      {:else}
        <section class="diagnostic-view">
          <span class="diagnostic-icon"><Icon name="cloud" size={42} /></span>
          <h1>{$appState.environment.state === 'az-missing' ? 'Azure CLI no está disponible' : 'Conecta una cuenta de Azure'}</h1>
          <p>{$appState.environment.message}</p>
          <div class="diagnostic-status"><span><Icon name={$appState.environment.state === 'az-missing' ? 'error' : 'info'} size={18} /> Azure CLI: {$appState.environment.azVersion ?? 'no detectado'}</span><span><Icon name="info" size={18} /> Recursos: no se muestran datos ficticios en modo conectado</span></div>
          <div><button class="button primary" type="button" onclick={() => initialize()}><Icon name="refresh" size={17} /> Reintentar diagnóstico</button>{#if $appState.environment.state === 'az-missing'}<button class="button" type="button" onclick={() => client.openExternalURL('https://learn.microsoft.com/cli/azure/install-azure-cli', { account: '', tenant: '', subscription: '', subscriptionId: '', resourceGroup: '', resourceId: '', resourceType: '', environment: 'Sin especificar' })}><Icon name="external" size={17} /> Instalar Azure CLI</button>{:else}<button class="button primary" type="button" disabled={$appState.loading} onclick={() => login(false)}><Icon name="user" size={17} /> Iniciar sesión</button><button class="button" type="button" disabled={$appState.loading} onclick={() => login(true)}>Usar código de dispositivo</button>{/if}</div>
        </section>
      {/if}
    </main>
  </div>
  <footer class="status-bar"><span class:connected={$appState.environment.state === 'connected'}><i></i>{$appState.environment.message}</span><span>{$appState.environment.azVersion ?? 'Azure CLI no detectado'}<button type="button" onclick={() => dispatch({ type: 'toggle-explorer' })}>{$appState.explorerOpen ? 'Ocultar explorador' : 'Mostrar explorador'}</button></span></footer>
  {#if $appState.message}<div class="toast" role="status"><Icon name="info" size={18} /><span>{$appState.message}</span><button class="icon-button" type="button" aria-label="Cerrar aviso" onclick={() => dispatch({ type: 'set-message', message: null })}><Icon name="close" size={16} /></button></div>{/if}
</div>

{#if $appState.dialog === 'search'}<SearchDialog />
{:else if $appState.dialog === 'preferences'}<PreferencesDialog {client} />
{:else if $appState.dialog === 'create'}<CreateDialog {client} />
{:else if $appState.dialog === 'publish'}<PublishWizard {client} />
{:else if $appState.dialog === 'progress'}<ProgressDialog {client} />
{:else if $appState.dialog === 'notifications'}
  <Modal title="Notificaciones" eyebrow="Actividad local" onclose={closeDialog}>
    <div class="notifications-list"><article><span class="notification-ok"><Icon name="check" size={19} /></span><div><strong>Diagnóstico de conexión</strong><p>{$appState.environment.message}</p><small>Ahora</small></div></article>{#each $appState.operations.slice(0, 5) as operation}<article><span><Icon name={operation.state === 'failed' ? 'error' : 'sync'} size={19} /></span><div><strong>{operation.message}</strong><p>{operation.target}</p><small>{operation.startedAt.slice(11, 16)}</small></div><button class="button" type="button" onclick={() => { dispatch({ type: 'set-active-operation', id: operation.id }); dispatch({ type: 'open-dialog', dialog: 'progress' }); }}>Abrir</button></article>{/each}</div>
  </Modal>
{:else if $appState.dialog === 'error' && $appState.error}
  <Modal title={$appState.error.message} eyebrow={$appState.error.code} onclose={closeDialog}>
    <div class="error-body"><span><Icon name="error" size={30} /></span><p>La interfaz conserva la causa técnica para diagnóstico. Comprueba permisos, conectividad y el estado de Azure CLI antes de repetir.</p><label>Detalle técnico depurado<textarea readonly value={$appState.error.detail}></textarea></label></div>
    <div slot="footer"><button class="button" type="button" onclick={copyDetail}><Icon name="copy" size={17} /> Copiar detalle</button><button class="button" type="button" onclick={closeDialog}>Cerrar</button>{#if $appState.error.retry}<button class="button primary" type="button" onclick={() => $appState.error?.retry?.()}>Reintentar</button>{/if}</div>
  </Modal>
{/if}

<style>
  .app-shell {
    width: 100vw;
    min-width: 0;
    height: 100vh;
    min-height: 620px;
    display: grid;
    grid-template-rows: 52px minmax(0, 1fr) 26px;
    overflow: hidden;
    background: var(--workspace);
    color: var(--text);
  }
  .workspace {
    width: 100%;
    min-height: 0;
    min-width: 0;
    display: flex;
    overflow: hidden;
  }
  .sidebar-shell {
    display: flex;
    flex: 0 0 344px;
    min-width: 0;
    overflow: hidden;
    transition: flex-basis 180ms ease;
  }
  .sidebar-shell.collapsed {
    flex-basis: 0;
  }
  main {
    min-width: 0;
    min-height: 0;
    flex: 1;
    display: flex;
    flex-direction: column;
    position: relative;
  }
  .reopen-explorer {
    position: absolute;
    z-index: 9;
    top: 9px;
    left: 8px;
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 9px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--surface);
    color: var(--text);
    font: inherit;
    cursor: pointer;
  }
  .resource-content {
    min-height: 0;
    flex: 1;
    overflow: auto;
    padding: 20px 24px;
  }
  @media (max-width: 1100px) {
    .sidebar-shell {
      flex-basis: 300px;
    }
    .resource-content {
      padding: 14px 16px;
    }
  }
  .status-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 12px;
    border-top: 1px solid var(--border-strong);
    background: var(--surface-muted);
    color: var(--muted);
    font-size: 11px;
  }
  .status-bar > span {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .status-bar i {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #94a3b8;
  }
  .status-bar .connected i {
    background: #16a65b;
  }
  .status-bar button {
    border: 0;
    background: transparent;
    color: var(--accent);
    font: inherit;
    cursor: pointer;
  }
  .toast {
    position: fixed;
    z-index: 120;
    right: 20px;
    bottom: 42px;
    max-width: 460px;
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 11px 10px 11px 14px;
    border: 1px solid var(--border-strong);
    border-left: 4px solid var(--accent);
    border-radius: 7px;
    background: var(--surface);
    color: var(--text);
    box-shadow: 0 8px 28px rgb(15 23 42 / 0.2);
    font-size: 13px;
  }
  .toast span {
    flex: 1;
  }
  .loading-state,
  .diagnostic-view {
    min-height: 100%;
    display: grid;
    align-content: center;
    justify-items: center;
    padding: 48px;
    text-align: center;
  }
  .diagnostic-view > p,
  .loading-state > p {
    max-width: 620px;
    color: var(--muted);
  }
  .diagnostic-icon {
    display: grid;
    place-items: center;
    width: 86px;
    height: 86px;
    border-radius: 18px;
    background: var(--selection);
    color: var(--accent);
  }
  .diagnostic-status {
    display: grid;
    gap: 8px;
    margin: 18px 0;
    padding: 16px 20px;
    border: 1px solid var(--border);
    border-radius: 8px;
    text-align: left;
  }
  .diagnostic-status span {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .diagnostic-view > div:last-child {
    display: flex;
    gap: 8px;
  }
  .spinner {
    width: 42px;
    height: 42px;
    border: 4px solid var(--border);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.9s linear infinite;
  }
  .notifications-list article {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 14px 0;
    border-bottom: 1px solid var(--border);
  }
  .notifications-list article > span {
    display: grid;
    place-items: center;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    background: var(--selection);
    color: var(--accent);
  }
  .notifications-list article > div {
    flex: 1;
  }
  .notifications-list p,
  .notifications-list small {
    margin: 2px 0;
    color: var(--muted);
  }
  .notifications-list small {
    font-size: 11px;
  }
  .confirm-body,
  .error-body {
    display: grid;
    gap: 14px;
  }
  .confirm-body > span,
  .error-body > span {
    color: var(--danger);
  }
  .confirm-body label,
  .error-body label {
    display: grid;
    gap: 6px;
    color: var(--muted);
  }
  .error-body textarea {
    min-height: 120px;
    font-family: var(--mono);
  }
  @keyframes spin {
    to { transform: rotate(360deg); }
  }
  @media (max-width: 1100px) {
    .sidebar-shell {
      flex-basis: 300px;
    }
  }
  @media (max-width: 900px) {
    .sidebar-shell {
      position: absolute;
      z-index: 15;
      inset: 52px auto 26px 0;
      box-shadow: 10px 0 24px rgb(15 23 42 / 0.22);
    }
    .sidebar-shell.collapsed {
      transform: translateX(-100%);
    }
    main {
      margin-left: 0;
    }
  }
  @media (max-width: 680px) {
    .resource-content {
      padding: 12px;
    }
    .status-bar > span:last-child {
      display: none;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .sidebar-shell,
    .spinner {
      transition: none;
      animation: none;
    }
  }
</style>
