<!-- 账号概览页，展示当前登录会话，提供续期、退出登录、密码状态查询与 IM 凭证入口。 -->
<script setup lang="ts">
import type { ApdImUserSig } from "@/api/apdAccountApi";
import { fetchApdImUserSig, fetchApdPasswordStatus } from "@/api/apdAccountApi";
import { ApdProtectedRequestError } from "@/api/apdProtectedRequest";
import ApdHeader from "@/components/ApdHeader.vue";
import { useApdLogout } from "@/composables/useApdLogout";
import {
  apdRefreshAttemptCount,
  isApdSessionExpiredError,
  refreshSessionManually,
} from "@/services/apdSessionRefresh";
import { useApdSessionStore } from "@/stores/apdSession";
import { computed, onMounted, ref } from "vue";

const sessionStore = useApdSessionStore();

// 退出登录逻辑，页面内用于“退出当前设备”和“退出全部设备”。
const { isLoggingOut, logoutError, logout } = useApdLogout();

// 续期请求进行中标记，用于禁用按钮避免重复触发。
const isRefreshing = ref(false);
// 续期成功提示。
const refreshNotice = ref("");
// 续期失败提示。
const refreshError = ref("");

// 密码状态：null 表示尚未获取成功，true 已设置，false 未设置。
const passwordStatus = ref<boolean | null>(null);
// 密码状态是否正在查询。
const isLoadingPassword = ref(false);
// 密码状态查询失败提示。
const passwordError = ref("");

// IM 凭证请求进行中标记。
const isLoadingImSig = ref(false);
// 已获取的 IM 登录凭证。
const imSig = ref<ApdImUserSig | null>(null);
// IM 凭证获取失败提示。
const imSigError = ref("");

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

