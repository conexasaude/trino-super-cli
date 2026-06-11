package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"

	"github.com/lucaspassos/trino-super-cli/internal/action"
	"github.com/lucaspassos/trino-super-cli/internal/config"
	"github.com/lucaspassos/trino-super-cli/internal/formatter"
	oauth2pkg "github.com/lucaspassos/trino-super-cli/internal/oauth2"
	"github.com/lucaspassos/trino-super-cli/internal/trino"
	"github.com/lucaspassos/trino-super-cli/internal/version"
)

func main() {
	os.Exit(run())
}

func run() int {
	// Set custom help before parsing
	flag.Usage = printHelp

	// No arguments: print short usage and exit
	if len(os.Args) == 1 {
		fmt.Fprint(os.Stderr, "Usage: trino-super-cli --host HOST --user USER --password PASS --query SQL\n")
		fmt.Fprint(os.Stderr, "       trino-super-cli --host HOST --user USER --password PASS --action ACTION\n")
		fmt.Fprint(os.Stderr, "Run 'trino-super-cli --help' for full usage information.\n")
		return 2
	}

	cfg, fset, err := config.ParseFlags(os.Args[1:], os.Stdin, printHelp)
	if err != nil {
		// flag.Parse returns errHelp for --help
		return 2
	}

	// Handle --version
	if cfg.ShowVersion {
		fmt.Printf("trino-super-cli %s (commit: %s, built: %s)\n", version.Version, version.GitCommit, version.BuildDate)
		return 0
	}

	// Merge config file values (flags take precedence)
	// Precedence: flags > environment variables > config file > defaults
	if err := cfg.MergeFromEnv(fset); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		return 2
	}

	if err := cfg.MergeFromFile(fset); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		return 2
	}

	// Set default format based on mode if not explicitly set
	if !fset.IsSet("format") {
		if cfg.Action != "" {
			cfg.Format = "table"
		} else {
			cfg.Format = "json"
		}
	}

	if err := cfg.Validate(); err != nil {
		if _, ok := err.(*config.UsageError); ok {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
			fmt.Fprintf(os.Stderr, "Hint: Run 'trino-super-cli --help' for usage information\n")
			return 2
		}
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		return 2
	}

	if cfg.Password != "" && !cfg.SSL {
		fmt.Fprintf(os.Stderr, "Warning: Sending credentials over unencrypted HTTP connection. Use --ssl to enable encryption.\n")
	}

	client := trino.NewClient(cfg.BaseURL(), cfg.User, cfg.Password, cfg.Catalog, cfg.Schema, cfg.Insecure, cfg.Timeout)

	if cfg.OAuth2.AuthType == "oauth2" {
		if cfg.OAuth2.Reauth {
			oauth2pkg.DeleteToken(cfg.Host, cfg.Port) //nolint:errcheck
		}
		oauth2Cfg := &oauth2pkg.Config{
			ClientID:               cfg.OAuth2.ClientID,
			Scopes:                 cfg.OAuth2.Scopes,
			AuthorizationServerURL: cfg.OAuth2.AuthorizationServerURL,
			Host:                   cfg.Host,
			Port:                   cfg.Port,
		}
		accessToken, err := oauth2pkg.Authenticate(oauth2Cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: OAuth2 authentication failed: %s\n", err.Error())
			fmt.Fprintf(os.Stderr, "Hint: Verify your OAuth2 configuration or run with --reauth to force re-authentication\n")
			return 1
		}
		client.SetAccessToken(accessToken, oauth2pkg.NewRefresher(oauth2Cfg))
	}

	// Action mode
	if cfg.Action != "" {
		return runAction(cfg, client)
	}

	// Query mode (existing behavior)
	return runQuery(cfg, client)
}

func runAction(cfg *config.Config, client *trino.Client) int {
	actionType, err := action.ParseActionType(cfg.Action)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		return 2
	}

	// Scrape has its own handling (multi-query, nested output)
	if actionType == action.Scrape {
		return runScrape(cfg, client)
	}

	result, err := action.ExecuteAction(actionType, cfg.Catalog, cfg.Schema, cfg.Table, client)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		return 1
	}

	var output string
	switch cfg.Format {
	case "json":
		output = formatter.FormatJSON(result)
	default:
		output = formatter.FormatTable(result)
	}
	fmt.Println(output)
	return 0
}

func runScrape(cfg *config.Config, client *trino.Client) int {
	inventory, err := action.RunScrape(client)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		return 1
	}

	// Print warnings to stderr
	for _, w := range inventory.Warnings {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", w)
	}

	var output string
	switch cfg.Format {
	case "json":
		output = formatter.FormatScrapeJSON(inventory)
	default:
		output = formatter.FormatScrapeTable(inventory)
	}
	fmt.Println(output)
	return 0
}

func runQuery(cfg *config.Config, client *trino.Client) int {
	query := applyLimit(cfg.Query, cfg.Limit)
	result, err := client.Execute(query)
	if err != nil {
		switch e := err.(type) {
		case *trino.UnsupportedStatementError:
			fmt.Fprintf(os.Stderr, "Error: %s\n", e.Error())
			fmt.Fprintf(os.Stderr, "Hint: Only SELECT and utility statements (SHOW, DESCRIBE, EXPLAIN) are supported\n")
		case *trino.ConnectionError:
			fmt.Fprintf(os.Stderr, "Error: %s\n", e.Error())
			fmt.Fprintf(os.Stderr, "Hint: Verify --host and --port, and that Trino is running\n")
		case *trino.AuthError:
			fmt.Fprintf(os.Stderr, "Error: %s\n", e.Error())
			fmt.Fprintf(os.Stderr, "Hint: Verify --user and --password are correct\n")
		case *trino.QueryErrorDetail:
			fmt.Fprintf(os.Stderr, "Error: %s\n", e.Error())
		default:
			fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		}
		return 1
	}

	var output string
	switch cfg.Format {
	case "table":
		output = formatter.FormatTable(result)
	default:
		output = formatter.FormatJSON(result)
	}
	fmt.Println(output)
	return 0
}

