<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from './Icon.svelte';
  import StatusChip from './StatusChip.svelte';
  import { appState, dispatch, type PanelTab } from '#lib/state/app';
  import { selectedResource, resourceContext } from '#lib/state/app';
  import type { OpenAzClient, QueryRequest } from '#lib/client/types';

  export let client: OpenAzClient;

  const tabs: PanelTab[] = ['Transferencias', 'Salida', 'Terminal', 'Operaciones'];
  let query: QueryRequest['query'] = 'resource-show';
  let command = '';
  let output = '';
  let running = false;

  async function runQuery(): Promise<void> {
    if (!$selectedResource || running) return;
    running = true;
    try {
      const result = await client.runQuery({ context: resourceContext($selectedResource), query });
      command = result.command;
      output = result.output;
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'CONSULTA_SEGURA_FALLIDA',
          message: 'No se pudo ejecutar la consulta az.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    } finally {
      running = false;
    }
  }

  function formatSize(bytes: number): string {
    if (bytes === 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    const index = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
    return `${(bytes / 1024 ** index).toFixed(index > 0 ? 1 : 0)} ${units[index]}`;
  }
</script>

<section class:closed={!$appState.panelOpen} class="bottom-panel" aria-label="Panel de actividad">
  <header>
    <div class="panel-tabs" role="tablist" aria-label="Paneles">
      {#each tabs as tab}
        <button role="tab" aria-selected={$appState.panelTab === tab} class:active={$appState.panelTab === tab} type="button" onclick={() => dispatch({ type: 'select-panel', tab })}>
          {tab}
          {#if tab === 'Transferencias' && $appState.transfers.length}<small>{$appState.transfers.length}</small>{/if}
        </button>
      {/each}
    </div>
    <div class="panel-actions">
      <button class="icon-button" type="button" aria-label="Copiar panel" onclick={() => navigator.clipboard?.writeText($appState.operations.flatMap((operation) => operation.events).map((event) => `${event.time} ${event.message}`).join('\n'))}><Icon name="copy" size={17} /></button>
      <button class="icon-button" type="button" aria-label={$appState.panelOpen ? 'Contraer panel' : 'Expandir panel'} onclick={() => dispatch({ type: 'toggle-panel' })}><Icon name={$appState.panelOpen ? 'minus' : 'panel'} size={18} /></button>
    </div>
  </header>
  {#if $appState.panelOpen}
    <div class="panel-body" role="tabpanel">
      {#if $appState.panelTab === 'Transferencias'}
        {#if $appState.transfers.length}
          <div class="transfer-table">
            {#each $appState.transfers as transfer}
              <div class="transfer-row"><Icon name={transfer.state === 'completado' ? 'check' : 'sync'} size={18} /><strong>{transfer.name}</strong><span>{transfer.direction === 'subida' ? 'Equipo local → Servidor Azure' : 'Servidor Azure → Equipo local'}</span><small>{formatSize(transfer.size)}</small><div class:indeterminate={transfer.progress === undefined} class="progress">{#if transfer.progress !== undefined}<i style={`width:${transfer.progress}%`}></i>{:else if transfer.state === 'en curso' || transfer.state === 'preparando'}<i></i>{/if}</div><span class:success={transfer.state === 'completado'}>{transfer.state}</span></div>
            {/each}
          </div>
        {:else}
          <div class="panel-empty"><Icon name="info" size={22} /><span>No hay transferencias. Selecciona archivos y usa Subir o Descargar.</span></div>
        {/if}
      {:else if $appState.panelTab === 'Salida'}
        <div class="console-lines">
          {#each $appState.logs.slice(-8) as log}<div><time>{log.time}</time><span class:warning={log.level === 'warning'}>{log.message}</span></div>{/each}
          {#if !$appState.logs.length}<span class="prompt">Sin eventos en esta sesión.</span>{/if}
        </div>
      {:else if $appState.panelTab === 'Terminal'}
        <div class="safe-query">
          <div class="query-toolbar">
            <Icon name="shield" size={18} />
            <label>Consulta de solo lectura
              <select bind:value={query}>
                <option value="resource-show">Mostrar recurso seleccionado</option>
                <option value="webapp-show">Mostrar App Service</option>
                <option value="account-show">Mostrar cuenta y suscripción</option>
              </select>
            </label>
            <button class="button primary" type="button" disabled={running || !$selectedResource} onclick={runQuery}>{running ? 'Consultando…' : 'Ejecutar consulta'}</button>
            <span>No admite texto libre ni scripts.</span>
          </div>
          <div class="console-query">
            <code>{command || 'Selecciona una consulta y ejecuta; la vista previa incluirá la orden segura.'}</code>
            {#if output}<pre>{output}</pre>{/if}
          </div>
        </div>
      {:else}
        <div class="operation-list">
          {#if $appState.operations.length}
            {#each $appState.operations as operation}
              <button type="button" class="operation-row" onclick={() => { dispatch({ type: 'set-active-operation', id: operation.id }); dispatch({ type: 'open-dialog', dialog: 'progress' }); }}>
                <Icon name={operation.state === 'completed' ? 'check' : operation.state === 'failed' ? 'error' : operation.state === 'unknown' ? 'warning' : 'sync'} size={18} /><span>{operation.kind} · {operation.target}</span><StatusChip tone={operation.state === 'completed' ? 'success' : operation.state === 'failed' ? 'danger' : operation.state === 'unknown' ? 'warning' : 'info'} text={operation.state === 'unknown' ? 'Estado incierto · no relanzado' : operation.message} /><time>{operation.startedAt.slice(11, 16)}</time>
              </button>
            {/each}
          {:else}
            <div class="panel-empty"><Icon name="info" size={22} /><span>No hay operaciones restauradas ni registradas para este contexto.</span></div>
          {/if}
        </div>
      {/if}
    </div>
  {/if}
</section>

<style>
  .bottom-panel {
    height: 184px;
    display: flex;
    flex-direction: column;
    border-top: 1px solid var(--border-strong);
    background: var(--console);
    color: #dce8f8;
  }
  .bottom-panel.closed {
    height: 40px;
  }
  header {
    height: 40px;
    flex: 0 0 40px;
    display: flex;
    justify-content: space-between;
    background: var(--console-header);
  }
  .panel-tabs {
    display: flex;
  }
  .panel-tabs button {
    position: relative;
    min-width: 116px;
    padding: 0 14px;
    border: 0;
    border-top: 3px solid transparent;
    background: transparent;
    color: #aab9ce;
    font: inherit;
    cursor: pointer;
  }
  .panel-tabs button.active {
    border-color: #4a9cff;
    color: white;
  }
  .panel-tabs small {
    margin-left: 7px;
    padding: 1px 5px;
    border-radius: 8px;
    background: #315078;
  }
  .panel-actions {
    display: flex;
    align-items: center;
    padding-right: 8px;
  }
  .panel-actions :global(.icon-button) {
    color: #becae0;
  }
  .panel-body {
    min-height: 0;
    flex: 1;
    overflow: auto;
  }
  .transfer-table {
    padding: 6px 24px;
  }
  .transfer-row,
  .operation-row {
    min-height: 44px;
    width: 100%;
    display: grid;
    grid-template-columns: 24px minmax(150px, 1.2fr) minmax(180px, 1.8fr) 70px 170px 100px;
    align-items: center;
    gap: 12px;
    border: 0;
    border-bottom: 1px solid #223452;
    background: transparent;
    color: #dce8f8;
    font: inherit;
    text-align: left;
  }
  .transfer-row .success {
    color: #58df96;
  }
  .progress {
    height: 5px;
    overflow: hidden;
    border-radius: 4px;
    background: #253a58;
  }
  .progress i {
    display: block;
    height: 100%;
    background: #66b0ff;
  }
  .progress.indeterminate i {
    width: 35%;
    animation: indeterminate 1.2s ease-in-out infinite;
  }
  @keyframes indeterminate {
    from { transform: translateX(-120%); }
    to { transform: translateX(300%); }
  }
  .console-lines {
    padding: 12px 26px;
    font-family: var(--mono);
    font-size: 13px;
    line-height: 1.8;
  }
  .safe-query {
    min-height: 100%;
    display: grid;
    grid-template-rows: auto 1fr;
  }
  .query-toolbar {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 16px;
    border-bottom: 1px solid #223452;
  }
  .query-toolbar label {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .query-toolbar select {
    min-height: 30px;
    color: var(--text);
  }
  .query-toolbar span {
    margin-left: auto;
    color: #9aabc2;
    font-size: 12px;
  }
  .console-query {
    overflow: auto;
    padding: 10px 18px;
    font-family: var(--mono);
    white-space: pre-wrap;
  }
  .console-query pre {
    margin: 8px 0 0;
    color: #b9d8ff;
    font: inherit;
  }
  .console-lines > div:not(.terminal-note) {
    display: grid;
    grid-template-columns: 88px 1fr;
    gap: 14px;
  }
  .console-lines time {
    color: #8fa7c5;
  }
  .console-lines .warning {
    color: #ffd166;
  }
  .terminal-note {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;
    color: #ffd166;
  }
  .prompt,
  .panel-empty {
    color: #9aabc2;
  }
  .panel-empty {
    min-height: 120px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 9px;
  }
  .operation-list {
    padding: 4px 24px;
  }
  .operation-row {
    grid-template-columns: 24px 1fr auto 80px;
    cursor: pointer;
  }
  @media (max-width: 1000px) {
    .transfer-row {
      grid-template-columns: 22px 1fr 1.4fr 80px;
    }
    .transfer-row small,
    .transfer-row .progress {
      display: none;
    }
  }
  @media (max-width: 680px) {
    .bottom-panel {
      height: 140px;
    }
    .panel-tabs button {
      min-width: 0;
      padding: 0 9px;
      font-size: 12px;
    }
  }
</style>
