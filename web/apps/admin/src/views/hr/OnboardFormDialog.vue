<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { DEFAULT_EMP_TYPE, EMP_TYPE_OPTIONS, TEMP_PAY_TYPE_OPTIONS, hrApi, iamApi } from '@erp/shared'
import { TeamSelect } from '../../components/select'

type Row = Record<string, unknown>

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    /** 编辑草稿时传入入职单 id */
    onboardId?: number | null
    /** 对话框标题覆盖 */
    title?: string
  }>(),
  { onboardId: null, title: '' },
)

const emit = defineEmits<{
  'update:modelValue': [boolean]
  saved: []
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

const saving = ref(false)
const showMore = ref(false)
const roles = ref<Row[]>([])
const deptMap = ref<Record<number, string>>({})
const deptTypeMap = ref<Record<number, string>>({})

const form = reactive({
  emp_no: '',
  name: '',
  emp_type: DEFAULT_EMP_TYPE,
  org_id: 1,
  dept_id: 1,
  dept_ids: [] as number[],
  primary_dept_id: 1,
  team_id: 0,
  job_title: '',
  mobile: '',
  badge_code: '',
  id_card_no: '',
  onboard_date: '',
  need_account: true,
  login_name: '',
  remark: '',
  role_ids: [] as number[],
  bank_account: '',
  tax_no: '',
  pay_type: 'piece',
  daily_rate: 0,
})

const isEdit = computed(() => props.onboardId != null && props.onboardId > 0)

const dialogTitle = computed(() => {
  if (props.title) return props.title
  return isEdit.value ? '编辑入职草稿' : '新建员工'
})

const deptOptions = computed(() =>
  Object.entries(deptMap.value).map(([id, name]) => ({
    value: Number(id),
    label: deptTypeMap.value[Number(id)] === 'workshop' ? `${name}（车间）` : name,
  })),
)

const formWorkshopDeptId = computed(() => {
  for (const id of form.dept_ids) {
    if (deptTypeMap.value[id] === 'workshop') return id
  }
  return 0
})

function today() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function resetForm() {
  Object.assign(form, {
    emp_no: `E${Date.now().toString().slice(-8)}`,
    name: '',
    emp_type: DEFAULT_EMP_TYPE,
    org_id: 1,
    dept_id: 1,
    dept_ids: [1],
    primary_dept_id: 1,
    team_id: 0,
    job_title: '',
    mobile: '',
    badge_code: '',
    id_card_no: '',
    onboard_date: today(),
    need_account: true,
    login_name: '',
    remark: '',
    role_ids: [] as number[],
    bank_account: '',
    tax_no: '',
    pay_type: 'piece',
    daily_rate: 0,
  })
}

async function loadMeta() {
  const [r, d] = await Promise.all([iamApi.roles(), hrApi.departments()])
  roles.value = ((r.data as { list?: Row[] })?.list) || []
  const depts = ((d.data as { list?: Row[] })?.list) || []
  const dm: Record<number, string> = {}
  const tm: Record<number, string> = {}
  for (const x of depts) {
    const id = Number(x.id) || 0
    if (id > 0) {
      dm[id] = String(x.path || x.name || x.code || id)
      tm[id] = String(x.dept_type || 'normal')
    }
  }
  deptMap.value = dm
  deptTypeMap.value = tm
}

async function loadDraft(id: number) {
  const res = await hrApi.getOnboard(id)
  if (res.code !== 1) {
    ElMessage.error(res.msg)
    return
  }
  const d = res.data as Row
  const emp = (d.employee as Row) || {}
  const deptIds = ((emp.dept_ids as number[]) || []).map(Number)
  const primary = Number(emp.dept_id) || deptIds[0] || 1
  Object.assign(form, {
    emp_no: String(emp.emp_no || d.emp_no || ''),
    name: String(emp.name || d.name || ''),
    emp_type: String(emp.emp_type || DEFAULT_EMP_TYPE),
    org_id: Number(emp.org_id) || 1,
    dept_id: primary,
    dept_ids: deptIds.length ? deptIds : primary ? [primary] : [1],
    primary_dept_id: primary,
    team_id: Number(emp.team_id) || 0,
    job_title: String(emp.job_title || ''),
    mobile: String(emp.mobile || ''),
    badge_code: String(emp.badge_code || ''),
    id_card_no: String(emp.id_card_no || d.id_card_no || ''),
    onboard_date: String(d.onboard_date || today()),
    need_account: d.need_account !== false,
    login_name: String(d.login_name || ''),
    remark: String(d.remark || ''),
    role_ids: ((d.role_ids as number[]) || []).map(Number),
    bank_account: String(emp.bank_account || d.bank_account || ''),
    tax_no: String(emp.tax_no || d.tax_no || ''),
    pay_type: String(emp.pay_type || d.pay_type || 'piece'),
    daily_rate: Number(emp.daily_rate || d.daily_rate || 0),
  })
}

watch(
  () => props.modelValue,
  async (open) => {
    if (!open) return
    await loadMeta()
    showMore.value = false
    if (isEdit.value && props.onboardId) {
      await loadDraft(props.onboardId)
      showMore.value = !!String(form.job_title || '').trim()
    } else {
      resetForm()
    }
  },
)

watch(
  () => form.dept_ids.slice(),
  (ids) => {
    if (ids.length === 1) {
      form.primary_dept_id = ids[0]
      form.dept_id = ids[0]
    } else if (ids.length > 1 && !ids.includes(form.primary_dept_id)) {
      form.primary_dept_id = ids[0]
      form.dept_id = ids[0]
    } else if (ids.length === 0) {
      form.primary_dept_id = 0
      form.dept_id = 0
    }
  },
)

const errLabel: Record<string, string> = {
  ID_CARD_REQUIRED: '请填写身份证号',
  ID_CARD_INVALID: '身份证号格式不正确',
  ID_CARD_DUPLICATE: '身份证号已存在',
  MOBILE_REQUIRED: '请填写手机号',
  MOBILE_INVALID: '手机号格式不正确',
  NAME_REQUIRED: '请填写姓名',
  EMP_NO_DUPLICATE: '工号已存在',
  INVALID_EMP_TYPE: '用工类型无效',
}

async function save() {
  if (!form.emp_no || !form.name) return ElMessage.warning('请填写工号与姓名')
  if (!String(form.id_card_no || '').trim()) return ElMessage.warning('请填写身份证号')
  if (!String(form.mobile || '').trim()) return ElMessage.warning('请填写手机号')
  saving.value = true
  try {
    const body: Record<string, unknown> = {
      ...form,
      id_card_no: String(form.id_card_no || '').trim(),
      mobile: String(form.mobile || '').trim(),
      dept_ids: form.dept_ids,
      primary_dept_id: form.primary_dept_id || form.dept_ids[0] || form.dept_id,
      dept_id: form.primary_dept_id || form.dept_ids[0] || form.dept_id,
    }
    delete body.badge_code
    if (!form.login_name) body.login_name = form.emp_no
    let res
    if (isEdit.value && props.onboardId) {
      res = await hrApi.updateOnboard(props.onboardId, body)
    } else {
      res = await hrApi.createOnboard(body)
    }
    if (res.code !== 1) return ElMessage.error(errLabel[res.msg] || res.msg || '保存失败')
    ElMessage.success(isEdit.value ? '草稿已更新' : '已保存入职草稿，请在下方确认入职')
    visible.value = false
    emit('saved')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <el-dialog v-model="visible" :title="dialogTitle" width="720px" destroy-on-close>
    <el-alert
      type="info"
      :closable="false"
      show-icon
      style="margin-bottom:12px"
      title="一次完成：建档信息 + 入职日期 + 角色赋权。姓名、手机、身份证号必填；保存为草稿后，在列表中确认入职即可生效并可开户登录。影响权限与计件的是「用工类型」，不是工种备注。"
    />
    <el-form label-width="100px">
      <el-row :gutter="12">
        <el-col :span="12" :xs="24">
          <el-form-item label="工号" required>
            <el-input v-model="form.emp_no" :disabled="isEdit" />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="姓名" required>
            <el-input v-model="form.name" />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="用工类型" required>
            <el-select v-model="form.emp_type" style="width:100%">
              <el-option v-for="t in EMP_TYPE_OPTIONS" :key="t.value" :label="t.label" :value="t.value" />
            </el-select>
            <p class="hint">决定默认角色。临时工可计件或按天；计件工按产量，固定工/内勤按月薪。</p>
          </el-form-item>
        </el-col>
        <el-col v-if="form.emp_type === 'temp'" :span="12" :xs="24">
          <el-form-item label="计薪方式" required>
            <el-select v-model="form.pay_type" style="width:100%">
              <el-option v-for="t in TEMP_PAY_TYPE_OPTIONS" :key="t.value" :label="t.label" :value="t.value" />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col v-if="form.emp_type === 'temp' && form.pay_type === 'daily'" :span="12" :xs="24">
          <el-form-item label="日工资" required>
            <el-input-number v-model="form.daily_rate" :min="0" :step="10" :precision="2" controls-position="right" style="width:100%" />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="入职日期">
            <el-date-picker v-model="form.onboard_date" type="date" value-format="YYYY-MM-DD" style="width:100%" />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="手机" required>
            <el-input v-model="form.mobile" placeholder="11 位手机号" maxlength="11" />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="身份证号" required>
            <el-input v-model="form.id_card_no" placeholder="15 或 18 位（必填）" maxlength="18" />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="银行卡">
            <el-input v-model="form.bank_account" placeholder="工资卡号，与财务同源" maxlength="64" />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="税号">
            <el-input v-model="form.tax_no" placeholder="可选" maxlength="64" />
          </el-form-item>
        </el-col>
        <el-col :span="24" :xs="24">
          <el-form-item label="所属部门">
            <el-select
              v-model="form.dept_ids"
              multiple
              filterable
              collapse-tags
              collapse-tags-tooltip
              placeholder="可选择多个部门"
              style="width:100%"
            >
              <el-option v-for="opt in deptOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
            <p class="hint">可同时归属多个部门，权限为全部所属部门有效权限的并集。</p>
          </el-form-item>
        </el-col>
        <el-col v-if="form.dept_ids.length > 1" :span="12" :xs="24">
          <el-form-item label="主部门">
            <el-select v-model="form.primary_dept_id" placeholder="报表/调动默认部门" style="width:100%">
              <el-option
                v-for="id in form.dept_ids"
                :key="id"
                :label="deptMap[id] || `#${id}`"
                :value="id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="8" :xs="24">
          <el-form-item label="班组">
            <TeamSelect
              v-model="form.team_id"
              :dept-id="formWorkshopDeptId"
              allow-zero
              zero-label="未设置"
              style="width:100%"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="工牌码">
            <span v-if="form.badge_code" class="badge-ro">{{ form.badge_code }}（自动生成）</span>
            <span v-else class="hint">确认入职建档时系统自动生成，无需填写</span>
          </el-form-item>
        </el-col>
        <el-col :span="12" :xs="24">
          <el-form-item label="登录名">
            <el-input v-model="form.login_name" placeholder="默认用工号" />
          </el-form-item>
        </el-col>
        <el-col :span="24" :xs="24">
          <el-form-item label="开户赋权">
            <el-switch v-model="form.need_account" active-text="确认时开户" inactive-text="仅建档不开户" />
          </el-form-item>
        </el-col>
        <el-col :span="24" :xs="24">
          <el-form-item label="赋予角色">
            <el-checkbox-group v-model="form.role_ids">
              <el-checkbox v-for="r in roles" :key="String(r.id)" :label="Number(r.id)">
                {{ r.name }} ({{ r.code }})
              </el-checkbox>
            </el-checkbox-group>
            <p class="hint">不选则按员工类型使用入职角色模板（计件/临时→piece / 固定→fixed / 职能→hr）。</p>
          </el-form-item>
        </el-col>
        <el-col :span="24" :xs="24">
          <el-form-item label="备注">
            <el-input v-model="form.remark" type="textarea" :rows="2" />
          </el-form-item>
        </el-col>
        <el-col :span="24">
          <el-divider content-position="left">
            <el-button link type="primary" @click="showMore = !showMore">
              {{ showMore ? '收起更多' : '更多：工种备注等（选填）' }}
            </el-button>
          </el-divider>
        </el-col>
        <template v-if="showMore">
          <el-col :span="12" :xs="24">
            <el-form-item label="工种备注">
              <el-input v-model="form.job_title" placeholder="选填，如 去皮工；不影响权限与计件" />
            </el-form-item>
          </el-col>
        </template>
      </el-row>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存草稿</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.hint { margin: 4px 0 0; font-size: 12px; color: #8a9aa3; }
.badge-ro { font-size: 13px; font-weight: 600; }
</style>
