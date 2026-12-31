// Command oca runs OpenCert Academy.
//
//	oca local            offline desktop app on 127.0.0.1 with local profiles (default)
//	oca serve            run the web server for a hosted site
//	oca static           build the browser edition: a static site, progress kept in the browser
//	oca check [-links]   validate content against the registry and publishing rules
//	oca lint [path ...]  style lint (same rules as tools/style/lint.ps1)
//	oca consent-verify [-db path]  walk the consent hash chain and report breaks
//	oca freshness [-dir data/freshness]  compare vendor pages with the last run and write a report
//
// Configuration comes from environment variables (see app/README.md).
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/lint"
	"opencertacademy.com/oca/internal/mail"
	"opencertacademy.com/oca/internal/store"
	"opencertacademy.com/oca/internal/web"
)

func main() {
	args := os.Args[1:]
	// No command means the desktop app: that is what a double click runs.
	cmd := "local"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "local":
		err = runLocal(args)
	case "serve":
		err = serve(args)
	case "static":
		err = runStatic(args)
	case "check":
		err = check(args)
	case "lint":
		err = runLint(args)
	case "consent-verify":
		err = consentVerify(args)
	case "freshness":
		err = freshness(args)
	default:
		err = fmt.Errorf("unknown command %q (local, serve, static, check, lint, consent-verify, freshness)", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// projectRoot finds the folder holding data/exam-registry.yaml: OCA_ROOT, else
// the folder of the program itself (the desktop package keeps content and data
// next to the binary), else the working directory and its parents.
func projectRoot() (string, error) {
	if v := os.Getenv("OCA_ROOT"); v != "" {
		return filepath.Abs(v)
	}
	if exe, err := os.Executable(); err == nil {
		if exe, err = filepath.EvalSymlinks(exe); err == nil {
			dir := filepath.Dir(exe)
			if _, err := os.Stat(filepath.Join(dir, "data", "exam-registry.yaml")); err == nil {
				return dir, nil
			}
		}
	}
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "data", "exam-registry.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("project root not found (set OCA_ROOT)")
		}
		dir = parent
	}
}

