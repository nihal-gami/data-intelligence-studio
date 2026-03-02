package compliance_test

import (
	"encoding/json"
	"io"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/nihalgami/slm-api-validation/auth"
	"github.com/nihalgami/slm-api-validation/config"
)

var _ = Describe("Compliance API", func() {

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
	Describe("GET /api/compliance/check", func() {

		Context("when the system is in a compliant state", func() {
			It("should return 200 with compliant=true", func() {
				req, err := auth.NewRequestWithNTLM("GET", baseURL+"/api/compliance/check", cfg)
				Expect(err).NotTo(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				body, _ := io.ReadAll(resp.Body)
				var payload map[string]interface{}
				Expect(json.Unmarshal(body, &payload)).To(Succeed())
				Expect(payload["compliant"]).To(BeTrue())
			})
		})
	})

	// -----------------------------------------------------------------------
	Describe("POST /api/compliance/report", func() {

		Context("when a report generation is triggered", func() {
			It("should return 201 and a report ID", func() {
				req, err := auth.NewRequestWithNTLM("POST", baseURL+"/api/compliance/report", cfg)
				Expect(err).NotTo(HaveOccurred())
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				Expect(resp.StatusCode).To(Equal(http.StatusCreated))

				body, _ := io.ReadAll(resp.Body)
				var payload map[string]interface{}
				Expect(json.Unmarshal(body, &payload)).To(Succeed())
				Expect(payload).To(HaveKey("reportId"))
			})
		})
	})
})
