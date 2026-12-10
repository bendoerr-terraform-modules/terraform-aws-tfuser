output "policy_chars" {
  description = "Passthrough of the module's measured policy sizes."
  value       = module.tfuser.policy_chars
}

output "apply_role_name" {
  description = "Passthrough of the apply role's name."
  value       = module.tfuser.apply_role_name
}
