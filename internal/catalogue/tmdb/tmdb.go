// Package tmdb is the production adapter for the secondary Catalogue, TMDB's
// API (https://developer.themoviedb.org). weebs uses it for German names,
// plot summaries and Episode titles, for runtimes, to fill gaps in Kitsu's
// Episodes, and for animated shows and movies Kitsu doesn't list. Mapping its
// episodes onto Kitsu's Seasons is the Title Builder's job. Every request
// asks for German (de-DE), and streaming services are those in Germany.
package tmdb

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// DefaultBaseURL is TMDB's API.
const DefaultBaseURL = "https://api.themoviedb.org/3"

// specialsSeason is the season number TMDB files specials under.
const specialsSeason = 0

// language is the language weebs asks TMDB for.
const language = "de-DE"

// watchRegion is the country whose streaming services weebs lists.
const watchRegion = "DE"

// animationGenre is TMDB's genre id for animation.
const animationGenre = 16

// maxSearchHits is how many hits SearchAnimation returns at most.
const maxSearchHits = 10

// imageBaseURL is where TMDB serves images, at a width fit for posters.
const imageBaseURL = "https://image.tmdb.org/t/p/w500"

// logoBaseURL is where TMDB serves images, at a width fit for small logos.
const logoBaseURL = "https://image.tmdb.org/t/p/w92"

// Client talks to the TMDB API.
type Client struct {
	http    *http.Client
	baseURL string
	token   string
}

// New returns a Client that sends requests with httpClient to baseURL
// (usually DefaultBaseURL), authenticated with token, a TMDB API Read Access
// Token.
func New(httpClient *http.Client, baseURL, token string) *Client {
	return &Client{http: httpClient, baseURL: strings.TrimSuffix(baseURL, "/"), token: token}
}

// FindShow returns the TV show TMDB finds for name whose first episode aired
// within a day of firstAired (YYYY-MM-DD), without seasons or streaming.
// Kitsu's romaji names work as name. Matching on the date keeps remakes and
// live-action adaptations of the same name apart.
//
// It returns catalogue.ErrNotFound when no search result matches.
func (c *Client) FindShow(ctx context.Context, name, firstAired string) (catalogue.Show, error) {
	page, err := c.search(ctx, "/search/tv", name)
	if err != nil {
		return catalogue.Show{}, err
	}
	for _, r := range page.Results {
		if catalogue.WithinADay(r.FirstAirDate, firstAired) {
			return r.show(false), nil
		}
	}
	return catalogue.Show{}, fmt.Errorf("tmdb: no show %q first aired %s: %w", name, firstAired, catalogue.ErrNotFound)
}

// FindMovie returns the movie TMDB finds for name that was released within a
// day of released (YYYY-MM-DD), without its runtime or streaming, which
// FetchMovie fetches.
//
// It returns catalogue.ErrNotFound when no search result matches.
func (c *Client) FindMovie(ctx context.Context, name, released string) (catalogue.Show, error) {
	page, err := c.search(ctx, "/search/movie", name)
	if err != nil {
		return catalogue.Show{}, err
	}
	for _, r := range page.Results {
		if catalogue.WithinADay(r.ReleaseDate, released) {
			return r.show(true), nil
		}
	}
	return catalogue.Show{}, fmt.Errorf("tmdb: no movie %q released %s: %w", name, released, catalogue.ErrNotFound)
}

