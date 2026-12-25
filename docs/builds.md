# Builds

The image build of [sealed-Go-Linux](https://github.com/varuniyer/sealed-Go-Linux) runs `go run ./check` (see [`check/`](../check/main.go)) and publishes the image only when it passes.

The [README's quickstart](../README.md) holds the command that builds the binary.

[`check/`](../check/main.go) holds the commands of each check, and its doc comment states how to run them. The checks take a checkout of [confined](https://github.com/varuniyer/confined). Its analyzer reads the program's source. The check fails when the analyzer cannot derive one of the program's accesses.
