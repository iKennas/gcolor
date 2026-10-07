# gcolor

Chalk-like ANSI color helpers for Go terminals. Supports basic 16 colors, bold, underline, 256-color palette, and 24-bit truecolor foreground/background.

## Install

```bash
go get github.com/portfolio/gcolor
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/portfolio/gcolor"
)

func main() {
    fmt.Println(gcolor.Red("error"))
    fmt.Println(gcolor.Bold().String("important"))
    fmt.Println(gcolor.RGB(255, 128, 0).Sprintf("rgb %d", 42))
    fmt.Println(gcolor.Paint("combined", gcolor.Bold(), gcolor.Color256(82)))
}
```

## API

- Basic: `Red`, `Green`, `Yellow`, `Blue`, `Cyan`, `Magenta`, `Black`, `White`
- Styles: `Bold()`, `Underline()`, `Style.String`, `Style.Sprintf`
- Extended: `Color256`, `BgColor256`, `RGB`, `BgRGB`
- Utilities: `Paint`, `New`, `Strip`

## Tests

```bash
go test ./...
```

## License

MIT
