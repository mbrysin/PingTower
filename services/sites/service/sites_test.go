package service

import (
	"context"
	"errors"
	"testing"

	"github.com/mbrysin/PingTower/services/sites/model"
)

type fakeSiteRepository struct {
	createSiteFn     func(context.Context, int, *model.Site) (*model.Site, error)
	getSiteFn        func(context.Context, int) (*model.Site, error)
	sitesListFn      func(context.Context, int, int) ([]model.Site, error)
	updateSiteNameFn func(context.Context, int, int, string) (*model.Site, error)
	setSiteEnabledFn func(context.Context, int, int, bool) (*model.Site, error)
	deleteSiteFn     func(context.Context, int, int) error
}

func (f *fakeSiteRepository) CreateSite(
	ctx context.Context,
	ownerID int,
	site *model.Site,
) (*model.Site, error) {
	if f.createSiteFn != nil {
		return f.createSiteFn(ctx, ownerID, site)
	}
	return site, nil
}

func (f *fakeSiteRepository) GetSite(ctx context.Context, id int) (*model.Site, error) {
	if f.getSiteFn != nil {
		return f.getSiteFn(ctx, id)
	}
	return &model.Site{ID: id}, nil
}

func (f *fakeSiteRepository) SitesList(
	ctx context.Context,
	limit, offset int,
) ([]model.Site, error) {
	if f.sitesListFn != nil {
		return f.sitesListFn(ctx, limit, offset)
	}
	return nil, nil
}

func (f *fakeSiteRepository) UpdateSiteName(
	ctx context.Context,
	ownerID, id int,
	name string,
) (*model.Site, error) {
	if f.updateSiteNameFn != nil {
		return f.updateSiteNameFn(ctx, ownerID, id, name)
	}
	return &model.Site{ID: id, Name: name}, nil
}

func (f *fakeSiteRepository) SetSiteEnabled(
	ctx context.Context,
	ownerID, id int,
	enabled bool,
) (*model.Site, error) {
	if f.setSiteEnabledFn != nil {
		return f.setSiteEnabledFn(ctx, ownerID, id, enabled)
	}
	return &model.Site{ID: id, Enabled: enabled}, nil
}

func (f *fakeSiteRepository) DeleteSite(
	ctx context.Context,
	ownerID, id int,
) error {
	if f.deleteSiteFn != nil {
		return f.deleteSiteFn(ctx, ownerID, id)
	}
	return nil
}

func TestSiteService_Create(t *testing.T) {
	tests := []struct {
		name     string
		siteName string
		rawURL   string
		wantErr  bool
		wantName string
		wantURL  string
	}{
		{
			name:     "valid site trims input",
			siteName: "  Example  ",
			rawURL:   "  https://example.com  ",
			wantName: "Example",
			wantURL:  "https://example.com",
		},
		{
			name:     "empty name",
			siteName: "   ",
			rawURL:   "https://example.com",
			wantErr:  true,
		},
		{
			name:     "invalid URL",
			siteName: "Example",
			rawURL:   "not-a-url",
			wantErr:  true,
		},
		{
			name:     "unsupported scheme",
			siteName: "Example",
			rawURL:   "ftp://example.com",
			wantErr:  true,
		},
		{
			name:     "URL without hostname",
			siteName: "Example",
			rawURL:   "https:///path",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const ownerID = 7

			var got *model.Site
			var gotOwnerID int

			repo := &fakeSiteRepository{
				createSiteFn: func(
					_ context.Context,
					gotID int,
					site *model.Site,
				) (*model.Site, error) {
					gotOwnerID = gotID
					got = site
					return site, nil
				},
			}
			service := NewSiteService(repo)

			created, err := service.Create(
				context.Background(),
				ownerID,
				tt.siteName,
				tt.rawURL,
			)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidSite) {
					t.Fatalf("Create() error = %v, want ErrInvalidSite", err)
				}
				if got != nil {
					t.Fatal("repository CreateSite() was called for invalid input")
				}
				return
			}

			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if got == nil {
				t.Fatal("repository CreateSite() was not called")
			}
			if gotOwnerID != ownerID {
				t.Errorf("repository received ownerID=%d, want %d", gotOwnerID, ownerID)
			}
			if created.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", created.Name, tt.wantName)
			}
			if created.URL != tt.wantURL {
				t.Errorf("URL = %q, want %q", created.URL, tt.wantURL)
			}
			if created.OwnerID == nil || *created.OwnerID != ownerID {
				t.Errorf("OwnerID = %v, want %d", created.OwnerID, ownerID)
			}
		})
	}
}

