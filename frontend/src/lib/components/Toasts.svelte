<script lang="ts">
  import { toasts } from '../stores';
  import { fly } from 'svelte/transition';
</script>

<div class="toasts">
  {#each $toasts as t (t.id)}
    <div class="toast {t.kind}" transition:fly={{ x: 20, duration: 160 }}>{t.text}</div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    right: 16px;
    bottom: 36px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    z-index: 200;
    pointer-events: none;
  }
  .toast {
    font-family: var(--mono);
    font-size: 12px;
    padding: 7px 12px;
    background: var(--panel-bg);
    border: 1px solid var(--border);
    border-left: 4px solid var(--accent);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.3);
    max-width: 420px;
    word-break: break-all;
  }
  .toast.ok {
    border-left-color: var(--green);
  }
  .toast.error {
    border-left-color: var(--red);
  }
</style>
