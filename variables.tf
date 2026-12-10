variable "context" {
  type = object({
    attributes     = list(string)
    dns_namespace  = string
    environment    = string
    instance       = string
    instance_short = string
    namespace      = string
    region         = string
    region_short   = string
    role           = string
    role_short     = string
    project        = string
    tags           = map(string)
  })
  description = "Shared Context from Ben's terraform-null-context"
}

variable "backend_user" {
  type = object({
    create        = bool
    name          = optional(string) # req, if create is false or invalid
    force_destroy = optional(bool)   # opt
    pgp_key       = optional(string) # req if create is true or invalid
  })
  default = {
    create = false
  }
  nullable = false

  # TODO Validation

}

variable "backend_role" {
  type = object({
    create = bool
    arn    = optional(string) # opt, if create is false

    extra_assume_statements = optional(list(object({
      actions = list(string)
      principals = object({
        type        = string
        identifiers = list(string)
      })
      conditions = optional(list(object({
        test     = string
        variable = string
        values   = list(string)
      })))
    })))

    dynamodb_policy = optional(object({
      create     = bool
      policy_arn = optional(string) # req, if create is false or invalid
      table_arn  = optional(string) # req, if create is true or invalid
      kms_key    = optional(string) # opt, if create is true or invalid
    }), { create = false })

    s3_policy = optional(object({
      create     = bool
      policy_arn = optional(string) # req, if create is false or invalid
      bucket_arn = optional(string) # req, if create is true or invalid
      kms_key    = optional(string) # opt, if create is true or invalid
    }), { create = false })
  })
  default = {
    create = false
  }
  nullable = false

  # TODO Validation
}

variable "apply_user" {
  type = object({
    create        = bool
    name          = optional(string) # req, if create is false or invalid
    force_destroy = optional(bool)   # opt
    pgp_key       = optional(string) # req if create is true or invalid
  })
}

variable "apply_role" {
  type = object({
    create = bool
    arn    = optional(string) # req, if create is false

    extra_assume_statements = optional(list(object({
      actions = list(string)
      principals = object({
        type        = string
        identifiers = list(string)
      })
      conditions = optional(list(object({
        test     = string
        variable = string
        values   = list(string)
      })))
    })))

    acm            = optional(bool, false)
    apigateway     = optional(bool, false)
    backup         = optional(bool, false)
    budgets        = optional(bool, false)
    cloudfront     = optional(bool, false)
    cloudwatch     = optional(bool, false)
    cognito        = optional(bool, false)
    dynamodb       = optional(bool, false)
    ec2_account    = optional(bool, false)
    ec2_networking = optional(bool, false)
    ec2_tags       = optional(bool, false)
    ecs            = optional(bool, false)
    efs            = optional(bool, false)
    iam            = optional(bool, false)
    kms            = optional(bool, false)
    lambda         = optional(bool, false)
    logs           = optional(bool, false)
    route53        = optional(bool, false)
    s3             = optional(bool, false)
    sns            = optional(bool, false)
    ssm_params     = optional(bool, false)
  })
}

variable "trust_policy_max_chars" {
  description = "Size limit, in characters, checked against the apply and backend roles' trust policies. AWS's quota is per account: 2,048 by default, adjustable to 8,192. Raise this only if the account's quota has been raised."
  type        = number
  default     = 2048
  nullable    = false

  validation {
    condition     = var.trust_policy_max_chars > 0 && var.trust_policy_max_chars <= 8192
    error_message = "trust_policy_max_chars must be between 1 and 8192, the most AWS allows a trust policy quota to be raised to."
  }
}