func TestSiteService_Create_InvalidOwnerID(t *testing.T) {
	called := false
	service := NewSiteService(&fakeSiteRepository{
		createSiteFn: func(context.Context, int, *model.Site) (*model.Site, error) {
			called = true
			return nil, nil
		},
	})

	_, err := service.Create(context.Background(), 0, "Example", "https://example.com")
	if !errors.Is(err, ErrInvalidSite) {
		t.Errorf("Create() error = %v, want ErrInvalidSite", err)
	}
	if called {
		t.Error("repository CreateSite() should not be called")
	}
}

func TestSiteService_Create_RepositoryError(t *testing.T) {
	repoErr := errors.New("database error")
	service := NewSiteService(&fakeSiteRepository{
		createSiteFn: func(context.Context, int, *model.Site) (*model.Site, error) {
			return nil, repoErr
		},
	})

	_, err := service.Create(context.Background(), 7, "Example", "https://example.com")
	if !errors.Is(err, repoErr) {
		t.Fatalf("Create() error = %v, want %v", err, repoErr)
	}
}

func TestSiteService_Get(t *testing.T) {
	t.Run("valid id delegates to repository", func(t *testing.T) {
		const wantID = 42
		var gotID int

		service := NewSiteService(&fakeSiteRepository{
			getSiteFn: func(_ context.Context, id int) (*model.Site, error) {
				gotID = id
				return &model.Site{ID: id}, nil
			},
		})

		site, err := service.Get(context.Background(), wantID)
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if gotID != wantID {
			t.Errorf("repository received id=%d, want %d", gotID, wantID)
		}
		if site.ID != wantID {
			t.Errorf("Get() returned id=%d, want %d", site.ID, wantID)
		}
	})

	for _, id := range []int{0, -1} {
		t.Run("invalid id", func(t *testing.T) {
			called := false
			service := NewSiteService(&fakeSiteRepository{
				getSiteFn: func(context.Context, int) (*model.Site, error) {
					called = true
					return nil, nil
				},
			})

			_, err := service.Get(context.Background(), id)
			if !errors.Is(err, ErrInvalidSite) {
				t.Errorf("Get() error = %v, want ErrInvalidSite", err)
			}
			if called {
				t.Error("repository GetSite() should not be called")
			}
		})
	}
}

func TestSiteService_List(t *testing.T) {
	var gotLimit, gotOffset int
	wantSites := []model.Site{{ID: 1, Name: "Example"}}

	service := NewSiteService(&fakeSiteRepository{
		sitesListFn: func(_ context.Context, limit, offset int) ([]model.Site, error) {
			gotLimit, gotOffset = limit, offset
			return wantSites, nil
		},
	})

	sites, err := service.List(context.Background(), 20, 5)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if gotLimit != 20 || gotOffset != 5 {
		t.Errorf("repository received limit=%d offset=%d, want limit=20 offset=5", gotLimit, gotOffset)
	}
	if len(sites) != 1 || sites[0].ID != wantSites[0].ID {
		t.Errorf("List() = %#v, want %#v", sites, wantSites)
	}
}

