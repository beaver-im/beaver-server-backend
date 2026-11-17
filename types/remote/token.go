// Package remotetype 出站 S2S 的公共响应类型（与具体对端无关的部分）。
package remotetype

// TokenResponse 是 snake_case 换票协议（OAuth2 风格）的响应体。
// 用于核心网关 beaver/api/auth/token/v1/issue 的信封 result，以及 beaver-ai Python 换票端点的裸 JSON；
// 两条线的字段都是 access_token / expires_in，故共用本类型。改动 tag 前先确认这两条线。
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// MachineTokenReq 是 go-zero 机器面 /machine/v1/token 的换票请求体（lowerCamel JSON）。
// beaver-open / beaver-social / beaver-doc 三队的 machine 端点统一用这套字段。
type MachineTokenReq struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

// MachineTokenRes 是 go-zero 机器面 /machine/v1/token 的响应体（go-zero 信封的 result，lowerCamel JSON）。
type MachineTokenRes struct {
	AccessToken string `json:"accessToken"`
	TokenType   string `json:"tokenType"`
	ExpiresIn   int    `json:"expiresIn"`
}
