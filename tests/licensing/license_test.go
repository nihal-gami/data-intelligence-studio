package licensing_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/nihalgami/slm-api-validation/auth"
	"github.com/nihalgami/slm-api-validation/config"
)

var _ = Describe("License Management API", func() {

	var (
		client  *http.Client
		cfg     *config.Config
		baseURL string
	)

	BeforeEach(func() {
		cfg = config.Load()
		client = auth.NewNTLMClient(cfg)
		baseURL = cfg.BaseURL
	})

	// -----------------------------------------------------------------------
	Describe("GET /api/license/info", func() {

		Context("when authenticated with valid NTLM credentials", func() {
			It("should return 200 and a valid license info payload", func() {
				req, err := auth.NewRequestWithNTLM("GET", baseURL+"/api/license/info", cfg)
				Expect(err).NotTo(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				body, _ := io.ReadAll(resp.Body)
				var payload map[string]interface{}
				Expect(json.Unmarshal(body, &payload)).To(Succeed())

				Expect(payload).To(HaveKey("licenseKey"))
				Expect(payload).To(HaveKey("status"))
				Expect(payload).To(HaveKey("expiresAt"))
			})
		})

		Context("when called without authentication", func() {
			It("should return 401 Unauthorized", func() {
				req, _ := http.NewRequest("GET", baseURL+"/api/license/info", nil)
				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				Expect(resp.StatusCode).To(Equal(http.StatusUnauthorized))
			})
		})
	})

	// -----------------------------------------------------------------------
	Describe("POST /api/license/activate", func() {

		Context("when a valid license key is submitted", func() {
			It("should return 200 and activate the license", func() {
				body := strings.NewReader(`{"licenseKey": "VALID-KEY-1234-ABCD"}`)
				req, err := auth.NewRequestWithNTLM("POST", baseURL+"/api/license/activate", cfg)
				Expect(err).NotTo(HaveOccurred())
				req.Body = io.NopCloser(body)
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				fmt.Println("✅ License activated successfully")
			})
		})

		Context("when an expired license key is submitted", func() {
			It("should return 403 with an expiry error message", func() {
				body := strings.NewReader(`{"licenseKey": "EXPIRED-KEY-0000"}`)
				req, err := auth.NewRequestWithNTLM("POST", baseURL+"/api/license/activate", cfg)
				Expect(err).NotTo(HaveOccurred())
				req.Body = io.NopCloser(body)
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				Expect(resp.StatusCode).To(Equal(http.StatusForbidden))
				respBody, _ := io.ReadAll(resp.Body)
				Expect(string(respBody)).To(ContainSubstring("expired"))
			})
		})
	})
})
