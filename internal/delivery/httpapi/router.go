package httpapi

import (
	"errors"
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/Padomart/customer-cabinet/internal/domain"
	"github.com/Padomart/customer-cabinet/internal/usecase"
)

type handler struct {
	service usecase.Service
	log     zerolog.Logger
}

func New(service usecase.Service, files fs.FS, log zerolog.Logger) (*gin.Engine, error) {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		return nil, err
	}
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.Use(requestLog(log), gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		log.Error().Interface("panic", recovered).Msg("handler panic")
		c.AbortWithStatusJSON(http.StatusInternalServerError, internalError)
	}))
	h := handler{service: service, log: log}
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/api/demo-states", h.states)
	router.GET("/api/orders/:number", h.order)
	router.GET("/api/orders/:number/invoice", h.invoice)
	router.NoRoute(serveSPA(http.FS(dist)))
	return router, nil
}

func requestLog(log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info().Str("method", c.Request.Method).Str("path", c.Request.URL.Path).
			Int("status", c.Writer.Status()).Dur("duration_ms", time.Since(start)).Msg("request")
	}
}

func (h handler) states(c *gin.Context) {
	states, err := h.service.ListDemoStates(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, presentStates(states))
}

func (h handler) order(c *gin.Context) {
	state := domain.DemoState(c.Query("state"))
	order, err := h.service.GetOrder(c.Request.Context(), c.Param("number"), state)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, presentOrder(order, state))
}

func (h handler) invoice(c *gin.Context) {
	state := domain.DemoState(c.Query("state"))
	filename, data, err := h.service.GetInvoice(c.Request.Context(), c.Param("number"), state)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Data(http.StatusOK, "application/pdf", data)
}

var internalError = errorView{Code: "internal_error", Message: "Не удалось обработать запрос."}

func (h handler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrUnknownDemoState):
		states, _ := h.service.ListDemoStates(c.Request.Context())
		c.JSON(http.StatusBadRequest, errorView{
			Code: "unknown_state", Message: "Неизвестное состояние заявки.", AllowedStates: states,
		})
	case errors.Is(err, usecase.ErrOrderNotFound):
		c.JSON(http.StatusNotFound, errorView{Code: "order_not_found", Message: "Заявка не найдена."})
	case errors.Is(err, usecase.ErrInvoiceNotAvailable):
		c.JSON(http.StatusNotFound, errorView{Code: "invoice_not_available", Message: "Счёт ещё не выставлен."})
	default:
		h.log.Error().Err(err).Msg("request failed")
		c.JSON(http.StatusInternalServerError, internalError)
	}
}
