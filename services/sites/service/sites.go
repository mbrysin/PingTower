package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mbrysin/PingTower/services/sites/model"
	"github.com/mbrysin/PingTower/services/sites/repo"
)

const (
	maxSiteNameLength = 100
	maxSiteURLBytes   = 2048
)

var (
	ErrInvalidSite  = errors.New("invalid site")
	ErrSiteNotFound = errors.New("site not found")
	ErrSiteExists   = errors.New("site exists")
)

type SiteRepository interface {
	CreateSite(ctx context.Context, site *model.Site) (*model.Site, error)
	GetSite(ctx context.Context, id int) (*model.Site, error)
	SitesList(ctx context.Context, limit, offset int) ([]model.Site, error)
	UpdateSiteName(ctx context.Context, id int, name string) (*model.Site, error)
	SetSiteEnabled(ctx context.Context, id int, enabled bool) (*model.Site, error)
	DeleteSite(ctx context.Context, id int) error
}

type SiteService struct {
	sites SiteRepository
}

func NewSiteService(sites SiteRepository) *SiteService {
	return &SiteService{sites: sites}
}

func (s *SiteService) Create(ctx context.Context, name string, rawURL string) (*model.Site, error) {
	name = strings.TrimSpace(name)
	rawURL = strings.TrimSpace(rawURL)

	if name == "" || utf8.RuneCountInString(name) > maxSiteNameLength ||
		!validURL(rawURL) || len(rawURL) > maxSiteURLBytes {
		return nil, ErrInvalidSite
	}

	return s.sites.CreateSite(ctx, &model.Site{
		Name: name,
		URL:  rawURL,
	})
}

func validURL(rawURL string) bool {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	if u.User != nil {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if u.Hostname() == "" {
		return false
	}
	if u.Port() != "" {
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65535 {
			return false
		}
	}

	return true
}

func (s *SiteService) Get(ctx context.Context, id int) (*model.Site, error) {
	if id <= 0 {
		return nil, ErrInvalidSite
	}

	site, err := s.sites.GetSite(ctx, id)
	if errors.Is(err, repo.ErrSiteNotFound) {
		return nil, ErrSiteNotFound
	}
	if err != nil {
		return nil, err
	}

	return site, nil
}

func (s *SiteService) List(ctx context.Context, limit, offset int) ([]model.Site, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("list sites: limit must be greater than 0")
	}
	if offset < 0 {
		return nil, fmt.Errorf("list sites: offset must not be negative")
	}
	return s.sites.SitesList(ctx, limit, offset)
}

func (s *SiteService) UpdateName(ctx context.Context, id int, name string) (*model.Site, error) {
	name = strings.TrimSpace(name)
	if id <= 0 || name == "" || utf8.RuneCountInString(name) > maxSiteNameLength {
		return nil, ErrInvalidSite
	}

	return s.sites.UpdateSiteName(ctx, id, name)
}

func (s *SiteService) SetEnabled(ctx context.Context, id int, enabled bool) (*model.Site, error) {
	if id <= 0 {
		return nil, ErrInvalidSite
	}

	return s.sites.SetSiteEnabled(ctx, id, enabled)
}

func (s *SiteService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return ErrInvalidSite
	}

	return s.sites.DeleteSite(ctx, id)
}
