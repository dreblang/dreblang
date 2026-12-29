# Dreblang

[![CI](https://github.com/dreblang/dreblang/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/dreblang/dreblang/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fdreblang%2Fdreblang%2Fbadges%2Fcoverage.json)](https://github.com/dreblang/dreblang/actions/workflows/ci.yml)

Compiler written in Golang to learn about the concepts. This is based on the book called **'Writing a Compiler in Go'** by **Thorsten Ball**. Starting from what the book offers, additional data types and features have been added.

> This is an experimental language, use at your own risk. Language features and syntax are subject to change.

## How to use?

### REPL

```
$ go install github.com/dreblang/dreblang/cmd/drebli@latest
$ drebli
```

### Compile and execute

```
$ go install github.com/dreblang/dreblang/cmd/dreblc@latest
$ dreblc <file>.dreb
```

See [examples](examples) for code reference. No other documentation is available as of now.

From a checkout, `./run.sh examples/fact.dreb` runs a file and `go test ./...` runs the tests.
`./coverage.sh` runs the tests as CI does: a pull request can only be merged if they pass
and statement coverage is above 90%.

## Repository layout

- `lexer`, `token`, `parser`, `ast`: front end
- `compiler`, `code`, `vm`, `object`: bytecode compiler and virtual machine
- `cmd/drebli`, `cmd/dreblc`: the REPL and the file runner
- `lib`: libraries loaded with `load`, such as `http` and `math`
- `examples`: sample programs
- `editors/vscode`: VS Code syntax highlighting

This repository merges the former `core`, `corelib`, `build` and `dreblang-syntax` repositories, with their history. Old `core` releases are tagged `legacy/core-v0.0.x`.

## Feature overview

### Data types

- **Basic types**: int, float, bool, string, null
- **Advanced types**: array, hash
- **Callables**: closure, member and built-in functions

### Control flow

- `if` (`else`), `loop`, `scope`, `fn`
- Supports recursion

Basic arithmetic and comparison operators.
