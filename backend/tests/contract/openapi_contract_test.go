package contract

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestOpenAPIContract_LoadsAndContainsCoreEndpoints(t *testing.T) {
	specPath := filepath.Join("..", "..", "internal", "handler", "openapi", "openapi.yaml")
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(specPath)
	require.NoError(t, err)
	require.NoError(t, doc.Validate(loader.Context))

	required := map[string][]string{
		"/urls":                            {"get", "post"},
		"/urls/bulk":                       {"post"},
		"/urls/{shortCode}":                {"patch"},
		"/urls/{shortCode}/analytics":      {"get"},
		"/urls/{shortCode}/pause":          {"post"},
		"/urls/{shortCode}/reactivate":     {"post"},
		"/domains":                         {"get", "post"},
		"/domains/{domainName}/verify":     {"post"},
		"/api-keys":                        {"get", "post"},
		"/api-keys/{apiKeyId}/rotate":      {"post"},
		"/api-keys/{apiKeyId}/deactivate":  {"post"},
		"/security/blocked-domains":        {"get", "post"},
		"/exports":                         {"get", "post"},
	}

	for path, methods := range required {
		item := doc.Paths.Value(path)
		require.NotNilf(t, item, "missing path %s", path)
		for _, method := range methods {
			op := item.GetOperation(strings.ToUpper(method))
			require.NotNilf(t, op, "missing operation %s %s", method, path)
		}
	}
}
