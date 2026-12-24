// Command check runs every check of this repository, from its root, as root on a throwaway Fedora instance with the
// newest stable Go on PATH. Its argument is a checkout of confined. The checks run as nobody on copies of the checkouts.
package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

func unprivilegedChecks(work string) error {
	repository := filepath.Join(work, "repository")
	return inParallel([]check{
		{"static_checks", func(log io.Writer) error {
			if err := gofmt(log, repository); err != nil {
				return err
			}
			for _, architecture := range architectures {
				if err := run(log, repository, []string{"GOARCH=" + architecture}, "go", "vet", "./..."); err != nil {
					return err
				}
			}
			outside, err := capturedOutput(log, repository, nil, "go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{$.ImportPath}}{{end}}{{end}}", ".")
			if err != nil {
				return err
			}
			if outside != "" {
				return errors.New("These packages come from outside the standard library: " + outside)
			}
			return run(log, repository, nil, "go", "run", "golang.org/x/vuln/cmd/govulncheck@latest", "./...")
		}},
		{"go test ./...", func(log io.Writer) error { return run(log, repository, nil, "go", "test", "./...") }},
		{"cross_builds", func(log io.Writer) error {
			for _, architecture := range architectures {
				err := run(log, repository, []string{"GOARCH=" + architecture}, "go", "build", "-o", work+"/phc-clock-sync-linux-"+architecture, ".")
				if err != nil {
					return err
				}
			}
			return nil
		}},
		// confined's analyzer fails on an access that it cannot derive from the source.
		{"accesses", func(log io.Writer) error {
			if err := run(log, repository, nil, "go", "build", "-C", work+"/confined/generator", "-o", work+"/bin/", "./go-accesses"); err != nil {
				return err
			}
			for _, architecture := range architectures {
				if err := run(log, repository, []string{"GOARCH=" + architecture}, work+"/bin/go-accesses", "."); err != nil {
					return err
				}
			}
			return nil
		}},
	})
}

func main() {
	exitOnFailure(func() error {
		switch {
		case len(os.Args) == 3 && os.Args[1] == "-unprivileged":
			return unprivilegedChecks(os.Args[2])
		case len(os.Args) == 2:
			if err := dnfInstall("git", "diffutils", "findutils", "util-linux"); err != nil {
				return err
			}
			work, err := workDirectory(map[string]string{"repository": ".", "confined": os.Args[1]})
			if work != "" {
				defer os.RemoveAll(work)
			}
			if err != nil {
				return err
			}
			return runUnprivileged(work, "-unprivileged", work)
		}
		return errors.New("usage: go run ./check <checkout of confined>")
	})
}
