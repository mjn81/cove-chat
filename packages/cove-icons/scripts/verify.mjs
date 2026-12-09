// Runtime checks of the generated React package (server render) and of the mapping tables.
import assert from 'node:assert/strict'
import fs from 'node:fs'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import * as icons from '../src/index.js'
import { COVE_ICON_IDS } from '../src/ids.js'

const html = (el) => renderToStaticMarkup(el)

const plain = html(createElement(icons.IconBell, { size: 18, className: 'x', strokeWidth: 3 }))
assert.match(plain, /width="18"/)
assert.match(plain, /aria-hidden="true"/)
assert.match(plain, /class="x"/)
// default style is standard (Lucide strokes); strokeWidth is honoured
assert.equal(icons.getCoveIconStyle(), 'standard')
assert.match(plain, /stroke="currentColor"/)
assert.match(plain, /stroke-width="3"/)
assert.match(html(createElement(icons.IconBell)), /stroke-width="2"/)
assert.match(html(createElement(icons.IconBell, { size: 12, strokeWidth: 1, absoluteStrokeWidth: true })), /stroke-width="2"/)
icons.setCoveIconStyle('doodle')
assert.doesNotMatch(html(createElement(icons.IconBell, { strokeWidth: 3 })), /stroke-width/)
assert.match(html(createElement(icons.IconBell)), /fill="currentColor"/)
icons.setCoveIconStyle('standard')

const labelled = html(createElement(icons.IconBell, { 'aria-label': 'Alerts' }))
assert.doesNotMatch(labelled, /aria-hidden/)
assert.match(labelled, /role="img"/)

const titled = html(createElement(icons.IconBell, { title: 'Alerts' }))
assert.match(titled, /<title>Alerts<\/title>/)

const dir = html(createElement(icons.IconSend))
assert.match(dir, /scaleX\(var\(--cove-dir, ?1\)\)/)
assert.doesNotMatch(plain, /cove-dir/)

assert.equal(Object.keys(icons).filter((k) => k.startsWith("Icon")).length, COVE_ICON_IDS.length, 'index exports one component per icon id')

const mapping = JSON.parse(fs.readFileSync(new URL('../mapping.json', import.meta.url)))
for (const [k, v] of [...Object.entries(mapping.lucide), ...Object.entries(mapping.material)])
  assert.ok(mapping.icons[v], `${k} -> unknown ${v}`)
console.log(`ok: ${COVE_ICON_IDS.length} components render; mapping resolves (${Object.keys(mapping.lucide).length} lucide, ${Object.keys(mapping.material).length} material)`)
