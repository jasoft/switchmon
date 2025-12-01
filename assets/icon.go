package assets

import (
    _ "embed"
    "fyne.io/fyne/v2"
)

//go:embed icon.svg
var iconSVG []byte

func ResourceIcon() fyne.Resource {
    return fyne.NewStaticResource("icon.svg", iconSVG)
}

