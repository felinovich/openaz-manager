<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '#lib/components/Icon.svelte';
  import { appState, dispatch, resourceContext, selectedResource } from '#lib/state/app';
  import type { AppSetting, OpenAzClient } from '#lib/client/types';

  interface Setting {
    name: string;
    value: string;
    secret: boolean;
    slot: boolean;
    isNew?: boolean;
  }

  export let client: OpenAzClient;
  let settings: Setting[] = [];
  let changes: Record<string, string> = {};
  let deleted: string[] = [];
  let slotChanges: Record<string, boolean> = {};
  let revealed: Record<string, boolean> = {};
  let query = '';
  let editRow: string | null = null;
  let loading = false;
  let applying = false;
  let reviewed = false;
  let productionPhrase = '';
  let loadedResource = '';

  $: filtered = settings.filter((setting) => setting.name.toLowerCase().includes(query.toLowerCase()));
  $: reinforced = $selectedResource?.environment === 'Producción' || $selectedResource?.environment === 'Sin especificar';
  $: expectedPhrase = `APLICAR ${$selectedResource?.name ?? ''}`;
  $: if ($selectedResource?.id && $selectedResource.id !== loadedResource) {
    loadedResource = $selectedResource.id;
    void load();
  }

  async function load(): Promise<void> {
    if (!$selectedResource) return;
    loading = true;
    try {
      const values = await client.listAppSettings(resourceContext($selectedResource));
      settings = values.map(toSetting);
      changes = {};
      deleted = [];
      slotChanges = {};
      reviewed = false;
    } catch (error) {
      settings = [];
      dispatch({
        type: 'set-error',
        error: {
          code: 'CONFIGURACION_NO_DISPONIBLE',
          message: 'No se pudo leer la configuración de la aplicación.',
          detail: error instanceof Error ? error.message : String(error),
          retry: load
        }
      });
    } finally {
      loading = false;
    }
  }

  function toSetting(setting: AppSetting): Setting {
    return {
      name: setting.name,
      value: setting.value,
      secret: setting.secret,
      slot: setting.slotSetting ?? false
    };
  }

  function display(setting: Setting): string {
    return setting.secret && !revealed[setting.name] ? '••••••••••••••••' : setting.value;
  }

  function save(setting: Setting): void {
    editRow = null;
    setting.isNew = false;
    changes = { ...changes, [setting.name]: setting.value };
    reviewed = false;
  }

  function remove(name: string): void {
    settings = settings.filter((setting) => setting.name !== name);
    deleted = [...deleted.filter((item) => item !== name), name];
    const { [name]: _omitido, ...restante } = changes;
    changes = restante;
    reviewed = false;
  }

  function add(): void {
    const base = 'NUEVA_VARIABLE';
    let name = base;
    let index = 2;
    while (settings.some((setting) => setting.name === name)) name = `${base}_${index++}`;
    settings = [...settings, { name, value: '', secret: false, slot: false, isNew: true }];
    editRow = name;
  }

  async function apply(): Promise<void> {
    if (!$selectedResource || !reviewed || applying) return;
    applying = true;
    try {
      const values = await client.updateAppSettings({
        context: resourceContext($selectedResource),
        changes,
        deleted,
        slotSettings: slotChanges,
        productionPhrase
      });
      settings = values.map(toSetting);
      changes = {};
      deleted = [];
      slotChanges = {};
      productionPhrase = '';
      dispatch({ type: 'set-message', message: 'Configuración aplicada y verificada en Azure.' });
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'CONFIGURACION_NO_APLICADA',
          message: 'No se pudo aplicar la configuración.',
          detail: error instanceof Error ? error.message : String(error),
          retry: apply
        }
      });
    } finally {
      applying = false;
    }
  }

  function importEnv(event: Event): void {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    void file.text().then((text) => {
      const next = { ...changes };
      for (const line of text.split(/\r?\n/)) {
        const trimmed = line.trim();
        if (!trimmed || trimmed.startsWith('#')) continue;
        const equals = trimmed.indexOf('=');
        if (equals <= 0) continue;
        const name = trimmed.slice(0, equals).trim();
        const value = trimmed.slice(equals + 1);
        if (!/^[A-Za-z_][A-Za-z0-9_.-]*$/.test(name)) continue;
        next[name] = value;
      }
      changes = next;
      for (const [name, value] of Object.entries(next)) {
        const current = settings.find((setting) => setting.name === name);
        if (current) current.value = value;
        else settings = [...settings, { name, value, secret: /secret|token|password|key|connection/i.test(name), slot: false }];
      }
      settings = [...settings];
      dispatch({ type: 'set-message', message: 'Archivo .env leído localmente. No se aplicó ningún cambio todavía.' });
    });
    input.value = '';
  }

  function exportSafe(): void {
    const text = settings
      .filter((setting) => !setting.secret && !deleted.includes(setting.name))
      .map((setting) => `${setting.name}=${setting.value}`)
      .join('\n');
    const url = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = 'openaz-configuracion-sin-secretos.env';
    link.click();
    URL.revokeObjectURL(url);
  }

  onMount(() => {
    void load();
  });
