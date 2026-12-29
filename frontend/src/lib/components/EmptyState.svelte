<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from './Icon.svelte';
  export let title: string;
  export let message: string;
  export let actionLabel = '';
  export let onaction: (() => void) | null = null;
</script>

<div class="empty-state">
  <span class="empty-icon"><Icon name="info" size={28} /></span>
  <h3>{title}</h3>
  <p>{message}</p>
  {#if onaction && actionLabel}
    <button class="button primary" type="button" onclick={onaction}>{actionLabel}</button>
  {/if}
</div>

<style>
  .empty-state {
    min-height: 240px;
    display: grid;
    align-content: center;
    justify-items: center;
    padding: 32px;
    text-align: center;
  }
  .empty-icon {
    display: grid;
    place-items: center;
    width: 56px;
    height: 56px;
    border-radius: 50%;
    background: var(--selection);
    color: var(--accent);
  }
  h3 {
    margin: 16px 0 4px;
  }
  p {
    max-width: 480px;
    margin: 0 0 20px;
    color: var(--muted);
  }
</style>
