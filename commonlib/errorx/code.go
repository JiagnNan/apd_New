package errorx

import "net/http"

const (
	// OK 表示业务处理成功。
	OK int32 = 200
)

// 系统错误使用 500xxx 码段。
var (
	ERR_SERVER_INTERNAL = NewRpcError(http.StatusInternalServerError, 500001, "服务器内部错误")
	ERR_INTERNAL        = NewRpcError(http.StatusInternalServerError, 500002, "系统内部错误")
)

// 游戏和陪玩技能错误使用 800xxx 码段。
var (
	ERR_MOBILE_NOT_BOUND         = NewRpcError(http.StatusBadRequest, 800001, "请先绑定手机号")
	ERR_GAME_UNAVAILABLE         = NewRpcError(http.StatusConflict, 800002, "该游戏当前不可用")
	ERR_SKILL_PRICE_OUT_OF_RANGE = NewRpcError(http.StatusBadRequest, 800003, "技能价格超出允许范围")
	ERR_SKILL_APPLICATION_EXISTS = NewRpcError(http.StatusConflict, 800004, "已提交该技能申请，请勿重复申请")
	ERR_SKILL_STATUS_INVALID     = NewRpcError(http.StatusConflict, 800005, "当前技能状态不允许此操作")
	ERR_SKILL_AUDIT_COMPLETED    = NewRpcError(http.StatusConflict, 800006, "该技能申请已完成审核")
	ERR_SKILL_LAST_LISTED        = NewRpcError(http.StatusConflict, 800007, "不能删除最后一个已上架的技能")
)

// 举报错误使用 810xxx 码段。
var (
	ERR_REPORT_SELF          = NewRpcError(http.StatusBadRequest, 810001, "不能举报自己")
	ERR_REPORT_ALREADY_TODAY = NewRpcError(http.StatusConflict, 810002, "今天已提交过相同的举报")
)

