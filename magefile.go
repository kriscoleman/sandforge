//go:build mage

// Mage build file for Sandforge — replaces the Makefile (the user wants no make).
//
//	go install github.com/magefile/mage@latest   # one-time, if you don't have mage
//	mage build                                    # compile the sandforge binary
//	mage e2e                                      # stand it up + run the whole closed loop
//	mage -l                                       # list all targets
//
// End users do NOT need mage or this repo: "mage install" (or a release binary) drops a
// self-contained sandforge on PATH with all deploy assets embedded (see internal/assets).
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Default target when you run bare `mage`.
var Default = Build

const (
	bin     = "bin/sandforge"
	pkg     = "./cmd/sandforge"
	ciImage = "sandforge/ci:ubuntu-22.04"
	ciCtx   = "deploy/ci-image"
)

// Build compiles the sandforge CLI to bin/sandforge.
func Build() error {
	fmt.Println("• build", bin)
	return sh.RunV(goBin(), "build", "-o", bin, pkg)
}

// Vet runs go vet across the module.
func Vet() error { return sh.RunV(goBin(), "vet", "./...") }

// Test runs the Go unit tests.
func Test() error { return sh.RunV(goBin(), "test", "./...") }

// CIImage builds the warm CI job image (Go+Node, arch-matched, /var/run fix for Docker 29+).
func CiImage() error {
	fmt.Println("• docker build", ciImage)
	return sh.RunV("docker", "build", "-t", ciImage, ciCtx)
}

// E2E is the headline: build everything and run the full closed loop, validating every AC.
func E2e() error {
	mg.SerialDeps(Build, CiImage)
	return sh.RunV(bin, "e2e")
}

// E2EFast runs the closed loop without the Playwright UI criteria (SC-6/SC-7) — quicker.
func E2eFast() error {
	mg.SerialDeps(Build, CiImage)
	return sh.RunV(bin, "e2e", "--no-playwright")
}

// Init brings up the control plane only.
func Init() error { mg.Deps(Build); return sh.RunV(bin, "init") }

// Status prints the instance summary.
func Status() error { mg.Deps(Build); return sh.RunV(bin, "status") }

// Down tears down the control plane.
func Down() error { mg.Deps(Build); return sh.RunV(bin, "down") }

// Reset wipes instance state + credentials.
func Reset() error { mg.Deps(Build); return sh.RunV(bin, "reset") }

// Install builds and installs a self-contained sandforge binary onto your PATH (GOBIN or
// GOPATH/bin). With assets embedded, the installed binary needs neither this repo nor mage.
func Install() error {
	fmt.Println("• go install", pkg, "(standalone, assets embedded)")
	return sh.RunV(goBin(), "install", pkg)
}

// Clean removes build artifacts.
func Clean() error {
	fmt.Println("• clean")
	return os.RemoveAll("bin")
}

// goBin resolves the go binary (respects GOROOT installs on PATH).
func goBin() string {
	if p, err := exec.LookPath("go"); err == nil {
		return p
	}
	return filepath.Join(runtime.GOROOT(), "bin", "go")
}
