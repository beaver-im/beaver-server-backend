package observability

import (
	"context"
	"errors"
	"fmt"

	"github.com/beaver-im/beaver-server-backend/commonconfig"
	remotetype "github.com/beaver-im/beaver-server-backend/types/remote"
	"github.com/beaver-im/beaver-server-backend/utils/ajax"
)

// GetToken 走 observability_api 自己的机器票端点：lowerCamel JSON + go-zero 信封。
func GetToken(ctx context.Context, clientID, clientSecret string) (string, int, error) {
	out, err := ajax.Post[remotetype.MachineTokenRes](ctx, commonconfig.ObservabilityUrl,
		"/beaver-observability/api/observability/machine/v1/token", nil,
		remotetype.MachineTokenReq{ClientID: clientID, ClientSecret: clientSecret})
	if err != nil {
		return "", 0, fmt.Errorf("换票失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("换票响应缺少 accessToken")
	}
	return out.AccessToken, out.ExpiresIn, nil
}
