<script lang="ts">
  import Modal from './Modal.svelte';
  import { settings, theme, toast } from '../stores';
  import { DEFAULT_SETTINGS } from '../types';
  import { backend } from '../backend';
  import type { Settings } from '../types';

  let { onclose }: { onclose: () => void } = $props();

  const draft = $state<Settings>(JSON.parse(JSON.stringify($settings ?? DEFAULT_SETTINGS)));
  const originalTheme = $settings?.theme ?? 'dark';
  let saving = $state(false);
  let configDir = $state('');
  $effect(() => {
    backend().configDir().then((d) => (configDir = d));
  });

  const toggles: { key: Exclude<keyof Settings['options'], 'upnpTimeoutMs'>; label: string; hint: string }[] = [
    { key: 'includeLoopback', label: 'Show loopback-only listeners', hint: 'List services bound to 127.0.0.1 / ::1 (not reachable from the network)' },
    { key: 'includeIpv6', label: 'Include IPv6 listeners', hint: 'List sockets bound to IPv6 addresses' },
    { key: 'includeKernel', label: 'Show kernel / unowned sockets', hint: 'Include listeners with PID 0 that belong to no process' },
    { key: 'checkFirewall', label: 'Check firewall posture', hint: 'Read the host firewall state during each scan' },
    { key: 'checkShares', label: 'Check file shares', hint: 'List SMB / NFS / AFP share points' },
    { key: 'checkUpnp', label: 'UPnP / SSDP discovery', hint: 'Ask devices on the local network to identify themselves (adds a few seconds)' },
    { key: 'checkResources', label: 'Sample CPU, memory and disk', hint: 'Show the ASCII usage bars in the report' },
  ];

  const refreshOptions: [number, string][] = [
    [0, 'Off'],
    [15, 'Every 15 seconds'],
    [30, 'Every 30 seconds'],
    [60, 'Every minute'],
    [300, 'Every 5 minutes'],
  ];

  async function save() {
    saving = true;
    try {
      await backend().saveSettings(draft);
      settings.set(JSON.parse(JSON.stringify(draft)));
      theme.set(draft.theme);
      toast('Settings saved', 'ok');
      onclose();
    } catch (e) {
      toast(`Could not save settings: ${e instanceof Error ? e.message : String(e)}`, 'error');
    } finally {
      saving = false;
    }
  }

  function cancel() {
    theme.set(originalTheme);
    onclose();
  }

  function reset() {
    const keep = { ...draft };
    Object.assign(draft, JSON.parse(JSON.stringify(DEFAULT_SETTINGS)), { lastExportDir: keep.lastExportDir, windowWidth: keep.windowWidth, windowHeight: keep.windowHeight, windowMaximised: keep.windowMaximised });
    theme.set(draft.theme);
  }

  async function browse() {
    const dir = await backend().pickFolder();
    if (dir) draft.lastExportDir = dir;
  }
</script>

<Modal title="Settings" onclose={cancel} width="640px">
  <div class="row">
    <div class="group">
      <span class="lbl">Theme</span>
      <label class="radio"><input type="radio" bind:group={draft.theme} value="light" onchange={() => theme.set('light')} /> Light</label>
      <label class="radio"><input type="radio" bind:group={draft.theme} value="dark" onchange={() => theme.set('dark')} /> Dark</label>
    </div>
    <div class="group">
      <span class="lbl">Auto-refresh</span>
      <select bind:value={draft.autoRefreshSec}>
        {#each refreshOptions as [v, l] (v)}
          <option value={v}>{l}</option>
        {/each}
      </select>
    </div>
  </div>

  <div class="group">
    <span class="lbl">Scan options</span>
    {#each toggles as t (t.key)}
      <label class="check">
        <input type="checkbox" bind:checked={draft.options[t.key]} />
        <span class="cl">{t.label}<span class="hint">{t.hint}</span></span>
      </label>
    {/each}
  </div>

  <div class="row">
    <div class="group grow">
      <span class="lbl">UPnP discovery timeout (ms)</span>
      <input type="number" min="500" max="10000" step="250" bind:value={draft.options.upnpTimeoutMs} />
    </div>
    {#if backend().canPickFolder !== false}
      <div class="group grow">
        <span class="lbl">Default export folder</span>
        <div class="inline">
          <input type="text" bind:value={draft.lastExportDir} placeholder="Ask every time" />
          <button class="btn" onclick={browse}>Browse…</button>
        </div>
      </div>
    {/if}
  </div>

  {#if configDir}
    <p class="muted small">Settings and the last report are stored in <code>{configDir}</code></p>
  {/if}

  <div class="actions">
    <button class="btn" onclick={reset}>Reset defaults</button>
    <span class="spacer"></span>
    <button class="btn" onclick={cancel}>Cancel</button>
    <button class="btn primary" onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save'}</button>
  </div>
</Modal>

<style>
  .row {
    display: flex;
    gap: 18px;
    flex-wrap: wrap;
  }
  .group {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin-bottom: 14px;
    min-width: 180px;
  }
  .grow {
    flex: 1;
  }
  .lbl {
    font-weight: 600;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--muted);
    margin-bottom: 2px;
  }
  .radio,
  .check {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    cursor: pointer;
  }
  .check {
    padding: 3px 0;
  }
  .cl {
    display: flex;
    flex-direction: column;
  }
  .hint {
    color: var(--muted);
    font-size: 11.5px;
  }
  select,
  input[type='number'],
  input[type='text'] {
    font: inherit;
    color: var(--text);
    background: var(--input-bg);
    border: 1px solid var(--border);
    padding: 5px 8px;
    border-radius: 3px;
  }
  input[type='text'] {
    flex: 1;
    min-width: 200px;
  }
  .inline {
    display: flex;
    gap: 8px;
  }
  .actions {
    display: flex;
    gap: 8px;
    margin-top: 8px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
  .spacer {
    flex: 1;
  }
  .muted {
    color: var(--muted);
  }
  .small {
    font-size: 12px;
  }
  code {
    font-family: var(--mono);
    font-size: 11.5px;
  }
</style>
