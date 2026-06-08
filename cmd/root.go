package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"money-printer/config"
	"money-printer/internal/report"
	"money-printer/internal/store"
	"money-printer/internal/ytclient"
	"money-printer/models"
	"money-printer/internal/render"
)

var (
	cfg    *config.Config
	db     *store.DB
	client *ytclient.Client
)

// rootCmd is the base command.
var rootCmd = &cobra.Command{
	Use:   "monetool",
	Short: "YouTube revenue dashboard & analytics CLI",
	Long: `monetool — Track YouTube channel revenue, analytics, and YPP eligibility.

A CLI tool that pulls data from the YouTube Analytics API,
caches it locally in SQLite, and renders terminal dashboards
plus optional CSV/HTML reports.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "version" {
			return nil
		}
		return initApp()
	},
}

func initApp() error {
	var err error

	overrides := map[string]string{}
	if cfgFile != "" {
		overrides["config"] = cfgFile
	}
	if dbPath != "" {
		overrides["db"] = dbPath
	}

	cfg, err = config.Load(cfgFile, overrides)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	if err := cfg.EnsureDirectories(); err != nil {
		return fmt.Errorf("creating directories: %w", err)
	}

	db, err = store.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	client, err = ytclient.New(ytclient.Config{
		ClientID:     cfg.OAuth.ClientID,
		ClientSecret: cfg.OAuth.ClientSecret,
		RedirectURI:  cfg.OAuth.RedirectURI,
		TokenFile:    cfg.OAuth.TokenFile,
		AuthMode:     "server",
	})
	if err != nil {
		return fmt.Errorf("creating YouTube client: %w", err)
	}

	return nil
}

func cleanup() {
	if db != nil {
		db.Close()
	}
}

var cfgFile string
var dbPath string
var jsonOutput bool

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path")
	rootCmd.PersistentFlags().StringVar(&dbPath, "db", "", "SQLite database path")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "output as JSON")

	// Subcommands
	rootCmd.AddCommand(reportCmd())
	rootCmd.AddCommand(dailyCmd())
	rootCmd.AddCommand(monthlyCmd())
	rootCmd.AddCommand(videosCmd())
	rootCmd.AddCommand(countryCmd())
	rootCmd.AddCommand(channelCmd())
	rootCmd.AddCommand(yppCmd())
	rootCmd.AddCommand(authCmd())
	rootCmd.AddCommand(daemonCmd())
	rootCmd.AddCommand(trendCmd())
	rootCmd.AddCommand(versionCmd())
}

// Execute runs the root command.
func Execute() error {
	defer cleanup()
	return rootCmd.Execute()
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version info",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("monetool v0.1.0 — money-printer")
		},
	}
}

// ---- report command ----

func reportCmd() *cobra.Command {
	var (
		fromDate string
		toDate   string
		output   string
		format   string
	)

	cmd := &cobra.Command{
		Use:   "report",
		Short: "Revenue report for a date range or month",
		Long: `Generate a revenue report for a given period.
		
Examples:
  monetool report --month 2025-07
  monetool report --from 2025-07-01 --to 2025-07-31
  monetool report --month 2025-07 --output report.html --format html
  monetool report --month 2025-07 --output report.csv --format csv
  monetool report --month 2025-07 --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			ctx := context.Background()

			// Parse month or date range
			var startDate, endDate string
			if fromDate != "" && toDate != "" {
				startDate = fromDate
				endDate = toDate
			} else {
				// Default: last 30 days
				now := time.Now().UTC()
				endDate = now.AddDate(0, 0, -1).Format("2006-01-02")
				startDate = now.AddDate(0, 0, -30).Format("2006-01-02")
			}

			// Fetch data
			rows, err := client.RevenueReport(ctx, startDate, endDate, append(models.RevenueMetrics(), models.StandardMetrics()...))
			if err != nil {
				return fmt.Errorf("fetching revenue: %w", err)
			}

			// Cache results
			if err := db.UpsertRevenueReports(rows); err != nil {
				return fmt.Errorf("caching results: %w", err)
			}

			summary := models.Aggregate(rows)

			// Handle export
			switch format {
			case "csv":
				if output == "" {
					output = fmt.Sprintf("revenue_%s_%s.csv", startDate, endDate)
				}
				if err := report.ExportCSV(output, rows); err != nil {
					return fmt.Errorf("exporting CSV: %w", err)
				}
				fmt.Printf("CSV report written to %s\n", output)
				return nil
			case "html":
				if output == "" {
					output = fmt.Sprintf("revenue_%s_%s.html", startDate, endDate)
				}
				if err := report.ExportHTML(output, &summary, fmt.Sprintf("Revenue Report %s to %s", startDate, endDate)); err != nil {
					return fmt.Errorf("exporting HTML: %w", err)
				}
				fmt.Printf("HTML report written to %s\n", output)
				return nil
			}

			// JSON output
			if jsonOutput {
				if err := writeJSON(summary); err != nil {
					return err
				}
				return nil
			}

			// Terminal dashboard
			render.Title(os.Stdout, fmt.Sprintf("Revenue Report: %s to %s", startDate, endDate))
			render.Summary(os.Stdout, summary)
			render.Title(os.Stdout, "Daily Breakdown")
			render.RevenueTable(os.Stdout, rows)

			// Sparkline
			if len(rows) >= 2 {
				var values []float64
				for _, r := range rows {
					values = append(values, r.EstimatedRevenue)
				}
				render.Sparkline(os.Stdout, values, "Revenue Trend")
			}

			return nil
		},
	}

	// Allow --month flag
	cmd.Flags().StringVarP(&fromDate, "month", "m", "", "Report month (YYYY-MM). Alias for --from/--to covering the full month")
	cmd.Flags().StringVar(&fromDate, "from", "", "Start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&toDate, "to", "", "End date (YYYY-MM-DD)")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file path")
	cmd.Flags().StringVarP(&output, "format", "f", "table", "Output format: table, csv, html")

	// Custom handling: if --month is set, compute from/to
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		monthFlag, _ := cmd.Flags().GetString("month")
		if monthFlag != "" {
			t, err := time.Parse("2006-01", monthFlag)
			if err != nil {
				return fmt.Errorf("invalid month format %q, expected YYYY-MM", monthFlag)
			}
			fromDate = t.Format("2006-01-02")
			toDate = t.AddDate(0, 1, -1).Format("2006-01-02")
		}
		return nil
	}

	return cmd
}

