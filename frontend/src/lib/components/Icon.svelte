<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  export let name: string;
  export let size = 20;
  export let strokeWidth = 1.8;
  export let className = '';
</script>

<svg
  class={className}
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={strokeWidth}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
  focusable="false"
>
  {#if name === 'search'}
    <circle cx="10.5" cy="10.5" r="6.5" /><path d="m16 16 4.2 4.2" />
  {:else if name === 'bell'}
    <path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9" /><path d="M10 21h4" />
  {:else if name === 'settings'}
    <circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1-2 3.5-1.7-.6a8 8 0 0 1-1.6.9L14 22h-4l-.5-1.3a8 8 0 0 1-1.6-.9l-1.7.6-2-3.5.1-.1a1.7 1.7 0 0 0 .3-1.9l-.1-.2-1.2-.6L3 12l.4-.5 1.2-.6.1-.2a1.7 1.7 0 0 0-.3-1.9l-.1-.1 2-3.5 1.7.6a8 8 0 0 1 1.6-.9L10 2h4l.5 1.3a8 8 0 0 1 1.6.9l1.7-.6 2 3.5-.1.1a1.7 1.7 0 0 0-.3 1.9l.1.2 1.2.6.4.5-.4 2.1-1.2.6z" />
  {:else if name === 'chevron-down'}
    <path d="m7 9 5 5 5-5" />
  {:else if name === 'chevron-right'}
    <path d="m9 6 6 6-6 6" />
  {:else if name === 'arrow-up'}
    <path d="M12 20V4m-6 6 6-6 6 6" />
  {:else if name === 'arrow-down'}
    <path d="M12 4v16m-6-6 6 6 6-6" />
  {:else if name === 'arrow-right'}
    <path d="M4 12h16m-6-6 6 6-6 6" />
  {:else if name === 'refresh'}
    <path d="M20 7v5h-5M4 17v-5h5" /><path d="M18 8a7 7 0 0 0-12-2L4 8m2 8a7 7 0 0 0 12 2l2-2" />
  {:else if name === 'plus'}
    <path d="M12 5v14M5 12h14" />
  {:else if name === 'close'}
    <path d="m6 6 12 12M18 6 6 18" />
  {:else if name === 'folder'}
    <path d="M3 6h7l2 2h9v11H3z" />
  {:else if name === 'file'}
    <path d="M6 2h8l4 4v16H6z" /><path d="M14 2v5h4" />
  {:else if name === 'star'}
    <path d="m12 2 3 6 6.5 1-4.8 4.6 1.1 6.4-5.8-3.1L6.2 20l1.1-6.4L2.5 9 9 8z" />
  {:else if name === 'clock'}
    <circle cx="12" cy="12" r="9" /><path d="M12 7v6l4 2" />
  {:else if name === 'globe'}
    <circle cx="12" cy="12" r="9" /><path d="M3 12h18M12 3a14 14 0 0 1 0 18 14 14 0 0 1 0-18" />
  {:else if name === 'upload'}
    <path d="M12 16V4m-5 5 5-5 5 5M4 17v3h16v-3" />
  {:else if name === 'download'}
    <path d="M12 4v12m-5-5 5 5 5-5M4 20h16" />
  {:else if name === 'play'}
    <path d="m8 5 11 7-11 7z" />
  {:else if name === 'pause'}
    <path d="M8 5v14M16 5v14" />
  {:else if name === 'stop'}
    <rect x="5" y="5" width="14" height="14" />
  {:else if name === 'restart'}
    <path d="M4 4v6h6M4.5 10a8 8 0 1 1 1 7" />
  {:else if name === 'external'}
    <path d="M14 4h6v6M20 4l-9 9" /><path d="M18 13v7H4V6h7" />
  {:else if name === 'more'}
    <circle cx="5" cy="12" r="1" fill="currentColor" /><circle cx="12" cy="12" r="1" fill="currentColor" /><circle cx="19" cy="12" r="1" fill="currentColor" />
  {:else if name === 'trash'}
    <path d="M4 7h16M9 7V4h6v3m3 0-1 14H7L6 7m4 4v6m4-6v6" />
  {:else if name === 'copy'}
    <rect x="8" y="8" width="12" height="12" rx="2" /><path d="M16 8V4H4v12h4" />
  {:else if name === 'check'}
    <path d="m5 12 4 4L19 6" />
  {:else if name === 'warning'}
    <path d="M12 3 2 21h20z" /><path d="M12 9v5m0 3h.01" />
  {:else if name === 'error'}
    <circle cx="12" cy="12" r="9" /><path d="M9 9l6 6m0-6-6 6" />
  {:else if name === 'info'}
    <circle cx="12" cy="12" r="9" /><path d="M12 11v6m0-10h.01" />
  {:else if name === 'terminal'}
    <path d="m4 7 5 5-5 5m7 0h9" />
  {:else if name === 'menu'}
    <path d="M4 6h16M4 12h16M4 18h16" />
  {:else if name === 'panel'}
    <rect x="3" y="4" width="18" height="16" rx="1" /><path d="M3 10h18m-6 0v10" />
  {:else if name === 'code'}
    <path d="m8 5-6 7 6 7m8-14 6 7-6 7m-3-16-2 18" />
  {:else if name === 'database'}
    <ellipse cx="12" cy="5" rx="8" ry="3" /><path d="M4 5v6c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 11v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6" />
  {:else if name === 'cloud'}
    <path d="M7 18h11a4 4 0 0 0 .5-8A7 7 0 0 0 5 9a4.5 4.5 0 0 0 2 9" />
  {:else if name === 'bolt'}
    <path d="m13 2-9 12h7l-1 8 10-13h-7z" />
  {:else if name === 'server'}
    <rect x="3" y="3" width="18" height="7" rx="2" /><rect x="3" y="14" width="18" height="7" rx="2" /><path d="M7 7h.01M7 18h.01" />
  {:else if name === 'network'}
    <circle cx="12" cy="5" r="2" /><circle cx="5" cy="18" r="2" /><circle cx="19" cy="18" r="2" /><path d="M12 7v4M5 16l7-5 7 5" />
  {:else if name === 'key'}
    <circle cx="8" cy="15" r="4" /><path d="m11 12 8-8m-3 3 3 3m-6 0 3 3" />
  {:else if name === 'eye'}
    <path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12" /><circle cx="12" cy="12" r="3" />
  {:else if name === 'eye-off'}
    <path d="M3 3l18 18M9.5 5.3A11 11 0 0 1 12 5c6 0 10 7 10 7a17 17 0 0 1-3 3.5M6.2 6.2C3.5 8 2 12 2 12s4 7 10 7a11 11 0 0 0 4-1" />
  {:else if name === 'edit'}
    <path d="m15 5 4 4M4 20l4-1 12-12-4-4L4 15z" />
  {:else if name === 'sync'}
    <path d="M5 7h14l-3-3m3 3-3 3M19 17H5l3 3m-3-3 3-3" />
  {:else if name === 'filter'}
    <path d="M3 5h18l-7 8v6l-4 2v-8z" />
  {:else if name === 'moon'}
    <path d="M20 15a8 8 0 0 1-11-11 9 9 0 1 0 11 11" />
  {:else if name === 'sun'}
    <circle cx="12" cy="12" r="4" /><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M19 5l-1.5 1.5m-11 11L5 19" />
  {:else if name === 'help'}
    <circle cx="12" cy="12" r="9" /><path d="M9.5 9a2.5 2.5 0 1 1 4 2c-1.5 1-1.5 2-1.5 2m0 4h.01" />
  {:else if name === 'user'}
    <circle cx="12" cy="8" r="4" /><path d="M4 21a8 8 0 0 1 16 0" />
  {:else if name === 'list'}
    <path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01" />
  {:else if name === 'minus'}
    <path d="M5 12h14" />
  {:else if name === 'shield'}
    <path d="M12 2 4 5v6c0 5 3.5 9 8 11 4.5-2 8-6 8-11V5z" /><path d="m8 12 3 3 5-6" />
  {:else}
    <circle cx="12" cy="12" r="9" />
  {/if}
</svg>
