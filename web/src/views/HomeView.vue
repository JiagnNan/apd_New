<!-- 会话状态首页，展示 APD 登录结果并提供进入登录、注册、续期和退出登录的入口。 -->
<script setup lang="ts">
import { computed, ref } from "vue";
import {
  apdRefreshAttemptCount,
  isApdSessionExpiredError,
  refreshSessionManually,
} from "@/services/apdSessionRefresh";
import { useApdSessionStore } from "@/stores/apdSession";
import { useRouter } from "vue-router";

const router = useRouter();
const sessionStore = useApdSessionStore();

// 续期请求进行中标记，用于禁用按钮避免重复触发。
const isRefreshing = ref(false);
// 续期成功提示。
const refreshNotice = ref("");
// 续期失败提示。
const refreshError = ref("");

// 本地是否还存在会话数据：访问令牌过期但刷新令牌有效时仍算有会话。
const hasSession = computed(() => {
  return Boolean(sessionStore.accessToken || sessionStore.refreshToken);
});

// 会话状态文案，区分访问令牌过期与会话整体到期。
const statusText = computed(() => {
  if (!hasSession.value) {
    return "未登录";
  }
  if (sessionStore.isSessionExpired) {
    return "会话已到期";
  }
  if (sessionStore.isAccessTokenExpired) {
    return "访问令牌已过期";
  }
  return "已登录";
});

// 会话状态的样式类型。
const statusKind = computed(() => {
  if (!hasSession.value) {
    return "off";
  }
  if (sessionStore.isSessionExpired) {
    return "expired";
  }
  if (sessionStore.isAccessTokenExpired) {
    return "warn";
  }
  return "on";
});

// 将 Unix 秒时间戳格式化为本地时间，空值显示占位符。
function formatUnixSeconds(value: number) {
  if (!value) {
    return "—";
  }
  return new Date(value * 1000).toLocaleString("zh-CN", {
    hour12: false,
  });
}

// 脱敏展示令牌，只保留首尾各 8 位。
function maskToken(token: string) {
  if (!token) {
    return "—";
  }
  if (token.length <= 16) {
    return token;
  }
  return `${token.slice(0, 8)}...${token.slice(-8)}`;
}

// 将续期异常转换为可展示文案，会话失效时提示重新登录。
function resolveRefreshMessage(error: unknown) {
  if (isApdSessionExpiredError(error)) {
    return error.message || "登录会话已失效，请重新登录";
  }
  return error instanceof Error && error.message
    ? error.message
    : "刷新会话失败，请稍后重试";
}

// 手动续期一次，刷新成功后五个字段会整体替换。
async function handleRefresh() {
  if (isRefreshing.value) {
    return;
  }

  isRefreshing.value = true;
  refreshNotice.value = "";
  refreshError.value = "";

  try {
    await refreshSessionManually();
    refreshNotice.value = `续期成功，新的访问令牌标识 jti=${sessionStore.jti}`;
  } catch (error) {
    refreshError.value = resolveRefreshMessage(error);
  } finally {
    isRefreshing.value = false;
  }
}

// 并发续期验证：三路同时续期，实际只应发出一次刷新请求。
async function handleConcurrentRefresh() {
  if (isRefreshing.value) {
    return;
  }

  isRefreshing.value = true;
  refreshNotice.value = "";
  refreshError.value = "";

  const attemptsBefore = apdRefreshAttemptCount.value;
  const startedAt = Date.now();

  try {
    await Promise.all([
      refreshSessionManually(),
      refreshSessionManually(),
      refreshSessionManually(),
    ]);

    const attempts = apdRefreshAttemptCount.value - attemptsBefore;
    refreshNotice.value = `三路并发续期完成，实际发出 ${attempts} 次刷新请求，耗时 ${Date.now() - startedAt} ms`;
  } catch (error) {
    refreshError.value = resolveRefreshMessage(error);
  } finally {
    isRefreshing.value = false;
  }
}

// 清理本地会话，回到未登录状态。
function handleLogout() {
  sessionStore.clearSession();
  refreshNotice.value = "";
  refreshError.value = "";
}

// 清理当前会话后进入认证页，便于更换账号。
function handleSwitchAccount() {
  sessionStore.clearSession();
  refreshNotice.value = "";
  refreshError.value = "";
  router.push({ path: "/auth", query: { mode: "login" } });
}
</script>

