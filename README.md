# go-jsonfmt

JSON formatter in Go.

## Install

```bash
go install github.com/bossmanfm/go-jsonfmt@latest
```

## Usage

```bash
# Pretty print
go-jsonfmt data.json

# Minify
go-jsonfmt -m data.json

# Custom indent
go-jsonfmt -i "    " data.json

# From stdin
cat data.json | go-jsonfmt
```

## License

MIT
