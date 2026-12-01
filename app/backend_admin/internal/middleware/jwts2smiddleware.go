// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package middleware

import (
	"net/http"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/config"
	backendjwt "github.com/beaver-im/beaver-server-backend/middleware/jwt"
	"github.com/zeromicro/go-zero/rest"
)

// JwtS2sMiddleware 由 .api 的 `@server middleware: JwtS2s` 声明接线。
// 验票中间件在 middleware/jwt（内部走 utils/s2s.Verify），受众 admin:internal，这里只负责装配。
type JwtS2sMiddleware struct {
	mw rest.Middleware
}

func NewJwtS2sMiddleware(c config.Config) *JwtS2sMiddleware {
	return &JwtS2sMiddleware{mw: backendjwt.NewJwtS2s(c.S2S.Secret, "admin:internal", backendjwt.MustVerifier(c.Assertion))}
}

func (m *JwtS2sMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return m.mw(next)
}
