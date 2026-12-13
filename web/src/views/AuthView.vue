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

// 提交登录或注册，成功后进入会话状态页。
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
    <div class="orb orb--violet" aria-hidden="true" />
    <div class="orb orb--blue" aria-hidden="true" />
    <div class="orb orb--pink" aria-hidden="true" />

    <section class="auth-card">
      <header class="auth-header">
        <div class="brand-mark">APD</div>
        <h1>{{ mode === "login" ? "登录以继续" : "注册新账号" }}</h1>
        <p>验证码将发送到邮箱或手机号</p>
      </header>

      <nav class="mode-tabs" aria-label="登录注册切换">
        <button
          type="button"
          class="mode-tab"
          :class="{ 'mode-tab--active': mode === 'login' }"
          @click="switchMode('login')"
        >
          登录
        </button>
        <button
          type="button"
          class="mode-tab"
          :class="{ 'mode-tab--active': mode === 'register' }"
          @click="switchMode('register')"
        >
          注册
        </button>
      </nav>

      <form class="auth-form" @submit.prevent="handleSubmit">
        <label class="field">
          <span class="field-label">邮箱 / 手机号</span>
          <input
            v-model.trim="number"
            class="field-input"
            type="text"
            autocomplete="username"
            placeholder="邮箱，或带国际区号的手机号，如 84912113260"
          />
        </label>

        <label class="field">
          <span class="field-label">验证码</span>
          <div class="code-row">
            <input
              :value="code"
              class="field-input code-input"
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
              class="send-button"
              :disabled="!canSendCode"
              @click="sendCode"
            >
              {{ isSending ? "发送中..." : sendButtonText }}
            </button>
          </div>
        </label>

        <p class="code-hint">
          验证码为 5 位数字，当前 60 秒内有效；手机号需直接填写区号和号码
        </p>

        <p v-if="errorMessage" class="message message--error" role="alert">
          {{ errorMessage }}
        </p>
        <p v-else-if="noticeMessage" class="message message--success">
          {{ noticeMessage }}
        </p>

        <button
          type="submit"
          class="apd-primary-button"
          :disabled="!canSubmit"
        >
          {{
            isSubmitting
              ? "提交中..."
              : mode === "login"
                ? "登录"
                : "注册"
          }}
        </button>
      </form>

      <footer class="auth-footer">
        <span>{{ mode === "login" ? "还没有账号？" : "已有账号？" }}</span>
        <button type="button" class="link-button" @click="handleSwitchMode">
          {{ mode === "login" ? "去注册" : "去登录" }}
        </button>
      </footer>
    </section>
  </main>
</template>

<style scoped>
.auth-page {
  position: relative;
  display: flex;
  min-height: 100vh;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  padding: 32px 20px;
  background:
    radial-gradient(circle at 6% 8%, rgba(194, 173, 255, 0.5), transparent 32%),
    radial-gradient(circle at 96% 10%, rgba(180, 235, 255, 0.58), transparent 34%),
    linear-gradient(155deg, #f6f2ff 0%, #fbfdff 46%, #fff4fb 100%);
}

.auth-page::before {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(rgba(100, 96, 255, 0.16) 0.7px, transparent 0.7px);
  background-size: 18px 18px;
  content: "";
  mask-image: linear-gradient(to bottom, rgba(0, 0, 0, 0.55), transparent 58%);
  pointer-events: none;
}

.orb {
  position: absolute;
  border-radius: 999px;
  filter: blur(3px);
  pointer-events: none;
}

.orb--violet {
  top: -90px;
  left: -110px;
  width: 250px;
  height: 250px;
  background: rgba(145, 112, 255, 0.14);
}

.orb--blue {
  top: 17%;
  right: -100px;
  width: 220px;
  height: 220px;
  background: rgba(105, 215, 255, 0.15);
}

.orb--pink {
  bottom: -130px;
  left: 28%;
  width: 290px;
  height: 290px;
  background: rgba(255, 158, 211, 0.14);
}

.auth-card {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 430px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.92);
  border-radius: 24px;
  padding: 28px 24px 24px;
  background: rgba(255, 255, 255, 0.88);
  box-shadow: 0 24px 70px rgba(65, 53, 157, 0.18);
  backdrop-filter: blur(22px);
}

