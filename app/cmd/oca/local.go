package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/mail"
	"opencertacademy.com/oca/internal/store"
	"opencertacademy.com/oca/internal/web"
)

// defaultLocalPort is fixed so the address can be bookmarked; when it is
// taken by something else, any free port is used instead.
const defaultLocalPort = 8642

// runLocal is the offline desktop app: the whole site on 127.0.0.1, local
// profiles instead of accounts, data in the user's own config folder, and no
// network calls (no email, no breached-password lookups, no telemetry).
func runLocal(args []string) error {
	fs := flag.NewFlagSet("local", flag.ExitOnError)
	port := fs.Int("port", defaultLocalPort, "port on 127.0.0.1 (0 picks any free port)")
	dataFlag := fs.String("data", "", "folder for profiles and progress (default: OpenCertAcademy in the user config folder)")
	noBrowser := fs.Bool("no-browser", false, "do not open the web browser")
	fs.Parse(args)

	root, err := projectRoot()
	if err != nil {
		return fmt.Errorf("course content not found next to the program: %w", err)
	}
	dataDir := *dataFlag
	if dataDir == "" {
		cfgDir, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("no user config folder (use -data <folder>): %w", err)
		}
		dataDir = filepath.Join(cfgDir, "OpenCertAcademy")
	}
	if dataDir, err = filepath.Abs(dataDir); err != nil {
		return err
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil && *port != 0 {
		// Started twice? Then the first copy already serves this port.
		base := fmt.Sprintf("http://127.0.0.1:%d", *port)
		if alreadyRunning(base) {
			fmt.Printf("OpenCert Academy is already running at %s/\n", base)
			if !*noBrowser {
				openBrowser(base + "/")
			}
			return nil
		}
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		return err
	}
	base := "http://" + ln.Addr().String()

	fmt.Println("OpenCert Academy: loading courses...")
	lib, err := content.Load(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return err
	}
	st, err := store.Open(filepath.Join(dataDir, "oca.db"))
	if err != nil {
		return err
	}
	defer st.Close()
	secret, err := loadSecret(dataDir)
	if err != nil {
		return err
	}

	// Only warnings and errors reach the console window; requests are not logged.
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	cfg := web.Config{
		BaseURL: base, Local: true, DataDir: dataDir,
		AllowDrafts: true, // every item is shown with its review status
		Allowlist:   map[string]bool{}, Admins: map[string]bool{},
		Secret: secret,
	}
	srv, err := web.New(cfg, lib, st, mail.Outbox{Dir: filepath.Join(dataDir, "outbox")}, auth.NoBreachCheck{}, log)
	if err != nil {
		return err
	}
	hs := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()

	fmt.Printf("\nOpenCert Academy is running at %s/\n", base)
	fmt.Printf("%d lessons, %d questions. Progress is saved in:\n  %s\n", len(lib.Lessons), len(lib.Questions), dataDir)
	fmt.Println("\nKeep this window open while you study. Close it, or press Ctrl+C, to stop.")
	if !*noBrowser {
		openBrowser(base + "/")
	}
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// alreadyRunning reports whether an OpenCert Academy server answers at base.
func alreadyRunning(base string) bool {
	c := &http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(base + "/healthz")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 16))
	return resp.StatusCode == http.StatusOK && strings.TrimSpace(string(b)) == "ok"
}

// openBrowser opens url in the default browser. Failure is not fatal: the
// console shows the address to open by hand.
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url) // #nosec G204 -- fixed program; url is our own http://127.0.0.1 address
	case "darwin":
		cmd = exec.Command("open", url) // #nosec G204 -- fixed program; url is our own http://127.0.0.1 address
	default:
		cmd = exec.Command("xdg-open", url) // #nosec G204 -- fixed program; url is our own http://127.0.0.1 address
	}
	if err := cmd.Start(); err != nil {
		fmt.Printf("Open %s in your web browser.\n", url)
		return
	}
	go cmd.Wait()
}
