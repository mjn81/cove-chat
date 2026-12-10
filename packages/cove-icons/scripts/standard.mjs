// The "standard" style: Lucide's own stroke icons (ISC licence, see NOTICE) for every Cove id.
// Each icon is a list of SVG child nodes [tag, attrs]; strokes are kept (stroke=currentColor, width 2, round caps/joins).
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import { LUCIDE } from './mapping.mjs'

const here = path.dirname(new URL(import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'))
const req = createRequire(path.resolve(here, '../package.json'))
const ICON_DIR = path.join(path.dirname(req.resolve('lucide-react/package.json')), 'dist/esm/icons')

/** Cove ids that no lucide-react export maps to (they came from Material): the closest Lucide icon, plus attribute overrides. */
export const EXTRA = {
  bold: { lucide: 'bold' },
  italic: { lucide: 'italic' },
  underline: { lucide: 'underline' },
  strikethrough: { lucide: 'strikethrough' },
  undo: { lucide: 'undo-2' },
  redo: { lucide: 'redo-2' },
  heading: { lucide: 'heading-1' },
  type: { lucide: 'type' },
  'align-left': { lucide: 'text-align-start' },
  'align-center': { lucide: 'text-align-center' },
  'align-right': { lucide: 'text-align-end' },
  'align-justify': { lucide: 'text-align-justify' },
  quote: { lucide: 'quote' },
  table: { lucide: 'table' },
  'comment-plus': { lucide: 'message-square-plus' },
  indent: { lucide: 'indent-increase' },
  outdent: { lucide: 'indent-decrease' },
  'arrow-right': { lucide: 'arrow-right' },
  attach: { lucide: 'paperclip' },
  'chevrons-down': { lucide: 'chevrons-down' },
  'music-file': { lucide: 'file-music' },
  'plus-circle': { lucide: 'circle-plus' },
  tag: { lucide: 'tag' },
  triangle: { lucide: 'triangle' },
  verified: { lucide: 'badge-check' },
  'file-download': { lucide: 'file-down' },
  'file-upload': { lucide: 'file-up' },
  folder: { lucide: 'folder' },
  'folder-zip': { lucide: 'file-archive' },
  'flip-camera': { lucide: 'switch-camera' },
  'lock-open': { lucide: 'lock-open' },
  'sound-wave': { lucide: 'audio-lines' },
  'stop-share': { lucide: 'screen-share-off' },
  'screen-share': { lucide: 'screen-share' },
  'system-update': { lucide: 'monitor-down' },
  'sticky-note': { lucide: 'sticky-note' },
  terminal: { lucide: 'terminal' },
  ball: { lucide: 'volleyball' },
  admin: { lucide: 'shield-user' },
  dot: { lucide: 'circle', fill: true, scale: 0.35 },
  'play-filled': { lucide: 'play', fill: true },
  'bookmark-filled': { lucide: 'bookmark', fill: true },
}

const kebab = (n) =>
  n.replace(/Icon$/, '').replace(/([a-z])([A-Z])/g, '$1-$2').replace(/([a-zA-Z])(\d)/g, '$1-$2').toLowerCase()

function readNode(file) {
  const p = path.join(ICON_DIR, file + '.mjs')
  if (!fs.existsSync(p)) throw new Error('no lucide icon ' + file)
  const src = fs.readFileSync(p, 'utf8')
  const re = /export \{ default \} from '\.\/([^']+)\.mjs'/.exec(src)
  if (re) return readNode(re[1])
  const m = /const __iconData = (\{[\s\S]*?\n\});\n/.exec(src)
  if (!m) throw new Error('cannot parse ' + file)
  // eslint-disable-next-line no-new-func
  return new Function("return " + m[1])().node.map(([tag, attrs]) => {
    const a = { ...attrs }
    delete a.key
    return [tag, a]
  })
}

/** id -> { lucide, nodes } for every cove id in `ids`. */
export function standardIcons(ids) {
  const byId = new Map()
  for (const [name, id] of Object.entries(LUCIDE)) if (!byId.has(id)) byId.set(id, kebab(name))
  const out = new Map()
  for (const id of ids) {
    const extra = EXTRA[id]
    const lucide = extra?.lucide ?? byId.get(id)
    if (!lucide) throw new Error(`standard style: no lucide icon for ${id}`)
    let nodes = readNode(lucide)
    if (extra?.fill) nodes = nodes.map(([t, a]) => [t, { ...a, fill: 'currentColor' }])
    if (extra?.scale) nodes = [['circle', { cx: '12', cy: '12', r: '3', fill: 'currentColor' }]]
    out.set(id, { lucide, nodes })
  }
  return out
}

