terraform {
  backend "s3" {
    bucket  = "devsecops-demo2026-tf-state"
    key     = "myapp"
    region  = "eu-north-1"
    encrypt = true
  }

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.0.0"
    }
  }
}