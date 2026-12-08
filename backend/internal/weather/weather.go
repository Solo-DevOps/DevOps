// Package weather fetches a forecast from the Open-Meteo API
// (https://open-meteo.com) and caches it.
//
// Open-Meteo is free for non-commercial use and needs no API key. Every visit
// to the weather page would otherwise call the API, so the forecast is cached
// for a fixed time: the number of API calls stays the same no matter how many
// users there are. If the API fails, the last forecast is served until a new
// one can be fetched.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// DefaultBaseURL is the Open-Meteo forecast API.
const DefaultBaseURL = "https://api.open-meteo.com"

// ErrUnavailable is returned when no forecast could be fetched and none is cached.
var ErrUnavailable = errors.New("weather forecast is unavailable")

// Location is the place the forecast is for.
type Location struct {
	Name      string
	Latitude  float64
	Longitude float64
}

// Forecast is the current weather and the daily forecast.
type Forecast struct {
	Location  string    `json:"location"`
	UpdatedAt time.Time `json:"updated_at"`
	Current   Current   `json:"current"`
	Days      []Day     `json:"days"`
}

// Current is the weather right now.
type Current struct {
	Temperature float64 `json:"temperature_c"`
	WindSpeed   float64 `json:"wind_speed_kmh"`
	Code        int     `json:"weather_code"`
	Description string  `json:"description"`
}

// Day is the forecast for one day.
type Day struct {
	Date           string  `json:"date"`
	TemperatureMax float64 `json:"temperature_max_c"`
	TemperatureMin float64 `json:"temperature_min_c"`
	Precipitation  float64 `json:"precipitation_mm"`
	Code           int     `json:"weather_code"`
	Description    string  `json:"description"`
}

// Client fetches and caches forecasts. It is safe for concurrent use.
type Client struct {
	baseURL  string
	location Location
	http     *http.Client
	ttl      time.Duration
	now      func() time.Time

	mu        sync.Mutex
	cached    *Forecast
	fetchedAt time.Time
}

// NewClient creates a client for the given API base URL and location. The
// forecast is cached for ttl.
func NewClient(baseURL string, location Location, ttl time.Duration) *Client {
	return &Client{
		baseURL:  baseURL,
		location: location,
		// A slow weather service must not make our pages hang.
		http: &http.Client{Timeout: 5 * time.Second},
		ttl:  ttl,
		now:  time.Now,
	}
}

// Forecast returns the cached forecast, or fetches a new one if the cache is
// older than the TTL. If fetching fails, the previous forecast is returned;
// only when there is none, the error is returned.
//
// The lock is held while fetching, so when the cache expires under load only
// one request calls the API and the others wait for its result.
func (c *Client) Forecast(ctx context.Context) (Forecast, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cached != nil && c.now().Sub(c.fetchedAt) < c.ttl {
		return *c.cached, nil
	}

	forecast, err := c.fetch(ctx)
	if err != nil {
		if c.cached != nil {
			return *c.cached, nil
		}
		return Forecast{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	c.cached, c.fetchedAt = &forecast, c.now()
	return forecast, nil
}

// apiResponse is the part of the Open-Meteo response we use.
type apiResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WindSpeed   float64 `json:"wind_speed_10m"`
		Code        int     `json:"weather_code"`
	} `json:"current"`
	Daily struct {
		Time             []string  `json:"time"`
		Code             []int     `json:"weather_code"`
		TemperatureMax   []float64 `json:"temperature_2m_max"`
		TemperatureMin   []float64 `json:"temperature_2m_min"`
		PrecipitationSum []float64 `json:"precipitation_sum"`
	} `json:"daily"`
}

func (c *Client) fetch(ctx context.Context) (Forecast, error) {
	query := url.Values{
		"latitude":  {strconv.FormatFloat(c.location.Latitude, 'f', -1, 64)},
		"longitude": {strconv.FormatFloat(c.location.Longitude, 'f', -1, 64)},
		"current":   {"temperature_2m,weather_code,wind_speed_10m"},
		"daily":     {"weather_code,temperature_2m_max,temperature_2m_min,precipitation_sum"},
		"timezone":  {"Europe/Copenhagen"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/forecast?"+query.Encode(), nil)
	if err != nil {
		return Forecast{}, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return Forecast{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return Forecast{}, fmt.Errorf("weather API returned %s", resp.Status)
	}

	var data apiResponse
	// Limit the body size so a broken response cannot use unbounded memory.
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data); err != nil {
		return Forecast{}, fmt.Errorf("decode weather response: %w", err)
	}
	return c.toForecast(data)
}

func (c *Client) toForecast(data apiResponse) (Forecast, error) {
	d := data.Daily
	n := len(d.Time)
	if n == 0 || len(d.Code) != n || len(d.TemperatureMax) != n || len(d.TemperatureMin) != n || len(d.PrecipitationSum) != n {
		return Forecast{}, errors.New("weather response has missing or inconsistent daily data")
	}

	forecast := Forecast{
		Location:  c.location.Name,
		UpdatedAt: c.now().UTC(),
		Current: Current{
			Temperature: data.Current.Temperature,
			WindSpeed:   data.Current.WindSpeed,
			Code:        data.Current.Code,
			Description: Describe(data.Current.Code),
		},
		Days: make([]Day, n),
	}
	for i := range n {
		forecast.Days[i] = Day{
			Date:           d.Time[i],
			TemperatureMax: d.TemperatureMax[i],
			TemperatureMin: d.TemperatureMin[i],
			Precipitation:  d.PrecipitationSum[i],
			Code:           d.Code[i],
			Description:    Describe(d.Code[i]),
		}
	}
	return forecast, nil
}

// Describe turns a WMO weather code, as used by Open-Meteo, into text.
func Describe(code int) string {
	switch code {
	case 0:
		return "Clear sky"
	case 1:
		return "Mainly clear"
	case 2:
		return "Partly cloudy"
	case 3:
		return "Overcast"
	case 45, 48:
		return "Fog"
	case 51, 53, 55:
		return "Drizzle"
	case 56, 57:
		return "Freezing drizzle"
	case 61, 63, 65:
		return "Rain"
	case 66, 67:
		return "Freezing rain"
	case 71, 73, 75:
		return "Snow"
	case 77:
		return "Snow grains"
	case 80, 81, 82:
		return "Rain showers"
	case 85, 86:
		return "Snow showers"
	case 95:
		return "Thunderstorm"
	case 96, 99:
		return "Thunderstorm with hail"
	default:
		return "Unknown"
	}
}
