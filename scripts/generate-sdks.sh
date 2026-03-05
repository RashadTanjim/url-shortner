#!/usr/bin/env bash
set -euo pipefail

SPEC_FILE="backend/internal/handler/openapi/openapi.yaml"

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required to run openapi-generator"
  exit 1
fi

docker run --rm -v "$(pwd):/local" openapitools/openapi-generator-cli:v7.16.0 generate \
  -i "/local/${SPEC_FILE}" \
  -g typescript-fetch \
  -o /local/sdk/ts-generated

docker run --rm -v "$(pwd):/local" openapitools/openapi-generator-cli:v7.16.0 generate \
  -i "/local/${SPEC_FILE}" \
  -g go \
  -o /local/sdk/go-generated

echo "Generated SDKs in sdk/ts-generated and sdk/go-generated"
