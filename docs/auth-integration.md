# 账号认证 · 验证码、注册与登录

[联调首页](README.md) · [刷新会话](session-integration.md) · [腾讯 IM](im-integration.md)

首次联调建议用一个能收信、尚未注册的测试邮箱，先注册，再用同一账号验证登录。以下示例使用 Web 平台。

| 页面操作 | 第一步 · 发送验证码 | 第二步 · 提交验证码 | 成功后 |
| --- | --- | --- | --- |
| 新用户注册 | `POST /api/v1/auth/sendCode`，传 `"codeType":"2"` | `POST /api/v1/auth/register` | 已登录，保存会话并进入应用 |
| 已有账号登录 | `POST /api/v1/auth/sendCode`，传 `"codeType":"1"` | `POST /api/v1/auth/login` | 保存会话并进入应用 |

**注册成功就有登录态，无需再调登录接口。** 从注册切到登录或更换账号时，清空验证码，按新的账号和场景重新申请。

## 请求约定

本机网关为 `http://127.0.0.1:8888`。真机或其他电脑联调时，换成设备可访问的网关地址。Web 开发环境若遇到跨域预检失败，可把 `/api` 代理到网关并保留完整路径。发码、注册、登录均无需 `Authorization`。

| 请求头 | 要求 | 示例 |
| --- | --- | --- |
| `Content-Type` | 均使用 JSON | `application/json` |
| `X-Platform` | 注册、登录必填，发码可选。只接受小写 | `web`、`android`、`ios` |
| `X-App-Version`、`X-Device-Model`、`X-System-Version` | 可选，按实际设备填写 | `1.2.3`、`Pixel 8`、`Android 15` |
| `X-Lang-Code`、`X-System-Lang-Code`、`X-Lang-Pack` | 可选，分别表示应用语言、系统语言和语言包 | `zh-CN` |

请求体中的字段均为**必填字符串**。以下 cURL 示例可单独导入 Apifox。请替换示例邮箱与验证码，示例值无法直接收信或通过验证。

| 字段 | 用在哪个请求 | 填写规则 |
| --- | --- | --- |
| `number` | 发码、注册、登录 | 邮箱或带国际区号的手机号，如 `84912113260`。客户端先去掉首尾空白，两次请求使用同一账号。手机号建议直接传区号和号码组成的数字串 |
| `codeType` | 发码 | 字符串，`"1"` 登录、`"2"` 注册、`"3"` 换绑手机、`"4"` 换绑邮箱、`"5"` 设置密码、`"6"` 修改密码、`"7"` 忘记密码。场景枚举不代表对应业务均已上线 |
| `code` | 注册、登录 | 5 位数字字符串，如 `"01234"`。输入框保留前导零，避免转成数字 |

## 1. 发送验证码

以下示例申请注册验证码。申请登录验证码时把 `"2"` 改为 `"1"`。

~~~bash
curl 'http://127.0.0.1:8888/api/v1/auth/sendCode' \
  -H 'Content-Type: application/json' \
  -H 'X-Platform: web' \
  --data '{"number":"qa-auth@example.com","codeType":"2"}'
~~~

成功响应示例（HTTP 200）

~~~json
{
  "code": 200,
  "msg": "SUCCESS",
  "data": {
    "phoneCode": "01234",
    "sentType": "4",
    "codeType": "2",
    "nextType": "",
    "timeOut": 60,
    "expiresAt": 0
  }
}
~~~

| `data` 字段 | 类型 | 前端处理 |
| --- | --- | --- |
| `phoneCode` | string | 当前响应会返回明文验证码。仅供受控联调时人工核对，正式页面由用户输入，避免自动回填、埋点和日志记录 |
| `sentType` | string | 当前为 `"4"`，邮箱和手机共用。按用户填写的账号类型显示提示。`"5"` 为预留的应用内渠道 |
| `codeType` | string | 回传本次场景。收到响应时核对账号与场景是否仍对应当前页面 |
| `nextType` | string | 当前为 `""`，暂不展示渠道切换 |
| `timeOut` | number | 重发按钮的倒计时秒数，当前为 `60`。仅在申请成功后启动 |
| `expiresAt` | number | 预留的 Unix 秒时间戳，当前为 `0`。跳过过期时间展示，避免显示 1970 年或立即判过期 |

**投递与重发**  
邮箱走异步投递，成功表示请求已受理，仍需检查收件箱。手机短信通道尚未接入，手机号流程可用测试响应中的 `phoneCode` 手动联调。发码成功也无法判断账号是否已注册。