<template>
  <main class="home-page">
    <section class="home-card">
      <header class="home-header">
        <div>
          <p class="eyebrow">APD AUTH INTEGRATION</p>
          <h1>验证码登录联调</h1>
          <p class="subtitle">
            对接 <code>POST /api/v1/auth/sendCode</code>、<code>/register</code>、<code>/login</code>
          </p>
        </div>
        <span class="status-badge" :class="`status-badge--${statusKind}`">
          {{ statusText }}
        </span>
      </header>

      <div v-if="hasSession" class="session-panel">
        <p v-if="sessionStore.isSessionExpired" class="session-alert session-alert--danger">
          会话已到截止时间，刷新不再生效，请重新登录。
        </p>
        <p
          v-else-if="sessionStore.isAccessTokenExpired"
          class="session-alert"
        >
          访问令牌已过期，刷新令牌仍有效，可续期后继续使用。
        </p>

        <dl class="session-grid">
          <div class="session-row">
            <dt>登录账号</dt>
            <dd>{{ sessionStore.account || "—" }}</dd>
          </div>
          <div class="session-row">
            <dt>访问令牌</dt>
            <dd class="mono">{{ maskToken(sessionStore.accessToken) }}</dd>
          </div>
          <div class="session-row">
            <dt>刷新令牌</dt>
            <dd class="mono">{{ maskToken(sessionStore.refreshToken) }}</dd>
          </div>
          <div class="session-row">
            <dt>访问令牌过期</dt>
            <dd>{{ formatUnixSeconds(sessionStore.accessTokenExpireAt) }}</dd>
          </div>
          <div class="session-row">
            <dt>刷新令牌过期</dt>
            <dd>{{ formatUnixSeconds(sessionStore.refreshTokenExpireAt) }}</dd>
          </div>
          <div class="session-row">
            <dt>JTI</dt>
            <dd class="mono">{{ sessionStore.jti || "—" }}</dd>
          </div>
        </dl>

        <p v-if="refreshNotice" class="refresh-message refresh-message--ok">
          {{ refreshNotice }}
        </p>
        <p v-if="refreshError" class="refresh-message refresh-message--error">
          {{ refreshError }}
        </p>

        <div class="actions">
          <button
            type="button"
            class="apd-primary-button action-primary"
            :disabled="isRefreshing || !sessionStore.hasRefreshToken"
            @click="handleRefresh"
          >
            {{ isRefreshing ? "刷新中..." : "刷新会话" }}
          </button>
          <button
            type="button"
            class="ghost-button"
            :disabled="isRefreshing || !sessionStore.hasRefreshToken"
            @click="handleConcurrentRefresh"
          >
            并发续期验证
          </button>
          <button type="button" class="ghost-button" @click="handleSwitchAccount">
            更换账号
          </button>
          <button type="button" class="danger-button" @click="handleLogout">
            退出登录
          </button>
        </div>

        <p class="refresh-hint">
          并发续期验证会同时发起三次续期，预期只发出 1 次
          <code>POST /api/v1/auth/refreshToken</code>，其余请求等待同一结果。
        </p>
      </div>

      <div v-else class="empty-panel">
        <p>当前浏览器没有可用的 APD 会话。</p>
        <p class="empty-hint">
          登录或注册成功后会保存 accessToken、refreshToken、过期时间和 jti。
        </p>
        <div class="actions">
          <button
            type="button"
            class="apd-primary-button action-primary"
            @click="router.push({ path: '/auth', query: { mode: 'login' } })"
          >
            去登录
          </button>
          <button
            type="button"
            class="ghost-button"
            @click="router.push({ path: '/auth', query: { mode: 'register' } })"
          >
            去注册
          </button>
        </div>
      </div>

      <footer class="home-footer">
        网关地址：<code>http://127.0.0.1:8888</code>，开发环境由 Vite 代理
        <code>/api</code>
      </footer>
    </section>
  </main>
</template>

<style scoped>
.home-page {
  display: flex;
  min-height: 100vh;
  align-items: center;
  justify-content: center;
  padding: 32px 20px;
  background:
    radial-gradient(circle at 8% 6%, rgba(194, 173, 255, 0.35), transparent 30%),
    radial-gradient(circle at 94% 12%, rgba(180, 235, 255, 0.4), transparent 32%),
    #f7f5ff;
}

.home-card {
  width: 100%;
  max-width: 760px;
  border: 1px solid rgba(255, 255, 255, 0.9);
  border-radius: 24px;
  padding: 28px;
  background: rgba(255, 255, 255, 0.9);
  box-shadow: 0 24px 70px rgba(65, 53, 157, 0.14);
  backdrop-filter: blur(18px);
}

.home-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.eyebrow {
  margin: 0;
  color: var(--apd-primary);
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.24em;
}

