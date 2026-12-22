/**
 * `--brand-500` / `--brand-primary` flip from black (light) to white (dark),
 * so white text on them is invisible in dark mode. `--brand-on` is the
 * foreground paired with those surfaces, and the guard rules in index.css
 * apply it to the surface, its icons, and nested `text-white` spans.
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'bun:test'

const css = readFileSync(join(import.meta.dirname, '..', 'index.css'), 'utf8')

describe('on-brand foreground', () => {
  it('is white on the black light-theme brand and black on the white dark-theme brand', () => {
    expect(css).toMatch(/:root\s*\{[^}]*--brand-on:\s*#ffffff/)
    expect(css).toMatch(/\.dark\s*\{[^}]*--brand-on:\s*#000000/)
  })

  it('exposes a text-brand-on utility token', () => {
    expect(css).toContain('--color-brand-on: var(--brand-on)')
  })

  it('forces the on-brand color on solid brand surfaces, icons included, in both themes', () => {
    expect(css).toContain(':root:not(.dark)')
    expect(css).toContain('.bg-brand-500')
    expect(css).toContain('.bg-primary')
    expect(css).toContain('.material-symbols-outlined')
    expect(css).toContain('svg')
    expect(css).toContain(':not(:disabled)')
  })
})
