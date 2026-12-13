# 腾讯 IM · 获取或刷新 UserSig

[联调首页](README.md) · [账号认证](auth-integration.md) · [刷新会话](session-integration.md)

完成 APD 注册或登录后，用当前 `accessToken` 获取腾讯 IM 登录参数。首次获取和后续刷新使用同一接口。调用成功只更新 IM 凭证，APD 的两个 Token 和会话截止时间保持不变。

## 联调前提

- 仓库的 [Auth RPC 配置](../server/rpc/auth/etc/auth.yaml) 默认注释了 `IM` 段。以该配置启动时，携带有效访问令牌访问本接口将得到 503。缺失或格式错误的请求头会先得到 401。
- 验证成功路径时，测试环境需启用 `IM.Enabled`，配置 `SDKAppID`、`AdminUser` 和应用所属的 `Region`，并在 Auth RPC 进程环境中提供 `APD_IM_SECRET_KEY`。密钥仅供服务端使用。
- 注册、登录成功后服务端会异步同步 IM 账号。若本接口返回成功但新账号暂时无法登录 IM，先核对 SDK 应用、用户 ID 和服务端账号同步结果。

## 请求

`POST /api/v1/im/userSig/refresh`，无需请求体和 `X-Platform`。只发送一个 `Authorization` 请求头。Apifox 使用 Bearer Token 模式时，值只填 `{{accessToken}}`，避免重复添加前缀或请求头。

~~~bash
curl -i -X POST 'http://127.0.0.1:8888/api/v1/im/userSig/refresh' \
  -H 'Authorization: Bearer example_access_token'
~~~

## 成功响应

HTTP 200，`Content-Type` 为 `application/json`。本接口设置 `Cache-Control: no-store`。

~~~json
{
  "code": 200,
  "msg": "SUCCESS",
  "data": {
    "imEnabled": true,
    "imSdkAppId": 100001,
    "imUserId": "10001",
    "imUserSig": "example_signature",
    "imUserSigExpireAt": 1800000000
  }
}
~~~

| `data` 字段 | 类型 | 使用方式 |
| --- | --- | --- |
| `imEnabled` | boolean | 成功时为 `true`。服务未启用时走 503 分支 |
| `imSdkAppId` | number | 选择对应的 IM 应用，用于初始化 SDK |
| `imUserId` | string | 当前 APD 用户 ID 的十进制字符串，原样交给 SDK，避免转为数字 |
| `imUserSig` | string | 当前用户的 IM 登录签名，仅传给 IM SDK |
| `imUserSigExpireAt` | number | 签名到期时间，Unix 秒。[签发服务](../server/service/im/im.go) 当前有效期为 3,600 秒 |

## 失败响应

**先判断 HTTP 状态，再决定是否按 JSON 解析。** [网关处理器](../api-gateway/internal/handler/auth/refreshimusersighandler.go) 对以下两类失败直接返回 `text/plain`。响应体末尾可能带换行，不要依赖文案做分支判断。

| HTTP | 响应正文 | 原因与处理 |
| --- | --- | --- |
| 401 | `valid access token required` | 缺少、重复或误填 Bearer 头，访问令牌无效、会话失效或账号异常。响应头含 `WWW-Authenticate: Bearer` |
| 503 | `IM is unavailable` | IM 未启用、配置不完整、RPC 或会话检查服务不可用、签发失败。保留 APD 登录态，提示 IM 暂不可用 |

Web 端当前的 [认证请求封装](../web/src/api/apdAuth.ts) 按 JSON 业务码处理异常。接入 IM 时请保留原始 HTTP 状态，避免把 401 和 503 都显示成网络异常。

### 401 后的处理

1. 检查请求使用的 `accessToken` 是否已被其他请求更新。若已更新且用户和会话未切换，使用最新值重试一次。
2. 若仍为原访问令牌且已经到期，按 [会话刷新流程](session-integration.md) 取得新令牌，再请求 UserSig。刷新失败时按刷新接口的业务码处理。
3. 重试后仍返回 401 时停止自动请求，核对请求头、同平台登录记录和账号状态。503 无需触发 Token 刷新。

## 联调验收

| 条件 | 操作 | 预期结果 |
| --- | --- | --- |
| 任意配置 | 省略 `Authorization` 或发送两个同名头 | 401，正文为纯文本 |
| 未启用 IM | 携带有效的 APD 访问令牌 | 503，客户端仍可使用 APD |
| 已启用 IM，账号和会话正常 | 用最新访问令牌获取签名 | 200，五个字段齐全，`imUserId` 为字符串 |
| 已启用 IM，刚完成 APD 会话刷新 | 先用旧访问令牌，再用新访问令牌 | 旧值返回 401，新值可获得签名 |
| 已启用 IM，仅刷新 UserSig | 比较调用前后的 APD 会话 | 两个 APD Token 及其到期时间均不变 |
