<!-- 账号安全页，查询登录密码状态，并通过验证码校验获取设置或修改密码所需的验证凭证。 -->
<script setup lang="ts">
import type { ApdVerifyTokenResult } from "@/api/apdAccountApi";
import type { ApdCodeType } from "@/api/apdAuth";
import { fetchApdPasswordStatus, verifyApdCode } from "@/api/apdAccountApi";
import { ApdAuthError, sendApdCode } from "@/api/apdAuth";
import { ApdProtectedRequestError } from "@/api/apdProtectedRequest";
import ApdHeader from "@/components/ApdHeader.vue";
import { isApdSessionExpiredError } from "@/services/apdSessionRefresh";
import { useApdSessionStore } from "@/stores/apdSession";
import { computed, onMounted, onUnmounted, ref, watch } from "vue";

// 密码业务场景：set 首次设置密码，change 修改登录密码。
type PasswordScene = "set" | "change";

// 发码时的字符串 codeType，校验验证码时使用对应的整数。
const SCENE_SEND_CODE_TYPE: Record<PasswordScene, ApdCodeType> = {
  set: "5",
  change: "6",
};
const SCENE_VERIFY_CODE_TYPE: Record<PasswordScene, number> = {
  set: 5,
  change: 6,
};

// 验证码固定为 5 位数字字符串。
const APD_CODE_LENGTH = 5;
// 后端未返回有效倒计时秒数时使用的默认值。
const DEFAULT_COUNTDOWN_SECONDS = 60;

const sessionStore = useApdSessionStore();

// 当前密码业务场景，默认由密码状态决定。
const scene = ref<PasswordScene>("set");
// 当前绑定的邮箱或手机号，默认取登录时填写的账号。
const number = ref(sessionStore.account || "");
// 验证码输入值，保持字符串形式以保留前导零。
const code = ref("");
// 当前错误提示文案。
const errorMessage = ref("");
// 当前成功提示文案。
const noticeMessage = ref("");
// 验证码是否正在发送。
const isSending = ref(false);
// 校验是否正在提交，用于阻止重复点击。
const isSubmitting = ref(false);
// 重发验证码的剩余秒数。
const countdown = ref(0);
// 校验成功后签发的短期凭证。
const verifyResult = ref<ApdVerifyTokenResult | null>(null);

// 密码状态：null 表示尚未获取成功。
const passwordStatus = ref<boolean | null>(null);
// 密码状态是否正在查询。
const isLoadingPassword = ref(false);
// 密码状态查询失败提示。
const passwordError = ref("");

// 倒计时定时器句柄。
let countdownTimer: ReturnType<typeof setInterval> | undefined;

// 去除首尾空白后的账号，发码与校验必须使用同一值。
const normalizedNumber = computed(() => number.value.trim());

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

// 发送验证码按钮是否可点击。
const canSendCode = computed(() => {
  return (
    Boolean(normalizedNumber.value) &&
    countdown.value === 0 &&
    !isSending.value &&
    !isSubmitting.value
  );
});

// 校验按钮是否可用，要求账号存在且验证码为 5 位数字。
const canSubmit = computed(() => {
  const codePattern = new RegExp(`^\\d{${APD_CODE_LENGTH}}$`);
  return (
    Boolean(normalizedNumber.value) &&
    codePattern.test(code.value) &&
    !isSubmitting.value
  );
});

// 发送按钮展示文案，倒计时期间显示剩余秒数。
const sendButtonText = computed(() => {
  return countdown.value > 0 ? `${countdown.value}s` : "获取验证码";
});

// 清理倒计时定时器，不修改当前秒数。
function clearCountdownTimer() {
  if (countdownTimer) {
    clearInterval(countdownTimer);
    countdownTimer = undefined;
  }
}

// 停止倒计时并重置为可重新发送状态。
function resetCountdown() {
  clearCountdownTimer();
  countdown.value = 0;
}

// 按服务端返回的秒数启动重发倒计时。
function startCountdown(seconds: number) {
  clearCountdownTimer();
  countdown.value = seconds > 0 ? seconds : DEFAULT_COUNTDOWN_SECONDS;
  countdownTimer = setInterval(() => {
    countdown.value -= 1;
    if (countdown.value <= 0) {
      resetCountdown();
    }
  }, 1000);
}