// 密码状态展示文案，仅在拿到布尔值时区分已设置和未设置。
const passwordStatusText = computed(() => {
  if (isLoadingPassword.value) {
    return "查询中...";
  }
  if (passwordError.value) {
    return "状态获取失败";
  }
  if (passwordStatus.value === null) {
    return "—";
  }
  return passwordStatus.value ? "已设置登录密码" : "尚未设置登录密码";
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

// 将受保护接口的异常转换为页面提示文案。
function resolveProtectedMessage(error: unknown, fallback: string) {
  if (isApdSessionExpiredError(error)) {
    return error.message || "登录会话已失效，请重新登录";
  }
  if (error instanceof ApdProtectedRequestError) {
    if (error.httpStatus === 401) {
      return "登录凭证已失效，请重新登录";
    }
    if (error.httpStatus === 0 && error.code === 0) {
      return "网络异常，请确认网关 127.0.0.1:8888 可访问";
    }
    return error.message || fallback;
  }
  return fallback;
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

// 查询当前用户是否设置了登录密码。
async function loadPasswordStatus() {
  if (isLoadingPassword.value) {
    return;
  }

  isLoadingPassword.value = true;
  passwordError.value = "";

  try {
    const result = await fetchApdPasswordStatus();

    // 仅在字段为布尔值时可信，缺失时按获取失败处理。
    if (typeof result?.hasPassword !== "boolean") {
      passwordStatus.value = null;
      passwordError.value = "密码状态获取失败，请稍后重试";
      return;
    }

    passwordStatus.value = result.hasPassword;
  } catch (error) {
    passwordStatus.value = null;
    passwordError.value = resolveProtectedMessage(
      error,
      "密码状态获取失败，请稍后重试",
    );
  } finally {
    isLoadingPassword.value = false;
  }
}

// 退出当前平台会话。
function handleLogoutCurrent() {
  logout(false);
}

// 退出全部平台会话，操作前二次确认。
async function handleLogoutAll() {
  const confirmed = window.confirm(
    "确认退出全部设备？该账号在所有平台的会话都将失效。",
  );
  if (!confirmed) {
    return;
  }
  await logout(true);
}

// 获取或刷新腾讯 IM 登录凭证。
async function handleFetchImSig() {
  if (isLoadingImSig.value) {
    return;
  }

  isLoadingImSig.value = true;
  imSigError.value = "";

  try {
    imSig.value = await fetchApdImUserSig();
  } catch (error) {
    imSig.value = null;

    // IM 未启用时网关直接返回 503，此时 APD 登录态不受影响。
    if (error instanceof ApdProtectedRequestError && error.httpStatus === 503) {
      imSigError.value = "IM 暂不可用，APD 登录态不受影响";
    } else {
      imSigError.value = resolveProtectedMessage(
        error,
        "获取 IM 凭证失败，请稍后重试",
      );
    }
  } finally {
    isLoadingImSig.value = false;
  }
}

// 进入页面后立即查询密码状态。
onMounted(() => {
  loadPasswordStatus();
});
</script>

<template>
  <div class="page-shell">
    <ApdHeader />

    <main class="page">
      <div class="page-head">
        <h1>账号概览</h1>
        <p>查看当前登录会话，管理续期、退出登录与账号安全状态</p>
      </div>

      <div class="layout">
        <section class="apd-card">
          <header class="card-head">
            <h2>登录会话</h2>
            <span class="status-tag" :class="`status-tag--${statusKind}`">
              {{ statusText }}
            </span>
          </header>

          <p v-if="sessionStore.isSessionExpired" class="banner banner--danger">
            会话已到截止时间，刷新不再生效，请重新登录。
          </p>
          <p v-else-if="sessionStore.isAccessTokenExpired" class="banner">
            访问令牌已过期，刷新令牌仍有效，可续期后继续使用。
          </p>

          <dl class="info-list">
            <div class="info-row">
              <dt>登录账号</dt>
              <dd>{{ sessionStore.account || "—" }}</dd>
            </div>
            <div class="info-row">
              <dt>JTI</dt>
              <dd class="mono">{{ sessionStore.jti || "—" }}</dd>
            </div>
            <div class="info-row">
              <dt>访问令牌</dt>
              <dd class="mono">{{ maskToken(sessionStore.accessToken) }}</dd>
            </div>
            <div class="info-row">
              <dt>刷新令牌</dt>
              <dd class="mono">{{ maskToken(sessionStore.refreshToken) }}</dd>
            </div>
            <div class="info-row">
              <dt>访问令牌到期</dt>
              <dd>{{ formatUnixSeconds(sessionStore.accessTokenExpireAt) }}</dd>
            </div>
            <div class="info-row">
              <dt>会话到期</dt>
              <dd>{{ formatUnixSeconds(sessionStore.refreshTokenExpireAt) }}</dd>
            </div>
          </dl>

          <p v-if="refreshNotice" class="inline-note inline-note--ok">
            {{ refreshNotice }}
          </p>
          <p v-if="refreshError" class="inline-note inline-note--error">
            {{ refreshError }}
          </p>
          <p v-if="logoutError" class="inline-note inline-note--error">
            {{ logoutError }}
          </p>

          <div class="actions">
            <button
              type="button"
              class="apd-btn apd-btn--primary"
              :disabled="isRefreshing || !sessionStore.hasRefreshToken"
              @click="handleRefresh"
            >
              {{ isRefreshing ? "刷新中..." : "刷新会话" }}
            </button>
            <button
              type="button"
              class="apd-btn apd-btn--default"
              :disabled="isRefreshing || !sessionStore.hasRefreshToken"
              @click="handleConcurrentRefresh"
            >
              并发续期验证
            </button>
          </div>

          <p class="hint">
            并发续期验证会同时发起三次续期，预期只发出 1 次
            <code>POST /api/v1/auth/refreshToken</code>。
          </p>

          <div class="divider" />

          <div class="actions">
            <button
              type="button"
              class="apd-btn apd-btn--default"
              :disabled="isLoggingOut"
              @click="handleLogoutCurrent"
            >
              退出当前设备
            </button>
            <button
              type="button"
              class="apd-btn apd-btn--danger"
              :disabled="isLoggingOut"
              @click="handleLogoutAll"
            >
              退出全部设备
            </button>
          </div>
          <p class="hint">
            退出会调用 <code>POST /api/v1/auth/logout</code> 撤销服务端会话，并清理本地凭证。
          </p>
        </section>

        <aside class="side">
          <section class="apd-card">
            <header class="card-head">
              <h2>登录密码</h2>
              <button
                type="button"
                class="text-button"
                :disabled="isLoadingPassword"
                @click="loadPasswordStatus"
              >
                重新查询
              </button>
            </header>
            <p
              class="password-state"
              :class="{
                'password-state--on': passwordStatus === true,
                'password-state--off': passwordStatus === false,
              }"
            >
              {{ passwordStatusText }}
            </p>
            <p v-if="passwordError" class="inline-note inline-note--error">
              {{ passwordError }}
            </p>
            <p class="side-desc">
              设置或修改登录密码前，需要先校验当前绑定的邮箱或手机号。
            </p>
            <router-link to="/security" class="side-link">
              前往账号安全
            </router-link>
          </section>

          <section class="apd-card">
            <header class="card-head">
              <h2>腾讯 IM</h2>
            </header>
            <p class="side-desc">
              使用当前访问令牌获取 IM 登录签名，不影响 APD 会话。
            </p>
            <button
              type="button"
              class="apd-btn apd-btn--default side-btn"
              :disabled="isLoadingImSig"
              @click="handleFetchImSig"
            >
              {{
                isLoadingImSig
                  ? "获取中..."
                  : imSig
                    ? "刷新 IM 凭证"
                    : "获取 IM 凭证"
              }}
            </button>
            <p v-if="imSigError" class="inline-note inline-note--error">
              {{ imSigError }}
            </p>
            <dl v-if="imSig" class="info-list info-list--compact">
              <div class="info-row">
                <dt>IM 用户</dt>
                <dd class="mono">{{ imSig.imUserId }}</dd>
              </div>
              <div class="info-row">
                <dt>SDKAppID</dt>
                <dd class="mono">{{ imSig.imSdkAppId }}</dd>
              </div>
              <div class="info-row">
                <dt>UserSig</dt>
                <dd class="mono">{{ maskToken(imSig.imUserSig) }}</dd>
              </div>
              <div class="info-row">
                <dt>签名到期</dt>
                <dd>{{ formatUnixSeconds(imSig.imUserSigExpireAt) }}</dd>
              </div>
            </dl>
          </section>
        </aside>
      </div>
    </main>
  </div>
</template>

<style scoped>
.page-shell {
  min-height: 100vh;
  background: var(--apd-bg);
}

.page {
  max-width: 1080px;
  margin: 0 auto;
  padding: 28px 24px 48px;
}

.page-head h1 {
  margin: 0;
  color: var(--apd-primary);
  font-size: 20px;
  font-weight: 800;
}

.page-head p {
  margin: 6px 0 0;
  color: var(--apd-text-muted);
  font-size: 13px;
}

.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
  gap: 20px;
  align-items: start;
  margin-top: 20px;
}

.side {
  display: grid;
  gap: 20px;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
}

.card-head h2 {
  margin: 0;
  color: var(--apd-text);
  font-size: 15px;
  font-weight: 800;
}

.status-tag {
  border-radius: 4px;
  padding: 3px 8px;
  font-size: 12px;
  font-weight: 600;
}

.status-tag--on {
  background: #e8f8ef;
  color: var(--apd-success);
}

.status-tag--warn {
  background: #fff4e5;
  color: #c87a00;
}

.status-tag--expired {
  background: #fff0ee;
  color: var(--apd-danger);
}

.status-tag--off {
  background: #f2f3f5;
  color: var(--apd-text-muted);
}

.banner {
  margin: 0 0 14px;
  border-radius: 8px;
  padding: 10px 12px;
  background: #fff7e8;
  color: #b26a00;
  font-size: 13px;
  line-height: 1.6;
}

.banner--danger {
  background: #fff0ee;
  color: #d33a2c;
}

.info-list {
  margin: 0;
  border-top: 1px solid #f0f1f3;
}

.info-row {
  display: flex;
  justify-content: space-between;
  gap: 24px;
  padding: 11px 0;
  border-bottom: 1px solid #f0f1f3;
}

.info-row dt {
  flex: 0 0 auto;
  color: var(--apd-text-secondary);
  font-size: 13px;
}

.info-row dd {
  min-width: 0;
  margin: 0;
  color: var(--apd-text);
  font-size: 13px;
  text-align: right;
  overflow-wrap: anywhere;
}

.info-row dd.mono,
.mono {
  font-family: "SFMono-Regular", Consolas, "Liberation Mono", monospace;
  font-size: 12px;
}

.info-list--compact {
  margin-top: 12px;
  border-top: 0;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 16px;
}

.divider {
  height: 1px;
  margin: 20px 0 0;
  background: #f0f1f3;
}

.hint {
  margin: 12px 0 0;
  color: var(--apd-text-muted);
  font-size: 12px;
  line-height: 1.7;
}

.hint code,
.side-desc code {
  border-radius: 4px;
  padding: 1px 5px;
  background: #f3f4f6;
  color: var(--apd-text-secondary);
  font-size: 12px;
}

.inline-note {
  margin: 12px 0 0;
  border-radius: 8px;
  padding: 9px 12px;
  font-size: 13px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.inline-note--ok {
  background: #e8f8ef;
  color: #007a52;
}

.inline-note--error {
  background: #fff0ee;
  color: #d33a2c;
}

.side-desc {
  margin: 0;
  color: var(--apd-text-secondary);
  font-size: 13px;
  line-height: 1.7;
}

.password-state {
  margin: 0 0 8px;
  color: var(--apd-text-secondary);
  font-size: 15px;
  font-weight: 700;
}

.password-state--on {
  color: var(--apd-success);
}

.password-state--off {
  color: var(--apd-text);
}

.side-link {
  display: inline-block;
  margin-top: 14px;
  color: var(--apd-brand);
  font-size: 13px;
  font-weight: 700;
}

.side-link:hover {
  text-decoration: underline;
}

.side-btn {
  width: 100%;
  margin-top: 12px;
}

.text-button {
  border: 0;
  padding: 0;
  background: transparent;
  color: var(--apd-brand);
  font-size: 12px;
  font-weight: 600;
}

.text-button:disabled {
  color: var(--apd-text-muted);
}

@media (max-width: 860px) {
  .layout {
    grid-template-columns: 1fr;
  }

  .page {
    padding: 20px 16px 40px;
  }
}
</style>
