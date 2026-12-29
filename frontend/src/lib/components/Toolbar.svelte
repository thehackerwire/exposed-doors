<script lang="ts">
  import Icon from './Icon.svelte';
  import { fly } from 'svelte/transition';
  import { theme, scanning, report } from '../stores';

  let { onaction }: { onaction: (action: string) => void } = $props();

  let openMenu: 'menu' | 'export' | null = $state(null);

  function toggle(which: 'menu' | 'export') {
    openMenu = openMenu === which ? null : which;
  }

  function act(action: string) {
    openMenu = null;
    onaction(action);
  }

  function onWindowClick(e: MouseEvent) {
    const t = e.target as HTMLElement;
    if (!t.closest('.dropdown-wrap')) openMenu = null;
  }

  $effect(() => {
    window.addEventListener('click', onWindowClick);
    return () => window.removeEventListener('click', onWindowClick);
  });
</script>

<div class="toolbar">
  <div class="tb-group">
    <div class="dropdown-wrap">
      <button class="tb-item" class:gray={!openMenu} onclick={() => toggle('menu')} title="Menu">
        <Icon name="menu" />
        <span>Menu</span>
      </button>
      {#if openMenu === 'menu'}
        <div class="dropdown" transition:fly={{ y: -4, duration: 120 }}>
          <button onclick={() => act('scan')} disabled={$scanning}>Rescan this host</button>
          <button onclick={() => act('elevate')} disabled={$scanning}>Rescan as administrator…</button>
          <hr />
          <button onclick={() => act('export:json')} disabled={!$report}>Export as JSON</button>
          <button onclick={() => act('export:csv')} disabled={!$report}>Export as CSV</button>
          <button onclick={() => act('export:html')} disabled={!$report}>Export as HTML</button>
          <button onclick={() => act('export:txt')} disabled={!$report}>Export as TXT</button>
          <hr />
          <button onclick={() => act('settings')}>Settings</button>
          <button onclick={() => act('about')}>About Exposed Doors</button>
        </div>
      {/if}
    </div>
    <button class="tb-item" onclick={() => act('home')} title="Scroll to top">
      <Icon name="home" />
      <span>Home</span>
    </button>
    <button class="tb-item" onclick={() => act('about')} title="About">
      <Icon name="info" />
      <span>About</span>
    </button>
    <div class="dropdown-wrap">
      <button class="tb-item" onclick={() => toggle('export')} title="Export report" disabled={!$report}>
        <Icon name="export" />
        <span>Export</span>
      </button>
      {#if openMenu === 'export'}
        <div class="dropdown" transition:fly={{ y: -4, duration: 120 }}>
          <button onclick={() => act('export:json')}>JSON report</button>
          <button onclick={() => act('export:csv')}>CSV (listening ports)</button>
          <button onclick={() => act('export:html')}>HTML report</button>
          <button onclick={() => act('export:txt')}>Text report</button>
          <hr />
          <button onclick={() => act('copy:summary')}>Copy summary</button>
          <button onclick={() => act('copy:txt')}>Copy full text report</button>
        </div>
      {/if}
    </div>
    <button class="tb-item" onclick={() => act('theme')} title="Switch colour theme">
      {#if $theme === 'dark'}
        <Icon name="sun" />
        <span>Light</span>
      {:else}
        <Icon name="moon" />
        <span>Dark</span>
      {/if}
    </button>
  </div>

  <div class="tb-group">
    <button class="tb-item" class:spin={$scanning} onclick={() => act('scan')} disabled={$scanning} title="Audit this host (F5)">
      <Icon name={$scanning ? 'refresh' : 'audit'} />
      <span>{$scanning ? 'Scanning' : 'Audit'}</span>
    </button>
    <span class="tb-sep"></span>
    <button class="tb-item" onclick={() => act('goto:ports')} title="Listening ports">
      <Icon name="ports" />
      <span>Ports</span>
    </button>
    <button class="tb-item" onclick={() => act('goto:firewall')} title="Firewall status">
      <Icon name="shield" />
      <span>Firewall</span>
    </button>
    <button class="tb-item" onclick={() => act('goto:shares')} title="File shares">
      <Icon name="shares" />
      <span>Shares</span>
    </button>
    <button class="tb-item" onclick={() => act('goto:upnp')} title="UPnP / SSDP discovery">
      <Icon name="upnp" />
      <span>UPnP</span>
    </button>
    <span class="tb-sep"></span>
    <button class="tb-item" onclick={() => act('elevate')} disabled={$scanning} title="Rescan with administrator rights">
      <Icon name="key" />
      <span>Admin</span>
    </button>
    <button class="tb-item" onclick={() => act('settings')} title="Settings">
      <Icon name="settings" />
      <span>Settings</span>
    </button>
  </div>
</div>

<style>
  .toolbar {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    padding: 6px 10px 4px;
    background: var(--win-bg);
    border-bottom: 1px solid var(--border);
    user-select: none;
  }
  .tb-group {
    display: flex;
    align-items: flex-start;
    gap: 2px;
  }
  .tb-sep {
    width: 1px;
    height: 44px;
    margin: 4px 6px 0;
    background: var(--border);
  }
  .tb-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    min-width: 54px;
    padding: 6px 8px 5px;
    border: 0;
    border-radius: 4px;
    background: transparent;
    color: var(--text);
    cursor: pointer;
    font-size: 11px;
    line-height: 1;
  }
  .tb-item :global(svg) {
    color: var(--accent);
  }
  .tb-item.gray :global(svg) {
    color: var(--text);
  }
  .tb-item:hover:not(:disabled) {
    background: var(--hover);
  }
  .tb-item:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .tb-item.spin :global(svg) {
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  .dropdown-wrap {
    position: relative;
  }
  .dropdown {
    position: absolute;
    top: 100%;
    left: 0;
    z-index: 50;
    min-width: 230px;
    padding: 4px;
    background: var(--panel-bg);
    border: 1px solid var(--border);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.25);
  }
  .dropdown button {
    display: block;
    width: 100%;
    text-align: left;
    padding: 6px 10px;
    border: 0;
    background: transparent;
    color: var(--text);
    font-size: 12.5px;
    cursor: pointer;
  }
  .dropdown button:hover:not(:disabled) {
    background: var(--selected-bg);
    color: var(--selected-text);
  }
  .dropdown button:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .dropdown hr {
    border: 0;
    border-top: 1px solid var(--border);
    margin: 4px 2px;
  }
</style>
