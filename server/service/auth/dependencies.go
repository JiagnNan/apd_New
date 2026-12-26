package auth

import (
	dao "github.com/JiagnNan/apd_New/server/dao/auth"
	auth "github.com/JiagnNan/apd_New/server/model/auth"
	model "github.com/JiagnNan/apd_New/server/model/user"
	"golang.org/x/net/context"
)

type SessionRepository interface {
	SaveVerifyToken(context.Context, string, *auth.VerifyTokenInfo) error
	GetVerifyToken(context.Context, string) (*auth.VerifyTokenInfo, error)
	DeleteVerifyToken(context.Context, string) error
	SaveSession(context.Context, int64, string, dao.Session) error
	RotateSession(context.Context, int64, string, string, dao.Session) (bool, error)
	DeleteSession(context.Context, int64, string, string, string) (bool, error)
	DeleteAllSession(context.Context, int64, string, string, string) (bool, error)
}

type AuthCodeRepository interface {
	GetAuthCode(ctx context.Context, phoneNumber string, codeType auth.CodeType) (*auth.AuthCode, error)
	SaveAuthCode(ctx context.Context, authCode *auth.AuthCode) error
	DeleteAuthCode(ctx context.Context, phoneNumber string, codeType auth.CodeType) error
	ConsumeAuthCode(ctx context.Context, code *auth.AuthCode) (bool, error)
	Login(ctx context.Context, authLogin *auth.AuthLogin) error
	IsAccountActive(ctx context.Context, userID int64) (bool, error)
	ConsumeVerifyToken(ctx context.Context, info *auth.VerifyTokenUsed) (bool, error)
	SetBindContact(ctx context.Context, userId int64, tokenInfo *auth.VerifyTokenUsed, authCode *auth.AuthCode, verifiedNumber, countryCode string) error
}

type UserRepository interface {
	GetUserIdByPhoneOrEmail(ctx context.Context, phoneNumber string) (*model.UserInfo, error)
	GetUserById(ctx context.Context, id int64) (*model.UserInfo, error)
}

type UserPasswordRepository interface {
	GetPasswordByUserId(ctx context.Context, userId int64) (*auth.UserPassword, error)
	CreatePassword(ctx context.Context, password auth.UserPassword) error
	UpdatePassword(ctx context.Context, userId int64, oldHash, newHash string) (bool, error)
	RestorePassword(ctx context.Context, userId int64, passwordHash string) (bool, error)
	SetPasswordWithToken(ctx context.Context, passwordInfo *auth.UserPassword, tokenInfo *auth.VerifyTokenUsed, number string) error
}