新码当前有效期为 60 秒。同一账号、同一场景的旧码未使用且剩余有效期超过 30 秒时，再次申请会返回旧码，跳过投递并沿用原到期时间。即使响应中的 `timeOut` 又是 `60`，也只用于重发按钮。校验以服务端结果为准。

## 2. 注册并登录

使用未注册账号和刚收到的**注册码**。请求中只传 `number`、`code`，平台放在请求头中。

~~~bash
curl 'http://127.0.0.1:8888/api/v1/auth/register' \
  -H 'Content-Type: application/json' \
  -H 'X-Platform: web' \
  --data '{"number":"qa-auth@example.com","code":"01234"}'
~~~

成功后直接使用下方的会话响应。遇到 `100060` 时，提示账号已注册，用户切到登录页后重新申请登录码。

## 3. 验证码登录

已有账号先申请**登录码**。刚完成注册的账号也可以用这组请求单独验证登录流程。

~~~bash
curl 'http://127.0.0.1:8888/api/v1/auth/sendCode' \
  -H 'Content-Type: application/json' \
  -H 'X-Platform: web' \
  --data '{"number":"qa-auth@example.com","codeType":"1"}'
~~~

把本次收到的登录码填入 `code`，保留全部 5 位。

~~~bash
curl 'http://127.0.0.1:8888/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -H 'X-Platform: web' \
  --data '{"number":"qa-auth@example.com","code":"05321"}'
~~~

## 4. 会话响应

注册、登录和刷新会话共用以下响应。HTTP 成功且响应体中的 `code === 200` 时，检查五个字段是否齐全，再一次性更新当前会话。响应体的 `code` 是数字业务码，注册和登录请求体的 `code` 是验证码字符串。

~~~json
{
  "code": 200,
  "msg": "SUCCESS",
  "data": {
    "accessToken": "example_access_token",
    "refreshToken": "example_refresh_token",
    "accessTokenExpireAt": 1800000000,
    "refreshTokenExpireAt": 1800003600,
    "jti": "example_jti"
  }
}
~~~

| `data` 字段 | 类型 | 用途 |
| --- | --- | --- |
| `accessToken` | string | 调用受保护接口时发送 `Authorization: Bearer <accessToken>` |
| `refreshToken` | string | 仅用于刷新会话。刷新成功后，旧值立即失效 |
| `accessTokenExpireAt` | number | 访问令牌过期时间，Unix 秒 |
| `refreshTokenExpireAt` | number | 刷新令牌过期时间，Unix 秒 |
| `jti` | string | 本次签发的访问令牌标识。用户 ID 和个人资料需从其他接口获取 |

JavaScript 判断访问令牌是否过期可用 `Date.now() >= data.accessTokenExpireAt * 1000`。同一账号在同一平台再次登录会更新该平台的会话，客户端应使用最新返回的凭证。

## 5. 刷新会话

访问令牌过期后，若 `refreshToken` 仍有效，可调用 `POST /api/v1/auth/refreshToken` 换取两个新令牌。服务端保留原会话截止时间。完整请求、到期示例和并发处理见 [会话管理联调](session-integration.md)。

## 校验验证码并签发凭证

`POST /api/v1/auth/verifyToken` 需要登录。以首次设置密码为例，先向已绑定的测试邮箱调用 `sendCode`，传 `{"number":"qa-auth@example.com","codeType":"5"}`。收到验证码后，使用同一个账号和对应的**整数**用途校验。

~~~bash
curl -X POST http://127.0.0.1:8888/api/v1/auth/verifyToken \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  --data '{"number":"qa-auth@example.com","code":"01234","codeType":5}'
~~~

成功后读取 `data.verifyToken` 和 `data.expiresAt`（Unix 秒）。验证码已消费，签发的凭证在 5 分钟内供同一用户的同一用途使用。该步骤不改变密码或绑定关系，也不会刷新登录会话。

| 用途 | 校验时的 codeType | 验证对象 |
| --- | --- | --- |
| 换绑手机号、换绑邮箱 | 3、4 | 分别填写当前已绑定的旧手机号、旧邮箱 |
| 首次绑定手机号、首次绑定邮箱 | 8、9 | 分别验证已绑定的邮箱、手机号。新联系方式使用 10、11 发码，详见[绑定联调](bind-contact-integration.md) |
| 首次设置、修改密码 | 5、6 | 当前已绑定的手机号或邮箱 |

