import { useEffect, useRef } from "react"

const PARTICLE_COUNT = 55
const LINK_DIST = 120
const MOUSE_DIST = 180
const ATTRACT_FORCE = 2.6

// Campo de partículas em canvas que reagem sutilmente ao mouse — sem depender de
// nenhuma lib externa (o app não tem tsparticles/three instalado, e não vale a pena
// puxar uma dependência pesada só por causa desse fundo decorativo).
export default function InteractiveParticles({ className = "" }) {
  const canvasRef = useRef(null)
  const mouseRef = useRef({ x: -9999, y: -9999 })

  useEffect(() => {
    const canvas = canvasRef.current
    const ctx = canvas.getContext("2d")
    const dpr = window.devicePixelRatio || 1
    let raf, width, height, particles

    function resize() {
      width = canvas.width = canvas.offsetWidth * dpr
      height = canvas.height = canvas.offsetHeight * dpr
    }

    function init() {
      resize()
      particles = Array.from({ length: PARTICLE_COUNT }, () => ({
        x: Math.random() * width,
        y: Math.random() * height,
        vx: (Math.random() - 0.5) * 0.25,
        vy: (Math.random() - 0.5) * 0.25,
      }))
    }

    function step() {
      ctx.clearRect(0, 0, width, height)
      const mouse = mouseRef.current
      const mx = mouse.x * dpr
      const my = mouse.y * dpr

      for (const p of particles) {
        p.x += p.vx
        p.y += p.vy
        if (p.x < 0 || p.x > width) p.vx *= -1
        if (p.y < 0 || p.y > height) p.vy *= -1

        const dx = mx - p.x
        const dy = my - p.y
        const dist = Math.hypot(dx, dy)
        const reach = MOUSE_DIST * dpr
        if (dist < reach && dist > 0.01) {
          const force = (1 - dist / reach) * ATTRACT_FORCE
          p.x += (dx / dist) * force
          p.y += (dy / dist) * force
        }
      }

      ctx.lineWidth = 1
      const linkReach = LINK_DIST * dpr
      for (let i = 0; i < particles.length; i++) {
        for (let j = i + 1; j < particles.length; j++) {
          const a = particles[i],
            b = particles[j]
          const d = Math.hypot(a.x - b.x, a.y - b.y)
          if (d < linkReach) {
            ctx.strokeStyle = `rgba(96, 165, 250, ${0.18 * (1 - d / linkReach)})`
            ctx.beginPath()
            ctx.moveTo(a.x, a.y)
            ctx.lineTo(b.x, b.y)
            ctx.stroke()
          }
        }
      }

      ctx.fillStyle = "rgba(148, 197, 253, 0.75)"
      for (const p of particles) {
        ctx.beginPath()
        ctx.arc(p.x, p.y, 1.6 * dpr, 0, Math.PI * 2)
        ctx.fill()
      }

      raf = requestAnimationFrame(step)
    }

    function onMouseMove(e) {
      const rect = canvas.getBoundingClientRect()
      mouseRef.current = { x: e.clientX - rect.left, y: e.clientY - rect.top }
    }
    function onMouseLeave() {
      mouseRef.current = { x: -9999, y: -9999 }
    }

    init()
    step()
    window.addEventListener("resize", init)
    window.addEventListener("mousemove", onMouseMove)
    window.addEventListener("mouseleave", onMouseLeave)
    return () => {
      cancelAnimationFrame(raf)
      window.removeEventListener("resize", init)
      window.removeEventListener("mousemove", onMouseMove)
      window.removeEventListener("mouseleave", onMouseLeave)
    }
  }, [])

  return (
    <canvas ref={canvasRef} className={`pointer-events-none absolute inset-0 h-full w-full ${className}`} />
  )
}
