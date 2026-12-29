<script lang="ts">
  import { logs, showConsole, scanning } from '../stores';

  let bodyEl: HTMLDivElement | undefined = $state();

  $effect(() => {
    $logs;
    if (bodyEl && $showConsole) bodyEl.scrollTop = bodyEl.scrollHeight;
  });
</script>

<div class="console">
  <div
    class="console-head"
    onclick={() => showConsole.set(!$showConsole)}
    role="button"
    tabindex="0"
    onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && showConsole.set(!$showConsole)}
  >
    <span class="tw">{$showConsole ? '▼' : '▶'}</span>
    <span class="title">Console / Logs</span>
    {#if $scanning}<span class="busy">scanning…</span>{/if}
    <button class="clear" onclick={(e) => { e.stopPropagation(); logs.set([]); }} title="Clear console" disabled={!$logs.length}>clear</button>
  </div>
  {#if $showConsole}
    <div class="console-body mono" bind:this={bodyEl}>
      {#each $logs as line, i (i)}
        <div class="line">{line}</div>
      {:else}
        <div class="muted">Events and scan activity will appear here.</div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .console {
    background: var(--panel-bg);
    border: 1px solid var(--border);
    margin: 0 10px 6px;
    user-select: none;
  }
  .console-head {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 5px 8px 5px 10px;
    background: var(--panel-head);
    border-bottom: 1px solid var(--border);
    cursor: pointer;
    font-weight: 600;
    font-size: 13px;
  }
  .tw {
    font-size: 10px;
    width: 12px;
  }
  .busy {
    color: var(--accent);
    font-weight: 400;
    font-size: 12px;
  }
  .clear {
    margin-left: auto;
    border: 1px solid var(--border);
    background: var(--panel-bg);
    color: var(--muted);
    font-size: 11px;
    padding: 1px 8px;
    border-radius: 3px;
    cursor: pointer;
  }
  .clear:hover:not(:disabled) {
    color: var(--text);
    background: var(--hover);
  }
  .clear:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .console-body {
    height: 150px;
    overflow: auto;
    padding: 6px 10px;
    background: var(--console-bg);
    font-size: 12px;
    line-height: 1.45;
    white-space: pre-wrap;
    user-select: text;
  }
  .muted {
    color: var(--muted);
  }
</style>
