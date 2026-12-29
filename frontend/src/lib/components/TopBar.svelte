<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from './Icon.svelte';
  import { appState, dispatch } from '$lib/state/app';

  function openDialog(dialog: 'search' | 'notifications' | 'preferences'): void {
    dispatch({ type: 'open-dialog', dialog, focus: document.activeElement as HTMLElement });
  }
</script>

<header class="top-bar">
  <button class="brand" type="button" onclick={() => dispatch({ type: 'select-tab', tab: 'Resumen' })} aria-label="OpenAz Manager, ir al resumen">
    <span class="brand-mark" aria-hidden="true"><Icon name="cloud" size={30} strokeWidth={2.4} /></span>
    <span class="brand-name">OpenAz <strong>Manager</strong></span>
  </button>

  <button class="search-launcher" type="button" onclick={() => openDialog('search')} aria-label="Buscar recursos, Control o Comando K">
    <Icon name="search" size={19} />
    <span>Buscar recursos…</span>
    <kbd>{navigator.platform.includes('Mac') ? '⌘' : 'Ctrl'} K</kbd>
  </button>

  <div class="top-actions">
    {#if $appState.environment.mode === 'demo'}
      <span class="demo-badge" title="Los datos y operaciones son locales de demostración">Demo local</span>
    {/if}
    <button class="icon-button" type="button" aria-label="Notificaciones" onclick={() => openDialog('notifications')}>
      <Icon name="bell" size={22} />
      {#if $appState.notificationsEnabled}<span class="notification-dot"></span>{/if}
    </button>
    <button class="icon-button" type="button" aria-label="Preferencias" onclick={() => openDialog('preferences')}>
      <Icon name="settings" size={22} />
    </button>
    <button class="avatar" type="button" aria-label="Cuenta activa" onclick={() => openDialog('preferences')}>FB</button>
  </div>
</header>

<style>
  .top-bar {
    position: relative;
    z-index: 20;
    height: 52px;
    display: grid;
    grid-template-columns: 344px minmax(300px, 550px) 1fr;
    align-items: center;
    gap: 16px;
    padding: 0 16px;
    border-bottom: 1px solid var(--border-strong);
    background: var(--topbar);
  }
  .brand {
    width: max-content;
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    cursor: pointer;
  }
  .brand-mark {
    color: #087cf0;
  }
  .brand-name {
    font-size: 20px;
    font-weight: 650;
    letter-spacing: -0.02em;
  }
  .brand-name strong {
    font-weight: 800;
  }
  .search-launcher {
    height: 36px;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 10px;
    border: 1px solid var(--border-strong);
    border-radius: 7px;
    background: var(--surface);
    color: var(--muted);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .search-launcher span {
    flex: 1;
  }
  kbd {
    padding: 2px 7px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--surface-muted);
    color: var(--muted);
    font-size: 12px;
    line-height: 1.4;
  }
  .top-actions {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    gap: 8px;
  }
  .top-actions .icon-button {
    position: relative;
  }
  .notification-dot {
    position: absolute;
    top: 5px;
    right: 5px;
    width: 6px;
    height: 6px;
    border: 2px solid var(--topbar);
    border-radius: 50%;
    background: #ef4444;
  }
  .avatar {
    width: 34px;
    height: 34px;
    border: 0;
    border-radius: 50%;
    background: #4a3d63;
    color: white;
    font-weight: 800;
    cursor: pointer;
  }
  .demo-badge {
    padding: 4px 9px;
    border: 1px solid #e5b637;
    border-radius: 999px;
    background: #fff8d8;
    color: #7a4400;
    font-size: 12px;
    font-weight: 750;
  }
  @media (max-width: 1100px) {
    .top-bar {
      grid-template-columns: 280px minmax(260px, 1fr) auto;
    }
  }
  @media (max-width: 720px) {
    .top-bar {
      grid-template-columns: auto 1fr auto;
    }
    .brand-name {
      display: none;
    }
    .search-launcher span {
      overflow: hidden;
      white-space: nowrap;
      text-overflow: ellipsis;
    }
    .demo-badge {
      display: none;
    }
  }
</style>
