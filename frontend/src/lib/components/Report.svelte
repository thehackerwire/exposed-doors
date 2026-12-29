<script lang="ts">
  import { report, scanning, progress, search } from '../stores';
  import { bar, fmtBytes, endpoint, gradeColor, severityColor } from '../format';
  import Banner from './Banner.svelte';
  import Icon from './Icon.svelte';

  let { onaction }: { onaction: (action: string) => void } = $props();

  type SortKey = 'proto' | 'addr' | 'port' | 'pid' | 'process' | 'user' | 'exposure' | 'service';
  let sortKey = $state<SortKey>('port');
  let sortDir = $state<1 | -1>(1);
  let expanded = $state<number | null>(null);

  const limited = $derived(!!$report && !$report.elevated && !$report.host.isAdmin);

  function count(sev: string): number {
    return $report?.findings.filter((f) => f.severity === sev).length ?? 0;
  }

  function sort(key: SortKey) {
    if (key === sortKey) sortDir = sortDir === 1 ? -1 : 1;
    else {
      sortKey = key;
      sortDir = 1;
    }
  }

  const rows = $derived.by(() => {
    const list = [...($report?.listeners ?? [])];
    const q = $search.trim().toLowerCase();
    const filtered = q
      ? list.filter((l) =>
          [l.proto, l.addr, String(l.port), String(l.pid), l.process, l.user, l.path, l.service, l.exposure, l.cmdline]
            .join(' ')
            .toLowerCase()
            .includes(q),
        )
      : list;
    const dir = sortDir;
    const exposureRank = (e: string) => (e === 'loopback' ? 9 : e === 'wildcard' ? 0 : e === 'network' ? 1 : 2);
    filtered.sort((a, b) => {
      switch (sortKey) {
        case 'port':
          return (a.port - b.port) * dir;
        case 'pid':
          return (a.pid - b.pid) * dir;
        case 'exposure':
          return (exposureRank(a.exposure) - exposureRank(b.exposure)) * dir;
        default: {
          const av = String(a[sortKey]).toLowerCase();
          const bv = String(b[sortKey]).toLowerCase();
          return av.localeCompare(bv) * dir;
        }
      }
    });
    return filtered;
  });

  const autoCols = $derived([
    ['proto', 'PROTO', '60px'],
    ['addr', 'ADDRESS', 'minmax(110px, 1.4fr)'],
    ['port', 'PORT', '64px'],
    ['pid', 'PID', '62px'],
    ['process', 'PROCESS', 'minmax(120px, 1.6fr)'],
    ['user', 'USER', 'minmax(90px, 1fr)'],
    ['exposure', 'EXPOSURE', '96px'],
    ['service', 'SERVICE', 'minmax(100px, 1.2fr)'],
  ] as [SortKey, string, string][]);

  function diskLabel(p: string): string {
    const parts = p.split(/[\\/]/).filter(Boolean);
    return parts.length ? parts[parts.length - 1] : p;
  }
</script>

