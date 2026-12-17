<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { platformApi, setPlatformTokens, clearPlatformTokens } from '@erp/shared'
import { ElMessage } from 'element-plus'

const router = useRouter()
const form = reactive({ login_name: 'platform', password: 'platform123' })
const loading = ref(false)

async function onSubmit() {
  loading.value = true
  try {
    const r = await platformApi.login(form.login_name, form.password)
    if (r.code !== 1 || !r.data?.access_token) {
      ElMessage.error(r.msg || '登录失败')
      return
    }
    clearPlatformTokens()
    setPlatformTokens(r.data.access_token, r.data.refresh_token)
    ElMessage.success('平台登录成功')
    router.replace('/platform/tenants')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="wrap">
    <div class="card">
      <a class="back" href="/login">← 厂内登录</a>
      <img class="logo" src="/logo.png" alt="" width="64" height="64" />
      <h1>平台控制台</h1>
      <p class="sub">开通与管理租户 · 订阅台账（无支付）</p>
      <el-form label-position="top" @submit.prevent="onSubmit">
        <el-form-item label="平台账号">
          <el-input v-model="form.login_name" autocomplete="username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" show-password autocomplete="current-password" />
        </el-form-item>
        <el-button type="primary" native-type="submit" :loading="loading" style="width:100%">登录</el-button>
      </el-form>
    </div>
  </div>
</template>

<style scoped>
.wrap {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1a2b34, #244a5c);
}
.card {
  width: 380px;
  max-width: calc(100vw - 32px);
  background: #fff;
  border-radius: 12px;
  padding: 32px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.25);
}
.back {
  display: inline-block;
  margin-bottom: 12px;
  font-size: 13px;
  color: #0d7a6f;
}
.logo {
  display: block;
  width: 64px;
  height: 64px;
  margin: 4px auto 12px;
  border-radius: 12px;
  object-fit: contain;
  background: #fff;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}
h1 {
  margin: 0 0 4px;
  color: #1a2b34;
  font-size: 22px;
}
.sub {
  margin: 0 0 24px;
  color: #5c6b75;
  font-size: 13px;
}
</style>
