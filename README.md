# g

`g` is a Go command for running migration commands in this project.

## Install

Install the executable into your Go binary directory:

```sh
go install github.com/rahamatj/g/cmd/g@latest
```

`go get` only adds a module dependency; it does not install executables. Use
`go install` to install `g`.

To build `g` at the root of this repository instead:

```sh
go build -o g ./cmd/g
```

```sh
go run ./cmd/g m i
```

## Usage

```sh
g m i
g m up
g m down
g m c <migration-name>
```
