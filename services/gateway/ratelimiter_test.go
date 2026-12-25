package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestIPRateLimiterAllowBurst(t *testing.T) {
	limiter := newIPRateLimiter(0, 2)

	if !limiter.allow("192.0.2.1") {
		t.Fatal("first request should be allowed")
	}
	if !limiter.allow("192.0.2.1") {
		t.Fatal("second request should be allowed within burst")
	}
	if limiter.allow("192.0.2.1") {
		t.Fatal("third request should be rejected after burst is exhausted")
	}
}

func TestIPRateLimiterSeparatesClients(t *testing.T) {
	limiter := newIPRateLimiter(0, 1)

	if !limiter.allow("192.0.2.1") {
		t.Fatal("first client request should be allowed")
	}
	if limiter.allow("192.0.2.1") {
		t.Fatal("second request from same client should be rejected")
	}
	if !limiter.allow("192.0.2.2") {
		t.Fatal("request from a different client should be allowed")
	}
}

func TestIPRateLimiterMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	limiter := newIPRateLimiter(0, 1)
	router := gin.New()
	router.Use(limiter.middleware())
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.0.2.10:12345"

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	first := request()
	if first.Code != http.StatusOK {
		t.Fatalf("first response status = %d, want %d", first.Code, http.StatusOK)
	}

	second := request()
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second response status = %d, want %d", second.Code, http.StatusTooManyRequests)
	}
	if got := second.Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want %q", got, "1")
	}
}
