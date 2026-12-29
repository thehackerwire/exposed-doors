import type { Options, Report, Settings } from './types';
import { buildMockReport } from './mock';

export interface Backend {
  mock: boolean;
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
  } else {
    instance = mockBackend();
  }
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
