package config

import "github.com/caarlos0/env/v11"

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DBURL              string `env:"DB_URL,required"`
	Port               int    `env:"PORT"               envDefault:"8080"`
	MCPPort            int    `env:"MCP_PORT"           envDefault:"8081"`
	LogLevel           string `env:"LOG_LEVEL"          envDefault:"info"`
	Env                string `env:"ENV"                envDefault:"development"`
	MCPTransport       string `env:"MCP_TRANSPORT"      envDefault:"streamable-http"`
	MCPBaseURL         string `env:"MCP_BASE_URL"       envDefault:""`
	CORSAllowedOrigins string `env:"CORS_ALLOWED_ORIGINS" envDefault:"*"`
	AutoMigrate        bool   `env:"AUTO_MIGRATE"       envDefault:"true"`
	WebDistDir         string `env:"WEB_DIST_DIR"       envDefault:""`
}

// Load parses configuration from environment variables.
func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
