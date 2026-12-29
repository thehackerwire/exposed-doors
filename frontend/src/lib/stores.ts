import { writable } from 'svelte/store';
import type { Progress, Report, Settings } from './types';

export const settings = writable<Settings | null>(null);
export const report = writable<Report | null>(null);
export const scanning = writable(false);
export const progress = writable<Progress | null>(null);
export const logs = writable<string[]>([]);
export const showConsole = writable(false);
export const search = writable('');
export const theme = writable<'light' | 'dark'>('dark');
export const isMock = writable(false);
export const appVersion = writable('');
export const dialog = writable<'none' | 'settings' | 'about' | 'elevate'>('none');

export interface Toast {
  id: number;
  text: string;
  kind: 'info' | 'ok' | 'error';
}

export const toasts = writable<Toast[]>([]);
let toastSeq = 0;

export function toast(text: string, kind: Toast['kind'] = 'info', ms = 3600) {
  const id = ++toastSeq;
  toasts.update((t) => [...t, { id, text, kind }]);
  setTimeout(() => toasts.update((t) => t.filter((x) => x.id !== id)), ms);
}

export function fmtTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString();
}

export function fmtDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`;
  return `${(ms / 1000).toFixed(1)}s`;
}
