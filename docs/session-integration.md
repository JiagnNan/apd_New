# 会话管理 · 刷新凭证与退出登录

[联调首页](README.md) · [账号认证](auth-integration.md) · [腾讯 IM](im-integration.md)

**同一次登录的截止时间固定。** 访问令牌过期后，只要刷新令牌仍有效，就可以换取两个新令牌。到达会话截止时间后需要重新登录。

## 请求

`POST /api/v1/auth/refreshToken`，请求头使用 `Content-Type: application/json`。无需发送 `Authorization` 和 `X-Platform`。服务端从刷新令牌读取用户、平台和会话 ID。

| JSON 字段 | 类型 | 必填 | 取值 |
| --- | --- | --- | --- |
| `refreshToken` | string | 是 | 注册、登录或上次刷新返回的最新 `data.refreshToken`，只传原始字符串，不加 `Bearer ` 前缀 |

~~~bash
curl 'http://127.0.0.1:8888/api/v1/auth/refreshToken' \
  -H 'Content-Type: application/json' \
  --data '{"refreshToken":"example_refresh_token"}'
~~~

## 成功响应

HTTP 200，响应头包含 `Cache-Control: no-store`。示例对应登录后 30 分钟首次刷新，原会话见 [登录响应](auth-integration.md#4-会话响应)。

~~~json
{
  "code": 200,
  "msg": "SUCCESS",
  "data": {
    "accessToken": "example_new_access_token",
    "refreshToken": "example_new_refresh_token",
    "accessTokenExpireAt": 1800001800,
    "refreshTokenExpireAt": 1800003600,
    "jti": "example_new_jti"
  }
}
~~~

| `data` 字段 | 类型 | 客户端处理 |
| --- | --- | --- |
| `accessToken` | string | 后续受保护请求使用新值 |
| `refreshToken` | string | 下一次刷新只使用新值，旧值立即失效 |
| `accessTokenExpireAt` | number | 新访问令牌的到期时间，Unix 秒，最晚到会话截止时间 |
| `refreshTokenExpireAt` | number | 原会话截止时间，Unix 秒，与本次刷新前一致 |
| `jti` | string | 新访问令牌的唯一标识，每次刷新都会更新 |

### 到期示例

[当前配置](../server/rpc/auth/etc/auth.yaml) 中访问令牌有效 3,600 秒，初始会话有效 7,200 秒。每次刷新取「当前时间加 3,600 秒」和「原会话截止时间」中的较早值。客户端以响应中的时间戳为准。

| 同一会话的操作 | 访问令牌到期 | 刷新令牌到期 |
| --- | --- | --- |
| 10:00 登录 | 11:00 | 12:00 |
| 10:30 刷新 | 11:30 | 12:00 |
| 11:40 刷新，上一枚访问令牌已过期 | 12:00 | 12:00 |
| 12:00 再刷新 | 刷新失败 | 需要重新登录 |

## 失败响应

以下为尚未到期的旧刷新令牌被再次使用时的响应，HTTP 401。

~~~json
{
  "code": 100011,
  "msg": "登录会话已失效，请重新登录",
  "data": null
}
~~~

| HTTP | 业务码 | 常见原因 | 处理 |
| --- | --- | --- | --- |
| 400 | `900001` | 请求体无法解析，或 `refreshToken` 缺失、为空 | 检查请求体和本地会话 |
| 401 | `100008` | 令牌过期、签名无效、格式有误或误传访问令牌 | 若仍是当前会话，停止刷新并重新登录 |
| 401 | `100011` | 凭证已用、同平台重新登录、会话已删除或账号不存在、已注销、已封禁 | 仅当本地仍保存本次请求使用的刷新令牌时，清理登录态并引导重新登录 |
| 500 | `500001` | 服务异常，例如账号查询或 Redis 操作失败 | 保留已有凭证，提示暂时无法刷新，避免连续重试 |

## 客户端处理顺序

1. 请求前按 Unix 秒比较到期时间。会话到期就转登录。访问令牌过期且会话仍有效时，先刷新再发业务请求。
2. 同一会话同时只发一次刷新请求。其他请求等待同一个结果，刷新接口自身不进入自动刷新逻辑。
3. 发起刷新时记住当时的 `refreshToken`。收到成功或失败响应后，先比较当前保存的值。如果用户已退出、切换账号或有一次刷新已经成功，忽略迟到的结果。
4. 成功时一次性替换五个字段。现有 [Web 会话仓库](../web/src/stores/apdSession.ts) 的 `setSession(data, account)` 可保留原账号显示。仅对允许安全重试的业务请求重试一次。
5. 如果服务端已更新会话但响应丢失，客户端无法用同一旧凭证取回新令牌。确认没有更新的本地会话且旧凭证返回 401 后，引导重新登录。

## 联调验收

| 操作 | 预期结果 |
| --- | --- |
| 同一个刷新令牌同时发起两次请求 | 正常服务下仅一次成功，另一次为 `100011`。成功返回的新凭证仍可用 |
| 使用新刷新令牌继续刷新 | 返回新的一对令牌，截止时间始终与首次登录一致 |
| 用访问令牌填入 `refreshToken` | 返回 `100008`，已有会话保持不变 |
| 同一账号同一平台重新登录，再提交原会话未到期的刷新令牌 | 返回 `100011`，新登录会话继续可用 |
| 同一账号分别在 Web 和 Android 登录，只刷新 Web 会话 | 两个平台各自使用自己的刷新令牌，互不覆盖 |

后端排查时可在测试环境检查 `auth:session:<用户ID>:<平台>`。刷新成功后 `sid`、`refreshExpireAt` 和设备信息保持不变，`accessHash`、`refreshHash` 同时更新，键的剩余有效期继续递减。当前 [Redis 更新逻辑](../server/dao/auth/session.go) 使用 `SET ... KEEPTTL`。

旧访问令牌会被检查 Redis 会话哈希的接口拒绝，例如启用后的 [IM 签名接口](im-integration.md)。只检查 JWT 签名和过期时间的接口仍可能接受尚未到期的旧访问令牌。

## 退出登录

`POST /api/v1/auth/logout` 需要当前会话的访问令牌。请求体必填布尔值 `isAll`，当前平台由令牌确定。

~~~bash
curl -X POST http://127.0.0.1:8888/api/v1/auth/logout \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  --data '{"isAll":false}'
~~~

成功响应为 `{"code":200,"msg":"SUCCESS","data":{}}`。清除对应会话的本地登录凭证，防止之前发起的刷新请求重新写回旧会话。

| 验收步骤 | 预期结果 |
| --- | --- |
| 同一账号在 Web 和 Android 登录，Web 提交 `false` | Web 旧访问令牌和刷新令牌均失效，Android 可继续刷新 |
| 使用 Android 最新访问令牌提交 `true` | 同一账号 Web、Android、iOS 已有会话全部失效，其他账号不受影响 |
| 使用已退出会话的访问令牌再次请求 | HTTP 401 |
| 有效会话下缺少 `isAll` 或传入字符串 `"false"` | HTTP 400，业务码 `900001`，保留原会话 |
