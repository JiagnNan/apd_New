# APD 接口文档工具

按业务流程联调请先看 [联调首页](../../docs/README.md)，再进入 [账号认证](../../docs/auth-integration.md)、[会话管理](../../docs/session-integration.md) 或 [腾讯 IM](../../docs/im-integration.md)。

在仓库根目录的 PowerShell 执行以下命令，或在 GoLand 选择 **APD Docs** 运行。两种方式任选一种，避免重复监听 9999。工具使用独立 Go 1.26 模块。启动脚本仅在运行期间设置 GOWORK=off，无需修改业务 go.work。

~~~powershell
.\tools\apidoc\apidoc.ps1 serve
~~~

打开 [本机 OpenAPI](http://127.0.0.1:9999/openapi.json) 检查输出。服务仅监听本机，按 Ctrl+C 停止。端口被占用时可设置环境变量 APIDOC_PORT。无需启动 RPC 或网关，不会实际发送验证码。

| 命令参数 | 行为 |
|---|---|
| serve | 监听变更并提供 openapi.json、api.md、errors.md |
| generate | 生成一次，输出至 docs/generated |
| diff | 对比磁盘上次生成的接口与当前定义，检查网关路由，不写文件 |
| watch | 每秒检查文件内容，变化时重新生成，不启动 HTTP |
| test | 测试现有接口和临时项目的更新行为 |

## 首次绑定 Apifox 桌面客户端

1. 在有写权限的项目中打开 **项目设置 → 导入数据 → 定时导入（绑定数据源）**。新建 OpenAPI 数据源，URL 填 http://127.0.0.1:9999/openapi.json，运行位置选本地客户端。建议先导入单独的 APD 模块，目标分支选正在使用的分支。
2. 首次可选“导入 Servers 为环境”，确认默认使用本地 http://127.0.0.1:8888。其他三个地址为示例。导入的项目数据可能对团队成员可见，勿在示例中填入真实凭证或隐私数据。
3. 相同方法和路径按同一接口匹配。推荐“覆盖指定字段”，选中请求参数、请求体、响应定义、示例和需要同步的说明，保留手动维护的用例、鉴权变量和后置操作。若版本无法分别选择，先在独立模块试用“覆盖已有接口”，确认不会丢失手工配置。智能合并可能保留旧示例。
4. “资源清理”建议选“不删除”。从请求或响应对象删除属性时应覆盖对应结构。删除整个接口或修改路径时旧接口需手动复核清理，不要在混有其他数据源的模块自动删除资源。
5. 选择导入频率，保持本工具运行和 Apifox 项目打开。可手动触发导入验证。工具只在本地提供文档，不直接操作 Apifox 账号。

参考 [定时导入](https://docs.apifox.com/scheduled-import) 和 [导入设置](https://docs.apifox.com/5173637m0)。

## 一次性配置登录态

在登录、注册和刷新会话三个接口的 **后置操作 → 脚本** 中粘贴 [save-token.js](save-token.js)。脚本仅在 HTTP 返回 2xx、业务码为数字 200 且 data 中五个会话字段完整时更新当前环境。失败时保留原值。使用环境本地值，不共享真实令牌。

- 刷新会话使用 JSON 请求体 `{"refreshToken":"{{refreshToken}}"}`，无需 Bearer。脚本只保存返回值，刷新请求由使用者发起。同一会话每次只发送一条刷新请求。
- 获取 IM 签名时，Bearer Token 值填 `{{accessToken}}`。查看实际请求确认只含一个 Authorization 头。生成器的默认错误示例为通用 JSON，IM 的 401 和 503 请按 [纯文本响应](../../docs/im-integration.md#失败响应) 处理。

OpenAPI 仅描述鉴权方案，不会自动安装平台脚本。重复导入后检查脚本是否保留。参考 [Apifox 登录态处理](https://docs.apifox.com/5802184m0)。

## 开发时如何更新

网关的 SetOkHandler 会将成功响应包装为 `{"code":200,"msg":"SUCCESS","data":...}`。在 .api 的 returns 中只声明 data 的业务类型，生成器会补齐外层。更新工具源码后重新运行 APD Docs，手动触发模式下在 Apifox 的绑定数据源页面点击“立即导入”。

- 在 api-gateway/app.api 的导入链内修改结构体、标签、字段注释或 @doc。只改生成的 Go 文件不会修改 API 定义。新增文件记得 import。+、~、- 分别表示新增、变更和移除。解析失败会保留上次生成的 JSON。
- 先确认本地 JSON 变化，再检查 Apifox 的导入记录。若网关路由不符，运行项目现有的 goctl 生成流程。路由检查读取生成的 AddRoutes 和 WithPrefix 字面量，不执行应用。
- 复制 config.example.yaml 为同目录 config.yaml 即可覆盖默认配置。local 的 auto 从网关 YAML 读取 Host 和 Port。所有示例都应使用虚构值，生成物中包含配置的示例和请求头。
- groups 按 prefix 分组，缺省使用 group。headers 为公共请求头，header_overrides 可按 prefix 或 Handler 名覆盖，空值移除。required_platform 指定必须携带 X-Platform 的 Handler。
- auth 优先按 Handler 设置 public 或 bearer，然后检查 jwt、bearer_middleware、Handler 中明确的 Authorization 和 Bearer 字面量，最后按 prefix 匹配。未知情况输出“请确认鉴权”。该判断仅用于文档，无法验证真实权限。
- examples 支持字段名或“结构体名.字段名”，后者优先。enums 使用“结构体名.字段名”。字段改类型后会跳过类型不匹配的示例和枚举。业务语义改变时请同步调整配置。
- 支持 JSON、path、header、query 和 form 标签。GET、HEAD、DELETE 的 form 映射为查询参数，其余映射为表单。复杂递归、自定义上传、混合 JSON 和表单需要额外适配。错误码表来自 commonlib/errorx/code.go 的静态 NewRpcError 声明。
- Postman 可手动导入 docs/generated/openapi.json。自动导入和令牌配置步骤针对 Apifox。
