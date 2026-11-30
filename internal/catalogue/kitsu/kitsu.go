// Package kitsu is the production adapter for the primary Catalogue, Kitsu's
// public JSON:API (https://kitsu.app/api/edge). It only fetches and reshapes
// data; deciding what is a Season or a Related Title is the Title Builder's job.
package kitsu

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// DefaultBaseURL is Kitsu's public API.
const DefaultBaseURL = "https://kitsu.app/api/edge"

// Client talks to the Kitsu API.
type Client struct {
	http    *http.Client
	baseURL string
}

// New returns a Client for baseURL (usually DefaultBaseURL).
func New(httpClient *http.Client, baseURL string) *Client {
	return &Client{http: httpClient, baseURL: strings.TrimSuffix(baseURL, "/")}
}

// FetchGraph fetches everything the Title Builder needs for the entry with
// the given id: the entry itself, every entry reachable from it through
// sequel and prequel relations (its chain), and a summary of every anime
// entry directly related to the chain. The selected entry and the chain's
// TV and ONA entries are Detailed: their Episodes and streaming links are
// fetched too.
func (c *Client) FetchGraph(ctx context.Context, id string) ([]catalogue.Entry, error) {
	entries := map[string]*catalogue.Entry{}

	selected, err := c.fetchEntry(ctx, id)
	if err != nil {
		return nil, err
	}
	entries[id] = selected

	var order []string // chain entries in the order they were found
	queue := []string{id}
	seen := map[string]bool{id: true}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)

		rels, neighbours, err := c.fetchRelations(ctx, cur)
		if err != nil {
			return nil, err
		}
		entries[cur].Relations = rels
		for nid, n := range neighbours {
			if _, ok := entries[nid]; !ok {
				entries[nid] = n
			}
		}
		for _, r := range rels {
			if (r.Role == catalogue.RoleSequel || r.Role == catalogue.RolePrequel) && !seen[r.ID] {
				seen[r.ID] = true
				queue = append(queue, r.ID)
			}
		}
	}

	for _, cid := range order {
		e := entries[cid]
		if cid != id && e.Subtype != catalogue.SubtypeTV && e.Subtype != catalogue.SubtypeONA {
			continue
		}
		if e.Episodes, err = c.fetchEpisodes(ctx, cid); err != nil {
			return nil, err
		}
		if e.Streaming, err = c.fetchStreaming(ctx, cid); err != nil {
			return nil, err
		}
		e.Detailed = true
	}

	out := make([]catalogue.Entry, 0, len(entries))
	for _, cid := range order {
		out = append(out, *entries[cid])
	}
	for eid, e := range entries {
		if !seen[eid] {
			out = append(out, *e)
		}
	}
	return out, nil
}

const animeFields = "canonicalTitle,subtype,episodeCount,startDate,status,posterImage"

type animeAttributes struct {
	CanonicalTitle string  `json:"canonicalTitle"`
	Subtype        string  `json:"subtype"`
	EpisodeCount   *int    `json:"episodeCount"`
	StartDate      *string `json:"startDate"`
	Status         string  `json:"status"`
	PosterImage    *struct {
		Large    string `json:"large"`
		Original string `json:"original"`
	} `json:"posterImage"`
}

func (a animeAttributes) entry(id string) *catalogue.Entry {
	e := &catalogue.Entry{
		ID:      id,
		Name:    a.CanonicalTitle,
		Subtype: catalogue.Subtype(a.Subtype),
		Status:  a.Status,
	}
	if a.EpisodeCount != nil {
		e.EpisodeCount = *a.EpisodeCount
	}
	if a.StartDate != nil {
		e.StartDate = *a.StartDate
	}
	if a.PosterImage != nil {
		e.CoverURL = a.PosterImage.Large
		if e.CoverURL == "" {
			e.CoverURL = a.PosterImage.Original
		}
	}
	return e
}

func (c *Client) fetchEntry(ctx context.Context, id string) (*catalogue.Entry, error) {
	var doc struct {
		Data resource `json:"data"`
	}
	q := url.Values{"fields[anime]": {animeFields}}
	if err := c.get(ctx, c.baseURL+"/anime/"+url.PathEscape(id)+"?"+q.Encode(), &doc); err != nil {
		return nil, err
	}
	var a animeAttributes
	if err := json.Unmarshal(doc.Data.Attributes, &a); err != nil {
		return nil, fmt.Errorf("kitsu: anime %s: %w", id, err)
	}
	return a.entry(id), nil
}

