package sessionhandler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