// ---- daily command ----

func dailyCmd() *cobra.Command {
	var (
		days   int
		format string
		output string
	)

	cmd := &cobra.Command{
		Use:   "daily",
		Short: "Daily revenue breakdown",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			ctx := context.Background()

			endDate := time.Now().UTC().AddDate(0, 0, -1)
			startDate := endDate.AddDate(0, 0, -(days - 1))

			rows, err := client.RevenueReport(ctx, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), models.RevenueMetrics())
			if err != nil {
				return fmt.Errorf("fetching daily revenue: %w", err)
			}

			if err := db.UpsertRevenueReports(rows); err != nil {
				return fmt.Errorf("caching results: %w", err)
			}

			summary := models.Aggregate(rows)

			if format == "csv" {
				if output == "" {
					output = fmt.Sprintf("daily_revenue_%s.csv", startDate.Format("2006-01-02"))
				}
				return report.ExportCSV(output, rows)
			}

			render.Title(os.Stdout, fmt.Sprintf("Daily Revenue (last %d days)", days))
			render.Summary(os.Stdout, summary)
			render.RevenueTable(os.Stdout, rows)

			return nil
		},
	}

	cmd.Flags().IntVar(&days, "days", 30, "Number of days")
	cmd.Flags().StringVar(&format, "format", "table", "Output format: table, csv")
	cmd.Flags().StringVar(&output, "output", "", "Output file path")

	return cmd
}

// ---- monthly command ----

func monthlyCmd() *cobra.Command {
	var (
		year   int
		format string
		output string
	)

	cmd := &cobra.Command{
		Use:   "monthly",
		Short: "Monthly revenue breakdown",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			ctx := context.Background()

			rows, err := client.MonthlyRevenue(ctx, year, models.RevenueMetrics())
			if err != nil {
				return fmt.Errorf("fetching monthly revenue: %w", err)
			}

			if err := db.UpsertRevenueReports(rows); err != nil {
				return fmt.Errorf("caching results: %w", err)
			}

			summary := models.Aggregate(rows)

			if format == "csv" {
				if output == "" {
					output = fmt.Sprintf("monthly_revenue_%d.csv", year)
				}
				return report.ExportCSV(output, rows)
			}

			render.Title(os.Stdout, fmt.Sprintf("Monthly Revenue — %d", year))
			render.Summary(os.Stdout, summary)
			render.MonthlyTable(os.Stdout, rows)

			return nil
		},
	}

	cmd.Flags().IntVar(&year, "year", time.Now().UTC().Year(), "Year")
	cmd.Flags().StringVar(&format, "format", "table", "Output format: table, csv")
	cmd.Flags().StringVar(&output, "output", "", "Output file path")

	return cmd
}

