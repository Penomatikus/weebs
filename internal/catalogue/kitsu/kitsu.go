// Package kitsu is the production adapter for the primary Catalogue, Kitsu's
// public JSON:API (https://kitsu.app/api/edge). It only fetches and reshapes
// data; deciding what is a Season or a Related Title is the Title Builder's job.
package kitsu

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// DefaultBaseURL is Kitsu's public API.
const DefaultBaseURL = "https://kitsu.app/api/edge"

// pageLimit is the largest page size Kitsu allows.
const pageLimit = "20"

// searchLimit is how many hits Search returns.
const searchLimit = "10"

// popularOffsets are the offsets of the pages of most popular anime Popular
// fetches: two pages, so 40 entries.
var popularOffsets = []string{"0", pageLimit}

// animeFields are the anime attributes every request asks for.
const animeFields = "canonicalTitle,titles,abbreviatedTitles,subtype,episodeCount,episodeLength,startDate,status,posterImage"

// Client talks to the Kitsu API.
type Client struct {
	http    *http.Client
	baseURL string
}

// New returns a Client that sends requests with httpClient to baseURL
// (usually DefaultBaseURL).
func New(httpClient *http.Client, baseURL string) *Client {
	return &Client{http: httpClient, baseURL: strings.TrimSuffix(baseURL, "/")}
}

// Search returns the entries Kitsu finds for query, best match first, without
// relations or details. Kitsu lists one hit per season, movie, special, ...
func (c *Client) Search(ctx context.Context, query string) ([]catalogue.Entry, error) {
	q := url.Values{
		"filter[text]":  {query},
		"page[limit]":   {searchLimit},
		"fields[anime]": {animeFields},
	}
	p, err := c.getPage(ctx, c.baseURL+"/anime?"+q.Encode())
	if err != nil {
		return nil, err
	}
	return entriesOf(p.Data)
}

// Popular returns Kitsu's most popular anime, most popular first, without
// relations or details. Kitsu lists one entry per season, movie, special, ...
func (c *Client) Popular(ctx context.Context) ([]catalogue.Entry, error) {
	urls := make([]string, len(popularOffsets))
	for i, offset := range popularOffsets {
		q := url.Values{
			"sort":          {"popularityRank"},
			"page[limit]":   {pageLimit},
			"page[offset]":  {offset},
			"fields[anime]": {animeFields},
		}
		urls[i] = c.baseURL + "/anime?" + q.Encode()
	}
	pages, err := c.getPages(ctx, urls)
	if err != nil {
		return nil, err
	}
	var popular []catalogue.Entry
	for _, p := range pages {
		entries, err := entriesOf(p.Data)
		if err != nil {
			return nil, err
		}
		popular = append(popular, entries...)
	}
	return popular, nil
}

// entriesOf turns a page of anime resources into entries.
func entriesOf(data []resource) ([]catalogue.Entry, error) {
	entries := make([]catalogue.Entry, 0, len(data))
	for _, r := range data {
		var a animeAttributes
		if err := json.Unmarshal(r.Attributes, &a); err != nil {
			return nil, fmt.Errorf("kitsu: anime %s: %w", r.ID, err)
		}
		entries = append(entries, *a.entry(r.ID))
	}
	return entries, nil
}

// FetchChain fetches the entry with the given id and every entry reachable
// from it through sequel and prequel relations, in the order walked, with
// their Relations but without details. It is the cheap part of FetchGraph.
func (c *Client) FetchChain(ctx context.Context, id string) ([]catalogue.Entry, error) {
	selected, err := c.fetchEntry(ctx, id)
	if err != nil {
		return nil, err
	}
	chain, _, err := c.walkChain(ctx, selected)
	if err != nil {
		return nil, err
	}
	out := make([]catalogue.Entry, len(chain))
	for i, e := range chain {
		out[i] = *e
	}
	return out, nil
}

