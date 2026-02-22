package middleware

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

const CtxIsBot = "is_bot_request"

var botUserAgentPattern = regexp.MustCompile(`(?i)(bot|crawler|spider|curl|wget|python-requests|headless)`)

// BotFilter classifies bot traffic and optionally blocks it.
func BotFilter(blockBots bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ua := c.Request.UserAgent()
		isBot := botUserAgentPattern.MatchString(strings.TrimSpace(ua))
		c.Set(CtxIsBot, isBot)

		if blockBots && isBot {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "bot traffic blocked"})
			return
		}
		c.Next()
	}
}

func IsBotRequest(c *gin.Context) bool {
	value, exists := c.Get(CtxIsBot)
	if !exists {
		return false
	}
	result, ok := value.(bool)
	if !ok {
		return false
	}
	return result
}
