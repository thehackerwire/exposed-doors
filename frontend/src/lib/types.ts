export interface Options {
  includeLoopback: boolean;
  includeIpv6: boolean;
  includeKernel: boolean;
  checkFirewall: boolean;
  checkShares: boolean;
  checkUpnp: boolean;
  checkResources: boolean;
  upnpTimeoutMs: number;
}

export interface HostInfo {
  hostname: string;
  platform: string;
  os: string;
  kernel: string;
  arch: string;
  uptime: string;
  user: string;
  isAdmin: boolean;
  ipv4: string[];
  ipv6: string[];
}

export interface Listener {
  proto: string;
  addr: string;
  port: number;
  pid: number;
  process: string;
  path: string;
  cmdline: string;
  user: string;
  exposure: string;
  service: string;
  note: string;
}

export interface InterfaceInfo {
  name: string;
  mac: string;
  ips: string[];
  up: boolean;
  loopback: boolean;
}

export interface FirewallProfile {
  name: string;
  state: string;
  policy: string;
  enabled: boolean;
}

export interface FirewallStatus {
  name: string;
  state: 'enabled' | 'disabled' | 'unknown' | string;
  blockAll: boolean;
  stealth: boolean;
  hasStealth: boolean;
  allowedApps: number;
  blockedApps: number;
  profiles: FirewallProfile[];
  details: string[];
  raw: string;
  error: string;
}

export interface Share {
  name: string;
  path: string;
  protocol: string;
  enabled: boolean;
  guest: boolean;
  readOnly: boolean;
  default: boolean;
  note: string;
}

export interface UPnPDevice {
  usn: string;
  st: string;
  location: string;
  server: string;
  friendlyName: string;
  from: string;
}

export interface ResourceUsage {
  cpuPercent: number;
  memUsed: number;
  memTotal: number;
  memPercent: number;
  diskPath: string;
  diskUsed: number;
  diskTotal: number;
  diskPercent: number;
}

export type Severity = 'critical' | 'high' | 'medium' | 'low' | 'info';

export interface Finding {
  severity: Severity;
  title: string;
  detail: string;
}

export interface Report {
  version: string;
  timestamp: string;
  durationMs: number;
  elevated: boolean;
  options: Options;
  host: HostInfo;
  exposure: number;
  grade: string;
  exposedCount: number;
  loopbackCount: number;
  hiddenLoopback: number;
  tcpSystemCount: number;
  tcpAttributed: number;
  listeners: Listener[];
  interfaces: InterfaceInfo[];
  firewall: FirewallStatus | null;
  shares: Share[];
  upnp: UPnPDevice[];
  resources: ResourceUsage | null;
  findings: Finding[];
  errors: string[];
}

export interface Progress {
  stage: string;
  percent: number;
  message: string;
}

export interface Settings {
  theme: 'light' | 'dark';
  options: Options;
  autoRefreshSec: number;
  lastExportDir: string;
  showConsole: boolean;
  windowWidth: number;
  windowHeight: number;
  windowMaximised: boolean;
}

export const DEFAULT_OPTIONS: Options = {
  includeLoopback: true,
  includeIpv6: true,
  includeKernel: false,
  checkFirewall: true,
  checkShares: true,
  checkUpnp: true,
  checkResources: true,
  upnpTimeoutMs: 2500,
};

export const DEFAULT_SETTINGS: Settings = {
  theme: 'dark',
  options: { ...DEFAULT_OPTIONS },
  autoRefreshSec: 0,
  lastExportDir: '',
  showConsole: false,
  windowWidth: 0,
  windowHeight: 0,
  windowMaximised: false,
};
