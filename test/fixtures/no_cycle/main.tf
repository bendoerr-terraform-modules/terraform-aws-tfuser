# Plan-only fixture: never applied. A caller's KMS key whose key policy grants the module's
# apply role, passed back in as the backend S3 policy's key (a state bucket key the apply role may
# use). The module must not make its apply role depend on that key, or this plans as a cycle.
# (A key granting the BACKEND role cycles through var.backend_role regardless; out of scope.)
data "aws_caller_identity" "current" {}

data "aws_iam_policy_document" "key" {
  statement {
    actions   = ["kms:*"]
    resources = ["*"]
    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.current.account_id}:root"]
    }
  }
  statement {
    actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
    resources = ["*"]
    principals {
      type        = "AWS"
      identifiers = [module.tfuser.apply_role_arn]
    }
  }
}

resource "aws_kms_key" "state" {
  description = "fixture"
  policy      = data.aws_iam_policy_document.key.json
}

module "tfuser" {
  source  = "../../.."
  context = module.context.shared

  backend_user = { create = true, pgp_key = "keybase:bendoerr" }
  backend_role = {
    create = true
    s3_policy = {
      create     = true
      bucket_arn = "arn:aws:s3:::fixture-state-bucket"
      kms_key    = aws_kms_key.state.arn
    }
  }

  apply_user = { create = true, pgp_key = "keybase:bendoerr" }
  apply_role = { create = true, s3 = true }
}
