<!-- 登录与注册页面，复用同一表单完成发码、登录、注册和场景切换。 -->
<script setup lang="ts">
import { useApdAuth } from "@/composables/useApdAuth";
import { useRoute, useRouter } from "vue-router";
import { watch } from "vue";

const route = useRoute();
const router = useRouter();

// 当前页面初始场景，由地址栏 mode 参数决定。
const initialMode = route.query.mode === "register" ? "register" : "login";

const {
  mode,
  number,
  code,
  errorMessage,
  noticeMessage,
  isSending,
  isSubmitting,
  canSendCode,
  canSubmit,
  sendButtonText,
  sendCode,
  submit,
  switchMode,
} = useApdAuth(initialMode);

// 同步当前场景到地址栏，便于刷新后保持登录或注册页面。
watch(mode, (nextMode) => {
  const nextQueryMode = nextMode === "register" ? "register" : undefined;
  if (route.query.mode === nextQueryMode) {
    return;
  }
  router.replace({
    query: {
      ...route.query,
      mode: nextQueryMode,
    },
  });
});

// 浏览器前进后退改变地址栏场景时，同步页面内的登录或注册状态。
watch(
  () => route.query.mode,
  (queryMode) => {
    const nextMode = queryMode === "register" ? "register" : "login";
    if (mode.value !== nextMode) {
      switchMode(nextMode);
    }
  },
);

// 限制验证码输入为 5 位数字，保持字符串形式以保留前导零。
function handleCodeInput(event: Event) {
  const input = event.target as HTMLInputElement;
  const digits = input.value.replace(/\D/g, "").slice(0, 5);
  code.value = digits;
  input.value = digits;
}

// 提交登录或注册，成功后进入账号概览页。
async function handleSubmit() {
  const success = await submit();
  if (success) {
    router.push("/");
  }
}

// 切换登录或注册场景，并清空当前验证码。
function handleSwitchMode() {
  switchMode(mode.value === "login" ? "register" : "login");
}
</script>

<template>
  <main class="auth-page">
    <section class="auth-card">
      <h1 class="auth-title">APD 账号</h1>
      <p class="auth-subtitle">
        {{ mode === "login" ? "使用邮箱或手机号验证码登录" : "注册新账号并直接登录" }}
      </p>

      <div class="auth-tabs" role="tablist" aria-label="登录注册切换">
        <button
          type="button"
          class="auth-tab"
          :class="{ 'auth-tab--active': mode === 'login' }"
          @click="switchMode('login')"
        >
          登录
        </button>
        <button
          type="button"
          class="auth-tab"
          :class="{ 'auth-tab--active': mode === 'register' }"
          @click="switchMode('register')"
        >
          注册
        </button>
      </div>

      <form class="auth-form" @submit.prevent="handleSubmit">
        <input
          v-model.trim="number"
          class="apd-input"
          type="text"
          autocomplete="username"
          placeholder="邮箱，或带国际区号的手机号"
        />

        <div class="code-row">
          <input
            :value="code"
            class="apd-input code-input"
            type="text"
            inputmode="numeric"
            autocomplete="one-time-code"
            maxlength="5"
            placeholder="请输入 5 位数字验证码"
            @input="handleCodeInput"
            @keyup.enter="handleSubmit"
          />
          <button
            type="button"
            class="code-send"
            :disabled="!canSendCode"
            @click="sendCode"
          >
            {{ isSending ? "发送中..." : sendButtonText }}
          </button>
        </div>

        <p
          v-if="errorMessage"
          class="form-message form-message--error"
          role="alert"
        >
          {{ errorMessage }}
        </p>
        <p v-else-if="noticeMessage" class="form-message form-message--success">
          {{ noticeMessage }}
        </p>

        <button
          type="submit"
          class="apd-btn apd-btn--primary auth-submit"
          :disabled="!canSubmit"
        >
          {{
            isSubmitting
              ? "提交中..."
              : mode === "login"
                ? "登录"
                : "注册并登录"
          }}
        </button>
      </form>

      <p class="auth-footer">
        {{ mode === "login" ? "还没有账号？" : "已有账号？" }}
        <button type="button" class="link-button" @click="handleSwitchMode">
          {{ mode === "login" ? "去注册" : "去登录" }}
        </button>
      </p>
    </section>
  </main>
</template>

<style scoped>
.auth-page {
  display: flex;
  min-height: 100vh;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  background: var(--apd-bg);
}

.auth-card {
  width: 100%;
  max-width: 430px;
  border: 1px solid var(--apd-divider);
  border-radius: 12px;
  padding: 36px 36px 28px;
  background: #fff;
}

.auth-title {
  margin: 0;
  color: var(--apd-primary);
  font-size: 22px;
  font-weight: 800;
  line-height: 1.4;
  text-align: center;
}

.auth-subtitle {
  margin: 8px 0 0;
  color: var(--apd-text-muted);
  font-size: 13px;
  text-align: center;
}

.auth-tabs {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 2px;
  margin-top: 24px;
  border: 1px solid var(--apd-border);
  border-radius: 10px;
  padding: 2px;
  background: #fff;
}

.auth-tab {
  height: 36px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--apd-text-muted);
  font-size: 14px;
  font-weight: 700;
  transition:
    color 160ms ease,
    background 160ms ease;
}

.auth-tab--active {
  background: var(--apd-gradient);
  color: #fff;
}

.auth-form {
  display: grid;
  gap: 14px;
  margin-top: 20px;
}

.code-row {
  display: flex;
  gap: 10px;
}

.code-input {
  flex: 1;
  letter-spacing: 0.16em;
}

.code-send {
  flex: 0 0 116px;
  height: 50px;
  border: 1px solid var(--apd-border);
  border-radius: 10px;
  background: #fff;
  color: var(--apd-brand);
  font-size: 14px;
  font-weight: 700;
  transition:
    border-color 160ms ease,
    color 160ms ease;
}

.code-send:not(:disabled):hover {
  border-color: var(--apd-brand);
}

.code-send:disabled {
  color: var(--apd-text-muted);
}

.form-message {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
}

.form-message--error {
  color: var(--apd-danger);
}

.form-message--success {
  color: var(--apd-success);
}

.auth-submit {
  width: 100%;
  height: 50px;
  font-size: 16px;
}

.auth-footer {
  margin: 18px 0 0;
  color: var(--apd-text-muted);
  font-size: 13px;
  text-align: center;
}

.link-button {
  border: 0;
  padding: 0;
  background: transparent;
  color: var(--apd-brand);
  font-size: 13px;
  font-weight: 700;
}

@media (max-width: 480px) {
  .auth-card {
    padding: 28px 20px 22px;
  }

  .code-send {
    flex-basis: 104px;
  }
}
</style>