// 认证和账号错误使用 100xxx 码段。
var (
	ERR_ACCOUNT_NOT_FOUND         = NewRpcError(http.StatusNotFound, 100001, "账号不存在")
	ERR_PASSWORD_INVALID          = NewRpcError(http.StatusUnauthorized, 100002, "密码错误")
	ERR_CAPTCHA_INVALID           = NewRpcError(http.StatusBadRequest, 100003, "验证码错误")
	ERR_EMAIL_NUMBER_INVALID      = NewRpcError(http.StatusBadRequest, 100004, "邮箱地址格式错误")
	ERR_PHONE_NUMBER_INVALID      = NewRpcError(http.StatusBadRequest, 100005, "手机号格式错误")
	ERR_USER_ALREADY_REGISTERED   = NewRpcError(http.StatusConflict, 100006, "该用户已注册")
	ERR_AUTH_KEY_PERM_EMPTY       = NewRpcError(http.StatusUnauthorized, 100007, "认证凭证缺少权限")
	ERR_AUTH_KEY_INVALID          = NewRpcError(http.StatusUnauthorized, 100008, "登录凭证无效，请重新登录")
	ERR_AUTH_KEY_UNREGISTERED     = NewRpcError(http.StatusUnauthorized, 100009, "认证凭证尚未注册")
	ERR_SESSION_PASSWORD_NEEDED   = NewRpcError(http.StatusUnauthorized, 100010, "请验证会话密码")
	ERR_SESSION_REVOKED           = NewRpcError(http.StatusUnauthorized, 100011, "登录会话已失效，请重新登录")
	ERR_PHONE_CODE_INVALID        = NewRpcError(http.StatusBadRequest, 100012, "验证码无效或已过期")
	ERR_ACCOUNT_NOT_REGISTER      = NewRpcError(http.StatusNotFound, 100013, "该账号尚未注册")
	ERR_PHONE_NUMBER_BANNED       = NewRpcError(http.StatusForbidden, 100014, "该手机号已被封禁")
	ERR_CURRENT_CONTACT_NOT_BOUND = NewRpcError(http.StatusBadRequest, 100015, "当前账号尚未绑定手机号或邮箱")
	ERR_CONTACT_ALREADY_BOUND     = NewRpcError(http.StatusConflict, 100016, "该联系方式已被其他账号绑定")
	ERR_CONTACT_UNCHANGED         = NewRpcError(http.StatusConflict, 100017, "新联系方式与当前联系方式相同")
	ERR_CONTACT_VERIFY_INVALID    = NewRpcError(http.StatusBadRequest, 100018, "联系方式验证凭证无效或已过期")
	ERR_CONTACT_CHANGED           = NewRpcError(http.StatusConflict, 100019, "联系方式已变更，请重新验证")
	ERR_CONTACT_UPDATE_BUSY       = NewRpcError(http.StatusConflict, 100020, "联系方式正在更新，请稍后重试")
	ERR_USER_STATUS_ABNORMAL      = NewRpcError(http.StatusBadRequest, 100021, "用户状态异常")
	ERR_ACCOUNT_LOGOFF            = NewRpcError(http.StatusForbidden, 100022, "账号已注销")
	// ERR_USERNAME_ALREADY_EXISTS 表示用户自行设置的用户名已被其他账号占用，由 username 表唯一索引冲突触发。
	ERR_USERNAME_ALREADY_EXISTS = NewRpcError(http.StatusConflict, 100023, "该用户名已被占用")
	// ERR_SMS_COUNTRY_UNAVAILABLE 表示目标国家或地区的短信通道被禁用，该号码无法接收验证码。
	ERR_SMS_COUNTRY_UNAVAILABLE   = NewRpcError(http.StatusForbidden, 100024, "该国家或地区暂不支持发送短信验证码")
	ERR_PASSWORD_FORMAT_INVALID   = NewRpcError(http.StatusBadRequest, 100025, "密码格式不符合要求")
	ERR_PASSWORD_CONFIRM_MISMATCH = NewRpcError(http.StatusBadRequest, 100026, "两次输入的密码不一致")
	ERR_PASSWORD_ALREADY_SET      = NewRpcError(http.StatusConflict, 100027, "已设置登录密码")
	ERR_PASSWORD_NOT_SET          = NewRpcError(http.StatusConflict, 100028, "尚未设置登录密码")
	ERR_PASSWORD_UNCHANGED        = NewRpcError(http.StatusConflict, 100029, "新密码与原密码相同")
	ERR_USER_NOT_EXISTED          = NewRpcError(http.StatusNotFound, 100030, "用户不存在")
	ERR_CREATE_LOGIN_ERROR        = NewRpcError(http.StatusBadRequest, 100040, "保存登录记录失败")
	ERR_DELETED_PHONE_CODE_FAILED = NewRpcError(http.StatusBadRequest, 100050, "删除验证码失败")
	ERR_DUPLICATE_REGISTERATION   = NewRpcError(http.StatusBadRequest, 100060, "请勿重复注册")
	ERR_INERT_REGISTER_INFO       = NewRpcError(http.StatusBadRequest, 100070, "保存注册信息失败")
	ERR_SENDCODE_OVERRUN          = NewRpcError(http.StatusBadRequest, 100080, "验证码发送次数超出限制")
	ERR_SMS_ERROR_TO_EMAIL        = NewRpcError(http.StatusBadRequest, 100081, "短信发送失败，请改用邮箱验证")
	ERR_RAND_PHONE_CODE_INVALID   = NewRpcError(http.StatusBadRequest, 100082, "验证码生成失败")
	ERR_VERIFY_PURPOSE_INVALID    = NewRpcError(http.StatusBadRequest, 100083, "当前操作不支持此验证码用途")
	ERR_VERIFY_CONTACT_TYPE       = NewRpcError(http.StatusBadRequest, 100084, "联系方式类型与验证码用途不匹配")
	ERR_VERIFY_CONTACT_MISMATCH   = NewRpcError(http.StatusBadRequest, 100085, "请输入当前账号已绑定的手机号或邮箱")
	ERR_VERIFY_CODE_OWNER         = NewRpcError(http.StatusBadRequest, 100086, "验证码与当前账号不匹配，请重新获取")
	ERR_ACCOUNT_BANNED            = NewRpcError(http.StatusForbidden, 100087, "账号已被封禁")
)