// emailSet reads a comma-separated list of emails into a lowercase set.
func emailSet(list string) map[string]bool {
	set := map[string]bool{}
	for _, e := range strings.Split(list, ",") {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			set[e] = true
		}
	}
	return set
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", env("OCA_ADDR", "127.0.0.1:8080"), "listen address")
	fs.Parse(args)

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	root, err := projectRoot()
	if err != nil {
		return err
	}
	lib, err := content.Load(root)
	if err != nil {
		return err
	}
	if probs := lib.Check(); len(probs) > 0 {
		for _, p := range probs {
			log.Warn("content problem", "file", p.Path, "msg", p.Msg)
		}
	}

	varDir := env("OCA_VAR", filepath.Join(root, "app", "var"))
	if err := os.MkdirAll(varDir, 0o700); err != nil {
		return err
	}
	st, err := store.Open(filepath.Join(varDir, "oca.db"))
	if err != nil {
		return err
	}
	defer st.Close()

	secret, err := loadSecret(varDir)
	if err != nil {
		return err
	}

	cfg := web.Config{
		BaseURL:     strings.TrimRight(env("OCA_BASE_URL", "http://"+*addr), "/"),
		Secure:      env("OCA_SECURE", "0") == "1",
		Private:     env("OCA_PRIVATE", "1") == "1",
		AllowDrafts: env("OCA_ALLOW_DRAFTS", "0") == "1",
		TrustProxy:  env("OCA_TRUST_PROXY", "0") == "1",
		Allowlist:   emailSet(os.Getenv("OCA_ALLOWLIST")),
		Admins:      emailSet(os.Getenv("OCA_ADMINS")),
		ContactTo:   strings.TrimSpace(os.Getenv("OCA_CONTACT_TO")),
		SupportURL:  web.SupportURL(os.Getenv("OCA_SUPPORT_URL")),
		Secret:      secret,
	}
	if raw := strings.TrimSpace(os.Getenv("OCA_SUPPORT_URL")); raw != "" && cfg.SupportURL == "" {
		log.Warn("OCA_SUPPORT_URL ignored: it must be an https:// address", "value", raw)
	}
	if !cfg.Secure {
		log.Warn("OCA_SECURE is not 1: cookies go out without the Secure flag and HSTS stays off. Set OCA_SECURE=1 when the site is served over HTTPS.")
	}
	if os.Getenv("OCA_SECRET") == "" {
		log.Warn("OCA_SECRET is not set: using the generated key in var/secret.key. Set OCA_SECRET in the environment file for production.")
	}

	var mailer mail.Mailer = mail.Outbox{Dir: filepath.Join(varDir, "outbox")}
	if host := os.Getenv("OCA_SMTP_HOST"); host != "" {
		mailer = mail.SMTP{
			Host: host, Port: env("OCA_SMTP_PORT", "587"),
			Username: os.Getenv("OCA_SMTP_USER"), Password: os.Getenv("OCA_SMTP_PASS"),
			From: env("OCA_MAIL_FROM", "no-reply@opencertacademy.com"),
		}
	}
	var breach auth.BreachChecker = auth.HIBP{}
	if env("OCA_HIBP", "1") == "0" {
		breach = auth.NoBreachCheck{}
	}

	srv, err := web.New(cfg, lib, st, mailer, breach, log)
	if err != nil {
		return err
	}
	hs := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go srv.RunMaintenance(ctx) // retention rules of the Privacy Notice, hourly
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	log.Info("listening", "addr", *addr, "private", cfg.Private, "drafts", cfg.AllowDrafts, "lessons", len(lib.Lessons), "questions", len(lib.Questions))
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// loadSecret reads OCA_SECRET (hex) or, in development, a generated key kept
// in var/secret.key. Production sets OCA_SECRET from a root-only env file.
func loadSecret(varDir string) ([]byte, error) {
	if v := os.Getenv("OCA_SECRET"); v != "" {
		b, err := hex.DecodeString(v)
		if err != nil || len(b) < 32 {
			return nil, errors.New("OCA_SECRET must be at least 64 hex characters")
		}
		return b, nil
	}
	path := filepath.Join(varDir, "secret.key")
	if raw, err := os.ReadFile(path); err == nil {
		return hex.DecodeString(strings.TrimSpace(string(raw)))
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(hex.EncodeToString(b)), 0o600); err != nil {
		return nil, err
	}
	return b, nil
}

const linkTimeout = time.Hour

func check(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	release := fs.Bool("release", false, "require reviewed editions and check their cited sources")
	links := fs.Bool("links", false, "also request every source URL and require HTTP 200")
	exam := fs.String("exam", "", "only check content of this exam id (comma-separated list allowed)")
	timeout := fs.Duration("timeout", linkTimeout, "time limit for the link checks")
	fs.Parse(args)
	root, err := projectRoot()
	if err != nil {
		return err
	}
	var ids []string
	if *exam != "" {
		ids = strings.Split(*exam, ",")
	}
	lib, err := content.LoadExams(root, ids)
	if err != nil {
		return err
	}
	probs := append(lib.Check(), lib.CheckCoverage()...)
	if lib.Paths != nil {
		if len(ids) == 0 {
			if _, err := lib.Roadmaps(); err != nil {
				return err
			}
		}
		for _, cert := range lib.Paths.Certs {
			if cert.Exam == "" {
				continue
			}
			var en []content.Project
			for _, lang := range lib.CourseLangs(cert.Exam) {
				projects, err := lib.ProjectSet(cert.Exam, lang, en)
				if err != nil {
					return err
				}
				if lang == "en" {
					en = projects
				}
			}
		}
	}
	if *release {
		probs = append(probs, lib.CheckRelease()...)
	}
	if *links || *release {
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		checkLinks := lib.CheckLinks
		if !*links {
			checkLinks = lib.CheckReleaseLinks
		}
		probs = append(probs, checkLinks(ctx, &http.Client{Timeout: 20 * time.Second})...)
	}
	failed, warned := 0, 0
	for _, p := range probs {
		fmt.Println(p)
		if p.Warn {
			warned++
		} else {
			failed++
		}
	}
	if warned > 0 {
		fmt.Printf("%d lessons, %d questions, %d problem(s), %d warning(s) to check by hand.\n", len(lib.Lessons), len(lib.Questions), failed, warned)
	} else {
		fmt.Printf("%d lessons, %d questions, %d problem(s).\n", len(lib.Lessons), len(lib.Questions), failed)
	}
	if failed > 0 {
		os.Exit(1)
	}
	return nil
}

