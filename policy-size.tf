# Size guards for every policy this module writes (#211, #212).
#
# IAM quotas (docs.aws.amazon.com/IAM/latest/UserGuide/reference_iam-quotas.html):
#   customer managed policy  6,144 characters, cannot be increased
#   role trust policy        2,048 characters by default, adjustable to 8,192 (per account)
# and "IAM doesn't count white space when calculating the size of a policy", so the measure is the
# character count of the minified document. Terraform's jsonencode escapes <, > and & as
# \u003c-style escapes, so a document containing them measures long. For non-ASCII the measure is an
# estimate: length() counts grapheme clusters, and how IAM counts them is not documented.
#
# Each document gets its OWN local, and each precondition reads only its own. Terraform tracks
# dependencies per local, not per map key, so a precondition reading one shared map would make every
# guarded resource depend on every document. The backend documents read caller-supplied KMS, table
# and bucket ARNs; a caller whose KMS key policy grants the apply role and is passed in as a backend
# key would then plan as a cycle (test/fixtures/no_cycle).
#
# policy_chars (the output) merges them. Its KEYS depend only on known inputs (the same expressions
# as each resource's count), so an unknown entry (a new user's ARN makes its trust policy unknown at
# plan) stays unknown alone. Do not build it with try() or a null filter: either makes the whole map
# unknown.
locals {
  managed_policy_max_chars = 6144

  chars_apply_1 = length(jsonencode(jsondecode(data.aws_iam_policy_document.apply_1.json)))
  chars_apply_2 = length(jsonencode(jsondecode(data.aws_iam_policy_document.apply_2.json)))
  chars_apply_3 = length(jsonencode(jsondecode(data.aws_iam_policy_document.apply_3.json)))

  chars_apply_trust = var.apply_role.create ? length(jsonencode(jsondecode(
    data.aws_iam_policy_document.apply_assume_role[0].json
  ))) : null
  chars_backend_trust = var.backend_role.create ? length(jsonencode(jsondecode(
    data.aws_iam_policy_document.backend_assume_role[0].json
  ))) : null
  chars_backend_dynamodb_rw = var.backend_role.dynamodb_policy.create ? length(jsonencode(jsondecode(
    data.aws_iam_policy_document.backend_dynamodb_rw[0].json
  ))) : null
  chars_backend_s3_rw = var.backend_role.s3_policy.create ? length(jsonencode(jsondecode(
    data.aws_iam_policy_document.backend_s3_rw[0].json
  ))) : null

  policy_chars = merge(
    { apply_1 = local.chars_apply_1, apply_2 = local.chars_apply_2 },
    local.apply_3_enabled ? { apply_3 = local.chars_apply_3 } : {},
    var.apply_role.create ? { apply_trust = local.chars_apply_trust } : {},
    var.backend_role.create ? { backend_trust = local.chars_backend_trust } : {},
    var.backend_role.dynamodb_policy.create ? { backend_dynamodb_rw = local.chars_backend_dynamodb_rw } : {},
    var.backend_role.s3_policy.create ? { backend_s3_rw = local.chars_backend_s3_rw } : {},
  )
}
