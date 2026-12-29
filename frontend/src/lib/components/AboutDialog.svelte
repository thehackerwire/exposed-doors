<script lang="ts">
  import Modal from './Modal.svelte';
  import Banner from './Banner.svelte';
  import { appVersion, isMock } from '../stores';

  let { onclose, onaction }: { onclose: () => void; onaction: (a: string) => void } = $props();
</script>

<Modal title="About" onclose={onclose} width="620px">
  <div class="about">
    <Banner />
    <div class="ver">Exposed Doors v{$appVersion}{#if $isMock}<span class="muted"> (browser preview)</span>{/if}</div>
    <p>
      One click answers a simple question: <b>what does this machine expose?</b> Every listening port is a door. Exposed Doors maps them, names the process behind each one, checks the firewall,
      lists file shares and UPnP devices, and scores how open the host is — on macOS, Linux and Windows.
    </p>
    <ul>
      <li>Listening ports with process attribution and loopback / wildcard classification</li>
      <li>Firewall posture, file shares and UPnP discovery</li>
      <li>Exposure score with plain-language findings</li>
      <li>Export to JSON, CSV, HTML or text; copy straight from the report</li>
      <li>Same binary doubles as a CLI: <code>exposed-doors --scan</code></li>
    </ul>
    <div class="links">
      <span class="link" role="link" tabindex="0" onclick={() => onaction('open:site')} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && onaction('open:site')}>thehackerwire.com</span>
      <span class="link" role="link" tabindex="0" onclick={() => onaction('open:repo')} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && onaction('open:repo')}>github.com/thehackerwire/exposed-doors</span>
      <span class="muted">MIT licence</span>
    </div>
    <div class="actions">
      <button class="btn primary" onclick={onclose}>Close</button>
    </div>
  </div>
</Modal>

<style>
  .about :global(.banner) {
    margin-top: 0;
  }
  .ver {
    margin: -6px 0 10px;
    color: var(--muted);
  }
  p {
    margin: 0 0 8px;
  }
  ul {
    margin: 0 0 12px;
    padding-left: 18px;
  }
  li {
    margin: 2px 0;
  }
  code {
    font-family: var(--mono);
    background: var(--hover);
    padding: 1px 5px;
    border-radius: 3px;
  }
  .links {
    display: flex;
    gap: 16px;
    flex-wrap: wrap;
    margin-bottom: 14px;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  .muted {
    color: var(--muted);
  }
</style>