// consentVerify checks the consent_events hash chain of the database (default
// $OCA_VAR/oca.db). It prints the row count and the head hash; keep the head
// outside the server (for example in the backup log) to detect rows removed
// from the end. Exit status 1 when any break is found.
func consentVerify(args []string) error {
	fs := flag.NewFlagSet("consent-verify", flag.ExitOnError)
	db := fs.String("db", "", "database file (default $OCA_VAR/oca.db)")
	fs.Parse(args)
	path := *db
	if path == "" {
		varDir := os.Getenv("OCA_VAR")
		if varDir == "" {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			varDir = filepath.Join(root, "app", "var")
		}
		path = filepath.Join(varDir, "oca.db")
	}
	// #nosec G703 -- the path comes from the operator's own flag or environment, on the operator's machine.
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("database not found: %w", err)
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	defer st.Close()
	rep, err := st.VerifyConsentChain(context.Background())
	if err != nil {
		return err
	}
	for _, b := range rep.Breaks {
		fmt.Println("BREAK", b)
	}
	fmt.Printf("%d consent events, head %s, %d break(s).\n", rep.Rows, rep.Head, len(rep.Breaks))
	if len(rep.Breaks) > 0 {
		os.Exit(1)
	}
	return nil
}

// freshness snapshots every registry source page, compares it with the last
// run, adds the `check -links` problems and writes
// <dir>/reports/YYYY-MM-DD.md. It never edits content: a person (or the weekly
// review task) reads the report and decides.
func freshness(args []string) error {
	fs := flag.NewFlagSet("freshness", flag.ExitOnError)
	dirFlag := fs.String("dir", "", "freshness folder (default <project>/data/freshness)")
	fs.Parse(args)
	root, err := projectRoot()
	if err != nil {
		return err
	}
	dir := *dirFlag
	if dir == "" {
		dir = filepath.Join(root, "data", "freshness")
	}
	lib, err := content.Load(root)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	client := &http.Client{Timeout: 20 * time.Second}
	rep, err := lib.Freshness(ctx, client, filepath.Join(dir, "snapshots"), time.Now().UTC())
	if err != nil {
		return err
	}
	linkCtx, stopLinks := context.WithTimeout(context.Background(), linkTimeout)
	defer stopLinks()
	links := lib.CheckLinks(linkCtx, client)
	if err := os.MkdirAll(filepath.Join(dir, "reports"), 0o750); err != nil {
		return err
	}
	out := filepath.Join(dir, "reports", rep.Date.Format("2006-01-02")+".md")
	if err := os.WriteFile(out, []byte(rep.Markdown(links)), 0o600); err != nil {
		return err
	}
	high := 0
	for _, f := range rep.Findings {
		if f.Level == "high" {
			high++
		}
	}
	fmt.Printf("%d pages, %d first snapshots, %d findings (%d high), %d link problems. Report: %s\n", rep.Pages, rep.Baseline, len(rep.Findings), high, len(links), out)
	return nil
}

func runLint(args []string) error {
	root, err := projectRoot()
	if err != nil {
		return err
	}
	l, err := lint.New(root)
	if err != nil {
		return err
	}
	found, files, err := l.Run(args)
	if err != nil {
		return err
	}
	for _, f := range found {
		fmt.Println(f)
	}
	if len(found) > 0 {
		fmt.Printf("\n%d problem(s) found.\n", len(found))
		os.Exit(1)
	}
	fmt.Printf("Style lint clean (%d files).\n", files)
	return nil
}
