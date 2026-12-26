# transgui-fyne

Go + Fyne rewrite of Transmission Remote GUI (see `../transgui`, Lazarus
version 5.18.0). Desktop (Windows/Linux/macOS) and Android from one
codebase.

Design and requirements: [SPEC.md](SPEC.md).

## Build

Requires Go 1.25+ and a C compiler (Fyne uses cgo).

```sh
go run .
go build -o transgui-fyne .
```

Android (needs Android SDK/NDK and `fyne` CLI):

```sh
fyne package -os android -app-id transgui-fyne -icon icon.png
```