// 将 Unix 秒时间戳格式化为本地时间，空值显示占位符。
function formatUnixSeconds(value: number) {
  if (!value) {
    return "—";
  }
  return new Date(value * 1000).toLocaleString("zh-CN", {
    hour12: false,
  });
}

// 限制验证码输入为 5 位数字，保持字符串形式以保留前导零。
function handleCodeInput(event: Event) {
  const input = event.target as HTMLInputElement;
  const digits = input.value.replace(/\D/g, "").slice(0, 5);
  code.value = digits;
  input.value = digits;
}

// 切换密码业务场景，切换后需重新申请对应场景的验证码。
function changeScene(nextScene: PasswordScene) {
  if (scene.value === nextScene) {
    return;
  }
  scene.value = nextScene;
  code.value = "";
  verifyResult.value = null;
  errorMessage.value = "";
  noticeMessage.value = "";
  resetCountdown();
}

// 将发码失败转换为页面提示。
function resolveSendErrorMessage(error: unknown) {
  if (error instanceof ApdAuthError) {
    switch (error.code) {
      case 0:
        return "网络异常，请确认网关 127.0.0.1:8888 可访问";
      case 100005:
        return "手机号格式错误，请检查国际区号和号码长度";
      case 100080:
        return "验证码发送次数受限，请稍后再试";
      case 100081:
        return "发送受限或处理失败，请稍后重试";
      case 100082:
        return "验证码生成失败，请稍后重试";
      case 900005:
        return "验证码场景无效，请先联系后端确认";
      default:
        return error.message || "验证码发送失败，请稍后重试";
    }
  }
  return "验证码发送失败，请稍后重试";
}

// 将验证码校验失败转换为页面提示，失败时按业务码区分处理。
function resolveVerifyErrorMessage(error: unknown) {
  if (isApdSessionExpiredError(error)) {
    return error.message || "登录会话已失效，请重新登录";
  }

  if (error instanceof ApdProtectedRequestError) {
    if (error.httpStatus === 401) {
      return "登录凭证已失效，请重新登录";
    }

    switch (error.code) {
      case 0:
        return error.httpStatus
          ? `请求失败，HTTP ${error.httpStatus}`
          : "网络异常，请确认网关 127.0.0.1:8888 可访问";
      case 100012:
        // 验证码只能消费一次，失败后清空输入并保留账号。
        code.value = "";
        return error.message || "验证码无效或已过期，请重新输入";
      case 100083:
        return "当前接口暂不支持该验证码用途";
      case 100084:
        return "填写的联系方式类型与当前绑定不符";
      case 100085:
        return "该联系方式与当前账号绑定的信息不一致";
      case 100086:
        return "验证码与当前账号不匹配";
      default:
        return error.message || "校验失败，请稍后重试";
    }
  }

  return "校验失败，请稍后重试";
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

    if (typeof result?.hasPassword !== "boolean") {
      passwordStatus.value = null;
      passwordError.value = "密码状态获取失败，请稍后重试";
      return;
    }

    const isFirstLoad = passwordStatus.value === null;
    passwordStatus.value = result.hasPassword;

    // 首次拿到状态时，按是否已设置密码决定默认场景。
    if (isFirstLoad) {
      scene.value = result.hasPassword ? "change" : "set";
    }
  } catch (error) {
    passwordStatus.value = null;

    if (isApdSessionExpiredError(error)) {
      passwordError.value = error.message || "登录会话已失效，请重新登录";
    } else if (error instanceof ApdProtectedRequestError) {
      passwordError.value =
        error.httpStatus === 401
          ? "登录凭证已失效，请重新登录"
          : error.message || "密码状态获取失败，请稍后重试";
    } else {
      passwordError.value = "密码状态获取失败，请稍后重试";
    }
  } finally {
    isLoadingPassword.value = false;
  }
}

