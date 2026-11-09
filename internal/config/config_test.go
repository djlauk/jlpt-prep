package config

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type env map[string]string

func (e env) lookup(k string) (string, bool) {
	v, ok := e[k]
	return v, ok
}

type fixture struct {
	exeDir  string
	workDir string
}

func newFixture(t *testing.T, configYAML *string) fixture {
	t.Helper()
	root := t.TempDir()
	f := fixture{exeDir: filepath.Join(root, "bin"), workDir: filepath.Join(root, "work")}
	for _, d := range []string{f.exeDir, f.workDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if configYAML != nil {
		if err := os.WriteFile(filepath.Join(f.exeDir, FileName), []byte(*configYAML), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f fixture) resolve(args []string, e env) (Config, error) {
	return Resolve(Inputs{Args: args, LookupEnv: e.lookup, ExeDir: f.exeDir, WorkDir: f.workDir})
}

func ptr(s string) *string { return &s }

// TestPriority covers every combination of CLI, env, and file for both values.
func TestPriority(t *testing.T) {
	for mask := 0; mask < 8; mask++ {
		useCLI, useEnv, useFile := mask&1 != 0, mask&2 != 0, mask&4 != 0
		name := strings.Join([]string{
			map[bool]string{true: "cli", false: "-"}[useCLI],
			map[bool]string{true: "env", false: "-"}[useEnv],
			map[bool]string{true: "file", false: "-"}[useFile],
		}, "/")
		t.Run(name, func(t *testing.T) {
			var yml *string
			if useFile {
				yml = ptr("data_dir: from-file\nport: 3003\n")
			}
			f := newFixture(t, yml)
			e := env{}
			if useEnv {
				e[EnvDataDir] = "from-env"
				e[EnvPort] = "2002"
			}
			var args []string
			if useCLI {
				args = []string{"--data", "from-cli", "--port", "1001"}
			}

			cfg, err := f.resolve(args, e)
			if err != nil {
				t.Fatal(err)
			}

			wantDir, wantDirSrc := filepath.Join(f.exeDir, DefaultDataDir), SourceDefault
			wantPort, wantPortSrc := DefaultPort, SourceDefault
			switch {
			case useCLI:
				wantDir, wantDirSrc = filepath.Join(f.workDir, "from-cli"), SourceCLI
				wantPort, wantPortSrc = 1001, SourceCLI
			case useEnv:
				wantDir, wantDirSrc = filepath.Join(f.workDir, "from-env"), SourceEnv
				wantPort, wantPortSrc = 2002, SourceEnv
			case useFile:
				wantDir, wantDirSrc = filepath.Join(f.exeDir, "from-file"), SourceFile
				wantPort, wantPortSrc = 3003, SourceFile
			}
			if cfg.DataDir != wantDir || cfg.DataDirSource != wantDirSrc {
				t.Errorf("data dir = %q (%s), want %q (%s)", cfg.DataDir, cfg.DataDirSource, wantDir, wantDirSrc)
			}
			if cfg.Port != wantPort || cfg.PortSource != wantPortSrc {
				t.Errorf("port = %d (%s), want %d (%s)", cfg.Port, cfg.PortSource, wantPort, wantPortSrc)
			}
			if cfg.ConfigFileFound != useFile {
				t.Errorf("ConfigFileFound = %v, want %v", cfg.ConfigFileFound, useFile)
			}
		})
	}
}

// Values are resolved independently: each one takes its own highest source.
func TestMixedSources(t *testing.T) {
	f := newFixture(t, ptr("port: 3003\n"))
	cfg, err := f.resolve([]string{"--data", "x"}, env{EnvPort: "2002"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataDirSource != SourceCLI || cfg.PortSource != SourceEnv || cfg.Port != 2002 {
		t.Errorf("got %+v", cfg)
	}
}

func TestAbsolutePathsKept(t *testing.T) {
	f := newFixture(t, nil)
	abs := filepath.Join(t.TempDir(), "abs")
	cfg, err := f.resolve([]string{"--data", abs}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataDir != abs {
		t.Errorf("DataDir = %q, want %q", cfg.DataDir, abs)
	}
}

func TestEmptyEnvIgnored(t *testing.T) {
	f := newFixture(t, nil)
	cfg, err := f.resolve(nil, env{EnvDataDir: "", EnvPort: ""})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataDirSource != SourceDefault || cfg.PortSource != SourceDefault {
		t.Errorf("got %+v", cfg)
	}
}

func TestSingleDashFlags(t *testing.T) {
	f := newFixture(t, nil)
	cfg, err := f.resolve([]string{"-port=1234"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 1234 {
		t.Errorf("Port = %d", cfg.Port)
	}
}

func TestEmptyConfigFile(t *testing.T) {
	f := newFixture(t, ptr(""))
	cfg, err := f.resolve(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ConfigFileFound || cfg.PortSource != SourceDefault {
		t.Errorf("got %+v", cfg)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name    string
		yml     *string
		args    []string
		env     env
		wantSub string
	}{
		{name: "unknown key", yml: ptr("data_dir: x\nprot: 1\n"), wantSub: "prot"},
		{name: "broken yaml reports line", yml: ptr("port: 1\ndata_dir: [\n"), wantSub: "line"},
		{name: "file port wrong type", yml: ptr("port: abc\n"), wantSub: "config file"},
		{name: "file port out of range", yml: ptr("port: 70000\n"), wantSub: "out of range"},
		{name: "file empty data_dir", yml: ptr("data_dir: \"\"\n"), wantSub: "data_dir"},
		{name: "env port not a number", env: env{EnvPort: "abc"}, wantSub: EnvPort},
		{name: "env port zero", env: env{EnvPort: "0"}, wantSub: "out of range"},
		{name: "cli port not a number", args: []string{"--port", "x"}, wantSub: "--port"},
		{name: "cli port out of range", args: []string{"--port", "65536"}, wantSub: "out of range"},
		{name: "cli empty data", args: []string{"--data", ""}, wantSub: "--data"},
		{name: "unknown flag", args: []string{"--nope"}, wantSub: "nope"},
		{name: "stray argument", args: []string{"extra"}, wantSub: "extra"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, tt.yml)
			_, err := f.resolve(tt.args, tt.env)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Errorf("error %q does not contain %q", err, tt.wantSub)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	f := newFixture(t, nil)
	_, err := f.resolve([]string{"--help"}, nil)
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("err = %v, want flag.ErrHelp", err)
	}
}