// fetchRelations returns the anime relations of entry id and a summary entry
// for each related anime. Relations to manga are dropped.
func (c *Client) fetchRelations(ctx context.Context, id string) ([]catalogue.Relation, map[string]*catalogue.Entry, error) {
	q := url.Values{
		"include":                    {"destination"},
		"page[limit]":                {"20"},
		"fields[anime]":              {animeFields},
		"fields[manga]":              {"canonicalTitle"},
		"fields[mediaRelationships]": {"role,destination"},
	}
	var rels []catalogue.Relation
	neighbours := map[string]*catalogue.Entry{}
	err := c.eachPage(ctx, c.baseURL+"/anime/"+url.PathEscape(id)+"/media-relationships?"+q.Encode(), func(p page) error {
		for _, inc := range p.Included {
			if inc.Type != "anime" {
				continue
			}
			var a animeAttributes
			if err := json.Unmarshal(inc.Attributes, &a); err != nil {
				return fmt.Errorf("anime %s: %w", inc.ID, err)
			}
			neighbours[inc.ID] = a.entry(inc.ID)
		}
		for _, r := range p.Data {
			var attrs struct {
				Role string `json:"role"`
			}
			if err := json.Unmarshal(r.Attributes, &attrs); err != nil {
				return err
			}
			dest, err := r.relationship("destination")
			if err != nil {
				return err
			}
			if dest.Type != "anime" {
				continue
			}
			rels = append(rels, catalogue.Relation{Role: catalogue.Role(attrs.Role), ID: dest.ID})
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("kitsu: relations of %s: %w", id, err)
	}
	return rels, neighbours, nil
}

func (c *Client) fetchEpisodes(ctx context.Context, id string) ([]catalogue.Episode, error) {
	q := url.Values{
		"page[limit]":      {"20"},
		"sort":             {"number"},
		"fields[episodes]": {"number,canonicalTitle,airdate"},
	}
	var eps []catalogue.Episode
	err := c.eachPage(ctx, c.baseURL+"/anime/"+url.PathEscape(id)+"/episodes?"+q.Encode(), func(p page) error {
		for _, r := range p.Data {
			var a struct {
				Number         *int    `json:"number"`
				CanonicalTitle *string `json:"canonicalTitle"`
				Airdate        *string `json:"airdate"`
			}
			if err := json.Unmarshal(r.Attributes, &a); err != nil {
				return err
			}
			if a.Number == nil || *a.Number < 1 {
				continue
			}
			ep := catalogue.Episode{Number: *a.Number}
			if a.CanonicalTitle != nil {
				ep.Title = strings.TrimSpace(*a.CanonicalTitle)
			}
			if a.Airdate != nil {
				ep.AirDate = *a.Airdate
			}
			eps = append(eps, ep)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("kitsu: episodes of %s: %w", id, err)
	}
	return eps, nil
}

func (c *Client) fetchStreaming(ctx context.Context, id string) ([]catalogue.StreamingLink, error) {
	q := url.Values{"include": {"streamer"}, "page[limit]": {"20"}}
	var links []catalogue.StreamingLink
	err := c.eachPage(ctx, c.baseURL+"/anime/"+url.PathEscape(id)+"/streaming-links?"+q.Encode(), func(p page) error {
		sites := map[string]string{}
		for _, inc := range p.Included {
			var a struct {
				SiteName string `json:"siteName"`
			}
			if err := json.Unmarshal(inc.Attributes, &a); err != nil {
				return err
			}
			sites[inc.ID] = a.SiteName
		}
		for _, r := range p.Data {
			var a struct {
				URL string `json:"url"`
			}
			if err := json.Unmarshal(r.Attributes, &a); err != nil {
				return err
			}
			streamer, err := r.relationship("streamer")
			if err != nil {
				return err
			}
			links = append(links, catalogue.StreamingLink{Site: sites[streamer.ID], URL: a.URL})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("kitsu: streaming links of %s: %w", id, err)
	}
	return links, nil
}

// JSON:API plumbing.

type resource struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	Attributes    json.RawMessage `json:"attributes"`
	Relationships map[string]struct {
		Data *identifier `json:"data"`
	} `json:"relationships"`
}

type identifier struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

func (r resource) relationship(name string) (identifier, error) {
	rel, ok := r.Relationships[name]
	if !ok || rel.Data == nil {
		return identifier{}, fmt.Errorf("%s %s has no %s", r.Type, r.ID, name)
	}
	return *rel.Data, nil
}

type page struct {
	Data     []resource `json:"data"`
	Included []resource `json:"included"`
	Links    struct {
		Next string `json:"next"`
	} `json:"links"`
}

func (c *Client) eachPage(ctx context.Context, u string, fn func(page) error) error {
	for u != "" {
		var p page
		if err := c.get(ctx, u, &p); err != nil {
			return err
		}
		if err := fn(p); err != nil {
			return err
		}
		u = p.Links.Next
	}
	return nil
}

func (c *Client) get(ctx context.Context, u string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.api+json")
	req.Header.Set("User-Agent", "weebs")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("kitsu: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("kitsu: GET %s: %s", u, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		return fmt.Errorf("kitsu: decode %s: %w", u, err)
	}
	return nil
}