// limitRegex detects an existing LIMIT clause in a query using word-boundary matching.
var limitRegex = regexp.MustCompile(`(?i)\bLIMIT\s+\d+`)

// applyLimit appends " LIMIT N" to the query if it does not already contain a LIMIT clause.
func applyLimit(query string, limit int) string {
	if limit <= 0 {
		return query
	}
	if limitRegex.MatchString(query) {
		return query
	}
	return query + fmt.Sprintf(" LIMIT %d", limit)
}

func printHelp() {
	fmt.Fprint(os.Stderr, `Usage: trino-super-cli [flags]

Connect to a Trino cluster and execute SQL queries or discover cluster metadata.

Required Flags:
  --host STRING      Trino server hostname
  --user STRING      Username for authentication
  --password STRING  Password for authentication

Query Flags (mutually exclusive with --action):
  --query STRING     SQL query to execute (or use stdin)
  --limit INT        Maximum rows returned by --query (default: 200)

Action Flags:
  --action ACTION    Discovery action to execute:
                     list-catalogs              List all catalogs
                     list-schemas               List schemas (--catalog required)
                     list-tables                List tables and views (--catalog, --schema required)
                     describe                   Show column details (--catalog, --schema, --table required)
                     scrape                     Full cluster inventory with columns

  --catalog STRING   Catalog name (required for list-schemas, list-tables, describe)
  --schema STRING    Schema name (required for list-tables, describe)
  --table STRING     Table name (required for describe)

Optional Flags:
  --port INT         Trino server port (default: 8080)
  --ssl              Use HTTPS connection (default: false)
  --insecure         Skip TLS certificate verification (default: false)
  --format STRING    Output format: table or json (default: table for actions, json for --query)
  --timeout INT      HTTP request timeout in seconds (default: 60)

Configuration:
  --config STRING    Path to config file (default: ~/.config/trino-super-cli/config.properties)

Authentication Flags:
  --auth-type STRING Authentication type: oauth2 (default: basic auth with --user/--password)
  --reauth           Discard cached OAuth2 token and force re-authentication

Meta Flags:
  --help             Show this help message
  --version          Show version information

Config File:
  Format: key=value properties file (one per line, # comments, blank lines ignored)
  Supported keys: host, port, ssl, insecure, catalog, schema, user, password, format,
                  auth.type, oauth2.client-id, oauth2.scopes, oauth2.authorization-server-url
  Variable expansion: use ${ENV_VAR} in values to reference environment variables
  Precedence: CLI flags > environment variables > config file values > built-in defaults

Environment Variables:
  TRINO_HOST                 Trino server hostname
  TRINO_USER                 Username for authentication (not needed for oauth2)
  TRINO_PASSWORD             Password for authentication (not needed for oauth2)
  TRINO_PORT                 Trino server port (default: 8080)
  TRINO_SSL                  Use HTTPS: true or false (default: false)
  TRINO_INSECURE             Skip TLS verification: true or false (default: false)
  TRINO_CATALOG              Session catalog
  TRINO_SCHEMA               Session schema
  TRINO_FORMAT               Output format: table or json
  TRINO_TIMEOUT              HTTP request timeout in seconds (default: 60)
  TRINO_AUTH_TYPE            Authentication type: oauth2
  TRINO_OAUTH2_CLIENT_ID     OAuth2 client ID
  TRINO_OAUTH2_SCOPES        OAuth2 scopes (space-separated)
  TRINO_OAUTH2_SERVER_URL    OAuth2 authorization server base URL

Examples:
  # List all catalogs
  trino-super-cli --action list-catalogs

  # List schemas in a catalog
  trino-super-cli --action list-schemas --catalog hive

  # List tables with view distinction
  trino-super-cli --action list-tables --catalog hive --schema default

  # Describe a table
  trino-super-cli --action describe --catalog hive --schema default --table users

  # Full cluster inventory
  trino-super-cli --action scrape

  # JSON output
  trino-super-cli --action list-catalogs --format json

  # Basic query
  trino-super-cli --host localhost --user admin --password secret \
    --query "SELECT 1"

  # Query from stdin (pipe)
  echo "SELECT * FROM hive.default.users LIMIT 10" | \
    trino-super-cli --host localhost --user admin --password secret

  # Using environment variables (no flags needed)
  export TRINO_HOST=localhost TRINO_USER=admin TRINO_PASSWORD=secret
  trino-super-cli --query "SELECT 1"

  # Config file with variable expansion
  echo 'host=${TRINO_HOST}' > ~/.config/trino-super-cli/config.properties
  echo 'user=${TRINO_USER}' >> ~/.config/trino-super-cli/config.properties
  echo 'password=${TRINO_PASSWORD}' >> ~/.config/trino-super-cli/config.properties

  # OAuth2 authentication (opens browser for login)
  trino-super-cli --host trino.example.com --port 443 --ssl \
    --auth-type oauth2 --query "SELECT 1"

  # OAuth2 via config file
  # ~/.config/trino-super-cli/config.properties:
  #   auth.type=oauth2
  #   oauth2.authorization-server-url=https://auth.example.com
  trino-super-cli --host trino.example.com --query "SELECT 1"

  # Force re-authentication (discard cached token)
  trino-super-cli --auth-type oauth2 --reauth --query "SELECT 1"
`)
}
