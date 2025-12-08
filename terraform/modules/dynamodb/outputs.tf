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
