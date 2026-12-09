package sessionhandler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hivepaas/shellwing-server/config"
)

func postedForm(values url.Values) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/auth/sso/callback/apple", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

// Apple posts the person's name beside its answer on their first sign-in only.
func TestPostedName(t *testing.T) {
	first, last := postedName(postedForm(url.Values{
		"user": {`{"name":{"firstName":" Jane ","lastName":"Doe"},"email":"jane@example.com"}`},
	}))
	assert.Equal(t, "Jane", first)
	assert.Equal(t, "Doe", last)

	for name, values := range map[string]url.Values{
		"a later sign-in": {"code": {"c"}},
		"not JSON":        {"user": {"Jane"}},
		"too long":        {"user": {`{"name":{"firstName":"` + strings.Repeat("J", postedNameMaxLen) + `"}}`}},
	} {
		first, last := postedName(postedForm(values))
		assert.Empty(t, first+last, name)
	}

	first, last = postedName(httptest.NewRequest(http.MethodGet, "/api/auth/sso/callback/google?code=c", nil))
	assert.Empty(t, first+last, "a provider that answers with a GET")
}

// handOverCookies are the cookies a sign-in's end sets, by name.
func handOverCookies(t *testing.T, name, token string, maxAge int) map[string]*http.Cookie {
	t.Helper()
	previous := config.Current()
	config.SetCurrent(&config.Config{Platform: config.PlatformRemote, AppDomain: "app.example.com"})
	t.Cleanup(func() { config.SetCurrent(previous) })

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/auth/sso/callback/github", nil)
	(&Handler{}).handOverOnly(ctx, name, token, maxAge)

	cookies := map[string]*http.Cookie{}
	for _, cookie := range rec.Result().Cookies() {
		_, seen := cookies[cookie.Name]
		require.False(t, seen, "%s set twice", cookie.Name)
		cookies[cookie.Name] = cookie
	}
	return cookies
}

// assertForgotten is a cookie removed where handOverToWeb set it: the web app cannot remove one set for the parent
// domain, so it is up to the server.
func assertForgotten(t *testing.T, cookie *http.Cookie) {
	t.Helper()
	require.NotNil(t, cookie)
	assert.Empty(t, cookie.Value)
	assert.Negative(t, cookie.MaxAge, "Max-Age=0")
	assert.Equal(t, "example.com", cookie.Domain)
	assert.Equal(t, "/", cookie.Path)
}

// A sign-in that ends with a session forgets the sign-up token an earlier one left: the web app would otherwise take
// a person who has just signed in to a sign-up page whose account cannot be made.
func TestASessionForgetsEveryHandOver(t *testing.T) {
	cookies := handOverCookies(t, "", "", 0)
	assert.Len(t, cookies, 2)
	assertForgotten(t, cookies[cookieSSOSignupToken])
	assertForgotten(t, cookies[cookieSSOMFAToken])
}

func TestAHandOverForgetsTheOthers(t *testing.T) {
	cookies := handOverCookies(t, cookieSSOMFAToken, "mfa", ssoMFATokenMaxAge)
	assert.Len(t, cookies, 2)
	assertForgotten(t, cookies[cookieSSOSignupToken])
	mfa := cookies[cookieSSOMFAToken]
	require.NotNil(t, mfa)
	assert.Equal(t, "mfa", mfa.Value)
	assert.Equal(t, ssoMFATokenMaxAge, mfa.MaxAge)
	assert.Equal(t, "example.com", mfa.Domain)

	cookies = handOverCookies(t, cookieSSOSignupToken, "signup", ssoSignupTokenMaxAge)
	assert.Len(t, cookies, 2)
	assertForgotten(t, cookies[cookieSSOMFAToken])
	assert.Equal(t, "signup", cookies[cookieSSOSignupToken].Value)
}
