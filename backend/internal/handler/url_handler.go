package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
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
	auth      *service.AuthService
	domains   *service.DomainService
	abuse     *service.AbuseService
	exports   *service.ExportService
	ingestion service.ClickEventIngestion
	metrics   *appmetrics.Metrics
	logger    *zap.Logger
}

func NewURLHandler(
	urlService *service.URLService,
	analytics *service.AnalyticsService,
	auth *service.AuthService,
	domains *service.DomainService,
	abuse *service.AbuseService,
	exports *service.ExportService,
	ingestion service.ClickEventIngestion,
	logger *zap.Logger,
	metrics *appmetrics.Metrics,
) *URLHandler {
	return &URLHandler{
		service:   urlService,
		analytics: analytics,
		auth:      auth,
		domains:   domains,
		abuse:     abuse,
		exports:   exports,
		ingestion: ingestion,
		logger:    logger,
		metrics:   metrics,
	}
}

func (h *URLHandler) Shorten(c *gin.Context) {
	var req models.ShortenURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	principal := middleware.GetPrincipal(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	item, err := h.service.CreateShortURL(ctx, req, principal)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, h.toURLResponse(item))
}

func (h *URLHandler) BulkShorten(c *gin.Context) {
	var req models.BulkShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	principal := middleware.GetPrincipal(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	results, err := h.service.BulkCreate(ctx, req, principal)
	if err != nil {
		h.handleError(c, err)
		return
	}

	for i := range results {
		if results[i].Error == "" {
			results[i].ShortURL = h.service.ShortURL(results[i].ShortCode)
		}
	}
	c.JSON(http.StatusCreated, models.BulkShortenResponse{Results: results})
}

func (h *URLHandler) Redirect(c *gin.Context) {
	start := time.Now()
	code := c.Param("shortCode")
	password := strings.TrimSpace(c.GetHeader("X-Link-Password"))
	if password == "" {
		password = strings.TrimSpace(c.Query("password"))
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	item, err := h.service.ResolveShortURL(ctx, code, c.Request.Host, password)
	if err != nil {
		if h.metrics != nil {
			h.metrics.RecordRedirectOutcome("error")
		}
		h.handleError(c, err)
		return
	}

	h.trackClick(c, item)
	if h.metrics != nil {
		h.metrics.RecordRedirect(item.ShortCode, time.Since(start))
	}

	c.Redirect(item.RedirectType, item.OriginalURL)
}

func (h *URLHandler) ListByUser(c *gin.Context) {
	principal := middleware.GetPrincipal(c)
	if principal == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limitVal := c.DefaultQuery("limit", "50")
	lastKey := c.Query("lastKey")
	limit, err := strconv.ParseInt(limitVal, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, nextKey, err := h.service.ListByUser(ctx, principal.UserID, int32(limit), lastKey)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response := make([]models.ShortenURLResponse, 0, len(items))
	for i := range items {
		item := items[i]
		response = append(response, h.toURLResponse(&item))
	}

	c.JSON(http.StatusOK, gin.H{"items": response, "nextKey": nextKey})
}

func (h *URLHandler) UpdateURL(c *gin.Context) {
	var req models.UpdateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	item, err := h.service.UpdateURL(ctx, c.Param("shortCode"), req, middleware.GetPrincipal(c))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.toURLResponse(item))
}

func (h *URLHandler) PauseURL(c *gin.Context) {
	h.setURLState(c, false)
}

func (h *URLHandler) ReactivateURL(c *gin.Context) {
	h.setURLState(c, true)
}

func (h *URLHandler) VerifyLinkPassword(c *gin.Context) {
	var req models.LinkPasswordValidationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	item, err := h.service.ResolveShortURL(ctx, c.Param("shortCode"), c.Request.Host, req.Password)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "shortCode": item.ShortCode})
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

func (h *URLHandler) CreateAPIKey(c *gin.Context) {
	if h.auth == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "auth service disabled"})
		return
	}
	var req models.APIKeyCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	principal := middleware.GetPrincipal(c)
	if principal == nil || principal.OrgID != req.OrgID || principal.WorkspaceID != req.WorkspaceID {
		c.JSON(http.StatusForbidden, gin.H{"error": "workspace/org mismatch"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	issued, err := h.auth.IssueAPIKey(ctx, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, issued)
}

func (h *URLHandler) RotateAPIKey(c *gin.Context) {
	if h.auth == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "auth service disabled"})
		return
	}
	var req models.APIKeyRotateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	issued, err := h.auth.RotateAPIKey(ctx, c.Param("apiKeyId"), req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, issued)
}

func (h *URLHandler) DeactivateAPIKey(c *gin.Context) {
	if h.auth == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "auth service disabled"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.auth.DeactivateAPIKey(ctx, c.Param("apiKeyId")); err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deactivated"})
}

