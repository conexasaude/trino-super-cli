package config

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lucaspassos/trino-super-cli/internal/configfile"
)

// OAuth2Config holds OAuth2 authentication settings.
type OAuth2Config struct {
	// AuthType is "oauth2" when OAuth2 mode is active; empty means basic auth or no auth.
	AuthType               string
	ClientID               string
	Scopes                 string
	AuthorizationServerURL string
	Reauth                 bool
}

// Config holds all CLI configuration parsed from flags, stdin, and config file.
type Config struct {
	Host        string
	Port        int
	SSL         bool
	Insecure    bool
	Catalog     string
	Schema      string
	User        string
	Password    string
	Query       string
	Format      string
	ShowVersion bool
	ConfigFile  string
	Action      string
	Table       string
	Limit       int
	Timeout     int
	OAuth2      OAuth2Config
}

// flagsSet tracks which flags were explicitly set by the user.
type flagsSet struct {
	set map[string]bool
}

func newFlagsSet() *flagsSet {
	return &flagsSet{set: make(map[string]bool)}
}

func (f *flagsSet) setFlag(name string) {
	f.set[name] = true
}

func (f *flagsSet) isSet(name string) bool {
	return f.set[name]
}

// IsSet returns whether the given flag was explicitly set by the user.
func (f *flagsSet) IsSet(name string) bool {
	return f.set[name]
}

// ParseFlags parses command-line flags and returns a Config and a flagsSet.
// It reads the query from stdin if the --query flag is not provided.
// The helpFunc is called when --help is requested.
func ParseFlags(args []string, stdin io.Reader, helpFunc func()) (*Config, *flagsSet, error) {
	fs := flag.NewFlagSet("trino-super-cli", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if helpFunc != nil {
		fs.Usage = helpFunc
	}

	cfg := &Config{}
	fset := newFlagsSet()

	fs.StringVar(&cfg.Host, "host", "", "Trino server hostname")
	fs.IntVar(&cfg.Port, "port", 8080, "Trino server port")
	fs.BoolVar(&cfg.SSL, "ssl", false, "Use HTTPS connection")
	fs.BoolVar(&cfg.Insecure, "insecure", false, "Skip TLS certificate verification")
	fs.StringVar(&cfg.Catalog, "catalog", "", "Set session catalog")
	fs.StringVar(&cfg.Schema, "schema", "", "Set session schema")
	fs.StringVar(&cfg.User, "user", "", "Username for authentication")
	fs.StringVar(&cfg.Password, "password", "", "Password for authentication")
	fs.StringVar(&cfg.Query, "query", "", "SQL query to execute")
	fs.StringVar(&cfg.Format, "format", "json", "Output format (only json supported)")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "Show version information")
	fs.StringVar(&cfg.ConfigFile, "config", "", "Path to config properties file")
	fs.StringVar(&cfg.Action, "action", "", "Action to execute: list-catalogs, list-schemas, list-tables, describe, scrape")
	fs.StringVar(&cfg.Table, "table", "", "Table name (required for describe action)")
	fs.IntVar(&cfg.Limit, "limit", 200, "Maximum number of rows returned by --query (default: 200)")
	fs.IntVar(&cfg.Timeout, "timeout", 60, "HTTP request timeout in seconds (default: 60)")
	fs.StringVar(&cfg.OAuth2.AuthType, "auth-type", "", "Authentication type (oauth2)")
	fs.BoolVar(&cfg.OAuth2.Reauth, "reauth", false, "Discard cached OAuth2 token and re-authenticate")

	if err := fs.Parse(args); err != nil {
		return nil, nil, err
	}

	// Track which flags were explicitly set by checking args
	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			name := strings.TrimPrefix(arg, "--")
			if idx := strings.Index(name, "="); idx >= 0 {
				name = name[:idx]
			}
			fset.setFlag(name)
		}
	}

	// Read query from stdin if neither --query nor --action is provided
	if cfg.Query == "" && cfg.Action == "" && stdin != nil {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read query from stdin: %w", err)
		}
		cfg.Query = strings.TrimSpace(string(data))
	}

	return cfg, fset, nil
}

// DefaultConfigPath returns the default config file path:
// ~/.config/trino-super-cli/config.properties
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "trino-super-cli", "config.properties")
}

