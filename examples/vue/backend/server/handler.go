// Package server wires the in-memory vending store to Gin HTTP routes for the
// Vue 3 + Go example. Responses and errors are localized from Accept-Language
// (or ?locale=) using the ai18n catalog runtime.
package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/FachengG/ai18n/examples/vue/backend/i18n"
	"github.com/FachengG/ai18n/examples/vue/backend/vending"
)

func requestLocale(c *gin.Context) string {
	if locale := c.Query("locale"); locale != "" {
		return i18n.Normalize(locale)
	}
	return i18n.Normalize(c.GetHeader("Accept-Language"))
}

func bearer(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	return ""
}

func respond(c *gin.Context, locale string, status int, payload any) {
	c.Header("Content-Language", locale)
	c.Header("Content-Type", "application/json; charset=utf-8")
	c.JSON(status, payload)
}

func handleError(c *gin.Context, locale string, err error) {
	var appErr *vending.AppError
	if errors.As(err, &appErr) {
		respond(c, locale, appErr.Status, gin.H{"error": i18n.TranslateMessage(locale, appErr.Key, appErr.Params)})
		return
	}
	respond(c, locale, http.StatusInternalServerError, gin.H{"error": i18n.TranslateMessage(locale, i18n.EN_hrFP_error_servererror, nil)})
}

func decodeJSON(c *gin.Context, dst any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	if err := decoder.Decode(dst); err != nil {
		return false
	}
	return true
}

// NewRouter builds the Gin engine with the Mini Vending API.
func NewRouter(store *vending.Store) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/api/health", func(c *gin.Context) {
		locale := requestLocale(c)
		respond(c, locale, http.StatusOK, store.Health(locale))
	})

	router.GET("/api/i18n", func(c *gin.Context) {
		locale := requestLocale(c)
		respond(c, locale, http.StatusOK, vending.CatalogPayload())
	})

	router.POST("/api/login", func(c *gin.Context) {
		locale := requestLocale(c)
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if !decodeJSON(c, &body) {
			respond(c, locale, http.StatusBadRequest, gin.H{"error": i18n.TranslateMessage(locale, i18n.EN_55t4_error_badrequest, nil)})
			return
		}
		result, err := store.Login(body.Username, body.Password, locale)
		if err != nil {
			handleError(c, locale, err)
			return
		}
		c.Header("Content-Language", locale)
		c.JSON(http.StatusOK, result)
	})

	router.POST("/api/logout", func(c *gin.Context) {
		locale := requestLocale(c)
		result, err := store.Logout(bearer(c), locale)
		if err != nil {
			handleError(c, locale, err)
			return
		}
		respond(c, locale, http.StatusOK, result)
	})

	router.GET("/api/machine", func(c *gin.Context) {
		locale := requestLocale(c)
		state, err := store.Machine(bearer(c), locale)
		if err != nil {
			handleError(c, locale, err)
			return
		}
		respond(c, locale, http.StatusOK, state)
	})

	router.POST("/api/coins", func(c *gin.Context) {
		locale := requestLocale(c)
		var body struct {
			AmountCents *int `json:"amount_cents"`
		}
		if !decodeJSON(c, &body) {
			respond(c, locale, http.StatusBadRequest, gin.H{"error": i18n.TranslateMessage(locale, i18n.EN_55t4_error_badrequest, nil)})
			return
		}
		state, err := store.InsertCoin(bearer(c), body.AmountCents, locale)
		if err != nil {
			handleError(c, locale, err)
			return
		}
		respond(c, locale, http.StatusOK, state)
	})

	router.POST("/api/purchase", func(c *gin.Context) {
		locale := requestLocale(c)
		var body struct {
			ProductID string `json:"product_id"`
		}
		if !decodeJSON(c, &body) {
			respond(c, locale, http.StatusBadRequest, gin.H{"error": i18n.TranslateMessage(locale, i18n.EN_55t4_error_badrequest, nil)})
			return
		}
		state, err := store.Purchase(bearer(c), strings.TrimSpace(body.ProductID), locale)
		if err != nil {
			handleError(c, locale, err)
			return
		}
		respond(c, locale, http.StatusOK, state)
	})

	router.POST("/api/refund", func(c *gin.Context) {
		locale := requestLocale(c)
		state, err := store.Refund(bearer(c), locale)
		if err != nil {
			handleError(c, locale, err)
			return
		}
		respond(c, locale, http.StatusOK, state)
	})

	router.POST("/api/restock", func(c *gin.Context) {
		locale := requestLocale(c)
		state, err := store.Restock(bearer(c), locale)
		if err != nil {
			handleError(c, locale, err)
			return
		}
		respond(c, locale, http.StatusOK, state)
	})

	router.NoRoute(func(c *gin.Context) {
		locale := requestLocale(c)
		respond(c, locale, http.StatusNotFound, gin.H{"error": i18n.TranslateMessage(locale, i18n.EN_55t4_error_badrequest, nil)})
	})

	return router
}