// 发送当前场景的验证码，并在响应仍对应当前账号和场景时启动倒计时。
async function handleSendCode() {
  if (!canSendCode.value) {
    return;
  }

  // 发码请求使用的账号和场景，用于响应返回后核对页面是否已变化。
  const requestNumber = normalizedNumber.value;
  const requestScene = scene.value;
  const requestCodeType = SCENE_SEND_CODE_TYPE[requestScene];

  errorMessage.value = "";
  noticeMessage.value = "";
  isSending.value = true;

  try {
    const result = await sendApdCode({
      number: requestNumber,
      codeType: requestCodeType,
    });

    // 用户在请求期间修改账号或切换场景时，丢弃本次响应，不启动倒计时。
    if (
      normalizedNumber.value !== requestNumber ||
      scene.value !== requestScene ||
      result.codeType !== requestCodeType
    ) {
      return;
    }

    startCountdown(Number(result.timeOut));
    noticeMessage.value = "验证码已发送，请查收；当前约 60 秒内有效";
  } catch (error) {
    errorMessage.value = resolveSendErrorMessage(error);
  } finally {
    isSending.value = false;
  }
}

// 提交验证码校验，成功后保存并展示验证凭证。
async function handleVerify() {
  if (isSubmitting.value) {
    return;
  }
  if (!canSubmit.value) {
    errorMessage.value = "请输入完整的 5 位数字验证码";
    return;
  }

  const requestNumber = normalizedNumber.value;
  const requestScene = scene.value;
  const requestCode = code.value;

  errorMessage.value = "";
  noticeMessage.value = "";
  verifyResult.value = null;
  isSubmitting.value = true;

  try {
    const result = await verifyApdCode({
      number: requestNumber,
      code: requestCode,
      codeType: SCENE_VERIFY_CODE_TYPE[requestScene],
    });

    // 页面在请求期间变化时丢弃本次结果，避免把旧场景的凭证展示到新场景。
    if (
      normalizedNumber.value !== requestNumber ||
      scene.value !== requestScene
    ) {
      return;
    }

    if (!result?.verifyToken) {
      errorMessage.value = "验证凭证响应缺少必要字段，请稍后重试";
      return;
    }

    verifyResult.value = result;
    code.value = "";
    resetCountdown();
    noticeMessage.value = "验证码校验通过，验证凭证 5 分钟内有效";
  } catch (error) {
    errorMessage.value = resolveVerifyErrorMessage(error);
  } finally {
    isSubmitting.value = false;
  }
}

// 更换账号时清空验证码与提示，避免把旧账号的码提交到新账号。
watch(number, () => {
  if (code.value) {
    code.value = "";
  }
  verifyResult.value = null;
  errorMessage.value = "";
  noticeMessage.value = "";
});

// 进入页面后查询密码状态。
onMounted(() => {
  loadPasswordStatus();
});

// 组件卸载时清理倒计时。
onUnmounted(() => {
  clearCountdownTimer();
});
</script>

