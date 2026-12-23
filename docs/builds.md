# Builds

The image build of [bootc-sealed-VM](https://github.com/varuniyer/bootc-sealed-VM) runs [`check.sh`](../check.sh) and publishes the image only when it passes.

The [README's quickstart](../README.md) holds the command that builds the binary.

`check.sh` holds the commands of each check. It takes a checkout of [confined](https://github.com/varuniyer/confined), whose analyzer fails the check when it cannot derive one of the program's accesses from the source.
