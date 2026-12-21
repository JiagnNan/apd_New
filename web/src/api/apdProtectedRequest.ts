// 受保护业务请求封装：请求前确保访问令牌有效，遇到 401 时单飞续期后重放一次。
// 仅用于需要 Authorization 的业务接口，认证接口仍由 apdAuth.ts 处理。
import type { AxiosError, InternalAxiosRequestConfig } from "axios";
import axios from "axios";
import type { ApdResponse } from "@/api/apdAuth";
import { APD_NETWORK_ERROR_CODE } from "@/api/apdAuth";
import {
  ensureFreshAccessToken,
  isApdSessionExpiredError,
} from "@/services/apdSessionRefresh";
import { useApdSessionStore } from "@/stores/apdSession";

// 受保护请求的业务失败，同时保留业务码与原始 HTTP 状态码。
export class ApdProtectedRequestError extends Error {
  readonly code: number;
  readonly httpStatus: number;

  // 将业务码、提示和 HTTP 状态码保存在同一个请求错误中。
  constructor(code: number, message = "", httpStatus = 0) {
    super(message);
    this.name = "ApdProtectedRequestError";
    this.code = code;
    this.httpStatus = httpStatus;
  }
}

// 携带续期上下文的请求配置，用于识别重放与本次实际使用的访问令牌。
interface ApdProtectedConfig extends InternalAxiosRequestConfig {
  // 是否已经重放过一次，避免 401 进入无限重试。
  apdRetried?: boolean;
  // 本次请求实际发送的访问令牌，用于判断期间是否已有其他请求完成刷新。
  apdAccessToken?: string;
}

// 受保护接口超时时间，单位为毫秒。
const APD_PROTECTED_TIMEOUT = 15000;

// 受保护接口专用 Axios 实例，请求由 Vite 代理转发到本机网关。
export const apdProtectedRequest = axios.create({
  baseURL: "/api",
  timeout: APD_PROTECTED_TIMEOUT,
  headers: {
    "Content-Type": "application/json",
  },
});

apdProtectedRequest.interceptors.request.use(async (config) => {
  // 会话到期直接抛错转登录；访问令牌过期时在这里等待刷新完成。
  const accessToken = await ensureFreshAccessToken();

  config.headers["Authorization"] = `Bearer ${accessToken}`;
  config.headers["X-Platform"] = "web";
  config.headers["X-App-Version"] = "0.1.0";

  (config as ApdProtectedConfig).apdAccessToken = accessToken;

  return config;
});

// 将受保护请求异常归一化为携带业务码与 HTTP 状态的错误。
function normalizeProtectedError(error: unknown): Error {
  if (isApdSessionExpiredError(error)) {
    return error;
  }

  if (error instanceof ApdProtectedRequestError) {
    return error;
  }

  const axiosError = error as AxiosError<ApdResponse<unknown>>;
  const payload = axiosError?.response?.data;
  const httpStatus = axiosError?.response?.status ?? 0;

  if (payload && typeof payload === "object" && typeof payload.code === "number") {
    return new ApdProtectedRequestError(payload.code, payload.msg || "", httpStatus);
  }

  if (httpStatus) {
    return new ApdProtectedRequestError(
      APD_NETWORK_ERROR_CODE,
      `请求失败，HTTP ${httpStatus}`,
      httpStatus,
    );
  }

  return new ApdProtectedRequestError(APD_NETWORK_ERROR_CODE, "网络连接异常", 0);
}

apdProtectedRequest.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const config = error.config as ApdProtectedConfig | undefined;
    const httpStatus = error.response?.status ?? 0;

    // 只处理 401 且尚未重放过的请求，其他状态交给调用方判断。
    if (httpStatus !== 401 || !config || config.apdRetried) {
      throw normalizeProtectedError(error);
    }

    config.apdRetried = true;

    const store = useApdSessionStore();

    // 期间已有其他请求完成刷新，当前令牌与本次发出时不同，直接重放。
    if (store.accessToken && store.accessToken !== config.apdAccessToken) {
      return apdProtectedRequest.request(config);
    }

    // 触发一次强制续期。并发 401 会共享同一个刷新任务，只发出一次刷新请求。
    await ensureFreshAccessToken(true);

    return apdProtectedRequest.request(config);
  },
);

// 发送受保护 POST 请求，并按网关统一响应结构解包 data。
// payload 省略时不发送请求体，用于 IM 这类无参数接口。
export async function postApdProtected<T>(
  path: string,
  payload?: Record<string, unknown>,
): Promise<T> {
  try {
    const response = await apdProtectedRequest.post<ApdResponse<T>>(
      path,
      payload,
    );
    const body = response.data;

    if (!body || body.code !== 200) {
      throw new ApdProtectedRequestError(
        body?.code ?? APD_NETWORK_ERROR_CODE,
        body?.msg || "",
        response.status,
      );
    }

    if (body.data === null || body.data === undefined) {
      throw new ApdProtectedRequestError(body.code, body.msg || "", response.status);
    }

    return body.data;
  } catch (error) {
    if (error instanceof ApdProtectedRequestError || isApdSessionExpiredError(error)) {
      throw error;
    }
    throw normalizeProtectedError(error);
  }
}
