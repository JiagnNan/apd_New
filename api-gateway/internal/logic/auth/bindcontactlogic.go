// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package auth

import (
	"context"

	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/api-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BindContactLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 绑定或换绑手机号、邮箱
func NewBindContactLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindContactLogic {
	return &BindContactLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BindContactLogic) BindContact(req *types.BindContactReq) (resp *types.BindContactResp, err error) {
	// todo: add your logic here and delete this line

	return
}
