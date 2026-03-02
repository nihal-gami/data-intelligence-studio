package auth

import (
	"net/http"
	"time"

	"github.com/Azure/go-ntlmssp"
	"github.com/nihalgami/slm-api-validation/config"
)

// NewNTLMClient returns an *http.Client pre-configured with NTLM authentication.
// The client wraps the standard transport with the go-ntlmssp Negotiator,
// which handles the three-way NTLM handshake transparently.
func NewNTLMClient(cfg *config.Config) *http.Client {
	transport := ntlmssp.Negotiator{
		RoundTripper: &http.Transport{
			// Keep connections alive — required for NTLM multi-step handshake
			DisableKeepAlives: false,
		},
	}

	return &http.Client{
		Transport: transport,
		Timeout:   cfg.HTTPTimeout,
	}
}

// NewRequestWithNTLM creates an HTTP request with NTLM basic-auth credentials attached.
// The NTLM negotiator will upgrade these to a full NTLM token exchange on first use.
func NewRequestWithNTLM(method, url string, cfg *config.Config) (*http.Request, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}
	// Format: DOMAIN\username (the ntlmssp library parses this)
	req.SetBasicAuth(cfg.NTLMDomain+`\`+cfg.NTLMUsername, cfg.NTLMPassword)
	return req, nil
}

// WaitForAppReady polls the health endpoint until the desktop app is responsive.
// This is useful in BeforeSuite to avoid flaky tests on app startup.
func WaitForAppReady(cfg *config.Config, maxAttempts int) bool {
	client := NewNTLMClient(cfg)
	for i := 0; i < maxAttempts; i++ {
		req, _ := NewRequestWithNTLM("GET", cfg.BaseURL+"/api/health", cfg)
		resp, err := client.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			return true
		}
		time.Sleep(2 * time.Second)
	}
	return false
}