// 联系人错误使用 200xxx 码段。
var (
	ERR_FRIEND_ALREADY_EXISTS  = NewRpcError(http.StatusConflict, 200001, "对方已是你的好友")
	ERR_FRIEND_APPLY_NOT_FOUND = NewRpcError(http.StatusNotFound, 200002, "好友申请不存在")
	ERR_FOLLOW_ALREADY_EXISTS  = NewRpcError(http.StatusConflict, 200003, "你已关注该用户")
	ERR_FOLLOW_SELF            = NewRpcError(http.StatusBadRequest, 200004, "不能关注自己")
	ERR_BLOCK_SELF             = NewRpcError(http.StatusBadRequest, 200005, "不能拉黑自己")
	ERR_BLOCK_ALREADY_EXISTS   = NewRpcError(http.StatusConflict, 200006, "该用户已在黑名单中")
	ERR_BLOCK_NOT_FOUND        = NewRpcError(http.StatusNotFound, 200007, "该用户不在黑名单中")
	ERR_BLOCKED_BY_ME          = NewRpcError(http.StatusConflict, 200008, "你已拉黑对方")
	ERR_BLOCKED_BY_PEER        = NewRpcError(http.StatusConflict, 200009, "对方已将你拉黑")
)

// 消息和会话错误使用 300xxx 码段。
var (
	ERR_MESSAGE_SEND_FAILED    = NewRpcError(http.StatusBadRequest, 300001, "消息发送失败")
	ERR_CONVERSATION_NOT_FOUND = NewRpcError(http.StatusNotFound, 300002, "会话不存在")
	ERR_IM_PEER_UNAVAILABLE    = NewRpcError(http.StatusConflict, 300003, "对方当前无法接收消息")
)

// 文件错误使用 400xxx 码段。
var (
	ERR_FILE_UPLOAD_FAILED = NewRpcError(http.StatusInternalServerError, 400001, "文件上传失败")
)

// 等级配置错误使用 600xxx 码段。
var (
	// ERR_LEVEL_RANGE_INVALID 表示新增等级没有紧接当前最高经验，或发生并发边界冲突。
	ERR_LEVEL_RANGE_INVALID       = NewRpcError(http.StatusConflict, 600001, "等级经验区间必须与上一等级连续且不能重叠")
	ERR_WALLET_NOT_FOUND          = NewRpcError(http.StatusConflict, 600101, "钱包不存在")
	ERR_WALLET_INSUFFICIENT       = NewRpcError(http.StatusConflict, 600102, "钱包可用余额不足")
	ERR_WALLET_OPERATION_CONFLICT = NewRpcError(http.StatusConflict, 600103, "该操作编号已用于其他钱包操作")
	ERR_WALLET_AMOUNT_OVERFLOW    = NewRpcError(http.StatusBadRequest, 600104, "操作金额超出允许范围")
)

// 用户资料审核和限制错误使用 700xxx 码段。
var (
	ERR_CONTENT_SENSITIVE            = NewRpcError(http.StatusBadRequest, 700001, "内容包含敏感信息")
	ERR_ALBUM_LIMIT_EXCEEDED         = NewRpcError(http.StatusBadRequest, 700002, "相册图片数量已达上限")
	ERR_USER_NICKNAME_LENGTH_INVALID = NewRpcError(http.StatusBadRequest, 700003, "昵称长度不符合要求")
	ERR_USER_NICKNAME_INVALID        = NewRpcError(http.StatusBadRequest, 700004, "昵称格式无效")
	ERR_AVATAR_INVALID               = NewRpcError(http.StatusBadRequest, 700005, "头像地址无效")
	ERR_GENDER_INVALID               = NewRpcError(http.StatusBadRequest, 700006, "性别值无效")
	ERR_BIRTHDAY_INVALID             = NewRpcError(http.StatusBadRequest, 700007, "出生日期无效")
	ERR_PROVINCE_INVALID             = NewRpcError(http.StatusBadRequest, 700008, "省份信息无效")
	ERR_DESCRIPTION_INVALID          = NewRpcError(http.StatusBadRequest, 700009, "个人简介无效")
	ERR_ALBUNURLS_INVALID            = NewRpcError(http.StatusBadRequest, 700010, "相册图片地址无效")
	ERR_LINKS_INVALID                = NewRpcError(http.StatusBadRequest, 700011, "社交链接无效")
	ERR_DEVICES_INVALID              = NewRpcError(http.StatusBadRequest, 700012, "设备信息无效")
	ERR_TAGS_ID_INVALID              = NewRpcError(http.StatusBadRequest, 700013, "标签编号无效")
	ERR_USER_GAME_LABLE_INVALID      = NewRpcError(http.StatusBadRequest, 700014, "游戏标签无效")
	ERR_USER_ACHIEVEMENT_NULL        = NewRpcError(http.StatusBadRequest, 700015, "用户成就不能为空")
	ERR_USER_AGE_NOT_ALLOWED         = NewRpcError(http.StatusBadRequest, 700017, "未达到所在国家或地区的最低年龄要求")
	// ERR_TAG_FAILED_RETRIEVE 表示标签数据读取失败，属于服务端依赖故障，不应报成参数错误。
	ERR_TAG_FAILED_RETRIEVE = NewRpcError(http.StatusInternalServerError, 700016, "获取标签数据失败")
)

