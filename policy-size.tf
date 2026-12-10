# Size guards for every policy this module writes (#211, #212).
#
# IAM quotas (docs.aws.amazon.com/IAM/latest/UserGuide/reference_iam-quotas.html):
#   customer managed policy  6,144 characters, cannot be increased
#   role trust policy        2,048 characters by default, adjustable to 8,192 (per account)
# and "IAM doesn't count white space when calculating the size of a policy", so the measure is the
# character count of the minified document. Terraform's jsonencode escapes <, > and & as \u003c-style escapes,
# so a document containing them measures long: the guard can refuse early, never pass late.
#
# The map's KEYS depend only on known inputs (the same expressions as each resource's count), so an
# unknown trust policy (a new user's ARN is unknown at plan) leaves its own entry unknown and the
# managed-policy entries known. Do not build this with try() or a null filter: either makes the whole
# map unknown and silently defers every managed-policy check to apply.
locals {
  managed_policy_max_chars = 6144

  policy_chars = merge(
    {
      apply_1 = length(jsonencode(jsondecode(data.aws_iam_policy_document.apply_1.json)))
      apply_2 = length(jsonencode(jsondecode(data.aws_iam_policy_document.apply_2.json)))
    },
    local.apply_3_enabled ? {
      apply_3 = length(jsonencode(jsondecode(data.aws_iam_policy_document.apply_3.json)))
    } : {},
    var.apply_role.create ? {
      apply_trust = length(jsonencode(jsondecode(data.aws_iam_policy_document.apply_assume_role[0].json)))
    } : {},
    var.backend_role.create ? {
      backend_trust = length(jsonencode(jsondecode(data.aws_iam_policy_document.backend_assume_role[0].json)))
    } : {},
    var.backend_role.dynamodb_policy.create ? {
      backend_dynamodb_rw = length(jsonencode(jsondecode(data.aws_iam_policy_document.backend_dynamodb_rw[0].json)))
    } : {},
    var.backend_role.s3_policy.create ? {
      backend_s3_rw = length(jsonencode(jsondecode(data.aws_iam_policy_document.backend_s3_rw[0].json)))
    } : {},
  )
}
