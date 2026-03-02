output "slm_vm_private_ip" {
  description = "Private IP of the Windows VM running the SLM app."
  value       = module.slm_vm.slm_vm_private_ip
}

output "slm_api_url" {
  description = "Base URL for the SLM API (used as SLM_BASE_URL in tests)."
  value       = "http://${module.slm_vm.slm_vm_private_ip}:8080"
}

output "vpc_id" {
  description = "ID of the provisioned VPC."
  value       = module.vpc.vpc_id
}
