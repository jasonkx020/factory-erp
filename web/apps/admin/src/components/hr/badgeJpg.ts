import QRCode from 'qrcode'
import { empTypeBadgeColor, empTypeLabel } from '@erp/shared'

/** 70×100mm @ 300dpi，便于外发印刷/套打印 */
const W = Math.round((70 / 25.4) * 300)
const H = Math.round((100 / 25.4) * 300)

export type BadgeJpgEmployee = {
  id?: number | string
  name?: unknown
  emp_no?: unknown
  emp_type?: unknown
  job_title?: unknown
  dept_name?: unknown
  badge_code?: unknown
}

function mm(n: number) {
  return (n / 25.4) * 300
}

function typeLine(row: BadgeJpgEmployee) {
  const t = empTypeLabel(row.emp_type)
  const note = String(row.job_title || '').trim()
  if (!note || note === t) return t
  return `${t} · ${note}`
}

function loadImage(src: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('qr load failed'))
    img.src = src
  })
}

function roundRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number,
) {
  const rr = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + rr, y)
  ctx.arcTo(x + w, y, x + w, y + h, rr)
  ctx.arcTo(x + w, y + h, x, y + h, rr)
  ctx.arcTo(x, y + h, x, y, rr)
  ctx.arcTo(x, y, x + w, y, rr)
  ctx.closePath()
}

function ellipsize(ctx: CanvasRenderingContext2D, text: string, maxW: number) {
  if (ctx.measureText(text).width <= maxW) return text
  let s = text
  while (s.length > 1 && ctx.measureText(`${s}…`).width > maxW) s = s.slice(0, -1)
  return `${s}…`
}

