const GLYPHS: Record<string, string[]> = {
  E: ['███████╗ ', '██╔════╝ ', '█████╗   ', '██╔══╝   ', '███████╗ ', '╚══════╝ '],
  X: ['██╗  ██╗', '╚██╗██╔╝', ' ╚███╔╝ ', ' ██╔██╗ ', '██╔╝ ██╗', '╚═╝  ╚═╝'],
  P: ['██████╗ ', '██╔══██╗', '██████╔╝', '██╔═══╝ ', '██║     ', '╚═╝     '],
  O: [' ██████╗ ', '██╔═══██╗', '██║   ██║', '██║   ██║', '╚██████╔╝', ' ╚═════╝ '],
  S: ['███████╗', '██╔════╝', '███████╗', '╚════██╗', '███████║', '╚══════╝'],
  D: ['██████╗ ', '██╔══██╗', '██║  ██║', '██║  ██║', '██████╔╝', '╚═════╝ '],
  R: ['██████╗ ', '██╔══██╗', '██████╔╝', '██╔══██╗', '██║  ██║', '╚═╝  ╚═╝'],
  ' ': ['  ', '  ', '  ', '  ', '  ', '  '],
};

export function bannerText(text: string): { lines: string[]; width: number } {
  const rows: string[] = ['', '', '', '', '', ''];
  let width = 0;
  for (const ch of text.toUpperCase()) {
    const g = GLYPHS[ch] ?? GLYPHS[' '];
    for (let i = 0; i < 6; i++) rows[i] += g[i];
    width += g[0].length;
  }
  return { lines: rows, width };
}

/** Monospace glyph advance is ~0.6em; keep a little margin. */
export function bannerFontSize(containerWidth: number, chars: number, max = 20): number {
  if (chars <= 0 || containerWidth <= 0) return max;
  return Math.max(6, Math.min(max, containerWidth / (chars * 0.615)));
}
