package security

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDevelopmentPasswordPolicy(t *testing.T) {
	for _, env := range []string{"dev", "development"} {
		p := NewPasswordValidatorForEnvironment(env)
		for _, password := range []string{"a", "tesxt1234!"} {
			if err := p.Validate(password, "testuser", "test@example.com"); err != nil {
				t.Fatalf("%s should accept development password: %v", env, err)
			}
		}
		for _, password := range []string{"", strings.Repeat("a", 73)} {
			if err := p.Validate(password, "testuser", "test@example.com"); err == nil {
				t.Fatal("expected unusable password to be rejected")
			}
		}
	}
}

func TestProductionPolicyIsDefault(t *testing.T) {
	for _, env := range []string{"", "production", "prod", "unknown"} {
		if NewPasswordValidatorForEnvironment(env).development {
			t.Fatalf("%q must enforce production policy", env)
		}
		p := NewPasswordValidatorForEnvironment(env)
		p.client = &http.Client{Transport: breachCheckStub{}}
		err := p.Validate("tesxt1234!", "testuser", "test@example.com")
		if err == nil || !strings.Contains(err.Error(), "12 characters") {
			t.Fatalf("%q must reject short passwords: %v", env, err)
		}
	}
	if NewPasswordValidator().development {
		t.Fatal("default validator must enforce production policy")
	}
}

type breachCheckStub struct{}

func (breachCheckStub) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
}
