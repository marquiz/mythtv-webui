<!-- A recording status as an icon with a distinct shape per status, plus its
     label for screen readers and, with showLabel, as visible text. -->
<script lang="ts">
  import type { Status } from '../lib/api.gen'
  import { i18n } from '../lib/i18n/index.svelte'

  let { status, showLabel = false }: { status: Status; showLabel?: boolean } = $props()
</script>

{#if status !== 'none'}
  <span class="status {status}" data-status={status}>
    <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
      {#if status === 'willRecord'}
        <circle cx="8" cy="8" r="6" fill="currentColor" />
      {:else if status === 'recording'}
        <circle cx="8" cy="8" r="6.5" fill="none" stroke="currentColor" stroke-width="1.5" />
        <circle cx="8" cy="8" r="3.5" fill="currentColor" />
      {:else if status === 'conflict'}
        <path d="M8 1.5 15 14.5H1Z" fill="currentColor" />
        <path d="M8 6v4M8 11.5v1.2" stroke="var(--bg)" stroke-width="1.6" stroke-linecap="round" />
      {:else if status === 'skipped'}
        <circle cx="8" cy="8" r="6" fill="none" stroke="currentColor" stroke-width="1.6" />
        <path d="M3.8 12.2 12.2 3.8" stroke="currentColor" stroke-width="1.6" />
      {/if}
    </svg>
    {#if showLabel}
      <span class="label">{i18n.t.status[status]}</span>
    {:else}
      <span class="sr-only">{i18n.t.status[status]}</span>
    {/if}
  </span>
{/if}

<style>
  .status {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex: none;
  }
  .willRecord,
  .recording {
    color: var(--record);
  }
  .conflict {
    color: var(--conflict);
  }
  .skipped {
    color: var(--skipped);
  }
  .label {
    color: var(--fg);
    font-weight: 600;
  }
</style>
