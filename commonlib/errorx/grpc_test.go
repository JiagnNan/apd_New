package errorx

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestUnaryServerInterceptorKeepsBusinessCode 验证拦截器转换错误后仍能还原原始业务码。
func TestUnaryServerInterceptorKeepsBusinessCode(t *testing.T) {
	_, err := UnaryServerInterceptor(context.Background(), nil, nil,
		func(context.Context, any) (any, error) { return nil, ERR_PHONE_CODE_INVALID })
	if err == nil {
		t.Fatal("expected error")
	}
	st, _ := status.FromError(err)
	if st.Code() != codes.InvalidArgument {
		t.Fatalf("code = %v, want InvalidArgument", st.Code())
	}
	rpcErr, ok := FromError(err)
	if !ok || rpcErr.ErrorCode != ERR_PHONE_CODE_INVALID.ErrorCode {
		t.Fatalf("business code lost: %+v", rpcErr)
	}
}
