// Package config holds Sandforge's embedded defaults and the optional sandforge.yaml overrides.
// Principle (goal.md): one command, zero required tinkering — every value has a sensible default;
// config is optional and most users never touch it.
package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the full, resolved Sandforge configuration. Defaults() fills every field; an optional
// sandforge.yaml and SANDFORGE_* env vars override.
type Config struct {
	Project   string `yaml:"project"`   // compose project name / instance id
	HTTPPort  int    `yaml:"http_port"` // fixed loopback port for the forge (design §9)
	Network   string `yaml:"network"`   // docker network name (job containers attach here)

	Admin struct {
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Email    string `yaml:"email"`
		Org      string `yaml:"org"` // owner namespace for imported repos
	} `yaml:"admin"`

	Images struct {
		Forgejo  string `yaml:"forgejo"`
		Runner   string `yaml:"runner"`
		Postgres string `yaml:"postgres"`
		LB       string `yaml:"lb"`
		CI       string `yaml:"ci"` // job image act_runner launches for ubuntu-latest
	} `yaml:"images"`

	History string `yaml:"history"` // squash|rebase|merge (design §7)

	Ephemeral bool `yaml:"ephemeral"` // anonymous volumes, nuked on down (design §10)

	// Derived / runtime (not usually in yaml):
	DockerGID    string `yaml:"docker_gid"`     // gid of /var/run/docker.sock (detected)
	RunnerVer    string `yaml:"-"`
	StateDir     string `yaml:"-"` // ~/.sandforge/<project>
	RepoRoot     string `yaml:"-"` // sandforge source root (for embedded deploy assets)
}

// CILabel is the act_runner label mapping ubuntu-latest -> our CI image.
func (c *Config) CILabel() string {
	return "ubuntu-latest:docker://" + c.Images.CI
}

// CloneURL is the stable loopback clone URL (design §9).
func (c *Config) CloneURL() string {
	return fmt.Sprintf("http://127.0.0.1:%d", c.HTTPPort)
}

// Defaults returns the embedded opinionated defaults (design §13).
func Defaults() *Config {
	c := &Config{
		Project:  "sandforge",
		HTTPPort: 3000,
		Network:  "sandforge-net",
		History:  "squash",
	}
	c.Admin.User = "sandforge"
	c.Admin.Password = "sandforge-dev"
	c.Admin.Email = "admin@sandforge.local"
	c.Admin.Org = "sandforge"
	c.Images.Forgejo = "codeberg.org/forgejo/forgejo:11"
	c.Images.Runner = "code.forgejo.org/forgejo/runner:11.0.0"
	c.Images.Postgres = "postgres:16-alpine"
	c.Images.LB = "caddy:2-alpine"
	c.Images.CI = "sandforge/ci:ubuntu-22.04"
	c.RunnerVer = "11.0.0"
	return c
}

// Load resolves config: defaults <- sandforge.yaml (if present in cwd or repoRoot) <- env.
func Load(repoRoot string) (*Config, error) {
	c := Defaults()
	c.RepoRoot = repoRoot
	for _, p := range []string{"sandforge.yaml", filepath.Join(repoRoot, "sandforge.yaml")} {
		if b, err := os.ReadFile(p); err == nil {
			if err := yaml.Unmarshal(b, c); err != nil {
				return nil, fmt.Errorf("parse %s: %w", p, err)
			}
			break
		}
	}
	// env overrides (the "CAN be changed" knobs)
	if v := os.Getenv("SANDFORGE_PROJECT"); v != "" {
		c.Project = v
	}
	if v := os.Getenv("SANDFORGE_HTTP_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &c.HTTPPort)
	}
	if v := os.Getenv("SANDFORGE_CI_IMAGE"); v != "" {
		c.Images.CI = v
	}
	if v := os.Getenv("SANDFORGE_NETWORK"); v != "" {
		c.Network = v
	}
	if os.Getenv("SANDFORGE_EPHEMERAL") == "1" {
		c.Ephemeral = true
	}
	// network defaults off project name if customized
	if c.Network == "sandforge-net" && c.Project != "sandforge" {
		c.Network = c.Project + "-net"
	}
	c.DockerGID = detectDockerGID()
	home, _ := os.UserHomeDir()
	c.StateDir = filepath.Join(home, ".sandforge", c.Project)
	return c, nil
}

// detectDockerGID returns the group id owning /var/run/docker.sock (host-specific; design §5.1).
func detectDockerGID() string {
	out, err := exec.Command("stat", "-c", "%g", "/var/run/docker.sock").Output()
	if err != nil {
		return "1001"
	}
	return strings.TrimSpace(string(out))
}

// ComposeEnv returns the environment passed to `docker compose` so the embedded compose file
// interpolates correctly.
func (c *Config) ComposeEnv() []string {
	env := os.Environ()
	add := func(k, v string) { env = append(env, k+"="+v) }
	add("SANDFORGE_PROJECT", c.Project)
	add("SANDFORGE_NETWORK", c.Network)
	add("SANDFORGE_HTTP_PORT", fmt.Sprintf("%d", c.HTTPPort))
	add("SANDFORGE_DOCKER_GID", c.DockerGID)
	add("SANDFORGE_RUNNER_DIR", filepath.Join(c.StateDir, "runner"))
	add("SANDFORGE_RUNNER_VERSION", c.RunnerVer)
	add("SANDFORGE_FORGEJO_IMAGE", c.Images.Forgejo)
	add("SANDFORGE_POSTGRES_IMAGE", c.Images.Postgres)
	add("SANDFORGE_LB_IMAGE", c.Images.LB)
	return env
}