// SearchAnimation returns the animated TV shows and movies TMDB finds for
// query, in any language, most popular first and at most maxSearchHits, as
// Shows without seasons, runtime or streaming.
func (c *Client) SearchAnimation(ctx context.Context, query string) ([]catalogue.Show, error) {
	var shows, movies searchPage
	var showsErr, moviesErr error
	var wg sync.WaitGroup
	wg.Go(func() { shows, showsErr = c.search(ctx, "/search/tv", query) })
	wg.Go(func() { movies, moviesErr = c.search(ctx, "/search/movie", query) })
	wg.Wait()
	if err := errors.Join(showsErr, moviesErr); err != nil {
		return nil, err
	}

	type hit struct {
		searchResult
		movie bool
	}
	var animated []hit
	for _, page := range []struct {
		searchPage
		movie bool
	}{{shows, false}, {movies, true}} {
		for _, r := range page.Results {
			if slices.Contains(r.GenreIDs, animationGenre) {
				animated = append(animated, hit{r, page.movie})
			}
		}
	}
	slices.SortStableFunc(animated, func(a, b hit) int { return cmp.Compare(b.Popularity, a.Popularity) })
	hits := make([]catalogue.Show, 0, min(len(animated), maxSearchHits))
	for _, h := range animated[:min(len(animated), maxSearchHits)] {
		hits = append(hits, h.show(h.movie))
	}
	return hits, nil
}

// FetchShow returns TV show id with its regular seasons and their episodes,
// ordered by number, and where it streams in Germany. Specials (season 0)
// are left out. It returns catalogue.ErrNotFound when TMDB has no such show.
func (c *Client) FetchShow(ctx context.Context, id int) (catalogue.Show, error) {
	var res struct {
		details
		Seasons []struct {
			SeasonNumber int `json:"season_number"`
		} `json:"seasons"`
	}
	q := url.Values{"append_to_response": {"watch/providers"}}
	if err := c.get(ctx, showPath(id), q, &res); err != nil {
		return catalogue.Show{}, err
	}
	var numbers []int
	for _, s := range res.Seasons {
		if s.SeasonNumber != specialsSeason {
			numbers = append(numbers, s.SeasonNumber)
		}
	}
	show := res.show(id, false)
	for batch := range slices.Chunk(numbers, maxAppendedSeasons) {
		seasons, err := c.fetchSeasons(ctx, id, batch)
		if err != nil {
			return catalogue.Show{}, err
		}
		show.Seasons = append(show.Seasons, seasons...)
	}
	return show, nil
}

// FetchMovie returns movie id with its runtime and where it streams in
// Germany. It returns catalogue.ErrNotFound when TMDB has no such movie.
func (c *Client) FetchMovie(ctx context.Context, id int) (catalogue.Show, error) {
	var res struct {
		details
		Runtime *int `json:"runtime"`
	}
	q := url.Values{"append_to_response": {"watch/providers"}}
	if err := c.get(ctx, "/movie/"+strconv.Itoa(id), q, &res); err != nil {
		return catalogue.Show{}, err
	}
	show := res.show(id, true)
	if res.Runtime != nil {
		show.Runtime = *res.Runtime
	}
	return show, nil
}

// searchPage is a page of TMDB search results.
type searchPage struct {
	Results []searchResult `json:"results"`
}

// searchResult is a TV show (Name, FirstAirDate) or movie (Title,
// ReleaseDate) as TMDB's search lists it.
type searchResult struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	OriginalName  string  `json:"original_name"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title"`
	Overview      string  `json:"overview"`
	FirstAirDate  string  `json:"first_air_date"`
	ReleaseDate   string  `json:"release_date"`
	PosterPath    string  `json:"poster_path"`
	GenreIDs      []int   `json:"genre_ids"`
	Popularity    float64 `json:"popularity"`
}

func (r searchResult) show(movie bool) catalogue.Show {
	s := catalogue.Show{ID: r.ID, Movie: movie, Overview: strings.TrimSpace(r.Overview), CoverURL: imageURL(r.PosterPath)}
	if movie {
		s.Name, s.OriginalName, s.FirstAirDate = germanName(r.Title, r.OriginalTitle), r.OriginalTitle, r.ReleaseDate
	} else {
		s.Name, s.OriginalName, s.FirstAirDate = germanName(r.Name, r.OriginalName), r.OriginalName, r.FirstAirDate
	}
	return s
}

func (c *Client) search(ctx context.Context, path, query string) (searchPage, error) {
	var page searchPage
	err := c.get(ctx, path, url.Values{"query": {query}}, &page)
	return page, err
}

