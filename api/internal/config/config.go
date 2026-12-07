// Package config loads and validates runtime configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env                 string // development | test | production
	HTTPAddr            string
	DatabaseURL         string
	JWTSecret           []byte
	InternalToken       string // shared secret between API and AI service
	AIServiceURL        string
	StorageDir          string
	PublicOrigin        string // e.g. https://kanzleipilot.example.de, used for Origin checks
	CookieSecure        bool
	AccessTTL           time.Duration
	RefreshTTL          time.Duration
	DemoMode            bool   // nightly reset + demo banner
	DemoResetAt         string // HH:MM Europe/Berlin
	SeedPassword        string // password for the non-demo seed accounts (never published)
	Location            *time.Location
	MaxUploadBytes      int64
	TrustPrivateProxies bool
	LoginPerMinute      int // sign-in attempts per client IP and minute
}

func Load() (*Config, error) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return nil, fmt.Errorf("load timezone: %w", err)
	}
	c := &Config{
		Env:            get("APP_ENV", "development"),
		HTTPAddr:       get("HTTP_ADDR", ":8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      []byte(os.Getenv("JWT_SECRET")),
		InternalToken:  os.Getenv("INTERNAL_TOKEN"),
		AIServiceURL:   get("AI_SERVICE_URL", "http://localhost:8090"),
		StorageDir:     get("STORAGE_DIR", "./data/storage"),
		PublicOrigin:   strings.TrimRight(get("PUBLIC_ORIGIN", "http://localhost:3000"), "/"),
		AccessTTL:      15 * time.Minute,
		RefreshTTL:     14 * 24 * time.Hour,
		DemoMode:       getBool("DEMO_MODE", true),
		DemoResetAt:    get("DEMO_RESET_AT", "03:30"),
		SeedPassword:   os.Getenv("SEED_PASSWORD"),
		Location:       loc,
		MaxUploadBytes: int64(getInt("MAX_UPLOAD_MB", 15)) << 20,
		LoginPerMinute: getInt("LOGIN_RATE_PER_MINUTE", 10),
		// Behind a reverse proxy on a private container network.
		TrustPrivateProxies: getBool("TRUST_PRIVATE_PROXIES", false),
	}
	c.CookieSecure = getBool("COOKIE_SECURE", c.Env == "production")
	return c, c.validate()
}

func (c *Config) validate() error {
	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if len(c.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 bytes"))
	}
	if len(c.InternalToken) < 24 {
		errs = append(errs, errors.New("INTERNAL_TOKEN must be at least 24 characters"))
	}
	if c.Env == "production" && !c.CookieSecure {
		errs = append(errs, errors.New("COOKIE_SECURE must be true in production"))
	}
	if _, err := time.Parse("15:04", c.DemoResetAt); err != nil {
		errs = append(errs, errors.New("DEMO_RESET_AT must be HH:MM"))
	}
	return errors.Join(errs...)
}

func (c *Config) IsProduction() bool { return c.Env == "production" }

func get(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func getBool(k string, def bool) bool {
	v, err := strconv.ParseBool(os.Getenv(k))
	if err != nil {
		return def
	}
	return v
}

func getInt(k string, def int) int {
	v, err := strconv.Atoi(os.Getenv(k))
	if err != nil {
		return def
	}
	return v
}
