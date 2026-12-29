<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  export let points: number[] = [];
  export let color = '#0066e8';
  export let fill = false;
  export let label = 'Gráfico';
  export let max = 100;

  $: width = 560;
  $: height = 160;
  $: step = points.length > 1 ? width / (points.length - 1) : width;
  $: coordinates = points.map((point, index) => `${index * step},${height - (point / max) * height}`).join(' ');
  $: area = coordinates ? `0,${height} ${coordinates} ${width},${height}` : '';
</script>

<svg class="chart" viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none" role="img" aria-label={label}>
  {#each [0, 1, 2, 3, 4] as line}
    <line x1="0" x2={width} y1={(height / 4) * line} y2={(height / 4) * line} class="grid" />
  {/each}
  {#each [0, 1, 2, 3, 4] as line}
    <line x1={(width / 4) * line} x2={(width / 4) * line} y1="0" y2={height} class="grid" />
  {/each}
  {#if fill && area}<polygon points={area} fill={color} opacity="0.22" />{/if}
  {#if points.length}<polyline points={coordinates} fill="none" stroke={color} stroke-width="2.5" vector-effect="non-scaling-stroke" />{/if}
</svg>

<style>
  .chart {
    display: block;
    width: 100%;
    height: 164px;
    overflow: visible;
  }
  .grid {
    stroke: var(--border);
    stroke-width: 1;
    vector-effect: non-scaling-stroke;
  }
</style>
