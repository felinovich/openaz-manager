<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { appState, dispatch, selectedResource, resourceContext } from '#lib/state/app';
  import type { BuildReview, OpenAzClient, PublicationRequest } from '#lib/client/types';

  export let client: OpenAzClient;
  let step = 1;
  let projectPath = $appState.publicationProfile?.proyecto ?? '';
  let technology = $appState.publicationProfile?.tecnologia ?? 'Go';
  const buildCommand = '';
  let profile = $appState.publicationProfile?.nombre ?? 'API Producción';
  let verify = $appState.publicationProfile?.verificarSalud ?? true;
  let verificationPath = $appState.publicationProfile?.rutaSalud ?? '/salud';
  let slot = $appState.publicationProfile?.slot ?? '';
  let reviewed = false;
  let productionPhrase = '';
  let busy = false;
  let reviewing = false;
  let buildReview: BuildReview | null = null;
  const steps = ['Proyecto', 'Destino', 'Compilación', 'Revisión'];
  const savedProfile = $appState.publicationProfile;
  $: savedDestination = savedProfile
    ? $appState.resources.find((resource) => resource.id === savedProfile.contexto.recursoId) ?? null
    : null;
  $: destination = savedProfile ? savedDestination : $selectedResource;
  $: destinationUnavailable = Boolean(savedProfile && !savedDestination);
  $: reinforced = destination?.environment === 'Producción' || destination?.environment === 'Sin especificar';
  $: expectedPhrase = `PUBLICAR ${destination?.name ?? ''}`;

