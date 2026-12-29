<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { appState, dispatch } from '$lib/state/app';
  import type { ResourceFamily } from '$lib/client/types';

  interface FamilyOption {
    family: ResourceFamily;
    icon: string;
    description: string;
  }
  const families: FamilyOption[] = [
    { family: 'App Services', icon: 'globe', description: 'Aplicación web, API o sitio estático' },
    { family: 'Functions', icon: 'bolt', description: 'Código por eventos o HTTP' },
    { family: 'Container Apps', icon: 'server', description: 'Contenedor y revisiones' },
    { family: 'Máquinas virtuales', icon: 'server', description: 'Windows o Linux con red' },
    { family: 'Bases de datos', icon: 'database', description: 'Azure SQL, PostgreSQL o MySQL' },
    { family: 'Almacenamiento', icon: 'folder', description: 'Blob Storage y Azure Files' },
    { family: 'Redes', icon: 'network', description: 'VNet, IP y seguridad' },
    { family: 'Key Vault', icon: 'key', description: 'Secretos, claves y certificados' }
  ];
  let family: ResourceFamily | null = null;
  let name = '';
  let group = 'rg-amaalquilar';
  let location = 'Oeste de Europa';
  let reviewed = false;
  $: validName = /^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$/.test(name);

  function create(): void {
    if (!family || !validName || !reviewed) return;
    dispatch({ type: 'set-message', message: `${name}: formulario preparado. En modo local no se crea infraestructura en Azure.` });
    dispatch({ type: 'close-dialog' });
  }
</script>

<Modal title="Crear recurso" eyebrow={family ? `Familia · ${family}` : 'Elige una familia'} onclose={() => dispatch({ type: 'close-dialog' })}>
  {#if !family}
    <div class="family-grid">
      {#each families as option}
        <button type="button" onclick={() => family = option.family}><span><Icon name={option.icon} size={25} /></span><strong>{option.family}</strong><small>{option.description}</small></button>
      {/each}
    </div>
  {:else}
    <div class="create-form">
      <button class="text-button" type="button" onclick={() => family = null}><Icon name="chevron-right" size={16} /> Cambiar familia</button>
      <div class="form-grid">
        <label class="full">Nombre<input data-autofocus bind:value={name} aria-describedby="name-hint" placeholder="nombre-del-recurso" /> <small id="name-hint" class:error={!validName && name.length > 0}>Entre 3 y 50 caracteres: minúsculas, números y guiones.</small></label>
        <label>Grupo de recursos<select bind:value={group}><option>rg-amaalquilar</option><option>rg-administracion</option><option value="new">Crear grupo nuevo…</option></select></label>
        <label>Región<select bind:value={location}><option>Oeste de Europa</option><option>Este de EE. UU.</option><option>Centro de Suecia</option></select></label>
        <label>Cuenta<input disabled value={$appState.environment.account ?? 'Sin sesión'} /></label>
        <label>Suscripción<input disabled value={$appState.environment.subscription ?? 'Sin suscripción'} /></label>
      </div>
      {#if family === 'App Services' || family === 'Functions'}
        <div class="form-grid"><label>Plan<select><option>Crear plan Linux Premium v3</option><option>Basic B1 existente</option></select></label><label>Versión<select><option>Node.js 22</option><option>.NET 9</option><option>Python 3.13</option><option>Go en contenedor</option></select></label></div>
      {:else if family === 'Bases de datos'}
        <div class="form-grid"><label>Motor<select><option>PostgreSQL Flexible Server</option><option>MySQL Flexible Server</option><option>Azure SQL Database</option></select></label><label>Capacidad<select><option>2 vCore · General Purpose</option><option>4 vCore · General Purpose</option></select></label></div>
      {:else if family === 'Container Apps'}
        <div class="form-grid"><label>Entorno<select><option>Crear entorno Container Apps</option><option>entorno-compartido</option></select></label><label>Puerto<input value="8080" inputmode="numeric" /></label></div>
      {:else if family === 'Máquinas virtuales'}
        <div class="form-grid"><label>Imagen<select><option>Ubuntu 24.04 LTS</option><option>Windows Server 2025</option></select></label><label>Tamaño<select><option>Standard_B2s</option><option>Standard_D2s_v5</option></select></label></div>
      {:else if family === 'Almacenamiento'}
        <div class="form-grid"><label>Redundancia<select><option>LRS</option><option>ZRS</option><option>GRS</option></select></label><label>Nivel<select><option>Hot</option><option>Cool</option></select></label></div>
      {/if}
      <div class="impact-card"><Icon name="info" size={22} /><div><strong>Resumen de impacto</strong><p>Se preparará 1 recurso {family} en {group}, suscripción «{$appState.environment.subscription}». Antes de crear se volverá a comprobar permisos, región, plan y costo estimado.</p></div></div>
      <label class="checkbox-row"><input type="checkbox" bind:checked={reviewed} /> He revisado cuenta, suscripción, grupo, nombre, región y entorno.</label>
    </div>
  {/if}
  <div slot="footer"><button class="button" type="button" onclick={() => dispatch({ type: 'close-dialog' })}>Cancelar</button>{#if family}<button class="button primary" type="button" disabled={!validName || !reviewed} onclick={create}>Revisar y crear</button>{/if}</div>
</Modal>

<style>
  .family-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
  .family-grid button {
    display: grid;
    grid-template-columns: 44px 1fr;
    gap: 1px 10px;
    padding: 14px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .family-grid button:hover {
    border-color: var(--accent);
    background: var(--selection);
  }
  .family-grid button > span {
    grid-row: 1 / 3;
    display: grid;
    place-items: center;
    width: 42px;
    height: 42px;
    border-radius: 8px;
    background: var(--selection);
    color: var(--accent);
  }
  small {
    color: var(--muted);
  }
  .create-form {
    display: grid;
    gap: 18px;
  }
  .form-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 14px;
  }
  label {
    display: grid;
    gap: 6px;
    color: var(--muted);
    font-size: 13px;
  }
  label.full {
    grid-column: 1 / -1;
  }
  label small.error {
    color: var(--danger);
  }
  .impact-card {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 14px;
    border: 1px solid #a9c8f6;
    border-radius: 8px;
    background: var(--selection);
  }
  .impact-card p {
    margin: 3px 0 0;
    color: var(--muted);
    font-size: 13px;
  }
  .checkbox-row {
    grid-template-columns: auto 1fr;
    align-items: center;
  }
  @media (max-width: 620px) {
    .family-grid,
    .form-grid {
      grid-template-columns: 1fr;
    }
    label.full {
      grid-column: auto;
    }
  }
</style>
