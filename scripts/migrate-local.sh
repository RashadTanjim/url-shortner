#!/usr/bin/env bash
set -euo pipefail

ENDPOINT="${DYNAMODB_ENDPOINT:-http://localhost:8000}"
REGION="${DYNAMODB_REGION:-us-east-1}"

URLS_TABLE="${DYNAMODB_URLS_TABLE:-urls}"
CLICKS_TABLE="${DYNAMODB_CLICK_EVENTS_TABLE:-click_events}"
API_KEYS_TABLE="${DYNAMODB_API_KEYS_TABLE:-api_keys}"
USERS_TABLE="${DYNAMODB_USERS_TABLE:-users}"
CUSTOM_DOMAINS_TABLE="${DYNAMODB_CUSTOM_DOMAINS_TABLE:-custom_domains}"
BLOCKED_DOMAINS_TABLE="${DYNAMODB_BLOCKED_DOMAINS_TABLE:-blocked_domains}"
ANALYTICS_EXPORTS_TABLE="${DYNAMODB_ANALYTICS_EXPORTS_TABLE:-analytics_exports}"
WORKSPACES_TABLE="${DYNAMODB_WORKSPACES_TABLE:-workspaces}"
WORKSPACE_MEMBERS_TABLE="${DYNAMODB_WORKSPACE_MEMBERS_TABLE:-workspace_members}"

USER_INDEX="${DYNAMODB_USER_INDEX_NAME:-userId-index}"
LOOKUP_INDEX="${DYNAMODB_URL_LOOKUP_INDEX_NAME:-lookupKey-index}"
DATE_INDEX="${DYNAMODB_DATE_INDEX_NAME:-shortCode-date-index}"
API_KEY_WORKSPACE_INDEX="${DYNAMODB_API_KEY_WORKSPACE_INDEX:-workspaceId-index}"
USER_PROVIDER_SUB_INDEX="${DYNAMODB_USER_PROVIDER_SUB_INDEX:-providerSubject-index}"
DOMAIN_WORKSPACE_INDEX="${DYNAMODB_DOMAIN_WORKSPACE_INDEX:-workspaceId-index}"
EXPORT_WORKSPACE_INDEX="${DYNAMODB_EXPORT_WORKSPACE_INDEX:-workspaceId-index}"

export AWS_ACCESS_KEY_ID="${AWS_ACCESS_KEY_ID:-dummy}"
export AWS_SECRET_ACCESS_KEY="${AWS_SECRET_ACCESS_KEY:-dummy}"

table_exists() {
  local table_name="$1"
  aws dynamodb describe-table --table-name "$table_name" --endpoint-url "$ENDPOINT" --region "$REGION" >/dev/null 2>&1
}

create_urls_table() {
  if table_exists "$URLS_TABLE"; then
    echo "Table $URLS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$URLS_TABLE" \
    --attribute-definitions \
      AttributeName=shortCode,AttributeType=S \
      AttributeName=userId,AttributeType=S \
      AttributeName=lookupKey,AttributeType=S \
    --key-schema AttributeName=shortCode,KeyType=HASH \
    --global-secondary-indexes "[{
      \"IndexName\": \"$USER_INDEX\",
      \"KeySchema\": [{\"AttributeName\":\"userId\",\"KeyType\":\"HASH\"}],
      \"Projection\": {\"ProjectionType\":\"ALL\"}
    },{
      \"IndexName\": \"$LOOKUP_INDEX\",
      \"KeySchema\": [{\"AttributeName\":\"lookupKey\",\"KeyType\":\"HASH\"}],
      \"Projection\": {\"ProjectionType\":\"ALL\"}
    }]" \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $URLS_TABLE"
}

create_clicks_table() {
  if table_exists "$CLICKS_TABLE"; then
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
      \"Projection\": {\"ProjectionType\":\"ALL\"}
    }]" \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  aws dynamodb update-time-to-live \
    --table-name "$CLICKS_TABLE" \
    --time-to-live-specification "Enabled=true, AttributeName=expiresAt" \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION" >/dev/null

  echo "Created table $CLICKS_TABLE"
}

