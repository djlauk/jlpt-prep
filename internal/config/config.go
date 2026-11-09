// Package config resolves the startup configuration (data directory, port).
//
// Priority, highest first: CLI flag > environment variable > config file next
// to the binary > default. Every value records where it came from.
package config

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Source names where a configuration value came from.
type Source string

const (
	SourceCLI     Source = "cli"
	SourceEnv     Source = "env"
	SourceFile    Source = "config file"
	SourceDefault Source = "default"
)

const (
	// FileName is the startup config file, looked up next to the binary.
	FileName = "config.yaml"

	EnvDataDir = "JLPT_DATA_DIR"
	EnvPort    = "JLPT_PORT"

	DefaultDataDir = "data"
	DefaultPort    = 4747
)

// Config is the resolved startup configuration.
type Config struct {
	DataDir       string // absolute, cleaned
	DataDirSource Source
	Port          int
	PortSource    Source
	// ConfigFile is the path where the config file was looked up.
	ConfigFile string
	// ConfigFileFound reports whether that file existed.
	ConfigFileFound bool
}

// Inputs are the external inputs to Resolve. Passing them explicitly keeps
// Resolve free of global state and easy to test.
type Inputs struct {
	Args      []string                    // CLI arguments without the program name
	LookupEnv func(string) (string, bool) // usually os.LookupEnv
	ExeDir    string                      // directory of the binary
	WorkDir   string                      // current working directory
	Output    io.Writer                   // flag usage/errors; nil discards
}

// fileConfig mirrors config.yaml. Pointers distinguish "unset" from zero.
type fileConfig struct {
	DataDir *string `yaml:"data_dir"`
	Port    *int    `yaml:"port"`
}

// Resolve determines the configuration from in. It returns flag.ErrHelp if
// help was requested.
//
// Relative paths from CLI and env resolve against WorkDir; relative paths from
// the config file and the default resolve against ExeDir.
func Resolve(in Inputs) (Config, error) {
	cfg := Config{ConfigFile: filepath.Join(in.ExeDir, FileName)}

	// Defaults.
	cfg.DataDir = filepath.Join(in.ExeDir, DefaultDataDir)
	cfg.DataDirSource = SourceDefault
	cfg.Port = DefaultPort
	cfg.PortSource = SourceDefault

	// Config file.
	fc, found, err := readFile(cfg.ConfigFile)
	if err != nil {
		return Config{}, err
	}
	cfg.ConfigFileFound = found
	if fc.DataDir != nil {
		if *fc.DataDir == "" {
			return Config{}, fmt.Errorf("config file %s: data_dir must not be empty", cfg.ConfigFile)
		}
		cfg.DataDir = absFrom(in.ExeDir, *fc.DataDir)
		cfg.DataDirSource = SourceFile
	}
	if fc.Port != nil {
		if err := checkPort(*fc.Port); err != nil {
			return Config{}, fmt.Errorf("config file %s: port: %w", cfg.ConfigFile, err)
		}
		cfg.Port = *fc.Port
		cfg.PortSource = SourceFile
	}

	// Environment. Empty values count as unset.
	lookup := in.LookupEnv
	if lookup == nil {
		lookup = func(string) (string, bool) { return "", false }
	}
	if v, ok := lookup(EnvDataDir); ok && v != "" {
		cfg.DataDir = absFrom(in.WorkDir, v)
		cfg.DataDirSource = SourceEnv
	}
	if v, ok := lookup(EnvPort); ok && v != "" {
		p, err := parsePort(v)
		if err != nil {
			return Config{}, fmt.Errorf("%s=%q: %w", EnvPort, v, err)
		}
		cfg.Port = p
		cfg.PortSource = SourceEnv
	}

	// CLI.
	out := in.Output
	if out == nil {
		out = io.Discard
	}
	fs := flag.NewFlagSet("jlpt", flag.ContinueOnError)
	fs.SetOutput(out)
	dataFlag := fs.String("data", "", "data directory (env "+EnvDataDir+")")
	portFlag := fs.String("port", "", fmt.Sprintf("port on 127.0.0.1 (env %s, default %d)", EnvPort, DefaultPort))
	if err := fs.Parse(in.Args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	var flagErr error
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "data":
			if *dataFlag == "" {
				flagErr = errors.New("--data must not be empty")
				return
			}
			cfg.DataDir = absFrom(in.WorkDir, *dataFlag)
			cfg.DataDirSource = SourceCLI
		case "port":
			p, err := parsePort(*portFlag)
			if err != nil {
				flagErr = fmt.Errorf("--port %q: %w", *portFlag, err)
				return
			}
			cfg.Port = p
			cfg.PortSource = SourceCLI
		}
	})
	if flagErr != nil {
		return Config{}, flagErr
	}

	return cfg, nil
}

func readFile(path string) (fileConfig, bool, error) {
	var fc fileConfig
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return fc, false, nil
	}
	if err != nil {
		return fc, false, fmt.Errorf("config file: %w", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&fc); err != nil && !errors.Is(err, io.EOF) {
		return fc, true, fmt.Errorf("config file %s: %w", path, err)
	}
	return fc, true, nil
}

func absFrom(base, p string) string {
	if !filepath.IsAbs(p) {
		p = filepath.Join(base, p)
	}
	return filepath.Clean(p)
}

func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("not a number")
	}
	return p, checkPort(p)
}

func checkPort(p int) error {
	if p < 1 || p > 65535 {
		return fmt.Errorf("%d is out of range 1-65535", p)
	}
	return nil
}
