export interface CustomizationConfig {
  enabled: boolean
  html: string
  css: string
  js: string
}

export type CustomizationLanguage = 'html' | 'css' | 'js'

export interface CustomizationRouteChange {
  from: string
  to: string
}

export interface CustomizationLifecycle {
  onRouteChange(callback: (change: CustomizationRouteChange) => void): () => void
  onCleanup(callback: () => void): () => void
}

declare global {
  interface Window {
    guluCustomization?: CustomizationLifecycle
  }
}
