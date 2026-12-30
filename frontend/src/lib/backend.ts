import type { Options, Report, Settings } from './types';
import { buildMockReport } from './mock';

export interface Backend {
  mock: boolean;
  canPickFolder?: boolean;
  getSettings(): Promise<Settings>;
  saveSettings(s: Settings): Promise<void>;
  getReport(): Promise<Report | null>;
  scan(opts: Options): Promise<Report>;
  scanElevated(opts: Options): Promise<Report>;
  clearReport(): Promise<void>;
  exportReport(kind: string): Promise<string>;
  copy(kind: string): Promise<void>;
  pickFolder(): Promise<string>;
  openURL(url: string): Promise<void>;
  getLogs(): Promise<string[]>;
  version(): Promise<string>;
  platform(): Promise<string>;
  configDir(): Promise<string>;
  onEvent(name: string, cb: (data: unknown) => void): void;
}

type EventHandler = (data: unknown) => void;

function realBackend(go: Record<string, (...a: unknown[]) => Promise<unknown>>, runtime: { EventsOnMultiple: (n: string, cb: EventHandler, max: number) => void }): Backend {
  const call = <T,>(name: string, ...args: unknown[]): Promise<T> => {
    const fn = go[name];
    if (!fn) {
      return Promise.reject(new Error(`backend method ${name} is not available`));
    }
    return fn(...args) as Promise<T>;
  };
  return {
    mock: false,
    canPickFolder: true,
    getSettings: () => call<Settings>('GetSettings'),
    saveSettings: (s) => call<void>('SaveSettings', s),
    getReport: () => call<Report | null>('GetReport'),
    scan: (opts) => call<Report>('Scan', opts),
    scanElevated: (opts) => call<Report>('ScanElevated', opts),
    clearReport: () => call<void>('ClearReport'),
    exportReport: (kind) => call<string>('Export', kind),
    copy: (kind) => call<void>('Copy', kind),
    pickFolder: () => call<string>('PickFolder'),
    openURL: (url) => call<void>('OpenURL', url),
    getLogs: () => call<string[]>('GetLogs'),
    version: () => call<string>('Version'),
    platform: () => call<string>('Platform'),
    configDir: () => call<string>('ConfigDir'),
    onEvent: (name, cb) => runtime.EventsOnMultiple(name, cb, -1),
  };
}

interface WebInfo {
  mode: string;
  version: string;
  platform: string;
  configDir: string;
}

const allowedHosts = new Set(['thehackerwire.com', 'github.com', 'wails.io']);

function webBackend(info: WebInfo): Backend {
  let es: EventSource | null = null;
  const ensureES = () => {
    if (!es) {
      es = new EventSource('/api/events', { withCredentials: true });
    }
    return es;
  };

  async function req<T>(path: string, init?: RequestInit): Promise<T> {
    const res = await fetch(path, { credentials: 'same-origin', ...init });
    if (!res.ok) {
      let msg = `${res.status} ${res.statusText}`;
      try {
        const body = (await res.json()) as { error?: string };
        if (body.error) msg = body.error;
      } catch {
        // ignore non-JSON error body
      }
      throw new Error(msg);
    }
    if (res.status === 204) return undefined as T;
    return (await res.json()) as T;
  }

  return {
    mock: false,
    canPickFolder: false,
    getSettings: () => req<Settings>('/api/settings'),
    saveSettings: (s) =>
      req<void>('/api/settings', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(s),
      }),
    getReport: () => req<Report | null>('/api/report'),
    scan: (opts) =>
      req<Report>('/api/scan', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(opts),
      }),
    scanElevated: (opts) =>
      req<Report>('/api/scan-elevated', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(opts),
      }),
    clearReport: () => req<void>('/api/report', { method: 'DELETE' }),
    exportReport: async (kind) => {
      const res = await fetch(`/api/export?format=${encodeURIComponent(kind)}`, { credentials: 'same-origin' });
      if (!res.ok) {
        let msg = `${res.status} ${res.statusText}`;
        try {
          const body = (await res.json()) as { error?: string };
          if (body.error) msg = body.error;
        } catch {
          // ignore
        }
        throw new Error(msg);
      }
      const disp = res.headers.get('Content-Disposition') ?? '';
      const match = /filename="([^"]+)"/.exec(disp);
      const filename = match?.[1] ?? `exposed-doors-report.${kind}`;
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = filename;
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
      return filename;
    },
    copy: async (kind) => {
      const { text } = await req<{ text: string }>(`/api/copy?kind=${encodeURIComponent(kind)}`);
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(text);
        return;
      }
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      ta.remove();
    },
    pickFolder: async () => '',
    openURL: async (raw) => {
      const u = new URL(raw);
      if (u.protocol !== 'https:') throw new Error('only https links can be opened');
      if (!allowedHosts.has(u.hostname) && !u.hostname.endsWith('.github.com')) {
        throw new Error('link is not on the allow-list');
      }
      window.open(raw, '_blank', 'noopener,noreferrer');
    },
    getLogs: () => req<string[]>('/api/logs'),
    version: async () => info.version,
    platform: async () => info.platform,
    configDir: async () => info.configDir,
    onEvent: (name, cb) => {
      ensureES().addEventListener(name, (e) => {
        try {
          cb(JSON.parse((e as MessageEvent).data));
        } catch {
          cb((e as MessageEvent).data);
        }
      });
    },
  };
}

