package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mbrysin/PingTower/services/stats/model"
)

type fakeStatsService struct {
	getStatsBetweenFn      func(context.Context, int, time.Time, time.Time) ([]model.Stat, error)
	getDailyStatsBetweenFn func(context.Context, int, time.Time, time.Time) ([]model.DailyStat, error)
	getLatestFn            func(context.Context, int) (*model.Stat, error)
	getLatestForSitesFn    func(context.Context, []int) (map[int]model.Stat, error)
}

func (f *fakeStatsService) GetStatsBetween(
	ctx context.Context,
	siteID int,
	from, to time.Time,
) ([]model.Stat, error) {
	if f.getStatsBetweenFn != nil {
		return f.getStatsBetweenFn(ctx, siteID, from, to)
	}
	return nil, nil
}

func (f *fakeStatsService) GetDailyStatsBetween(
	ctx context.Context,
	siteID int,
	from, to time.Time,
) ([]model.DailyStat, error) {
	if f.getDailyStatsBetweenFn != nil {
		return f.getDailyStatsBetweenFn(ctx, siteID, from, to)
	}
	return nil, nil
}

func (f *fakeStatsService) GetLatest(
	ctx context.Context,
	siteID int,
) (*model.Stat, error) {
	if f.getLatestFn != nil {
		return f.getLatestFn(ctx, siteID)
	}
	return nil, nil
}

func (f *fakeStatsService) GetLatestForSites(
	ctx context.Context,
	siteIDs []int,
) (map[int]model.Stat, error) {
	if f.getLatestForSitesFn != nil {
		return f.getLatestForSitesFn(ctx, siteIDs)
	}
	return nil, nil
}

func requestWithSiteID(method, path string, siteID int) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	req.SetPathValue("siteID", strconv.Itoa(siteID))
	return req
}

func TestGetStatsBetween_Success(t *testing.T) {
	from := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)

	var gotSiteID int
	var gotFrom, gotTo time.Time

	service := &fakeStatsService{
		getStatsBetweenFn: func(
			_ context.Context,
			siteID int,
			requestFrom, requestTo time.Time,
		) ([]model.Stat, error) {
			gotSiteID = siteID
			gotFrom, gotTo = requestFrom, requestTo
			return []model.Stat{}, nil
		},
	}

	handler := New(service)
	req := requestWithSiteID(
		http.MethodGet,
		"/sites/12/stats?from="+url.QueryEscape(from.Format(time.RFC3339))+
			"&to="+url.QueryEscape(to.Format(time.RFC3339)),
		12,
	)
	rec := httptest.NewRecorder()

	handler.GetStatsBetween(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if gotSiteID != 12 {
		t.Errorf("service received siteID=%d, want 12", gotSiteID)
	}
	if !gotFrom.Equal(from) || !gotTo.Equal(to) {
		t.Errorf("service received range [%v, %v], want [%v, %v]", gotFrom, gotTo, from, to)
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json; charset=utf-8", contentType)
	}
}

func TestGetStatsBetween_InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		path string
		id   int
	}{
		{
			name: "invalid site id",
			path: "/sites/x/stats?from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z",
			id:   0,
		},
		{
			name: "invalid from",
			path: "/sites/1/stats?from=not-a-date&to=2026-01-02T00:00:00Z",
			id:   1,
		},
		{
			name: "invalid to",
			path: "/sites/1/stats?from=2026-01-01T00:00:00Z&to=not-a-date",
			id:   1,
		},
		{
			name: "from is not before to",
			path: "/sites/1/stats?from=2026-01-02T00:00:00Z&to=2026-01-01T00:00:00Z",
			id:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			service := &fakeStatsService{
				getStatsBetweenFn: func(
					context.Context,
					int,
					time.Time,
					time.Time,
				) ([]model.Stat, error) {
					called = true
					return nil, nil
				},
			}
			handler := New(service)

			req := requestWithSiteID(http.MethodGet, tt.path, tt.id)
			rec := httptest.NewRecorder()

			handler.GetStatsBetween(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			if called {
				t.Error("service should not be called for invalid input")
			}
		})
	}
}

