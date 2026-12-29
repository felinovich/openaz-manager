<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import { onDestroy } from 'svelte';
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import StatusChip from './StatusChip.svelte';
  import { activeOperation, appState, dispatch } from '#lib/state/app';
  import type { OpenAzClient } from '#lib/client/types';

  export let client: OpenAzClient;
  let timer: ReturnType<typeof setInterval> | undefined;
  let consoleBody: HTMLDivElement;
  const milestones = ['Compilación', 'Empaquetado', 'Transferencia', 'Implementación', 'Verificación'];

  $: if ($activeOperation && ['queued', 'running', 'cancel-requested'].includes($activeOperation.state) && !timer) {
    timer = setInterval(refresh, 700);
  } else if ((!$activeOperation || !['queued', 'running', 'cancel-requested'].includes($activeOperation.state)) && timer) {
    clearInterval(timer);
    timer = undefined;
  }

  $: if (consoleBody && $appState.autoScroll) {
    requestAnimationFrame(() => (consoleBody.scrollTop = consoleBody.scrollHeight));
  }

  async function refresh(): Promise<void> {
    if (!$activeOperation) return;
    try {
      const operation = await client.getOperation($activeOperation.id);
      dispatch({ type: 'replace-operation', operation });
    } catch (error) {
      if (timer) clearInterval(timer);
      timer = undefined;
      dispatch({ type: 'set-error', error: { code: 'OPERACION_SIN_ESTADO', message: 'No fue posible actualizar la operación.', detail: error instanceof Error ? error.message : String(error) } });
    }

  }

  async function cancel(): Promise<void> {
    if (!$activeOperation) return;
    try {
      const operation = await client.cancelOperation($activeOperation.id);
      dispatch({ type: 'replace-operation', operation });
    } catch (error) {
      dispatch({ type: 'set-error', error: { code: 'CANCELACION_NO_CONFIRMADA', message: 'No se pudo solicitar la cancelación.', detail: error instanceof Error ? error.message : String(error) } });
    }
  }

  function pause(): void {
    dispatch({ type: 'set-autoscroll', enabled: !$appState.autoScroll });
    dispatch({ type: 'set-message', message: $appState.autoScroll ? 'Desplazamiento de registros activado.' : 'Desplazamiento pausado; la operación sigue en curso.' });
  }

  function copy(): void {
    const text = $activeOperation?.events.map((event) => `${event.time} ${event.message}`).join('\n') ?? '';
    void navigator.clipboard?.writeText(text);
    dispatch({ type: 'set-message', message: 'Registro copiado sin datos secretos.' });
  }

  function download(): void {
    const text = $activeOperation?.events.map((event) => `${event.time} [${event.level}] ${event.message}`).join('\n') ?? '';
    const url = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = `openaz-${$activeOperation?.id ?? 'operacion'}.log`;
    link.click();
    URL.revokeObjectURL(url);
  }

  function elapsed(startedAt: string): string {
    const seconds = Math.max(0, Math.floor((Date.now() - new Date(startedAt).getTime()) / 1000));
    return `${Math.floor(seconds / 60).toString().padStart(2, '0')}:${(seconds % 60).toString().padStart(2, '0')} transcurridos`;
  }

  onDestroy(() => {
    if (timer) clearInterval(timer);
  });
</script>

