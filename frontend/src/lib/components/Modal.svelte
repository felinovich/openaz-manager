<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from './Icon.svelte';

  export let title: string;
  export let eyebrow = '';
  export let wide = false;
  export let closeLabel = 'Cerrar diálogo';
  export let onclose: () => void;

  let container: HTMLElement;

  function focusable(): HTMLElement[] {
    return Array.from(
      container.querySelectorAll<HTMLElement>(
        'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])'
      )
    );
  }

  function handleKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape') {
      event.preventDefault();
      onclose();
      return;
    }
    if (event.key !== 'Tab') return;
    const items = focusable();
    if (items.length === 0) {
      event.preventDefault();
      return;
    }
    const first = items[0];
    const last = items[items.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  }

  onMount(() => {
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    const focusTarget = container.querySelector<HTMLElement>('[data-autofocus]') ?? focusable()[0];
    requestAnimationFrame(() => focusTarget?.focus());
    return () => {
      document.body.style.overflow = previousOverflow;
    };
  });
</script>

<div class="modal-backdrop" role="presentation">
  <section
    class:wide
    class="modal"
    role="dialog"
    aria-modal="true"
    aria-labelledby="modal-title"
    bind:this={container}
    onkeydown={handleKeydown}
  >
    <header class="modal-header">
      <div>
        {#if eyebrow}<span class="eyebrow">{eyebrow}</span>{/if}
        <h2 id="modal-title">{title}</h2>
      </div>
      <button class="icon-button" type="button" aria-label={closeLabel} onclick={onclose}>
        <Icon name="close" size={22} />
      </button>
    </header>
    <div class="modal-content">
      <slot />
    </div>
    {#if $$slots.footer}
      <footer class="modal-footer"><slot name="footer" /></footer>
    {/if}
  </section>
</div>

<style>
  .modal-backdrop {
    position: fixed;
    inset: 52px 0 0;
    z-index: 100;
    display: grid;
    place-items: center;
    padding: 24px;
    background: rgb(15 23 42 / 0.6);
    backdrop-filter: blur(2px);
  }
  .modal {
    width: min(720px, calc(100vw - 48px));
    max-height: calc(100vh - 100px);
    display: flex;
    flex-direction: column;
    overflow: hidden;
    border: 1px solid var(--border-strong);
    border-radius: 12px;
    background: var(--surface);
    box-shadow: 0 24px 60px rgb(15 23 42 / 0.3);
  }
  .modal.wide {
    width: min(1088px, calc(100vw - 48px));
  }
  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 24px 28px 20px;
  }
  h2 {
    margin: 0;
    color: var(--text);
    font-size: 30px;
    line-height: 1.2;
  }
  .eyebrow {
    display: block;
    margin-bottom: 4px;
    color: var(--accent);
    font-size: 12px;
    font-weight: 750;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }
  .modal-content {
    min-height: 0;
    overflow: auto;
    padding: 0 28px 24px;
  }
  .modal-footer {
    flex: 0 0 auto;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 12px;
    padding: 16px 28px;
    border-top: 1px solid var(--border);
    background: var(--surface-muted);
  }
  @media (max-width: 720px) {
    .modal-backdrop {
      padding: 8px;
      place-items: stretch;
    }
    .modal,
    .modal.wide {
      width: 100%;
      max-height: calc(100vh - 68px);
    }
    .modal-header,
    .modal-content,
    .modal-footer {
      padding-left: 16px;
      padding-right: 16px;
    }
    h2 {
      font-size: 24px;
    }
  }
</style>
