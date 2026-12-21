// APD 网关认证接口封装，负责发送验证码、注册、验证码登录，并统一解析业务错误码。
import type { AxiosError } from "axios";
import axios from "axios";

// APD 网关统一响应结构，业务成功时 code 为 200。
export interface ApdResponse<T> {
  code: number;
  msg: string;
  data: T | null;
}

// 验证码场景：1 登录、2 注册、3 换绑手机、4 换绑邮箱、5 设置密码、6 修改密码、7 忘记密码。
export type ApdCodeType = "1" | "2" | "3" | "4" | "5" | "6" | "7";

// 发送验证码请求参数。
export interface ApdSendCodePayload {
  number: string;
  codeType: ApdCodeType;
}

// 发送验证码成功后的响应数据。
export interface ApdSendCodeResult {
  // 当前响应返回的明文验证码，仅用于受控联调，页面不展示也不回填。
  phoneCode: string;
  // 发送渠道，当前 4 表示邮箱与手机共用。
  sentType: string;
  // 本次发码的场景值，用于核对页面场景是否已变化。
  codeType: string;
  // 渠道切换类型，当前为空字符串。
  nextType: string;
  // 重发按钮倒计时秒数，仅在申请成功后启动。
  timeOut: number;
  // 预留的过期时间戳，当前为 0。
  expiresAt: number;
}

// 注册与登录共用的会话数据。
export interface ApdAuthSession {
  accessToken: string;
  refreshToken: string;
  accessTokenExpireAt: number;
  refreshTokenExpireAt: number;
  jti: string;
}

// 提交验证码的请求参数。
export interface ApdVerifyCodePayload {
  number: string;
  code: string;
}

// 认证接口业务错误，携带后端业务码，便于页面按错误码分支处理。
export class ApdAuthError extends Error {
  // 后端返回的业务码，网络异常时为 0。
  readonly code: number;
  // 原始 HTTP 状态码，无响应时为 0；部分网关异常只体现在状态码上。
  readonly httpStatus: number;

  // 保存认证失败的业务码和提示，未收到 HTTP 响应时状态码默认为 0。
  constructor(code: number, message = "", httpStatus = 0) {
    super(message);
    this.name = "ApdAuthError";
    this.code = code;
    this.httpStatus = httpStatus;
  }
}

// 网络异常或响应体缺失时使用的业务码。
export const APD_NETWORK_ERROR_CODE = 0;

// 刷新令牌无效：已过期、签名无效、格式有误或误传了访问令牌，需要重新登录。
export const APD_CODE_REFRESH_TOKEN_INVALID = 100008;

// 会话已失效：凭证已使用、同平台重新登录、会话被删除或账号不可用，需要重新登录。
export const APD_CODE_SESSION_INVALID = 100011;

// 服务端异常，保留本地凭证避免连续重试。
export const APD_CODE_SERVER_ERROR = 500001;

// 验证码校验接口的业务码：用途不支持、联系方式类型错误、与当前绑定不符、验证码归属不符。
export const APD_CODE_VERIFY_PURPOSE_UNSUPPORTED = 100083;
export const APD_CODE_CONTACT_TYPE_INVALID = 100084;
export const APD_CODE_CONTACT_MISMATCH = 100085;
export const APD_CODE_CODE_OWNER_MISMATCH = 100086;

// 认证请求超时时间，单位为毫秒。
const APD_AUTH_TIMEOUT = 15000;

// 认证接口专用 Axios 实例，请求由 Vite 代理转发到本机网关。
const apdAuthRequest = axios.create({
  baseURL: "/api",
  timeout: APD_AUTH_TIMEOUT,
  headers: {
    "Content-Type": "application/json",
  },
});

apdAuthRequest.interceptors.request.use((config) => {
  // 刷新会话接口由服务端从刷新令牌解析用户、平台和会话，不需要平台头。
  if (config.url?.includes("/auth/refreshToken")) {
    return config;
  }

  // APD 网关要求注册和登录必须携带小写 web 平台标识。
  config.headers["X-Platform"] = "web";
  // 可选的应用版本号，便于后端定位客户端版本。
  config.headers["X-App-Version"] = "0.1.0";

  return config;
});

// 将 Axios 异常转换为带业务码的 ApdAuthError。
function normalizeApdError(error: unknown): ApdAuthError {
  if (error instanceof ApdAuthError) {
    return error;
  }

  const axiosError = error as AxiosError<ApdResponse<unknown>>;
  const payload = axiosError?.response?.data;
  const httpStatus = axiosError?.response?.status ?? 0;

  if (payload && typeof payload.code === "number") {
    return new ApdAuthError(payload.code, payload.msg || "", httpStatus);
  }

  return new ApdAuthError(APD_NETWORK_ERROR_CODE, "", httpStatus);
}

// 发送认证 POST 请求，并按网关统一响应格式解包 data。
async function postApdAuth<T>(
  path: string,
  payload: Record<string, string>,
): Promise<T> {
  try {
    const response = await apdAuthRequest.post<ApdResponse<T>>(path, payload);
    const body = response.data;

    if (!body || body.code !== 200) {
      throw new ApdAuthError(
        body?.code ?? APD_NETWORK_ERROR_CODE,
        body?.msg || "",
      );
    }

    if (!body.data) {
      throw new ApdAuthError(body.code, body.msg || "");
    }

    return body.data;
  } catch (error) {
    throw normalizeApdError(error);
  }
}

// 申请登录或注册验证码。
export function sendApdCode(payload: ApdSendCodePayload) {
  return postApdAuth<ApdSendCodeResult>("/v1/auth/sendCode", {
    number: payload.number,
    codeType: payload.codeType,
  });
}

// 使用注册验证码注册账号，注册成功后直接返回登录会话。
export function registerWithApd(payload: ApdVerifyCodePayload) {
  return postApdAuth<ApdAuthSession>("/v1/auth/register", {
    number: payload.number,
    code: payload.code,
  });
}

// 使用登录验证码登录账号。
export function loginWithApd(payload: ApdVerifyCodePayload) {
  return postApdAuth<ApdAuthSession>("/v1/auth/login", {
    number: payload.number,
    code: payload.code,
  });
}

// 使用刷新令牌换取新的一对令牌，旧刷新令牌立即失效。
// 该调用不携带 Authorization 与 X-Platform，服务端从刷新令牌解析上下文。
export function refreshApdSession(refreshToken: string) {
  return postApdAuth<ApdAuthSession>("/v1/auth/refreshToken", {
    refreshToken,
  });
}

// 判断接口返回的数据是否为完整的会话结构。
export function isApdAuthSession(
  session: ApdAuthSession | null | undefined,
): session is ApdAuthSession {
  return Boolean(
    session?.accessToken &&
      session.refreshToken &&
      session.accessTokenExpireAt &&
      session.refreshTokenExpireAt &&
      session.jti,
  );
}
