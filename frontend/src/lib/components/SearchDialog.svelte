<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { appState, dispatch } from '#lib/state/app';

  let selectedIndex = 0;
  $: filtered = $appState.resources.filter((resource) =>
    `${resource.name} ${resource.resourceGroup} ${resource.type} ${resource.subscription}`.toLowerCase().includes($appState.search.toLowerCase())
  );

  function choose(index: number): void {
    const resource = filtered[index];
    if (!resource) return;
    dispatch({ type: 'select-resource', id: resource.id });
    dispatch({ type: 'select-tab', tab: 'Resumen' });
    dispatch({ type: 'close-dialog' });
  }

  function onkeydown(event: KeyboardEvent): void {
    if (event.key === 'ArrowDown') {
      event.preventDefault();
      selectedIndex = Math.min(selectedIndex + 1, filtered.length - 1);
    } else if (event.key === 'ArrowUp') {
      event.preventDefault();
      selectedIndex = Math.max(selectedIndex - 1, 0);
    } else if (event.key === 'Enter') {
      event.preventDefault();
      choose(selectedIndex);
    }
  }
</script>

<Modal title="Buscar recursos" eyebrow="Ctrl o Comando K" onclose={() => dispatch({ type: 'close-dialog' })}>
  <div class="search-box"><Icon name="search" size={21} /><input data-autofocus aria-label="Buscar por nombre, grupo, tipo o suscripción" placeholder="Nombre, grupo, tipo o suscripción…" value={$appState.search} oninput={(event) => { dispatch({ type: 'set-search', value: event.currentTarget.value }); selectedIndex = 0; }} onkeydown={onkeydown} /></div>
  <div class="results" role="listbox" aria-label="Resultados de búsqueda">
    {#each filtered as resource, index}
      <button class:selected={index === selectedIndex} role="option" aria-selected={index === selectedIndex} type="button" onclick={() => choose(index)}>
        <span class="result-icon"><Icon name={resource.family === 'App Services' ? 'globe' : resource.family === 'Bases de datos' ? 'database' : 'cloud'} size={20} /></span>
        <span><strong>{resource.name}</strong><small>{resource.resourceGroup} · {resource.family} · {resource.subscription}</small></span>
        <kbd>Entrar</kbd>
      </button>
    {:else}
      <div class="no-results"><Icon name="info" size={26} /><strong>No se han encontrado recursos</strong><span>Prueba con otro nombre o amplía el filtro.</span></div>
    {/each}
  </div>
  <footer class="search-help"><span><kbd>↑</kbd><kbd>↓</kbd> navegar</span><span><kbd>Enter</kbd> abrir</span><span><kbd>Esc</kbd> cerrar</span></footer>
</Modal>

<style>
  .search-box {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 12px;
    border: 2px solid var(--accent);
    border-radius: 8px;
    background: var(--surface);
  }
  .search-box input {
    flex: 1;
    height: 44px;
    padding: 0;
    border: 0;
    outline: 0;
    background: transparent;
  }
  .results {
    max-height: 380px;
    overflow: auto;
    margin-top: 14px;
  }
  .results button {
    width: 100%;
    display: grid;
    grid-template-columns: 38px minmax(0, 1fr) auto;
    align-items: center;
    gap: 10px;
    padding: 10px;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .results button.selected,
  .results button:hover {
    background: var(--selection);
  }
  .result-icon {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: 7px;
    background: var(--surface-muted);
    color: var(--accent);
  }
  .results button > span:nth-child(2) {
    min-width: 0;
    display: grid;
  }
  .results small {
    overflow: hidden;
    color: var(--muted);
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  kbd {
    padding: 2px 6px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--surface-muted);
    color: var(--muted);
    font-size: 11px;
  }
  .no-results {
    display: grid;
    justify-items: center;
    gap: 6px;
    padding: 50px 20px;
    color: var(--muted);
  }
  .no-results strong {
    color: var(--text);
  }
  .search-help {
    display: flex;
    gap: 18px;
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
    color: var(--muted);
    font-size: 12px;
  }
  .search-help span {
    display: flex;
    gap: 4px;
  }
</style>
