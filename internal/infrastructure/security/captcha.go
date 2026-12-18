package security

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CaptchaVerifier validates a client-side CAPTCHA token.
type CaptchaVerifier interface {
	Verify(ctx context.Context, token, remoteIP string) bool
}

// NewCaptchaVerifier returns a Turnstile verifier or a no-op verifier.
func NewCaptchaVerifier(provider, secret string) CaptchaVerifier {
	if provider == "turnstile" {
		return &turnstileVerifier{secret: secret, client: &http.Client{Timeout: 5 * time.Second}}
	}
	return noopVerifier{}
}

type noopVerifier struct{}

func (noopVerifier) Verify(context.Context, string, string) bool { return true }

type turnstileVerifier struct {
	secret string
	client *http.Client
}

const turnstileURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

func (v *turnstileVerifier) Verify(ctx context.Context, token, remoteIP string) bool {
	if strings.TrimSpace(token) == "" {
		return false
	}
	form := url.Values{"secret": {v.secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, turnstileURL, strings.NewReader(form.Encode()))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := v.client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var body struct {
		Success bool `json:"success"`
	}
	return json.NewDecoder(res.Body).Decode(&body) == nil && body.Success
}
