<script lang="ts">
  import { onMount } from 'svelte';
  import Toolbar from './lib/components/Toolbar.svelte';
  import Sidebar from './lib/components/Sidebar.svelte';
  import Report from './lib/components/Report.svelte';
  import Console from './lib/components/Console.svelte';
  import SettingsDialog from './lib/components/SettingsDialog.svelte';
  import AboutDialog from './lib/components/AboutDialog.svelte';
  import ElevateDialog from './lib/components/ElevateDialog.svelte';
  import Toasts from './lib/components/Toasts.svelte';
  import Icon from './lib/components/Icon.svelte';
  import { initBackend, backend } from './lib/backend';
  import { DEFAULT_OPTIONS } from './lib/types';
  import { settings, report, scanning, progress, logs, showConsole, search, theme, isMock, appVersion, dialog, toast } from './lib/stores';
  import { scrollToSection } from './lib/format';

  let reportBody: HTMLDivElement | undefined = $state();
  let searchInput: HTMLInputElement | undefined = $state();
  let selected = $state('summary');
  let platform = $state('');
  let hydrated = $state(false);

  function applyTheme(t: string) {
    document.documentElement.dataset.theme = t;
  }

  async function persistSettings() {
    const s = $settings;
    if (!s) return;
    try {
      await backend().saveSettings(s);
    } catch (e) {
      toast(`Could not save settings: ${e instanceof Error ? e.message : String(e)}`, 'error');
    }
  }

  async function runScan(elevated = false) {
    if ($scanning) return;
    scanning.set(true);
    progress.set({ stage: 'start', percent: 0, message: 'Starting scan' });
    try {
      const opts = $settings?.options ?? DEFAULT_OPTIONS;
      const r = elevated ? await backend().scanElevated(opts) : await backend().scan(opts);
      report.set(r);
      search.set('');
      selected = 'summary';
      if (reportBody) reportBody.scrollTop = 0;
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e);
      toast(msg, 'error', 6000);
    } finally {
      scanning.set(false);
      progress.set(null);
    }
  }

  async function handleAction(action: string) {
    if (action.startsWith('goto:')) {
      const id = action.slice(5);
      selected = id;
      scrollToSection(id);
      return;
    }
    switch (action) {
      case 'scan':
        await runScan(false);
        break;
      case 'elevate':
        dialog.set('elevate');
        break;
      case 'home':
        selected = 'summary';
        if (reportBody) reportBody.scrollTo({ top: 0, behavior: 'smooth' });
        break;
      case 'about':
        dialog.set('about');
        break;
      case 'settings':
        dialog.set('settings');
        break;
      case 'theme': {
        const next = $theme === 'dark' ? 'light' : 'dark';
        applyTheme(next);
        theme.set(next);
        if ($settings) {
          settings.set({ ...$settings, theme: next });
          await persistSettings();
        }
        break;
      }
      case 'toggle:console':
        showConsole.update((v) => !v);
        break;
      case 'clear':
        await backend().clearReport();
        report.set(null);
        toast('Report cleared', 'info');
        break;
      case 'copy:summary':
      case 'copy:txt':
        try {
          await backend().copy(action === 'copy:summary' ? 'summary' : 'txt');
          toast('Copied to clipboard', 'ok');
        } catch (e) {
          toast(`Copy failed: ${e instanceof Error ? e.message : String(e)}`, 'error');
        }
        break;
      case 'open:site':
        await backend().openURL('https://thehackerwire.com');
        break;
      case 'open:repo':
        await backend().openURL('https://github.com/thehackerwire/exposed-doors');
        break;
      default:
        if (action.startsWith('export:')) {
          const kind = action.slice(7);
          try {
            const path = await backend().exportReport(kind);
            if (path) toast(`Exported ${kind.toUpperCase()} report to ${path}`, 'ok', 6000);
            else toast('Export cancelled');
          } catch (e) {
            toast(`Export failed: ${e instanceof Error ? e.message : String(e)}`, 'error', 6000);
          }
        }
    }
  }

  function onKey(e: KeyboardEvent) {
    if (e.key === 'F5') {
      e.preventDefault();
      runScan(false);
    } else if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'f') {
      e.preventDefault();
      searchInput?.focus();
      searchInput?.select();
    } else if (e.key === 'Escape') {
      dialog.set('none');
    }
  }

  onMount(() => {
    void (async () => {
      applyTheme('dark');
      const b = await initBackend();
      isMock.set(b.mock);
      appVersion.set(await b.version());
      platform = await b.platform();
      const s = await b.getSettings();
      settings.set(s);
      theme.set(s.theme);
      applyTheme(s.theme);
      showConsole.set(s.showConsole);
      const [r, l] = await Promise.all([b.getReport(), b.getLogs()]);
      logs.set(l);
      b.onEvent('scan:progress', (p) => progress.set(p as never));
      b.onEvent('app:log', (line) => logs.update((x) => [...x.slice(-399), String(line)]));
      hydrated = true;
      if (r) report.set(r);
      else await runScan(false);
    })();
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });

  $effect(() => {
    const v = $showConsole;
    const s = $settings;
    if (!hydrated || !s || s.showConsole === v) return;
    const next = { ...s, showConsole: v };
    settings.set(next);
    void persistSettings();
  });

  $effect(() => {
    const sec = $settings?.autoRefreshSec ?? 0;
    if (!sec) return;
    const id = window.setInterval(() => {
      if (!document.hidden && !$scanning && $report) runScan(false);
    }, sec * 1000);
    return () => window.clearInterval(id);
  });
