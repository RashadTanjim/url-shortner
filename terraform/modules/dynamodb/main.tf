resource "aws_dynamodb_table" "urls" {
  name           = var.urls_table_name
  billing_mode   = "PROVISIONED"
  hash_key       = "shortCode"
  read_capacity  = var.read_capacity
  write_capacity = var.write_capacity

  attribute {
    name = "shortCode"
    type = "S"
  }

  attribute {
    name = "userId"
    type = "S"
  }

  attribute {
    name = "lookupKey"
    type = "S"
  }

  global_secondary_index {
    name            = var.user_index_name
    hash_key        = "userId"
    projection_type = "ALL"
    read_capacity   = var.read_capacity
    write_capacity  = var.write_capacity
  }

  global_secondary_index {
    name            = var.lookup_index_name
    hash_key        = "lookupKey"
    projection_type = "ALL"
    read_capacity   = var.read_capacity
    write_capacity  = var.write_capacity
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.urls_table_name
  })
}

resource "aws_dynamodb_table" "click_events" {
  name           = var.click_events_table_name
  billing_mode   = "PROVISIONED"
  hash_key       = "shortCode"
  range_key      = "eventKey"
  read_capacity  = var.read_capacity
  write_capacity = var.write_capacity

  attribute {
    name = "shortCode"
    type = "S"
  }

  attribute {
    name = "eventKey"
    type = "S"
  }

  attribute {
    name = "date"
    type = "S"
  }

  global_secondary_index {
    name            = var.date_index_name
    hash_key        = "shortCode"
    range_key       = "date"
    projection_type = "ALL"
    read_capacity   = var.read_capacity
    write_capacity  = var.write_capacity
  }

  ttl {
    attribute_name = "expiresAt"
    enabled        = true
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.click_events_table_name
  })
}

resource "aws_dynamodb_table" "api_keys" {
  name         = var.api_keys_table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "apiKeyId"

  attribute {
    name = "apiKeyId"
    type = "S"
  }

  attribute {
    name = "workspaceId"
    type = "S"
  }

  global_secondary_index {
    name            = var.api_key_workspace_index_name
    hash_key        = "workspaceId"
    projection_type = "ALL"
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.api_keys_table_name
  })
}

resource "aws_dynamodb_table" "users" {
  name         = var.users_table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "userId"

  attribute {
    name = "userId"
    type = "S"
  }

  attribute {
    name = "providerSubject"
    type = "S"
  }

  global_secondary_index {
    name            = var.user_provider_sub_index_name
    hash_key        = "providerSubject"
    projection_type = "ALL"
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.users_table_name
  })
}

resource "aws_dynamodb_table" "custom_domains" {
  name         = var.custom_domains_table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "domainName"

  attribute {
    name = "domainName"
    type = "S"
  }

  attribute {
    name = "workspaceId"
    type = "S"
  }

  global_secondary_index {
    name            = var.domain_workspace_index_name
    hash_key        = "workspaceId"
    projection_type = "ALL"
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.custom_domains_table_name
  })
}

resource "aws_dynamodb_table" "blocked_domains" {
  name         = var.blocked_domains_table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "domainName"

  attribute {
    name = "domainName"
    type = "S"
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.blocked_domains_table_name
  })
}

resource "aws_dynamodb_table" "analytics_exports" {
  name         = var.analytics_exports_table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "exportId"

  attribute {
    name = "exportId"
    type = "S"
  }

  attribute {
    name = "workspaceId"
    type = "S"
  }

  global_secondary_index {
    name            = var.export_workspace_index_name
    hash_key        = "workspaceId"
    projection_type = "ALL"
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.analytics_exports_table_name
  })
}

resource "aws_dynamodb_table" "workspaces" {
  name         = var.workspaces_table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "workspaceId"

  attribute {
    name = "workspaceId"
    type = "S"
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.workspaces_table_name
  })
}

resource "aws_dynamodb_table" "workspace_members" {
  name         = var.workspace_members_table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "workspaceUserKey"

  attribute {
    name = "workspaceUserKey"
    type = "S"
  }

  point_in_time_recovery {
    enabled = true
  }

  tags = merge(var.tags, {
    Name = var.workspace_members_table_name
  })
}

resource "aws_appautoscaling_target" "urls_read" {
  max_capacity       = var.max_capacity
  min_capacity       = var.min_capacity
  resource_id        = "table/${aws_dynamodb_table.urls.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  service_namespace  = "dynamodb"
}

resource "aws_appautoscaling_policy" "urls_read" {
  name               = "${aws_dynamodb_table.urls.name}-read-scaling"
  policy_type        = "TargetTrackingScaling"
  resource_id        = aws_appautoscaling_target.urls_read.resource_id
  scalable_dimension = aws_appautoscaling_target.urls_read.scalable_dimension
  service_namespace  = aws_appautoscaling_target.urls_read.service_namespace

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value = var.target_utilization_percent
  }
}

resource "aws_appautoscaling_target" "urls_write" {
  max_capacity       = var.max_capacity
  min_capacity       = var.min_capacity
  resource_id        = "table/${aws_dynamodb_table.urls.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  service_namespace  = "dynamodb"
}

resource "aws_appautoscaling_policy" "urls_write" {
  name               = "${aws_dynamodb_table.urls.name}-write-scaling"
  policy_type        = "TargetTrackingScaling"
  resource_id        = aws_appautoscaling_target.urls_write.resource_id
  scalable_dimension = aws_appautoscaling_target.urls_write.scalable_dimension
  service_namespace  = aws_appautoscaling_target.urls_write.service_namespace

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value = var.target_utilization_percent
  }
}

resource "aws_appautoscaling_target" "click_read" {
  max_capacity       = var.max_capacity
  min_capacity       = var.min_capacity
  resource_id        = "table/${aws_dynamodb_table.click_events.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  service_namespace  = "dynamodb"
}

resource "aws_appautoscaling_policy" "click_read" {
  name               = "${aws_dynamodb_table.click_events.name}-read-scaling"
  policy_type        = "TargetTrackingScaling"
  resource_id        = aws_appautoscaling_target.click_read.resource_id
  scalable_dimension = aws_appautoscaling_target.click_read.scalable_dimension
  service_namespace  = aws_appautoscaling_target.click_read.service_namespace

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value = var.target_utilization_percent
  }
}

resource "aws_appautoscaling_target" "click_write" {
  max_capacity       = var.max_capacity
  min_capacity       = var.min_capacity
  resource_id        = "table/${aws_dynamodb_table.click_events.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  service_namespace  = "dynamodb"
}

resource "aws_appautoscaling_policy" "click_write" {
  name               = "${aws_dynamodb_table.click_events.name}-write-scaling"
  policy_type        = "TargetTrackingScaling"
  resource_id        = aws_appautoscaling_target.click_write.resource_id
  scalable_dimension = aws_appautoscaling_target.click_write.scalable_dimension
  service_namespace  = aws_appautoscaling_target.click_write.service_namespace

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value = var.target_utilization_percent
  }
}
