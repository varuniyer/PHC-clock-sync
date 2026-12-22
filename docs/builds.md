# Builds and Releases

The workflow in `.github/workflows/ci.yml` runs on each push to `main`, each pull request, and each `v*` tag, with the newest stable Go release from go.dev. The workflow file lists its checks.

On a tag, it also publishes `phc-clock-sync-linux-arm64` and `phc-clock-sync-linux-amd64` with their build provenance attested, beside a copy of `go.mod` that names the Go release as its `toolchain`.
