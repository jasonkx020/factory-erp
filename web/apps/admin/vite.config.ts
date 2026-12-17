import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig(({ command }) => ({
  base: command === 'build' ? '/admin/' : '/',
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
      '@erp/shared': fileURLToPath(new URL('../../packages/shared/src', import.meta.url)),
    },
  },
  optimizeDeps: {
    include: [
      'pinia',
      'nostics',
      '@vue/devtools-api',
      '@vue/devtools-kit',
      'vue',
      'vue-router',
      'element-plus',
    ],
  },
  server: {
    port: 5173,
    host: true,
    proxy: {
      // 小厂单端口 combined：全部打 :18080，不再分流 mes-api
      '/api': { target: 'http://127.0.0.1:18080', changeOrigin: true },
      '/files': { target: 'http://127.0.0.1:18080', changeOrigin: true },
    },
  },
}))
