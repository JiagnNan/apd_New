// APD 验证码认证逻辑，封装发码、登录、注册、倒计时、会话保存和错误码处理。
import type { ApdAuthSession, ApdCodeType } from "@/api/apdAuth";
import { ApdAuthError, APD_NETWORK_ERROR_CODE, isApdAuthSession, loginWithApd, registerWithApd, sendApdCode } from "@/api/apdAuth";
import { useApdSessionStore } from "@/stores/apdSession";
import { computed, onUnmounted, ref, watch } from "vue";

// 当前认证场景：登录或注册。
export type ApdAuthMode = "login" | "register";

// 验证码固定为 5 位数字字符串。
const APD_CODE_LENGTH = 5;
// 后端未返回有效倒计时秒数时使用的默认值。
const DEFAULT_COUNTDOWN_SECONDS = 60;
// 注册码提交到已存在账号时返回的业务码。
const APD_CODE_ACCOUNT_EXISTS = 100060;
// 登录码提交到未注册账号时返回的业务码。
const APD_CODE_ACCOUNT_NOT_FOUND = 100030;
// 验证码错误、过期、已用或场景不匹配时返回的业务码。
const APD_CODE_INVALID = 100012;

// 管理登录和注册表单，提供发码、倒计时和提交操作。
export function useApdAuth(initialMode: ApdAuthMode = "login") {
  const sessionStore = useApdSessionStore();

  // 当前认证场景，决定验证码类型和提交接口。
  const mode = ref<ApdAuthMode>(initialMode);
  // 账号输入值，邮箱或带国际区号的手机号。
  const number = ref("");
  // 验证码输入值，保持字符串形式以保留前导零。
  const code = ref("");
  // 当前错误提示文案。
  const errorMessage = ref("");
  // 当前成功提示文案，例如验证码已发送。
  const noticeMessage = ref("");
  // 验证码是否正在发送。
  const isSending = ref(false);
  // 登录或注册是否正在提交，用于阻止重复点击。
  const isSubmitting = ref(false);
  // 重发验证码的剩余秒数。
  const countdown = ref(0);
  // 倒计时定时器句柄。
  let countdownTimer: ReturnType<typeof setInterval> | undefined;

  // 当前场景对应的验证码类型：登录为 1，注册为 2。
  const codeType = computed<ApdCodeType>(() => {
    return mode.value === "register" ? "2" : "1";
  });

  // 去除首尾空白后的账号，两次请求必须使用同一值。
  const normalizedNumber = computed(() => number.value.trim());

  // 发送验证码按钮是否可点击。
  const canSendCode = computed(() => {
    return (
      Boolean(normalizedNumber.value) &&
      countdown.value === 0 &&
      !isSending.value &&
      !isSubmitting.value
    );
  });

  // 提交按钮是否可用，要求账号存在且验证码为 5 位数字。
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

  // 切换登录或注册场景，并要求重新申请对应场景的验证码。
  function switchMode(nextMode: ApdAuthMode) {
    if (mode.value === nextMode) {
      return;
    }
    mode.value = nextMode;
    code.value = "";
    errorMessage.value = "";
    noticeMessage.value = "";
    resetCountdown();
  }

  // 更换账号时清空已输入的验证码，避免把旧账号的码提交到新账号。
  watch(number, () => {
    if (code.value) {
      code.value = "";
    }
    errorMessage.value = "";
    noticeMessage.value = "";
  });

  // 根据业务码转换为页面提示，并处理需要切换场景或清空验证码的分支。
  function resolveAuthErrorMessage(error: unknown) {
    const apdError =
      error instanceof ApdAuthError
        ? error
        : new ApdAuthError(APD_NETWORK_ERROR_CODE);

    switch (apdError.code) {
      case APD_CODE_ACCOUNT_EXISTS: {
        // 注册码对应账号已存在，切到登录场景并允许重新申请登录码。
        mode.value = "login";
        code.value = "";
        resetCountdown();
        return "该账号已注册，已切换到登录，请重新获取登录验证码";
      }
      case APD_CODE_ACCOUNT_NOT_FOUND: {
        // 登录码对应账号未注册，切到注册场景并允许重新申请注册码。
        mode.value = "register";
        code.value = "";
        resetCountdown();
        return "该账号尚未注册，已切换到注册，请重新获取注册验证码";
      }
      case APD_CODE_INVALID: {
        // 验证码只能消费一次，失败后清空输入并保留账号。
        code.value = "";
        return apdError.message || "验证码无效或已过期，请重新输入";
      }
      case APD_NETWORK_ERROR_CODE: {
        return "网络异常，请确认网关 127.0.0.1:8888 可访问";
      }
      default: {
        return apdError.message || "请求失败，请稍后重试";
      }
    }
  }

  // 发送当前场景的验证码，并在响应仍对应当前账号和场景时启动倒计时。
  async function sendCode() {
    if (!canSendCode.value) {
      return;
    }

    // 发码请求使用的账号和场景，用于响应返回后核对页面是否已变化。
    const requestNumber = normalizedNumber.value;
    const requestMode = mode.value;
    const requestCodeType = codeType.value;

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
        mode.value !== requestMode ||
        result.codeType !== requestCodeType
      ) {
        return;
      }

      startCountdown(Number(result.timeOut));
      noticeMessage.value = "验证码已发送，请查收；当前约 60 秒内有效";
    } catch (error) {
      errorMessage.value = resolveAuthErrorMessage(error);
    } finally {
      isSending.value = false;
    }
  }

  // 提交登录或注册请求，成功后保存会话并返回是否成功。
  async function submit() {
    // 提交进行中直接忽略重复触发，避免覆盖当前请求状态。
    if (isSubmitting.value) {
      return false;
    }
    if (!canSubmit.value) {
      errorMessage.value = "请输入完整的 5 位数字验证码";
      return false;
    }

    // 提交时使用的账号、场景和验证码，避免异步期间页面状态变化影响判断。
    const submitNumber = normalizedNumber.value;
    const submitMode = mode.value;
    const submitCode = code.value;

    errorMessage.value = "";
    noticeMessage.value = "";
    isSubmitting.value = true;

    try {
      const session =
        submitMode === "register"
          ? await registerWithApd({ number: submitNumber, code: submitCode })
          : await loginWithApd({ number: submitNumber, code: submitCode });

      if (!isApdAuthSession(session)) {
        throw new ApdAuthError(APD_NETWORK_ERROR_CODE);
      }

      // 保存 APD 会话，并记录账号供联调页展示。
      sessionStore.setSession(session, submitNumber);
      code.value = "";
      resetCountdown();
      return true;
    } catch (error) {
      errorMessage.value = resolveAuthErrorMessage(error);
      return false;
    } finally {
      isSubmitting.value = false;
    }
  }

  // 组件卸载时清理倒计时，避免定时器继续运行。
  onUnmounted(() => {
    clearCountdownTimer();
  });

  return {
    mode,
    number,
    code,
    errorMessage,
    noticeMessage,
    isSending,
    isSubmitting,
    countdown,
    canSendCode,
    canSubmit,
    sendButtonText,
    sendCode,
    submit,
    switchMode,
  };
}
