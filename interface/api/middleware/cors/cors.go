package cors

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/tiendc/gofn"

	"github.com/hivepaas/shellwing-server/config"
)

// CORS answers the browser's cross-origin questions, and refuses a request from an origin not allowed.
//
// Except the answer a sign-in provider posts to the SSO callback (Sign in with Apple does): the browser
// navigates there from the provider's page, so the request carries the provider's Origin, which
// gin-contrib/cors would refuse with a bare 403. A navigation is no cross-origin read, and the
// callback guards itself: the state it checks, in a cookie only this server can have signed.
func CORS(cfg *config.Config) gin.HandlerFunc {
	corsCfg := cors.Config{
		AllowOrigins: cfg.HTTPServer.CORSAllowOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Length", "Origin", "cookie", "access-control-allow-origin",
			"authorization, origin, content-type, accept", "X-CSRF-Token", "Pragma"},
		ExposeHeaders:    []string{"Content-Length", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour, //nolint:mnd
	}
	handler := cors.New(corsCfg)
	ssoCallback := gofn.Must(url.JoinPath(cfg.HTTPServer.BasePath, "auth/sso/callback")) + "/"
	return func(ctx *gin.Context) {
		if ctx.Request.Method == http.MethodPost && strings.HasPrefix(ctx.Request.URL.Path, ssoCallback) {
			ctx.Next()
			return
		}
		handler(ctx)
	}
}
