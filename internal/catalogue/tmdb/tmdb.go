// Package tmdb is the production adapter for the secondary Catalogue, TMDB's
// API (https://developer.themoviedb.org). weebs uses it only to fill gaps in
// Kitsu's Episodes; mapping its episodes onto Kitsu's Seasons is the Title
// Builder's job.
package tmdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// DefaultBaseURL is TMDB's API.
const DefaultBaseURL = "https://api.themoviedb.org/3"

// specialsSeason is the season number TMDB files specials under.
const specialsSeason = 0

// ErrNoShow means TMDB has no show that matches the one asked for.
var ErrNoShow = errors.New("tmdb: no matching show")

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

// FindShow returns the show TMDB finds for name whose first episode aired
// within a day of firstAired (YYYY-MM-DD), with all its regular episodes.
// Kitsu's romaji names work as name. Matching on the date keeps remakes and
// live-action adaptations of the same name apart.
//
// It returns ErrNoShow when no search result matches.
func (c *Client) FindShow(ctx context.Context, name, firstAired string) (catalogue.Show, error) {
	show, err := c.searchShow(ctx, name, firstAired)
	if err != nil {
		return catalogue.Show{}, err
	}
	seasons, err := c.fetchSeasonNumbers(ctx, show.ID)
	if err != nil {
		return catalogue.Show{}, err
	}
	for _, n := range seasons {
		eps, err := c.fetchSeason(ctx, show.ID, n)
		if err != nil {
			return catalogue.Show{}, err
		}
		show.Episodes = append(show.Episodes, eps...)
	}
	return show, nil
}

// searchShow returns the first search result for name that first aired
// within a day of firstAired, without episodes.
func (c *Client) searchShow(ctx context.Context, name, firstAired string) (catalogue.Show, error) {
	var res struct {
		Results []struct {
			ID           int    `json:"id"`
			Name         string `json:"name"`
			FirstAirDate string `json:"first_air_date"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/search/tv", url.Values{"query": {name}}, &res); err != nil {
		return catalogue.Show{}, err
	}
	for _, r := range res.Results {
		if catalogue.WithinADay(r.FirstAirDate, firstAired) {
			return catalogue.Show{ID: r.ID, Name: r.Name, FirstAirDate: r.FirstAirDate}, nil
		}
	}
	return catalogue.Show{}, fmt.Errorf("%w: %q first aired %s", ErrNoShow, name, firstAired)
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

// fetchSeason returns the episodes of season n of show id, ordered by number.
func (c *Client) fetchSeason(ctx context.Context, id, n int) ([]catalogue.ShowEpisode, error) {
	var res struct {
		Episodes []struct {
			EpisodeNumber int     `json:"episode_number"`
			Name          string  `json:"name"`
			AirDate       *string `json:"air_date"`
		} `json:"episodes"`
	}
	if err := c.get(ctx, showPath(id)+"/season/"+strconv.Itoa(n), nil, &res); err != nil {
		return nil, err
	}
	eps := make([]catalogue.ShowEpisode, 0, len(res.Episodes))
	for _, e := range res.Episodes {
		ep := catalogue.ShowEpisode{Season: n, Number: e.EpisodeNumber, Title: realTitle(e.Name)}
		if e.AirDate != nil {
			ep.AirDate = *e.AirDate
		}
		eps = append(eps, ep)
	}
	return eps, nil
}

// standInTitle matches the titles TMDB shows for episodes it has no real
// title for yet.
var standInTitle = regexp.MustCompile(`^Episode \d+$`)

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
	u := c.baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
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
