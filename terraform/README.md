# 🏗️ Terraform — CI Infrastructure Reference

> **Note:** This Terraform configuration did **not** live in this test repository.
> It existed in a **separate org-level infrastructure repository**, maintained by the platform team.
> The files here are kept as a **documentation reference only**.

---

## What This Terraform Did

This was a **one-time setup** that provisioned the private network and ephemeral runner pool used by the SLM API test suite. Once applied, CI pipelines in this test repo simply targeted the `slm-runner` label — no infrastructure provisioning happened per pipeline run.

---

## Resources Provisioned

### `modules/vpc` — Private Network

Provisioned a private VPC with:
- A dedicated **private subnet** (no public internet exposure)
- A **security group** allowing inbound traffic only on port `8080` (SLM API port) from the runner CIDR
- DNS hostnames enabled for internal name resolution

The VPC gave the test runners VPN-equivalent access to the SLM desktop application, which required an internal network to operate.

### `modules/slm-vm` — Ephemeral Windows Spot VM Runner

Provisioned **Windows Spot VMs** as GitHub Actions self-hosted runners:

| Setting | Detail |
|---|---|
| OS | Windows Server (company-approved AMI) |
| Pricing | **Spot instances** — significant cost reduction vs on-demand |
| Lifecycle | **Ephemeral** — each VM self-registers, handles one job, self-terminates |
| Runner label | `[self-hosted, windows, slm-runner]` |
| Bootstrap | PowerShell `user_data` — installs SLM app, starts the service, registers runner |

**Why ephemeral?**
- Guaranteed clean environment for every test run
- No state leaks between runs
- Spot termination handled gracefully — GitHub Actions re-queues the job

---

## Module Structure

```
terraform/
├── main.tf          # Root config — wires modules, provider, remote state backend
├── variables.tf     # Input variables (region, AMI, VPC CIDRs, credentials)
├── outputs.tf       # Outputs (VM private IP, VPC ID)
└── modules/
    ├── vpc/         # VPC, subnet, security group
    │   ├── main.tf
    │   ├── variables.tf
    │   └── outputs.tf
    └── slm-vm/      # Spot VM, runner bootstrap, IAM
        ├── main.tf
        ├── variables.tf
        └── outputs.tf
```

---

## Key Design Decisions

- **Spot VMs** — used to keep CI infrastructure costs low; acceptable since test jobs are retryable
- **Ephemeral runner pattern** — one job per VM, then self-destruct; eliminates environment pollution
- **Remote state** — Terraform state stored in S3 (org-managed bucket) to avoid conflicts on concurrent runs
- **Private subnet only** — SLM app not reachable from public internet; only the runner VM inside the VPC can call it
- **Sensitive variables** — `ntlm_password`, `slm_installer_url` etc. marked `sensitive = true` in Terraform; passed via GitHub Actions Secrets as `TF_VAR_*`

---

## How It Related to the CI Pipeline

The org infra repo ran Terraform **once** (or on infra changes). After that, the runner pool was always ready. The test repo's GitHub Actions workflow (`slm-api-tests.yml`) simply:

1. Targeted `runs-on: [self-hosted, windows, slm-runner]`
2. An ephemeral Spot VM from the pool picked up the job
3. Ran the Ginkgo test suite
4. Uploaded results to GitHub
5. VM self-terminated