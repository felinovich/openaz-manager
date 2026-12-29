<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { appState, dispatch, selectedResource, resourceContext } from '#lib/state/app';
  import type { OpenAzClient, PublicationRequest } from '#lib/client/types';

  export let client: OpenAzClient;
  let step = 1;
  let projectPath = client.mode === 'demo' ? '~/Proyectos/amaalquilar-api' : '';
  let technology = 'Go';
  let buildCommand = client.mode === 'demo' ? 'go build ./cmd/api' : '';
  let profile = 'API Producción';
  let verify = true;
  let verificationPath = '/salud';
  let reviewed = false;
  let busy = false;
  const steps = ['Proyecto', 'Destino', 'Compilación', 'Revisión'];

  function next(): void {
    step = Math.min(4, step + 1);
  }

  async function publish(): Promise<void> {
    if (!$selectedResource || !reviewed || busy) return;
    busy = true;
    try {
      const request: PublicationRequest = {
        context: resourceContext($selectedResource),
        profile,
        projectPath,
        language: technology,
        target: $selectedResource.name,
        buildCommand,
        verify,
        verificationPath
      };
      const operation = await client.startPublication(request);
      dispatch({ type: 'add-operation', operation });
      dispatch({ type: 'open-dialog', dialog: 'progress' });
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'PUBLICACION_NO_INICIADA',
          message: 'No se pudo iniciar la publicación.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    } finally {
      busy = false;
    }
  }
</script>

