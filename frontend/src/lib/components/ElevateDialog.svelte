<script lang="ts">
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { isMock } from '../stores';

  let { onclose, onconfirm }: { onclose: () => void; onconfirm: () => void } = $props();
</script>

<Modal title="Rescan as administrator" onclose={onclose} width="520px">
  <div class="elev">
    <div class="icon"><Icon name="key" size={30} /></div>
    <div>
      <p>
        Some listeners belong to other users or the system itself and cannot be attributed from a standard account. An elevated scan re-runs the same audit with administrator rights so every door
        gets a name.
      </p>
      <p class="muted">The operating system will ask for your password or show a UAC prompt. Nothing is installed or changed on the host.</p>
      {#if $isMock}
        <p class="muted">Browser preview: the mock backend simply marks the next scan as elevated.</p>
      {/if}
    </div>
  </div>
  <div class="actions">
    <button class="btn" onclick={onclose}>Cancel</button>
    <button class="btn primary" onclick={onconfirm}>Continue</button>
  </div>
</Modal>

<style>
  .elev {
    display: flex;
    gap: 14px;
    align-items: flex-start;
  }
  .icon {
    color: var(--accent);
    padding-top: 2px;
  }
  p {
    margin: 0 0 8px;
  }
  .muted {
    color: var(--muted);
    font-size: 12px;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
</style>
