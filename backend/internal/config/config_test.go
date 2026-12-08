package config

import (
	"os"
	"path/filepath"
	"testing"
)

// clearEnv unsets the variables Load reads, restoring them after the test.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"PORT", "DATABASE_PATH", "SECRET_KEY", "GIN_MODE",
		"WEATHER_API_URL", "WEATHER_LOCATION", "WEATHER_LATITUDE", "WEATHER_LONGITUDE",
	} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != defaultPort {
		t.Errorf("Port = %d, want %d", cfg.Port, defaultPort)
	}
	if cfg.DatabasePath != defaultDatabasePath {
		t.Errorf("DatabasePath = %q, want %q", cfg.DatabasePath, defaultDatabasePath)
	}
	if cfg.GinMode != defaultGinMode {
		t.Errorf("GinMode = %q, want %q", cfg.GinMode, defaultGinMode)
	}
	if !cfg.SecretKeyGenerated || len(cfg.SecretKey) == 0 {
		t.Error("expected a generated secret key in debug mode")
	}
	if cfg.WeatherAPIURL != defaultWeatherAPIURL || cfg.WeatherLocation != defaultWeatherLocation ||
		cfg.WeatherLatitude != defaultWeatherLatitude || cfg.WeatherLongitude != defaultWeatherLongitude {
		t.Errorf("unexpected weather defaults: %+v", cfg)
	}
}

func TestLoadWeatherFromEnvironment(t *testing.T) {
	clearEnv(t)
	t.Setenv("WEATHER_API_URL", "http://localhost:9999")
	t.Setenv("WEATHER_LOCATION", "Aarhus")
	t.Setenv("WEATHER_LATITUDE", "56.1567")
	t.Setenv("WEATHER_LONGITUDE", "10.2108")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.WeatherAPIURL != "http://localhost:9999" || cfg.WeatherLocation != "Aarhus" ||
		cfg.WeatherLatitude != 56.1567 || cfg.WeatherLongitude != 10.2108 {
		t.Errorf("unexpected weather config: %+v", cfg)
	}
}

func TestLoadFromEnvironment(t *testing.T) {
	clearEnv(t)
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_PATH", "/data/test.db")
	t.Setenv("SECRET_KEY", "a-secret-key-that-is-long-enough-123")
	t.Setenv("GIN_MODE", "release")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 9090 || cfg.DatabasePath != "/data/test.db" || cfg.GinMode != "release" {
		t.Errorf("unexpected config: %+v", cfg)
	}
	if cfg.SecretKeyGenerated {
		t.Error("secret key should not be generated when SECRET_KEY is set")
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := map[string]map[string]string{
		"port not a number":         {"PORT": "abc"},
		"port out of range":         {"PORT": "70000"},
		"unknown gin mode":          {"GIN_MODE": "production"},
		"release without secret":    {"GIN_MODE": "release"},
		"release with short secret": {"GIN_MODE": "release", "SECRET_KEY": "short"},
		"latitude not a number":     {"WEATHER_LATITUDE": "north"},
		"latitude out of range":     {"WEATHER_LATITUDE": "91"},
		"longitude out of range":    {"WEATHER_LONGITUDE": "-181"},
	}
	for name, env := range tests {
		t.Run(name, func(t *testing.T) {
			clearEnv(t)
			for key, value := range env {
				t.Setenv(key, value)
			}
			if _, err := Load(); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestLoadDotEnv(t *testing.T) {
	clearEnv(t)
	t.Setenv("PORT", "7000") // already set: must not be overwritten by .env

	path := filepath.Join(t.TempDir(), ".env")
	content := "# comment\n\nPORT=1234\nexport DATABASE_PATH=\"local.db\"\nSECRET_KEY='from-dotenv'\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := LoadDotEnv(path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := os.Getenv("PORT"); got != "7000" {
		t.Errorf("PORT = %q, want existing value 7000", got)
	}
	if got := os.Getenv("DATABASE_PATH"); got != "local.db" {
		t.Errorf("DATABASE_PATH = %q, want local.db", got)
	}
	if got := os.Getenv("SECRET_KEY"); got != "from-dotenv" {
		t.Errorf("SECRET_KEY = %q, want from-dotenv", got)
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	if err := LoadDotEnv(filepath.Join(t.TempDir(), "does-not-exist")); err != nil {
		t.Errorf("missing .env should not be an error, got %v", err)
	}
}

func TestLoadDotEnvInvalidLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("NOT_A_PAIR\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadDotEnv(path); err == nil {
		t.Error("expected an error for a line without '='")
	}
}