// ---- nodes -> path data (for Android and the flat SVG files) -----------------------------------
const f = (n) => +(+n).toFixed(3)
export function nodeToPath([tag, a]) {
  switch (tag) {
    case 'path':
      return a.d
    case 'line':
      return `M${f(a.x1)} ${f(a.y1)}L${f(a.x2)} ${f(a.y2)}`
    case 'polyline':
    case 'polygon': {
      const pts = a.points.trim().split(/[\s,]+/).map(Number)
      let d = ''
      for (let i = 0; i < pts.length; i += 2) d += `${i ? 'L' : 'M'}${f(pts[i])} ${f(pts[i + 1])}`
      return tag === 'polygon' ? d + 'Z' : d
    }
    case 'circle':
      return ellipse(+a.cx, +a.cy, +a.r, +a.r)
    case 'ellipse':
      return ellipse(+a.cx, +a.cy, +a.rx, +a.ry)
    case 'rect': {
      const x = +(a.x ?? 0), y = +(a.y ?? 0), w = +a.width, h = +a.height
      const rx = Math.min(+(a.rx ?? a.ry ?? 0), w / 2), ry = Math.min(+(a.ry ?? a.rx ?? 0), h / 2)
      if (!rx && !ry) return `M${f(x)} ${f(y)}H${f(x + w)}V${f(y + h)}H${f(x)}Z`
      return (
        `M${f(x + rx)} ${f(y)}H${f(x + w - rx)}A${f(rx)} ${f(ry)} 0 0 1 ${f(x + w)} ${f(y + ry)}V${f(y + h - ry)}` +
        `A${f(rx)} ${f(ry)} 0 0 1 ${f(x + w - rx)} ${f(y + h)}H${f(x + rx)}A${f(rx)} ${f(ry)} 0 0 1 ${f(x)} ${f(y + h - ry)}` +
        `V${f(y + ry)}A${f(rx)} ${f(ry)} 0 0 1 ${f(x + rx)} ${f(y)}Z`
      )
    }
    default:
      throw new Error('unsupported lucide element ' + tag)
  }
}
const ellipse = (cx, cy, rx, ry) =>
  `M${f(cx - rx)} ${f(cy)}A${f(rx)} ${f(ry)} 0 1 0 ${f(cx + rx)} ${f(cy)}A${f(rx)} ${f(ry)} 0 1 0 ${f(cx - rx)} ${f(cy)}Z`

/** A whole icon as one path string (fill flag tells the emitters whether it is a filled glyph). */
export const iconPathData = (nodes) => nodes.map((n, i) => (i ? absoluteStart(nodeToPath(n)) : nodeToPath(n))).join('')

/**
 * Elements are separate SVG paths, so a leading relative `m` there is relative to (0,0). Joined into one path it would be
 * relative to the previous element's end point (check-check, close, send... drew wrong), so make it absolute.
 */
function absoluteStart(d) {
  const m = /^\s*m\s*(-?(?:\d+\.?\d*|\.\d+))[\s,]*(-?(?:\d+\.?\d*|\.\d+))/.exec(d)
  if (!m) return d
  const rest = d.slice(m[0].length)
  const implicit = rest.trim() && !/^\s*[a-zA-Z]/.test(rest)
  return `M${m[1]} ${m[2]}${implicit ? 'l' : ''}${rest}`
}
export const isFilled = (nodes) => nodes.some(([, a]) => a.fill === 'currentColor')

/**
 * Paths to emit for an icon: a glyph that is entirely filled is one filled path, a plain stroke icon is one stroke path, and a
 * mixed icon (an outline plus small filled dots: palette, key, tag) is a stroke path followed by a filled path. Filling the
 * outline too would turn the whole glyph into a solid blob with the dots lost inside it.
 */
export function pathGroups(nodes) {
  const filled = nodes.filter(([, a]) => a.fill === 'currentColor')
  if (filled.length === 0) return [{ filled: false, d: iconPathData(nodes) }]
  if (filled.length === nodes.length) return [{ filled: true, d: iconPathData(filled) }]
  return [
    { filled: false, d: iconPathData(nodes.filter(([, a]) => a.fill !== 'currentColor')) },
    { filled: true, d: iconPathData(filled) },
  ]
}
