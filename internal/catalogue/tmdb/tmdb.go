// Package tmdb is the production adapter for the secondary Catalogue, TMDB's
// API (https://developer.themoviedb.org). weebs uses it for German names,
// plot summaries and Episode titles, for runtimes, and to fill gaps in
// Kitsu's Episodes; mapping its episodes onto Kitsu's Seasons is the Title
// Builder's job. Every request asks for German (de-DE).
package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// DefaultBaseURL is TMDB's API.
const DefaultBaseURL = "https://api.themoviedb.org/3"

// specialsSeason is the season number TMDB files specials under.
const specialsSeason = 0

// language is the language weebs asks TMDB for.
const language = "de-DE"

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
// within a day of firstAired (YYYY-MM-DD), without seasons. Kitsu's romaji
// names work as name. Matching on the date keeps remakes and live-action
// adaptations of the same name apart.
//
// It returns catalogue.ErrNotFound when no search result matches.
func (c *Client) FindShow(ctx context.Context, name, firstAired string) (catalogue.Show, error) {
	var res struct {
		Results []struct {
			ID           int    `json:"id"`
			Name         string `json:"name"`
			OriginalName string `json:"original_name"`
			Overview     string `json:"overview"`
			FirstAirDate string `json:"first_air_date"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/search/tv", url.Values{"query": {name}}, &res); err != nil {
		return catalogue.Show{}, err
	}
	for _, r := range res.Results {
		if catalogue.WithinADay(r.FirstAirDate, firstAired) {
			return catalogue.Show{
				ID:           r.ID,
				Name:         germanName(r.Name, r.OriginalName),
				Overview:     strings.TrimSpace(r.Overview),
				FirstAirDate: r.FirstAirDate,
			}, nil
		}
	}
	return catalogue.Show{}, fmt.Errorf("tmdb: no show %q first aired %s: %w", name, firstAired, catalogue.ErrNotFound)
}

// FindMovie returns the movie TMDB finds for name that was released within a
// day of released (YYYY-MM-DD), as a Show without its runtime, which
// FetchRuntime fetches.
//
// It returns catalogue.ErrNotFound when no search result matches.
func (c *Client) FindMovie(ctx context.Context, name, released string) (catalogue.Show, error) {
	var res struct {
		Results []struct {
			ID            int    `json:"id"`
			Title         string `json:"title"`
			OriginalTitle string `json:"original_title"`
			Overview      string `json:"overview"`
			ReleaseDate   string `json:"release_date"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/search/movie", url.Values{"query": {name}}, &res); err != nil {
		return catalogue.Show{}, err
	}
	for _, r := range res.Results {
		if catalogue.WithinADay(r.ReleaseDate, released) {
			return catalogue.Show{
				ID:           r.ID,
				Name:         germanName(r.Title, r.OriginalTitle),
				Overview:     strings.TrimSpace(r.Overview),
				FirstAirDate: r.ReleaseDate,
			}, nil
		}
	}
	return catalogue.Show{}, fmt.Errorf("tmdb: no movie %q released %s: %w", name, released, catalogue.ErrNotFound)
}

// FetchSeasons returns TV show id's regular seasons with their episodes,
// ordered by number. Specials (season 0) are left out.
func (c *Client) FetchSeasons(ctx context.Context, id int) ([]catalogue.ShowSeason, error) {
	numbers, err := c.fetchSeasonNumbers(ctx, id)
	if err != nil {
		return nil, err
	}
	var seasons []catalogue.ShowSeason
	for batch := range slices.Chunk(numbers, maxAppendedSeasons) {
		more, err := c.fetchSeasons(ctx, id, batch)
		if err != nil {
			return nil, err
		}
		seasons = append(seasons, more...)
	}
	return seasons, nil
}

// FetchRuntime returns how long movie id runs, in minutes; 0 when TMDB
// doesn't know.
func (c *Client) FetchRuntime(ctx context.Context, id int) (int, error) {
	var res struct {
		Runtime *int `json:"runtime"`
	}
	if err := c.get(ctx, "/movie/"+strconv.Itoa(id), nil, &res); err != nil {
		return 0, err
	}
	if res.Runtime == nil {
		return 0, nil
	}
	return *res.Runtime, nil
}

// germanName returns TMDB's German name, or "" when it has none. Without a
// German translation TMDB answers with the original name, e.g. Japanese.
func germanName(name, original string) string {
	if name == original {
		return ""
	}
	return strings.TrimSpace(name)
}

// fetchSeasonNumbers returns the numbers of show id's regular seasons, in the
// order TMDB lists them.
func (c *Client) fetchSeasonNumbers(ctx context.Context, id int) ([]int, error) {
	var res struct {
		Seasons []struct {
			SeasonNumber int `json:"season_number"`
		} `json:"seasons"`
	}
	if err := c.get(ctx, showPath(id), nil, &res); err != nil {
		return nil, err
	}
	var numbers []int
	for _, s := range res.Seasons {
		if s.SeasonNumber != specialsSeason {
			numbers = append(numbers, s.SeasonNumber)
		}
	}
	return numbers, nil
}

// maxAppendedSeasons is how many seasons TMDB returns in one request through
// append_to_response.
const maxAppendedSeasons = 20

// seasonBody is a season as TMDB returns it.
type seasonBody struct {
	Overview string `json:"overview"`
	Episodes []struct {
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
		seasons[i] = catalogue.ShowSeason{
			Number:   n,
			Overview: strings.TrimSpace(season.Overview),
			Episodes: season.episodes(n),
		}
	}
	return seasons, nil
}

// episodes returns the season's episodes, as season n.
func (s seasonBody) episodes(n int) []catalogue.ShowEpisode {
	eps := make([]catalogue.ShowEpisode, 0, len(s.Episodes))
	for _, e := range s.Episodes {
		ep := catalogue.ShowEpisode{Season: n, Number: e.EpisodeNumber, Title: realTitle(e.Name)}
		if e.AirDate != nil {
			ep.AirDate = *e.AirDate
		}
		if e.Runtime != nil {
			ep.Runtime = *e.Runtime
		}
		eps = append(eps, ep)
	}
	return eps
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

// get decodes the JSON at path with query q into v.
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
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("tmdb: GET %s: %s", u, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		return fmt.Errorf("tmdb: decode %s: %w", u, err)
	}
	return nil
}
