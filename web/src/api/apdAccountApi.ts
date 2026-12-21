// APD 账号安全接口封装：查询密码状态、校验验证码、退出登录与获取腾讯 IM 凭证。
// 这些接口都需要访问令牌，统一复用 apdProtectedRequest 的续期与 401 重放能力。
import { postApdProtected } from "@/api/apdProtectedRequest";

// 查询密码状态的结果，hasPassword 仅在为布尔值时可信。
export interface ApdPasswordStatus {
  hasPassword: boolean;
}

// 校验验证码后签发的短期凭证，5 分钟内供同一用户的同一用途使用。
export interface ApdVerifyTokenResult {
  verifyToken: string;
  expiresAt: number;
}

// 校验验证码的请求参数，codeType 必须为整数。
export interface ApdVerifyCodePayload {
  number: string;
  code: string;
  codeType: number;
}

// 腾讯 IM 登录凭证，imUserId 为字符串，避免大整数精度丢失。
export interface ApdImUserSig {
  imEnabled: boolean;
  imSdkAppId: number;
  imUserId: string;
  imUserSig: string;
  imUserSigExpireAt: number;
}

// 查询当前登录用户是否设置了登录密码。
export function fetchApdPasswordStatus() {
  return postApdProtected<ApdPasswordStatus>("/v1/auth/hasPassword", {});
}

// 校验验证码并签发短期凭证，不改变密码或绑定关系。
export function verifyApdCode(payload: ApdVerifyCodePayload) {
  return postApdProtected<ApdVerifyTokenResult>("/v1/auth/verifyToken", {
    number: payload.number,
    code: payload.code,
    codeType: payload.codeType,
  });
}

// 退出登录：isAll 为 false 撤销当前平台会话，为 true 撤销全部平台会话。
export function logoutApd(isAll: boolean) {
  return postApdProtected<Record<string, never>>("/v1/auth/logout", { isAll });
}

// 获取或刷新腾讯 IM 的 UserSig，不影响 APD 的两个令牌与会话截止时间。
export function fetchApdImUserSig() {
  return postApdProtected<ApdImUserSig>("/v1/im/userSig/refresh");
}
