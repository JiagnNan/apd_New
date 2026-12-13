// 会话续期管理器：访问令牌过期时换取新令牌，并保证并发场景下同一会话只发起一次刷新。
// 关键约束来自联调文档：刷新令牌一次性使用，重复提交同一刷新令牌会返回 100011。
import type { ApdAuthSession } from "@/api/apdAuth";
import { readonly, ref } from "vue";
import {
  APD_CODE_REFRESH_TOKEN_INVALID,
  APD_CODE_SESSION_INVALID,
  APD_NETWORK_ERROR_CODE,
  ApdAuthError,
  isApdAuthSession,
  refreshApdSession,
} from "@/api/apdAuth";
import { useApdSessionStore } from "@/stores/apdSession";

// 会话已失效，必须重新登录；本地凭证同时已被清理。
export class ApdSessionExpiredError extends Error {
  // 创建会话失效错误，默认提示用户重新登录。
  constructor(message = "登录会话已失效，请重新登录") {
    super(message);
    this.name = "ApdSessionExpiredError";
  }
}

// 暂时无法刷新，例如服务端异常或网络中断；本地凭证保留，避免连续重试。
export class ApdSessionRefreshUnavailableError extends Error {
  // 创建临时续期错误，默认提示用户稍后重试。
  constructor(message = "暂时无法刷新会话，请稍后重试") {
    super(message);
    this.name = "ApdSessionRefreshUnavailableError";
  }
}

// 会话失效后的统一处理回调，由应用入口注册，用于跳转登录页。
type ApdSessionExpiredHandler = () => void;

let sessionExpiredHandler: ApdSessionExpiredHandler | null = null;

// 注册会话失效回调，重复注册时后者覆盖前者。
export function onApdSessionExpired(handler: ApdSessionExpiredHandler) {
  sessionExpiredHandler = handler;
}

// 正在执行的刷新任务。同一时刻最多一个，所有并发请求共享同一结果。
let refreshTask: Promise<void> | null = null;

// 刷新请求实际发出次数，仅用于联调验证并发去重是否生效。
const refreshAttemptCount = ref(0);

// 只读的刷新次数，供页面展示。
export const apdRefreshAttemptCount = readonly(refreshAttemptCount);

// 将刷新失败按业务码分类：可恢复的保留凭证，不可恢复的清理登录态。
function classifyRefreshFailure(error: unknown): Error {
  if (error instanceof ApdSessionExpiredError) {
    return error;
  }

  const code = error instanceof ApdAuthError ? error.code : APD_NETWORK_ERROR_CODE;
  const message = error instanceof Error ? error.message : "";

  // 刷新令牌过期、签名无效、已被使用，或会话被删除、账号不可用，都无法再恢复。
  if (
    code === APD_CODE_REFRESH_TOKEN_INVALID ||
    code === APD_CODE_SESSION_INVALID
  ) {
    return new ApdSessionExpiredError(message || undefined);
  }

  // 900001、500001 与网络异常属于可恢复故障，保留凭证等待下次重试。
  return new ApdSessionRefreshUnavailableError(message || undefined);
}

// 执行一次完整的刷新流程：记录旧凭证、调用接口、比较快照、按需落盘。
async function performRefresh(): Promise<void> {
  const store = useApdSessionStore();
  // 快照本次使用的刷新令牌，用于识别迟到的响应。
  const usedRefreshToken = store.refreshToken;

  if (!usedRefreshToken) {
    store.clearSession();
    throw new ApdSessionExpiredError();
  }

  refreshAttemptCount.value += 1;

  let session: ApdAuthSession;

  try {
    session = await refreshApdSession(usedRefreshToken);
  } catch (error) {
    const failure = classifyRefreshFailure(error);

    // 仅当本地仍保存本次使用的刷新令牌时清理登录态，
    // 避免误清期间由重新登录或另一次成功刷新建立的新会话。
    if (
      failure instanceof ApdSessionExpiredError &&
      store.refreshToken === usedRefreshToken
    ) {
      store.clearSession();
      sessionExpiredHandler?.();
    }

    throw failure;
  }

  if (!isApdAuthSession(session)) {
    throw new ApdSessionRefreshUnavailableError("会话响应字段不完整，请稍后重试");
  }

  // 响应到达时本地凭证已变：用户已退出、切换账号，或已有更新的刷新结果。
  // 此时丢弃本次结果，防止旧凭证覆盖新会话。
  if (store.refreshToken !== usedRefreshToken) {
    if (!store.accessToken) {
      throw new ApdSessionExpiredError();
    }
    return;
  }

  // 一次性替换五个字段，账号沿用原值。
  store.setSession(session);
}

// 取得可用于受保护请求的访问令牌。
// force 为 true 时即使本地判断未过期也主动刷新，用于 401 后的强制续期和手动刷新。
export function ensureFreshAccessToken(force = false): Promise<string> {
  const store = useApdSessionStore();

  // 会话已到截止时间，刷新必然失败，直接清理并转登录。
  if (store.isSessionExpired) {
    store.clearSession();
    sessionExpiredHandler?.();
    return Promise.reject(new ApdSessionExpiredError());
  }

  if (!store.refreshToken) {
    return Promise.reject(new ApdSessionExpiredError());
  }

  // 访问令牌仍在有效期内，直接复用，不产生刷新请求。
  if (!force && !store.isAccessTokenExpired) {
    return Promise.resolve(store.accessToken);
  }

  // 已有刷新在进行中，复用同一个任务，避免并发请求各发一次刷新。
  if (!refreshTask) {
    refreshTask = performRefresh().finally(() => {
      refreshTask = null;
    });
  }

  return refreshTask.then(() => {
    const latestAccessToken = store.accessToken;

    if (!latestAccessToken) {
      throw new ApdSessionExpiredError();
    }

    return latestAccessToken;
  });
}

// 主动刷新一次会话，用于页面手动续期和并发验证。
export function refreshSessionManually(): Promise<string> {
  return ensureFreshAccessToken(true);
}

// 判断错误是否为需要重新登录的会话失效错误。
export function isApdSessionExpiredError(
  error: unknown,
): error is ApdSessionExpiredError {
  return error instanceof ApdSessionExpiredError;
}
