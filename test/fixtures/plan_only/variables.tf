variable "all_flags" {
  description = "Turn on every apply_role capability flag."
  type        = bool
  default     = false
}

variable "backup" {
  description = "apply_role.backup"
  type        = bool
  default     = false
}

variable "cloudfront" {
  description = "apply_role.cloudfront"
  type        = bool
  default     = false
}

variable "cloudwatch" {
  description = "apply_role.cloudwatch"
  type        = bool
  default     = false
}
