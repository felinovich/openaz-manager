<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { appState, dispatch } from '#lib/state/app';
  import type { OpenAzClient, ResourceContext, ResourceFamily } from '#lib/client/types';

  export let client: OpenAzClient;
  interface FamilyOption {
    family: ResourceFamily;
    icon: string;
    description: string;
    available?: boolean;
  }
  const families: FamilyOption[] = [
    { family: 'App Services', icon: 'globe', description: 'Aplicación web, API o sitio estático' },
    { family: 'Functions', icon: 'bolt', description: 'Código por eventos o HTTP' },
    { family: 'Container Apps', icon: 'server', description: 'Contenedor y revisiones' },
    { family: 'Máquinas virtuales', icon: 'server', description: 'Windows o Linux con red' },
    { family: 'Bases de datos', icon: 'database', description: 'No disponible: falta una entrega segura de contraseña de una sola vez.', available: false },
    { family: 'Almacenamiento', icon: 'folder', description: 'Blob Storage y Azure Files' },
    { family: 'Redes', icon: 'network', description: 'VNet, IP y seguridad' },
    { family: 'Key Vault', icon: 'key', description: 'Secretos, claves y certificados' }
  ];
  let family: ResourceFamily | null = null;
  let name = '';
  let group = $appState.resources[0]?.resourceGroup ?? '';
  let location = $appState.resources[0]?.location ?? 'westeurope';
  let plan = '';
  let runtime = 'NODE:22-lts';
  let functionRuntime = 'node';
  let storage = '';
  let environment = '';
  let image = '';
  let databaseEngine: 'postgresql' | 'mysql' = 'postgresql';
  let databaseCapacity = '2-vcore-general-purpose';
  let vmImage = 'Ubuntu2404';
  let vmSize = 'Standard_B2s';
<<<<<<< HEAD
=======
  let vmAdminUser = 'openazadmin';
  let vmSshPublicKey = '';
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
  let redundancy = 'Standard_LRS';
  let addressPrefix = '10.0.0.0/16';
  let reviewed = false;
  let confirmationPhrase = '';
  let busy = false;
  $: validName = /^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$/.test(name);
  $: expectedPhrase = `CREAR ${name}`;
  $: validContract =
    (family !== 'App Services' || (Boolean(plan.trim()) && Boolean(runtime.trim()))) &&
    (family !== 'Functions' || (Boolean(storage.trim()) && Boolean(functionRuntime.trim()))) &&
    (family !== 'Container Apps' || (Boolean(environment.trim()) && Boolean(image.trim()))) &&
<<<<<<< HEAD
    (family !== 'Máquinas virtuales' || (Boolean(vmImage.trim()) && Boolean(vmSize.trim()))) &&
