package main

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/miladbonakdar/GeneWild/internal/envfile"
)

const (
	defaultBackendHost = "127.0.0.1"
	defaultBackendPort = "8080"
	defaultWebHost     = "127.0.0.1"
	defaultWebPort     = "5173"
)

type managedProcess struct {
	name string
	dir  string
	args []string
	cmd  *exec.Cmd
	done chan error
}

func main() {
	serverOnly := flag.Bool("server-only", false, "run only the backend hot-reload loop")
	flag.Parse()

	loadDevEnv()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := &managedProcess{
		name: "server",
		args: []string{"go", "run", "./cmd/genewild"},
	}

	if *serverOnly {
		runServerLoop(ctx, server, nil)
		return
	}

	web := &managedProcess{
		name: "web",
		dir:  "web",
		args: []string{"bun", "run", "dev"},
	}

	if err := web.start(ctx); err != nil {
		log.Fatalf("start web: %v", err)
	}
	defer web.stop()

	runServerLoop(ctx, server, web)
}

func loadDevEnv() {
	for _, path := range []string{".env", filepath.Join("web", ".env")} {
		if err := envfile.Load(path); err != nil {
			log.Printf("load %s: %v", path, err)
		}
	}

	setDefaultEnv("GENEWILD_HOST", defaultBackendHost)
	setDefaultEnv("GENEWILD_PORT", envOr("PORT", defaultBackendPort))
	setDefaultEnv("GENEWILD_ENV", "development")
	setDefaultEnv("GENEWILD_DEV_STATS", "true")
	setDefaultEnv("GENEWILD_WEB_HOST", defaultWebHost)
	setDefaultEnv("GENEWILD_WEB_PORT", defaultWebPort)
	setDefaultEnv("GENEWILD_BACKEND_URL", "http://"+envOr("GENEWILD_HOST", defaultBackendHost)+":"+envOr("GENEWILD_PORT", defaultBackendPort))
	setDefaultEnv("VITE_WS_URL", "ws://"+envOr("GENEWILD_HOST", defaultBackendHost)+":"+envOr("GENEWILD_PORT", defaultBackendPort)+"/ws")
}

func runServerLoop(ctx context.Context, server *managedProcess, web *managedProcess) {
	watchPaths := []string{"cmd/genewild", "internal", "go.mod", "go.sum"}
	lastFingerprint, err := fingerprint(watchPaths)
	if err != nil {
		log.Fatalf("fingerprint backend files: %v", err)
	}

	if err := server.start(ctx); err != nil {
		log.Printf("start server: %v", err)
	}
	defer server.stop()

	ticker := time.NewTicker(700 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case err := <-server.doneOrNever():
			server.clear()
			log.Printf("[server] stopped: %v", err)
		case err := <-doneOrNever(web):
			if web != nil {
				web.clear()
			}
			log.Printf("[web] stopped: %v", err)
			return
		case <-ticker.C:
			nextFingerprint, err := fingerprint(watchPaths)
			if err != nil {
				log.Printf("fingerprint backend files: %v", err)
				continue
			}
			if nextFingerprint == lastFingerprint {
				continue
			}

			lastFingerprint = nextFingerprint
			log.Printf("[server] backend files changed, restarting")
			if err := server.start(ctx); err != nil {
				log.Printf("restart server: %v", err)
			}
		}
	}
}

func (p *managedProcess) start(ctx context.Context) error {
	p.stop()

	if len(p.args) == 0 {
		return fmt.Errorf("missing command")
	}

	cmd := exec.CommandContext(ctx, p.args[0], p.args[1:]...)
	cmd.Dir = p.dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	p.cmd = cmd
	p.done = make(chan error, 1)

	go prefixOutput(p.name, stdout)
	go prefixOutput(p.name, stderr)
	go func() {
		p.done <- cmd.Wait()
	}()

	return nil
}

func (p *managedProcess) stop() {
	if p.cmd == nil || p.cmd.Process == nil {
		return
	}

	pid := p.cmd.Process.Pid
	_ = syscall.Kill(-pid, syscall.SIGTERM)

	select {
	case <-p.done:
	case <-time.After(2 * time.Second):
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		<-p.done
	}

	p.clear()
}

func (p *managedProcess) clear() {
	p.cmd = nil
	p.done = nil
}

func (p *managedProcess) doneOrNever() <-chan error {
	if p.done == nil {
		return nil
	}
	return p.done
}

func doneOrNever(process *managedProcess) <-chan error {
	if process == nil {
		return nil
	}
	return process.doneOrNever()
}

func prefixOutput(name string, reader io.Reader) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		log.Printf("[%s] %s", name, scanner.Text())
	}
}

func fingerprint(paths []string) (string, error) {
	hash := sha1.New()

	for _, path := range paths {
		if err := addPathFingerprint(hash, path); err != nil {
			return "", err
		}
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func addPathFingerprint(writer io.Writer, path string) error {
	return filepath.WalkDir(path, func(currentPath string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if shouldSkipDir(currentPath) {
				return filepath.SkipDir
			}
			return nil
		}

		if !shouldWatchFile(currentPath) {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		_, _ = fmt.Fprintf(writer, "%s:%d:%d\n", currentPath, info.Size(), info.ModTime().UnixNano())
		return nil
	})
}

func shouldSkipDir(path string) bool {
	base := filepath.Base(path)
	return base == ".git" || base == "bin" || base == "dist" || base == "node_modules"
}

func shouldWatchFile(path string) bool {
	return strings.HasSuffix(path, ".go") || path == "go.mod" || path == "go.sum"
}

func setDefaultEnv(key string, value string) {
	if _, exists := os.LookupEnv(key); !exists {
		_ = os.Setenv(key, value)
	}
}

func envOr(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