// details is what TMDB's TV show and movie details have in common, with
// watch/providers appended.
type details struct {
	Name           string    `json:"name"`
	OriginalName   string    `json:"original_name"`
	Title          string    `json:"title"`
	OriginalTitle  string    `json:"original_title"`
	Overview       string    `json:"overview"`
	FirstAirDate   string    `json:"first_air_date"`
	ReleaseDate    string    `json:"release_date"`
	PosterPath     string    `json:"poster_path"`
	WatchProviders providers `json:"watch/providers"`
}

func (d details) show(id int, movie bool) catalogue.Show {
	r := searchResult{
		ID: id, Name: d.Name, OriginalName: d.OriginalName, Title: d.Title, OriginalTitle: d.OriginalTitle,
		Overview: d.Overview, FirstAirDate: d.FirstAirDate, ReleaseDate: d.ReleaseDate, PosterPath: d.PosterPath,
	}
	s := r.show(movie)
	s.Streaming = d.WatchProviders.streaming()
	return s
}

// providers is TMDB's watch/providers, which it has from JustWatch.
type providers struct {
	Results map[string]struct {
		Link     string     `json:"link"`
		Flatrate []provider `json:"flatrate"`
		Free     []provider `json:"free"`
		Ads      []provider `json:"ads"`
	} `json:"results"`
}

type provider struct {
	Name     string `json:"provider_name"`
	LogoPath string `json:"logo_path"`
}

// streaming returns the services that stream it in watchRegion with a flat
// rate, for free or with ads, once each. Rentals and purchases don't count,
// nor do plans and channels of a service already listed ("Netflix Standard
// with Ads" next to "Netflix", "Crunchyroll Amazon Channel" next to
// "Crunchyroll"). TMDB has no link per service, so each links to TMDB's
// overview of them.
func (p providers) streaming() []catalogue.StreamingLink {
	region, ok := p.Results[watchRegion]
	if !ok {
		return nil
	}
	var names []string
	logos := map[string]string{}
	for _, pr := range slices.Concat(region.Flatrate, region.Free, region.Ads) {
		if !slices.Contains(names, pr.Name) {
			names = append(names, pr.Name)
			logos[pr.Name] = logoURL(pr.LogoPath)
		}
	}
	var links []catalogue.StreamingLink
	for _, name := range names {
		variant := slices.ContainsFunc(names, func(base string) bool { return strings.HasPrefix(name, base+" ") })
		if !variant {
			links = append(links, catalogue.StreamingLink{Site: name, URL: region.Link, LogoURL: logos[name]})
		}
	}
	return links
}

// ProviderLogos returns the logos of every streaming service TMDB knows, in
// any country, by the service's name, e.g. "Crunchyroll".
func (c *Client) ProviderLogos(ctx context.Context) (map[string]string, error) {
	var shows, movies struct {
		Results []provider `json:"results"`
	}
	var showsErr, moviesErr error
	var wg sync.WaitGroup
	wg.Go(func() { showsErr = c.get(ctx, "/watch/providers/tv", nil, &shows) })
	wg.Go(func() { moviesErr = c.get(ctx, "/watch/providers/movie", nil, &movies) })
	wg.Wait()
	if err := errors.Join(showsErr, moviesErr); err != nil {
		return nil, err
	}
	logos := map[string]string{}
	for _, p := range slices.Concat(shows.Results, movies.Results) {
		if p.LogoPath != "" {
			logos[p.Name] = logoURL(p.LogoPath)
		}
	}
	return logos, nil
}

// germanName returns TMDB's German name, or "" when it has none. Without a
// German translation TMDB answers with the original name, e.g. Japanese.
func germanName(name, original string) string {
	if name == original {
		return ""
	}
	return strings.TrimSpace(name)
}

// imageURL returns the URL of TMDB's image at path, or "" when there is none.
func imageURL(path string) string {
	if path == "" {
		return ""
	}
	return imageBaseURL + path
}

