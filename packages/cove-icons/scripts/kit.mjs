// Hand-authoring kit: centre-line strokes -> filled outlines, boolean helpers, slash, wobble.
import ClipperLib from 'clipper-lib'
import { paper } from './geom.mjs'

export const W = 1.75 // target visual stroke weight in px on the 24 grid

const P = (x, y) => new paper.Point(x, y)

/** Stroke outline of one or more open/closed centre-lines given as SVG path data (Clipper offsetting: robust). */
export function S(d, w = W) {
  const cp = new paper.CompoundPath({ pathData: d, insert: false })
  const kids = cp.children ? [...cp.children] : [cp]
  const co = new ClipperLib.ClipperOffset(2, SC * 0.004)
  for (const k of kids) {
    const pts = flatten(k)
    co.AddPath(pts, ClipperLib.JoinType.jtRound, k.closed ? ClipperLib.EndType.etClosedLine : ClipperLib.EndType.etOpenRound)
  }
  const sol = new ClipperLib.Paths()
  co.Execute(sol, (w / 2) * SC)
  const out = new paper.CompoundPath({ insert: false })
  for (const poly of sol) {
    const p = new paper.Path({ insert: false, closed: true })
    for (const q of rdpClosed(poly.map((q) => [q.X / SC, q.Y / SC]), 0.02)) p.add(new paper.Point(q[0], q[1]))
    out.addChild(p)
  }
  return out
}

const SC = 1000
function flatten(path) {
  const c = path.clone({ insert: false })
  c.flatten(0.04)
  const pts = c.segments.map((s) => ({ X: Math.round(s.point.x * SC), Y: Math.round(s.point.y * SC) }))
  // closed rings repeat nothing; open paths keep as-is
  return pts
}

/** Filled shape from path data. */
export function F(d) {
  return new paper.CompoundPath({ pathData: d, insert: false })
}

export function U(...items) {
  let acc = null
  for (const it of items.flat()) {
    if (!it) continue
    acc = acc ? acc.unite(it, { insert: false }) : it.clone({ insert: false })
  }
  return acc
}

export function sub(a, b) {
  return a.subtract(b, { insert: false })
}

export function xf(item, { rot = 0, flipX = false, flipY = false, scale = 1, dx = 0, dy = 0, around } = {}) {
  const c = around ? P(...around) : item.bounds.center
  const it = item.clone({ insert: false })
  if (flipX) it.scale(-1, 1, c)
  if (flipY) it.scale(1, -1, c)
  if (rot) it.rotate(rot, c)
  if (scale !== 1) it.scale(scale, c)
  if (dx || dy) it.translate(P(dx, dy))
  return it
}

/** Cut a clear diagonal slash through `base` and draw the slash stroke. */
export function slash(base, x1 = 4.5, y1 = 4.5, x2 = 19.5, y2 = 19.5, gap = 1.3) {
  const cut = S(`M${x1} ${y1}L${x2} ${y2}`, W + gap * 2)
  const line = S(`M${x1} ${y1}L${x2} ${y2}`, W)
  return U(sub(base, cut), line)
}

/** Deterministic low-frequency hand-drawn wobble applied to every segment of an item. */
export function wobble(item, amp = 0.1, seed = 1) {
  const f = (x, y) => [
    amp * Math.sin(x * 0.9 + y * 0.55 + seed) + amp * 0.5 * Math.sin(y * 1.7 - seed),
    amp * Math.sin(y * 0.8 - x * 0.45 + seed * 2) + amp * 0.5 * Math.sin(x * 1.9 + seed),
  ]
  const each = (p) => {
    if (p.children) return p.children.forEach(each)
    for (const s of p.segments) {
      const [dx, dy] = f(s.point.x, s.point.y)
      s.point = s.point.add(P(dx, dy))
    }
  }
  each(item)
  return item
}

function rdp(pts, i0, i1, eps, keep) {
  const [ax, ay] = pts[i0], [bx, by] = pts[i1]
  const L = Math.hypot(bx - ax, by - ay) || 1e-9
  let md = -1, mi = -1
  for (let i = i0 + 1; i < i1; i++) {
    const d = Math.abs((bx - ax) * (ay - pts[i][1]) - (ax - pts[i][0]) * (by - ay)) / L
    if (d > md) { md = d; mi = i }
  }
  if (md > eps) { keep[mi] = true; rdp(pts, i0, mi, eps, keep); rdp(pts, mi, i1, eps, keep) }
}
/** Robust polygon offset (Clipper) for icons where paperjs-offset glitches. Output is a polyline outline. */
export function offsetClip(item, delta, eps = 0.015) {
  const flat = item.clone({ insert: false })
  flat.flatten?.(0.02)
  const kids = flat.children ? [...flat.children] : [flat]
  const area0 = Math.abs(flat.area)
  const run = (rev) => {
    const co = new ClipperLib.ClipperOffset(2, SC * 0.004)
    for (const k of kids) {
      let pts = k.segments.map((s) => ({ X: Math.round(s.point.x * SC), Y: Math.round(s.point.y * SC) }))
      if (rev) pts = pts.reverse()
      co.AddPath(pts, ClipperLib.JoinType.jtRound, ClipperLib.EndType.etClosedPolygon)
    }
    const sol = new ClipperLib.Paths()
    co.Execute(sol, delta * SC)
    const out = new paper.CompoundPath({ insert: false })
    for (const poly of sol) {
      const p = new paper.Path({ insert: false, closed: true })
      for (const q of rdpClosed(poly.map((q) => [q.X / SC, q.Y / SC]), eps)) p.add(new paper.Point(q[0], q[1]))
      out.addChild(p)
    }
    return out
  }
  let r = run(false)
  if ((Math.abs(r.area) - area0) * Math.sign(delta) < 0) r = run(true)
  return r
}

/** Ramer-Douglas-Peucker for a closed ring. */
export function rdpClosed(pts, eps) {
  const n = pts.length
  let far = 0, fd = -1
  for (let i = 1; i < n; i++) { const d = Math.hypot(pts[i][0] - pts[0][0], pts[i][1] - pts[0][1]); if (d > fd) { fd = d; far = i } }
  const ring = [...pts, pts[0]]
  const keep = new Array(n + 1).fill(false)
  keep[0] = keep[far] = keep[n] = true
  rdp(ring, 0, far, eps, keep); rdp(ring, far, n, eps, keep)
  return ring.filter((_, i) => keep[i] && i < n)
}
