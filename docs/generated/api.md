# APD

[公共错误码](errors.md)

## 认证管理 · 绑定或换绑手机号、邮箱

POST /api/v1/auth/bindContact · Bearer Token

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 false）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 请求示例（application/json）

~~~json
{
  "code": "01234",
  "number": "new@example.com",
  "verifyToken": "{{verifyToken}}"
}
~~~

- code (string) 新联系方式验证码
- number (string) 新手机号（含国家码）或新邮箱
- verifyToken (string) 身份验证凭证

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {},
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- msg (string) 业务提示信息

## 认证管理 · 查询是否设置登录密码

POST /api/v1/auth/hasPassword · Bearer Token

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 false）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {
    "hasPassword": true
  },
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- data.hasPassword (boolean) true 表示有未删除的登录密码记录，false 表示未设置或已删除
- msg (string) 业务提示信息

## 认证管理 · 验证码登录

POST /api/v1/auth/login · 公开

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 true）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 请求示例（application/json）

~~~json
{
  "code": "01234",
  "number": "test@example.com"
}
~~~

- code (string) 使用 codeType="1" 获取的五位登录验证码，保留前导零
- number (string) 已注册的手机号（含国家码）或邮箱，须与发码账号一致

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {
    "accessToken": "example_access_token",
    "accessTokenExpireAt": 1800000000,
    "jti": "example_jti",
    "refreshToken": "example_refresh_token",
    "refreshTokenExpireAt": 1800003600
  },
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- data.accessToken (string) 访问凭证，受保护接口通过 Authorization 请求头以 Bearer 方式传递
- data.accessTokenExpireAt (integer) 访问 Token 过期时间，Unix 秒
- data.jti (string) 本次签发的访问令牌唯一标识
- data.refreshToken (string) 刷新会话使用的凭证，按环境单独保存
- data.refreshTokenExpireAt (integer) 刷新 Token 过期时间，Unix 秒
- msg (string) 业务提示信息

## 认证管理 · 退出登录

POST /api/v1/auth/logout · Bearer Token

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 false）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 请求示例（application/json）

~~~json
{
  "isAll": false
}
~~~

- isAll (boolean) false=当前设备退出，true=全部设备退出

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {},
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- msg (string) 业务提示信息

## 认证管理 · 刷新登录凭证

POST /api/v1/auth/refreshToken · 公开

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 false）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 请求示例（application/json）

~~~json
{
  "refreshToken": "{{refreshToken}}"
}
~~~

- refreshToken (string) 仅可成功使用一次，无需携带 AccessToken

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {
    "accessToken": "example_access_token",
    "accessTokenExpireAt": 1800000000,
    "jti": "example_jti",
    "refreshToken": "example_refresh_token",
    "refreshTokenExpireAt": 1800003600
  },
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- data.accessToken (string) 访问凭证，受保护接口通过 Authorization 请求头以 Bearer 方式传递
- data.accessTokenExpireAt (integer) 访问 Token 过期时间，Unix 秒
- data.jti (string) 本次签发的访问令牌唯一标识
- data.refreshToken (string) 刷新会话使用的凭证，按环境单独保存
- data.refreshTokenExpireAt (integer) 刷新 Token 过期时间，Unix 秒
- msg (string) 业务提示信息

## 认证管理 · 用户注册并登录

POST /api/v1/auth/register · 公开

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 true）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 请求示例（application/json）

~~~json
{
  "code": "01234",
  "number": "test@example.com"
}
~~~

- code (string) 使用 codeType="2" 获取的五位注册验证码，保留前导零
- number (string) 未注册的手机号（含国家码）或邮箱，须与发码账号一致

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {
    "accessToken": "example_access_token",
    "accessTokenExpireAt": 1800000000,
    "jti": "example_jti",
    "refreshToken": "example_refresh_token",
    "refreshTokenExpireAt": 1800003600
  },
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- data.accessToken (string) 访问凭证，受保护接口通过 Authorization 请求头以 Bearer 方式传递
- data.accessTokenExpireAt (integer) 访问 Token 过期时间，Unix 秒
- data.jti (string) 本次签发的访问令牌唯一标识
- data.refreshToken (string) 刷新会话使用的凭证，按环境单独保存
- data.refreshTokenExpireAt (integer) 刷新 Token 过期时间，Unix 秒
- msg (string) 业务提示信息

