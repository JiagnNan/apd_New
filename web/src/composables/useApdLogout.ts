// 退出登录逻辑，供顶部导航与账号概览共用。
import { logoutApd } from "@/api/apdAccountApi";
import { ApdProtectedRequestError } from "@/api/apdProtectedRequest";
import { isApdSessionExpiredError } from "@/services/apdSessionRefresh";
import { useApdSessionStore } from "@/stores/apdSession";
import { ref } from "vue";
import { useRouter } from "vue-router";

// 将退出登录异常转换为可展示文案。
function resolveLogoutMessage(error: unknown) {
  if (error instanceof ApdProtectedRequestError) {
    if (error.httpStatus === 401) {
      return "当前会话已失效，请重新登录";
    }
    return error.message || "退出登录失败，请稍后重试";
  }
  return "网络异常，请稍后重试";
}

export function useApdLogout() {
  const router = useRouter();
  const sessionStore = useApdSessionStore();

  // 退出请求进行中标记，用于禁用按钮避免重复触发。
  const isLoggingOut = ref(false);
  // 退出登录失败时的提示文案。
  const logoutError = ref("");

  // 跳转登录页并清空本地会话。
  function redirectToLogin() {
    sessionStore.clearSession();
    router.replace({ path: "/auth", query: { mode: "login" } });
  }

  // 通知服务端撤销会话，成功后再清理本地凭证。
  async function logout(isAll: boolean) {
    if (isLoggingOut.value) {
      return false;
    }

    isLoggingOut.value = true;
    logoutError.value = "";

    try {
      await logoutApd(isAll);
      redirectToLogin();
      return true;
    } catch (error) {
      // 刷新或会话已失效时本地凭证已被清理，直接引导重新登录。
      if (isApdSessionExpiredError(error)) {
        redirectToLogin();
        return true;
      }

      logoutError.value = resolveLogoutMessage(error);
      return false;
    } finally {
      isLoggingOut.value = false;
    }
  }

  return {
    isLoggingOut,
    logoutError,
    logout,
  };
}
