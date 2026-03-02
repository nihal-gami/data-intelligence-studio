package tests_test

import (
	"fmt"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/nihalgami/slm-api-validation/auth"
	"github.com/nihalgami/slm-api-validation/config"
)

// Cfg is the shared config available to all test packages in the suite.
var Cfg *config.Config

func TestSLMAPISuite(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "SLM API Validation Suite")
}

var _ = BeforeSuite(func() {
	Cfg = config.Load()

	fmt.Printf("⏳  Waiting for SLM app at %s ...\n", Cfg.BaseURL)
	ready := auth.WaitForAppReady(Cfg, 15) // up to 30s (15 attempts × 2s)
	Expect(ready).To(BeTrue(), "SLM desktop app did not become ready in time")
	fmt.Println("✅  SLM app is ready. Starting tests.")
})

var _ = AfterSuite(func() {
	fmt.Println("🏁  All tests complete.")
})
