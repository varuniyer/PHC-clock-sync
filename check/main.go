// Command check runs every check of this repository, from its root, as root on a throwaway Fedora instance with the
// newest stable Go on PATH. The checks run as nobody on a copy of the repository.
package main

import (
	"io"
	"os"
	"path/filepath"

	gocichecks "Go-CI-checks"
)

func unprivilegedChecks(work string) error {
	repository := filepath.Join(work, "repository")
	return gocichecks.InParallel([]gocichecks.Check{
		{Name: "static_checks", Body: func(log io.Writer) error {
			if err := gocichecks.Gofmt(log, repository); err != nil {
				return err
			}
			for _, architecture := range gocichecks.Architectures {
				if err := gocichecks.Run(log, repository, []string{"GOARCH=" + architecture}, "go", "vet", "./..."); err != nil {
					return err
				}
			}
			if err := gocichecks.OutsideImports(log, repository, nil, nil, "."); err != nil {
				return err
			}
			return gocichecks.Run(log, repository, nil, "go", "run", "golang.org/x/vuln/cmd/govulncheck@latest", "./...")
		}},
		{Name: "go test ./...", Body: func(log io.Writer) error { return gocichecks.Run(log, repository, nil, "go", "test", "./...") }},
		{Name: "cross_builds", Body: func(log io.Writer) error {
			for _, architecture := range gocichecks.Architectures {
				err := gocichecks.Run(log, repository, []string{"GOARCH=" + architecture}, "go", "build", "-o", work+"/phc-clock-sync-linux-"+architecture, ".")
				if err != nil {
					return err
				}
			}
			return nil
		}},
	})
}

func main() {
	gocichecks.ExitOnFailure(func() error {
		switch {
		case len(os.Args) == 3 && os.Args[1] == "-unprivileged":
			return unprivilegedChecks(os.Args[2])
		}
		work, err := gocichecks.WorkDirectory(map[string]string{"repository": "."})
		if work != "" {
			defer os.RemoveAll(work)
		}
		if err != nil {
			return err
		}
		return gocichecks.RunUnprivileged(work, "-unprivileged", work)
	})
}
