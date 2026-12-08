// Package config loads the backend configuration from environment variables.
package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	defaultPort         = 8080
	defaultDatabasePath = "whoknows.db"
	defaultGinMode      = "debug"
	minSecretKeyLength  = 32

	defaultWeatherAPIURL    = "https://api.open-meteo.com"
	defaultWeatherLocation  = "Copenhagen"
	defaultWeatherLatitude  = 55.6761
	defaultWeatherLongitude = 12.5683
)

// Config holds all settings the backend needs to run.
type Config struct {
	Port         int
	DatabasePath string
	SecretKey    string
	GinMode      string
	// SecretKeyGenerated is true when no SECRET_KEY was set and a random one
	// was generated. Sessions then do not survive a restart.
	SecretKeyGenerated bool

	// Weather forecast settings (Open-Meteo needs no API key).
	WeatherAPIURL    string
	WeatherLocation  string
	WeatherLatitude  float64
	WeatherLongitude float64
}

// Load reads the configuration from environment variables and validates it.
// Call LoadDotEnv first to support a local .env file.
func Load() (Config, error) {
	cfg := Config{
		Port:         defaultPort,
		DatabasePath: getEnv("DATABASE_PATH", defaultDatabasePath),
		SecretKey:    os.Getenv("SECRET_KEY"),
		GinMode:      getEnv("GIN_MODE", defaultGinMode),

		WeatherAPIURL:    getEnv("WEATHER_API_URL", defaultWeatherAPIURL),
		WeatherLocation:  getEnv("WEATHER_LOCATION", defaultWeatherLocation),
		WeatherLatitude:  defaultWeatherLatitude,
		WeatherLongitude: defaultWeatherLongitude,
	}

	if value := os.Getenv("PORT"); value != "" {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, errors.New("PORT must be a number between 1 and 65535")
		}
		cfg.Port = port
	}

	switch cfg.GinMode {
	case "debug", "release", "test":
	default:
		return Config{}, errors.New("GIN_MODE must be debug, release or test")
	}

	var err error
	if cfg.WeatherLatitude, err = getCoordinate("WEATHER_LATITUDE", defaultWeatherLatitude, 90); err != nil {
		return Config{}, err
	}
	if cfg.WeatherLongitude, err = getCoordinate("WEATHER_LONGITUDE", defaultWeatherLongitude, 180); err != nil {
		return Config{}, err
	}

	if err := cfg.ensureSecretKey(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// ensureSecretKey requires a strong SECRET_KEY in release mode. In debug and
// test mode a random key is generated if none is set, so local development
// works without configuration.
func (c *Config) ensureSecretKey() error {
	if c.SecretKey != "" {
		if c.GinMode == "release" && len(c.SecretKey) < minSecretKeyLength {
			return errors.New("SECRET_KEY must be at least 32 characters in release mode")
		}
		return nil
	}
	if c.GinMode == "release" {
		return errors.New("SECRET_KEY must be set in release mode")
	}

	key := make([]byte, minSecretKeyLength)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	c.SecretKey = hex.EncodeToString(key)
	c.SecretKeyGenerated = true
	return nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// getCoordinate reads a latitude or longitude between -limit and limit.
func getCoordinate(key string, fallback, limit float64) (float64, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	coordinate, err := strconv.ParseFloat(value, 64)
	if err != nil || coordinate < -limit || coordinate > limit {
		return 0, fmt.Errorf("%s must be a number between %g and %g", key, -limit, limit)
	}
	return coordinate, nil
}