func TestSiteService_UpdateName(t *testing.T) {
	t.Run("trims name and delegates with owner id", func(t *testing.T) {
		var gotOwnerID, gotID int
		var gotName string

		service := NewSiteService(&fakeSiteRepository{
			updateSiteNameFn: func(
				_ context.Context,
				ownerID, id int,
				name string,
			) (*model.Site, error) {
				gotOwnerID, gotID, gotName = ownerID, id, name
				return &model.Site{ID: id, Name: name}, nil
			},
		})

		site, err := service.UpdateName(context.Background(), 7, 12, "  New name  ")
		if err != nil {
			t.Fatalf("UpdateName() error = %v", err)
		}
		if gotOwnerID != 7 || gotID != 12 || gotName != "New name" {
			t.Errorf(
				"repository received ownerID=%d id=%d name=%q; want ownerID=7 id=12 name=%q",
				gotOwnerID,
				gotID,
				gotName,
				"New name",
			)
		}
		if site.Name != "New name" {
			t.Errorf("Name = %q, want %q", site.Name, "New name")
		}
	})

	tests := []struct {
		name    string
		ownerID int
		id      int
		text    string
	}{
		{name: "invalid owner id", ownerID: 0, id: 1, text: "Name"},
		{name: "zero site id", ownerID: 7, id: 0, text: "Name"},
		{name: "negative site id", ownerID: 7, id: -1, text: "Name"},
		{name: "empty name", ownerID: 7, id: 1, text: "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			service := NewSiteService(&fakeSiteRepository{
				updateSiteNameFn: func(context.Context, int, int, string) (*model.Site, error) {
					called = true
					return nil, nil
				},
			})

			_, err := service.UpdateName(
				context.Background(),
				tt.ownerID,
				tt.id,
				tt.text,
			)
			if !errors.Is(err, ErrInvalidSite) {
				t.Errorf("UpdateName() error = %v, want ErrInvalidSite", err)
			}
			if called {
				t.Error("repository UpdateSiteName() should not be called")
			}
		})
	}
}

func TestSiteService_SetEnabled(t *testing.T) {
	var gotOwnerID, gotID int
	var gotEnabled bool

	service := NewSiteService(&fakeSiteRepository{
		setSiteEnabledFn: func(
			_ context.Context,
			ownerID, id int,
			enabled bool,
		) (*model.Site, error) {
			gotOwnerID, gotID, gotEnabled = ownerID, id, enabled
			return &model.Site{ID: id, Enabled: enabled}, nil
		},
	})

	site, err := service.SetEnabled(context.Background(), 7, 8, true)
	if err != nil {
		t.Fatalf("SetEnabled() error = %v", err)
	}
	if gotOwnerID != 7 || gotID != 8 || !gotEnabled {
		t.Errorf(
			"repository received ownerID=%d id=%d enabled=%t, want ownerID=7 id=8 enabled=true",
			gotOwnerID,
			gotID,
			gotEnabled,
		)
	}
	if !site.Enabled {
		t.Error("SetEnabled() returned a disabled site")
	}
}

func TestSiteService_SetEnabled_InvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		ownerID int
		id      int
	}{
		{name: "invalid owner id", ownerID: 0, id: 7},
		{name: "zero site id", ownerID: 7, id: 0},
		{name: "negative site id", ownerID: 7, id: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			service := NewSiteService(&fakeSiteRepository{
				setSiteEnabledFn: func(context.Context, int, int, bool) (*model.Site, error) {
					called = true
					return nil, nil
				},
			})

			_, err := service.SetEnabled(
				context.Background(),
				tt.ownerID,
				tt.id,
				true,
			)
			if !errors.Is(err, ErrInvalidSite) {
				t.Errorf("SetEnabled() error = %v, want ErrInvalidSite", err)
			}
			if called {
				t.Error("repository SetSiteEnabled() should not be called")
			}
		})
	}
}

func TestSiteService_Delete(t *testing.T) {
	var gotOwnerID, gotID int
	service := NewSiteService(&fakeSiteRepository{
		deleteSiteFn: func(_ context.Context, ownerID, id int) error {
			gotOwnerID, gotID = ownerID, id
			return nil
		},
	})

	if err := service.Delete(context.Background(), 7, 9); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if gotOwnerID != 7 || gotID != 9 {
		t.Errorf(
			"repository received ownerID=%d id=%d, want ownerID=7 id=9",
			gotOwnerID,
			gotID,
		)
	}
}

func TestSiteService_Delete_InvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		ownerID int
		id      int
	}{
		{name: "invalid owner id", ownerID: 0, id: 9},
		{name: "zero site id", ownerID: 7, id: 0},
		{name: "negative site id", ownerID: 7, id: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			service := NewSiteService(&fakeSiteRepository{
				deleteSiteFn: func(context.Context, int, int) error {
					called = true
					return nil
				},
			})

			err := service.Delete(context.Background(), tt.ownerID, tt.id)
			if !errors.Is(err, ErrInvalidSite) {
				t.Errorf("Delete() error = %v, want ErrInvalidSite", err)
			}
			if called {
				t.Error("repository DeleteSite() should not be called")
			}
		})
	}
}