function mockBackend(): Backend {
  const handlers = new Map<string, EventHandler[]>();
  const emit = (name: string, data: unknown) => (handlers.get(name) ?? []).forEach((h) => h(data));
  const settings: Settings = {
    theme: 'dark',
    options: {
      includeLoopback: true,
      includeIpv6: true,
      includeKernel: false,
      checkFirewall: true,
      checkShares: true,
      checkUpnp: true,
      checkResources: true,
      upnpTimeoutMs: 2500,
    },
    autoRefreshSec: 0,
    lastExportDir: '',
    showConsole: false,
    windowWidth: 0,
    windowHeight: 0,
    windowMaximised: false,
  };
  let current: Report | null = buildMockReport();
  const stages: [string, number, string][] = [
    ['interfaces', 5, 'Enumerating network interfaces'],
    ['host', 15, 'Collecting host information'],
    ['ports', 30, 'Enumerating listening sockets'],
    ['firewall', 50, 'Checking firewall posture'],
    ['shares', 62, 'Checking file shares'],
    ['resources', 74, 'Sampling CPU, memory and disk'],
    ['upnp', 84, 'Waiting for UPnP responses'],
    ['analysis', 94, 'Scoring exposure'],
    ['done', 100, 'Scan completed in 1.8s'],
  ];
  const scan = async (opts: Options) => {
    settings.options = opts;
    emit('app:log', `${timeNow()}  Scan started (mock mode)`);
    for (const [stage, percent, message] of stages) {
      await sleep(140);
      emit('scan:progress', { stage, percent, message });
    }
    current = buildMockReport();
    emit('app:log', `${timeNow()}  Scan finished in 1.8s: ${current.listeners.length} listeners (${current.exposedCount} exposed), exposure ${current.exposure}/100`);
    return current;
  };
  return {
    mock: true,
    canPickFolder: true,
    getSettings: async () => ({ ...settings }),
    saveSettings: async (s) => {
      Object.assign(settings, s);
      emit('app:log', `${timeNow()}  Settings saved`);
    },
    getReport: async () => current,
    scan,
    scanElevated: async (opts) => {
      const r = await scan(opts);
      r.elevated = true;
      r.host.isAdmin = true;
      r.findings = r.findings.filter((f) => f.severity !== 'info');
      return r;
    },
    clearReport: async () => {
      current = null;
    },
    exportReport: async (kind) => `/Users/demo/Reports/exposed-doors-demo-host.${kind}`,
    copy: async () => undefined,
    pickFolder: async () => '/Users/demo/Reports',
    openURL: async (url) => {
      window.open(url, '_blank');
    },
    getLogs: async () => [`${timeNow()}  Mock backend active - running outside the desktop shell`],
    version: async () => '1.0.0-mock',
    platform: async () => 'browser',
    configDir: async () => '(not persisted in mock mode)',
    onEvent: (name, cb) => {
      const list = handlers.get(name) ?? [];
      list.push(cb);
      handlers.set(name, list);
    },
  };
}

let instance: Backend | null = null;

export async function initBackend(): Promise<Backend> {
  if (instance) return instance;
  const w = window as unknown as { go?: { main?: { App?: Record<string, (...a: unknown[]) => Promise<unknown>> } } };
  if (w.go?.main?.App) {
    const [go, runtime] = await Promise.all([import('../../wailsjs/go/main/App'), import('../../wailsjs/runtime/runtime')]);
    instance = realBackend(go as unknown as Record<string, (...a: unknown[]) => Promise<unknown>>, runtime as unknown as { EventsOnMultiple: (n: string, cb: EventHandler, max: number) => void });
    return instance;
  }
  try {
    const res = await fetch('/api/info', { credentials: 'same-origin' });
    if (res.ok) {
      const info = (await res.json()) as Partial<WebInfo>;
      if (info.mode === 'web' && info.version && info.platform) {
        instance = webBackend({
          mode: 'web',
          version: info.version,
          platform: info.platform,
          configDir: info.configDir ?? '',
        });
        return instance;
      }
    }
  } catch {
    // not served by the local Go web backend; fall back to mock mode
  }
  instance = mockBackend();
  return instance;
}

export function backend(): Backend {
  if (!instance) throw new Error('backend not initialised');
  return instance;
}

export const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms));

function timeNow() {
  return new Date().toTimeString().slice(0, 8);
}