</script>

<Toolbar onaction={handleAction} />

<div class="main">
  <Sidebar onaction={handleAction} {selected} />
  <div class="report">
    <div class="report-head">
      <span class="title">Report</span>
      <div class="search">
        <span>Search:</span>
        <input bind:this={searchInput} bind:value={$search} placeholder="" spellcheck="false" aria-label="Search report" />
      </div>
      <button class="sq" title="Scroll to top" onclick={() => reportBody?.scrollTo({ top: 0, behavior: 'smooth' })}>▲</button>
      <button class="sq" title="Scroll to bottom" onclick={() => reportBody?.scrollTo({ top: reportBody.scrollHeight, behavior: 'smooth' })}>▼</button>
      <button class="sq" title="Clear report" onclick={() => handleAction('clear')} disabled={!$report}>✕</button>
    </div>
    <div class="report-body-wrap" bind:this={reportBody}>
      <Report onaction={handleAction} />
    </div>
  </div>
</div>

<Console />

<div class="statusbar">
  <span>{$report?.host.hostname ?? 'This host'}</span>
  <span class="right">
    {#if $isMock}<span class="pill">browser preview</span>{/if}
    <span>v{$appVersion}</span>
    {#if platform}<span>· {platform}</span>{/if}
    <span>· {$report ? ($report.elevated || $report.host.isAdmin ? 'administrator' : 'standard user') : ''}</span>
  </span>
</div>

{#if $dialog === 'settings'}
  <SettingsDialog onclose={() => dialog.set('none')} />
{:else if $dialog === 'about'}
  <AboutDialog onclose={() => dialog.set('none')} onaction={handleAction} />
{:else if $dialog === 'elevate'}
  <ElevateDialog onclose={() => dialog.set('none')} onconfirm={() => { dialog.set('none'); runScan(true); }} />
{/if}

<Toasts />

<style>
  .main {
    display: grid;
    grid-template-columns: 236px minmax(0, 1fr);
    gap: 10px;
    padding: 10px 10px 6px;
    min-height: 0;
  }
  .report {
    display: flex;
    flex-direction: column;
    min-height: 0;
    background: var(--panel-bg);
    border: 1px solid var(--border);
  }
  .report-head {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 8px 4px 12px;
    background: var(--panel-head);
    border-bottom: 1px solid var(--border);
    font-size: 13px;
    user-select: none;
  }
  .title {
    font-weight: 600;
    margin-right: auto;
  }
  .search {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--muted);
  }
  .search input {
    width: 200px;
    font: inherit;
    color: var(--text);
    background: var(--input-bg);
    border: 1px solid var(--border);
    padding: 3px 6px;
  }
  .search input:focus {
    outline: 1px solid var(--accent);
  }
  .sq {
    width: 24px;
    height: 22px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 1px solid var(--border);
    background: var(--panel-bg);
    color: var(--text);
    font-size: 10px;
    cursor: pointer;
    border-radius: 2px;
  }
  .sq:hover:not(:disabled) {
    background: var(--hover);
  }
  .sq:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .report-body-wrap {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow: auto;
  }
  .statusbar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 4px 12px;
    background: var(--win-bg);
    border-top: 1px solid var(--border);
    font-size: 12px;
    color: var(--text);
  }
  .right {
    display: flex;
    gap: 6px;
    align-items: center;
  }
  .pill {
    font-size: 10px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    padding: 1px 6px;
    border: 1px solid var(--accent);
    color: var(--accent);
    border-radius: 3px;
  }
</style>