// MergeFromEnv reads TRINO_* environment variables and merges them into Config.
// CLI flags take precedence — env values are only applied for flags not
// explicitly set by the user. Empty env vars are treated as unset.
// Fields set from environment variables are marked in flagsSet so that
// MergeFromFile won't override them (precedence: flags > env > config file).
func (c *Config) MergeFromEnv(fset *flagsSet) error {
	if !fset.isSet("host") {
		if v := os.Getenv("TRINO_HOST"); v != "" {
			c.Host = v
			fset.setFlag("host")
		}
	}
	if !fset.isSet("user") {
		if v := os.Getenv("TRINO_USER"); v != "" {
			c.User = v
			fset.setFlag("user")
		}
	}
	if !fset.isSet("password") {
		if v := os.Getenv("TRINO_PASSWORD"); v != "" {
			c.Password = v
			fset.setFlag("password")
		}
	}
	if !fset.isSet("port") {
		if v := os.Getenv("TRINO_PORT"); v != "" {
			p, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("invalid port value from TRINO_PORT: %q", v)
			}
			c.Port = p
			fset.setFlag("port")
		}
	}
	if !fset.isSet("ssl") {
		if v := os.Getenv("TRINO_SSL"); v != "" {
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("invalid ssl value from TRINO_SSL: %q (must be true or false)", v)
			}
			c.SSL = b
			fset.setFlag("ssl")
		}
	}
	if !fset.isSet("insecure") {
		if v := os.Getenv("TRINO_INSECURE"); v != "" {
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("invalid insecure value from TRINO_INSECURE: %q (must be true or false)", v)
			}
			c.Insecure = b
			fset.setFlag("insecure")
		}
	}
	if !fset.isSet("catalog") {
		if v := os.Getenv("TRINO_CATALOG"); v != "" {
			c.Catalog = v
			fset.setFlag("catalog")
		}
	}
	if !fset.isSet("schema") {
		if v := os.Getenv("TRINO_SCHEMA"); v != "" {
			c.Schema = v
			fset.setFlag("schema")
		}
	}
	if !fset.isSet("format") {
		if v := os.Getenv("TRINO_FORMAT"); v != "" {
			c.Format = v
			fset.setFlag("format")
		}
	}
	if !fset.isSet("timeout") {
		if v := os.Getenv("TRINO_TIMEOUT"); v != "" {
			t, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("invalid timeout value from TRINO_TIMEOUT: %q", v)
			}
			c.Timeout = t
			fset.setFlag("timeout")
		}
	}
	if !fset.isSet("auth-type") {
		if v := os.Getenv("TRINO_AUTH_TYPE"); v != "" {
			c.OAuth2.AuthType = v
			fset.setFlag("auth-type")
		}
	}
	if v := os.Getenv("TRINO_OAUTH2_CLIENT_ID"); v != "" {
		c.OAuth2.ClientID = v
	}
	if v := os.Getenv("TRINO_OAUTH2_SCOPES"); v != "" {
		c.OAuth2.Scopes = v
	}
	if v := os.Getenv("TRINO_OAUTH2_SERVER_URL"); v != "" {
		c.OAuth2.AuthorizationServerURL = v
	}
	return nil
}

