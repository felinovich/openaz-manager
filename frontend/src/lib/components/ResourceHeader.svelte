<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from './Icon.svelte';
  import StatusChip from './StatusChip.svelte';
  import { appState, dispatch, selectedResource, resourceContext, type MainTab } from '#lib/state/app';
  import type { OpenAzClient, OperationKind } from '#lib/client/types';

  export let client: OpenAzClient;
  const tabs: MainTab[] = ['Resumen', 'Archivos', 'Configuración', 'Publicaciones', 'Registros', 'Métricas', 'Costos'];

  async function run(kind: OperationKind): Promise<void> {
    if (!$selectedResource) return;
    dispatch({ type: 'set-loading', loading: true });
    try {
      const reinforced = $selectedResource.environment === 'Producción' || $selectedResource.environment === 'Sin especificar';
      const phrase = reinforced
        ? window.prompt(`Confirma la acción en el destino. Escribe: CONFIRMAR ${$selectedResource.name}`) ?? ''
        : '';
      if (reinforced && phrase !== `CONFIRMAR ${$selectedResource.name}`) {
        dispatch({ type: 'set-message', message: 'La acción no se inició porque faltó la confirmación reforzada.' });
        return;
      }
      const operation = await client.runOperation({
        kind,
        context: resourceContext($selectedResource),
        payload: phrase ? { productionPhrase: phrase } : undefined
      });
      dispatch({ type: 'add-operation', operation });
      dispatch({ type: 'select-panel', tab: 'Operaciones' });
      let current = operation;
      while (current.state === 'queued' || current.state === 'running') {
        await new Promise((resolve) => window.setTimeout(resolve, 500));
        current = await client.getOperation(current.id);
        dispatch({ type: 'replace-operation', operation: current });
      }
      if (current.state === 'completed') {
<<<<<<< HEAD
        const resources = await client.listResources();
        dispatch({ type: 'environment-loaded', environment: $appState.environment, resources });
=======
        const inventory = await client.listResources();
        const resources = inventory.resources;
        dispatch({ type: 'environment-loaded', environment: $appState.environment, resources });
        if (inventory.warnings.length > 0) {
          dispatch({ type: 'set-message', message: `Inventario parcial: ${inventory.warnings.map((warning) => warning.mensaje).join(' ')}` });
        }
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
      }
      dispatch({ type: 'set-message', message: current.message });
    } catch (error) {
      dispatch({ type: 'set-error', error: { code: `ACCION_${kind.toUpperCase()}`, message: 'La acción no se pudo completar.', detail: error instanceof Error ? error.message : String(error) } });
    } finally {
      dispatch({ type: 'set-loading', loading: false });
    }
  }
</script>

