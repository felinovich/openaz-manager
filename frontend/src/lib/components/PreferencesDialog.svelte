<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { appState, dispatch, type Theme } from '#lib/state/app';
  import type { AzureOptions, AzureResource, Environment, OpenAzClient } from '#lib/client/types';

  export let client: OpenAzClient;
  let loggingOut = false;
  let saving = false;
  let azureOptions: AzureOptions | null = null;
  let selectedSubscription = '';

  function setTheme(theme: Theme): void {
    dispatch({ type: 'set-theme', theme });
  }

  async function reloadContext(environment: Environment): Promise<string[]> {
    const warnings: string[] = [];
    let resources: AzureResource[] = [];
    try {
      const inventory = await client.listResources();
      resources = inventory.resources;
      warnings.push(...inventory.warnings.map((warning) => warning.mensaje));
      dispatch({ type: 'environment-loaded', environment, resources });
    } catch (error) {
      warnings.push(`El inventario quedó pendiente: ${error instanceof Error ? error.message : String(error)}`);
      dispatch({ type: 'environment-loaded', environment, resources: [] });
    }
    dispatch({ type: 'set-operations', operations: [] });
    try {
      const operations = await client.listOperations();
      dispatch({ type: 'set-operations', operations });
    } catch (error) {
      warnings.push(`No se pudo restaurar el historial: ${error instanceof Error ? error.message : String(error)}`);
    }
    const selected = resources.find((resource) => resource.id === $appState.selectedResourceId) ?? resources[0];
    if (selected) {
      const context = {
        account: selected.account,
        tenant: selected.tenant,
        subscription: selected.subscription,
        subscriptionId: selected.subscriptionId,
        resourceGroup: selected.resourceGroup,
        resourceId: selected.id,
        resourceType: selected.type,
        resourceKind: selected.runtime,
        environment: selected.environment
      };
      const references = await Promise.allSettled([
        client.listFavorites(context),
        client.listRecent(context)
      ]);
      if (references[0].status === 'fulfilled') {
        dispatch({ type: 'set-favorites', ids: references[0].value });
      } else {
        warnings.push('No se pudieron recargar los favoritos de la nueva sesión.');
      }
      if (references[1].status === 'fulfilled') {
        dispatch({ type: 'set-recent', ids: references[1].value });
      } else {
        warnings.push('No se pudieron recargar los recientes de la nueva sesión.');
      }
    }
    return warnings;
  }

  async function save(): Promise<void> {
    if (saving) return;
    saving = true;
    try {
      let selectionChanged = false;
      const contextWarnings: string[] = [];
      if (selectedSubscription && selectedSubscription !== $appState.environment.subscriptionId) {
        const environment = await client.selectSubscription(selectedSubscription);
        selectionChanged = true;
        dispatch({ type: 'environment-loaded', environment, resources: [] });
        contextWarnings.push(...await reloadContext(environment));
      }
      await client.setPreference('ui.preferences.v1', JSON.stringify({
        theme: $appState.theme,
        compactMode: $appState.compactMode,
        notificationsEnabled: $appState.notificationsEnabled,
        autoScroll: $appState.autoScroll,
        explorerOpen: $appState.explorerOpen,
        panelOpen: $appState.panelOpen,
        mainTab: $appState.mainTab
      }));
      const base = selectionChanged
        ? 'La suscripción se guardó y el nuevo contexto ya está seleccionado.'
        : 'Preferencias guardadas en SQLite en este equipo.';
      dispatch({
        type: 'set-message',
        message: contextWarnings.length ? `${base} Inventario parcial: ${contextWarnings.join(' ')}` : base
      });
      dispatch({ type: 'close-dialog' });
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'PREFERENCIAS_VISUALES_NO_GUARDADAS',
          message: 'No se pudieron completar las preferencias visuales locales.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    } finally {
      saving = false;
    }
  }

  async function logout(): Promise<void> {
    if (!$appState.environment.account || loggingOut) return;
    const confirmado = window.confirm(
      `Cerrar ${$appState.environment.account} afecta la sesión compartida de Azure CLI y a otras herramientas que usan az en este equipo. El historial visible se limpiará. ¿Continuar?`
    );
    if (!confirmado) return;
    loggingOut = true;
    try {
      await client.logout($appState.environment.account);
      try {
        const diagnostico = await client.detectEnvironment();
        if (diagnostico.state === 'signed-out' || diagnostico.state === 'az-missing') {
          dispatch({ type: 'clear-context', environment: diagnostico });
        } else {
          dispatch({ type: 'environment-loaded', environment: diagnostico, resources: [] });
          const warnings = await reloadContext(diagnostico);
          dispatch({
            type: 'set-message',
            message: warnings.length
              ? `La cuenta se cerró. La sesión restante quedó activa con inventario parcial: ${warnings.join(' ')}`
              : 'La cuenta se cerró y el contexto restante de Azure CLI se recargó.'
          });
        }
      } catch (error) {
        dispatch({
          type: 'clear-context',
          environment: {
            mode: 'wails',
            state: 'degraded',
            message: `La orden de cierre terminó, pero el diagnóstico posterior falló: ${error instanceof Error ? error.message : String(error)}`
          }
        });
      }
      dispatch({ type: 'close-dialog' });
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'CIERRE_SESION_FALLIDO',
          message: 'No se pudo cerrar la sesión de Azure CLI.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    } finally {
      loggingOut = false;
    }
  }

  onMount(() => {
    void client.listAzureOptions()
      .then((options) => {
        azureOptions = options;
        selectedSubscription = options.selectedSubscriptionId ?? '';
      })
      .catch((error) => {
        dispatch({
          type: 'set-message',
          message: `No se pudieron cargar las opciones de Azure: ${error instanceof Error ? error.message : String(error)}`
        });
      });
  });
