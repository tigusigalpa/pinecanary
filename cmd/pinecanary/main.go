package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/tigusigalpa/pinecanary/internal/api"
	"github.com/tigusigalpa/pinecanary/internal/auth"
	"github.com/tigusigalpa/pinecanary/internal/compare"
	"github.com/tigusigalpa/pinecanary/internal/config"
	"github.com/tigusigalpa/pinecanary/internal/contract"
	"github.com/tigusigalpa/pinecanary/internal/manifest"
	"github.com/tigusigalpa/pinecanary/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		usage()
		return nil
	}
	if args[0] == "manifest" {
		return manifestCommand(args[1:])
	}
	if args[0] == "config" {
		return configCommand(args[1:])
	}
	if args[0] == "serve" {
		return serve(args[1:])
	}
	c, err := loadConfig(args)
	if err != nil {
		return err
	}
	s, err := store.Open(c.Storage.SQLitePath)
	if err != nil {
		return err
	}
	defer s.Close()
	if err = configureComparisonProfile(s, c); err != nil {
		return err
	}
	ctx := context.Background()
	switch args[0] {
	case "project":
		return projectCommand(ctx, s, args[1:])
	case "variant":
		return variantCommand(ctx, s, c, args[1:])
	case "run":
		return runCommand(ctx, s, c, args[1:])
	case "observation":
		return observationCommand(ctx, s, args[1:])
	case "diff":
		return diffCommand(ctx, s, args[1:])
	}
	return fmt.Errorf("unknown command %q", args[0])
}
func loadConfig(args []string) (config.Config, error) {
	path := "pinecanary.yaml"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--config" {
			path = args[i+1]
		}
	}
	return config.Load(path)
}
func configureComparisonProfile(s *store.Store, c config.Config) error {
	if c.Comparison.ProfileFile == "" {
		return nil
	}
	b, err := os.ReadFile(c.Comparison.ProfileFile)
	if err != nil {
		return fmt.Errorf("read comparison profile: %w", err)
	}
	profiles, err := compare.LoadProfiles(b)
	if err != nil {
		return fmt.Errorf("load comparison profile: %w", err)
	}
	p, ok := profiles[c.Comparison.NumericProfile]
	if !ok {
		return fmt.Errorf("comparison numeric profile %q not found", c.Comparison.NumericProfile)
	}
	s.SetComparisonProfile(p)
	return nil
}
func manifestCommand(a []string) error {
	if len(a) != 2 {
		return fmt.Errorf("usage: pinecanary manifest <hash|validate> <manifest.json>")
	}
	b, e := os.ReadFile(a[1])
	if e != nil {
		return e
	}
	m, e := manifest.Decode(b)
	if e != nil {
		return e
	}
	switch a[0] {
	case "hash":
		h, _ := manifest.ConfigHash(m.Inputs)
		fmt.Println(h)
	case "validate":
		fmt.Println("valid")
	default:
		return fmt.Errorf("unknown manifest command")
	}
	return nil
}
func configCommand(a []string) error {
	if len(a) < 1 || a[0] != "check" {
		return fmt.Errorf("usage: pinecanary config check --config pinecanary.yaml")
	}
	c, e := loadConfig(a)
	if e != nil {
		return e
	}
	fmt.Printf("valid: listen=%s sqlite=%s\n", c.Server.Listen, c.Storage.SQLitePath)
	return nil
}
func projectCommand(ctx context.Context, s *store.Store, a []string) error {
	if len(a) < 1 {
		return fmt.Errorf("usage: pinecanary project <create|list>")
	}
	if a[0] == "create" {
		if len(a) < 2 {
			return fmt.Errorf("project slug is required")
		}
		fs := flag.NewFlagSet("project create", flag.ContinueOnError)
		name := fs.String("name", "", "name")
		if e := fs.Parse(a[2:]); e != nil {
			return e
		}
		p, e := s.CreateProject(ctx, a[1], *name)
		if e == nil {
			fmt.Printf("%s\t%s\n", p.Slug, p.ID)
		}
		return e
	}
	if a[0] == "list" {
		ps, e := s.ListProjects(ctx)
		if e != nil {
			return e
		}
		for _, p := range ps {
			fmt.Printf("%s\t%s\t%s\n", p.Slug, p.Name, p.ID)
		}
		return nil
	}
	return fmt.Errorf("unknown project command")
}
func variantCommand(ctx context.Context, s *store.Store, c config.Config, a []string) error {
	if len(a) < 1 {
		return fmt.Errorf("usage: pinecanary variant <create|list|rotate-token>")
	}
	switch a[0] {
	case "create":
		if len(a) < 2 {
			return fmt.Errorf("project is required")
		}
		fs := flag.NewFlagSet("variant create", flag.ContinueOnError)
		name := fs.String("name", "", "variant name")
		file := fs.String("manifest", "", "manifest path")
		if e := fs.Parse(a[2:]); e != nil {
			return e
		}
		if *name == "" || *file == "" {
			return fmt.Errorf("--name and --manifest are required")
		}
		b, e := os.ReadFile(*file)
		if e != nil {
			return e
		}
		m, e := manifest.Decode(b)
		if e != nil {
			return e
		}
		token, hash, e := auth.Generate()
		if e != nil {
			return e
		}
		v, e := s.CreateVariant(ctx, a[1], *name, m, hash)
		if e != nil {
			return e
		}
		base := strings.TrimRight(c.Server.PublicBaseURL, "/")
		if base == "" {
			base = "http://" + c.Server.Listen
		}
		fmt.Printf("variant_id: %s\nwebhook_url: %s/v1/ingest/%s/%s\n", v.ID, base, v.ID, token)
		return nil
	case "list":
		if len(a) != 2 {
			return fmt.Errorf("usage: pinecanary variant list <project>")
		}
		vs, e := s.ListVariants(ctx, a[1])
		if e != nil {
			return e
		}
		for _, v := range vs {
			fmt.Printf("%s\t%s\t%s\n", v.Name, v.ID, v.ConfigHash)
		}
		return nil
	case "rotate-token":
		if len(a) != 2 {
			return fmt.Errorf("usage: pinecanary variant rotate-token <variant-id-or-name>")
		}
		v, e := s.FindVariantAny(ctx, a[1])
		if e != nil {
			return e
		}
		token, hash, e := auth.Generate()
		if e != nil {
			return e
		}
		if e = s.RotateToken(ctx, v.ID, hash); e != nil {
			return e
		}
		fmt.Printf("variant_id: %s\ntoken: %s\n", v.ID, token)
		return nil
	}
	return fmt.Errorf("unknown variant command")
}
func runCommand(ctx context.Context, s *store.Store, c config.Config, a []string) error {
	if len(a) < 1 {
		return fmt.Errorf("usage: pinecanary run <start|stop|summary>")
	}
	switch a[0] {
	case "start":
		if len(a) < 2 {
			return fmt.Errorf("project is required")
		}
		fs := flag.NewFlagSet("run start", flag.ContinueOnError)
		base := fs.String("baseline", "", "baseline variant")
		cand := fs.String("candidate", "", "candidate variant")
		grace := fs.Duration("grace", c.DefaultGrace(), "pairing grace")
		if e := fs.Parse(a[2:]); e != nil {
			return e
		}
		if *base == "" || *cand == "" {
			return fmt.Errorf("--baseline and --candidate are required")
		}
		r, e := s.StartRun(ctx, a[1], *base, *cand, *grace)
		if e == nil {
			fmt.Println(r.ID)
		}
		return e
	case "stop":
		if len(a) != 2 {
			return fmt.Errorf("run id required")
		}
		return s.StopRun(ctx, a[1])
	case "summary":
		if len(a) != 2 {
			return fmt.Errorf("run id or latest required")
		}
		summary, e := s.Summary(ctx, a[1])
		if e != nil {
			return e
		}
		fmt.Printf("run=%s\npaired_bars=%d\naction_bars=%d\nobserved_slots=%d\n", summary.RunID, summary.PairedBars, summary.ActionBars, summary.ObservedSlots)
		verdicts := make([]string, 0, len(summary.Verdicts))
		for verdict := range summary.Verdicts {
			verdicts = append(verdicts, verdict)
		}
		sort.Strings(verdicts)
		for _, verdict := range verdicts {
			count := summary.Verdicts[verdict]
			fmt.Printf("%s=%d\n", verdict, count)
		}
		return nil
	}
	return fmt.Errorf("unknown run command")
}
func observationCommand(ctx context.Context, s *store.Store, a []string) error {
	if len(a) < 1 || a[0] != "list" {
		return fmt.Errorf("usage: pinecanary observation list [--variant id] [--limit n]")
	}
	fs := flag.NewFlagSet("observation list", flag.ContinueOnError)
	v := fs.String("variant", "", "variant id")
	limit := fs.Int("limit", 50, "limit")
	if e := fs.Parse(a[1:]); e != nil {
		return e
	}
	rows, e := s.ListObservations(ctx, *v, *limit)
	if e != nil {
		return e
	}
	for _, r := range rows {
		fmt.Printf("%s\t%s\t%d\t%s\t%s\n", r["variant_id"], r["symbol"], r["bar_close_ms"], r["decision"], r["price_canonical"])
	}
	return nil
}
func diffCommand(ctx context.Context, s *store.Store, a []string) error {
	if len(a) < 1 {
		return fmt.Errorf("usage: pinecanary diff <list|show>")
	}
	if a[0] == "list" {
		if len(a) < 2 {
			return fmt.Errorf("run id or latest required")
		}
		fs := flag.NewFlagSet("diff list", flag.ContinueOnError)
		verdict := fs.String("verdict", "", "filter")
		limit := fs.Int("limit", 100, "limit")
		if e := fs.Parse(a[2:]); e != nil {
			return e
		}
		ds, e := s.ListDiffs(ctx, a[1], *verdict, *limit)
		if e != nil {
			return e
		}
		fmt.Println("BAR CLOSE\tSYMBOL\tBASELINE\tCANDIDATE\tVERDICT")
		for _, d := range ds {
			fmt.Printf("%d\t%s\t%s\t%s\t%s\n", d.BarCloseMS, d.Symbol, d.BaselineDecision, d.CandidateDecision, d.Verdict)
		}
		return nil
	}
	if a[0] == "show" {
		if len(a) != 2 {
			return fmt.Errorf("slot id required")
		}
		d, e := s.Diff(ctx, a[1])
		if e != nil {
			return e
		}
		fmt.Printf("slot=%s verdict=%s\n%s\n", d.SlotID, d.Verdict, d.Detail)
		return nil
	}
	return fmt.Errorf("unknown diff command")
}
func serve(a []string) error {
	c, e := loadConfig(a)
	if e != nil {
		return e
	}
	s, e := store.Open(c.Storage.SQLitePath)
	if e != nil {
		return e
	}
	defer s.Close()
	if e = configureComparisonProfile(s, c); e != nil {
		return e
	}
	limits := contract.Limits{MaxConfigFields: c.Contract.MaxConfigFields, MaxMetrics: c.Contract.MaxMetrics, MaxKeyChars: c.Contract.MaxKeyChars, MaxValueChars: c.Contract.MaxValueChars}
	srv := &http.Server{Addr: c.Server.Listen, Handler: api.Server{Store: s, MaxBodyBytes: c.Server.MaxBodyBytes, Limits: limits}.Handler(), ReadTimeout: 2 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	slog.Info("PineCanary serving", "listen", c.Server.Listen)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	scanCtx, cancelScan := context.WithCancel(context.Background())
	defer cancelScan()
	go func() {
		ticker := time.NewTicker(c.ScanInterval())
		defer ticker.Stop()
		for {
			select {
			case <-scanCtx.Done():
				return
			case <-ticker.C:
			}
			finalized, err := s.FinalizeDue(context.Background())
			if err != nil {
				slog.Error("comparison deadline scan failed", "error", err)
			} else if finalized > 0 {
				slog.Info("comparison slots finalized", "count", finalized)
			}
		}
	}()
	go func() { <-stop; _ = srv.Close() }()
	e = srv.ListenAndServe()
	if errors.Is(e, http.ErrServerClosed) {
		return nil
	}
	return e
}
func usage() {
	fmt.Print("PineCanary — live behavioral regression testing for Pine Script\n\nCommands: serve, project, manifest, variant, run, observation, diff, config\n")
}
