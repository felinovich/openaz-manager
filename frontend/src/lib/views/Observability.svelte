<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from '#lib/components/Icon.svelte';
  import LineChart from '#lib/components/LineChart.svelte';
  import { appState, dispatch, resourceContext, selectedResource } from '#lib/state/app';
  import type { MainTab } from '#lib/state/app';
  import type { OpenAzClient } from '#lib/client/types';

  export let tab: MainTab;
  export let client: OpenAzClient;
  let range = '1 hora';
  let logFilter = '';
  let following = true;

  $: filteredLogs = $appState.logs.filter((entry) =>
    `${entry.level} ${entry.message}`.toLowerCase().includes(logFilter.toLowerCase())
  );

  function downloadLogs(): void {
    const contenido = filteredLogs.map((entry) => `${entry.time} [${entry.level}] ${entry.message}`).join('\n');
    const url = URL.createObjectURL(new Blob([contenido], { type: 'text/plain;charset=utf-8' }));
    const enlace = document.createElement('a');
    enlace.href = url;
    enlace.download = `openaz-registros-${$selectedResource?.name ?? 'recurso'}.txt`;
    enlace.click();
    URL.revokeObjectURL(url);
  }

  async function reloadMetrics(): Promise<void> {
    if (!$selectedResource) return;
    const context = resourceContext($selectedResource);
    const code = range === '1 hora' ? '1h' : range === '6 horas' ? '6h' : range === '24 horas' ? '24h' : '7d';
    const metrics = ['cpu', 'memory', 'requests', 'errors'] as const;
    const results = await Promise.allSettled(metrics.map((metric) => client.getMetrics({ context, metric, range: code })));
    results.forEach((result, index) => {
      if (result.status === 'fulfilled') dispatch({ type: 'set-metric', metric: metrics[index], series: result.value });
    });
    if (results.some((result) => result.status === 'rejected')) {
      dispatch({ type: 'set-message', message: 'Una o más métricas no están disponibles para el intervalo seleccionado.' });
    }
  }
</script>

