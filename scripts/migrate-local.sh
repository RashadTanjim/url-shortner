#!/usr/bin/env bash
set -euo pipefail

ENDPOINT="${DYNAMODB_ENDPOINT:-http://localhost:8000}"
REGION="${DYNAMODB_REGION:-us-east-1}"
URLS_TABLE="${DYNAMODB_URLS_TABLE:-urls}"
CLICKS_TABLE="${DYNAMODB_CLICK_EVENTS_TABLE:-click_events}"
USER_INDEX="${DYNAMODB_USER_INDEX_NAME:-userId-index}"
DATE_INDEX="${DYNAMODB_DATE_INDEX_NAME:-shortCode-date-index}"

export AWS_ACCESS_KEY_ID="${AWS_ACCESS_KEY_ID:-dummy}"
export AWS_SECRET_ACCESS_KEY="${AWS_SECRET_ACCESS_KEY:-dummy}"

create_urls_table() {
  if aws dynamodb describe-table --table-name "$URLS_TABLE" --endpoint-url "$ENDPOINT" --region "$REGION" >/dev/null 2>&1; then
    echo "Table $URLS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$URLS_TABLE" \
    --attribute-definitions \
      AttributeName=shortCode,AttributeType=S \
      AttributeName=userId,AttributeType=S \
    --key-schema AttributeName=shortCode,KeyType=HASH \
    --global-secondary-indexes "[{
      \"IndexName\": \"$USER_INDEX\",
      \"KeySchema\": [{\"AttributeName\":\"userId\",\"KeyType\":\"HASH\"}],
      \"Projection\": {\"ProjectionType\":\"ALL\"},
      \"ProvisionedThroughput\": {\"ReadCapacityUnits\": 5, \"WriteCapacityUnits\": 5}
    }]" \
    --provisioned-throughput ReadCapacityUnits=5,WriteCapacityUnits=5 \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $URLS_TABLE"
}

create_clicks_table() {
  if aws dynamodb describe-table --table-name "$CLICKS_TABLE" --endpoint-url "$ENDPOINT" --region "$REGION" >/dev/null 2>&1; then
    echo "Table $CLICKS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$CLICKS_TABLE" \
    --attribute-definitions \
      AttributeName=shortCode,AttributeType=S \
      AttributeName=eventKey,AttributeType=S \
      AttributeName=date,AttributeType=S \
    --key-schema AttributeName=shortCode,KeyType=HASH AttributeName=eventKey,KeyType=RANGE \
    --global-secondary-indexes "[{
      \"IndexName\": \"$DATE_INDEX\",
      \"KeySchema\": [
        {\"AttributeName\":\"shortCode\",\"KeyType\":\"HASH\"},
        {\"AttributeName\":\"date\",\"KeyType\":\"RANGE\"}
      ],
      \"Projection\": {\"ProjectionType\":\"ALL\"},
      \"ProvisionedThroughput\": {\"ReadCapacityUnits\": 5, \"WriteCapacityUnits\": 5}
    }]" \
    --provisioned-throughput ReadCapacityUnits=5,WriteCapacityUnits=5 \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  aws dynamodb update-time-to-live \
    --table-name "$CLICKS_TABLE" \
    --time-to-live-specification "Enabled=true, AttributeName=expiresAt" \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION" >/dev/null

  echo "Created table $CLICKS_TABLE"
}

create_urls_table
create_clicks_table
