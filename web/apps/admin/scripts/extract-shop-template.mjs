import fs from 'fs'
import path from 'path'

const lines = fs.readFileSync(path.resolve('web/apps/admin/scripts/_prod_hub_orig.vue'), 'utf8').split(/\r?\n/)

const KEEP_START = new Set([
  "      <template v-else-if=\"active==='shifts'\">",
  "      <template v-else-if=\"active==='tasks'\">",
  "      <template v-else-if=\"active==='multi-products'\">",
  "      <template v-else-if=\"active==='dispatches' || active==='flex'\">",
  "      <template v-else-if=\"active==='reports' || active==='process-reports'\">",
  "      <template v-else-if=\"active==='piecework'\">",
  "      <template v-else-if=\"active==='workbench'\">",
  "      <template v-else-if=\"active==='process-wip'\">",
  "      <template v-else-if=\"active==='trace-production'\">",
])

const out = []
let i = 0
while (i < lines.length) {
  const line = lines[i]
  if (KEEP_START.has(line.trimEnd())) {
    const depth = 0
    let d = 0
    const block = []
    while (i < lines.length) {
      const l = lines[i]
      block.push(l.replace(/\bactive\b/g, 'section'))
      if (l.includes('<template') && !l.includes('</template>')) d++
      if (l.trim() === '</template>') {
        d--
        if (d <= 0) {
          i++
          break
        }
      }
      i++
    }
    out.push(block.join('\n'))
    continue
  }
  if (line.includes('v-model="taskDetailDrawer"')) {
    const block = []
    while (i < lines.length) {
      block.push(lines[i])
      if (lines[i].trim() === '</el-drawer>') {
        i++
        break
      }
      i++
    }
    // rewind to find opening el-drawer
    let start = block.findIndex((l) => l.includes('<el-drawer'))
    out.push(block.slice(start).join('\n'))
    continue
  }
  i++
}

const tpl = out.join('\n\n')
const hub = fs.readFileSync(path.resolve('web/apps/admin/src/views/production/sections/ShopFloorSection.vue'), 'utf8')
const replaced = hub.replace(
  /<template>[\s\S]*?<\/template>/,
  `<template>\n  <div class="production-section" v-loading="loading">\n${tpl}\n  </div>\n</template>`,
)
fs.writeFileSync(path.resolve('web/apps/admin/src/views/production/sections/ShopFloorSection.vue'), replaced)
console.log('template lines', tpl.split('\n').length)