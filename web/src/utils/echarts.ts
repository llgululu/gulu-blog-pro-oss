import * as echarts from 'echarts'
import 'echarts-wordcloud'

/** Read a CSS custom property off :root. */
function cssVar(name: string, fallback = ''): string {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback
}

export interface ChartTheme {
  accent: string
  accent2: string
  text: string
  muted: string
  border: string
  surface: string
}

export function chartTheme(): ChartTheme {
  return {
    accent: cssVar('--accent', '#22d3ee'),
    accent2: cssVar('--accent-2', '#34d399'),
    text: cssVar('--text-primary', '#e6f0f2'),
    muted: cssVar('--text-secondary', '#8aa0a6'),
    border: cssVar('--border', 'rgba(255,255,255,0.09)'),
    surface: cssVar('--bg-secondary', '#0f141a'),
  }
}

export { echarts }