// 通用协议错误使用 900xxx 码段，避免把 HTTP 状态码直接当成业务码。
var (
	ERR_PARAM_INVALID     = NewRpcError(http.StatusBadRequest, 900001, "请求参数无效")
	ERR_NOT_FOUND         = NewRpcError(http.StatusNotFound, 900002, "请求的资源不存在")
	ERR_TOO_MANY_REQUESTS = NewRpcError(http.StatusTooManyRequests, 900003, "请求过于频繁，请稍后再试")
	ERR_PERMISSION_DENIED = NewRpcError(http.StatusForbidden, 900004, "没有权限执行此操作")
	ERR_BAD_REQUEST       = NewRpcError(http.StatusBadRequest, 900005, "请求无效")
	ERR_REQUEST_CANCELED  = NewRpcError(http.StatusRequestTimeout, 900006, "请求已取消")
	ERR_REQUEST_TIMEOUT   = NewRpcError(http.StatusGatewayTimeout, 900007, "请求超时")
)

var knownErrors = []*RpcError{
	ERR_SERVER_INTERNAL,
	ERR_INTERNAL,
	ERR_ACCOUNT_NOT_FOUND,
	ERR_PASSWORD_INVALID,
	ERR_CAPTCHA_INVALID,
	ERR_EMAIL_NUMBER_INVALID,
	ERR_PHONE_NUMBER_INVALID,
	ERR_USER_ALREADY_REGISTERED,
	ERR_AUTH_KEY_PERM_EMPTY,
	ERR_AUTH_KEY_INVALID,
	ERR_AUTH_KEY_UNREGISTERED,
	ERR_SESSION_PASSWORD_NEEDED,
	ERR_SESSION_REVOKED,
	ERR_PHONE_CODE_INVALID,
	ERR_ACCOUNT_NOT_REGISTER,
	ERR_PHONE_NUMBER_BANNED,
	ERR_CURRENT_CONTACT_NOT_BOUND,
	ERR_CONTACT_ALREADY_BOUND,
	ERR_CONTACT_UNCHANGED,
	ERR_CONTACT_VERIFY_INVALID,
	ERR_CONTACT_CHANGED,
	ERR_CONTACT_UPDATE_BUSY,
	ERR_USER_STATUS_ABNORMAL,
	ERR_ACCOUNT_LOGOFF,
	ERR_USERNAME_ALREADY_EXISTS,
	ERR_SMS_COUNTRY_UNAVAILABLE,
	ERR_PASSWORD_FORMAT_INVALID,
	ERR_PASSWORD_CONFIRM_MISMATCH,
	ERR_PASSWORD_ALREADY_SET,
	ERR_PASSWORD_NOT_SET,
	ERR_PASSWORD_UNCHANGED,
	ERR_USER_NOT_EXISTED,
	ERR_VERIFY_PURPOSE_INVALID,
	ERR_VERIFY_CONTACT_TYPE,
	ERR_VERIFY_CONTACT_MISMATCH,
	ERR_VERIFY_CODE_OWNER,
	ERR_ACCOUNT_BANNED,
	ERR_FRIEND_ALREADY_EXISTS,
	ERR_FRIEND_APPLY_NOT_FOUND,
	ERR_FOLLOW_ALREADY_EXISTS,
	ERR_FOLLOW_SELF,
	ERR_BLOCK_SELF,
	ERR_BLOCK_ALREADY_EXISTS,
	ERR_BLOCK_NOT_FOUND,
	ERR_BLOCKED_BY_ME,
	ERR_BLOCKED_BY_PEER,
	ERR_MESSAGE_SEND_FAILED,
	ERR_CONVERSATION_NOT_FOUND,
	ERR_IM_PEER_UNAVAILABLE,
	ERR_FILE_UPLOAD_FAILED,
	ERR_LEVEL_RANGE_INVALID,
	ERR_WALLET_NOT_FOUND,
	ERR_WALLET_INSUFFICIENT,
	ERR_WALLET_OPERATION_CONFLICT,
	ERR_WALLET_AMOUNT_OVERFLOW,
	ERR_CONTENT_SENSITIVE,
	ERR_ALBUM_LIMIT_EXCEEDED,
	ERR_USER_NICKNAME_LENGTH_INVALID,
	ERR_USER_NICKNAME_INVALID,
	ERR_AVATAR_INVALID,
	ERR_GENDER_INVALID,
	ERR_BIRTHDAY_INVALID,
	ERR_PROVINCE_INVALID,
	ERR_DESCRIPTION_INVALID,
	ERR_ALBUNURLS_INVALID,
	ERR_LINKS_INVALID,
	ERR_DEVICES_INVALID,
	ERR_TAGS_ID_INVALID,
	ERR_USER_GAME_LABLE_INVALID,
	ERR_USER_ACHIEVEMENT_NULL,
	ERR_TAG_FAILED_RETRIEVE,
	ERR_USER_AGE_NOT_ALLOWED,
	ERR_MOBILE_NOT_BOUND,
	ERR_GAME_UNAVAILABLE,
	ERR_SKILL_PRICE_OUT_OF_RANGE,
	ERR_SKILL_APPLICATION_EXISTS,
	ERR_SKILL_STATUS_INVALID,
	ERR_SKILL_AUDIT_COMPLETED,
	ERR_SKILL_LAST_LISTED,
	ERR_REPORT_SELF,
	ERR_MOMENT_PENDING,
	ERR_MOMENT_ALREADY_LIKED,
	ERR_MOMENT_NOT_LIKED,
	ERR_MOMENT_REQUEST_CONFLICT,
	ERR_MOMENT_AUDIT_COMPLETED,
	ERR_REPORT_ALREADY_TODAY,
	ERR_PARAM_INVALID,
	ERR_NOT_FOUND,
	ERR_TOO_MANY_REQUESTS,
	ERR_PERMISSION_DENIED,
	ERR_BAD_REQUEST,
	ERR_REQUEST_CANCELED,
	ERR_REQUEST_TIMEOUT,
}

