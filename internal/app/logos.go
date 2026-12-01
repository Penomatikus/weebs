package app

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// logosLifetime is how long the streaming services' logos are kept before
// the secondary Catalogue is asked again.
const logosLifetime = 24 * time.Hour

// logoCache is the App's copy of the streaming services' logos, by nameKey
// of the service's name.
type logoCache struct {
	mu      sync.Mutex
	logos   map[string]string
	fetched time.Time
}

// addLogos gives every streaming link of t without a logo the logo of its
// service, where the secondary Catalogue has one.
func (a *App) addLogos(ctx context.Context, t *Title) {
	if a.secondary == nil {
		return
	}
	logos := a.providerLogos(ctx)
	add := func(links []catalogue.StreamingLink) {
		for i := range links {
			if links[i].LogoURL == "" {
				links[i].LogoURL = logoOf(logos, links[i].Site)
			}
		}
	}
	add(t.Streaming)
	for _, s := range t.Seasons {
		add(s.Streaming)
	}
}

// logoOf returns the logo of the service called site: the one named alike,
// else the shortest-named one whose name starts with site's ("Amazon" →
// "Amazon Video"); "" when none.
func logoOf(logos map[string]string, site string) string {
	key := nameKey(site)
	if key == "" {
		return ""
	}
	if logo, ok := logos[key]; ok {
		return logo
	}
	best := ""
	for k := range logos {
		if strings.HasPrefix(k, key) && (best == "" || len(k) < len(best) || (len(k) == len(best) && k < best)) {
			best = k
		}
	}
	return logos[best]
}

// providerLogos returns the streaming services' logos by nameKey, fetched at
// most once a day. When fetching fails it keeps the old ones, if any.
func (a *App) providerLogos(ctx context.Context) map[string]string {
	c := &a.logos
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.logos != nil && a.clock.Now().Sub(c.fetched) < logosLifetime {
		return c.logos
	}
	logos, err := a.secondary.ProviderLogos(ctx)
	if err != nil {
		slog.WarnContext(ctx, "secondary Catalogue failed; keeping the old logos", "err", err)
		return c.logos
	}
	byKey := make(map[string]string, len(logos))
	for name, logo := range logos {
		byKey[nameKey(name)] = logo
	}
	c.logos, c.fetched = byKey, a.clock.Now()
	return c.logos
}
