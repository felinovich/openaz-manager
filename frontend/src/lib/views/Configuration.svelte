<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { appState, dispatch } from '$lib/state/app';

  interface Setting {
    name: string;
    value: string;
    secret: boolean;
    slot: boolean;
  }
  const demoSettings: Setting[] = [
    { name: 'ASPNETCORE_ENVIRONMENT', value: 'Production', secret: false, slot: false },
    { name: 'DATABASE_HOST', value: 'amaalquilar-db.postgres.database.azure.com', secret: false, slot: true },
    { name: 'ConnectionStrings__Default', value: '••••••••••••••••', secret: true, slot: true },
    { name: 'FEATURE_UPLOADS', value: 'true', secret: false, slot: false }
  ];
  let settings: Setting[] = structuredClone(demoSettings);
  let revealed: Record<string, boolean> = {};
  let query = '';
  let editRow: string | null = null;

  $: if ($appState.environment.mode !== 'demo') settings = [];
  $: filtered = settings.filter((setting) => setting.name.toLowerCase().includes(query.toLowerCase()));

  function display(setting: Setting): string {
    return setting.secret && !revealed[setting.name] ? '••••••••••••••••' : setting.value;
  }

  function save(setting: Setting): void {
    editRow = null;
    dispatch({ type: 'set-message', message: `${setting.name} se guardó en el formulario local. La aplicación se aplicará mediante una acción explícita en Go.` });
  }
</script>

<section class="configuration">
  <header class="section-header">
    <div><h2>Variables de aplicación</h2><p>Los valores secretos permanecen ocultos. Los cambios requieren confirmación antes de aplicarse.</p></div>
    <div class="section-actions">
      <button class="button" type="button" onclick={() => dispatch({ type: 'set-message', message: 'Se prepararía una importación .env sin ejecutar su contenido.' })}><Icon name="upload" size={17} /> Importar .env</button>
      <button class="button" type="button" onclick={() => dispatch({ type: 'set-message', message: 'La exportación omite los valores secretos.' })}><Icon name="download" size={17} /> Exportar</button>
      <button class="button primary" type="button" onclick={() => settings = [...settings, { name: 'NUEVA_VARIABLE', value: '', secret: false, slot: false }]}><Icon name="plus" size={17} /> Agregar</button>
    </div>
  </header>
  <div class="filter-row">
    <label><Icon name="search" size={17} /><input aria-label="Filtrar configuración" placeholder="Filtrar por nombre…" bind:value={query} /></label>
    <span>{filtered.length} valores</span>
  </div>
  <div class="settings-table" role="table" aria-label="Configuración de la aplicación">
    <div class="settings-row settings-head" role="row"><span>Nombre</span><span>Valor</span><span>Configuración de ranura</span><span>Acciones</span></div>
    {#each filtered as setting}
      <div class="settings-row" role="row">
        <strong>{setting.name}</strong>
        <div class="value-cell">
          <span>{display(setting)}</span>
          {#if setting.secret}<button class="icon-button" type="button" aria-label={revealed[setting.name] ? `Ocultar ${setting.name}` : `Mostrar ${setting.name}`} onclick={() => revealed = { ...revealed, [setting.name]: !revealed[setting.name] }}><Icon name={revealed[setting.name] ? 'eye-off' : 'eye'} size={17} /></button>{/if}
          {#if editRow === setting.name}<input aria-label={`Editar ${setting.name}`} bind:value={setting.value} /><button class="icon-button" type="button" aria-label="Guardar" onclick={() => save(setting)}><Icon name="check" size={16} /></button>{/if}
        </div>
        <label class="switch-label"><input type="checkbox" bind:checked={setting.slot} /> <span class="sr-only">Mantener por ranura</span>{setting.slot ? 'Sí' : 'No'}</label>
        <div class="row-actions">
          <button class="icon-button" type="button" aria-label={`Editar ${setting.name}`} onclick={() => editRow = editRow === setting.name ? null : setting.name}><Icon name="edit" size={17} /></button>
          <button class="icon-button danger" type="button" aria-label={`Eliminar ${setting.name}`} onclick={() => dispatch({ type: 'open-dialog', dialog: 'confirm' })}><Icon name="trash" size={17} /></button>
        </div>
      </div>
    {/each}
    {#if filtered.length === 0}
      <div class="settings-empty"><Icon name="info" size={18} /><span>No hay configuración cargada. Selecciona un recurso y comprueba sus permisos antes de editar.</span></div>
    {/if}
  </div>
  <aside class="warning-note"><Icon name="warning" size={18} /><span>Aplicar cambios puede reiniciar la aplicación. Se mostrará el impacto y la lista exacta antes de confirmar.</span></aside>
</section>

<style>
  .configuration {
    overflow: hidden;
    border: 1px solid var(--border-strong);
    border-radius: 10px;
    background: var(--surface);
  }
  .section-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 22px;
  }
  h2 {
    margin: 0;
    font-size: 20px;
  }
  p {
    margin: 4px 0 0;
    color: var(--muted);
    font-size: 13px;
  }
  .section-actions {
    display: flex;
    gap: 7px;
  }
  .filter-row {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 10px 22px;
    border-top: 1px solid var(--border);
    border-bottom: 1px solid var(--border);
    background: var(--surface-muted);
  }
  .filter-row label {
    width: min(420px, 100%);
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .filter-row input {
    flex: 1;
  }
  .filter-row span {
    margin-left: auto;
    color: var(--muted);
    font-size: 12px;
  }
  .settings-row {
    display: grid;
    grid-template-columns: 1.25fr 1.5fr 170px 82px;
    align-items: center;
    min-height: 48px;
    padding: 0 18px;
    border-bottom: 1px solid var(--row-border);
  }
  .settings-head {
    min-height: 36px;
    color: var(--muted);
    font-size: 12px;
    font-weight: 750;
  }
  .value-cell {
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 4px;
  }
  .value-cell > span {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .value-cell input {
    min-width: 100px;
  }
  .switch-label {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .row-actions {
    display: flex;
  }
  .warning-note {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 16px;
    padding: 12px;
    border: 1px solid #e5b637;
    border-radius: 6px;
    background: var(--warning-bg);
    color: var(--warning-text);
    font-size: 13px;
  }
  .settings-empty {
    min-height: 120px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    color: var(--muted);
  }
  @media (max-width: 1080px) {
    .section-header {
      align-items: flex-start;
      flex-direction: column;
    }
    .settings-row {
      grid-template-columns: 1.2fr 1fr 140px 72px;
    }
  }
  @media (max-width: 760px) {
    .section-actions {
      flex-wrap: wrap;
    }
    .settings-row {
      grid-template-columns: 1fr;
      gap: 7px;
      padding: 12px 18px;
    }
    .settings-head {
      display: none;
    }
  }
</style>