<template>
  <div class="page-shell">
    <ApdHeader />

    <main class="page">
      <div class="page-head">
        <h1>账号安全</h1>
        <p>查询登录密码状态，并在设置或修改密码前完成身份验证</p>
      </div>

      <div class="layout">
        <section class="apd-card">
          <header class="card-head">
            <h2>身份验证</h2>
            <span class="scene-tag">
              {{ scene === "set" ? "首次设置密码" : "修改登录密码" }}
            </span>
          </header>

          <p class="desc">
            校验当前绑定的邮箱或手机号收到的验证码，通过后获得 5 分钟有效的验证凭证，供后续设置或修改密码使用。
          </p>

          <div class="scene-tabs">
            <button
              type="button"
              class="scene-tab"
              :class="{ 'scene-tab--active': scene === 'set' }"
              @click="changeScene('set')"
            >
              首次设置密码
            </button>
            <button
              type="button"
              class="scene-tab"
              :class="{ 'scene-tab--active': scene === 'change' }"
              @click="changeScene('change')"
            >
              修改登录密码
            </button>
          </div>

          <form class="form" @submit.prevent="handleVerify">
            <label class="field">
              <span class="field-label">当前绑定的邮箱或手机号</span>
              <input
                v-model.trim="number"
                class="apd-input"
                type="text"
                autocomplete="username"
                placeholder="邮箱，或带国际区号的手机号"
              />
            </label>

            <label class="field">
              <span class="field-label">验证码</span>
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
                />
                <button
                  type="button"
                  class="code-send"
                  :disabled="!canSendCode"
                  @click="handleSendCode"
                >
                  {{ isSending ? "发送中..." : sendButtonText }}
                </button>
              </div>
            </label>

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
              class="apd-btn apd-btn--primary verify-submit"
              :disabled="!canSubmit"
            >
              {{ isSubmitting ? "校验中..." : "校验验证码" }}
            </button>
          </form>

          <div v-if="verifyResult" class="result-box">
            <p class="result-title">验证凭证已签发</p>
            <dl class="result-list">
              <div class="result-row">
                <dt>verifyToken</dt>
                <dd class="mono">{{ verifyResult.verifyToken }}</dd>
              </div>
              <div class="result-row">
                <dt>过期时间</dt>
                <dd>{{ formatUnixSeconds(verifyResult.expiresAt) }}</dd>
              </div>
            </dl>
            <p class="result-note">
              凭证 5 分钟内有效，仅用于同一用户的同一用途。设置与修改密码接口尚未开放，当前仅完成身份验证步骤。
            </p>
          </div>
        </section>

        <aside class="side">
          <section class="apd-card">
            <header class="card-head">
              <h2>登录密码状态</h2>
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
              首次设置密码与修改密码分别使用验证码场景 "5" 和 "6"；修改密码还需额外校验旧密码。
            </p>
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
  gap: 12px;
  margin-bottom: 14px;
}

.card-head h2 {
  margin: 0;
  color: var(--apd-text);
  font-size: 15px;
  font-weight: 800;
}

.scene-tag {
  border-radius: 4px;
  padding: 3px 8px;
  background: #f2f3f5;
  color: var(--apd-text-secondary);
  font-size: 12px;
  font-weight: 600;
}

.desc {
  margin: 0;
  color: var(--apd-text-secondary);
  font-size: 13px;
  line-height: 1.7;
}

.scene-tabs {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 2px;
  margin-top: 16px;
  border: 1px solid var(--apd-border);
  border-radius: 10px;
  padding: 2px;
  background: #fff;
}

.scene-tab {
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

.scene-tab--active {
  background: var(--apd-gradient);
  color: #fff;
}

.form {
  display: grid;
  gap: 14px;
  margin-top: 18px;
}

.field {
  display: grid;
  gap: 8px;
}

.field-label {
  color: var(--apd-text-secondary);
  font-size: 13px;
  font-weight: 600;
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

.verify-submit {
  width: 100%;
  height: 50px;
  font-size: 16px;
}

.result-box {
  margin-top: 20px;
  border: 1px solid var(--apd-divider);
  border-radius: 10px;
  padding: 16px;
  background: #fafbfc;
}

.result-title {
  margin: 0 0 10px;
  color: var(--apd-text);
  font-size: 14px;
  font-weight: 800;
}

.result-list {
  margin: 0;
  border-top: 1px solid #eceef0;
}

.result-row {
  display: flex;
  justify-content: space-between;
  gap: 20px;
  padding: 9px 0;
  border-bottom: 1px solid #eceef0;
}

.result-row dt {
  flex: 0 0 auto;
  color: var(--apd-text-secondary);
  font-size: 13px;
}

.result-row dd {
  min-width: 0;
  margin: 0;
  color: var(--apd-text);
  font-size: 13px;
  text-align: right;
  overflow-wrap: anywhere;
}

.result-row dd.mono {
  font-family: "SFMono-Regular", Consolas, "Liberation Mono", monospace;
  font-size: 12px;
}

.result-note {
  margin: 10px 0 0;
  color: var(--apd-text-muted);
  font-size: 12px;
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

.side-desc {
  margin: 8px 0 0;
  color: var(--apd-text-secondary);
  font-size: 13px;
  line-height: 1.7;
}

.inline-note {
  margin: 8px 0 0;
  border-radius: 8px;
  padding: 9px 12px;
  font-size: 13px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.inline-note--error {
  background: #fff0ee;
  color: #d33a2c;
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

  .code-send {
    flex-basis: 104px;
  }
}
</style>
