package handler

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed openapi/openapi.yaml
var openapiSpec []byte

func OpenAPISpec(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml", openapiSpec)
}
