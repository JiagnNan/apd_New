# APD 前后端联调

当前网关已注册 8 个 HTTP 接口。第一次联调可以用测试邮箱完成注册，保存会话，再刷新凭证。如果已有账号，从申请登录码开始。

| 功能模块 | 操作 | 请求 | 必要输入 | 成功后 |
| --- | --- | --- | --- | --- |
| 账号认证 | [发送验证码](auth-integration.md#1-发送验证码) | `POST /api/v1/auth/sendCode` | `number`、`codeType` | 开始重发倒计时，等待用户输入验证码 |
| 账号认证 | [注册并登录](auth-integration.md#2-注册并登录) | `POST /api/v1/auth/register` | `X-Platform`、`number`、注册验证码 `code` | 保存登录会话 |
| 账号认证 | [验证码登录](auth-integration.md#3-验证码登录) | `POST /api/v1/auth/login` | `X-Platform`、`number`、登录验证码 `code` | 替换同平台的旧会话 |
| 账号认证 | [校验验证码](auth-integration.md#校验验证码并签发凭证) | `POST /api/v1/auth/verifyToken` | Bearer、`number`、`code`、整数 `codeType` | 获得 5 分钟有效的验证凭证 |
| 账号认证 | [绑定或换绑联系方式](bind-contact-integration.md) | `POST /api/v1/auth/bindContact` | Bearer、新 `number`、新 `code`、`verifyToken` | 成功后刷新用户信息 |
| 密码管理 | [查询密码状态](auth-integration.md#查询密码状态) | `POST /api/v1/auth/hasPassword` | Bearer，无业务参数 | 读取 `data.hasPassword` |
| 会话管理 | [刷新两个 Token](session-integration.md) | `POST /api/v1/auth/refreshToken` | 请求体中的 `refreshToken` | 同时更新五个会话字段，原截止时间不变 |
| 会话管理 | [退出登录](session-integration.md#退出登录) | `POST /api/v1/auth/logout` | Bearer、布尔值 `isAll` | 撤销当前平台或全部平台会话 |
| 腾讯 IM | [获取或刷新 UserSig](im-integration.md) | `POST /api/v1/im/userSig/refresh` | `Authorization: Bearer <accessToken>` | 把 IM 用户标识和签名交给 IM SDK |

## 准备环境

1. 使用已配置 MySQL、Redis 和 etcd 的 Auth RPC 服务。当前 [RPC 配置](../server/rpc/auth/etc/auth.yaml) 监听 8080 端口，[HTTP 网关](../api-gateway/etc/main-api.yaml) 直连该端口。客户端只访问网关，本机地址为 `http://127.0.0.1:8888`。
2. 准备一个可收信的测试邮箱。注册用 `"codeType":"2"`，登录用 `"codeType":"1"`。两个场景分别发码。注册、登录的 `X-Platform` 请求头只接受 `web`、`android`、`ios`。
3. 按需启用腾讯 IM。仓库中的 IM 配置默认被注释，未启用时用有效的访问令牌调用 IM 接口会收到 HTTP 503。其余接口可独立于 IM 联调。

## 用 Apifox 联调

导入 [OpenAPI 3.0](generated/openapi.json)，选择本地环境。也可以直接复制各模块的 cURL 示例。[接口字段表](generated/api.md) 和 [公共错误码表](generated/errors.md) 可用于查字段。所有示例均为占位值，真实凭证只保存在当前测试环境的本地变量中。

| 接口 | 发送前 | 收到成功响应后 |
| --- | --- | --- |
| 发码 | 替换测试账号和 `codeType` | 查看邮箱，保留验证码开头的零 |
| 注册、登录 | 使用对应场景的验证码 | [保存会话脚本](../tools/apidoc/save-token.js) 可写入全部五个环境变量 |
| 校验验证码 | Bearer Token 填 `{{accessToken}}`，发码时用字符串 `"5"`，校验时用整数 `5` | 单独保存 `data.verifyToken`，保留原登录凭证 |
| 查询密码状态 | Bearer Token 填 `{{accessToken}}`，Body 可用 `{}` | 仅接受布尔值，`null` 表示未拿到状态 |
| 退出登录 | Bearer Token 填 `{{accessToken}}`，先用 `{"isAll":false}` | 清理当前环境的会话变量。测试全部退出时，另用其他平台的旧令牌验证失效 |
| 刷新会话 | JSON 填 `{"refreshToken":"{{refreshToken}}"}`，无需 Bearer | 使用同一保存脚本，确认两个令牌及 `jti` 已变化 |
| IM | 选择 Bearer Token，值填 `{{accessToken}}`，不提交请求体 | 核对 `imUserId` 和 `imUserSigExpireAt`，保留原有 APD 会话 |

接口字段表中的“公开”表示无需发送 Bearer 请求头。刷新会话依然需要有效的刷新凭证。生成器提供通用 JSON 错误示例，**IM 的 401 和 503 实际返回纯文本**，详见 [IM 错误处理](im-integration.md#失败响应)。

## 一轮联调怎么验收

| 顺序 | 操作 | 预期结果 |
| --- | --- | --- |
| 1 | 申请注册码，提交注册 | HTTP 200 且业务码为数字 `200`，直接获得完整会话 |
| 2 | 用同一邮箱申请登录码，在相同平台登录 | 获得新会话，注册时的刷新凭证失效 |
| 3 | 记下当前会话截止时间，刷新一次 | 两个 Token 和 `jti` 更新，`refreshTokenExpireAt` 保持原值 |
| 4 | 用步骤 3 的旧刷新凭证再提交一次 | 未过期时返回 HTTP 401、业务码 `100011`。保留步骤 3 的新会话 |
| 5 | IM 已启用时，分别用刷新前后的访问令牌请求签名 | 旧令牌返回 401，新令牌返回 200 和 IM 登录参数 |

## 项目入口

- Web 端 [认证请求](../web/src/api/apdAuth.ts) 已将 `baseURL` 设为 `/api`。复用该实例时路径从 `/v1/` 开始，避免重复拼接 `/api`。当前该文件封装了发码、注册和登录。
- 维护接口时，核对 [接口定义](../api-gateway/docs/main/auth.api) 与 [网关路由](../api-gateway/internal/handler/routes.go)。按 [文档工具说明](../tools/apidoc/README.md) 重新生成 `generated/` 下的文件。本文和模块指南独立维护。