<Modal title="Publicar proyecto" eyebrow={$selectedResource?.name} wide onclose={() => dispatch({ type: 'close-dialog' })}>
  <div class="steps" aria-label={`Paso ${step} de 4`}>
    {#each steps as item, index}
      <div class:active={index + 1 === step} class:done={index + 1 < step} class="step"><span>{#if index + 1 < step}<Icon name="check" size={18} />{:else}{index + 1}{/if}</span><strong>{item}</strong></div>
    {/each}
  </div>
  <div class="wizard-body">
    {#if step === 1}
      <section><h3>Proyecto local</h3><p>La carpeta se inspecciona sin ejecutar código. No se incluirán credenciales, `.env`, `.git` ni resultados anteriores.</p><div class="folder-select"><Icon name="folder" size={25} /><label>Carpeta o paquete<input data-autofocus bind:value={projectPath} /></label><button class="button" type="button" onclick={() => dispatch({ type: 'set-message', message: 'En la instalación, este botón solicitará una carpeta mediante Wails.' })}>Elegir…</button></div><div class="form-grid"><label>Tecnología<select bind:value={technology}><option>Go</option><option>.NET</option><option>Node.js</option><option>SvelteKit estático</option><option>Python</option><option>Java</option><option>Docker</option></select></label><label>Subproyecto<select><option>cmd/api</option><option>Raíz del repositorio</option></select></label></div><div class="detected"><Icon name="check" size={18} /><span>Detectado `go.mod`; salida prevista: paquete ZIP de Linux amd64.</span></div></section>
    {:else if step === 2}
      <section><h3>Destino y entorno</h3><p>La identidad, suscripción, ranura y compatibilidad se vuelven a validar al iniciar.</p><div class="form-grid"><label>Cuenta<input disabled value={$appState.environment.account ?? ''} /></label><label>Suscripción<input disabled value={$appState.environment.subscription ?? ''} /></label><label>Grupo<input disabled value={$selectedResource?.resourceGroup ?? ''} /></label><label>Servicio<select><option>{$selectedResource?.name ?? ''}</option></select></label><label>Ranura<select><option>Producción · principal</option><option>pruebas</option></select></label><label>Entorno<select><option>Producción</option><option>Pruebas</option></select></label></div><div class="warning-note"><Icon name="warning" size={18} /> El destino es Producción. Esta acción sustituirá la versión activa.</div></section>
    {:else if step === 3}
      <section><h3>Compilación</h3><p>Revisa los argumentos; se entregarán como un contrato tipado, no como una consola del navegador.</p><label>Orden de compilación<input bind:value={buildCommand} /></label><div class="form-grid"><label>Plataforma<select><option>Linux</option></select></label><label>Arquitectura<select><option>amd64</option><option>arm64</option></select></label><label>Directorio de trabajo<input value={projectPath} /></label><label>Salida<input value="frontend/build y bin/api" /></label></div><div class="manifest"><div><span>Manifiesto previsto</span><strong>24 MB</strong></div><code>bin/api<br />web/static/**<br />config/compat.json</code><small>Excluido: .git, .env*, node_modules, credenciales, *.log</small></div></section>
    {:else}
      <section><h3>Resumen de publicación</h3><div class="review-cards"><article><span class="card-icon"><Icon name="folder" size={27} /></span><h4>Proyecto local</h4><strong>{technology} · {projectPath}</strong><p>Linux / amd64</p></article><article><span class="card-icon"><Icon name="globe" size={27} /></span><h4>Destino en Azure</h4><strong>{$selectedResource?.name}</strong><a href={$selectedResource?.url} target="_blank" rel="noreferrer">{$selectedResource?.url ?? 'URL no disponible'}</a><p>{$appState.environment.subscription} · {$selectedResource?.resourceGroup}</p></article></div><label>Verificación <select bind:value={verificationPath}><option>/salud</option><option>/health</option><option>/</option></select></label><div class="review-options"><label><input type="checkbox" bind:checked={verify} /> Verificar {verificationPath} después de publicar</label><label><input type="checkbox" bind:checked={reviewed} /> He revisado origen, destino, contexto y reemplazo de Producción.</label><label class="profile-field">Guardar como perfil<input bind:value={profile} /></label></div><div class="warning-note"><Icon name="warning" size={20} /> Vas a reemplazar la versión activa en producción. La operación no es reversible sin una versión válida anterior.</div></section>
    {/if}
  </div>
  <div slot="footer">
    <button class="button" type="button" disabled={step === 1} onclick={() => step -= 1}><Icon name="arrow-right" size={17} /> Atrás</button>
    <span class="footer-spacer"></span>
    <button class="button" type="button" onclick={() => dispatch({ type: 'close-dialog' })}>Cancelar</button>
    {#if step < 4}<button class="button primary" type="button" onclick={next}>Siguiente <Icon name="arrow-right" size={17} /></button>{:else}<button class="button primary" type="button" disabled={!reviewed || busy} onclick={publish}><Icon name="upload" size={17} /> {busy ? 'Preparando…' : 'Publicar ahora'}</button>{/if}
  </div>
</Modal>

<style>
  .steps {
    position: relative;
    display: flex;
    justify-content: space-between;
    margin: 2px 36px 26px;
  }
  .steps::before {
    position: absolute;
    top: 18px;
    left: 12%;
    right: 12%;
    height: 3px;
    background: var(--border);
    content: '';
  }
  .step {
    z-index: 1;
    display: grid;
    justify-items: center;
    gap: 7px;
    min-width: 110px;
    color: var(--muted);
  }
  .step > span {
    display: grid;
    place-items: center;
    width: 38px;
    height: 38px;
    border: 2px solid var(--border);
    border-radius: 50%;
    background: var(--surface);
    font-weight: 800;
  }
  .step.active {
    color: var(--accent);
  }
  .step.active > span {
    border-color: var(--accent);
    background: var(--selection);
  }
  .step.done > span {
    border-color: var(--accent);
    background: var(--accent);
    color: white;
  }
  .step.done::before {
    color: var(--accent);
  }
  .wizard-body {
    min-height: 320px;
  }
  h3 {
    margin: 0 0 6px;
    font-size: 22px;
  }
  .wizard-body > section > p {
    margin: 0 0 18px;
    color: var(--muted);
  }
  .folder-select {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 16px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface-muted);
  }
  .folder-select > label {
    flex: 1;
  }
  label {
    display: grid;
    gap: 6px;
    color: var(--muted);
    font-size: 13px;
  }
  .form-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 14px;
    margin-top: 16px;
  }
  .detected,
  .warning-note {
    display: flex;
    align-items: center;
    gap: 9px;
    margin-top: 14px;
    padding: 12px;
    border-radius: 7px;
    font-size: 13px;
  }
  .detected {
    border: 1px solid #9eddb3;
    background: var(--success-bg);
    color: var(--success-text);
  }
  .warning-note {
    border: 1px solid #edc05a;
    background: var(--warning-bg);
    color: var(--warning-text);
  }
  .manifest {
    display: grid;
    gap: 10px;
    margin-top: 16px;
    padding: 14px;
    border: 1px solid var(--border);
    border-radius: 7px;
  }
  .manifest > div {
    display: flex;
    justify-content: space-between;
  }
  .manifest code {
    padding: 10px;
    border-radius: 5px;
    background: var(--console);
    color: #dce8f8;
  }
  .manifest small {
    color: var(--muted);
  }
  .review-cards {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 14px;
    margin: 18px 0;
  }
  .review-cards article {
    display: grid;
    grid-template-columns: 46px 1fr;
    gap: 2px 10px;
    padding: 16px;
    border: 1px solid var(--border-strong);
    border-radius: 8px;
  }
  .review-cards .card-icon {
    grid-row: 1 / 5;
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    border-radius: 8px;
    background: var(--selection);
    color: var(--accent);
  }
  .review-cards h4,
  .review-cards p {
    margin: 0;
  }
  .review-cards h4 {
    color: var(--muted);
    font-size: 13px;
  }
  .review-cards p {
    color: var(--muted);
    font-size: 12px;
  }
  .review-options {
    display: grid;
    gap: 11px;
    margin-top: 14px;
  }
  .review-options > label {
    grid-template-columns: auto 1fr;
    align-items: center;
    color: var(--text);
  }
  .review-options .profile-field {
    grid-template-columns: 170px 1fr;
    margin-top: 4px;
  }
  .footer-spacer {
    flex: 1;
  }
  @media (max-width: 760px) {
    .steps {
      margin-inline: 0;
    }
    .step {
      min-width: 72px;
      font-size: 11px;
    }
    .form-grid,
    .review-cards {
      grid-template-columns: 1fr;
    }
    .folder-select {
      align-items: flex-start;
      flex-direction: column;
    }
  }
</style>