不支持的用途返回 `100083`，联系方式类型错误返回 `100084`，与当前绑定不符返回 `100085`，验证码归属不符返回 `100086`。忘记密码的用途 7 不走此接口。

## 查询密码状态

`POST /api/v1/auth/hasPassword` 根据访问令牌查询当前用户。请求体可留空或传 `{}`，额外传入的 `userId` 不会改变查询对象。

登录后在 Apifox 的 Bearer Token 中填写 `{{accessToken}}`。无需提交密码或验证凭证。

~~~bash
curl -X POST http://127.0.0.1:8888/api/v1/auth/hasPassword \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  --data '{}'
~~~

预期成功响应示例为 `{"code":200,"msg":"SUCCESS","data":{"hasPassword":false}}`。

| 测试条件 | 预期结果 |
| --- | --- |
| 当前用户有记录且 `deleted=0` | `data.hasPassword` 为 `true` |
| 当前用户没有记录或 `deleted=1` | `data.hasPassword` 为 `false` |
| 未携带有效登录凭证 | HTTP 401 |
| 数据库查询异常 | HTTP 500，不应引导用户设置密码 |

前端仅在字段为布尔值时决定展示“设置密码”或“修改密码”。若 `data` 为 `null` 或字段缺失，应提示状态获取失败。

## 6. 错误处理与验收

HTTP 4xx、5xx 时也要读取 JSON 响应体。按数字 `code` 处理分支，`msg` 用于提示，业务失败时 `data` 为 `null`。使用 Axios 时，非 2xx 响应体通常在 `error.response?.data`。网络超时或没有响应体时，单独提示连接异常。

发码、注册和登录的请求解析错误目前可能返回 HTTP 500、业务码 `500001`。联调时先核对 JSON 格式、必填字段和字符串类型，尤其是 `codeType` 和 `code`。

例如，验证码校验失败时返回 HTTP 400。

~~~json
{
  "code": 100012,
  "msg": "验证码无效或已过期",
  "data": null
}
~~~

| HTTP | 业务码 | 触发场景 | 建议操作 |
| --- | --- | --- | --- |
| 400 | `100005` | 发码、登录时手机号格式错误 | 检查国际区号和号码长度 |
| 400 | `100080` | 发送次数受限 | 停止自动重试，提示稍后再试 |
| 400 | `100081` | 短信发送受限或发送处理失败 | 手机号场景提示改用邮箱，已使用邮箱则提示稍后重试 |
| 400 | `100082` | 验证码生成失败 | 稍后重新申请 |
| 400 | `100012` | 验证码错误、过期、已用或场景不匹配 | 保留账号，清空验证码，允许重新输入或重新申请 |
| 400 | `100060` | 使用有效注册码注册已存在的账号 | 引导登录，重新申请登录码 |
| 404 | `100030` | 使用有效登录码登录未注册账号 | 引导注册，重新申请注册码 |
| 400 | `100021` | 登录时账号状态异常 | 显示服务端提示，停止重复提交 |
| 400 | `900001` | 注册或登录的平台缺失、取值错误，注册手机号格式错误，或登录账号为空 | 检查 `X-Platform` 和 `number` |
| 400 | `900005` | 发码场景无效或发码请求处理失败 | 先核对 `codeType`，参数正确时联系后端排查 |
| 429 | `900003` | 注册暂时受限 | 稍后重新申请验证码再提交 |
| 400 | `100040` | 保存登录记录失败 | 重新申请登录码，账号可能已经创建 |
| 500 | `500001` | 请求解析或服务内部错误 | 检查参数并避免自动重复提交。注册后若账号已创建，可转登录 |

**联调验收**  
提交过程中禁用重复点击。验证码只能成功消费一次，后续创建会话等步骤失败时也可能已被消费。

| 测试 | 预期 |
| --- | --- |
| 新邮箱申请 `"2"` → 注册 | 返回五个会话字段，直接进入已登录状态 |
| 同一邮箱申请 `"1"` → 登录 | 返回新会话，替换旧凭证 |
| 有效登录码提交到注册接口，且没有匹配的注册码 | 返回 `100012`，提示申请注册码 |
| 登录成功后立即重放同一登录请求 | 返回 `100012`，已有会话保留 |
| 新账号仅申请注册码，拿它提交登录 | 返回 `100012`，提示重新申请登录码 |
| 注册时省略 `X-Platform` | 返回 `900001`，检查请求头 |
| 输入以 `0` 开头的验证码 | 请求体中仍为完整的五位字符串 |
