<!-- 登录后页面的顶部导航，提供账号概览、账号安全入口与退出登录。 -->
<script setup lang="ts">
import { useApdLogout } from "@/composables/useApdLogout";
import { useApdSessionStore } from "@/stores/apdSession";
import { useRoute } from "vue-router";

const route = useRoute();
const sessionStore = useApdSessionStore();

// 退出登录：撤销当前平台会话后回到登录页。
const { isLoggingOut, logoutError, logout } = useApdLogout();

// 顶部“退出登录”只撤销当前平台会话。
function handleLogout() {
  logout(false);
}
</script>

<template>
  <header class="header">
    <div class="header-inner">
      <router-link to="/" class="brand">
        <span class="brand-logo">APD</span>
        <span class="brand-name">账号中心</span>
      </router-link>

      <nav class="header-nav">
        <router-link
          to="/"
          class="nav-link"
          :class="{ 'nav-link--active': route.path === '/' }"
        >
          账号概览
        </router-link>
        <router-link
          to="/security"
          class="nav-link"
          :class="{ 'nav-link--active': route.path === '/security' }"
        >
          账号安全
        </router-link>
      </nav>

      <div class="header-account">
        <span class="account-name">{{ sessionStore.account || "已登录" }}</span>
        <button
          type="button"
          class="logout-button"
          :disabled="isLoggingOut"
          @click="handleLogout"
        >
          {{ isLoggingOut ? "退出中..." : "退出登录" }}
        </button>
      </div>
    </div>

    <p v-if="logoutError" class="header-error">{{ logoutError }}</p>
  </header>
</template>

<style scoped>
.header {
  border-bottom: 1px solid var(--apd-divider);
  background: #fff;
}

.header-inner {
  display: flex;
  height: 56px;
  max-width: 1080px;
  align-items: center;
  gap: 32px;
  margin: 0 auto;
  padding: 0 24px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-logo {
  display: flex;
  width: 32px;
  height: 32px;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: var(--apd-primary);
  color: #fff;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.02em;
}

.brand-name {
  color: var(--apd-primary);
  font-size: 16px;
  font-weight: 800;
}

.header-nav {
  display: flex;
  height: 100%;
  align-items: center;
  gap: 24px;
}

.nav-link {
  position: relative;
  display: flex;
  height: 100%;
  align-items: center;
  color: var(--apd-text-secondary);
  font-size: 14px;
  font-weight: 600;
}

.nav-link:hover {
  color: var(--apd-brand);
}

.nav-link--active {
  color: var(--apd-brand);
}

.nav-link--active::after {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  height: 2px;
  background: var(--apd-brand);
  content: "";
}

.header-account {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-left: auto;
}

.account-name {
  max-width: 220px;
  overflow: hidden;
  color: var(--apd-text-secondary);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.logout-button {
  height: 32px;
  border: 1px solid var(--apd-border);
  border-radius: 8px;
  padding: 0 12px;
  background: #fff;
  color: var(--apd-text-secondary);
  font-size: 13px;
  font-weight: 600;
}

.logout-button:not(:disabled):hover {
  border-color: var(--apd-danger);
  color: var(--apd-danger);
}

.header-error {
  max-width: 1080px;
  margin: 0 auto;
  padding: 8px 24px;
  background: #fff5f4;
  color: var(--apd-danger);
  font-size: 13px;
}

@media (max-width: 640px) {
  .header-inner {
    gap: 16px;
    padding: 0 16px;
  }

  .brand-name,
  .account-name {
    display: none;
  }
}
</style>