=======
    (family !== 'Máquinas virtuales' || (Boolean(vmImage.trim()) && Boolean(vmSize.trim()) && Boolean(vmAdminUser.trim()) && /^(ssh-ed25519|ssh-rsa|ecdsa-sha2-)/.test(vmSshPublicKey.trim()))) &&
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
    Boolean(group.trim() && location.trim());

  async function create(): Promise<void> {
    if (!family || !validName || !reviewed || busy || !$appState.environment.subscriptionId) return;
    const types: Partial<Record<ResourceFamily, string>> = {
      'App Services': 'Microsoft.Web/sites',
      Functions: 'Microsoft.Web/sites/functionapp',
      'Container Apps': 'Microsoft.App/containerApps',
      'Máquinas virtuales': 'Microsoft.Compute/virtualMachines',
      'Bases de datos': databaseEngine === 'mysql'
        ? 'Microsoft.DBforMySQL/flexibleServers'
        : 'Microsoft.DBforPostgreSQL/flexibleServers',
      Almacenamiento: 'Microsoft.Storage/storageAccounts',
      Redes: 'Microsoft.Network/virtualNetworks',
      'Key Vault': 'Microsoft.KeyVault/vaults'
    };
    const families: Partial<Record<ResourceFamily, string>> = {
      'App Services': 'appservice',
      Functions: 'functions',
      'Container Apps': 'containerapps',
      'Máquinas virtuales': 'vm',
      'Bases de datos': 'databases',
      Almacenamiento: 'storage',
      Redes: 'network',
      'Key Vault': 'keyvault'
    };
    const type = types[family];
    const adapter = families[family];
    if (!type || !adapter) return;
    const context: ResourceContext = {
      account: $appState.environment.account ?? '',
      tenant: $appState.environment.tenant ?? '',
      subscription: $appState.environment.subscription ?? '',
      subscriptionId: $appState.environment.subscriptionId,
      resourceGroup: group,
      resourceId: `/subscriptions/${$appState.environment.subscriptionId}/resourceGroups/${group}/providers/${type}/${name}`,
      environment: $appState.resources[0]?.environment ?? 'Sin especificar'
    };
    const payload: Record<string, string | number | boolean> = {
      type,
      family: adapter,
      location,
      confirmationPhrase
    };
    if (family === 'App Services') Object.assign(payload, { plan, runtime });
    if (family === 'Functions') Object.assign(payload, { 'storage-account': storage, runtime: functionRuntime });
    if (family === 'Container Apps') Object.assign(payload, { environment, image });
    if (family === 'Bases de datos') Object.assign(payload, { engine: databaseEngine, capacity: databaseCapacity });
<<<<<<< HEAD
    if (family === 'Máquinas virtuales') Object.assign(payload, { image: vmImage, size: vmSize });
=======
    if (family === 'Máquinas virtuales') Object.assign(payload, {
      image: vmImage, size: vmSize, 'admin-username': vmAdminUser,
      'ssh-key-values': vmSshPublicKey
    });
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
    if (family === 'Almacenamiento') Object.assign(payload, { sku: redundancy });
    if (family === 'Redes') Object.assign(payload, { 'address-prefix': addressPrefix });
    busy = true;
    try {
      const operation = await client.runOperation({ kind: 'create', context, payload });
      dispatch({ type: 'add-operation', operation });
      dispatch({ type: 'select-panel', tab: 'Operaciones' });
      dispatch({ type: 'close-dialog' });
      dispatch({ type: 'set-message', message: `Creación iniciada para ${name}; el resultado se comprobará desde Azure.` });
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'CREACION_NO_INICIADA',
          message: 'No se pudo preparar la creación del recurso.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    } finally {
      busy = false;
    }
  }
</script>

