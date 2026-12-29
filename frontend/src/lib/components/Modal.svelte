<script lang="ts">
  import { fade, scale } from 'svelte/transition';

  let { title, onclose, width = '560px', children }: { title: string; onclose: () => void; width?: string; children: import('svelte').Snippet } = $props();
</script>

<div class="overlay" transition:fade={{ duration: 120 }} onclick={(e) => e.target === e.currentTarget && onclose()} onkeydown={(e) => e.key === 'Escape' && onclose()} role="presentation">
  <div class="modal" style="max-width:{width}" transition:scale={{ duration: 140, start: 0.97 }} role="dialog" aria-modal="true" aria-label={title}>
    <div class="modal-head">
      <span>{title}</span>
      <button class="close" onclick={onclose} aria-label="Close" title="Close (Esc)"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="6" y1="6" x2="18" y2="18" /><line x1="18" y1="6" x2="6" y2="18" /></svg></button>
    </div>
    <div class="modal-body">
      {@render children()}
    </div>
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    background: var(--overlay);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 100;
  }
  .modal {
    width: 100%;
    margin: 0 16px;
    background: var(--panel-bg);
    border: 1px solid var(--border);
    box-shadow: 0 18px 48px rgba(0, 0, 0, 0.35);
  }
  .modal-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 7px 10px 7px 14px;
    background: var(--panel-head);
    border-bottom: 1px solid var(--border);
    font-weight: 600;
    font-size: 13px;
  }
  .close {
    border: 0;
    background: transparent;
    color: var(--text);
    cursor: pointer;
    padding: 4px;
    display: flex;
  }
  .close:hover {
    background: var(--hover);
  }
  .modal-body {
    padding: 16px 18px;
    font-size: 13px;
    line-height: 1.5;
  }
</style>
