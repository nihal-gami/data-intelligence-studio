variable "aws_region" {
  description = "AWS region to deploy test infrastructure in."
  type        = string
  default     = "us-east-1"
}

variable "environment" {
  description = "Environment tag applied to all resources."
  type        = string
  default     = "ci"
}

variable "vpc_cidr" {
  description = "CIDR block for the test VPC."
  type        = string
  default     = "10.10.0.0/16"
}

variable "subnet_cidr" {
  description = "CIDR block for the private subnet inside the VPC."
  type        = string
  default     = "10.10.1.0/24"
}

variable "runner_cidr" {
  description = "CIDR of the GitHub Actions runner — allowed to call the SLM API."
  type        = string
  # Set this to the IP range of your self-hosted runner pool
}

variable "windows_ami_id" {
  description = "AMI ID of the company-approved Windows Server image."
  type        = string
  # Example: ami-0abcdef1234567890 (Windows Server 2019 with SLM pre-requisites)
}

variable "instance_type" {
  description = "EC2 instance type for the Windows VM running SLM."
  type        = string
  default     = "t3.medium"
}

variable "slm_installer_url" {
  description = "URL of the SLM .exe installer on the internal artifact store."
  type        = string
  sensitive   = true
}

variable "ntlm_username" {
  description = "Service account username for NTLM auth (injected from CI secrets)."
  type        = string
  sensitive   = true
}

variable "ntlm_password" {
  description = "Service account password for NTLM auth (injected from CI secrets)."
  type        = string
  sensitive   = true
}
