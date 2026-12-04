// Shared 24×24 outline icons, matching the existing navigation and editor style.
export const ICON_PATHS = {
  eye: 'M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z M9 12a3 3 0 1 0 6 0 3 3 0 1 0-6 0',
  'eye-off': 'M3 3l18 18 M10.6 10.6a2 2 0 0 0 2.8 2.8 M9.9 4.2A11.5 11.5 0 0 1 12 4c7 0 10 8 10 8a17 17 0 0 1-3.2 4.5 M6.3 6.3A17 17 0 0 0 2 12s3 8 10 8a11 11 0 0 0 5.7-1.7',
  heart: 'M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z',
  message: 'M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z',
  lock: 'M7 11V7a5 5 0 0 1 10 0v4 M5 11h14v10H5z M12 15v2',
  smile: 'M2 12a10 10 0 1 0 20 0 10 10 0 1 0-20 0 M8 14s1.5 2 4 2 4-2 4-2 M9 9h.01 M15 9h.01',
  lightbulb: 'M9 18h6 M9 21h6 M9 15a6 6 0 1 1 6 0v3H9z',
  info: 'M2 12a10 10 0 1 0 20 0 10 10 0 1 0-20 0 M12 11v6 M12 7h.01',
  warning: 'M10.3 3.9 1.8 18.1A2 2 0 0 0 3.5 21h17a2 2 0 0 0 1.7-2.9L13.7 3.9a2 2 0 0 0-3.4 0z M12 9v4 M12 17h.01',
  error: 'M2 12a10 10 0 1 0 20 0 10 10 0 1 0-20 0 M12 8v4 M12 16h.01',
  pen: 'M13 21h8 M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z',
  check: 'M20 6 9 17l-5-5',
  close: 'M18 6 6 18 M6 6l12 12',
  play: 'M5 5a2 2 0 0 1 3.008-1.728l11.997 6.998a2 2 0 0 1 .003 3.458l-12 7A2 2 0 0 1 5 19z',
  pause: 'M6 4h4v16H6z M14 4h4v16h-4z',
  inbox: 'M4 4h16l2 10v6H2v-6L4 4z M2 14h6l2 3h4l2-3h6',
  copy: 'M9 9h13v13H9z M5 15H2V2h13v3',
  search: 'M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z M21 21l-4.35-4.35',
  'zoom-in': 'M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z M21 21l-4.35-4.35 M8 11h6 M11 8v6',
  'zoom-out': 'M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z M21 21l-4.35-4.35 M8 11h6',
  expand: 'M8 3H3v5 M16 3h5v5 M21 16v5h-5 M3 16v5h5',
  'arrow-left': 'M19 12H5 M12 19l-7-7 7-7',
  'arrow-right': 'M5 12h14 M12 5l7 7-7 7',
  'arrow-up': 'M12 19V5 M5 12l7-7 7 7',
  'arrow-down': 'M12 5v14 M19 12l-7 7-7-7',
  'arrow-up-down': 'M7 3v18 M3 7l4-4 4 4 M17 21V3 M13 17l4 4 4-4',
} as const

export type AppIconName = keyof typeof ICON_PATHS

// For Markdown HTML and DOM decorations; names resolve only to trusted paths.
export function renderIconSvg(name: AppIconName, size = 16, filled = false): string {
  const dimension = Number.isFinite(size) && size > 0 ? size : 16
  return `<svg xmlns="http://www.w3.org/2000/svg" class="app-icon" width="${dimension}" height="${dimension}" viewBox="0 0 24 24" fill="${filled ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"><path d="${ICON_PATHS[name]}" /></svg>`
}