{#if $selectedResource}
  <section class="resource-header">
    <div class="breadcrumb"><span>{$selectedResource.subscription}</span><span>/</span><span>{$selectedResource.family}</span><span>/</span><strong>{$selectedResource.name}</strong></div>
    <div class="resource-title-row">
<<<<<<< HEAD
      <div class="resource-title"><span class="resource-globe"><Icon name="globe" size={34} strokeWidth={2} /></span><h1>{$selectedResource.name}</h1><StatusChip tone={$selectedResource.state === 'running' ? 'success' : 'neutral'} text={$selectedResource.state === 'running' ? 'En ejecución' : 'Detenido'} /><StatusChip tone={$selectedResource.environment === 'Producción' ? 'warning' : 'info'} text={$selectedResource.environment} /></div>
=======
      <div class="resource-title"><span class="resource-globe"><Icon name="globe" size={34} strokeWidth={2} /></span><h1>{$selectedResource.name}</h1><StatusChip tone={$selectedResource.state === 'running' ? 'success' : $selectedResource.state === 'degraded' ? 'warning' : 'neutral'} text={$selectedResource.state === 'running' ? 'En ejecución' : $selectedResource.state === 'stopped' ? 'Detenido' : $selectedResource.state === 'degraded' ? 'Degradado' : 'Estado desconocido'} /><StatusChip tone={$selectedResource.environment === 'Producción' ? 'warning' : 'info'} text={$selectedResource.environment} /></div>
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
      <div class="publish-actions"><button class="button primary" type="button" onclick={() => { dispatch({ type: 'set-publication-profile', profile: null }); dispatch({ type: 'open-dialog', dialog: 'publish' }); }}><Icon name="upload" size={18} /> Publicar</button><button class="button primary split" type="button" aria-label="Opciones de publicación" onclick={() => dispatch({ type: 'select-tab', tab: 'Publicaciones' })}><Icon name="chevron-down" size={17} /></button></div>
    </div>
    <div class="resource-actions">
      {#if $selectedResource.url}<a class="button" href={$selectedResource.url} target="_blank" rel="noreferrer"><Icon name="external" size={18} /> Abrir sitio</a>{/if}
      <button class="button" type="button" disabled={$selectedResource.state === 'running' || $appState.loading} onclick={() => run('start')}><Icon name="play" size={17} /> Iniciar</button>
      <button class="button" type="button" disabled={$selectedResource.state !== 'running' || $appState.loading} onclick={() => run('stop')}><Icon name="stop" size={17} /> Detener</button>
      <button class="button" type="button" disabled={$appState.loading} onclick={() => run('restart')}><Icon name="refresh" size={18} /> Reiniciar</button>
      <button class="button" type="button" onclick={() => run('refresh')}><Icon name="sync" size={18} /> Actualizar</button>
      <a class="button" href={`https://portal.azure.com/#@${$selectedResource.tenant}/resource${$selectedResource.id}`} target="_blank" rel="noreferrer"><Icon name="external" size={18} /> Abrir en Azure Portal</a>
    </div>
    <nav class="resource-tabs" role="tablist" aria-label="Pestañas del recurso">
      {#each tabs as tab}<button role="tab" aria-selected={$appState.mainTab === tab} class:active={$appState.mainTab === tab} type="button" onclick={() => dispatch({ type: 'select-tab', tab })}>{tab}</button>{/each}
    </nav>
  </section>
{/if}

<style>
  .resource-header {
    flex: 0 0 auto;
    padding: 15px 24px 0;
    border-bottom: 1px solid var(--border-strong);
    background: var(--surface);
  }
  .breadcrumb {
    display: flex;
    gap: 10px;
    margin-bottom: 13px;
    color: var(--muted);
    font-size: 13px;
  }
  .breadcrumb strong {
    overflow: hidden;
    color: var(--text);
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .resource-title-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
  }
  .resource-title {
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .resource-globe {
    flex: 0 0 auto;
    display: grid;
    color: #007ce5;
  }
  h1 {
    margin: 0 4px 0 0;
    overflow: hidden;
    color: var(--text);
    font-size: clamp(24px, 2.2vw, 32px);
    letter-spacing: -0.03em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .publish-actions {
    display: flex;
  }
  .publish-actions .primary:first-child {
    border-radius: 7px 0 0 7px;
  }
  .publish-actions .split {
    width: 40px;
    padding: 0;
    border-left-color: rgb(255 255 255 / 0.35);
    border-radius: 0 7px 7px 0;
  }
  .resource-actions {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 13px 0 11px;
  }
  .resource-tabs {
    display: flex;
    gap: 18px;
    overflow-x: auto;
  }
  .resource-tabs button {
    position: relative;
    min-height: 47px;
    flex: 0 0 auto;
    padding: 0 5px;
    border: 0;
    border-bottom: 3px solid transparent;
    background: transparent;
    color: var(--muted);
    font: inherit;
    font-weight: 650;
    cursor: pointer;
  }
  .resource-tabs button.active {
    border-bottom-color: var(--accent);
    color: var(--text);
  }
  @media (max-width: 1050px) {
    .resource-header {
      padding-left: 16px;
      padding-right: 16px;
    }
    .resource-actions {
      overflow-x: auto;
    }
  }
  @media (max-width: 720px) {
    .resource-title-row {
      align-items: flex-start;
    }
    .resource-title {
      flex-wrap: wrap;
    }
    .resource-title :global(.status-chip:nth-of-type(1)) {
      display: none;
    }
    .breadcrumb {
      overflow: hidden;
      white-space: nowrap;
    }
  }
</style>