{#if tab === 'Registros'}
  <section class="observability-card">
    <header><div><h2>Registros de implementación</h2><p>Historial depurado por Azure CLI. Las credenciales no se conservan.</p></div><div class="section-actions"><button class="button" type="button" disabled={!filteredLogs.length} onclick={downloadLogs}><Icon name="download" size={17} /> Descargar</button><button class="button primary" type="button" onclick={() => following = !following}><Icon name={following ? 'pause' : 'play'} size={17} /> {following ? 'Pausar vista' : 'Seguir vista'}</button></div></header>
    <div class="log-filter"><Icon name="search" size={17} /><input aria-label="Filtrar registros" placeholder="Buscar en registros…" bind:value={logFilter} /><span>{filteredLogs.length} líneas</span></div>
    <div class="logs" aria-live={following ? 'polite' : 'off'}>
      {#each filteredLogs as entry}
        <div class:warning={entry.level === 'warning'} class:error={entry.level === 'error'} class="log-line"><time>{entry.time}</time><span class="level">{entry.level}</span><code>{entry.message}</code></div>
      {:else}
        <div class="log-empty">No hay entradas que coincidan. Prueba otro filtro o espera nuevas líneas.</div>
      {/each}
    </div>
  </section>
{:else if tab === 'Métricas'}
  <section class="observability-card">
    <header><div><h2>Métricas</h2><p>Granularidad de los datos proporcionada por el proveedor.</p></div><label>Período <select bind:value={range} onchange={reloadMetrics}><option>1 hora</option><option>6 horas</option><option>24 horas</option><option>7 días</option></select></label></header>
    <div class="metrics-grid">
      {#each [{ key: 'cpu' as const, title: 'CPU', color: '#0066e8' }, { key: 'memory' as const, title: 'Memoria', color: '#12a79d' }] as chart}
        {@const points = $appState.metrics[chart.key]?.points ?? []}
        {@const latest = points.at(-1)?.value}
        <article class="metric-box">
          <span>{chart.title}</span>
          <strong>{latest === undefined ? '—' : latest.toLocaleString('es-ES')} <small>{$appState.metrics[chart.key]?.unit ?? ''}</small></strong>
          <LineChart points={points.map((point) => point.value)} color={chart.color} fill={chart.key === 'memory'} label={`Métrica de ${chart.title}`} />
        </article>
      {/each}
      <article class="metric-box compact"><span>Solicitudes</span><strong>{$appState.metrics.requests?.points.at(-1)?.value.toLocaleString('es-ES') ?? '—'}</strong><small>Último valor disponible</small></article>
      <article class="metric-box compact"><span>Fallos</span><strong>{$appState.metrics.errors?.points.at(-1)?.value.toLocaleString('es-ES') ?? '—'}</strong><small>{$appState.metrics.errors?.unit ?? 'Sin datos'}</small></article>
    </div>
  </section>
{:else if tab === 'Costos'}
  <section class="observability-card">
    <header><div><h2>Costos</h2><p>Importes estimados con fecha de actualización visible.</p></div><div class="section-actions"><span class="muted-caption">Consulta mensual de Cost Management</span></div></header>
    {#if $appState.costs?.permissionDenied}
      <div class="permission-warning"><Icon name="warning" size={24} /><div><h3>No tienes permiso de costos</h3><p>Solicita el rol de lector de Cost Management a un administrador. Los datos desconocidos no se muestran como cero.</p></div></div>
    {:else if $appState.costs}
      <div class="cost-summary">
        <article><span>Mes actual</span><strong>{$appState.costs.current?.toLocaleString('es-ES', { style: 'currency', currency: $appState.costs.currency }) ?? 'No disponible'}</strong><small>Actualizado {$appState.costs.updatedAt.slice(0, 10)}</small></article>
        <article><span>Mes anterior</span><strong>{$appState.costs.previous?.toLocaleString('es-ES', { style: 'currency', currency: $appState.costs.currency }) ?? 'No disponible'}</strong></article>
        <article><span>Previsión</span><strong>{$appState.costs.forecast?.toLocaleString('es-ES', { style: 'currency', currency: $appState.costs.currency }) ?? 'No disponible'}</strong></article>
      </div>
      <div class="cost-groups">
        <h3>Distribución por servicio</h3>
        {#each $appState.costs.groups as group}
          <div class="cost-bar"><span>{group.name}</span><div><i style={`width: ${Math.min(100, (group.amount / Math.max($appState.costs.current ?? 1, 1)) * 100)}%`}></i></div><strong>{group.amount.toLocaleString('es-ES', { style: 'currency', currency: $appState.costs.currency })}</strong></div>
        {/each}
      </div>
    {:else}
      <p class="cost-empty">Los costos todavía no están disponibles. Reintenta la consulta.</p>
    {/if}
  </section>
{/if}

<style>
  .observability-card {
    overflow: hidden;
    border: 1px solid var(--border-strong);
    border-radius: 10px;
    background: var(--surface);
  }
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 20px 22px;
    border-bottom: 1px solid var(--border);
  }
  h2,
  h3 {
    margin: 0;
  }
  p {
    margin: 4px 0 0;
    color: var(--muted);
  }
  .section-actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .muted-caption {
    color: var(--muted);
    font-size: 13px;
  }
  label {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--muted);
    font-size: 13px;
  }
  .log-filter {
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 10px 16px;
    border-bottom: 1px solid var(--border);
    background: var(--surface-muted);
  }
  .log-filter input {
    flex: 1;
  }
  .log-filter span {
    color: var(--muted);
    font-size: 12px;
  }
  .logs {
    min-height: 330px;
    padding: 12px 0;
    overflow: auto;
    background: var(--console);
    color: #e5edf9;
    font-family: var(--mono);
    font-size: 13px;
  }
  .log-line {
    display: grid;
    grid-template-columns: 82px 60px 1fr;
    gap: 12px;
    padding: 5px 16px;
  }
  .log-line.warning code {
    color: #ffd166;
  }
  .log-line.error code {
    color: #ff9e9e;
  }
  .log-line time,
  .level {
    color: #8da0be;
  }
  .log-empty,
  .cost-empty {
    display: grid;
    min-height: 250px;
    place-items: center;
    color: var(--muted);
  }
  .metrics-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
    padding: 18px;
  }
  .metric-box {
    padding: 20px;
    border: 1px solid var(--border);
    border-radius: 8px;
  }
  .metric-box strong {
    display: block;
    margin: 8px 0;
    font-size: 30px;
  }
  .metric-box.compact {
    display: flex;
    flex-direction: column;
    min-height: 130px;
  }
  .metric-box.compact small {
    color: var(--muted);
  }
  .cost-summary {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 16px;
    padding: 20px;
  }
  .cost-summary article {
    padding: 22px;
    border: 1px solid var(--border);
    border-radius: 8px;
  }
  .cost-summary article span,
  .cost-summary article small {
    color: var(--muted);
  }
  .cost-summary article strong {
    display: block;
    margin: 7px 0;
    font-size: 28px;
  }
  .cost-groups {
    padding: 8px 22px 24px;
  }
  .cost-bar {
    display: grid;
    grid-template-columns: 160px 1fr 100px;
    align-items: center;
    gap: 14px;
    margin-top: 14px;
  }
  .cost-bar > div {
    height: 10px;
    overflow: hidden;
    border-radius: 5px;
    background: var(--surface-muted);
  }
  .cost-bar i {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: var(--accent);
  }
  .permission-warning {
    display: flex;
    align-items: center;
    gap: 16px;
    margin: 24px;
    padding: 18px;
    border: 1px solid #e5b637;
    border-radius: 8px;
    background: var(--warning-bg);
  }
  @media (max-width: 900px) {
    header {
      align-items: flex-start;
      flex-direction: column;
    }
    .cost-summary {
      grid-template-columns: 1fr;
    }
  }
  @media (max-width: 700px) {
    .metrics-grid {
      grid-template-columns: 1fr;
    }
    .cost-bar {
      grid-template-columns: 1fr auto;
    }
    .cost-bar > div {
      grid-column: 1 / -1;
      grid-row: 2;
    }
  }
</style>