// logoURL returns the URL of TMDB's logo at path, or "" when there is none.
func logoURL(path string) string {
	if path == "" {
		return ""
	}
	return logoBaseURL + path
}

// maxAppendedSeasons is how many seasons TMDB returns in one request through
// append_to_response.
const maxAppendedSeasons = 20

// seasonBody is a season as TMDB returns it.
type seasonBody struct {
	Name       string  `json:"name"`
	Overview   string  `json:"overview"`
	AirDate    *string `json:"air_date"`
	PosterPath string  `json:"poster_path"`
	Episodes   []struct {
		EpisodeNumber int     `json:"episode_number"`
		Name          string  `json:"name"`
		AirDate       *string `json:"air_date"`
		Runtime       *int    `json:"runtime"`
	} `json:"episodes"`
}

// fetchSeasons returns the given seasons of show id with their episodes, in
// the order of numbers, in one request.
func (c *Client) fetchSeasons(ctx context.Context, id int, numbers []int) ([]catalogue.ShowSeason, error) {
	keys := make([]string, len(numbers))
	for i, n := range numbers {
		keys[i] = seasonKey(n)
	}
	var res map[string]json.RawMessage
	q := url.Values{"append_to_response": {strings.Join(keys, ",")}}
	if err := c.get(ctx, showPath(id), q, &res); err != nil {
		return nil, err
	}
	seasons := make([]catalogue.ShowSeason, len(numbers))
	for i, n := range numbers {
		var season seasonBody
		if err := json.Unmarshal(res[keys[i]], &season); err != nil {
			return nil, fmt.Errorf("tmdb: show %d %s: %w", id, keys[i], err)
		}
		seasons[i] = season.season(n)
	}
	return seasons, nil
}

// season returns the season as season n.
func (s seasonBody) season(n int) catalogue.ShowSeason {
	season := catalogue.ShowSeason{
		Number:   n,
		Name:     strings.TrimSpace(s.Name),
		Overview: strings.TrimSpace(s.Overview),
		CoverURL: imageURL(s.PosterPath),
		Episodes: make([]catalogue.ShowEpisode, 0, len(s.Episodes)),
	}
	if s.AirDate != nil {
		season.AirDate = *s.AirDate
	}
	for _, e := range s.Episodes {
		ep := catalogue.ShowEpisode{Season: n, Number: e.EpisodeNumber, Title: realTitle(e.Name)}
		if e.AirDate != nil {
			ep.AirDate = *e.AirDate
		}
		if e.Runtime != nil {
			ep.Runtime = *e.Runtime
		}
		season.Episodes = append(season.Episodes, ep)
	}
	return season
}

// seasonKey is how append_to_response names season n.
func seasonKey(n int) string {
	return "season/" + strconv.Itoa(n)
}

// standInTitle matches the titles TMDB shows for episodes it has no real
// title for yet, in English or German.
var standInTitle = regexp.MustCompile(`^(Episode|Folge) \d+$`)

// realTitle returns name, or "" when it is only a stand-in.
func realTitle(name string) string {
	name = strings.TrimSpace(name)
	if standInTitle.MatchString(name) {
		return ""
	}
	return name
}

func showPath(id int) string {
	return "/tv/" + strconv.Itoa(id)
}

// get decodes the JSON at path with query q into v. It returns
// catalogue.ErrNotFound when TMDB has nothing at path.
func (c *Client) get(ctx context.Context, path string, q url.Values, v any) error {
	q = maps.Clone(q)
	if q == nil {
		q = url.Values{}
	}
	q.Set("language", language)
	u := c.baseURL + path + "?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", "weebs")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("tmdb: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return fmt.Errorf("tmdb: GET %s: %w", u, catalogue.ErrNotFound)
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("tmdb: GET %s: %s", u, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		return fmt.Errorf("tmdb: decode %s: %w", u, err)
	}
	return nil
}
