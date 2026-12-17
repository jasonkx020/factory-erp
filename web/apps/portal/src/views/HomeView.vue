<script setup lang="ts">
import { adminAppUrl, terminalUrl } from '@erp/shared'

const linkCards = [
  {
    key: 'shop' as const,
    badge: '前台 · 客户',
    title: '客户自助',
    desc: '询价提交、自助下单、我的订单与发货进度。账号由后台开户，演示 cust01 / admin123。',
  },
  {
    key: 'admin' as const,
    badge: '后台 · 管理端',
    title: '管理后台',
    desc: '采购、生产、库存、销售、工资与 IAM；内含老板驾驶舱、生产看板与经营报表。',
  },
  {
    key: 'boss' as const,
    badge: '后台 · 报表',
    title: '老板驾驶舱',
    desc: '进入管理后台「统计报表」：驾驶舱、生产看板与产线实况（不再单独开端口）。',
  },
]

function cardHref(key: (typeof linkCards)[number]['key']) {
  if (key === 'shop') return '/shop'
  if (key === 'boss') return adminAppUrl('report/hub/boss')
  return terminalUrl('admin')
}

const flow = ['鲜木薯入库', '清洗', '去皮计件', '收货卡点', '切断去芯', '切块装袋', '成品出库']
</script>

<template>
  <div class="page">
    <header class="hero">
      <img class="hero-logo" src="/logo.png" alt="" width="72" height="72" />
      <p class="eyebrow">木薯加工 · 计件产线</p>
      <h1 class="brand">木薯加工厂 ERP</h1>
      <p class="lead">选择终端登录。员工现场作业仅使用 Flutter App；管理与报表统一在 Web 管理后台。客户自助走 Portal <code>/shop</code>。</p>
      <ol class="flow" aria-label="产线节点">
        <li v-for="(step, i) in flow" :key="step" :class="{ accent: i === 2 || i === 3 }">{{ step }}</li>
      </ol>
    </header>

    <section class="terminals">
      <h2 class="section-title">选择登录平台</h2>
      <div class="grid">
        <a
          v-for="c in linkCards"
          :key="c.key"
          class="card"
          :href="cardHref(c.key)"
        >
          <span class="badge">{{ c.badge }}</span>
          <h3>{{ c.title }}</h3>
          <p>{{ c.desc }}</p>
          <span class="enter">进入 →</span>
        </a>
        <div class="card card-static">
          <span class="badge">现场 · 员工 App</span>
          <h3>Flutter 员工端</h3>
          <p>车间 / 工人 / 仓管 / 销售。登录 <code>client_type=mobile</code>，按 IAM 显隐模块。请用 Android/iOS 安装包；说明见仓库 <code>mobile/README.md</code>。</p>
          <span class="enter muted">无 Web 入口</span>
        </div>
      </div>
    </section>

    <footer class="foot">
      管理端 <code>admin</code> / <code>admin123</code>
      · 客户自助 <code>cust01</code> / <code>admin123</code>
      · API <code>127.0.0.1:18080</code>
    </footer>
  </div>
</template>

<style scoped>
.page {
  min-height: 100vh;
  color: #1a2b34;
  background:
    radial-gradient(ellipse 80% 50% at 20% -10%, rgba(13, 122, 111, 0.18), transparent),
    radial-gradient(ellipse 60% 40% at 90% 10%, rgba(47, 107, 69, 0.12), transparent),
    linear-gradient(180deg, #f4f7f8 0%, #e8eef1 100%);
  font-family: "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
}
.hero {
  padding: 48px 24px 28px;
  max-width: 960px;
  margin: 0 auto;
}
.hero-logo {
  display: block;
  width: 72px;
  height: 72px;
  margin: 0 0 16px;
  border-radius: 14px;
  object-fit: contain;
  background: #fff;
  box-shadow: 0 4px 16px rgba(26, 43, 52, 0.12);
}
.eyebrow {
  margin: 0 0 8px;
  font-size: 13px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #0d7a6f;
  font-weight: 600;
}
.brand {
  margin: 0 0 12px;
  font-size: clamp(28px, 5vw, 40px);
  font-weight: 700;
  letter-spacing: -0.02em;
}
.lead {
  margin: 0 0 20px;
  max-width: 52ch;
  color: #44555e;
  line-height: 1.55;
  font-size: 15px;
}
.lead code {
  font-size: 13px;
  background: rgba(0, 0, 0, 0.05);
  padding: 1px 5px;
  border-radius: 3px;
}
.flow {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.flow li {
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 999px;
  background: rgba(26, 43, 52, 0.06);
  color: #3a4a52;
}
.flow li.accent {
  background: #0d7a6f;
  color: #fff;
}
.terminals {
  max-width: 960px;
  margin: 0 auto;
  padding: 8px 24px 48px;
}
.section-title {
  font-size: 14px;
  font-weight: 600;
  color: #5c6b75;
  margin: 0 0 14px;
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 14px;
}
.card {
  display: block;
  text-decoration: none;
  color: inherit;
  background: #fff;
  border-radius: 14px;
  padding: 18px 18px 16px;
  border: 1px solid rgba(26, 43, 52, 0.08);
  box-shadow: 0 8px 24px rgba(15, 28, 34, 0.06);
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}
.card:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 28px rgba(15, 28, 34, 0.1);
}
.card-static {
  cursor: default;
}
.card-static:hover {
  transform: none;
  box-shadow: 0 8px 24px rgba(15, 28, 34, 0.06);
}
.badge {
  display: inline-block;
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
  background: #e8f5f2;
  color: #0d7a6f;
  margin-bottom: 10px;
}
.card h3 {
  margin: 0 0 8px;
  font-size: 17px;
}
.card p {
  margin: 0 0 14px;
  font-size: 13px;
  line-height: 1.5;
  color: #5c6b75;
  min-height: 3.9em;
}
.card code {
  font-size: 11px;
  background: rgba(0, 0, 0, 0.05);
  padding: 1px 4px;
  border-radius: 3px;
}
.enter {
  font-size: 13px;
  font-weight: 600;
  color: #0d7a6f;
}
.enter.muted {
  color: #7a8a94;
  font-weight: 500;
}
.foot {
  text-align: center;
  padding: 0 24px 32px;
  font-size: 12px;
  color: #7a8a94;
}
.foot code {
  background: rgba(0, 0, 0, 0.05);
  padding: 1px 5px;
  border-radius: 3px;
}
</style>
