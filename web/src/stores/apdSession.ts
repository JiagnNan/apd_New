// APD 登录会话状态，持久化访问令牌、刷新令牌和过期时间，供登录态判断与后续接口调用使用。
import type { ApdAuthSession } from "@/api/apdAuth";
import { defineStore } from "pinia";
import { computed, ref } from "vue";

// APD 会话持久化键名。
const APD_SESSION_STORAGE_KEY = "apd-auth-session";

export const useApdSessionStore = defineStore(
  "apdSession",
  () => {
    // 访问令牌，调用受保护接口时放入 Authorization 请求头。
    const accessToken = ref("");
    // 刷新令牌，仅用于换取新令牌；每次刷新成功后旧值立即失效。
    const refreshToken = ref("");
    // 访问令牌过期时间，Unix 秒。
    const accessTokenExpireAt = ref(0);
    // 刷新令牌过期时间，同时表示本次会话的截止时间，Unix 秒。
    const refreshTokenExpireAt = ref(0);
    // 本次签发的访问令牌标识。
    const jti = ref("");
    // 当前登录账号，仅用于联调页展示，不参与鉴权。
    const account = ref("");

    // 访问令牌是否已过期，按秒级时间戳与当前毫秒时间比较。
    const isAccessTokenExpired = computed(() => {
      return (
        accessTokenExpireAt.value > 0 &&
        Date.now() >= accessTokenExpireAt.value * 1000
      );
    });

    // 本地是否保存了可用于续期的刷新令牌。
    const hasRefreshToken = computed(() => Boolean(refreshToken.value));

    // 会话是否已到截止时间，此时任何刷新都会失败，只能重新登录。
    const isSessionExpired = computed(() => {
      return (
        refreshTokenExpireAt.value > 0 &&
        Date.now() >= refreshTokenExpireAt.value * 1000
      );
    });

    // 当前是否持有可用的访问令牌。
    const isAuthenticated = computed(() => {
      return Boolean(accessToken.value) && !isAccessTokenExpired.value;
    });

    // 保存服务端返回的完整会话，并覆盖旧凭证。
    // 刷新场景传入空账号时保留原账号，避免刷新后账号展示丢失。
    function setSession(session: ApdAuthSession, loginAccount = "") {
      accessToken.value = session.accessToken;
      refreshToken.value = session.refreshToken;
      accessTokenExpireAt.value = session.accessTokenExpireAt;
      refreshTokenExpireAt.value = session.refreshTokenExpireAt;
      jti.value = session.jti;
      account.value = loginAccount || account.value;
    }

    // 清空本地会话，用于退出登录或令牌失效场景。
    function clearSession() {
      accessToken.value = "";
      refreshToken.value = "";
      accessTokenExpireAt.value = 0;
      refreshTokenExpireAt.value = 0;
      jti.value = "";
      account.value = "";
    }

    return {
      accessToken,
      refreshToken,
      accessTokenExpireAt,
      refreshTokenExpireAt,
      jti,
      account,
      isAccessTokenExpired,
      hasRefreshToken,
      isSessionExpired,
      isAuthenticated,
      setSession,
      clearSession,
    };
  },
  {
    persist: {
      key: APD_SESSION_STORAGE_KEY,
    },
  },
);