<Modal title="Publicando proyecto" eyebrow={$activeOperation?.target ?? 'Operación'} wide onclose={() => dispatch({ type: 'close-dialog' })}>
  {#if $activeOperation}
    <div class="progress-top"><div><strong>{$activeOperation.target}</strong><StatusChip tone={$activeOperation.state === 'unknown' ? 'warning' : 'neutral'} text={$activeOperation.state === 'unknown' ? 'Estado incierto' : $activeOperation.state === 'completed' ? 'Completado' : $activeOperation.state === 'failed' ? 'Fallido' : 'En curso'} /></div><span><Icon name="clock" size={18} /> {$activeOperation.state === 'completed' ? 'Resultado confirmado' : elapsed($activeOperation.startedAt)}</span></div>
    <div class="progress-summary"><div class:indeterminate={$activeOperation.progress === undefined} class="bar" role="progressbar" aria-valuenow={$activeOperation.progress} aria-valuemin="0" aria-valuemax="100">{#if $activeOperation.progress !== undefined}<i style={`width:${$activeOperation.progress}%`}></i>{:else if ['queued', 'running', 'cancel-requested'].includes($activeOperation.state)}<i></i>{/if}</div><strong>{$activeOperation.progress !== undefined ? `${Math.round($activeOperation.progress)}%` : $activeOperation.state === 'completed' ? '100%' : $activeOperation.state === 'unknown' ? 'Incierto' : $activeOperation.state === 'failed' ? 'Fallido' : 'En curso'}</strong></div>
    {#if $activeOperation.problem}<p class="operation-problem"><Icon name="error" size={18} /> {$activeOperation.problem.mensaje}</p>{/if}
    <div class="milestones">
      {#each milestones as item, index}
        {@const completed = index < $activeOperation.currentStep}
        {@const current = index === $activeOperation.currentStep - 1 && $activeOperation.state === 'running'}
        <div class:completed class:current class="milestone"><span>{#if completed && !current}<Icon name="check" size={19} />{:else if current}<Icon name="sync" size={19} />{:else}{index + 1}{/if}</span><strong>{item}</strong></div>
      {/each}
    </div>
    <section class="console">
      <header><strong><span class="live-dot"></span>Registros en tiempo real</strong><div><button class="icon-button" type="button" aria-label={$appState.autoScroll ? 'Pausar desplazamiento' : 'Activar desplazamiento'} onclick={pause}><Icon name={$appState.autoScroll ? 'pause' : 'play'} size={18} /></button><button class="icon-button" type="button" aria-label="Copiar registros" onclick={copy}><Icon name="copy" size={18} /></button><button class="icon-button" type="button" aria-label="Descargar registros depurados" onclick={download}><Icon name="download" size={18} /></button></div></header>
      <div class="console-body" bind:this={consoleBody}>
        {#each $activeOperation.events as event}<div class:success={event.level === 'success'} class:error={event.level === 'error'} class:warning={event.level === 'warning'}><time>{event.time}</time><code>{event.message}</code></div>{/each}
        {#if $activeOperation.state === 'running'}<span class="cursor">▌</span>{/if}
      </div>
    </section>
    <div class="auto-note"><label><input type="checkbox" checked={$appState.autoScroll} onchange={(event) => dispatch({ type: 'set-autoscroll', enabled: event.currentTarget.checked })} /> Desplazamiento automático</label><span>Cerrar esta ventana no cancela la operación.</span></div>
  {:else}
    <p>No se ha seleccionado ninguna operación.</p>
  {/if}
  <div slot="footer"><span class="progress-caption">{$activeOperation?.state === 'completed' ? 'La canalización terminó y se comprobó el destino.' : $activeOperation?.state === 'unknown' ? 'No se relanzó el trabajo; comprueba el estado en Azure.' : `Siguiente paso: ${milestones[Math.max(0, ($activeOperation?.currentStep ?? 1) - 1)] ?? 'verificación'}`}</span><span class="footer-spacer"></span>{#if $activeOperation?.state === 'running' || $activeOperation?.state === 'queued'}<button class="button" type="button" onclick={cancel}>Cancelar espera</button>{/if}<button class="button" type="button" onclick={() => dispatch({ type: 'close-dialog' })}>{['running', 'queued', 'cancel-requested'].includes($activeOperation?.state ?? '') ? 'Continuar en segundo plano' : 'Cerrar'}</button>{#if $activeOperation?.state === 'completed'}<button class="button primary" type="button" onclick={() => { dispatch({ type: 'select-tab', tab: 'Registros' }); dispatch({ type: 'close-dialog' }); }}>Ver resultado</button>{/if}</div>
</Modal>

<style>
  .progress-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }
  .progress-top > div {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 20px;
  }
  .progress-top > span {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--muted);
  }
  .progress-summary {
    display: grid;
    grid-template-columns: 1fr 60px;
    align-items: center;
    gap: 14px;
    margin: 18px 0 22px;
  }
  .bar {
    height: 15px;
    overflow: hidden;
    border-radius: 8px;
    background: var(--surface-muted);
  }
  .bar i {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: linear-gradient(90deg, #005fea, #3f96ff);
    transition: width 400ms ease;
  }
  .bar.indeterminate i {
    width: 35%;
    animation: indeterminate 1.2s ease-in-out infinite;
  }
  .operation-problem {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--danger);
  }
  @keyframes indeterminate {
    from { transform: translateX(-120%); }
    to { transform: translateX(300%); }
  }
  .progress-summary > strong {
    font-size: 22px;
  }
  .milestones {
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    margin: 0 22px 22px;
  }
  .milestone {
    position: relative;
    z-index: 1;
    display: grid;
    justify-items: center;
    gap: 6px;
    color: var(--muted);
    font-size: 12px;
  }
  .milestone::before {
    position: absolute;
    z-index: -1;
    top: 18px;
    left: -50%;
    width: 100%;
    height: 3px;
    background: var(--border);
    content: '';
  }
  .milestone:first-child::before {
    display: none;
  }
  .milestone > span {
    display: grid;
    place-items: center;
    width: 38px;
    height: 38px;
    border: 2px solid var(--border);
    border-radius: 50%;
    background: var(--surface);
    font-weight: 800;
  }
  .milestone.completed,
  .milestone.current {
    color: var(--accent);
  }
  .milestone.completed > span {
    border-color: #27a65f;
    background: #27a65f;
    color: white;
  }
  .milestone.current > span {
    border-color: var(--accent);
    background: var(--selection);
    animation: pulse 1.4s infinite;
  }
  .console {
    overflow: hidden;
    border: 1px solid #18294a;
    border-radius: 10px;
    background: var(--console);
    color: #e4ebf7;
  }
  .console header {
    min-height: 48px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 14px;
    background: var(--console-header);
  }
  .console header strong {
    display: flex;
    align-items: center;
    gap: 9px;
  }
  .console header :global(.icon-button) {
    color: #c7d5ea;
  }
  .live-dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: #23cd72;
  }
  .console-body {
    height: 224px;
    overflow: auto;
    padding: 14px;
    font-family: var(--mono);
    font-size: 13px;
    line-height: 1.8;
  }
  .console-body > div {
    display: grid;
    grid-template-columns: 78px 1fr;
    gap: 10px;
  }
  .console-body time {
    color: #8499ba;
  }
  .console-body .success code {
    color: #58df96;
  }
  .console-body .error code {
    color: #ff9e9e;
  }
  .console-body .warning code {
    color: #ffd166;
  }
  .cursor {
    color: #4a9cff;
  }
  .auto-note {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    margin: 12px 0 0;
    color: var(--muted);
    font-size: 12px;
  }
  .auto-note label {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .progress-caption {
    color: var(--muted);
    font-size: 13px;
  }
  .footer-spacer {
    flex: 1;
  }
  @keyframes pulse {
    50% { box-shadow: 0 0 0 6px rgb(0 95 234 / 0.15); }
  }
  @media (prefers-reduced-motion: reduce) {
    .bar i {
      transition: none;
    }
    .milestone.current > span {
      animation: none;
    }
  }
  @media (max-width: 720px) {
    .milestones {
      margin-inline: 0;
    }
    .milestone {
      font-size: 10px;
    }
    .auto-note {
      align-items: flex-start;
      flex-direction: column;
    }
  }
</style>