.home-header h1 {
  margin: 8px 0 0;
  color: #280071;
  font-size: 24px;
  font-weight: 800;
}

.subtitle {
  margin: 8px 0 0;
  color: var(--apd-text-secondary);
  font-size: 13px;
  line-height: 1.7;
}

.subtitle code,
.home-footer code {
  border-radius: 5px;
  padding: 2px 5px;
  background: #f0edff;
  color: #4e48d8;
  font-size: 12px;
}

.status-badge {
  flex: 0 0 auto;
  border-radius: 999px;
  padding: 6px 14px;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.06em;
}

.status-badge--on {
  background: rgba(24, 160, 88, 0.12);
  color: var(--apd-success);
}

.status-badge--off {
  background: rgba(141, 136, 173, 0.14);
  color: #6f6a8d;
}

.status-badge--warn {
  background: rgba(214, 138, 18, 0.14);
  color: #a86c07;
}

.status-badge--expired {
  background: rgba(208, 48, 80, 0.12);
  color: var(--apd-danger);
}

.session-alert {
  margin: 0 0 14px;
  border-left: 3px solid #e5a93b;
  border-radius: 10px;
  padding: 10px 14px;
  background: rgba(229, 169, 59, 0.1);
  color: #8a5b06;
  font-size: 13px;
  line-height: 1.7;
}

.session-alert--danger {
  border-left-color: var(--apd-danger);
  background: rgba(208, 48, 80, 0.07);
  color: #a32543;
}

.refresh-message {
  margin: 16px 0 0;
  border-radius: 10px;
  padding: 10px 14px;
  font-size: 13px;
  line-height: 1.7;
  overflow-wrap: anywhere;
}

.refresh-message--ok {
  background: rgba(24, 160, 88, 0.1);
  color: #12784a;
}

.refresh-message--error {
  background: rgba(208, 48, 80, 0.08);
  color: #a32543;
}

.refresh-hint {
  margin: 14px 0 0;
  color: #8d88ad;
  font-size: 12px;
  line-height: 1.7;
}

.refresh-hint code {
  border-radius: 5px;
  padding: 2px 5px;
  background: #f0edff;
  color: #4e48d8;
  font-size: 12px;
}

.session-panel {
  margin-top: 24px;
}

.session-grid {
  display: grid;
  gap: 1px;
  overflow: hidden;
  border: 1px solid #ece9ff;
  border-radius: 14px;
  margin: 0;
  background: #ece9ff;
}

.session-row {
  display: grid;
  grid-template-columns: 150px 1fr;
  gap: 16px;
  padding: 13px 16px;
  background: #fff;
}

.session-row dt {
  color: var(--apd-text-secondary);
  font-size: 13px;
  font-weight: 600;
}

.session-row dd {
  min-width: 0;
  margin: 0;
  color: var(--apd-text);
  font-size: 13px;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.session-row dd.mono {
  font-family: "SFMono-Regular", Consolas, "Liberation Mono", monospace;
  font-size: 12px;
}

.empty-panel {
  margin-top: 24px;
  border: 1px dashed #dcd8ff;
  border-radius: 16px;
  padding: 24px;
  background: #fbfaff;
  color: var(--apd-text);
  font-size: 14px;
}

.empty-panel p {
  margin: 0;
}

.empty-hint {
  margin-top: 6px !important;
  color: var(--apd-text-secondary);
  font-size: 13px;
  line-height: 1.7;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 20px;
}

.action-primary {
  width: auto;
  min-width: 140px;
  padding: 0 24px;
}

.ghost-button,
.danger-button {
  height: 44px;
  border-radius: 12px;
  padding: 0 20px;
  background: #fff;
  font-size: 14px;
  font-weight: 700;
}

.ghost-button {
  border: 1px solid #dcd8ff;
  color: #5f59e8;
}

.ghost-button:hover {
  background: #f7f5ff;
}

.ghost-button:disabled,
.apd-primary-button:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

.ghost-button:disabled:hover {
  background: #fff;
}

.danger-button {
  border: 1px solid rgba(208, 48, 80, 0.3);
  color: var(--apd-danger);
}

.danger-button:hover {
  background: rgba(208, 48, 80, 0.05);
}

.home-footer {
  margin-top: 22px;
  border-top: 1px solid #f0edff;
  padding-top: 16px;
  color: #8d88ad;
  font-size: 12px;
  line-height: 1.7;
}

@media (max-width: 560px) {
  .home-card {
    padding: 22px 18px;
  }

  .home-header {
    flex-direction: column;
  }

  .session-row {
    grid-template-columns: 1fr;
    gap: 4px;
  }
}
</style>
