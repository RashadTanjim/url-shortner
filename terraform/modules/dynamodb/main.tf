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

  global_secondary_index {
    name            = var.user_index_name
    hash_key        = "userId"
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
    target_value = 70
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
    target_value = 70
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
    target_value = 70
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
    target_value = 70
  }
}
