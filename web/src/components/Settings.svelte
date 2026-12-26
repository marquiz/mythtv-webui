<!-- Channel settings: hide channels on this device. Nothing is sent to the
     backend. -->
<script lang="ts">
  import type { Channel } from '../lib/api.gen'
  import { genreLabels } from '../lib/genre'
  import { hidden } from '../lib/hidden.svelte'

  let { channels, onBack }: { channels: Channel[]; onBack: () => void } = $props()

  const hiddenChannels = $derived(channels.filter((c) => hidden.ids.includes(c.id)))
</script>

<div class="settings" data-testid="settings">
  <div class="head">
    <button onclick={onBack} aria-label="Back to the guide">
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path d="M15 5l-7 7 7 7" stroke="currentColor" stroke-width="2" fill="none" stroke-linecap="round" />
      </svg>
    </button>
    <h2>Channels</h2>
  </div>
  <div class="body">
    <p class="note">Hidden channels are not shown in the guide on this device. MythTV is not changed.</p>

    {#if hiddenChannels.length > 0}
      <h3>Hidden</h3>
      <ul class="hidden-list">
        {#each hiddenChannels as ch (ch.id)}
          <li>
            <span><strong>{ch.number}</strong> {ch.name}</span>
            <button onclick={() => hidden.set(ch.id, false)}>Show</button>
          </li>
        {/each}
      </ul>
    {/if}

    <h3>All channels</h3>
    <ul class="all">
      {#each channels as ch (ch.id)}
        <li>
          <label>
            <input
              type="checkbox"
              checked={!hidden.ids.includes(ch.id)}
              onchange={(e) => hidden.set(ch.id, !e.currentTarget.checked)}
            />
            <span><strong>{ch.number}</strong> {ch.name}</span>
          </label>
        </li>
      {/each}
    </ul>

    <h3>Programme colours</h3>
    <ul class="legend" data-testid="legend">
      {#each Object.entries(genreLabels) as [genre, label] (genre)}
        <li data-genre={genre}>{label}</li>
      {/each}
    </ul>
    <p class="note">Programmes that the channel sends without a type are grey.</p>
  </div>
</div>

<style>
  .settings {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    width: 100%;
    max-width: 720px;
    margin: 0 auto;
  }
  .head {
    flex: none;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 8px;
    border-bottom: 1px solid var(--line);
  }
  .head button {
    border: none;
    background: none;
    padding: 0;
  }
  h2 {
    margin: 0;
    font-size: 1.1rem;
  }
  h3 {
    font-size: 0.95rem;
    margin: 16px 0 4px;
    color: var(--muted);
  }
  .body {
    overflow-y: auto;
    padding: 0 16px 24px;
  }
  .note {
    color: var(--muted);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li {
    border-bottom: 1px solid var(--line);
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .legend li {
    padding: 6px 12px 6px 14px;
    border: none;
    border-radius: 8px;
    background: color-mix(in srgb, var(--genre) var(--tint), var(--surface));
    box-shadow: inset 4px 0 0 var(--genre);
  }
  .hidden-list li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 52px;
  }
  label {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 48px;
    cursor: pointer;
  }
  input[type='checkbox'] {
    width: 24px;
    height: 24px;
    margin: 0;
    accent-color: var(--accent);
  }
</style>
