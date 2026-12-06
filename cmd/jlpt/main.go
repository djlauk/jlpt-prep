// Command jlpt runs the JLPT Trainer as a local web server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/djlauk/jlpt-prep/internal/config"
	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/datadir"
	"github.com/djlauk/jlpt-prep/internal/editor"
	"github.com/djlauk/jlpt-prep/internal/events"
	"github.com/djlauk/jlpt-prep/internal/server"
	"github.com/djlauk/jlpt-prep/internal/settings"
	"github.com/djlauk/jlpt-prep/internal/webui"
)

// version is set at build time: -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) > 1 && os.Args[1] == "newid" {
		return runNewID(os.Args[2:], os.Stdout, os.Stderr)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	exeDir, err := executableDir()
	if err != nil {
		log.Error("cannot determine binary location", "err", err)
		return 1
	}
	workDir, err := os.Getwd()
	if err != nil {
		log.Error("cannot determine working directory", "err", err)
		return 1
	}

	cfg, err := config.Resolve(config.Inputs{
		Args:      os.Args[1:],
		LookupEnv: os.LookupEnv,
		ExeDir:    exeDir,
		WorkDir:   workDir,
		Output:    os.Stderr,
	})
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		log.Error("invalid configuration", "err", err)
		return 2
	}

	log.Info("JLPT Trainer", "version", version)
	if cfg.ConfigFileFound {
		log.Info("config file loaded", "path", cfg.ConfigFile)
	} else {
		log.Info("no config file", "looked_for", cfg.ConfigFile)
	}
	log.Info("config", "data_dir", cfg.DataDir, "source", cfg.DataDirSource)
	log.Info("config", "port", cfg.Port, "source", cfg.PortSource)

	if err := datadir.Ensure(cfg.DataDir); err != nil {
		log.Error("data directory", "err", err)
		return 1
	}

	ln, err := server.Listen(cfg.Port)
	if err != nil {
		log.Error("listen", "err", err)
		return 1
	}

	mediaDir := filepath.Join(cfg.DataDir, datadir.Media)
	store := content.NewStore(filepath.Join(cfg.DataDir, datadir.Sets), mediaDir)
	lib := store.Library()
	log.Info("sets loaded", "sets", len(lib.Sets), "problems", len(lib.Problems))
	examStore := content.NewExamStore(filepath.Join(cfg.DataDir, datadir.Exams))
	exams := examStore.Exams()
	log.Info("exams loaded", "exams", len(exams.Exams), "problems", len(exams.Problems))
	wordStore := content.NewWordStore(filepath.Join(cfg.DataDir, datadir.Verbs), filepath.Join(cfg.DataDir, datadir.Adjectives))
	words := wordStore.Words()
	log.Info("verbs loaded", "lists", len(words.Verbs.Lists), "problems", len(words.Verbs.Problems))
	log.Info("adjectives loaded", "lists", len(words.Adjectives.Lists), "problems", len(words.Adjectives.Problems))
	for _, p := range lib.Problems {
		log.Warn("set problem", "problem", p.String())
	}

	settingsStore := settings.NewStore(filepath.Join(cfg.DataDir, settings.FileName))
	for _, p := range settingsStore.Load().Problems {
		log.Warn("settings problem (defaults apply)", "problem", p.String())
	}

	srv := server.New(server.Options{
		Info:       server.Info{Version: version, DataDir: cfg.DataDir, Mode: server.ModeServer},
		Static:     webui.FS(),
		Content:    store,
		Exams:      examStore,
		Words:      wordStore,
		MediaDir:   mediaDir,
		Events:     events.NewLog(filepath.Join(cfg.DataDir, datadir.Progress, events.FileName)),
		BackupsDir: filepath.Join(cfg.DataDir, datadir.Backups),
		Settings:   settingsStore,
		Editor: editor.New(editor.Options{
			SetsDir:    filepath.Join(cfg.DataDir, datadir.Sets),
			MediaDir:   mediaDir,
			BackupsDir: filepath.Join(cfg.DataDir, datadir.Backups),
			Store:      store,
		}),
		Logger: log,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info(fmt.Sprintf("ready: open http://%s/ in your browser (Ctrl+C to stop)", ln.Addr()))
	if err := srv.Serve(ctx, ln); err != nil {
		log.Error("server", "err", err)
		return 1
	}
	log.Info("stopped")
	return 0
}

func executableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe), nil
}
