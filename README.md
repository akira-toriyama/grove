# grove

grove manages git worktrees and the branches checked out in them.

## Status

grove has no commands yet: it answers `--help` and `--version` and nothing
else.

## Build from source

Requires Go 1.26 or later.

```sh
go build ./cmd/grove   # writes ./grove
./grove --help
```

`go run ./cmd/grove --help` does the same without keeping a binary.

## License

MIT — see [LICENSE](LICENSE).
