resource "aws_cloudwatch_log_group" "lambda_log_group" {
  name              = "${local.resource_prefix}-log-group"
  retention_in_days = 14
  kms_key_id        = aws_kms_key.lambda_logs_key.arn

}