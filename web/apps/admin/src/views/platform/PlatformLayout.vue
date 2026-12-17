<script setup lang="ts">
import { useRouter } from 'vue-router'
import { clearPlatformTokens } from '@erp/shared'

const router = useRouter()

function logout() {
  clearPlatformTokens()
  router.replace('/platform/login')
}
</script>

<template>
  <div class="plat">
    <header class="bar">
      <div class="brand">
        <img class="brand-logo" src="/logo.png" alt="" width="24" height="24" />
        <span>平台 · 租户控制台</span>
      </div>
      <div class="actions">
        <el-button link type="primary" @click="router.push('/platform/tenants')">租户列表</el-button>
        <el-button link @click="logout">退出</el-button>
      </div>
    </header>
    <main class="main">
      <router-view />
    </main>
  </div>
</template>

<style scoped>
.plat {
  min-height: 100vh;
  background: #f0f3f5;
}
.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  background: #1a2b34;
  color: #fff;
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 16px;
}
.brand-logo {
  width: 24px;
  height: 24px;
  border-radius: 5px;
  object-fit: contain;
  background: #fff;
}
.actions :deep(.el-button) {
  color: #c8e6e1;
}
.main {
  padding: 20px;
  max-width: 1100px;
  margin: 0 auto;
}
</style>