</script>

<Modal title="Preferencias" eyebrow="OpenAz Manager" onclose={() => dispatch({ type: 'close-dialog' })}>
  <div class="preference-section">
    <h3>Tema</h3>
    <div class="theme-options">
      {#each [{ value: 'light', label: 'Claro', icon: 'sun' }, { value: 'dark', label: 'Oscuro', icon: 'moon' }, { value: 'system', label: 'Sistema', icon: 'server' }] as option}
        <button class:active={$appState.theme === option.value} type="button" onclick={() => setTheme(option.value as Theme)}><Icon name={option.icon} size={22} />{option.label}<span>{$appState.theme === option.value ? 'Seleccionado' : 'Seleccionar'}</span></button>
      {/each}
    </div>
    <div class="preference-section">
      <h3>Contexto de Azure</h3>
      {#if azureOptions}
        <label class="subscription-select">Suscripción
          <select bind:value={selectedSubscription}>
            {#each azureOptions.subscriptions as subscription}
              <option value={subscription.id}>{subscription.nombre} · {subscription.tenantId} · {subscription.cuentaId ?? 'cuenta de Azure CLI'}</option>
            {/each}
          </select>
          <small>La selección se valida con Azure CLI y se guarda localmente. No cambia la cuenta predeterminada global con az account set.</small>
        </label>
      {:else}
        <p>No se pudieron consultar las cuentas, directorios y suscripciones disponibles.</p>
      {/if}
    </div>
  </div>
  <div class="preference-section">
    <h3>Interfaz</h3>
    <label class="preference-row"><span><strong>Modo compacto</strong><small>Reduce el espaciado sin ocultar información.</small></span><input type="checkbox" checked={$appState.compactMode} onchange={(event) => dispatch({ type: 'set-compact', compact: event.currentTarget.checked })} /></label>
    <label class="preference-row"><span><strong>Notificaciones locales</strong><small>Avísame de operaciones completadas o fallidas.</small></span><input type="checkbox" checked={$appState.notificationsEnabled} onchange={(event) => dispatch({ type: 'set-notifications', enabled: event.currentTarget.checked })} /></label>
    <label class="preference-row"><span><strong>Desplazamiento automático de registros</strong><small>Sigue la última línea mientras llegan eventos.</small></span><input type="checkbox" checked={$appState.autoScroll} onchange={(event) => dispatch({ type: 'set-autoscroll', enabled: event.currentTarget.checked })} /></label>
  </div>
  <div class="account-section"><span class="avatar">FB</span><div><strong>{$appState.environment.account ?? 'Sin cuenta conectada'}</strong><p>{$appState.environment.tenant ?? 'Identidad proporcionada por Azure CLI'}</p></div>{#if $appState.environment.account}<button class="button" type="button" disabled={loggingOut} onclick={logout}>{loggingOut ? 'Cerrando…' : 'Cerrar sesión'}</button>{/if}</div>
  <div slot="footer"><button class="button" type="button" onclick={() => dispatch({ type: 'close-dialog' })}>Cancelar</button><button class="button primary" type="button" disabled={saving} onclick={save}>{saving ? 'Validando…' : 'Guardar preferencias'}</button></div>
</Modal>

<style>
  .preference-section {
    padding: 8px 0 18px;
    border-bottom: 1px solid var(--border);
  }
  h3 {
    margin: 0 0 12px;
    font-size: 17px;
  }
  .theme-options {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }
  .theme-options button {
    display: grid;
    justify-items: center;
    gap: 5px;
    padding: 18px 10px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: var(--text);
    font: inherit;
    cursor: pointer;
  }
  .theme-options button.active {
    border-color: var(--accent);
    background: var(--selection);
    color: var(--accent);
  }
  .theme-options span {
    color: var(--muted);
    font-size: 11px;
  }
  .preference-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 12px 0;
  }
  .subscription-select {
    display: grid;
    gap: 8px;
  }
  .preference-row span {
    display: grid;
  }
  .preference-row small {
    margin-top: 2px;
    color: var(--muted);
  }
  .account-section {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-top: 18px;
    padding: 14px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface-muted);
  }
  .account-section p {
    margin: 2px 0 0;
    color: var(--muted);
  }
  .avatar {
    display: grid;
    place-items: center;
    width: 42px;
    height: 42px;
    border-radius: 50%;
    background: #4a3d63;
    color: white;
    font-weight: 800;
  }
  @media (max-width: 620px) {
    .theme-options {
      grid-template-columns: 1fr;
    }
  }
</style>
