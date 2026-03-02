# ============================================================
# Root Terraform Configuration
#
# NOTE: This Terraform config did NOT live in this test repo.
# It was maintained in a SEPARATE org-level infrastructure repo
# owned by the platform/DevOps team.
#
# It was a ONE-TIME setup that provisioned:
#   - A VPC with the required private subnet
#   - Ephemeral SPOT Windows VMs registered as GitHub Actions
#     self-hosted runners (label: slm-runner)
#
# Each runner VM is ephemeral — it registers with GitHub,
# picks up one job, runs it, then self-terminates.
# Spot VMs were used to keep infrastructure costs low.
#
# This file is kept here for DOCUMENTATION REFERENCE only.
# ============================================================

terraform {
  required_version = ">= 1.5.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  # Remote state — prevents conflicts on concurrent CI runs
  backend "s3" {
    bucket = "company-terraform-state"
    key    = "slm-api-tests/terraform.tfstate"
    region = "us-east-1"
  }
}

provider "aws" {
  region = var.aws_region
}

# -----------------------------------------------------------------------
# Module: VPC — private network that gives tests VPN-equivalent access
# -----------------------------------------------------------------------
module "vpc" {
  source      = "./modules/vpc"
  vpc_cidr    = var.vpc_cidr
  subnet_cidr = var.subnet_cidr
  runner_cidr = var.runner_cidr
  environment = var.environment
}

# -----------------------------------------------------------------------
# Module: SLM VM — Windows machine running the SLM .exe under test
# -----------------------------------------------------------------------
module "slm_vm" {
  source              = "./modules/slm-vm"
  windows_ami_id      = var.windows_ami_id
  instance_type       = var.instance_type
  subnet_id           = module.vpc.private_subnet_id
  security_group_id   = module.vpc.slm_security_group_id
  slm_installer_url   = var.slm_installer_url
  ntlm_username       = var.ntlm_username
  ntlm_password       = var.ntlm_password
  environment         = var.environment
}