<div class="report-body mono">
  {#if !$report}
    {#if $scanning && $progress}
      <div class="empty">
        <Banner />
        <div class="scanline">
          <span class="bar">{bar($progress.percent)}</span>
          <span class="pct">{$progress.percent}%</span>
        </div>
        <div class="muted">{$progress.message}…</div>
      </div>
    {:else}
      <div class="empty">
        <Banner />
        <div class="muted">No report yet. Press <b>Audit</b> to scan this host.</div>
        <button class="btn primary" onclick={() => onaction('scan')}>Start audit</button>
      </div>
    {/if}
  {:else}
    <Banner />

    <div class="headline" id="summary">
      <span class="ok"><Icon name="check" size={14} /> Audit completed in {($report.durationMs / 1000).toFixed(1)}s</span>
      <span class="muted">{$report.timestamp ? new Date($report.timestamp).toLocaleString() : ''}</span>
      {#if $report.elevated}
        <span class="badge elev">ELEVATED</span>
      {/if}
    </div>
    <div class="hostline">
      Host <b>{$report.host.hostname}</b> · {$report.host.os} · up {$report.host.uptime || '-'} · user {$report.host.user}
      {#if $report.host.ipv4.length}
        · {$report.host.ipv4.join(', ')}
      {/if}
    </div>
    {#if limited}
      <div class="notice">
        <Icon name="alert" size={15} />
        <span
          >Limited visibility: listeners owned by other users and some firewall details are hidden.
          {#if $report.tcpSystemCount > $report.tcpAttributed}
            {$report.tcpSystemCount - $report.tcpAttributed} TCP socket(s) could not be attributed.
          {/if}</span
        >
        <button class="btn" onclick={() => onaction('elevate')} disabled={$scanning}>Rescan as administrator</button>
      </div>
    {/if}

    <div class="sec">
      <div class="sec-title">Exposure Score:</div>
      <div class="sec-rule"></div>
      <div class="kv">
        <span class="k">Exposure</span>
        <span class="v"><span class="bar">{bar($report.exposure)}</span> <b class="pct">{$report.exposure}/100</b> <b style="color:{gradeColor($report.grade)}">{$report.grade}</b></span>
        <span class="k">Exposed listeners</span><span class="v" class:bad={$report.exposedCount > 0}>{$report.exposedCount}{#if $report.exposedCount}{' '}(reachable from the network){/if}</span>
        <span class="k">Loopback-only</span><span class="v good">{$report.loopbackCount}</span>
        <span class="k">Firewall</span>
        <span class="v" class:good={$report.firewall?.state === 'enabled'} class:bad={$report.firewall?.state === 'disabled'} class:warn={$report.firewall && $report.firewall.state !== 'enabled' && $report.firewall.state !== 'disabled'}>
          {#if $report.firewall}{$report.firewall.state} · {$report.firewall.name}{:else}not checked{/if}
        </span>
        <span class="k">File shares enabled</span><span class="v" class:warn={$report.shares.some((s) => s.enabled)}>{$report.shares.filter((s) => s.enabled).length}</span>
        <span class="k">UPnP devices</span><span class="v">{$report.upnp.length}</span>
        <span class="k">Findings</span>
        <span class="v finds">
          {#each ['critical', 'high', 'medium', 'low', 'info'] as sev}
            {#if count(sev)}<span style="color:{severityColor(sev)}">{count(sev)} {sev}</span>{/if}
          {/each}
          {#if !$report.findings.length}<span class="good">none</span>{/if}
        </span>
        <span class="k">Score basis</span><span class="v muted">0 = sealed · 100 = wide open. Firewall, exposed ports, shares and UPnP contribute.</span>
      </div>
    </div>

    {#if $report.resources}
      <div class="sec" id="resources">
        <div class="sec-title">Operating System: {$report.host.os}</div>
        <div class="sec-rule"></div>
        <div class="kv res">
          <span class="k">CPU Usage</span>
          <span class="v"><span class="bar">{bar($report.resources.cpuPercent)}</span> <span class="pct">{$report.resources.cpuPercent.toFixed(1)}%</span></span>
          <span class="k">Memory Usage</span>
          <span class="v"><span class="bar">{bar($report.resources.memPercent)}</span> <span class="pct">{$report.resources.memPercent.toFixed(1)}%</span> <span class="muted">({fmtBytes($report.resources.memUsed)} / {fmtBytes($report.resources.memTotal)})</span></span>
          <span class="k">Disk Usage ({diskLabel($report.resources.diskPath)})</span>
          <span class="v"><span class="bar">{bar($report.resources.diskPercent)}</span> <span class="pct">{$report.resources.diskPercent.toFixed(1)}%</span> <span class="muted">({fmtBytes($report.resources.diskUsed)} / {fmtBytes($report.resources.diskTotal)})</span></span>
          <span class="k">Kernel</span><span class="v muted">{$report.host.kernel} · {$report.host.arch}</span>
        </div>
      </div>
    {/if}

    <div class="sec" id="interfaces">
      <div class="sec-title">Network Interfaces ({$report.interfaces.length}):</div>
      <div class="sec-rule"></div>
      {#if !$report.interfaces.length}
        <div class="muted">No interfaces with addresses found.</div>
      {:else}
        <div class="tbl">
          <div class="tr th"><span>NAME</span><span>MAC</span><span>ADDRESSES</span><span>STATE</span></div>
          {#each $report.interfaces as i (i.name)}
            <div class="tr">
              <span>{i.name}</span>
              <span class="muted">{i.mac}</span>
              <span>{i.ips.join(', ')}</span>
              <span class:good={i.up}>{i.up ? 'up' : 'down'}{#if i.loopback} · loopback{/if}</span>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    <div class="sec" id="ports">
      <div class="sec-title">
        Listening Ports ({$report.listeners.length})
        {#if $report.hiddenLoopback}<span class="muted">· {$report.hiddenLoopback} loopback-only hidden</span>{/if}
        {#if $search.trim() && rows.length !== $report.listeners.length}<span class="muted">· {rows.length} match "{ $search.trim() }"</span>{/if}
        <span class="hint">click a row for path and command line · click a header to sort</span>
      </div>
      <div class="sec-rule"></div>
      <div class="ports" style="grid-template-columns:{autoCols.map((c) => c[2]).join(' ')}">
        {#each autoCols as [key, label] (key)}
          <button class="th" onclick={() => sort(key)}>{label}{#if sortKey === key}<span class="arrow">{sortDir === 1 ? '▲' : '▼'}</span>{/if}</button>
        {/each}
        {#each rows as l, i (i)}
          <div class="cell proto">{l.proto}</div>
          <div class="cell addr" title={l.addr}>{l.addr || '*'}</div>
          <div class="cell port">{l.port}</div>
          <div class="cell pid">{l.pid || '-'}</div>
          <button class="cell proc" class:clickable={!!l.path || !!l.cmdline || !!l.note} onclick={() => (expanded = expanded === i ? null : i)} title={l.path || l.process}>
            {l.process}{#if l.note}<span class="muted"> *</span>{/if}
          </button>
          <div class="cell user" title={l.user}>{l.user}</div>
          <div class="cell expo {l.exposure}">{l.exposure}</div>
          <div class="cell svc">{l.service}</div>
          {#if expanded === i}
            <div class="detail">
              {#if l.path}<div><span class="muted">path:</span> {l.path}</div>{/if}
              {#if l.cmdline}<div><span class="muted">cmd:</span> {l.cmdline}</div>{/if}
              {#if l.note}<div><span class="muted">note:</span> {l.note}</div>{/if}
              {#if !l.path && !l.cmdline && !l.note}<div class="muted">No further details available.</div>{/if}
            </div>
          {/if}
        {/each}
        {#if !rows.length}
          <div class="cell muted" style="grid-column:1/-1">No listening ports match the current filter.</div>
        {/if}
      </div>
      {#if $report.tcpSystemCount > $report.tcpAttributed}
        <div class="muted small">System reports {$report.tcpSystemCount} listening TCP sockets; {$report.tcpAttributed} attributed to a process{#if limited} — an elevated scan attributes the rest{/if}.</div>
      {/if}
    </div>

    {#if $report.firewall}
      <div class="sec" id="firewall">
        <div class="sec-title">Firewall Status:</div>
        <div class="sec-rule"></div>
        <div class="kv">
          <span class="k">Product</span><span class="v">{$report.firewall.name}</span>
          <span class="k">State</span>
          <span class="v" class:good={$report.firewall.state === 'enabled'} class:bad={$report.firewall.state === 'disabled'} class:warn={$report.firewall.state !== 'enabled' && $report.firewall.state !== 'disabled'}>
            {$report.firewall.state.toUpperCase()}
          </span>
          {#if $report.firewall.hasStealth}
            <span class="k">Stealth mode</span><span class="v" class:bad={!$report.firewall.stealth}>{$report.firewall.stealth ? 'on' : 'off'}</span>
          {/if}
          <span class="k">Block all incoming</span><span class="v">{$report.firewall.blockAll ? 'yes' : 'no'}</span>
          {#if $report.firewall.allowedApps || $report.firewall.blockedApps}
            <span class="k">Application rules</span><span class="v">{$report.firewall.allowedApps} allowed · {$report.firewall.blockedApps} blocked</span>
          {/if}
          {#each $report.firewall.profiles as p (p.name)}
            <span class="k">Profile · {p.name}</span><span class="v" class:bad={!p.enabled}>{p.state}{#if p.policy} · {p.policy}{/if}</span>
          {/each}
          {#each $report.firewall.details as d, i (i)}
            <span class="k">{i === 0 ? 'Details' : ''}</span><span class="v muted">{d}</span>
          {/each}
          {#if $report.firewall.error}
            <span class="k">Error</span><span class="v warn">{$report.firewall.error}</span>
          {/if}
        </div>
      </div>
    {/if}

    {#if $report.shares.length}
      <div class="sec" id="shares">
        <div class="sec-title">File Shares ({$report.shares.length}):</div>
        <div class="sec-rule"></div>
        <div class="tbl">
          <div class="tr th"><span>PROTOCOL</span><span>PATH</span><span>NAME</span><span>ENABLED</span><span>ACCESS</span></div>
          {#each $report.shares as s, i (i)}
            <div class="tr">
              <span>{s.protocol}</span>
              <span title={s.note || ''}>{s.path}</span>
              <span>{s.name}{#if s.default}<span class="muted"> (default)</span>{/if}</span>
              <span class:good={s.enabled}>{s.enabled ? 'yes' : 'no'}</span>
              <span class:bad={s.guest}>{#if s.guest}guest allowed{:else if s.readOnly}read-only{:else if s.enabled}authenticated{/if}</span>
            </div>
          {/each}
        </div>
      </div>
    {/if}

    {#if $report.upnp.length || $report.options.checkUpnp}
      <div class="sec" id="upnp">
        <div class="sec-title">UPnP / SSDP Devices ({$report.upnp.length}):</div>
        <div class="sec-rule"></div>
        {#if !$report.upnp.length}
          <div class="muted">No UPnP devices answered SSDP discovery on the local network.</div>
        {:else}
          <div class="tbl">
            <div class="tr th"><span>DEVICE</span><span>FROM</span><span>LOCATION</span></div>
            {#each $report.upnp as d, i (i)}
              <div class="tr">
                <span title={d.server}>{d.friendlyName || d.usn}</span>
                <span>{d.from}</span>
                <span class="muted">{d.location}</span>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}

    <div class="sec" id="findings">
      <div class="sec-title">Findings ({$report.findings.length}):</div>
      <div class="sec-rule"></div>
      {#if !$report.findings.length}
        <div class="good">No findings. This host exposes nothing beyond loopback services.</div>
      {:else}
        {#each $report.findings as f, i (i)}
          <div class="finding" style="--sev:{severityColor(f.severity)}">
            <div class="f-head"><span class="f-sev">{f.severity.toUpperCase()}</span><span class="f-title">{f.title}</span></div>
            {#if f.detail}<div class="f-detail muted">{f.detail}</div>{/if}
          </div>
        {/each}
      {/if}
    </div>

    {#if $report.errors.length}
      <div class="sec" id="errors">
        <div class="sec-title">Warnings ({$report.errors.length}):</div>
        <div class="sec-rule"></div>
        {#each $report.errors as e, i (i)}
          <div class="warn-text">! {e}</div>
        {/each}
      </div>
    {/if}

    <div class="footer">
      Generated by <span class="link" role="link" tabindex="0" onclick={() => onaction('open:site')} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && onaction('open:site')}>Exposed Doors</span> v{$report.version} ·
      <span class="link" role="link" tabindex="0" onclick={() => onaction('open:repo')} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && onaction('open:repo')}>source on GitHub</span> ·
      <span class="link" role="link" tabindex="0" onclick={() => onaction('export:html')} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && onaction('export:html')}>export this report</span>
    </div>
  {/if}
</div>

<style>
  .report-body {
    flex: 1;
    min-height: 0;
    padding: 14px 18px 18px;
    font-size: 13px;
    line-height: 1.5;
  }
  .empty {
    display: flex;
    flex-direction: column;
    gap: 14px;
    align-items: flex-start;
  }
  .scanline {
    display: flex;
    gap: 10px;
    align-items: center;
  }
  .scanline .pct {
    min-width: 44px;
  }
  .headline {
    display: flex;
    gap: 14px;
    align-items: center;
    flex-wrap: wrap;
    margin-bottom: 4px;
  }
  .ok {
    color: var(--green);
    display: inline-flex;
    gap: 4px;
    align-items: center;
  }
  .badge {
    font-size: 10px;
    letter-spacing: 0.08em;
    padding: 1px 6px;
    border: 1px solid currentColor;
    border-radius: 3px;
  }
  .badge.elev {
    color: var(--accent);
  }
  .hostline {
    margin-bottom: 10px;
  }
  .notice {
    display: flex;
    gap: 10px;
    align-items: center;
    flex-wrap: wrap;
    padding: 8px 10px;
    margin: 6px 0 12px;
    border: 1px solid var(--orange);
    border-left-width: 4px;
    color: var(--orange);
  }
  .notice span {
    flex: 1;
    color: var(--text);
  }
  .sec {
    margin: 14px 0 4px;
    scroll-margin-top: 8px;
  }
  .sec-title {
    font-weight: 600;
    margin-bottom: 2px;
  }
  .sec-title .hint {
    font-weight: 400;
    color: var(--muted);
    font-size: 11.5px;
    margin-left: 10px;
  }
  .sec-rule {
    border-bottom: 1px dashed var(--border);
    margin-bottom: 8px;
  }
  .kv {
    display: grid;
    grid-template-columns: 200px 1fr;
    column-gap: 12px;
    row-gap: 2px;
    padding-left: 10px;
  }
  .kv.res {
    grid-template-columns: 230px 1fr;
  }
  .kv .k {
    color: var(--text);
  }
  .bar {
    letter-spacing: -1px;
  }
  .pct {
    display: inline-block;
    min-width: 70px;
  }
  .finds {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 12px;
  }
  .muted {
    color: var(--muted);
  }
  .small {
    font-size: 12px;
    margin-top: 6px;
  }
  .good {
    color: var(--green);
  }
  .bad {
    color: var(--red);
  }
  .warn {
    color: var(--orange);
  }
  .warn-text {
    color: var(--orange);
  }
  .tbl .tr {
    display: grid;
    grid-template-columns: 90px minmax(200px, 1.4fr) minmax(140px, 1fr) 120px 160px;
    gap: 8px;
    padding: 2px 0 2px 10px;
  }
  .tbl .tr.th,
  .ports .th {
    color: var(--muted);
    font-size: 11px;
    letter-spacing: 0.04em;
  }
  .tbl .tr:not(.th):hover {
    background: var(--hover);
  }
  .tbl .tr > span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .ports {
    display: grid;
    align-items: center;
    column-gap: 8px;
    padding-left: 10px;
  }
  .ports .th {
    text-align: left;
    background: transparent;
    border: 0;
    padding: 2px 0 4px;
    cursor: pointer;
    border-bottom: 1px solid var(--border);
    font-family: var(--mono);
  }
  .ports .th:hover {
    color: var(--text);
  }
  .ports .arrow {
    margin-left: 3px;
    color: var(--accent);
  }
  .cell {
    padding: 2px 0;
    border-bottom: 1px solid var(--row-line);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    background: transparent;
    border-left: 0;
    border-right: 0;
    border-top: 0;
    text-align: left;
    font-family: var(--mono);
    font-size: 13px;
    color: var(--text);
  }
  .cell.proc.clickable {
    cursor: pointer;
    text-decoration: underline dotted;
    text-decoration-color: var(--muted);
    text-underline-offset: 3px;
  }
  .cell.proc:hover {
    color: var(--accent);
  }
  .cell.port {
    color: var(--accent);
    font-weight: 600;
  }
  .cell.exo.wildcard,
  .cell.exo.network {
    color: var(--red);
  }
  .cell.exo.link-local {
    color: var(--orange);
  }
  .cell.exo.loopback {
    color: var(--green);
  }
  .cell.exo.unknown {
    color: var(--muted);
  }
  .detail {
    grid-column: 1 / -1;
    padding: 4px 0 8px 16px;
    border-bottom: 1px solid var(--row-line);
    color: var(--text);
    font-size: 12px;
    word-break: break-all;
  }
  .finding {
    border-left: 3px solid var(--sev);
    padding: 3px 0 3px 10px;
    margin: 0 0 6px 10px;
  }
  .f-head {
    display: flex;
    gap: 10px;
    align-items: baseline;
  }
  .f-sev {
    color: var(--sev);
    font-weight: 700;
    font-size: 11.5px;
    letter-spacing: 0.05em;
    min-width: 64px;
  }
  .f-title {
    color: var(--text);
  }
  .f-detail {
    padding-left: 74px;
    font-size: 12px;
  }
  .footer {
    margin-top: 28px;
    padding-top: 10px;
    border-top: 1px solid var(--row-line);
    color: var(--muted);
    font-size: 12px;
  }
</style>
