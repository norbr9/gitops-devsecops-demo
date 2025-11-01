locals {
  project_name = "myapp"
  team         = "devsecops"


  ecr_registry     = "138410486277.dkr.ecr.eu-north-1.amazonaws.com/devsecopsdemo2026"
  lambda_image_uri = "${local.ecr_registry}:${var.release_version}"

  resource_prefix = "${local.project_name}-${var.environment}"
  lambda_timeout  = 900
}