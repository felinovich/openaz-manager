<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  export let tone: 'success' | 'warning' | 'danger' | 'info' | 'neutral' = 'neutral';
  export let text: string;
</script>

<span class={`status-chip ${tone}`}>
  <span class="dot" aria-hidden="true"></span>
  {text}
</span>

<style>
  .status-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 4px 9px;
    border: 1px solid var(--chip-border);
    border-radius: 999px;
    background: var(--chip-bg);
    color: var(--chip-color);
    font-size: 13px;
    font-weight: 700;
    white-space: nowrap;
  }
  .dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: currentColor;
  }
  .success {
    --chip-bg: #e8fbef;
    --chip-border: #9ce2b0;
    --chip-color: #067233;
  }
  .warning {
    --chip-bg: #fff5d9;
    --chip-border: #ebc34e;
    --chip-color: #8a4b00;
  }
  .danger {
    --chip-bg: #fff0f0;
    --chip-border: #f2a2a2;
    --chip-color: #b42318;
  }
  .info {
    --chip-bg: var(--selection);
    --chip-border: #91b9f4;
    --chip-color: #0753c7;
  }
  .neutral {
    --chip-bg: var(--surface-muted);
    --chip-border: var(--border);
    --chip-color: var(--muted);
  }
  :global([data-theme='dark']) .status-chip {
    filter: saturate(0.88);
  }
</style>