<Modal title="Crear recurso" eyebrow={family ? `Familia · ${family}` : 'Elige una familia'} onclose={() => dispatch({ type: 'close-dialog' })}>
  {#if !family}
    <div class="family-grid">
      {#each families as option}
        <button type="button" disabled={option.available === false} title={option.available === false ? option.description : undefined} onclick={() => family = option.family}><span><Icon name={option.icon} size={25} /></span><strong>{option.family}</strong><small>{option.description}</small></button>
      {/each}
    </div>
  {:else}
    <div class="create-form">
      <button class="text-button" type="button" onclick={() => family = null}><Icon name="chevron-right" size={16} /> Cambiar familia</button>
      <div class="form-grid">
        <label class="full">Nombre<input data-autofocus bind:value={name} aria-describedby="name-hint" placeholder="nombre-del-recurso" /> <small id="name-hint" class:error={!validName && name.length > 0}>Entre 3 y 50 caracteres: minúsculas, números y guiones.</small></label>
        <label>Grupo de recursos<input bind:value={group} placeholder="rg-existente" /></label>
        <label>Región<input bind:value={location} placeholder="westeurope" /></label>
        <label>Cuenta<input disabled value={$appState.environment.account ?? 'Sin sesión'} /></label>
        <label>Suscripción<input disabled value={$appState.environment.subscription ?? 'Sin suscripción'} /></label>
      </div>
      {#if family === 'App Services'}
        <div class="form-grid"><label>Plan de App Service existente<input bind:value={plan} placeholder="Nombre o ID del plan" required /></label><label>Runtime<select bind:value={runtime}><option>NODE:22-lts</option><option>DOTNETCORE:9.0</option><option>PYTHON:3.13</option></select></label></div>
      {:else if family === 'Functions'}
        <div class="form-grid"><label>Cuenta de almacenamiento existente<input bind:value={storage} placeholder="st..." required /></label><label>Runtime<select bind:value={functionRuntime}><option value="node">Node.js</option><option value="dotnet-isolated">.NET aislado</option><option value="python">Python</option></select></label></div>
      {:else if family === 'Bases de datos'}
        <div class="form-grid"><label>Motor<select bind:value={databaseEngine}><option value="postgresql">PostgreSQL Flexible Server</option><option value="mysql">MySQL Flexible Server</option></select></label><label>Capacidad<select bind:value={databaseCapacity}><option value="2-vcore-general-purpose">2 vCore · General Purpose</option><option value="4-vcore-general-purpose">4 vCore · General Purpose</option></select></label></div>
      {:else if family === 'Container Apps'}
        <div class="form-grid"><label>Entorno existente<input bind:value={environment} placeholder="Nombre del entorno" required /></label><label>Imagen<input bind:value={image} placeholder="registro/imagen:etiqueta" required /></label></div>
      {:else if family === 'Máquinas virtuales'}
<<<<<<< HEAD
        <div class="form-grid"><label>Imagen<select bind:value={vmImage}><option value="Ubuntu2404">Ubuntu 24.04 LTS</option><option value="Ubuntu2204">Ubuntu 22.04 LTS</option></select></label><label>Tamaño<select bind:value={vmSize}><option>Standard_B2s</option><option>Standard_D2s_v5</option></select></label></div>
=======
        <div class="form-grid"><label>Imagen<select bind:value={vmImage}><option value="Ubuntu2404">Ubuntu 24.04 LTS</option><option value="Ubuntu2204">Ubuntu 22.04 LTS</option></select></label><label>Tamaño<select bind:value={vmSize}><option>Standard_B2s</option><option>Standard_D2s_v5</option></select></label><label>Usuario administrador<input bind:value={vmAdminUser} autocomplete="username" required /></label><label>Clave pública SSH<textarea bind:value={vmSshPublicKey} placeholder="ssh-ed25519 AAAA… nombre" required></textarea><small>Solo se acepta una clave pública proporcionada explícitamente. OpenAz no genera ni conserva claves privadas.</small></label></div>
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
      {:else if family === 'Almacenamiento'}
        <div class="form-grid"><label>SKU<select bind:value={redundancy}><option>Standard_LRS</option><option>Standard_ZRS</option><option>Standard_GRS</option></select></label><label>Acceso<select><option>Privado por defecto; ajustar después</option></select></label></div>
      {:else if family === 'Redes'}
        <div class="form-grid"><label>Prefijo de direcciones<input bind:value={addressPrefix} placeholder="10.0.0.0/16" /></label><label>Región<input bind:value={location} /></label></div>
      {/if}
      <div class="impact-card"><Icon name="info" size={22} /><div><strong>Resumen de impacto</strong><p>Se preparará 1 recurso {family} en {group}, suscripción «{$appState.environment.subscription}». Antes de crear se volverá a comprobar permisos, región, plan y costo estimado.</p></div></div>
      <label class="checkbox-row"><input type="checkbox" bind:checked={reviewed} /> He revisado cuenta, suscripción, grupo, nombre, región y entorno.</label>
      <label>Confirmación reforzada<input bind:value={confirmationPhrase} placeholder={expectedPhrase} /><small>La creación del recurso no tiene aún un entorno de Azure clasificable.</small></label>
    </div>
  {/if}
  <div slot="footer"><button class="button" type="button" onclick={() => dispatch({ type: 'close-dialog' })}>Cancelar</button>{#if family}<button class="button primary" type="button" disabled={!validName || !validContract || !reviewed || busy || confirmationPhrase !== expectedPhrase} onclick={create}>{busy ? 'Creando…' : 'Revisar y crear'}</button>{/if}</div>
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
