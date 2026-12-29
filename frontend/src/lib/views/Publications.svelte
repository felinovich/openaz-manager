<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '#lib/components/Icon.svelte';
  import StatusChip from '#lib/components/StatusChip.svelte';
  import { appState, dispatch } from '#lib/state/app';
  import type { OpenAzClient, PublicationProfile } from '#lib/client/types';

  export let client: OpenAzClient;
  let profiles: PublicationProfile[] = [];

  function identity(): string {
    return `${$appState.environment.account ?? ''}@${$appState.environment.tenant ?? ''}`;
  }

  async function load(): Promise<void> {
    try {
      profiles = await client.listPublicationProfiles(identity());
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'PERFILES_NO_DISPONIBLES',
          message: 'No se pudieron leer los perfiles locales.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    }
  }

  async function remove(profile: PublicationProfile): Promise<void> {
    if (!window.confirm(`Eliminar el perfil “${profile.nombre}”? No modifica Azure.`)) return;
    try {
      await client.deletePublicationProfile(profile.id, identity());
      await load();
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'PERFIL_NO_ELIMINADO',
          message: 'No se pudo eliminar el perfil.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    }
  }

  onMount(() => {
    if ($appState.environment.account) void load();
  });
</script>

<div class="publications-view">
  <section class="cards">
    <article class="hero-card">
      <div><span class="hero-icon"><Icon name="cloud" size={28} /></span><h2>Publicar con perfiles seguros</h2><p>Los perfiles guardan contexto, compilación y exclusiones sin credenciales. El destino se vuelve a validar antes de publicar.</p></div>
      <button class="button primary" type="button" onclick={() => { dispatch({ type: 'set-publication-profile', profile: null }); dispatch({ type: 'open-dialog', dialog: 'publish' }); }}><Icon name="upload" size={18} /> Nueva publicación</button>
    </article>
  </section>
  <section class="profile-card">
    <header><div><h2>Perfiles de publicación</h2><p>Reutiliza una configuración y confirma siempre los cambios de riesgo.</p></div><button class="button" type="button" onclick={() => { dispatch({ type: 'set-publication-profile', profile: null }); dispatch({ type: 'open-dialog', dialog: 'publish' }); }}><Icon name="plus" size={17} /> Crear perfil</button></header>
    <div class="profile-list">
      {#each profiles as profile}
        <article class="profile-row">
          <span class="profile-icon"><Icon name="code" size={22} /></span>
          <div class="profile-main"><h3>{profile.nombre}</h3><p>{profile.proyecto}</p><small>Destino: {profile.contexto.recursoId?.split('/').at(-1)} · ranura {profile.slot ?? 'principal'}</small></div>
          <StatusChip tone={profile.entorno === 'Producción' ? 'warning' : 'info'} text={profile.entorno ?? 'Sin entorno'} />
          <span class="updated">{profile.actualizadoUtc.slice(0, 16).replace('T', ' ')}</span>
          <button class="button" type="button" onclick={() => { dispatch({ type: 'set-publication-profile', profile }); dispatch({ type: 'open-dialog', dialog: 'publish' }); }}><Icon name="upload" size={16} /> Usar</button>
          <button class="icon-button danger" type="button" aria-label={`Eliminar ${profile.nombre}`} onclick={() => remove(profile)}><Icon name="trash" size={17} /></button>
        </article>
      {/each}
      {#if profiles.length === 0}
        <p class="profile-empty">No hay perfiles locales para esta identidad. Crea uno después de revisar destino, compilación y exclusiones.</p>
      {/if}
    </div>
  </section>
  <section class="history-card">
    <header><h2>Historial</h2></header>
    {#if $appState.operations.length}
      {#each $appState.operations as operation}
        <div class="history-row"><Icon name={operation.state === 'completed' ? 'check' : operation.state === 'failed' ? 'error' : operation.state === 'unknown' ? 'warning' : 'clock'} size={18} /><span>{operation.target}</span><StatusChip tone={operation.state === 'completed' ? 'success' : operation.state === 'failed' ? 'danger' : operation.state === 'unknown' ? 'warning' : 'info'} text={operation.state === 'completed' ? 'Completado' : operation.state === 'failed' ? 'Fallido' : operation.state === 'unknown' ? 'Estado incierto' : 'En curso'} /><time>{operation.startedAt.slice(11, 16)}</time><button class="text-button" type="button" onclick={() => { dispatch({ type: 'set-active-operation', id: operation.id }); dispatch({ type: 'open-dialog', dialog: 'progress' }); }}>Abrir</button></div>
      {/each}
    {:else}
      <p class="history-empty">No hay operaciones restauradas para el contexto seleccionado.</p>
    {/if}
  </section>
</div>

<style>
  .publications-view {
    display: grid;
    gap: 16px;
  }
  .hero-card,
  .profile-card,
  .history-card {
    border: 1px solid var(--border-strong);
    border-radius: 10px;
    background: var(--surface);
  }
  .hero-card {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 28px;
    padding: 26px;
    background: linear-gradient(120deg, var(--surface), var(--selection));
  }
  .hero-card > div {
    display: grid;
    grid-template-columns: 50px 1fr;
    column-gap: 14px;
  }
  .hero-icon {
    grid-row: 1 / 3;
    display: grid;
    place-items: center;
    width: 50px;
    height: 50px;
    border-radius: 10px;
    background: var(--accent);
    color: white;
  }
  h2,
  h3 {
    margin: 0;
  }
  p {
    margin: 4px 0 0;
    color: var(--muted);
  }
  .profile-card > header,
  .history-card > header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 18px 22px;
    border-bottom: 1px solid var(--border);
  }
  .profile-row {
    min-height: 78px;
    display: grid;
    grid-template-columns: 42px minmax(220px, 1fr) auto 100px auto 38px;
    align-items: center;
    gap: 12px;
    padding: 10px 18px;
    border-bottom: 1px solid var(--row-border);
  }
  .profile-icon {
    display: grid;
    place-items: center;
    width: 42px;
    height: 42px;
    border-radius: 8px;
    background: var(--selection);
    color: var(--accent);
  }
  .profile-main h3 {
    font-size: 16px;
  }
  .profile-main p,
  .profile-main small {
    color: var(--muted);
  }
  .updated {
    color: var(--muted);
    font-size: 12px;
  }
  .history-row {
    display: grid;
    grid-template-columns: 24px 1fr auto 70px auto;
    align-items: center;
    gap: 12px;
    padding: 12px 18px;
    border-top: 1px solid var(--row-border);
  }
  .history-empty {
    padding: 28px;
    text-align: center;
  }
  .profile-empty {
    margin: 0;
    padding: 28px;
    text-align: center;
  }
  @media (max-width: 900px) {
    .profile-row {
      grid-template-columns: 42px 1fr auto;
    }
    .updated {
      display: none;
    }
    .hero-card {
      align-items: flex-start;
      flex-direction: column;
    }
  }
</style>