func TestGetStatsBetween_ServiceError(t *testing.T) {
	from := "2026-01-01T00:00:00Z"
	to := "2026-01-02T00:00:00Z"

	service := &fakeStatsService{
		getStatsBetweenFn: func(
			context.Context,
			int,
			time.Time,
			time.Time,
		) ([]model.Stat, error) {
			return nil, errors.New("service error")
		},
	}
	handler := New(service)

	req := requestWithSiteID(
		http.MethodGet,
		"/sites/1/stats?from="+from+"&to="+to,
		1,
	)
	rec := httptest.NewRecorder()

	handler.GetStatsBetween(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetDailyStatsBetween_Success(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.January, 3, 0, 0, 0, 0, time.UTC)

	var gotSiteID int
	var gotFrom, gotTo time.Time

	service := &fakeStatsService{
		getDailyStatsBetweenFn: func(
			_ context.Context,
			siteID int,
			requestFrom, requestTo time.Time,
		) ([]model.DailyStat, error) {
			gotSiteID = siteID
			gotFrom, gotTo = requestFrom, requestTo
			return []model.DailyStat{}, nil
		},
	}
	handler := New(service)

	req := requestWithSiteID(
		http.MethodGet,
		"/sites/5/daily-stats?from=2026-01-01&to=2026-01-03",
		5,
	)
	rec := httptest.NewRecorder()

	handler.GetDailyStatsBetween(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if gotSiteID != 5 {
		t.Errorf("service received siteID=%d, want 5", gotSiteID)
	}
	if !gotFrom.Equal(from) || !gotTo.Equal(to) {
		t.Errorf("service received range [%v, %v], want [%v, %v]", gotFrom, gotTo, from, to)
	}
}

func TestGetDailyStatsBetween_InvalidDateRange(t *testing.T) {
	tests := []struct {
		name string
		path string
		id   int
	}{
		{
			name: "invalid from format",
			path: "/sites/1/daily-stats?from=01-01-2026&to=2026-01-02",
			id:   1,
		},
		{
			name: "invalid to format",
			path: "/sites/1/daily-stats?from=2026-01-01&to=01-02-2026",
			id:   1,
		},
		{
			name: "from is not before to",
			path: "/sites/1/daily-stats?from=2026-01-02&to=2026-01-01",
			id:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			service := &fakeStatsService{
				getDailyStatsBetweenFn: func(
					context.Context,
					int,
					time.Time,
					time.Time,
				) ([]model.DailyStat, error) {
					called = true
					return nil, nil
				},
			}
			handler := New(service)

			req := requestWithSiteID(http.MethodGet, tt.path, tt.id)
			rec := httptest.NewRecorder()

			handler.GetDailyStatsBetween(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			if called {
				t.Error("service should not be called for invalid input")
			}
		})
	}
}

func TestGetLatest_Success(t *testing.T) {
	const wantSiteID = 9
	called := false

	service := &fakeStatsService{
		getLatestFn: func(_ context.Context, siteID int) (*model.Stat, error) {
			called = true
			if siteID != wantSiteID {
				t.Errorf("service received siteID=%d, want %d", siteID, wantSiteID)
			}
			return nil, nil
		},
	}
	handler := New(service)

	req := requestWithSiteID(http.MethodGet, "/sites/9/latest", wantSiteID)
	rec := httptest.NewRecorder()

	handler.GetLatest(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !called {
		t.Error("service was not called")
	}
}

func TestGetLatest_ServiceError(t *testing.T) {
	service := &fakeStatsService{
		getLatestFn: func(context.Context, int) (*model.Stat, error) {
			return nil, errors.New("service error")
		},
	}
	handler := New(service)

	req := requestWithSiteID(http.MethodGet, "/sites/1/latest", 1)
	rec := httptest.NewRecorder()

	handler.GetLatest(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestGetLatestForSites_Success(t *testing.T) {
	var gotIDs []int
	service := &fakeStatsService{
		getLatestForSitesFn: func(
			_ context.Context,
			siteIDs []int,
		) (map[int]model.Stat, error) {
			gotIDs = siteIDs
			return map[int]model.Stat{}, nil
		},
	}
	handler := New(service)

	req := httptest.NewRequest(
		http.MethodGet,
		"/stats/latest?site_ids=1,%202,3",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.GetLatestForSites(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if len(gotIDs) != 3 || gotIDs[0] != 1 || gotIDs[1] != 2 || gotIDs[2] != 3 {
		t.Errorf("service received site IDs %v, want [1 2 3]", gotIDs)
	}
}

func TestGetLatestForSites_InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{name: "missing IDs", query: ""},
		{name: "invalid ID", query: "?site_ids=1,nope"},
		{name: "zero ID", query: "?site_ids=1,0"},
		{name: "negative ID", query: "?site_ids=-1"},
		{
			name:  "more than 100 IDs",
			query: "?site_ids=" + strings.Repeat("1,", 100) + "1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			service := &fakeStatsService{
				getLatestForSitesFn: func(
					context.Context,
					[]int,
				) (map[int]model.Stat, error) {
					called = true
					return nil, nil
				},
			}
			handler := New(service)

			req := httptest.NewRequest(http.MethodGet, "/stats/latest"+tt.query, nil)
			rec := httptest.NewRecorder()

			handler.GetLatestForSites(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			if called {
				t.Error("service should not be called for invalid input")
			}
		})
	}
}

func TestGetLatestForSites_ServiceError(t *testing.T) {
	service := &fakeStatsService{
		getLatestForSitesFn: func(
			context.Context,
			[]int,
		) (map[int]model.Stat, error) {
			return nil, errors.New("service error")
		},
	}
	handler := New(service)

	req := httptest.NewRequest(http.MethodGet, "/stats/latest?site_ids=1", nil)
	rec := httptest.NewRecorder()

	handler.GetLatestForSites(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
