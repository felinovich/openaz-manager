<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { appState, dispatch, type Theme } from '#lib/state/app';
  import type { OpenAzClient } from '#lib/client/types';

  export let client: OpenAzClient;
  let loggingOut = false;

  function setTheme(theme: Theme): void {
    dispatch({ type: 'set-theme', theme });
  }

  async function save(): Promise<void> {
    try {
      await client.setPreference('ui.preferences.v1', JSON.stringify({
        theme: $appState.theme,
        compactMode: $appState.compactMode,
        notificationsEnabled: $appState.notificationsEnabled,
        autoScroll: $appState.autoScroll,
        explorerOpen: $appState.explorerOpen,
        panelOpen: $appState.panelOpen,
        mainTab: $appState.mainTab
      }));
      dispatch({ type: 'set-message', message: 'Preferencias guardadas en SQLite en este equipo.' });
      dispatch({ type: 'close-dialog' });
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'PREFERENCIAS_NO_GUARDADAS',
          message: 'No se pudieron guardar las preferencias locales.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    }
  }

  async function logout(): Promise<void> {
    if (!$appState.environment.account || loggingOut) return;
    loggingOut = true;
    try {
      await client.logout($appState.environment.account);
      dispatch({ type: 'set-message', message: 'Se cerró la cuenta seleccionada en Azure CLI. Vuelve a diagnosticar.' });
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
</script>

<Modal title="Preferencias" eyebrow="OpenAz Manager" onclose={() => dispatch({ type: 'close-dialog' })}>
  <div class="preference-section">
    <h3>Tema</h3>
    <div class="theme-options">
      {#each [{ value: 'light', label: 'Claro', icon: 'sun' }, { value: 'dark', label: 'Oscuro', icon: 'moon' }, { value: 'system', label: 'Sistema', icon: 'server' }] as option}
        <button class:active={$appState.theme === option.value} type="button" onclick={() => setTheme(option.value as Theme)}><Icon name={option.icon} size={22} />{option.label}<span>{$appState.theme === option.value ? 'Seleccionado' : 'Seleccionar'}</span></button>
      {/each}
    </div>
  </div>
  <div class="preference-section">
    <h3>Interfaz</h3>
    <label class="preference-row"><span><strong>Modo compacto</strong><small>Reduce el espaciado sin ocultar información.</small></span><input type="checkbox" checked={$appState.compactMode} onchange={(event) => dispatch({ type: 'set-compact', compact: event.currentTarget.checked })} /></label>
    <label class="preference-row"><span><strong>Notificaciones locales</strong><small>Avísame de operaciones completadas o fallidas.</small></span><input type="checkbox" checked={$appState.notificationsEnabled} onchange={(event) => dispatch({ type: 'set-notifications', enabled: event.currentTarget.checked })} /></label>
    <label class="preference-row"><span><strong>Desplazamiento automático de registros</strong><small>Sigue la última línea mientras llegan eventos.</small></span><input type="checkbox" checked={$appState.autoScroll} onchange={(event) => dispatch({ type: 'set-autoscroll', enabled: event.currentTarget.checked })} /></label>
  </div>
  <div class="account-section"><span class="avatar">FB</span><div><strong>{$appState.environment.account ?? 'Sin cuenta conectada'}</strong><p>{$appState.environment.tenant ?? 'Identidad proporcionada por Azure CLI'}</p></div>{#if $appState.environment.account}<button class="button" type="button" disabled={loggingOut} onclick={logout}>{loggingOut ? 'Cerrando…' : 'Cerrar sesión'}</button>{/if}</div>
  <div slot="footer"><button class="button" type="button" onclick={() => dispatch({ type: 'close-dialog' })}>Cancelar</button><button class="button primary" type="button" onclick={save}>Guardar preferencias</button></div>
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