## 认证管理 · 发送验证码

POST /api/v1/auth/sendCode · 公开

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 false）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 请求示例（application/json）

~~~json
{
  "codeType": "2",
  "number": "test@example.com"
}
~~~

- codeType (string) 用途字符串，"1"=登录，"2"=注册，"3"=换绑手机号，"4"=换绑邮箱，"5"=设置密码，"6"=修改密码，"7"=忘记密码，"8"=首次绑定手机，"9"=首次绑定邮箱，"10"=新手机，"11"=新邮箱
- number (string) 手机号（建议带国家码）或邮箱地址

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {
    "codeType": "2",
    "expiresAt": 0,
    "nextType": "",
    "phoneCode": "01234",
    "sentType": "4",
    "timeOut": 60
  },
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- data.codeType (string) 与发码请求一致的用途字符串，调用 verifyToken 时将对应值转为整数（仅 3 至 6、8、9）
- data.expiresAt (integer) 验证码过期时间（Unix 秒），当前未赋值，返回 0
- data.nextType (string) 预留字段，当前返回空字符串
- data.phoneCode (string) 当前返回的五位明文验证码，敏感字段，上线前应移除
- data.sentType (string) 发送渠道，"4"=短信或邮件，"5"=APP
- data.timeOut (integer) 客户端建议等待秒数，当前为 60，倒计时结束后仍可能复用已有验证码
- msg (string) 业务提示信息

## 认证管理 · 校验验证码并签发验证凭证

POST /api/v1/auth/verifyToken · Bearer Token

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 false）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 请求示例（application/json）

~~~json
{
  "code": "01234",
  "codeType": 4,
  "number": "test@example.com"
}
~~~

- code (string) 对应账号和用途的五位验证码，按字符串传递，保留前导零
- codeType (integer) 用途整数，3=换绑手机号，4=换绑邮箱，5=设置密码，6=修改密码，8=首次绑手机验证邮箱，9=首次绑邮箱验证手机。密码操作可验证已绑定的手机号或邮箱
- number (string) 与发码时一致的已绑定手机号（含国家码）或邮箱。换绑时填写旧号码或旧邮箱

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {
    "expiresAt": 1800000300,
    "verifyToken": "example_verify_token"
  },
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- data.expiresAt (integer) 凭证过期时间（Unix 秒），到期后需重新获取验证码并校验
- data.verifyToken (string) 一次性验证凭证，有效期 5 分钟。后续同用途操作通过请求体传入，登录鉴权仍使用 accessToken
- msg (string) 业务提示信息

## IM 管理 · 刷新腾讯 IM 登录凭证

POST /api/v1/im/userSig/refresh · Bearer Token

- header X-App-Version（必填 false）
- header X-Device-Model（必填 false）
- header X-Lang-Code（必填 false）
- header X-Lang-Pack（必填 false）
- header X-Platform（必填 false）
- header X-System-Lang-Code（必填 false）
- header X-System-Version（必填 false）

### 响应示例（application/json）

~~~json
{
  "code": 200,
  "data": {
    "imEnabled": true,
    "imSdkAppId": 100001,
    "imUserId": "10001",
    "imUserSig": "example_signature",
    "imUserSigExpireAt": 1800000000
  },
  "msg": "SUCCESS"
}
~~~

- code (integer) 业务成功码
- data (object)
- data.imEnabled (boolean) IM 是否启用；当前网关恒返回 true
- data.imSdkAppId (integer) 腾讯 IM 应用的 SDKAppID
- data.imUserId (string) 当前用户在腾讯 IM 中的账号标识
- data.imUserSig (string) 当前 IM 账号的登录签名，仅供 IM SDK 登录使用
- data.imUserSigExpireAt (integer) 凭证过期时间，Unix 秒
- msg (string) 业务提示信息
