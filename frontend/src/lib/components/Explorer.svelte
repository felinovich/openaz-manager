<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from './Icon.svelte';
  import { appState, dispatch, type MainTab } from '#lib/state/app';
  import type { OpenAzClient, ResourceFamily } from '#lib/client/types';
  import { resourceContext } from '#lib/state/app';

  export let client: OpenAzClient;

  const iconByFamily: Record<ResourceFamily, string> = {
    'App Services': 'globe',
    Functions: 'bolt',
    'Container Apps': 'server',
    'Máquinas virtuales': 'server',
    'Bases de datos': 'database',
    Almacenamiento: 'folder',
    Redes: 'network',
    'Key Vault': 'key',
    Otros: 'cloud'
  };

  const families: ResourceFamily[] = [
    'App Services',
    'Functions',
    'Container Apps',
    'Máquinas virtuales',
    'Bases de datos',
    'Almacenamiento',
    'Redes',
    'Key Vault'
  ];

  let filter: 'all' | 'favorites' | 'recent' = 'all';

  async function refreshResources(): Promise<void> {
    try {
<<<<<<< HEAD
      const resources = await client.listResources();
      dispatch({ type: 'environment-loaded', environment: $appState.environment, resources });
=======
      const inventory = await client.listResources();
      const resources = inventory.resources;
      dispatch({ type: 'environment-loaded', environment: $appState.environment, resources });
      if (inventory.warnings.length > 0) {
        dispatch({
          type: 'set-message',
          message: `Inventario parcial: ${inventory.warnings.map((warning) => warning.mensaje).join(' ')}`
        });
      }
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
      const selected = resources.find((resource) => resource.id === $appState.selectedResourceId) ?? resources[0];
      if (selected) {
        const [favorites, recent] = await Promise.all([
          client.listFavorites(resourceContext(selected)),
          client.listRecent(resourceContext(selected))
        ]);
        dispatch({ type: 'set-favorites', ids: favorites });
        dispatch({ type: 'set-recent', ids: recent });
      }
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'INVENTARIO_NO_ACTUALIZADO',
          message: 'No se pudo actualizar el inventario.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    }
  }

  async function selectResource(id: string): Promise<void> {
    const resource = $appState.resources.find((item) => item.id === id);
    if (!resource) return;
    dispatch({ type: 'select-resource', id });
    try {
      await client.registerRecent(resourceContext(resource));
      dispatch({ type: 'set-recent', ids: [id, ...$appState.recent.filter((item) => item !== id)].slice(0, 50) });
    } catch (error) {
      dispatch({ type: 'set-message', message: `No se pudo guardar el recurso reciente: ${error instanceof Error ? error.message : String(error)}` });
    }
  }

  async function toggleFavorite(id: string): Promise<void> {
    const resource = $appState.resources.find((item) => item.id === id);
    if (!resource) return;
    const active = !$appState.favorites.includes(id);
    try {
      await client.toggleFavorite(resourceContext(resource), active);
      dispatch({ type: 'toggle-favorite', id });
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'FAVORITO_NO_GUARDADO',
          message: 'No se pudo actualizar el favorito local.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    }
  }
</script>

<aside class="explorer" aria-label="Explorador de Azure">
  <div class="explorer-title">
    <h2>Explorador</h2>
    <div>
      <button class="icon-button" type="button" aria-label="Actualizar recursos" onclick={refreshResources}><Icon name="refresh" size={19} /></button>
      <button class="icon-button" type="button" aria-label="Crear recurso" onclick={() => dispatch({ type: 'open-dialog', dialog: 'create' })}><Icon name="plus" size={20} /></button>
    </div>
  </div>
  <nav class="explorer-nav" aria-label="Navegación principal">
    <button class="quick-link" class:active={filter === 'favorites'} type="button" onclick={() => filter = filter === 'favorites' ? 'all' : 'favorites'}>
      <Icon name="star" size={20} /> <span>Favoritos</span><small>{$appState.favorites.length}</small>
    </button>
    <button class="quick-link" class:active={filter === 'recent'} type="button" onclick={() => filter = filter === 'recent' ? 'all' : 'recent'}>
      <Icon name="clock" size={20} /> <span>Recientes</span><small>{$appState.recent.length}</small>
    </button>
    <div class="tree">
      <div class="tree-root">
        <button class="tree-disclosure" type="button" aria-label="Mostrar contexto de suscripción" onclick={() => dispatch({ type: 'set-message', message: `${$appState.environment.subscription || 'Suscripción'} · ${$appState.environment.tenant || 'directorio no informado'}` })}>
          <Icon name="chevron-down" size={17} />
        </button>
        <span class="azure-icon">A</span>
        <strong>{$appState.environment.subscription || 'Suscripción'}</strong>
      </div>
      {#each ['Grupos de recursos'] as group}
        <div class="tree-root nested">
          <Icon name="chevron-right" size={17} />
          <Icon name="folder" size={19} />
          <span>{group}</span>
        </div>
      {/each}
      {#each families.filter(Boolean) as family}
        {@const resources = $appState.resources.filter((resource) => resource.family === family && (filter === 'all' || filter === 'favorites' && $appState.favorites.includes(resource.id) || filter === 'recent' && $appState.recent.includes(resource.id)))}
        <section class="tree-family">
          <button class="family-row" type="button" aria-expanded={$appState.expandedFamilies.includes(family)} onclick={() => dispatch({ type: 'toggle-family', family })}>
            <Icon name={$appState.expandedFamilies.includes(family) ? 'chevron-down' : 'chevron-right'} size={17} />
            <span class={`family-icon family-${family.replaceAll(' ', '-').toLowerCase()}`}><Icon name={iconByFamily[family]} size={20} /></span>
            <span>{family}</span>
            <small>{resources.length}</small>
          </button>
          {#if $appState.expandedFamilies.includes(family)}
            <div class="resource-list">
              {#each resources as resource}
                <div class:active={$appState.selectedResourceId === resource.id} class="resource-row-wrap">
                  <button
                    class="resource-row"
                    type="button"
                    aria-current={$appState.selectedResourceId === resource.id ? 'page' : undefined}
                    onclick={() => selectResource(resource.id)}
                  >
                    <span class="status-dot" class:stopped={resource.state === 'stopped'}></span>
                    <span>{resource.name}</span>
                  </button>
                  <button
                    class:favorite={$appState.favorites.includes(resource.id)}
                    class="favorite-button"
                    type="button"
                    aria-label={`${$appState.favorites.includes(resource.id) ? 'Quitar' : 'Añadir'} ${resource.name} a favoritos`}
                    onclick={() => toggleFavorite(resource.id)}
                  >
                    <Icon name="star" size={15} />
                  </button>
                </div>
              {/each}
              {#if resources.length === 0}
                <span class="family-empty">No hay recursos disponibles</span>
              {/if}
            </div>
          {/if}
        </section>
      {/each}
    </div>
  </nav>
  <div class="explorer-create">
    <button class="button full subtle" type="button" onclick={() => dispatch({ type: 'open-dialog', dialog: 'create' })}>
      <Icon name="plus" size={18} /> Crear recurso
    </button>
  </div>
</aside>

<style>
  .explorer {
    width: 344px;
    min-width: 0;
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--border-strong);
    background: var(--sidebar);
  }
  .explorer-title {
    height: 48px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 12px 0 16px;
  }
  h2 {
    margin: 0;
    font-size: 18px;
  }
  .explorer-title > div {
    display: flex;
  }
  .explorer-nav {
    min-height: 0;
    overflow: auto;
    padding: 8px 0 0;
    border-top: 1px solid var(--border);
  }
  .quick-link,
  .family-row {
    width: 100%;
    min-height: 40px;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 16px;
    border: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .quick-link small,
  .family-row small {
    margin-left: auto;
    color: var(--muted);
  }
  .quick-link:nth-child(2) {
    margin-bottom: 8px;
  }
  .tree {
    border-top: 1px solid var(--border);
    padding: 8px 0;
  }
  .tree-root {
    height: 40px;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0 16px;
  }
  .tree-root.nested {
    padding-left: 28px;
  }
  .tree-disclosure {
    display: grid;
    padding: 0;
    border: 0;
    background: none;
    color: inherit;
  }
  .azure-icon {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 4px;
    background: linear-gradient(135deg, #17b8e8, #0871da);
    color: white;
    font-size: 12px;
    font-weight: 900;
  }
  .family-row {
    padding-left: 26px;
  }
  .family-icon {
    display: grid;
    color: #0084db;
  }
  .family-functions .family-icon,
  .family-icon.family-functions {
    color: #eaaa00;
  }
  .resource-list {
    padding-bottom: 4px;
  }
  .resource-row-wrap {
    min-height: 37px;
    display: flex;
    align-items: center;
    padding-left: 63px;
    padding-right: 8px;
  }
  .resource-row-wrap.active {
    border-left: 4px solid var(--accent);
    padding-left: 59px;
    background: var(--selection);
  }
  .resource-row {
    min-width: 0;
    flex: 1;
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 6px 0;
    border: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .resource-row span:last-child {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .status-dot {
    flex: 0 0 auto;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #16a65b;
  }
  .status-dot.stopped {
    background: #94a3b8;
  }
  .favorite-button {
    visibility: hidden;
    display: grid;
    border: 0;
    background: transparent;
    color: var(--muted);
    cursor: pointer;
  }
  .resource-row-wrap:hover .favorite-button,
  .favorite-button.favorite {
    visibility: visible;
  }
  .favorite-button.favorite {
    color: #eaaa00;
    fill: #eaaa00;
  }
  .family-empty {
    display: block;
    padding: 2px 18px 8px 64px;
    color: var(--muted);
    font-size: 12px;
  }
  .explorer-create {
    margin-top: auto;
    padding: 12px;
    border-top: 1px solid var(--border);
  }
  @media (max-width: 1100px) {
    .explorer {
      width: 300px;
    }
  }
</style>
