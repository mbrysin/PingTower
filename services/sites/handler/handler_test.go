package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mbrysin/PingTower/services/sites/model"
)

type fakeSitesService struct {
	gotLimit  int
	gotOffset int
}

func (f *fakeSitesService) Create(
	_ context.Context,
	_ int,
	_, _ string,
) (*model.Site, error) {
	return nil, nil
}

func (f *fakeSitesService) Get(
	_ context.Context,
	_ int,
) (*model.Site, error) {
	return nil, nil
}

func (f *fakeSitesService) List(
	_ context.Context,
	limit, offset int,
) ([]model.Site, error) {
	f.gotLimit = limit
	f.gotOffset = offset
	return []model.Site{}, nil
}

func (f *fakeSitesService) UpdateName(
	_ context.Context,
	_, _ int,
	_ string,
) (*model.Site, error) {
	return nil, nil
}

func (f *fakeSitesService) SetEnabled(
	_ context.Context,
	_, _ int,
	_ bool,
) (*model.Site, error) {
	return nil, nil
}

func (f *fakeSitesService) Delete(
	_ context.Context,
	_, _ int,
) error {
	return nil
}

func TestListDefaultsPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &fakeSitesService{}
	h := New(svc)

	router := gin.New()
	noAuth := func(c *gin.Context) {
		c.Next()
	}
	h.RegisterRoutes(router, noAuth)

	req := httptest.NewRequest(http.MethodGet, "/sites", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d; body: %s",
			rec.Code, http.StatusOK, rec.Body.String())
	}
	if svc.gotLimit != 20 || svc.gotOffset != 0 {
		t.Fatalf(
			"pagination: got limit=%d offset=%d, want limit=20 offset=0",
			svc.gotLimit, svc.gotOffset,
		)
	}
}