func (h *URLHandler) ListAPIKeys(c *gin.Context) {
	if h.auth == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "auth service disabled"})
		return
	}
	principal := middleware.GetPrincipal(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	items, err := h.auth.ListWorkspaceKeys(ctx, principal.WorkspaceID, 200)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *URLHandler) CreateDomain(c *gin.Context) {
	if h.domains == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "domain service disabled"})
		return
	}
	var req models.CreateCustomDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	domain, err := h.domains.RegisterDomain(ctx, middleware.GetPrincipal(c), req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, domain)
}

func (h *URLHandler) VerifyDomain(c *gin.Context) {
	if h.domains == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "domain service disabled"})
		return
	}
	var req models.VerifyCustomDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	domain, err := h.domains.VerifyDomain(ctx, middleware.GetPrincipal(c), c.Param("domainName"), req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, domain)
}

func (h *URLHandler) ListDomains(c *gin.Context) {
	if h.domains == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "domain service disabled"})
		return
	}
	principal := middleware.GetPrincipal(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	items, err := h.domains.ListWorkspaceDomains(ctx, principal.WorkspaceID, 200)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *URLHandler) AddBlockedDomain(c *gin.Context) {
	if h.abuse == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "abuse service disabled"})
		return
	}
	var req models.AddBlockedDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.abuse.AddBlockedDomain(ctx, middleware.GetPrincipal(c), req); err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "blocked"})
}

func (h *URLHandler) ListBlockedDomains(c *gin.Context) {
	if h.abuse == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "abuse service disabled"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	items, err := h.abuse.ListBlockedDomains(ctx, 200)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *URLHandler) RequestExport(c *gin.Context) {
	if h.exports == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "export service disabled"})
		return
	}
	var req models.CreateAnalyticsExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	job, err := h.exports.RequestExport(ctx, middleware.GetPrincipal(c), req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, job)
}

func (h *URLHandler) ListExports(c *gin.Context) {
	if h.exports == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "export service disabled"})
		return
	}
	principal := middleware.GetPrincipal(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	items, err := h.exports.ListWorkspaceExports(ctx, principal.WorkspaceID, 200)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *URLHandler) setURLState(c *gin.Context, active bool) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	item, err := h.service.SetActive(ctx, c.Param("shortCode"), active, middleware.GetPrincipal(c))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.toURLResponse(item))
}

func (h *URLHandler) trackClick(c *gin.Context, item *models.URL) {
	if h.analytics == nil {
		return
	}
	payload := service.NewClickEventPayload(
		item.ShortCode,
		item.LookupKey,
		c.ClientIP(),
		c.Request.UserAgent(),
		c.Request.Referer(),
		middleware.GetCorrelationID(c),
		middleware.IsBotRequest(c),
	)

	if h.ingestion != nil {
		ingestCtx, ingestCancel := context.WithTimeout(c.Request.Context(), 1*time.Second)
		defer ingestCancel()
		if err := h.ingestion.Publish(ingestCtx, payload); err == nil {
			return
		} else {
			h.logger.Warn("failed to publish click event", zap.Error(err), zap.String("shortCode", item.ShortCode))
		}
	}

	clickCtx, clickCancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer clickCancel()
	if err := h.analytics.TrackClick(clickCtx, item.ShortCode, payload.IP, payload.UserAgent, payload.Referer); err != nil {
		h.logger.Warn("failed to track click event", zap.Error(err), zap.String("shortCode", item.ShortCode))
	}
}

func (h *URLHandler) toURLResponse(item *models.URL) models.ShortenURLResponse {
	if item == nil {
		return models.ShortenURLResponse{}
	}
	return models.ShortenURLResponse{
		ShortCode:    item.ShortCode,
		ShortURL:     h.service.BuildShortURL(item),
		OriginalURL:  item.OriginalURL,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
		ClickCount:   item.ClickCount,
		ExpiresAt:    item.ExpiresAt,
		IsActive:     item.IsActive,
		Domain:       item.Domain,
		OneTime:      item.OneTime,
		RiskScore:    item.RiskScore,
		RequiresAuth: item.PasswordHash != nil,
	}
}

func (h *URLHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "resource conflict"})
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
	case errors.Is(err, service.ErrURLExpired), errors.Is(err, service.ErrURLInactive), errors.Is(err, service.ErrURLConsumed):
		c.JSON(http.StatusGone, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrUnauthorized), errors.Is(err, service.ErrInvalidAPIKey), errors.Is(err, service.ErrAPIKeyExpired), errors.Is(err, service.ErrAPIKeyInactive), errors.Is(err, service.ErrURLPasswordRequired):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrForbidden), errors.Is(err, service.ErrURLPasswordInvalid):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrUnsafeURL):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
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