<<<<<<< HEAD
  function next(): void {
=======
  function publicationRequest(): PublicationRequest {
    return {
      context: destination ? resourceContext(destination) : {
        account: '', tenant: '', subscription: '', subscriptionId: '',
        resourceGroup: '', resourceId: '', environment: 'Sin especificar'
      },
      profile,
      profileId: savedProfile?.id,
      projectPath,
      language: technology,
      target: destination?.name ?? '',
      buildCommand,
      verify,
      verificationPath,
      family: destination?.family === 'Functions' ? 'functions' : 'appservice',
      slot,
      productionPhrase,
      buildFingerprint: buildReview?.huella,
      buildReviewed: reviewed
    };
  }

  async function next(): Promise<void> {
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
    if (step === 1 && !projectPath.trim()) {
      dispatch({ type: 'set-message', message: 'Selecciona una carpeta de proyecto antes de continuar.' });
      return;
    }
<<<<<<< HEAD
=======
    if (step === 2) {
      reviewing = true;
      try {
        buildReview = await client.reviewPublication(publicationRequest());
      } catch (error) {
        dispatch({
          type: 'set-error',
          error: {
            code: 'COMPILACION_NO_REVISABLE',
            message: 'No se pudo derivar una estrategia de compilación revisable.',
            detail: error instanceof Error ? error.message : String(error)
          }
        });
        reviewing = false;
        return;
      }
      reviewing = false;
    }
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
    step = Math.min(4, step + 1);
  }

  async function selectFolder(): Promise<void> {
    try {
      const selected = await client.selectProjectDirectory();
      if (selected) projectPath = selected;
    } catch (error) {
      dispatch({
        type: 'set-error',
        error: {
          code: 'CARPETA_PROYECTO',
          message: 'No se pudo abrir el selector de carpetas.',
          detail: error instanceof Error ? error.message : String(error)
        }
      });
    }
  }

  async function publish(): Promise<void> {
    if (!destination || !reviewed || busy) return;
    busy = true;
    try {
<<<<<<< HEAD
      const request: PublicationRequest = {
        context: resourceContext(destination),
        profile,
        profileId: savedProfile?.id,
        projectPath,
        language: technology,
        target: destination.name,
        buildCommand,
        verify,
        verificationPath,
        family: destination.family === 'Functions' ? 'functions' : 'appservice',
        slot,
        productionPhrase
      };
=======
      const request = publicationRequest();
      request.context = resourceContext(destination);
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
      const operation = await client.startPublication(request);
      dispatch({ type: 'add-operation', operation });
      if (profile.trim() && $appState.environment.account && $appState.environment.tenant) {
        try {
          await client.savePublicationProfile({
            id: savedProfile?.id ?? crypto.randomUUID(),
            nombre: profile.trim(),
            proyecto: projectPath,
            tecnologia: technology,
            contexto: {
              cuentaId: $appState.environment.account,
              tenantId: $appState.environment.tenant,
              suscripcionId: request.context.subscriptionId,
              grupo: request.context.resourceGroup,
              recursoId: request.context.resourceId,
              entorno: request.context.environment
            },
            familia: request.family ?? 'appservice',
            slot: slot || undefined,
            entorno: request.context.environment,
            verificarSalud: verify,
            rutaSalud: verificationPath,
            actualizadoUtc: new Date().toISOString()
          });
        } catch (error) {
          dispatch({ type: 'set-message', message: `La publicación inició, pero el perfil no se guardó: ${error instanceof Error ? error.message : String(error)}` });
        }
      }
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

<Modal title="Publicar proyecto" eyebrow={destination?.name ?? 'Destino del perfil no disponible'} wide onclose={() => dispatch({ type: 'close-dialog' })}>
  <div class="steps" aria-label={`Paso ${step} de 4`}>
    {#each steps as item, index}
      <div class:active={index + 1 === step} class:done={index + 1 < step} class="step"><span>{#if index + 1 < step}<Icon name="check" size={18} />{:else}{index + 1}{/if}</span><strong>{item}</strong></div>
    {/each}
  </div>
  <div class="wizard-body">
    {#if destinationUnavailable}
      <div class="warning-note"><Icon name="warning" size={18} /> El recurso guardado en este perfil no está disponible en la sesión actual. No se usará el recurso seleccionado.</div>
    {/if}
    {#if step === 1}
      <section><h3>Proyecto local</h3><p>La carpeta se inspecciona sin ejecutar código. No se incluirán credenciales, `.env`, `.git` ni resultados anteriores.</p><div class="folder-select"><Icon name="folder" size={25} /><label>Carpeta o paquete<input data-autofocus readonly value={projectPath} /></label><button class="button" type="button" onclick={selectFolder}>Elegir…</button></div><div class="form-grid"><label>Tecnología<select bind:value={technology}><option>Go</option><option>.NET</option><option>Node.js</option><option>Python</option><option>PHP</option><option>Java/Maven</option><option>Java/Gradle</option><option>Flutter</option><option>HTML estático</option><option>Docker</option></select></label><label>Salida<select><option>Detectada por OpenAz Manager</option></select></label></div><div class="detected"><Icon name="info" size={18} /><span>Los manifiestos se validarán en Go antes de mostrar o ejecutar la estrategia.</span></div></section>
    {:else if step === 2}
      <section><h3>Destino y entorno</h3><p>La identidad, suscripción, ranura y compatibilidad se vuelven a validar al iniciar.</p><div class="form-grid"><label>Cuenta<input disabled value={destination?.account ?? ''} /></label><label>Suscripción<input disabled value={destination?.subscription ?? ''} /></label><label>Grupo<input disabled value={destination?.resourceGroup ?? ''} /></label><label>Servicio<input disabled value={destination?.name ?? ''} /></label><label>Ranura<input bind:value={slot} placeholder="Vacío para la principal" readonly={Boolean(savedProfile)} /></label><label>Entorno<input disabled value={destination?.environment ?? 'Sin especificar'} /></label></div><div class="warning-note"><Icon name="warning" size={18} /> Revisa el destino completo. La publicación sustituirá contenido en la ranura indicada.</div></section>
    {:else if step === 3}
<<<<<<< HEAD
      <section><h3>Compilación</h3><p>Go deriva una compilación segura de los manifiestos. La interfaz no construye ni ejecuta texto libre.</p><label>Estrategia revisable<input readonly value="Derivada del manifiesto y del servicio de destino" /></label><div class="form-grid"><label>Plataforma<select><option>Linux</option></select></label><label>Arquitectura<select><option>amd64</option></select></label><label>Directorio de trabajo<input readonly value={projectPath} /></label><label>Salida<input readonly value="Carpeta privada de publicación" /></label></div><div class="manifest"><div><span>Manifesto</span><strong>Se calcula al preparar</strong></div><code>Los archivos se leen tras compilar y verificar la salida.</code><small>Excluido: .git, .env*, node_modules, credenciales, *.log</small></div></section>
=======
      <section><h3>Compilación</h3><p>Go deriva una compilación segura de los manifiestos. La interfaz no construye ni ejecuta texto libre.</p><label>Estrategia revisable<input readonly value={buildReview?.tecnologia ?? 'Derivando…'} /></label><div class="form-grid"><label>Plataforma<select><option>Linux</option></select></label><label>Arquitectura<select><option>amd64</option></select></label><label>Directorio de trabajo<input readonly value={projectPath} /></label><label>Salida<input readonly value={buildReview?.salida ?? 'Carpeta privada de publicación'} /></label></div><div class="manifest"><div><span>Pasos validados</span><strong>{buildReview?.requiereScript ? 'Incluye script del proyecto' : 'Binarios tipados'}</strong></div>{#each buildReview?.pasos ?? [] as paso}<code>{paso}</code>{/each}<small>Huella: {buildReview?.huella}</small><small>Excluido: .git, .env*, node_modules, credenciales, *.log</small></div><div class="warning-note"><Icon name="warning" size={18} /> {buildReview?.limitacionSandbox ?? ''}</div></section>
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
    {:else}
      <section><h3>Resumen de publicación</h3><div class="review-cards"><article><span class="card-icon"><Icon name="folder" size={27} /></span><h4>Proyecto local</h4><strong>{technology} · {projectPath}</strong><p>Linux / amd64</p></article><article><span class="card-icon"><Icon name="globe" size={27} /></span><h4>Destino en Azure</h4><strong>{destination?.name}</strong><a href={destination?.url} target="_blank" rel="noreferrer">{destination?.url ?? 'URL no disponible'}</a><p>{destination?.subscription} · {destination?.resourceGroup}</p></article></div><label>Verificación <select bind:value={verificationPath}><option>/salud</option><option>/health</option><option>/</option></select></label><div class="review-options"><label><input type="checkbox" bind:checked={verify} /> Verificar {verificationPath} después de publicar</label><label><input type="checkbox" bind:checked={reviewed} /> He revisado origen, destino, contexto y reemplazo del servicio.</label>{#if reinforced}<label class="profile-field">Confirmación reforzada<input bind:value={productionPhrase} placeholder={expectedPhrase} /></label>{/if}<label class="profile-field">Guardar como perfil<input bind:value={profile} /></label></div><div class="warning-note"><Icon name="warning" size={20} /> La publicación sustituirá contenido en el destino del perfil o del recurso seleccionado. No se asume que exista una versión anterior recuperable.</div></section>
    {/if}
  </div>
  <div slot="footer">
    <button class="button" type="button" disabled={step === 1} onclick={() => step -= 1}><Icon name="arrow-right" size={17} /> Atrás</button>
    <span class="footer-spacer"></span>
    <button class="button" type="button" onclick={() => dispatch({ type: 'close-dialog' })}>Cancelar</button>
<<<<<<< HEAD
    {#if step < 4}<button class="button primary" type="button" disabled={destinationUnavailable} onclick={next}>Siguiente <Icon name="arrow-right" size={17} /></button>{:else}<button class="button primary" type="button" disabled={!destination || !reviewed || busy || (reinforced && productionPhrase !== expectedPhrase)} onclick={publish}><Icon name="upload" size={17} /> {busy ? 'Preparando…' : 'Publicar ahora'}</button>{/if}
=======
    {#if step < 4}<button class="button primary" type="button" disabled={destinationUnavailable || reviewing} onclick={next}>{reviewing ? 'Revisando…' : 'Siguiente'} <Icon name="arrow-right" size={17} /></button>{:else}<button class="button primary" type="button" disabled={!destination || !reviewed || !buildReview || busy || (reinforced && productionPhrase !== expectedPhrase)} onclick={publish}><Icon name="upload" size={17} /> {busy ? 'Preparando…' : 'Publicar ahora'}</button>{/if}
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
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
