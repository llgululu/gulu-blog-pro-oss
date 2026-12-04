<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { prefersReducedMotion } from '@/utils/motion'

const props = withDefaults(defineProps<{ density?: number }>(), { density: 70 })

const canvas = ref<HTMLCanvasElement | null>(null)
let ctx: CanvasRenderingContext2D | null = null
let raf = 0
let width = 0
let height = 0
const mouse = { x: -9999, y: -9999 }

interface P {
  x: number
  y: number
  vx: number
  vy: number
  r: number
}
let particles: P[] = []

function accent(): string {
  const v = getComputedStyle(document.documentElement).getPropertyValue('--accent-rgb').trim()
  return v || '34, 211, 238'
}
let rgb = '34, 211, 238'

function resize() {
  if (!canvas.value) return
  width = canvas.value.width = canvas.value.offsetWidth
  height = canvas.value.height = canvas.value.offsetHeight
}

function seed() {
  const count = Math.min(props.density, Math.floor((width * height) / 14000))
  particles = Array.from({ length: count }, () => ({
    x: Math.random() * width,
    y: Math.random() * height,
    vx: (Math.random() - 0.5) * 0.3,
    vy: (Math.random() - 0.5) * 0.3,
    r: Math.random() * 1.6 + 0.6,
  }))
}

function step() {
  if (!ctx) return
  ctx.clearRect(0, 0, width, height)
  rgb = accent()

  for (const p of particles) {
    p.x += p.vx
    p.y += p.vy
    if (p.x < 0 || p.x > width) p.vx *= -1
    if (p.y < 0 || p.y > height) p.vy *= -1

    // gentle attraction toward cursor
    const dx = mouse.x - p.x
    const dy = mouse.y - p.y
    const dist = Math.hypot(dx, dy)
    if (dist < 140) {
      p.x += dx * 0.002
      p.y += dy * 0.002
    }

    ctx.beginPath()
    ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2)
    ctx.fillStyle = `rgba(${rgb}, 0.6)`
    ctx.fill()
  }

  // link nearby particles
  for (let i = 0; i < particles.length; i++) {
    for (let j = i + 1; j < particles.length; j++) {
      const a = particles[i]
      const b = particles[j]
      const d = Math.hypot(a.x - b.x, a.y - b.y)
      if (d < 110) {
        ctx.beginPath()
        ctx.moveTo(a.x, a.y)
        ctx.lineTo(b.x, b.y)
        ctx.strokeStyle = `rgba(${rgb}, ${0.12 * (1 - d / 110)})`
        ctx.lineWidth = 1
        ctx.stroke()
      }
    }
  }

  raf = requestAnimationFrame(step)
}

function onMove(e: MouseEvent) {
  const rect = canvas.value?.getBoundingClientRect()
  if (!rect) return
  mouse.x = e.clientX - rect.left
  mouse.y = e.clientY - rect.top
}
function onLeave() {
  mouse.x = -9999
  mouse.y = -9999
}

onMounted(() => {
  if (!canvas.value || prefersReducedMotion()) return
  ctx = canvas.value.getContext('2d')
  resize()
  seed()
  step()
  window.addEventListener('resize', () => {
    resize()
    seed()
  })
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseout', onLeave)
})

onBeforeUnmount(() => {
  cancelAnimationFrame(raf)
  window.removeEventListener('mousemove', onMove)
  window.removeEventListener('mouseout', onLeave)
})
</script>

<template>
  <canvas
    ref="canvas"
    class="absolute inset-0 w-full h-full pointer-events-none"
    aria-hidden="true"
  />
</template>
