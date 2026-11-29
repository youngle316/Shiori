import { tr } from '../lib/i18n'

/** Section colors, keyed by JSON Canvas's preset colors ("" is none). */
export const SECTION_COLORS: Record<string, { label: string; bg: string; border: string; title: string; swatch: string }> = {
  '': { label: tr('灰', 'Gray'), bg: 'bg-stone-400/8', border: 'border-stone-300 dark:border-stone-400/40', title: 'text-stone-600 dark:text-stone-300', swatch: 'bg-stone-400' },
  '2': { label: tr('橙', 'Amber'), bg: 'bg-amber-400/10', border: 'border-amber-300 dark:border-amber-400/40', title: 'text-amber-800 dark:text-amber-300', swatch: 'bg-amber-400' },
  '4': { label: tr('绿', 'Green'), bg: 'bg-emerald-400/10', border: 'border-emerald-300 dark:border-emerald-400/40', title: 'text-emerald-800 dark:text-emerald-300', swatch: 'bg-emerald-400' },
  '5': { label: tr('蓝', 'Blue'), bg: 'bg-sky-400/10', border: 'border-sky-300 dark:border-sky-400/40', title: 'text-sky-800 dark:text-sky-300', swatch: 'bg-sky-400' },
  '1': { label: tr('红', 'Rose'), bg: 'bg-rose-400/10', border: 'border-rose-300 dark:border-rose-400/40', title: 'text-rose-800 dark:text-rose-300', swatch: 'bg-rose-400' },
}

export const EDGE_LABELS = [tr('支持', 'Supports'), tr('反驳', 'Opposes'), tr('导向', 'Leads to'), tr('补充', 'Adds to'), tr('例子', 'Example'), tr('质疑', 'Questions')]

const TONES: [string[], string][] = [
  [['支持', 'Supports'], 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950 dark:text-emerald-300 dark:border-emerald-400/40'],
  [['反驳', 'Opposes'], 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950 dark:text-rose-300 dark:border-rose-400/40'],
  [['质疑', 'Questions'], 'bg-violet-50 text-violet-700 border-violet-200 dark:bg-violet-950 dark:text-violet-300 dark:border-violet-400/40'],
]
export const tone = (label: string) =>
  TONES.find(([ls]) => ls.includes(label))?.[1] ?? 'bg-background text-muted-foreground border-border dark:bg-card'
