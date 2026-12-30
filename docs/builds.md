# Builds

The image build of [sealed-Go-Linux](https://github.com/varuniyer/sealed-Go-Linux) runs `go run ./check` (see [`check/`](../check/main.go)) and publishes the image only when it passes.

The [README's quickstart](../README.md) holds the command that builds the binary.

[`check/`](../check/main.go) holds the commands of each check, and its doc comment states how to run them. The check command imports my Go-CI-checks package, which go.mod replaces with the directory `../Go-CI-checks`, so a run of the check needs that repository's checkout beside this one.
