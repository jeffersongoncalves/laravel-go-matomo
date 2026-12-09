![Laravel Go Matomo](banners/laravel-go-matomo.png)

# Laravel Go Matomo

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-matomo?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-matomo/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-matomo/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-matomo/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-matomo?style=flat-square)](LICENSE.md)

[Matomo tracking code](https://matomo.org) for [Laravel for Go](https://laravel.com/go), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-matomo](https://github.com/jeffersongoncalves/laravel-matomo). The settings live in the same `settings` rows (group `matomo`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-matomo
```

Add the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import matomo "github.com/jeffersongoncalves/laravel-go-matomo"

s := matomo.Settings{}.Defaults()
s.HostAnalytics = "analytics.example.com"
s.SiteID = "3"
err := settings.Save(ctx, s)

// in your layout's <head>; "" without a host
html, err := matomo.Render(r)
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `matomo.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `domains` | `""` | Comma-separated `setDomains` list. Empty = not set. |
| `site_id` | `"1"` | Matomo site ID. |
| `file` | `"matomo.php"` | Tracker endpoint, relative to the host. |
| `script` | `"matomo.js"` | Tracker script, relative to the host. |
| `host_analytics` | `""` | Matomo host without scheme (`analytics.example.com`). Empty renders nothing. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
