<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from '#lib/components/Icon.svelte';
  import LineChart from '#lib/components/LineChart.svelte';
  import { appState, dispatch, selectedResource, resourceContext } from '#lib/state/app';
  import type { OpenAzClient } from '#lib/client/types';

  export let client: OpenAzClient;

  $: cpuPoints = $appState.metrics.cpu?.points.map((point) => point.value) ?? [];
  $: memoryPoints = $appState.metrics.memory?.points.map((point) => point.value) ?? [];

  async function openURL(url: string): Promise<void> {
    if (!$selectedResource) return;
    try {
      await client.openExternalURL(url, resourceContext($selectedResource));
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'ENLACE_EXTERNO_BLOQUEADO',
          message: 'No se pudo abrir el enlace del recurso.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    }
  }
</script>

{#if $selectedResource}
  <div class="summary-grid">
    <section class="summary-card info-card">
      <header><h2>Información general</h2><button class="text-button" type="button" onclick={() => { void navigator.clipboard?.writeText($selectedResource.id); dispatch({ type: 'set-message', message: 'Identificador completo copiado al portapapeles.' }); }}><Icon name="copy" size={16} /> Copiar ID</button></header>
      <div class="info-layout">
        <dl>
          <div><dt>Grupo de recursos</dt><dd class="link-like">{$selectedResource.resourceGroup}</dd></div>
          <div><dt>Región</dt><dd>{$selectedResource.location}</dd></div>
          <div><dt>Suscripción</dt><dd>{$selectedResource.subscription}</dd></div>
          <div><dt>Tipo</dt><dd>{$selectedResource.type}</dd></div>
        </dl>
        <dl>
          <div><dt>Sistema operativo</dt><dd>{$selectedResource.runtime ?? 'No informado'}</dd></div>
          <div><dt>Plan</dt><dd>{$selectedResource.plan ?? 'No aplicable'}</dd></div>
          <div><dt>URL</dt><dd>{#if $selectedResource.url}<button class="link-like" type="button" onclick={() => openURL($selectedResource?.url ?? '')}>{$selectedResource.url}<Icon name="external" size={15} /></button>{:else}No configurada{/if}</dd></div>
          <div><dt>Etiquetas</dt><dd>{Object.entries($selectedResource.tags ?? {}).map(([key, value]) => `${key}: ${value}`).join(' · ') || 'Sin etiquetas'}</dd></div>
        </dl>
      </div>
    </section>
    {#if $selectedResource.family === 'App Services' || $selectedResource.family === 'Functions'}<section class="metric-card">
      <header><h2>CPU</h2><span>Promedio · última hora</span></header>
      <strong class="metric-value">{cpuPoints.length ? Math.round(cpuPoints.reduce((a, b) => a + b, 0) / cpuPoints.length) : '—'}<small>{cpuPoints.length ? '%' : ''}</small></strong>
      {#if cpuPoints.length}
        <div class="chart-wrap"><LineChart points={cpuPoints} label="Uso de CPU en la última hora" /><div class="chart-axis"><span>10:00</span><span>10:15</span><span>10:30</span><span>10:45</span><span>11:00</span></div></div>
      {:else}<p class="metric-empty">Métrica no disponible en este momento.</p>{/if}
    </section>
    <section class="metric-card">
      <header><h2>Memoria</h2><span>Promedio · última hora</span></header>
      <strong class="metric-value">{memoryPoints.length ? Math.round(memoryPoints.reduce((a, b) => a + b, 0) / memoryPoints.length) : '—'}<small>{memoryPoints.length ? '%' : ''}</small></strong>
      {#if memoryPoints.length}
        <div class="chart-wrap"><LineChart points={memoryPoints} color="#12a79d" fill label="Uso de memoria en la última hora" /><div class="chart-axis"><span>10:00</span><span>10:15</span><span>10:30</span><span>10:45</span><span>11:00</span></div></div>
      {:else}<p class="metric-empty">Métrica no disponible en este momento.</p>{/if}
    </section>{/if}
  </div>
{/if}

<style>
  .summary-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
  }
  .summary-card,
  .metric-card {
    border: 1px solid var(--border-strong);
    border-radius: 10px;
    background: var(--surface);
  }
  .info-card {
    grid-column: 1 / -1;
    padding: 22px 24px;
  }
  .summary-card header,
  .metric-card header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  h2 {
    margin: 0;
    font-size: 20px;
  }
  .info-layout {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 72px;
    margin-top: 18px;
  }
  dl {
    margin: 0;
  }
  dl div {
    display: grid;
    grid-template-columns: minmax(140px, 0.8fr) minmax(180px, 1.2fr);
    gap: 12px;
    padding: 7px 0;
  }
  dt {
    color: var(--muted);
  }
  dd {
    min-width: 0;
    margin: 0;
    overflow-wrap: anywhere;
  }
  dd a {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  dd button.link-like {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 0;
    border: 0;
    background: transparent;
    font: inherit;
    cursor: pointer;
  }
  .link-like,
  dd a {
    color: var(--accent);
  }
  .metric-card {
    min-width: 0;
    padding: 20px 24px 12px;
  }
  .metric-card header span {
    color: var(--muted);
    font-size: 12px;
  }
  .metric-value {
    display: block;
    margin-top: 8px;
    font-size: 30px;
  }
  .metric-value small {
    margin-left: 4px;
    font-size: 18px;
  }
  .chart-wrap {
    margin: 0;
  }
  .chart-axis {
    display: flex;
    justify-content: space-between;
    color: var(--muted);
    font-size: 11px;
  }
  .metric-empty {
    display: grid;
    min-height: 150px;
    margin: 0;
    place-items: center;
    color: var(--muted);
  }
  @media (max-width: 1160px) {
    .info-layout {
      gap: 20px;
    }
    dl div {
      grid-template-columns: 1fr;
      gap: 2px;
    }
  }
  @media (max-width: 760px) {
    .summary-grid {
      grid-template-columns: 1fr;
    }
    .info-card {
      grid-column: auto;
    }
    .info-layout {
      grid-template-columns: 1fr;
    }
  }
</style>
