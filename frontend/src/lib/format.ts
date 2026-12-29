export const BAR_WIDTH = 22;

export function bar(pct: number): string {
  const p = Math.max(0, Math.min(100, Math.round(pct)));
  const filled = Math.round((p * BAR_WIDTH) / 100);
  return '[' + '█'.repeat(filled) + '░'.repeat(BAR_WIDTH - filled) + ']';
}

export function fmtBytes(u: number): string {
  if (u >= 1024 ** 3) return `${(u / 1024 ** 3).toFixed(1)} GB`;
  if (u >= 1024 ** 2) return `${(u / 1024 ** 2).toFixed(1)} MB`;
  if (u >= 1024) return `${(u / 1024).toFixed(1)} KB`;
  return `${u} B`;
}

export function endpoint(addr: string, port: number): string {
  const a = addr === '' ? '*' : addr;
  return a.includes(':') ? `[${a}]:${port}` : `${a}:${port}`;
}

export function padRight(s: string, n: number): string {
  return s.length >= n ? s : s + ' '.repeat(n - s.length);
}

export function padLeft(s: string, n: number): string {
  return s.length >= n ? s : ' '.repeat(n - s.length) + s;
}

export function severityRank(s: string): number {
  switch (s) {
    case 'critical':
      return 0;
    case 'high':
      return 1;
    case 'medium':
      return 2;
    case 'low':
      return 3;
    default:
      return 4;
  }
}

export function gradeColor(grade: string): string {
  switch (grade) {
    case 'LOCKED':
      return 'var(--green)';
    case 'LOW':
      return 'var(--green)';
    case 'MODERATE':
      return 'var(--orange)';
    case 'HIGH':
      return 'var(--red)';
    default:
      return 'var(--critical)';
  }
}

export function severityColor(s: string): string {
  switch (s) {
    case 'critical':
      return 'var(--critical)';
    case 'high':
      return 'var(--red)';
    case 'medium':
      return 'var(--orange)';
    case 'low':
      return 'var(--green)';
    default:
      return 'var(--gray)';
  }
}

export function scrollToSection(id: string) {
  const el = document.getElementById(id);
  if (!el) return;
  el.scrollIntoView({ behavior: 'smooth', block: 'start' });
  el.classList.remove('flash');
  void el.offsetWidth;
  el.classList.add('flash');
}