</script>

<section class="configuration">
  <header class="section-header">
    <div><h2>Variables de aplicación</h2><p>Los valores secretos permanecen ocultos. Los cambios requieren confirmación antes de aplicarse.</p></div>
    <div class="section-actions">
      <label class="button import-button"><Icon name="upload" size={17} /> Importar .env<input type="file" accept=".env,text/plain" onchange={importEnv} /></label>
      <button class="button" type="button" onclick={exportSafe}><Icon name="download" size={17} /> Exportar sin secretos</button>
      <button class="button primary" type="button" onclick={add}><Icon name="plus" size={17} /> Agregar</button>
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
        {#if setting.isNew}
          <input aria-label="Nombre de la nueva variable" bind:value={setting.name} />
        {:else}
          <strong>{setting.name}</strong>
        {/if}
        <div class="value-cell">
          <span>{display(setting)}</span>
          {#if setting.secret}<button class="icon-button" type="button" aria-label={revealed[setting.name] ? `Ocultar ${setting.name}` : `Mostrar ${setting.name}`} onclick={() => revealed = { ...revealed, [setting.name]: !revealed[setting.name] }}><Icon name={revealed[setting.name] ? 'eye-off' : 'eye'} size={17} /></button>{/if}
          {#if editRow === setting.name}<input aria-label={`Editar ${setting.name}`} bind:value={setting.value} /><button class="icon-button" type="button" aria-label="Guardar" onclick={() => save(setting)}><Icon name="check" size={16} /></button>{/if}
        </div>
        <label class="switch-label"><input type="checkbox" checked={setting.slot} onchange={(event) => { setting.slot = event.currentTarget.checked; slotChanges = { ...slotChanges, [setting.name]: setting.slot }; reviewed = false; }} /> <span class="sr-only">Mantener por ranura</span>{setting.slot ? 'Sí' : 'No'}</label>
        <div class="row-actions">
          <button class="icon-button" type="button" aria-label={`Editar ${setting.name}`} onclick={() => editRow = editRow === setting.name ? null : setting.name}><Icon name="edit" size={17} /></button>
          <button class="icon-button danger" type="button" aria-label={`Eliminar ${setting.name}`} onclick={() => remove(setting.name)}><Icon name="trash" size={17} /></button>
        </div>
      </div>
    {/each}
    {#if filtered.length === 0}
      <div class="settings-empty"><Icon name="info" size={18} /><span>No hay configuración cargada. Selecciona un recurso y comprueba sus permisos antes de editar.</span></div>
    {/if}
  </div>
  <aside class="warning-note"><Icon name="warning" size={18} /><div><span>Aplicar cambios puede reiniciar la aplicación. Cambios pendientes: {Object.keys(changes).length + deleted.length + Object.keys(slotChanges).length}.</span><label><input type="checkbox" bind:checked={reviewed} /> He revisado la lista completa de cambios.</label>{#if reinforced}<label>Confirmación reforzada<input bind:value={productionPhrase} placeholder={expectedPhrase} /></label>{/if}<button class="button primary" type="button" disabled={!reviewed || applying || (reinforced && productionPhrase !== expectedPhrase) || Object.keys(changes).length + deleted.length + Object.keys(slotChanges).length === 0} onclick={apply}>{applying ? 'Aplicando…' : 'Aplicar cambios'}</button></div></aside>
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
  .warning-note > div {
    display: grid;
    gap: 9px;
  }
  .warning-note label {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .import-button {
    position: relative;
    cursor: pointer;
  }
  .import-button input {
    position: absolute;
    width: 1px;
    height: 1px;
    opacity: 0;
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
