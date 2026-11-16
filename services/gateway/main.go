package main

import (
	"context"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

var siteStatsPath = regexp.MustCompile(
	`^/sites/[0-9]+/(stats|daily-stats|latest-stat)$`,
)
var sitePath = regexp.MustCompile(`^/sites(/[0-9]+)?/?$`)

func serviceURL(envName, fallback string) *url.URL {
	raw := os.Getenv(envName)
	if raw == "" {
		raw = fallback
	}

	target, err := url.Parse(raw)
	if err != nil || target.Scheme == "" || target.Host == "" {
		log.Fatalf("invalid %s URL: %q", envName, raw)
	}
	return target
}

func newProxy(target *url.URL, stripPrefix string) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(target)
	defaultDirector := proxy.Director

	proxy.Director = func(req *http.Request) {
		defaultDirector(req)

		if stripPrefix != "" {
			req.URL.Path = strings.TrimPrefix(req.URL.Path, stripPrefix)
			if req.URL.Path == "" {
				req.URL.Path = "/"
			}
		}
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, "upstream service unavailable", http.StatusBadGateway)
	}

	return proxy
}

func main() {
	gin.SetMode(gin.ReleaseMode)

	authProxy := newProxy(
		serviceURL("AUTH_SERVICE_URL", "http://auth:8080"),
		"",
	)
	sitesProxy := newProxy(
		serviceURL("SITES_SERVICE_URL", "http://sites:8081"),
		"",
	)
	statsProxy := newProxy(
		serviceURL("STATS_SERVICE_URL", "http://stats:8082"),
		"",
	)
	statsProxyStrip := newProxy(
		serviceURL("STATS_SERVICE_URL", "http://stats:8082"),
		"/stats",
	)
	frontendProxy := newProxy(
		serviceURL("FRONTEND_SERVICE_URL", "http://frontend:8083"),
		"",
	)

	limiter := newIPRateLimiter(10, 20)
	frontendRateLimit := limiter.middleware()

	cleanupCtx, stopCleanup := context.WithCancel(context.Background())
	defer stopCleanup()
	go limiter.cleanup(cleanupCtx.Done())

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		switch {
		case path == "/stats" || strings.HasPrefix(path, "/stats/"):
			statsProxyStrip.ServeHTTP(c.Writer, c.Request)

		case siteStatsPath.MatchString(path):
			statsProxy.ServeHTTP(c.Writer, c.Request)

		case sitePath.MatchString(path):
			sitesProxy.ServeHTTP(c.Writer, c.Request)

		case path == "/auth" || strings.HasPrefix(path, "/auth/"):
			authProxy.ServeHTTP(c.Writer, c.Request)

		case path == "/api/me":
			authProxy.ServeHTTP(c.Writer, c.Request)

		default:
			frontendRateLimit(c)
			if !c.IsAborted() {
				frontendProxy.ServeHTTP(c.Writer, c.Request)
			}
		}
	})

	addr := os.Getenv("GATEWAY_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("gateway listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