.auth-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.brand-mark {
  display: flex;
  width: 68px;
  height: 68px;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(199, 188, 255, 0.54);
  border-radius: 20px;
  background: linear-gradient(145deg, #ffffff, #eeeaff);
  box-shadow: 0 10px 30px rgba(100, 96, 255, 0.16);
  color: var(--apd-primary);
  font-size: 22px;
  font-weight: 800;
  letter-spacing: 0.08em;
}

.auth-header h1 {
  margin: 14px 0 0;
  color: #280071;
  font-size: 21px;
  font-weight: 800;
  line-height: 1.4;
}

.auth-header p {
  margin: 6px 0 0;
  color: var(--apd-text-secondary);
  font-size: 13px;
}

.mode-tabs {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 4px;
  margin-top: 22px;
  border-radius: 14px;
  padding: 4px;
  background: var(--apd-primary-soft);
}

.mode-tab {
  height: 38px;
  border: 0;
  border-radius: 11px;
  background: transparent;
  color: #8d88ad;
  font-size: 14px;
  font-weight: 700;
  transition:
    color 180ms ease,
    background-color 180ms ease,
    box-shadow 180ms ease;
}

.mode-tab--active {
  background: #fff;
  box-shadow: 0 4px 14px rgba(77, 66, 167, 0.12);
  color: #4e48d8;
}

.auth-form {
  display: grid;
  gap: 14px;
  margin-top: 20px;
}

.field {
  display: grid;
  gap: 7px;
}

.field-label {
  color: var(--apd-text-secondary);
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.field-input {
  width: 100%;
  height: 50px;
  border: 1px solid var(--apd-border);
  border-radius: 14px;
  outline: 0;
  padding: 0 14px;
  background: #fbfaff;
  color: var(--apd-text);
  font-size: 15px;
  font-weight: 600;
  transition:
    border-color 180ms ease,
    box-shadow 180ms ease,
    background-color 180ms ease;
}

.field-input::placeholder {
  color: #aaa6bf;
  font-weight: 500;
}

.field-input:focus {
  border-color: #7772ff;
  background: #fff;
  box-shadow: 0 0 0 3px rgba(100, 96, 255, 0.1);
}

.code-row {
  display: flex;
  gap: 10px;
}

.code-input {
  flex: 1;
  letter-spacing: 0.18em;
}

.send-button {
  flex: 0 0 112px;
  height: 50px;
  border: 1px solid #7772ff;
  border-radius: 12px;
  background: #fff;
  color: #5f59e8;
  font-size: 13px;
  font-weight: 700;
  transition:
    background-color 160ms ease,
    color 160ms ease,
    opacity 160ms ease;
}

.send-button:not(:disabled):hover {
  background: #f2f0ff;
}

.send-button:disabled {
  border-color: #d9d5f4;
  color: #aaa6bf;
  opacity: 0.75;
}

.code-hint {
  margin: 0;
  color: #8d88ad;
  font-size: 12px;
  line-height: 1.6;
}

.message {
  margin: 0;
  border-radius: 10px;
  padding: 10px 12px;
  font-size: 13px;
  line-height: 1.5;
}

.message--error {
  background: rgba(208, 48, 80, 0.08);
  color: var(--apd-danger);
}

.message--success {
  background: rgba(24, 160, 88, 0.1);
  color: var(--apd-success);
}

.apd-primary-button {
  margin-top: 2px;
}

.auth-footer {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  margin-top: 18px;
  color: var(--apd-text-secondary);
  font-size: 13px;
}

.link-button {
  border: 0;
  padding: 0;
  background: transparent;
  color: var(--apd-primary);
  font-size: 13px;
  font-weight: 700;
  text-decoration: underline;
}

@media (max-width: 480px) {
  .auth-card {
    padding: 24px 18px 20px;
  }

  .send-button {
    flex-basis: 98px;
  }
}
</style>