// FetchGraph fetches everything the Title Builder needs for the entry with
// the given id: the entry itself, every entry reachable from it through
// sequel and prequel relations (its chain), and a summary of every anime
// entry directly related to the chain. The selected entry and the chain's
// TV and ONA entries are Detailed: their Episodes and streaming links are
// fetched too. A selected entry that isn't TV or ONA (a movie, special or
// OVA) makes a Title of its own, so its chain is not walked: it is the only
// chain entry.
//
// The chain comes first in the result, in the order it was walked from the
// selected entry, followed by the related entries ordered by id. It returns
// catalogue.ErrNotFound when Kitsu has no entry with that id.
func (c *Client) FetchGraph(ctx context.Context, id string) ([]catalogue.Entry, error) {
	selected, err := c.fetchEntry(ctx, id)
	if err != nil {
		return nil, err
	}
	chain, neighbours, err := c.walk(ctx, selected)
	if err != nil {
		return nil, err
	}
	var detailed []*catalogue.Entry
	for _, e := range chain {
		if e == selected || isSeries(e) {
			detailed = append(detailed, e)
		}
	}
	if err := c.fetchAllDetails(ctx, detailed); err != nil {
		return nil, err
	}

	out := make([]catalogue.Entry, 0, len(chain)+len(neighbours))
	for _, e := range chain {
		out = append(out, *e)
	}
	for _, nid := range slices.Sorted(maps.Keys(neighbours)) {
		out = append(out, *neighbours[nid])
	}
	return out, nil
}

// walk returns what the Title Builder needs around selected. A TV or ONA
// entry makes a Title from its whole chain, so walk returns that chain and
// its neighbours. Any other entry makes a Title of its own, so only its own
// relations are fetched: the chain is just selected.
func (c *Client) walk(ctx context.Context, selected *catalogue.Entry) ([]*catalogue.Entry, map[string]*catalogue.Entry, error) {
	if isSeries(selected) {
		return c.walkChain(ctx, selected)
	}
	rels, related, err := c.fetchRelations(ctx, selected.ID)
	if err != nil {
		return nil, nil, err
	}
	selected.Relations = rels
	delete(related, selected.ID)
	return []*catalogue.Entry{selected}, related, nil
}

// isSeries reports whether e is a TV or ONA entry, the kind that can be a
// Season.
func isSeries(e *catalogue.Entry) bool {
	return e.Subtype == catalogue.SubtypeTV || e.Subtype == catalogue.SubtypeONA
}

// walkChain follows sequel and prequel relations from start, filling in the
// Relations of every chain entry. It returns the chain in the order walked
// and, by id, the entries related to the chain that are not on it.
func (c *Client) walkChain(ctx context.Context, start *catalogue.Entry) ([]*catalogue.Entry, map[string]*catalogue.Entry, error) {
	chain := []*catalogue.Entry{start}
	onChain := map[string]bool{start.ID: true}
	neighbours := map[string]*catalogue.Entry{}

	for i := 0; i < len(chain); i++ {
		cur := chain[i]
		rels, related, err := c.fetchRelations(ctx, cur.ID)
		if err != nil {
			return nil, nil, err
		}
		cur.Relations = rels
		for rid, r := range related {
			if _, known := neighbours[rid]; !known && !onChain[rid] {
				neighbours[rid] = r
			}
		}
		for _, r := range rels {
			next, ok := neighbours[r.ID]
			if ok && (r.Role == catalogue.RoleSequel || r.Role == catalogue.RolePrequel) {
				onChain[r.ID] = true
				chain = append(chain, next)
				delete(neighbours, r.ID)
			}
		}
	}
	return chain, neighbours, nil
}

// maxParallelDetails caps how many entries' details are fetched at once.
// Each may fetch several pages in parallel itself.
const maxParallelDetails = 3

