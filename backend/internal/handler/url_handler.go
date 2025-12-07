package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	appmetrics "github.com/rashad-admin/url-shortner/backend/internal/metrics"
	"github.com/rashad-admin/url-shortner/backend/internal/middleware"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"go.uber.org/zap"
)

// URLHandler provides HTTP handlers for URL operations.
type URLHandler struct {
	service   *service.URLService
	analytics *service.AnalyticsService
	metrics   *appmetrics.Metrics
	logger    *zap.Logger
}

func NewURLHandler(service *service.URLService, analytics *service.AnalyticsService, logger *zap.Logger, metrics *appmetrics.Metrics) *URLHandler {
	return &URLHandler{service: service, analytics: analytics, logger: logger, metrics: metrics}
}

func (h *URLHandler) Shorten(c *gin.Context) {
	var req models.ShortenURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString(middleware.CtxUserID)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	item, err := h.service.CreateShortURL(ctx, req, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, models.ShortenURLResponse{
		ShortCode:   item.ShortCode,
		ShortURL:    h.service.ShortURL(item.ShortCode),
		OriginalURL: item.OriginalURL,
		CreatedAt:   item.CreatedAt,
		ClickCount:  item.ClickCount,
		ExpiresAt:   item.ExpiresAt,
	})
}

func (h *URLHandler) BulkShorten(c *gin.Context) {
	var req models.BulkShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString(middleware.CtxUserID)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	results, err := h.service.BulkCreate(ctx, req, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, models.BulkShortenResponse{Results: results})
}

func (h *URLHandler) Redirect(c *gin.Context) {
	start := time.Now()
	code := c.Param("shortCode")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	item, err := h.service.ResolveShortURL(ctx, code)
	if err != nil {
		h.handleError(c, err)
		return
	}

	if h.analytics != nil {
		clickCtx, clickCancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer clickCancel()
		if err := h.analytics.TrackClick(
			clickCtx,
			item.ShortCode,
			c.ClientIP(),
			c.Request.UserAgent(),
			c.Request.Referer(),
		); err != nil {
			h.logger.Warn("failed to track click event", zap.Error(err), zap.String("shortCode", item.ShortCode))
		}
	}

	if h.metrics != nil {
		h.metrics.RecordRedirect(item.ShortCode, time.Since(start))
	}

	c.Redirect(item.RedirectType, item.OriginalURL)
}

func (h *URLHandler) ListByUser(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	limitVal := c.DefaultQuery("limit", "50")
	lastKey := c.Query("lastKey")

	limit, err := strconv.ParseInt(limitVal, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, nextKey, err := h.service.ListByUser(ctx, userID, int32(limit), lastKey)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response := make([]models.ShortenURLResponse, 0, len(items))
	for _, item := range items {
		response = append(response, models.ShortenURLResponse{
			ShortCode:   item.ShortCode,
			ShortURL:    h.service.ShortURL(item.ShortCode),
			OriginalURL: item.OriginalURL,
			CreatedAt:   item.CreatedAt,
			ClickCount:  item.ClickCount,
			ExpiresAt:   item.ExpiresAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items":   response,
		"nextKey": nextKey,
	})
}

func (h *URLHandler) Analytics(c *gin.Context) {
	if h.analytics == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "analytics service disabled"})
		return
	}

	shortCode := c.Param("shortCode")
	granularity := c.DefaultQuery("granularity", "hour")

	from, err := parseUnixQuery(c.Query("from"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from query"})
		return
	}
	to, err := parseUnixQuery(c.Query("to"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid to query"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.analytics.GetAnalytics(ctx, shortCode, from, to, granularity)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *URLHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "short code already exists"})
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "short URL not found"})
	case errors.Is(err, service.ErrURLExpired):
		c.JSON(http.StatusGone, gin.H{"error": "short URL expired"})
	case errors.Is(err, service.ErrURLInactive):
		c.JSON(http.StatusGone, gin.H{"error": "short URL inactive"})
	default:
		h.logger.Error("handler error", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func parseUnixQuery(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(value, 0).UTC(), nil
}
