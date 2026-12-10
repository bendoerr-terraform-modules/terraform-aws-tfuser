data "aws_caller_identity" "current" {}

# Exercises the policy size guards and the apply_3 gate (#210): backup and cloudwatch live in
# apply_3 and are set here WITHOUT cloudfront. budgets and sns give apply_1 and apply_2 one
# statement each, so neither is created empty. The extra assume statement grows the trust policy.
module "tfuser" {
  source  = "../.."
  context = module.context.shared

  trust_policy_max_chars = var.trust_policy_max_chars

  apply_user = {
    create  = true,
    pgp_key = "keybase:bendoerr"
  }

  apply_role = {
    create     = true
    backup     = true
    cloudwatch = true
    cloudfront = false
    budgets    = true
    sns        = true

    extra_assume_statements = [{
      actions = ["sts:AssumeRole"]
      principals = {
        type        = "Service"
        identifiers = ["ec2.amazonaws.com"]
      }
      conditions = [{
        test     = "StringEquals"
        variable = "aws:SourceAccount"
        values   = [data.aws_caller_identity.current.account_id]
      }]
    }]
  }
}
