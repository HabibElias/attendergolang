package security

import (
	"bufio"
	"context"
	"crypto/sha1" //nolint:gosec // HIBP range API is keyed by SHA-1 prefixes.
	_ "embed"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"
)

//go:embed common_passwords.txt
var commonPasswordsRaw string

var commonPasswords = func() map[string]struct{} {
	set := map[string]struct{}{}
	for _, line := range strings.Split(commonPasswordsRaw, "\n") {
		if p := strings.ToLower(strings.TrimSpace(line)); p != "" {
			set[p] = struct{}{}
		}
	}
	return set
}()

// PolicyViolation is a single failed password rule.
type PolicyViolation struct {
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// PasswordPolicy enforces length, complexity, and breached-password checks.
type PasswordPolicy struct {
	MinLength   int
	BreachCheck string
	client      *http.Client
}

func NewPasswordPolicy(minLength int, breachCheck string) *PasswordPolicy {
	if minLength < 12 {
		minLength = 12
	}
	return &PasswordPolicy{MinLength: minLength, BreachCheck: breachCheck, client: &http.Client{Timeout: 3 * time.Second}}
}

// Validate returns every violated rule; personal holds name/email fragments.
func (p *PasswordPolicy) Validate(ctx context.Context, password string, personal ...string) []PolicyViolation {
	var out []PolicyViolation
	add := func(rule, msg string) { out = append(out, PolicyViolation{Rule: rule, Message: msg}) }
	if len([]rune(password)) < p.MinLength {
		add("length", fmt.Sprintf("Use at least %d characters.", p.MinLength))
	}
	if len(password) > 128 {
		add("length", "Use at most 128 characters.")
	}
	if missing := missingClasses(password); missing != "" {
		add("complexity", "Add "+missing+".")
	}
	if hasRepeatRun(password, 4) {
		add("pattern", "Avoid repeating the same character 4 or more times.")
	}
	if containsPersonal(password, personal) {
		add("personal", "Do not include your name or email in the password.")
	}
	if p.isBreached(ctx, password) {
		add("breached", "This password appears in known breach or common-password lists.")
	}
	return out
}

func missingClasses(pw string) string {
	var upper, lower, digit, symbol bool
	for _, r := range pw {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		default:
			symbol = true
		}
	}
	var need []string
	for name, ok := range map[string]bool{"an uppercase letter": upper, "a lowercase letter": lower, "a number": digit, "a symbol": symbol} {
		if !ok {
			need = append(need, name)
		}
	}
	return strings.Join(need, ", ")
}

func hasRepeatRun(pw string, n int) bool {
	run, prev := 0, rune(0)
	for _, r := range pw {
		if r == prev {
			run++
		} else {
			run, prev = 1, r
		}
		if run >= n {
			return true
		}
	}
	return false
}

func containsPersonal(pw string, personal []string) bool {
	lower := strings.ToLower(pw)
	for _, raw := range personal {
		for _, part := range strings.FieldsFunc(strings.ToLower(raw), func(r rune) bool {
			return r == '@' || r == '.' || r == ' ' || r == '_' || r == '-'
		}) {
			if len(part) >= 4 && strings.Contains(lower, part) {
				return true
			}
		}
	}
	return false
}

func (p *PasswordPolicy) isBreached(ctx context.Context, pw string) bool {
	if _, ok := commonPasswords[strings.ToLower(pw)]; ok {
		return true
	}
	if p.BreachCheck != "hibp" {
		return false
	}
	return p.hibpContains(ctx, pw)
}

// hibpContains uses the k-anonymity range API: only 5 hex chars leave the server.
func (p *PasswordPolicy) hibpContains(ctx context.Context, pw string) bool {
	sum := sha1.Sum([]byte(pw)) //nolint:gosec // required by HIBP protocol
	hash := strings.ToUpper(hex.EncodeToString(sum[:]))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.pwnedpasswords.com/range/"+hash[:5], nil)
	if err != nil {
		return false
	}
	req.Header.Set("Add-Padding", "true")
	res, err := p.client.Do(req)
	if err != nil {
		return false // fail open: the local list still applies
	}
	defer res.Body.Close()
	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		suffix, count, _ := strings.Cut(scanner.Text(), ":")
		if suffix == hash[5:] && strings.TrimSpace(count) != "0" {
			return true
		}
	}
	return false
}
