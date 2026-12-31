package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/mail"
	"opencertacademy.com/oca/internal/store"
	"opencertacademy.com/oca/internal/web"
)

// runStatic builds the browser edition: every public page as a plain file,
// plus the question files, course indexes, service worker and manifest that
// static.js uses to keep progress in the learner's browser.
//
//	oca static -out dist/site -base /opencert-academy
func runStatic(args []string) error {
	fs := flag.NewFlagSet("static", flag.ContinueOnError)
	out := fs.String("out", filepath.Join("dist", "site"), "folder to write the site into (emptied first)")
	base := fs.String("base", "", `path the site is served under, e.g. "/opencert-academy" for a GitHub project page; "" for the root of a domain`)
	repo := fs.String("repo", "https://github.com/mjmpt/opencert-academy", "public source repository (problem reports open its issue tracker)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	b := strings.TrimSuffix(*base, "/")
	if err := validateStaticURLs(b, *repo); err != nil {
		return err
	}
	root, err := projectRoot()
	if err != nil {
		return err
	}
	start := time.Now()
	lib, err := content.Load(root)
	if err != nil {
		return err
	}
	if problems := append(lib.Check(), lib.CheckCoverage()...); len(problems) > 0 {
		return fmt.Errorf("content check failed (%d problems): %s", len(problems), problems[0])
	}
	if problems := lib.CheckRelease(); len(problems) > 0 {
		return fmt.Errorf("release check failed (%d problems): %s", len(problems), problems[0])
	}
	// The pages are rendered through the normal handlers, which need a
	// database; a throwaway one in a temporary folder is enough.
	tmp, err := os.MkdirTemp("", "oca-static-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	st, err := store.Open(filepath.Join(tmp, "oca.db"))
	if err != nil {
		return err
	}
	defer st.Close()
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	cfg := web.Config{
		Static: true, Base: b, Repo: strings.TrimSuffix(*repo, "/"),
		AllowDrafts: true, // every item is shown with its review status
		Allowlist:   map[string]bool{}, Admins: map[string]bool{},
		Secret: secret,
	}
	srv, err := web.New(cfg, lib, st, mail.Outbox{Dir: filepath.Join(tmp, "outbox")}, auth.NoBreachCheck{}, log)
	if err != nil {
		return err
	}
	// The folder is emptied first, so refuse one that holds anything other
	// than an earlier build (a typo such as "-out ." must not wipe a project).
	if ents, err := os.ReadDir(*out); err == nil && len(ents) > 0 {
		if _, err := os.Stat(filepath.Join(*out, "manifest.webmanifest")); err != nil {
			return fmt.Errorf("%s is not empty and is not an earlier build of the site; pick another -out folder", *out)
		}
	}
	if err := os.RemoveAll(*out); err != nil {
		return err
	}
	res, err := srv.Export(*out, b, func(msg string, kv ...any) { log.Warn(msg, kv...) })
	if err != nil {
		return err
	}
	fmt.Printf("static site: %d pages, %d files, %.1f MB in %s (%s)\n", res.Pages, res.Files, float64(res.Bytes)/1e6, *out, time.Since(start).Round(time.Second))
	fmt.Println(pagesSpace(res.Bytes))
	const pagesWarnBytes = 800_000_000
	const pagesFailBytes = 900_000_000
	if res.Bytes > pagesFailBytes {
		return fmt.Errorf("static site size %.1f MB exceeds the 900 MB safety ceiling (GitHub Pages limit is 1 GB)", float64(res.Bytes)/1e6)
	}
	if res.Bytes > pagesWarnBytes {
		fmt.Fprintf(os.Stderr, "WARNING: static site size %.1f MB exceeds the 800 MB warning threshold\n", float64(res.Bytes)/1e6)
	}
	if len(res.Missing) > 0 {
		for i, m := range res.Missing {
			if i == 20 {
				fmt.Printf("  ... and %d more\n", len(res.Missing)-20)
				break
			}
			fmt.Println("  missing:", m)
		}
		return fmt.Errorf("%d internal links lead nowhere", len(res.Missing))
	}
	return nil
}

// Show growth on each local and CI build. GitHub counts the published site,
// so measure the files before compression. Use decimal units throughout.
// https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits
func pagesSpace(size int64) string {
	const limit = 1_000_000_000
	if size > limit {
		return fmt.Sprintf("GitHub Pages estimate: %.1f MB over the 1 GB site limit", float64(size-limit)/1e6)
	}
	return fmt.Sprintf("GitHub Pages estimate: %.1f MB left of 1 GB", float64(limit-size)/1e6)
}

// base is inserted into HTML, CSS and the worker script. Require one clean
// local path. repo is also a line in security.txt, so reject credentials,
// control characters and URL suffixes before building any public artifacts.
func validateStaticURLs(base, repo string) error {
	if base != "" && (!strings.HasPrefix(base, "/") || path.Clean(base) != base || strings.ContainsAny(base, "\"'<> ?#\\%&") || strings.ContainsFunc(base, func(r rune) bool { return r < 32 || r == 127 })) {
		return errors.New(`-base must be empty or a path like "/opencert-academy"`)
	}
	if repo != "" {
		u, err := url.Parse(repo)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(repo, " ?#\\") {
			return errors.New("-repo must be an https URL without credentials, query or fragment")
		}
	}
	return nil
}