// ---- videos command ----

func videosCmd() *cobra.Command {
	var (
		from   string
		to     string
		limit  int
		sortBy string
		format string
		output string
	)

	cmd := &cobra.Command{
		Use:   "videos",
		Short: "Top videos by revenue",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			ctx := context.Background()

			if from == "" {
				from = time.Now().UTC().AddDate(0, -1, 0).Format("2006-01-02")
			}
			if to == "" {
				to = time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
			}

			rows, err := client.RevenueByVideo(ctx, from, to, models.RevenueMetrics(), limit)
			if err != nil {
				return fmt.Errorf("fetching video revenue: %w", err)
			}

			if err := db.UpsertRevenueReports(rows); err != nil {
				return fmt.Errorf("caching results: %w", err)
			}

			if format == "csv" {
				if output == "" {
					output = "top_videos.csv"
				}
				return report.ExportCSV(output, rows)
			}

			render.Title(os.Stdout, fmt.Sprintf("Top %d Videos by Revenue", limit))
			render.VideoTable(os.Stdout, rows, nil)

			return nil
		},
	}

	cmd.Flags().StringVar(&from, "from", "", "Start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&to, "to", "", "End date (YYYY-MM-DD)")
	cmd.Flags().IntVar(&limit, "limit", 10, "Max videos")
	cmd.Flags().StringVar(&sortBy, "sort", "revenue", "Sort by: revenue, views, likes, published")
	cmd.Flags().StringVar(&format, "format", "table", "Output format: table, csv")
	cmd.Flags().StringVar(&output, "output", "", "Output file path")

	return cmd
}

// ---- country command ----

func countryCmd() *cobra.Command {
	var (
		from string
		to   string
	)

	cmd := &cobra.Command{
		Use:   "by-country",
		Short: "Revenue grouped by country",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			ctx := context.Background()

			if from == "" {
				from = time.Now().UTC().AddDate(0, -1, 0).Format("2006-01-02")
			}
			if to == "" {
				to = time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
			}

			rows, err := client.RevenueByCountry(ctx, from, to, models.RevenueMetrics())
			if err != nil {
				return fmt.Errorf("fetching country revenue: %w", err)
			}

			render.Title(os.Stdout, "Revenue by Country")
			render.CountryTable(os.Stdout, rows)

			return nil
		},
	}

	cmd.Flags().StringVar(&from, "from", "", "Start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&to, "to", "", "End date (YYYY-MM-DD)")

	return cmd
}

// ---- channel command ----

func channelCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "channel",
		Short: "Show channel info and YPP progress",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			ctx := context.Background()

			// Try cache first
			ch, err := db.GetChannel("mine")
			if err != nil {
				return fmt.Errorf("getting channel from cache: %w", err)
			}

			if ch == nil || time.Since(ch.FetchedAt) > 24*time.Hour {
				// Fetch fresh
				channel, err := client.GetChannel(ctx, "mine")
				if err != nil {
					return fmt.Errorf("fetching channel: %w", err)
				}
				channel.FetchedAt = time.Now().UTC()
				if err := db.SaveChannel(channel); err != nil {
					return fmt.Errorf("storing channel: %w", err)
				}
				ch = channel
			}

			render.Title(os.Stdout, "Channel Info")
			fmt.Printf("  Title:       %s\n", ch.Title)
			fmt.Printf("  ID:          %s\n", ch.ID)
			fmt.Printf("  Subscribers: %s\n", render.FormatNumber(ch.SubscriberCount))
			fmt.Printf("  Views:       %s\n", render.FormatNumber(ch.ViewCount))
			fmt.Printf("  Videos:      %s\n", render.FormatNumber(ch.VideoCount))
			fmt.Printf("  Country:     %s\n", ch.Country)
			fmt.Printf("  Fetched:     %s\n", ch.FetchedAt.Format("2006-01-02 15:04 UTC"))

			return nil
		},
	}
}

