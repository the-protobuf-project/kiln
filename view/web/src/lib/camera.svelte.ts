// Where the graph is on the stage, and how large.

import type { Box, Layout } from "./layout.ts"

const least = 0.08

export class Camera {
  x = $state(0)
  y = $state(0)
  scale = $state(1)
  width = $state(0)
  height = $state(0)

  /** Zooms by a factor around a point of the stage, its middle by default. */
  zoom(by: number, cx = this.width / 2, cy = this.height / 2) {
    const next = Math.min(2, Math.max(least, this.scale * by))
    this.x = cx - ((cx - this.x) * next) / this.scale
    this.y = cy - ((cy - this.y) * next) / this.scale
    this.scale = next
  }

  pan(dx: number, dy: number) {
    this.x += dx
    this.y += dy
  }

  /** Shows the whole graph, at most at full size. */
  fit(l: Layout) {
    const boxes = [...l.boxes.values()]
    if (boxes.length === 0) return
    const right = Math.max(...boxes.map((b) => b.x + b.w))
    const bottom = Math.max(...boxes.map((b) => b.y + b.h))
    const pad = 40
    const scale = Math.min((this.width - pad * 2) / right, (this.height - pad * 2) / bottom)
    this.scale = Math.min(1, Math.max(least, scale))
    this.x = (this.width - right * this.scale) / 2
    this.y = (this.height - bottom * this.scale) / 2
  }

  /** Brings a box into view, at a size its text can be read at. */
  show(b: Box) {
    const left = b.x * this.scale + this.x
    const top = b.y * this.scale + this.y
    const inside =
      left >= 0 && top >= 0 && left + b.w * this.scale <= this.width && top + b.h * this.scale <= this.height
    if (inside && this.scale >= 0.6) return
    this.scale = Math.max(this.scale, 0.8)
    this.x = this.width / 2 - (b.x + b.w / 2) * this.scale
    this.y = this.height / 2 - (b.y + Math.min(b.h / 2, this.height / 2 / this.scale - 40)) * this.scale
  }
}