create_api_keys_table() {
  if table_exists "$API_KEYS_TABLE"; then
    echo "Table $API_KEYS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$API_KEYS_TABLE" \
    --attribute-definitions \
      AttributeName=apiKeyId,AttributeType=S \
      AttributeName=workspaceId,AttributeType=S \
    --key-schema AttributeName=apiKeyId,KeyType=HASH \
    --global-secondary-indexes "[{
      \"IndexName\": \"$API_KEY_WORKSPACE_INDEX\",
      \"KeySchema\": [{\"AttributeName\":\"workspaceId\",\"KeyType\":\"HASH\"}],
      \"Projection\": {\"ProjectionType\":\"ALL\"}
    }]" \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $API_KEYS_TABLE"
}

create_users_table() {
  if table_exists "$USERS_TABLE"; then
    echo "Table $USERS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$USERS_TABLE" \
    --attribute-definitions \
      AttributeName=userId,AttributeType=S \
      AttributeName=providerSubject,AttributeType=S \
    --key-schema AttributeName=userId,KeyType=HASH \
    --global-secondary-indexes "[{
      \"IndexName\": \"$USER_PROVIDER_SUB_INDEX\",
      \"KeySchema\": [{\"AttributeName\":\"providerSubject\",\"KeyType\":\"HASH\"}],
      \"Projection\": {\"ProjectionType\":\"ALL\"}
    }]" \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $USERS_TABLE"
}

create_custom_domains_table() {
  if table_exists "$CUSTOM_DOMAINS_TABLE"; then
    echo "Table $CUSTOM_DOMAINS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$CUSTOM_DOMAINS_TABLE" \
    --attribute-definitions \
      AttributeName=domainName,AttributeType=S \
      AttributeName=workspaceId,AttributeType=S \
    --key-schema AttributeName=domainName,KeyType=HASH \
    --global-secondary-indexes "[{
      \"IndexName\": \"$DOMAIN_WORKSPACE_INDEX\",
      \"KeySchema\": [{\"AttributeName\":\"workspaceId\",\"KeyType\":\"HASH\"}],
      \"Projection\": {\"ProjectionType\":\"ALL\"}
    }]" \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $CUSTOM_DOMAINS_TABLE"
}

create_blocked_domains_table() {
  if table_exists "$BLOCKED_DOMAINS_TABLE"; then
    echo "Table $BLOCKED_DOMAINS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$BLOCKED_DOMAINS_TABLE" \
    --attribute-definitions AttributeName=domainName,AttributeType=S \
    --key-schema AttributeName=domainName,KeyType=HASH \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $BLOCKED_DOMAINS_TABLE"
}

create_analytics_exports_table() {
  if table_exists "$ANALYTICS_EXPORTS_TABLE"; then
    echo "Table $ANALYTICS_EXPORTS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$ANALYTICS_EXPORTS_TABLE" \
    --attribute-definitions \
      AttributeName=exportId,AttributeType=S \
      AttributeName=workspaceId,AttributeType=S \
    --key-schema AttributeName=exportId,KeyType=HASH \
    --global-secondary-indexes "[{
      \"IndexName\": \"$EXPORT_WORKSPACE_INDEX\",
      \"KeySchema\": [{\"AttributeName\":\"workspaceId\",\"KeyType\":\"HASH\"}],
      \"Projection\": {\"ProjectionType\":\"ALL\"}
    }]" \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $ANALYTICS_EXPORTS_TABLE"
}

create_workspaces_table() {
  if table_exists "$WORKSPACES_TABLE"; then
    echo "Table $WORKSPACES_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$WORKSPACES_TABLE" \
    --attribute-definitions AttributeName=workspaceId,AttributeType=S \
    --key-schema AttributeName=workspaceId,KeyType=HASH \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $WORKSPACES_TABLE"
}

create_workspace_members_table() {
  if table_exists "$WORKSPACE_MEMBERS_TABLE"; then
    echo "Table $WORKSPACE_MEMBERS_TABLE already exists"
    return
  fi

  aws dynamodb create-table \
    --table-name "$WORKSPACE_MEMBERS_TABLE" \
    --attribute-definitions AttributeName=workspaceUserKey,AttributeType=S \
    --key-schema AttributeName=workspaceUserKey,KeyType=HASH \
    --billing-mode PAY_PER_REQUEST \
    --endpoint-url "$ENDPOINT" \
    --region "$REGION"

  echo "Created table $WORKSPACE_MEMBERS_TABLE"
}

create_urls_table
create_clicks_table
create_api_keys_table
create_users_table
create_custom_domains_table
create_blocked_domains_table
create_analytics_exports_table
create_workspaces_table
create_workspace_members_table
