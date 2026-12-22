### Theme-aware brand foreground and slider knobs

- Add `--brand-on` token (white in light theme, black in dark theme) and a
  `text-brand-on` utility, so text and icons on solid brand surfaces stay
  readable in both themes instead of turning black-on-black or white-on-white.
- Guard rules force `color: var(--brand-on)` on `.bg-brand-500/600`,
  `.bg-primary`, and their descendants (Material Symbols, `svg`, legacy
  `text-white`), excluding `:disabled` so the muted disabled state survives.
- Switch and slider knobs use `bg-brand-on` when checked (black on the white
  dark-theme track, white on the black light-theme track), fixing the
  full-white toggle tracks that made the knob invisible. Covers `Toggle.svelte`,
  the provider round-robin and connection-active switches, the media provider
  round-robin switch, and the CLI tools peer toggle.
- Remove the stale `--app-text: #008000` leftover from the dark theme block.
- Pinned by `web/src/lib/brand-on-color.test.ts` (tokens, utility, guard
  presence).
