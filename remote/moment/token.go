package moment

import (
	"context"
	"errors"
	"fmt"

	"github.com/beaver-im/beaver-server-backend/commonconfig"
	remotetype "github.com/beaver-im/beaver-server-backend/types/remote"
	"github.com/beaver-im/beaver-server-backend/utils/ajax"
)

// GetToken 用 client_credentials 换一次出站令牌，返回 accessToken 与有效期（秒，0 表示对端没给）。
//
// 换票走 beaver-social 的 go-zero machine 端点：lowerCamel JSON + 信封，由 ajax.Post 拆包。
func GetToken(ctx context.Context, clientID, clientSecret string) (string, int, error) {
	out, err := ajax.Post[remotetype.MachineTokenRes](ctx, commonconfig.SocialUrl, "/beaver-social/api/social/machine/v1/token", nil,
		remotetype.MachineTokenReq{ClientID: clientID, ClientSecret: clientSecret})
	if err != nil {
		return "", 0, fmt.Errorf("换票失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("换票响应缺少 accessToken")
	}
	return out.AccessToken, out.ExpiresIn, nil
}
