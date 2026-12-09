![Laravel Go Clarity](banners/laravel-go-clarity.png)

# Laravel Go Clarity

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-clarity?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-clarity/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-clarity/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-clarity/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-clarity?style=flat-square)](LICENSE.md)

[Microsoft Clarity](https://clarity.microsoft.com) tracking script for [Laravel for Go](https://laravel.com/go), with the project ID stored in the database: change it without a deploy.

Go port of [jeffersongoncalves/laravel-clarity](https://github.com/jeffersongoncalves/laravel-clarity). The settings live in the same `settings` rows (group `clarity`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-clarity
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
import clarity "github.com/jeffersongoncalves/laravel-go-clarity"

err := settings.Save(ctx, clarity.Settings{ProjectID: new("abc123")})

// in your layout's <head>; "" without a valid project ID
html, err := clarity.Render(r)
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `clarity.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `project_id` | `nil` | Clarity project ID (Settings > Setup). Letters and digits only; anything else renders nothing. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