// fetchAllDetails fetches the details of every entry in entries,
// maxParallelDetails at a time.
func (c *Client) fetchAllDetails(ctx context.Context, entries []*catalogue.Entry) error {
	errs := make([]error, len(entries))
	slots := make(chan struct{}, maxParallelDetails)
	var wg sync.WaitGroup
	for i, e := range entries {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			errs[i] = c.fetchDetails(ctx, e)
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

// fetchDetails fills in e's Episodes and streaming links and marks it
// Detailed.
func (c *Client) fetchDetails(ctx context.Context, e *catalogue.Entry) error {
	var err error
	if e.Episodes, err = c.fetchEpisodes(ctx, e.ID); err != nil {
		return err
	}
	if e.Streaming, err = c.fetchStreaming(ctx, e.ID); err != nil {
		return err
	}
	e.Detailed = true
	return nil
}

// animeAttributes are the attributes of a Kitsu anime resource that weebs
// reads.
type animeAttributes struct {
	CanonicalTitle string            `json:"canonicalTitle"`
	Titles         map[string]string `json:"titles"`
	Abbreviated    []string          `json:"abbreviatedTitles"`
	Subtype        string            `json:"subtype"`
	EpisodeCount   *int              `json:"episodeCount"`
	EpisodeLength  *int              `json:"episodeLength"`
	StartDate      *string           `json:"startDate"`
	Status         string            `json:"status"`
	PosterImage    *struct {
		Large    string `json:"large"`
		Original string `json:"original"`
	} `json:"posterImage"`
}

// altNames returns the entry's titles in every language, ordered by
// language, then its abbreviations, once each and without the names given.
func (a animeAttributes) altNames(known ...string) []string {
	var names []string
	add := func(n string) {
		n = strings.TrimSpace(n)
		if n != "" && !slices.Contains(known, n) && !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	for _, lang := range slices.Sorted(maps.Keys(a.Titles)) {
		add(a.Titles[lang])
	}
	for _, n := range a.Abbreviated {
		add(n)
	}
	return names
}

func (a animeAttributes) entry(id string) *catalogue.Entry {
	e := &catalogue.Entry{
		ID:          id,
		Name:        a.CanonicalTitle,
		EnglishName: cmp.Or(a.Titles["en"], a.Titles["en_us"]),
		Subtype:     catalogue.Subtype(a.Subtype),
		Status:      a.Status,
	}
	e.AltNames = a.altNames(e.Name, e.EnglishName)
	if a.EpisodeCount != nil {
		e.EpisodeCount = *a.EpisodeCount
	}
	if a.EpisodeLength != nil {
		e.EpisodeLength = *a.EpisodeLength
	}
	if a.StartDate != nil {
		e.StartDate = *a.StartDate
	}
	if a.PosterImage != nil {
		e.CoverURL = cmp.Or(a.PosterImage.Large, a.PosterImage.Original)
	}
	return e
}

func (c *Client) fetchEntry(ctx context.Context, id string) (*catalogue.Entry, error) {
	var doc struct {
		Data resource `json:"data"`
	}
	q := url.Values{"fields[anime]": {animeFields}}
	if err := c.get(ctx, c.animeURL(id, "", q), &doc); err != nil {
		return nil, err
	}
	var a animeAttributes
	if err := json.Unmarshal(doc.Data.Attributes, &a); err != nil {
		return nil, fmt.Errorf("kitsu: anime %s: %w", id, err)
	}
	return a.entry(id), nil
}

// fetchRelations returns the anime relations of entry id and, by id, a
// summary entry for each related anime. Relations to manga are dropped.
func (c *Client) fetchRelations(ctx context.Context, id string) ([]catalogue.Relation, map[string]*catalogue.Entry, error) {
	q := url.Values{
		"include":                    {"destination"},
		"page[limit]":                {pageLimit},
		"fields[anime]":              {animeFields},
		"fields[manga]":              {"canonicalTitle"},
		"fields[mediaRelationships]": {"role,destination"},
	}
	var rels []catalogue.Relation
	related := map[string]*catalogue.Entry{}
	err := c.eachPage(ctx, c.animeURL(id, "media-relationships", q), func(p page) error {
		for _, inc := range p.Included {
			if inc.Type != "anime" {
				continue
			}
			var a animeAttributes
			if err := json.Unmarshal(inc.Attributes, &a); err != nil {
				return fmt.Errorf("anime %s: %w", inc.ID, err)
			}
			related[inc.ID] = a.entry(inc.ID)
		}
		for _, r := range p.Data {
			var a struct {
				Role string `json:"role"`
			}
			if err := json.Unmarshal(r.Attributes, &a); err != nil {
				return err
			}
			dest, err := r.relationship("destination")
			if err != nil {
				return err
			}
			if dest.Type == "anime" {
				rels = append(rels, catalogue.Relation{Role: catalogue.Role(a.Role), ID: dest.ID})
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("kitsu: relations of %s: %w", id, err)
	}
	return rels, related, nil
}

// fetchEpisodes returns the episodes Kitsu lists for entry id, ordered by
// number. Episodes without a positive number are dropped.
func (c *Client) fetchEpisodes(ctx context.Context, id string) ([]catalogue.Episode, error) {
	q := url.Values{
		"page[limit]":      {pageLimit},
		"sort":             {"number"},
		"fields[episodes]": {"number,canonicalTitle,airdate,length"},
	}
	var eps []catalogue.Episode
	err := c.eachPage(ctx, c.animeURL(id, "episodes", q), func(p page) error {
		for _, r := range p.Data {
			var a struct {
				Number         *int    `json:"number"`
				CanonicalTitle *string `json:"canonicalTitle"`
				Airdate        *string `json:"airdate"`
				Length         *int    `json:"length"`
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
			if a.Length != nil {
				ep.Length = *a.Length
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

// fetchStreaming returns where entry id can be watched.
func (c *Client) fetchStreaming(ctx context.Context, id string) ([]catalogue.StreamingLink, error) {
	q := url.Values{"include": {"streamer"}, "page[limit]": {pageLimit}}
	var links []catalogue.StreamingLink
	err := c.eachPage(ctx, c.animeURL(id, "streaming-links", q), func(p page) error {
		sites := map[string]string{} // streamer id -> site name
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

// animeURL is the URL of anime id, or of its sub-resource when sub is set,
// with query q.
func (c *Client) animeURL(id, sub string, q url.Values) string {
	u := c.baseURL + "/anime/" + url.PathEscape(id)
	if sub != "" {
		u += "/" + sub
	}
	return u + "?" + q.Encode()
}

// JSON:API plumbing.

// resource is one JSON:API resource object.
type resource struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	Attributes    json.RawMessage `json:"attributes"`
	Relationships map[string]struct {
		Data *identifier `json:"data"`
	} `json:"relationships"`
}

// identifier is a JSON:API resource identifier.
type identifier struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// relationship returns the resource that r's to-one relationship name points
// at.
func (r resource) relationship(name string) (identifier, error) {
	rel, ok := r.Relationships[name]
	if !ok || rel.Data == nil {
		return identifier{}, fmt.Errorf("%s %s has no %s", r.Type, r.ID, name)
	}
	return *rel.Data, nil
}

// page is one page of a JSON:API collection.
type page struct {
	Data     []resource `json:"data"`
	Included []resource `json:"included"`
	Links    struct {
		Next string `json:"next"`
	} `json:"links"`
	Meta struct {
		// Count is the size of the whole collection; 0 when Kitsu doesn't
		// say.
		Count int `json:"count"`
	} `json:"meta"`
}

// maxParallelPages caps how many pages of one collection are fetched at
// once.
const maxParallelPages = 6

// eachPage calls fn with every page of the collection at u, in order.
func (c *Client) eachPage(ctx context.Context, u string, fn func(page) error) error {
	first, err := c.getPage(ctx, u)
	if err != nil {
		return err
	}
	rest, err := c.restPages(ctx, u, first)
	if err != nil {
		return err
	}
	for _, p := range append([]page{first}, rest...) {
		if err := fn(p); err != nil {
			return err
		}
	}
	return nil
}

// restPages fetches the pages after first, the page at u. When Kitsu says
// how big the collection is, they are fetched in parallel (One Piece has 71
// pages of episodes); otherwise next links are followed one by one.
func (c *Client) restPages(ctx context.Context, u string, first page) ([]page, error) {
	if first.Links.Next == "" {
		return nil, nil
	}
	if first.Meta.Count == 0 || len(first.Data) == 0 {
		return c.followNext(ctx, first)
	}
	urls, err := offsetURLs(u, len(first.Data), first.Meta.Count)
	if err != nil {
		return nil, err
	}
	return c.getPages(ctx, urls)
}

// offsetURLs returns the URLs of the pages after the first of the collection
// at u, given its page size and total count.
func offsetURLs(u string, size, count int) ([]string, error) {
	parsed, err := url.Parse(u)
	if err != nil {
		return nil, err
	}
	var urls []string
	for offset := size; offset < count; offset += size {
		q := parsed.Query()
		q.Set("page[limit]", strconv.Itoa(size))
		q.Set("page[offset]", strconv.Itoa(offset))
		parsed.RawQuery = q.Encode()
		urls = append(urls, parsed.String())
	}
	return urls, nil
}

// getPages fetches the pages at urls, at most maxParallelPages at a time, and
// returns them in the same order.
func (c *Client) getPages(ctx context.Context, urls []string) ([]page, error) {
	pages := make([]page, len(urls))
	errs := make([]error, len(urls))
	slots := make(chan struct{}, maxParallelPages)
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			pages[i], errs[i] = c.getPage(ctx, u)
		})
	}
	wg.Wait()
	return pages, errors.Join(errs...)
}

// followNext fetches the pages after p one by one through next links.
func (c *Client) followNext(ctx context.Context, p page) ([]page, error) {
	var pages []page
	for u := p.Links.Next; u != ""; u = p.Links.Next {
		var err error
		if p, err = c.getPage(ctx, u); err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	return pages, nil
}

func (c *Client) getPage(ctx context.Context, u string) (page, error) {
	var p page
	err := c.get(ctx, u, &p)
	return p, err
}

// get decodes the JSON:API document at u into v.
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
	if res.StatusCode == http.StatusNotFound {
		return fmt.Errorf("kitsu: GET %s: %w", u, catalogue.ErrNotFound)
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("kitsu: GET %s: %s", u, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		return fmt.Errorf("kitsu: decode %s: %w", u, err)
	}
	return nil
}
