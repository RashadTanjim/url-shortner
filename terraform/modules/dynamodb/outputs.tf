output "urls_table_name" {
  value = aws_dynamodb_table.urls.name
}

output "urls_table_arn" {
  value = aws_dynamodb_table.urls.arn
}

output "click_events_table_name" {
  value = aws_dynamodb_table.click_events.name
}

output "click_events_table_arn" {
  value = aws_dynamodb_table.click_events.arn
}

output "api_keys_table_name" {
  value = aws_dynamodb_table.api_keys.name
}

output "api_keys_table_arn" {
  value = aws_dynamodb_table.api_keys.arn
}

output "users_table_name" {
  value = aws_dynamodb_table.users.name
}

output "users_table_arn" {
  value = aws_dynamodb_table.users.arn
}

output "custom_domains_table_name" {
  value = aws_dynamodb_table.custom_domains.name
}

output "custom_domains_table_arn" {
  value = aws_dynamodb_table.custom_domains.arn
}

output "blocked_domains_table_name" {
  value = aws_dynamodb_table.blocked_domains.name
}

output "blocked_domains_table_arn" {
  value = aws_dynamodb_table.blocked_domains.arn
}

output "analytics_exports_table_name" {
  value = aws_dynamodb_table.analytics_exports.name
}

output "analytics_exports_table_arn" {
  value = aws_dynamodb_table.analytics_exports.arn
}

output "workspaces_table_name" {
  value = aws_dynamodb_table.workspaces.name
}

output "workspaces_table_arn" {
  value = aws_dynamodb_table.workspaces.arn
}

output "workspace_members_table_name" {
  value = aws_dynamodb_table.workspace_members.name
}

output "workspace_members_table_arn" {
  value = aws_dynamodb_table.workspace_members.arn
}

output "all_table_arns" {
  value = [
    aws_dynamodb_table.urls.arn,
    aws_dynamodb_table.click_events.arn,
    aws_dynamodb_table.api_keys.arn,
    aws_dynamodb_table.users.arn,
    aws_dynamodb_table.custom_domains.arn,
    aws_dynamodb_table.blocked_domains.arn,
    aws_dynamodb_table.analytics_exports.arn,
    aws_dynamodb_table.workspaces.arn,
    aws_dynamodb_table.workspace_members.arn,
  ]
}