// MergeFromFile reads the config file and merges its values into Config.
// CLI flags and environment variables take precedence — file values are only
// applied for fields not already set by the user.
func (c *Config) MergeFromFile(fset *flagsSet) error {
	path := c.resolvedConfigPath()

	// If no config path resolved, skip silently
	if path == "" {
		return nil
	}

	// If --config was specified but file doesn't exist, that's an error
	if fset.isSet("config") {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return &UsageError{Message: fmt.Sprintf("config file not found: %s", path)}
		}
	}

	props, err := configfile.ParseFile(path)
	if err != nil {
		if _, ok := err.(*configfile.ParseError); ok {
			return err
		}
		// File doesn't exist (default path) — skip silently
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("cannot read config file: %w", err)
	}

	props = configfile.ValidateKeys(props)

	// Apply file values only for flags not explicitly set
	if !fset.isSet("host") && props["host"] != "" {
		c.Host = props["host"]
	}
	if !fset.isSet("port") && props["port"] != "" {
		if v, err := strconv.Atoi(props["port"]); err == nil {
			c.Port = v
		} else {
			return fmt.Errorf("invalid port value in config file: %q", props["port"])
		}
	}
	if !fset.isSet("ssl") && props["ssl"] != "" {
		v, err := strconv.ParseBool(props["ssl"])
		if err != nil {
			return fmt.Errorf("invalid ssl value in config file: %q (must be true or false)", props["ssl"])
		}
		c.SSL = v
	}
	if !fset.isSet("insecure") && props["insecure"] != "" {
		v, err := strconv.ParseBool(props["insecure"])
		if err != nil {
			return fmt.Errorf("invalid insecure value in config file: %q (must be true or false)", props["insecure"])
		}
		c.Insecure = v
	}
	if !fset.isSet("catalog") && props["catalog"] != "" {
		c.Catalog = props["catalog"]
	}
	if !fset.isSet("schema") && props["schema"] != "" {
		c.Schema = props["schema"]
	}
	if !fset.isSet("user") && props["user"] != "" {
		c.User = props["user"]
	}
	if !fset.isSet("password") && props["password"] != "" {
		c.Password = props["password"]
	}
	if !fset.isSet("format") && props["format"] != "" {
		c.Format = props["format"]
	}
	if !fset.isSet("timeout") && props["timeout"] != "" {
		if v, err := strconv.Atoi(props["timeout"]); err == nil {
			c.Timeout = v
		} else {
			return fmt.Errorf("invalid timeout value in config file: %q", props["timeout"])
		}
	}
	if !fset.isSet("auth-type") && props["auth.type"] != "" {
		c.OAuth2.AuthType = props["auth.type"]
	}
	if c.OAuth2.ClientID == "" && props["oauth2.client-id"] != "" {
		c.OAuth2.ClientID = props["oauth2.client-id"]
	}
	if c.OAuth2.Scopes == "" && props["oauth2.scopes"] != "" {
		c.OAuth2.Scopes = props["oauth2.scopes"]
	}
	if c.OAuth2.AuthorizationServerURL == "" && props["oauth2.authorization-server-url"] != "" {
		c.OAuth2.AuthorizationServerURL = props["oauth2.authorization-server-url"]
	}

	return nil
}

// resolvedConfigPath determines which config file to use:
// --config flag > default path > none
func (c *Config) resolvedConfigPath() string {
	if c.ConfigFile != "" {
		return c.ConfigFile
	}
	defaultPath := DefaultConfigPath()
	if defaultPath == "" {
		return ""
	}
	if _, err := os.Stat(defaultPath); err == nil {
		return defaultPath
	}
	return ""
}

// Validate checks that the configuration is valid and returns an error describing what is wrong.
func (c *Config) Validate() error {
	if c.OAuth2.AuthType != "" && c.OAuth2.AuthType != "oauth2" {
		return &UsageError{Message: fmt.Sprintf("unsupported auth type %q: supported values are \"oauth2\"", c.OAuth2.AuthType)}
	}

	var missing []string
	if c.Host == "" {
		missing = append(missing, "--host (or TRINO_HOST)")
	}
	if c.OAuth2.AuthType != "oauth2" {
		if c.User == "" {
			missing = append(missing, "--user (or TRINO_USER)")
		}
		if c.Password == "" {
			missing = append(missing, "--password (or TRINO_PASSWORD)")
		}
	}
	if len(missing) > 0 {
		return &UsageError{Message: fmt.Sprintf("missing required configuration: %s", strings.Join(missing, ", "))}
	}

	// --action and --query are mutually exclusive
	if c.Action != "" && c.Query != "" {
		return &UsageError{Message: "--action and --query are mutually exclusive"}
	}

	// At least one of --action or --query must be provided
	if c.Action == "" && c.Query == "" {
		return &UsageError{Message: "provide either --action or --query"}
	}

	if c.Format != "json" && c.Format != "table" {
		return &UsageError{Message: fmt.Sprintf("unsupported format %q: supported formats are \"json\" and \"table\"", c.Format)}
	}

	if c.Insecure && !c.SSL {
		fmt.Fprintf(os.Stderr, "Warning: --insecure has no effect without --ssl\n")
	}

	if c.Limit < 0 {
		return &UsageError{Message: fmt.Sprintf("--limit must be a non-negative integer, got %d", c.Limit)}
	}

	return nil
}

// BaseURL constructs the base URL for the Trino server from config.
func (c *Config) BaseURL() string {
	scheme := "http"
	if c.SSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s:%d", scheme, c.Host, c.Port)
}

// UsageError represents a user-facing usage error (exit code 2).
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string {
	return e.Message
}