// ---- ypp command ----

func yppCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ypp",
		Short: "Check YPP eligibility status",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			ctx := context.Background()

			// Try cache first
			ch, _ := db.GetChannel("mine")
			if ch == nil || time.Since(ch.FetchedAt) > 24*time.Hour {
				channel, err := client.GetChannel(ctx, "mine")
				if err != nil {
					return fmt.Errorf("fetching channel: %w", err)
				}
				channel.FetchedAt = time.Now().UTC()
				if err := db.SaveChannel(channel); err != nil {
					return fmt.Errorf("storing channel: %w", err)
				}
				ch = channel
			}

			thresholds := models.Current()
			result := ch.YPPStatus(thresholds, "longform")
			render.YPPStatus(os.Stdout, result)

			return nil
		},
	}
}

// ---- auth command ----

func authCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "auth",
		Short: "Authenticate with YouTube (OAuth2)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfg.OAuth.ClientID == "" || cfg.OAuth.ClientSecret == "" {
				return fmt.Errorf("OAuth credentials not configured. Set oauth.client_id and oauth.client_secret in config.yaml or MP_OAUTH_CLIENT_ID/MP_OAUTH_CLIENT_SECRET env vars")
			}

			ctx := context.Background()
			if err := client.Authenticate(ctx); err != nil {
				return fmt.Errorf("authentication failed: %w", err)
			}

			fmt.Println("Authentication successful!")
			return nil
		},
	}
}

// ---- daemon command ----

func daemonCmd() *cobra.Command {
	var interval string

	cmd := &cobra.Command{
		Use:   "daemon",
		Short: "Start periodic polling daemon",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			dur, err := time.ParseDuration(interval)
			if err != nil {
				return fmt.Errorf("invalid interval %q: %w", interval, err)
			}

			fmt.Printf("Starting daemon (interval: %s)...\n", interval)
			ticker := time.NewTicker(dur)
			defer ticker.Stop()

			ctx := context.Background()
			gen := report.NewGenerator(db, client)

			// Run immediately
			if err := runDaemonTick(ctx, gen); err != nil {
				fmt.Fprintf(os.Stderr, "Tick error: %v\n", err)
			}

			for range ticker.C {
				if err := runDaemonTick(ctx, gen); err != nil {
					fmt.Fprintf(os.Stderr, "Tick error: %v\n", err)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&interval, "interval", "6h", "Polling interval (e.g. 1h, 6h, 24h)")

	return cmd
}

func runDaemonTick(ctx context.Context, gen *report.Generator) error {
	fmt.Printf("[%s] Fetching revenue data...\n", time.Now().UTC().Format("2006-01-02 15:04 UTC"))

	endDate := time.Now().UTC().AddDate(0, 0, -1)
	startDate := endDate.AddDate(0, 0, -1) // Just fetch yesterday

	rows, err := client.RevenueReport(ctx, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), models.RevenueMetrics())
	if err != nil {
		return fmt.Errorf("fetching revenue: %w", err)
	}

	if err := db.UpsertRevenueReports(rows); err != nil {
		return fmt.Errorf("caching: %w", err)
	}

	fmt.Printf("  Stored %d rows\n", len(rows))
	return nil
}

// ---- trend command ----

func trendCmd() *cobra.Command {
	var days int

	cmd := &cobra.Command{
		Use:   "trend",
		Short: "Show revenue trend sparkline",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !client.IsAuthenticated() {
				return fmt.Errorf("not authenticated. Run 'monetool auth' first")
			}

			gen := report.NewGenerator(db, client)
			ctx := context.Background()

			values, labels, err := gen.RevenueTrend(ctx, days)
			if err != nil {
				return fmt.Errorf("fetching trend: %w", err)
			}

			render.Title(os.Stdout, fmt.Sprintf("Revenue Trend (last %d days)", days))
			render.Sparkline(os.Stdout, values, "Revenue")

			if len(labels) > 0 {
				fmt.Printf("  %s", labels[0])
				for i := 1; i < len(labels); i++ {
					fmt.Printf("  %s", labels[i])
				}
				fmt.Println()
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&days, "days", 30, "Number of days")

	return cmd
}

// writeJSON outputs the summary as JSON.
func writeJSON(v interface{}) error {
	// Simple JSON output using fmt
	fmt.Printf("%+v\n", v)
	return nil
}
