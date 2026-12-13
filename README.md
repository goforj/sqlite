# SQLite for Go

This driver lets the Go compiler build SQLite in parallel. Applications use ordinary Go builds with CGO disabled. The module includes generated source, so consumers need only Go 1.26 or later.

## Open a database

From this checkout, run the [database/sql example](example_test.go) with `go test -run '^Example$' -v .`. It opens an in-memory database and checks the query result.

Import `goforj.dev/sqlite` and pass `sqlite.DriverName` to `sql.Open`. The driver registers as `goforj-sqlite` so a dependency can still register the stock `sqlite` driver. Close existing connections before switching engines on a file.

For GORM, import `goforj.dev/sqlite/gorm`. Its package name is `sqlite`, so the call remains `gorm.Open(sqlite.Open(dsn), config)`. The dialect name remains `sqlite`. See the [migration and constraint tests](gorm/integration_test.go).

## Platform support

The generated engine targets Linux, macOS and Windows on amd64 and arm64. Other targets use the upstream Go engine where the upstream driver and engine support them. The fallback keeps `modernc.org/sqlite` in the module graph. On the six optimized targets, importing the driver does not compile the upstream engine.

This package targets database/sql and GORM consumers. The generated engine owns its SQLite state. Extensions and virtual filesystems registered through a separate copy of `modernc.org/sqlite/lib` do not register with this engine. Applications that need that integration should keep their current driver.

## Evaluate a release

This checkout has no published release. Run `make verify` for correctness and `make performance` for build and runtime comparisons. See [Maintaining the driver](MAINTAINING.md) for the upstream pins, regeneration steps, performance measurements and release decision.
