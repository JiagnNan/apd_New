# APD 密码管理开发清单

按 `apd.xmind` 的密码管理流程整理。已注册的接口以[联调首页](README.md)为准，其余路由为开发建议。

**当前进度**　[查询密码状态](auth-integration.md#查询密码状态)已通过链路测试。下一步处理发码接口中的明文验证码，再接入首次设置密码。

## 1. 开发顺序

| 进度 | 阶段 | 完成标志 |
| --- | --- | --- |
| [x] | 同步分支 | 当前分支已包含 VerifyToken 和 Logout |
| [x] | 密码表、Model 和 DAO | 已定义用户唯一索引及按旧哈希更新的方法 |
| [x] | 密码公共工具 | 能校验格式、生成哈希、比对密码 |
| [x] | 查询密码状态 | 登录用户能获取自己的 `hasPassword` |
| [ ] | 首次设置密码 | 一次性消费用途 5 的凭证并保存密码哈希 |
| [ ] | 手机号或邮箱密码登录 | 密码校验成功后建立会话，返回登录凭证 |
| [ ] | 修改密码 | 校验旧密码和用途 6 的凭证，更新密码并撤销全部会话 |
| [ ] | 忘记密码 | 未登录用户通过已绑定的联系方式验证身份，重置密码并撤销全部会话 |

## 2. 准备数据层和公共工具

### 2.1 设计密码表

| 字段 | 当前定义 | 用途 |
| --- | --- | --- |
| `id` | `BIGINT PRIMARY KEY AUTO_INCREMENT` | 自增主键 |
| `user_id` | `BIGINT NOT NULL` | 关联 `user_info.id`，唯一索引 `uk_user_id` 保证每名用户最多一条记录 |
| `password_hash` | `VARCHAR(255) NOT NULL` | 保存密码哈希，禁止保存明文 |
| `deleted` | `TINYINT UNSIGNED NOT NULL DEFAULT 0` | 0 为有效，1 为已删除 |
| `created_at` | `TIMESTAMP` | 首次设置时间 |
| `updated_at` | `TIMESTAMP` | 最近一次修改时间 |

[建表语句](../server/apd.sql) 对 `user_id` 有唯一约束。无记录时用 `INSERT`，已有有效记录时返回“已设置登录密码”。已删除记录仍占用唯一索引，重新设置时需要单独设计带 `deleted=1` 条件的恢复操作，当前 `UpdatePassword` 只更新有效记录。

### 2.2 按文件编写

- [x] 在 [Model](../server/model/auth/password.go) 定义 `UserPassword` 和 `TableName()`。密码哈希不参与 JSON 输出。
- [x] 在 [DAO](../server/dao/auth/password.go) 编写 `GetPasswordByUserId`、`CreatePassword`、`UpdatePassword`。按用户 ID 查询时会返回已删除记录，Service 需要检查状态。
- [x] 在 [dependencies.go](../server/service/auth/dependencies.go) 声明 Service 需要的存储方法，按现有方式注入依赖。
- [x] 在 [密码工具](../commonlib/utils/password/password.go) 封装 `ValidatePassword`、`HashPassword`、`ComparePassword`。
- [ ] 为格式边界、错误密码和异常哈希补充可重复执行的单元测试。

**当前密码规则**　7～16 位可见 ASCII 字符，必须包含字母和数字，允许特殊字符，拒绝空格。保留用户输入的原始密码，避免使用 `TrimSpace` 静默改变密码。

## 3. 接口规划

以下为建议路由，统一前缀为 `/api/v1/auth`。需要登录的接口使用 `AuthMiddleware`，请求头携带 `Authorization: Bearer <accessToken>`。用户 ID 从可信元数据中读取。

| 功能 | 方法与路径 | 需要登录 | 请求字段 | 成功结果 |
| --- | --- | --- | --- | --- |
| 查询密码状态 | `POST /hasPassword` | 是 | 无 | `hasPassword` |
| 首次设置 | `POST /setPassword` | 是 | `verifyToken`、`password`、`confirmPassword` | 空对象 |
| 密码登录 | `POST /passwordLogin` | 否 | `number`、`password`，请求头带 `X-Platform` | 复用 `TokenResp` |
| 修改密码 | `POST /changePassword` | 是 | `verifyToken`、`oldPassword`、`newPassword`、`confirmPassword` | 重新登录 |
| 找回密码身份验证 | `POST /verifyResetCode` | 否 | `number`、`code` | `verifyToken`、`expiresAt` |
| 重置密码 | `POST /resetPassword` | 否 | `number`、`verifyToken`、`newPassword`、`confirmPassword` | 重新登录 |

每次只打通一个接口。先修改 [auth.api](../api-gateway/docs/main/auth.api) 和 [auth.proto](../goprobuf/auth/auth.proto)，生成代码后依次编写 RPC、Service、DAO 和 API Logic，最后更新接口文档并联调。

### 验证码和凭证怎么传

| 场景 | 现有 `sendCode` 的 `codeType` | 验证入口 | 消费凭证的业务 |
| --- | --- | --- | --- |
| 首次设置 | 字符串 `"5"` | 已登录的 `verifyToken`，传整数 `5` | `setPassword` |
| 修改密码 | 字符串 `"6"` | 已登录的 `verifyToken`，传整数 `6` | `changePassword` |
| 忘记密码 | 字符串 `"7"` | 新增未登录找回入口，服务端固定用途 `7` | `resetPassword` |

当前 [VerifyToken RPC](../server/rpc/auth/internal/logic/verifytokenlogic.go) 要求登录，只接受用途 3～6。找回密码需要独立入口，保留原接口的鉴权规则。消费凭证时，后端根据业务固定期望用途。

**接入密码业务前要处理**　当前 [SendCode RPC](../server/rpc/auth/internal/logic/sendcodelogic.go) 在复用和新发验证码时都返回明文验证码，[网关](../api-gateway/internal/logic/auth/sendcodelogic.go) 会继续透传。移除明文响应和含验证码的日志，检查请求日志也不会记录密码、验证码或令牌。否则调用者能从响应中直接获得验证码。

## 4. 各功能开发与验收

### 4.1 查询是否设置密码

1. 从元数据读取当前用户 ID，查询密码记录。
2. 有记录且 `deleted=0` 返回 `hasPassword: true`，无记录或已删除返回 `false`，数据库异常返回服务错误。

**验收**　新用户为 `false`，设置后为 `true`。无登录凭证时拒绝访问。响应中不出现密码哈希。

### 4.2 首次设置密码

1. 校验用途 5 的 VerifyToken、用户状态、绑定的联系方式和密码格式，确认两次输入一致。
2. 检查是否已有密码，生成密码哈希。
3. 在同一个 MySQL 事务内消费凭证并插入密码记录，提交后清理 Redis 凭证。

**验收**　并发首次设置只有一次成功。重复设置、跨用户使用凭证和用途不匹配均被拒绝。

### 4.3 手机号或邮箱密码登录

1. 参考 [验证码登录](../server/rpc/auth/internal/logic/numberloginlogic.go)，规范化账号，检查平台、登录频率和用户状态。
2. 读取密码哈希并比对。账号不存在、尚未设置密码、密码错误时，对外使用统一的登录失败提示。
3. 通过后用 `PasswordLoginType` 记录登录，调用 `CreateSession`，返回 `TokenResp`。

**验收**　手机号和邮箱均可登录。密码错误时不签发令牌、不写登录成功记录。新会话能刷新和退出。

### 4.4 修改登录密码

1. 校验用途 6 的 VerifyToken、当前用户状态及已绑定的联系方式。
2. 确认已设置密码，比对旧密码，检查新密码格式、两次输入一致且与旧密码不同。
3. 生成新哈希，在同一事务内消费凭证并条件更新密码。更新行数为 0 时回滚。
4. 提交后清理凭证，撤销该用户所有会话，要求重新登录。

**验收**　旧密码错误时仍可在凭证有效期内重试。成功后旧密码、旧 AccessToken 和旧 RefreshToken 均失效，新密码可登录。

### 4.5 忘记密码

1. 未登录用户提交手机号或邮箱。按账号和来源限制发码及验证次数，避免响应暴露账号是否存在。
2. 校验用途 7 的验证码，服务端根据已绑定账号确定用户 ID，签发短期找回凭证。
3. 重置时核对凭证中的用户 ID、规范化账号、用途和有效期，重新检查当前绑定关系、用户状态和是否设置过密码。
4. 校验新密码，生成哈希，在同一事务内消费凭证并更新密码。提交后清理凭证，撤销全部会话。

**验收**　无 AccessToken 也能完成找回。过期、重复使用、用途错误或联系方式已变化的凭证均被拒绝。重置后需重新登录。

## 5. 两处需要跨功能复用的逻辑

### 5.1 让密码写入和凭证消费一起提交

参考 [AuthSvc.ValidateVerifyToken](../server/service/auth/auth.go)、[AuthDao.ConsumeVerifyToken](../server/dao/auth/auth.go) 和 [SessionDao.DeleteVerifyToken](../server/dao/auth/session.go)。

```text
校验凭证，得到 info 和 tokenHash
校验密码并生成哈希
开启 MySQL 事务
    使用绑定到同一个 tx 的 DAO
    重新核对用户状态和联系方式
    调用 ConsumeVerifyToken 写入唯一消费记录
    如果返回错误或未消费成功，返回错误并回滚
    插入或更新密码，失败则回滚
提交成功后删除 Redis 凭证
```

事务明确回滚后，凭证在原有效期内仍可重试。提交成功后即使 Redis 清理失败，MySQL 唯一索引仍能阻止二次消费。

### 5.2 修改或重置密码后撤销所有会话

现有 [DeleteAllSession](../server/dao/auth/session.go) 会校验发起退出的当前会话。忘记密码时用户可能没有登录会话，不能直接调用。建议为已完成身份验证的 Service 增加内部撤销方法，按用户 ID 处理所有平台，禁止客户端指定任意用户 ID。

密码写入 MySQL 后，Redis 撤销失败无法随数据库回滚。设计可重试的撤销任务，并验证失败期间如何拒绝旧会话。验收时同时检查 AccessToken 和 RefreshToken，确认其他用户的会话不受影响。

## 6. 已有错误码

优先复用 [commonlib/errorx/code.go](../commonlib/errorx/code.go) 中的定义。

| 场景 | 常量 | 业务码 |
| --- | --- | --- |
| 密码错误 | `ERR_PASSWORD_INVALID` | 100002 |
| 验证凭证无效或过期 | `ERR_CONTACT_VERIFY_INVALID` | 100018 |
| 密码格式不符合要求 | `ERR_PASSWORD_FORMAT_INVALID` | 100025 |
| 两次密码不一致 | `ERR_PASSWORD_CONFIRM_MISMATCH` | 100026 |
| 已设置密码 | `ERR_PASSWORD_ALREADY_SET` | 100027 |
| 未设置密码 | `ERR_PASSWORD_NOT_SET` | 100028 |
| 新旧密码相同 | `ERR_PASSWORD_UNCHANGED` | 100029 |