function safeFilePart(s: string) {
  return s.replace(/[\\/:*?"<>|]+/g, '_').trim() || 'badge'
}

/** 绘制单张工牌 JPG（Blob） */
export async function renderBadgeJpgBlob(
  emp: BadgeJpgEmployee,
  companyName: string,
): Promise<Blob> {
  const code = String(emp.badge_code || '').trim()
  if (!code) throw new Error('无工牌码')

  const color = empTypeBadgeColor(emp.emp_type)
  const qrDataUrl = await QRCode.toDataURL(code, {
    errorCorrectionLevel: 'M',
    margin: 1,
    width: 720,
    color: { dark: color.dark, light: '#ffffff' },
  })
  const qrImg = await loadImage(qrDataUrl)

  const canvas = document.createElement('canvas')
  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('canvas unavailable')

  const footH = mm(5.5)
  const contentBottom = H - footH

  // 白底 + 细边
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, W, H)
  ctx.strokeStyle = '#cfd8de'
  ctx.lineWidth = Math.max(1, mm(0.3))
  ctx.strokeRect(mm(0.15), mm(0.15), W - mm(0.3), H - mm(0.3))

  // 顶栏（收紧，给二维码腾位）
  const headH = mm(12.5)
  ctx.fillStyle = color.border
  ctx.fillRect(0, 0, W, headH)
  ctx.fillStyle = '#ffffff'
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.font = `800 ${Math.round(mm(3.8))}px "Microsoft YaHei", "PingFang SC", sans-serif`
  ctx.fillText(ellipsize(ctx, companyName || '加工厂', W - mm(6)), W / 2, mm(5))
  ctx.font = `500 ${Math.round(mm(2.2))}px "Microsoft YaHei", "PingFang SC", sans-serif`
  ctx.globalAlpha = 0.9
  ctx.fillText('员工工牌', W / 2, mm(9.6))
  ctx.globalAlpha = 1

  // 姓名
  let y = headH + mm(4.2)
  ctx.fillStyle = '#1f2a33'
  ctx.font = `800 ${Math.round(mm(5.2))}px "Microsoft YaHei", "PingFang SC", sans-serif`
  ctx.fillText(ellipsize(ctx, String(emp.name || '—'), W - mm(8)), W / 2, y)
  y += mm(5.2)

  // 类型胶囊
  const pillText = typeLine(emp)
  ctx.font = `700 ${Math.round(mm(2.7))}px "Microsoft YaHei", "PingFang SC", sans-serif`
  const pillPadX = mm(2.5)
  const pillH = mm(4.4)
  const pillW = Math.min(W - mm(10), ctx.measureText(pillText).width + pillPadX * 2)
  const pillX = (W - pillW) / 2
  const pillY = y - pillH / 2
  roundRect(ctx, pillX, pillY, pillW, pillH, pillH / 2)
  ctx.fillStyle = color.labelBg
  ctx.fill()
  ctx.strokeStyle = color.border
  ctx.lineWidth = Math.max(1, mm(0.3))
  ctx.stroke()
  ctx.fillStyle = color.border
  ctx.fillText(ellipsize(ctx, pillText, pillW - pillPadX), W / 2, y)
  y += mm(5.2)

  // 工号 / 部门（更扁）
  const boxW = (W - mm(8) - mm(1.2)) / 2
  const boxH = mm(9)
  const boxY = y
  const leftX = mm(4)
  const rightX = leftX + boxW + mm(1.2)
  const drawMeta = (x: number, label: string, value: string) => {
    roundRect(ctx, x, boxY, boxW, boxH, mm(1))
    ctx.fillStyle = '#f4f7f9'
    ctx.fill()
    ctx.textAlign = 'left'
    ctx.fillStyle = '#8a9aa3'
    ctx.font = `500 ${Math.round(mm(2.1))}px "Microsoft YaHei", "PingFang SC", sans-serif`
    ctx.fillText(label, x + mm(1.5), boxY + mm(2.6))
    ctx.fillStyle = '#1f2a33'
    ctx.font = `700 ${Math.round(mm(2.8))}px "Microsoft YaHei", "PingFang SC", sans-serif`
    ctx.fillText(ellipsize(ctx, value, boxW - mm(3)), x + mm(1.5), boxY + mm(6.2))
  }
  drawMeta(leftX, '工号', String(emp.emp_no || '—'))
  drawMeta(rightX, '部门', String(emp.dept_name || '—'))

  // 二维码：加大，贴底栏上方居中
  const qrSize = mm(38)
  const qrPad = mm(1.2)
  const frame = qrSize + qrPad * 2
  const codeBlockH = mm(7.5)
  const fx = (W - frame) / 2
  const fy = contentBottom - codeBlockH - frame - mm(0.8)

  roundRect(ctx, fx, fy, frame, frame, mm(2))
  ctx.fillStyle = color.labelBg
  ctx.fill()
  ctx.strokeStyle = color.border
  ctx.lineWidth = Math.max(1, mm(0.45))
  ctx.stroke()
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(fx + qrPad, fy + qrPad, qrSize, qrSize)
  ctx.drawImage(qrImg, fx + qrPad, fy + qrPad, qrSize, qrSize)

  // 工牌码 + 提示
  let cy = fy + frame + mm(2.2)
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillStyle = '#1f2a33'
  ctx.font = `700 ${Math.round(mm(2.8))}px "Microsoft YaHei", "PingFang SC", Consolas, monospace`
  ctx.fillText(ellipsize(ctx, code, W - mm(8)), W / 2, cy)
  cy += mm(3.2)
  ctx.fillStyle = '#6b7a85'
  ctx.font = `500 ${Math.round(mm(2.1))}px "Microsoft YaHei", "PingFang SC", sans-serif`
  ctx.fillText('过站 / 领料扫此码', W / 2, cy)

  // 底栏
  const footY = H - footH
  ctx.fillStyle = '#fafbfc'
  ctx.fillRect(0, footY, W, footH)
  ctx.strokeStyle = '#e8eef2'
  ctx.lineWidth = Math.max(1, mm(0.3))
  ctx.beginPath()
  ctx.moveTo(0, footY)
  ctx.lineTo(W, footY)
  ctx.stroke()
  ctx.fillStyle = '#6b7a85'
  ctx.font = `500 ${Math.round(mm(2.1))}px "Microsoft YaHei", "PingFang SC", sans-serif`
  ctx.textBaseline = 'middle'
  ctx.textAlign = 'left'
  ctx.fillText('人事监制', mm(2.5), footY + footH / 2)
  ctx.textAlign = 'right'
  ctx.fillText('遗失即报', W - mm(2.5), footY + footH / 2)

  const blob = await new Promise<Blob>((resolve, reject) => {
    canvas.toBlob(
      (b) => (b ? resolve(b) : reject(new Error('jpg encode failed'))),
      'image/jpeg',
      0.92,
    )
  })
  return blob
}

function triggerDownload(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.rel = 'noopener'
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1500)
}

export function badgeJpgFilename(emp: BadgeJpgEmployee) {
  const no = safeFilePart(String(emp.emp_no || emp.id || ''))
  const name = safeFilePart(String(emp.name || ''))
  const code = safeFilePart(String(emp.badge_code || '').slice(-8))
  return `工牌_${no}_${name}_${code}.jpg`
}

/** 逐张下载 JPG；多张时略作间隔，避免浏览器拦连续下载 */
export async function downloadBadgeJpgs(
  employees: BadgeJpgEmployee[],
  companyName: string,
  onProgress?: (done: number, total: number) => void,
) {
  const list = employees.filter((e) => String(e.badge_code || '').trim() !== '')
  if (!list.length) throw new Error('无工牌码可下载')
  for (let i = 0; i < list.length; i++) {
    const emp = list[i]
    const blob = await renderBadgeJpgBlob(emp, companyName)
    triggerDownload(blob, badgeJpgFilename(emp))
    onProgress?.(i + 1, list.length)
    if (i < list.length - 1) await new Promise((r) => setTimeout(r, 280))
  }
  return list.length
}
