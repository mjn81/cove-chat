// Geometry helpers on top of paper.js: compose, measure, scale/offset, simplify, export.
import paper from 'paper'
import { PaperOffset } from 'paperjs-offset'

paper.setup(new paper.Size(10, 10))
export { paper }

/** Compose a cell's shapes in z-order (ink unites, white holes subtract) into one CompoundPath. */
export function compose(shapes) {
  let acc = null
  for (const s of shapes) {
    const p = new paper.CompoundPath({ pathData: s.d, insert: false })
    p.reorient?.(false, true)
    if (!acc) {
      if (s.dark) acc = p
      continue
    }
    acc = s.dark ? acc.unite(p, { insert: false }) : acc.subtract(p, { insert: false })
  }
  return acc
}

/** Rough stroke width of line art: 2*area/perimeter (valid for thin filled outlines). */
export function strokeWidth(item) {
  let area = 0,
    len = 0
  const walk = (p) => {
    if (p.children) p.children.forEach(walk)
    else {
      area += Math.abs(p.area)
      len += p.length
    }
  }
  // paper area is signed per subpath: use the compound's net area (holes subtract)
  const net = Math.abs(item.area ?? 0)
  walk(item)
  return (2 * net) / len
}

export function scaleTo(item, scale, cx = 12, cy = 12) {
  const b = item.bounds
  item.translate(new paper.Point(-b.center.x, -b.center.y))
  item.scale(scale, new paper.Point(0, 0))
  item.translate(new paper.Point(cx, cy))
  return item
}

/** Thicken (or thin) line art by `delta` on each side. */
export function offset(item, delta) {
  if (Math.abs(delta) < 1e-3) return item
  const res = PaperOffset.offset(item, delta, { join: 'round', cap: 'round', insert: false })
  return res
}

export function simplify(item, tol = 0.04) {
  const each = (p) => {
    if (p.children) p.children.forEach(each)
    else {
      p.simplify(tol)
    }
  }
  each(item)
  return item
}

export function toPathData(item, precision = 2) {
  return item.exportSVG({ precision, asString: false }).getAttribute('d')
}
