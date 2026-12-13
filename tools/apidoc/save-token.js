// Apifox 登录和注册接口的后置脚本，仅更新当前环境。
if (pm.response.code >= 200 && pm.response.code < 300) {
    const body = pm.response.json()
    const data = body?.data
    const fields = ["accessToken", "refreshToken", "jti", "accessTokenExpireAt", "refreshTokenExpireAt"]
    const complete = body?.code === 200 && data && fields.every(k => k.endsWith("ExpireAt")
        ? Number.isFinite(data[k]) && data[k] > 0
        : typeof data[k] === "string" && data[k].trim().length > 0)
    if (complete) {
        fields.forEach(k => pm.environment.set(k, String(data[k])))
    }
}
