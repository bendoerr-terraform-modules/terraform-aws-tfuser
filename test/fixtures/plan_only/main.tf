# Plan-only fixture: never applied. Drives apply_role's flags from variables so tests can
# check which resources a flag combination plans.
module "tfuser" {
  source  = "../../.."
  context = module.context.shared

  apply_user = {
    create  = true,
    pgp_key = "keybase:bendoerr"
  }

  apply_role = {
    create         = true
    backup         = var.all_flags || var.backup
    cloudfront     = var.all_flags || var.cloudfront
    cloudwatch     = var.all_flags || var.cloudwatch
    acm            = var.all_flags
    apigateway     = var.all_flags
    budgets        = var.all_flags
    cognito        = var.all_flags
    dynamodb       = var.all_flags
    ec2_account    = var.all_flags
    ec2_networking = var.all_flags
    ec2_tags       = var.all_flags
    ecs            = var.all_flags
    efs            = var.all_flags
    iam            = var.all_flags
    kms            = var.all_flags
    lambda         = var.all_flags
    logs           = var.all_flags
    route53        = var.all_flags
    s3             = var.all_flags
    sns            = var.all_flags
    ssm_params     = var.all_flags
  }
}

output "policy_chars" {
  description = "Passthrough of the module's measured policy sizes."
  value       = module.tfuser.policy_chars
}
