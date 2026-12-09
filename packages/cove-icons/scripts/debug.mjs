// Quick contact sheet for iteration: node scripts/debug.mjs out.html [name,name,...]
import fs from 'node:fs'
import { buildAll } from './compose.mjs'
import { toPathData } from './geom.mjs'

const only = process.argv[3] ? process.argv[3].split(',') : undefined
console.time('build')
const all = buildAll({ only })
console.timeEnd('build')
let html = '<body style="margin:8px;font:10px sans-serif;display:flex;flex-wrap:wrap;gap:6px;background:#fff">'
let total = 0
for (const [name, { item, meta }] of all) {
  const d = toPathData(item)
  total += d.length
  const b = item.bounds
  html += `<div style="width:96px;text-align:center"><svg viewBox="0 0 24 24" width="96" height="96" style="background:#f2efe9"><path d="${d}"/></svg><br>${name}<br>${meta.weight} ${b.width.toFixed(0)}x${b.height.toFixed(0)} ${d.length}</div>`
}
console.log(all.size, 'icons, raw path chars', total)
fs.writeFileSync(process.argv[2], html)
