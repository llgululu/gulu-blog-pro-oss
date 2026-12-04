/** Keep Mermaid vector output usable by the same <img>/ViewerJS path as photos. */
export function createMermaidImage(source: string, background: string, label: string): HTMLImageElement {
  const template = document.createElement('template')
  template.innerHTML = source
  const svg = template.content.querySelector('svg')
  if (!svg) throw new Error('Missing Mermaid SVG')

  const { width, height } = svg.viewBox.baseVal
  if (!Number.isFinite(width) || !Number.isFinite(height) || width <= 0 || height <= 0) {
    throw new Error('Invalid Mermaid SVG dimensions')
  }

  // Percentage sizing has no article container in an image document. Give the
  // vector its own intrinsic dimensions so Viewer's 1:1 mode remains readable.
  svg.setAttribute('xmlns', 'http://www.w3.org/2000/svg')
  svg.setAttribute('width', String(Math.ceil(width)))
  svg.setAttribute('height', String(Math.ceil(height)))
  svg.style.removeProperty('max-width')
  svg.style.removeProperty('width')
  svg.style.removeProperty('height')
  // Viewer uses a dark backdrop; retain the diagram's light/dark theme surface.
  svg.style.backgroundColor = background

  const image = document.createElement('img')
  image.className = 'mermaid-image'
  image.alt = svg.querySelector('title')?.textContent?.trim() || label
  image.width = Math.ceil(width)
  image.height = Math.ceil(height)
  // A self-contained data URL needs no object-URL lifecycle or server upload.
  image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(new XMLSerializer().serializeToString(svg))}`
  return image
}
