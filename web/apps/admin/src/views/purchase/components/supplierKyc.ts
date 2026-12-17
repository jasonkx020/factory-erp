export type SupplierRow = Record<string, unknown>

export const SUPPLIER_PARTY_KIND_LABEL: Record<string, string> = {
  person: '个人',
  enterprise: '企业',
}

export function supplierPartyKind(row: SupplierRow | unknown): 'person' | 'enterprise' {
  const kind = typeof row === 'object' && row
    ? String((row as SupplierRow).party_kind || 'enterprise')
    : String(row || 'enterprise')
  return kind === 'person' ? 'person' : 'enterprise'
}

export function supplierPartyKindLabel(row: SupplierRow | unknown): string {
  return SUPPLIER_PARTY_KIND_LABEL[supplierPartyKind(row)]
}

export const SUPPLIER_STATUS_LABEL: Record<string, string> = {
  potential: '潜在',
  qualified: '合格',
  active: '合格',
  frozen: '冻结',
  blacklist: '黑名单',
  eliminated: '淘汰',
}

export function supplierStatusLabel(status: unknown): string {
  const key = String(status || '').trim()
  if (!key) return '-'
  return SUPPLIER_STATUS_LABEL[key] || key
}

export function isSupplierKycComplete(row: SupplierRow): boolean {
  const kind = String(row.party_kind || 'enterprise')
  if (kind === 'person') {
    return !!(String(row.mobile || '').trim()
      && String(row.id_card_front_url || '').trim()
      && String(row.id_card_back_url || '').trim())
  }
  const legal = String(row.legal_mobile || row.mobile || '').trim()
  return !!(legal && String(row.license_copy_url || '').trim())
}

export function supplierKycLabel(row: SupplierRow): string {
  const kind = String(row.party_kind || 'enterprise')
  if (kind === 'person') {
    const front = !!String(row.id_card_front_url || '').trim()
    const back = !!String(row.id_card_back_url || '').trim()
    if (front && back) return '身份证齐'
    if (front || back) return '身份证缺一面'
    return '无证件'
  }
  return String(row.license_copy_url || '').trim() ? '有执照' : '无执照'
}

export function displaySupplierMobile(row: SupplierRow): string {
  const kind = String(row.party_kind || 'enterprise')
  if (kind === 'person') return String(row.mobile || '-')
  return String(row.legal_mobile || row.mobile || '-')
}

const MEDIA_FIELDS = new Set([
  'id_card_front_url',
  'id_card_back_url',
  'bank_card_front_url',
  'license_copy_url',
  'attachment_url',
])

export function isMediaChangeField(field: unknown): boolean {
  return MEDIA_FIELDS.has(String(field || ''))
}

/** 后端 KYC / 档案错误码 → 中文 */
export const SUPPLIER_API_ERROR_LABEL: Record<string, string> = {
  NAME_REQUIRED: '请填写名称',
  MOBILE_REQUIRED: '请填写手机号',
  MOBILE_INVALID: '手机号格式不正确',
  LEGAL_MOBILE_REQUIRED: '请填写法人/联系手机',
  ID_CARD_PHOTO_REQUIRED: '请上传身份证正反面照片',
  LICENSE_COPY_REQUIRED: '请上传营业执照复印件',
  INVALID_STATUS: '状态不合法',
  PREFERRED_REQUIRES_QUALIFIED: '仅合格供应商可设为优选',
  NOT_FOUND: '供应商不存在',
}

export function supplierApiError(msg: unknown): string {
  const key = String(msg || '').trim()
  if (!key) return '保存失败'
  return SUPPLIER_API_ERROR_LABEL[key] || key
}

/** 保存前前端 KYC 校验；通过返回空串 */
export function validateSupplierKycForm(form: SupplierRow): string {
  const kind = supplierPartyKind(form)
  if (kind === 'person') {
    const mobile = String(form.mobile || form.legal_mobile || '').trim()
    if (!mobile) return SUPPLIER_API_ERROR_LABEL.MOBILE_REQUIRED
    if (!String(form.id_card_front_url || '').trim() || !String(form.id_card_back_url || '').trim()) {
      return SUPPLIER_API_ERROR_LABEL.ID_CARD_PHOTO_REQUIRED
    }
    return ''
  }
  const legal = String(form.legal_mobile || form.mobile || '').trim()
  if (!legal) return SUPPLIER_API_ERROR_LABEL.LEGAL_MOBILE_REQUIRED
  if (!String(form.license_copy_url || '').trim()) return SUPPLIER_API_ERROR_LABEL.LICENSE_COPY_REQUIRED
  return ''
}
