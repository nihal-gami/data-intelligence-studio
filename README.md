# 🧪 Data Intelligence Studio (DIS) — API Validation Suite

> **Software Lifecycle Management (SLM) API Test Framework for Data Intelligence Studio**
> Written in **Go** using **Ginkgo / Gomega**, with **Azure NTLM** authentication for a Windows-based desktop executable.

---

## 📌 Project Overview

This repository contains the **API validation suite** for the **Data Intelligence Studio (DIS)** desktop application — a Windows `.exe` that manages the complete **Software Lifecycle Management (SLM)** workflow. The goal was to validate that all exposed HTTP/REST APIs behave correctly across the full software lifecycle: from installation and licensing through to updates and decommissioning.

The desktop application exposed a local or network-facing API layer, and this test suite validated those endpoints end-to-end.

---

## 🛠️ Tech Stack

| Layer | Technology |
|---|---|
| Language | [Go (Golang)](https://go.dev/) |
| Test Framework | [Ginkgo](https://onsi.github.io/ginkgo/) (BDD-style) |
| Assertions | [Gomega](https://onsi.github.io/gomega/) |
| Authentication | **Azure NTLM** (Windows Integrated Auth) |
| Target App | Data Intelligence Studio (DIS) — Windows Desktop Executable (`.exe`) |
| Domain | Software Lifecycle Management (SLM) |
| CI/CD | **GitHub Actions** (workflow-driven test runs) |
| Infrastructure as Code | **Terraform** (modules for VM + VPC provisioning) |
| Test Environment | **Company-hosted Windows VMs** (self-hosted / provisioned) |
| Network | **VPC** (private network — app required VPN-level access) |

---

## 🔐 Authentication — Azure NTLM

The desktop application was a **Windows-native executable** that leveraged **NTLM (NT LAN Manager)** authentication, integrated with **Azure Active Directory** via domain trust. API calls required valid NTLM handshake headers.

### How NTLM auth was handled in tests:

```go
// Example: NTLM-authenticated HTTP client
import "github.com/Azure/go-ntlmssp"

transport := ntlmssp.Negotiator{
    RoundTripper: &http.Transport{},
}

client := &http.Client{
    Transport: transport,
}

req, _ := http.NewRequest("GET", "http://localhost:8080/api/slm/status", nil)
req.SetBasicAuth("DOMAIN\\username", "password")

resp, err := client.Do(req)
```

- Credentials were sourced from **environment variables** or a **secrets vault** (never hardcoded).
- NTLM library used: [`github.com/Azure/go-ntlmssp`](https://github.com/Azure/go-ntlmssp)

---

## 🧩 Software Lifecycle Management — API Domains Validated

The SLM application managed the complete software lifecycle. The following API categories were covered:

| # | Lifecycle Stage | API Category | Example Endpoints |
|---|---|---|---|
| 1 | 📦 Installation | Software Install APIs | `POST /api/install`, `GET /api/install/status` |
| 2 | 🔑 Licensing | License Management APIs | `POST /api/license/activate`, `GET /api/license/info` |
| 3 | ✅ Compliance | Policy & Compliance APIs | `GET /api/compliance/check`, `POST /api/compliance/report` |
| 4 | 🔄 Updates | Software Update APIs | `GET /api/updates/available`, `POST /api/updates/apply` |
| 5 | 📊 Inventory | Asset Inventory APIs | `GET /api/inventory/list`, `POST /api/inventory/register` |
| 6 | 🗑️ Decommission | Uninstall/Retire APIs | `DELETE /api/software/{id}`, `POST /api/decommission` |

---

## 🗂️ Repository Structure

```
dis/
├── README.md                          # This file — project documentation
├── go.mod                             # Go module definition
├── go.sum                             # Dependency lock file
│
├── .github/
│   └── workflows/
│       └── slm-api-tests.yml          # GitHub Actions CI pipeline
│
├── terraform/
│   ├── main.tf                        # Root Terraform config — wires modules together
│   ├── variables.tf                   # Input variables (region, VM size, VPC CIDR, etc.)
│   ├── outputs.tf                     # Outputs (VM IPs, VPC IDs exported for tests)
│   └── modules/
│       ├── vpc/                       # VPC module — private network for test VMs
│       │   ├── main.tf
│       │   ├── variables.tf
│       │   └── outputs.tf
│       └── slm-vm/                    # VM module — company-hosted Windows test machine
│           ├── main.tf
│           ├── variables.tf
│           └── outputs.tf
│
├── config/
│   └── config.go                      # Environment config, base URLs, credentials
│
├── auth/
│   └── ntlm_client.go                 # NTLM-authenticated HTTP client setup
│
├── tests/
│   ├── suite_test.go                  # Ginkgo test suite bootstrap
│   │
│   ├── installation/
│   │   └── install_test.go            # Install API validations
│   │
│   ├── licensing/
│   │   └── license_test.go            # License activate/deactivate validations
│   │
│   ├── compliance/
│   │   └── compliance_test.go         # Compliance check validations
│   │
│   ├── updates/
│   │   └── updates_test.go            # Update discovery & apply validations
│   │
│   ├── inventory/
│   │   └── inventory_test.go          # Asset inventory validations
│   │
│   └── decommission/
│       └── decommission_test.go       # Retire / uninstall validations
│
├── helpers/
│   ├── http_helpers.go                # Common HTTP request helpers
│   └── assertions.go                  # Custom Gomega matchers
│
└── .env.example                       # Template for environment variables
```

---

## ⚙️ Setup & Prerequisites

### 1. Prerequisites

- Go `1.21+` installed
- Access to the SLM desktop app running (locally or on a Windows VM/machine)
- Valid **Windows domain credentials** with access to the app's API
- `ginkgo` CLI installed:

```bash
go install github.com/onsi/ginkgo/v2/ginkgo@latest
```

### 2. Clone & Install Dependencies

```bash
git clone <repo-url>
cd dis
go mod tidy
```

### 3. Configure Environment

Copy and fill in the environment file:

```bash
cp .env.example .env
```

```env
# .env
SLM_BASE_URL=http://<desktop-app-host>:8080
NTLM_DOMAIN=YOURDOMAIN
NTLM_USERNAME=your_service_account
NTLM_PASSWORD=your_password
```

> ⚠️ **Never commit `.env` to version control.** It is listed in `.gitignore`.

---

## 🚀 Running the Tests

### Run all tests

```bash
ginkgo -r ./tests/...
```

### Run a specific lifecycle stage

```bash
# Licensing tests only
ginkgo ./tests/licensing/

# Compliance tests only
ginkgo ./tests/compliance/
```

### Run with verbose output

```bash
ginkgo -v -r ./tests/...
```

### Run with parallel workers

```bash
ginkgo -p -r ./tests/...
```

### Generate an HTML report

```bash
ginkgo -r --output-dir=./reports --json-report=report.json ./tests/...
```

---

## ✍️ Test Structure (Ginkgo BDD Style)

Tests follow Ginkgo's **Describe / Context / It** pattern for readability:

```go
// tests/licensing/license_test.go
package licensing_test

import (
    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
    "yourmodule/auth"
)

var _ = Describe("License Management API", func() {

    var client *http.Client

    BeforeEach(func() {
        client = auth.NewNTLMClient()
    })

    Describe("POST /api/license/activate", func() {

        Context("when valid license key is provided", func() {
            It("should return 200 and activate the license", func() {
                resp, err := client.Post(baseURL+"/api/license/activate", ...)
                Expect(err).NotTo(HaveOccurred())
                Expect(resp.StatusCode).To(Equal(200))
            })
        })

        Context("when an expired license key is provided", func() {
            It("should return 403 with license expired message", func() {
                // ...
                Expect(resp.StatusCode).To(Equal(403))
            })
        })
    })
})
```

---

## 🔍 Key Validation Patterns

- **Status code assertions** — Every endpoint validated for expected HTTP codes (200, 201, 400, 403, 404, 500).
- **Response body schema validation** — JSON response fields and types validated using Gomega matchers.
- **NTLM auth failures** — Tests covering unauthenticated requests returning `401 Unauthorized`.
- **Idempotency checks** — POST/DELETE endpoints tested for predictable repeated-call behavior.
- **Error message validation** — Specific error payload structures asserted.

---

## 🏗️ Infrastructure & CI/CD

Because the SLM desktop application required **VPN-level network access**, tests could not run on standard GitHub-hosted runners.

The infrastructure was managed in a **separate org-level Terraform repository**, maintained by the platform team as a one-time setup. See [`terraform/README.md`](terraform/README.md) for the full infra breakdown.

### How Tests Ran

- Org-level Terraform provisioned a **private VPC** + a pool of **ephemeral Windows Spot VMs** registered as GitHub Actions self-hosted runners (label: `slm-runner`)
- Each Spot VM picked up **one job**, ran it, then **self-terminated** — clean environment every run, cost-efficient
- The GitHub Actions workflow (`.github/workflows/slm-api-tests.yml`) required **no Terraform steps** — it simply targeted the runner label and ran the Ginkgo suite

```
  Org Infra Repo (Terraform, one-time)
  ──► VPC + Ephemeral Spot VM pool ──► registered as [self-hosted, windows, slm-runner]
                                                │
                          GitHub Actions dispatches job
                                                │
                    ┌───────────────────────────▼──────────────────────┐
                    │  Ephemeral Spot VM (Windows) — Company VPC        │
                    │  1. Checkout → go mod tidy → ginkgo ./tests/...   │
                    │  2. Tests hit SLM .exe API over private network   │
                    │  3. Upload report → VM self-terminates            │
                    └──────────────────────────────────────────────────┘
```

### Secrets (GitHub Actions)

| Secret | Purpose |
|---|---|
| `NTLM_DOMAIN` | Windows domain name |
| `NTLM_USERNAME` | Service account username |
| `NTLM_PASSWORD` | Service account password |
| `SLM_BASE_URL` | Base URL of the SLM app on the VM |

---

## 📦 Key Dependencies

```
github.com/onsi/ginkgo/v2
github.com/onsi/gomega
github.com/Azure/go-ntlmssp
github.com/joho/godotenv
hashicorp/terraform  >= 1.5
```

---

## 💡 Lessons Learned / Notes

### Authentication
- NTLM auth requires a **three-way handshake** — ensure the HTTP client keeps the connection alive (`DisableKeepAlives: false`).
- Credentials managed via GitHub Secrets; never leaked in logs (Go's `SetBasicAuth` can expose values in verbose HTTP traces — disable in CI).

### Infrastructure
- The SLM app required **VPN-equivalent private network access** — standard GitHub-hosted runners couldn't reach it. Using a VPC with company-hosted runners solved this cleanly.
- Terraform `destroy` step was always run in an `if: always()` block to ensure VMs were torn down even on test failures (cost control).
- Windows AMI bootstrap via `user_data` (PowerShell) had a cold-start delay — `BeforeSuite` polling loop in Ginkgo compensated for this.
- Terraform **state** was stored remotely (S3 / Terraform Cloud) — never local — so concurrent CI runs didn't conflict.

### Testing
- Ginkgo's `--flake-attempts` flag was useful for tests that occasionally flaked due to the VM app's warm-up time.
- Used `BeforeSuite` to poll the `/api/health` endpoint until the SLM app was fully ready.
- Structured test output with `ginkgo --json-report` was uploaded as a GitHub Actions artifact for post-run analysis.
- Parallel Ginkgo workers (`-p`) required careful test isolation — shared state between specs caused race conditions.

---

## 👤 Author

**Nihal Gami**
*QA / Test Automation Engineer*
March 2026

---

## 📄 License

This project is for internal documentation and reference purposes.