var errorByMessageKey = buildMessageKeyIndex(knownErrors)

// KnownErrors 返回所有已注册错误的副本，便于测试唯一性和生成错误码文档。
func KnownErrors() []*RpcError {
	result := make([]*RpcError, len(knownErrors))
	copy(result, knownErrors)
	return result
}

// FromHTTPStatus 将 go-zero 协议错误转换为带业务码的统一错误。
func FromHTTPStatus(httpStatus int) *RpcError {
	switch httpStatus {
	case http.StatusBadRequest:
		return ERR_PARAM_INVALID
	case http.StatusUnauthorized:
		return ERR_AUTH_KEY_INVALID
	case http.StatusForbidden:
		return ERR_PERMISSION_DENIED
	case http.StatusNotFound:
		return ERR_NOT_FOUND
	case http.StatusRequestTimeout:
		return ERR_REQUEST_CANCELED
	case http.StatusTooManyRequests:
		return ERR_TOO_MANY_REQUESTS
	case http.StatusGatewayTimeout:
		return ERR_REQUEST_TIMEOUT
	default:
		if httpStatus >= http.StatusInternalServerError {
			return NewRpcError(httpStatus, ERR_SERVER_INTERNAL.ErrorCode, ERR_SERVER_INTERNAL.MessageKey)
		}
		return NewRpcError(httpStatus, ERR_BAD_REQUEST.ErrorCode, ERR_BAD_REQUEST.MessageKey)
	}
}

// Msg 根据业务码返回稳定消息键；未知业务码统一回退到系统错误。
func Msg(code int32) string {
	if code == OK {
		return "SUCCESS"
	}
	for _, rpcErr := range knownErrors {
		if rpcErr.ErrorCode == code {
			return rpcErr.MessageKey
		}
	}
	return ERR_SERVER_INTERNAL.MessageKey
}

// buildMessageKeyIndex 为旧 RPC 文案兼容路径建立只读索引。
func buildMessageKeyIndex(errors []*RpcError) map[string]*RpcError {
	result := make(map[string]*RpcError, len(errors))
	for _, rpcErr := range errors {
		result[rpcErr.MessageKey] = rpcErr
	}
	return result
}
