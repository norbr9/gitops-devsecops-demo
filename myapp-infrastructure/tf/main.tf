provider "aws" {
  allowed_account_ids = [var.aws_account]
  region              = var.aws_region
  default_tags {
    tags = {
      environment = var.environment
      project     = local.project_name
      team        = local.team
    }
  }
}