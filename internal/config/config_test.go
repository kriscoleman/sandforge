package config

import "testing"

func TestIsAllDigits(t *testing.T) {
	cases := map[string]bool{
		"0": true, "1001": true, "00": true,
		"": false, "12a": false, " 12": false, "-1": false, "1.0": false,
	}
	for in, want := range cases {
		if got := isAllDigits(in); got != want {
			t.Errorf("isAllDigits(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestDockerSocketOrDefault(t *testing.T) {
	c := &Config{}
	if got := c.DockerSocketOrDefault(); got != "/var/run/docker.sock" {
		t.Errorf("default socket = %q", got)
	}
	c.DockerSocket = "/run/user/1000/docker.sock"
	if got := c.DockerSocketOrDefault(); got != c.DockerSocket {
		t.Errorf("custom socket = %q", got)
	}
}

func TestDefaultsAndDerived(t *testing.T) {
	c := Defaults()
	if c.Project != "sandforge" || c.HTTPPort != 3000 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if got := c.CloneURL(); got != "http://127.0.0.1:3000" {
		t.Errorf("CloneURL = %q", got)
	}
	if got := c.CILabel(); got != "ubuntu-latest:docker://sandforge/ci:ubuntu-22.04" {
		t.Errorf("CILabel = %q", got)
	}
}

func TestComposeEnvIncludesSocketAndGID(t *testing.T) {
	c := Defaults()
	c.DockerGID = "0"
	c.DockerSocket = "/custom/docker.sock"
	c.StateDir = "/tmp/x"
	env := c.ComposeEnv()
	found := map[string]string{}
	for _, kv := range env {
		for i := 0; i < len(kv); i++ {
			if kv[i] == '=' {
				found[kv[:i]] = kv[i+1:]
				break
			}
		}
	}
	if found["SANDFORGE_DOCKER_GID"] != "0" {
		t.Errorf("SANDFORGE_DOCKER_GID = %q", found["SANDFORGE_DOCKER_GID"])
	}
	if found["SANDFORGE_DOCKER_SOCKET"] != "/custom/docker.sock" {
		t.Errorf("SANDFORGE_DOCKER_SOCKET = %q", found["SANDFORGE_DOCKER_SOCKET"])
	}
}
