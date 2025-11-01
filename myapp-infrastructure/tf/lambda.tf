resource "aws_lambda_function" "myapp" {
  function_name = "${local.resource_prefix}-lambda"
  package_type  = "Image"
  image_uri     = local.lambda_image_uri
  role          = aws_iam_role.lambda.arn


  image_config {
    entry_point = ["/main"]
  }

  memory_size = 1024
  timeout     = local.lambda_timeout

  logging_config {
    log_format = "JSON"
    log_group  = aws_cloudwatch_log_group.lambda_log_group.name
  }
}

resource "aws_lambda_function_url" "myapp" {
  function_name      = aws_lambda_function.myapp.function_name
  authorization_type = "AWS_IAM"
}