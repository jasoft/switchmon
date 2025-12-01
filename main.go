package main

import (
    "fmt"
    "os/exec"
    "image/color"

    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/canvas"
    "fyne.io/fyne/v2/container"
    "fyne.io/fyne/v2/dialog"
    "fyne.io/fyne/v2/layout"
    "fyne.io/fyne/v2/theme"
    "fyne.io/fyne/v2/widget"
    "switchmon/assets"
)

func makeMonitor(name string, display string, onSelect func(string)) fyne.CanvasObject {
    rect := canvas.NewRectangle(color.NRGBA{R: 45, G: 45, B: 45, A: 255})
    rect.StrokeColor = color.Black
    rect.StrokeWidth = 5
    rect.CornerRadius = 8

    title := widget.NewLabelWithStyle(name, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

    iconVideo := theme.NewPrimaryThemedResource(theme.MediaVideoIcon())
    iconDesktop := theme.NewPrimaryThemedResource(theme.DesktopIcon())
    iconComputer := theme.NewPrimaryThemedResource(theme.ComputerIcon())

    btnHDMI1 := widget.NewButtonWithIcon("HDMI1", iconVideo, func() {
        if onSelect != nil {
            onSelect("HDMI1")
        }
    })
    btnHDMI2 := widget.NewButtonWithIcon("HDMI2", iconVideo, func() {
        if onSelect != nil {
            onSelect("HDMI2")
        }
    })
    btnDP := widget.NewButtonWithIcon("DP", iconDesktop, func() {
        if onSelect != nil {
            onSelect("DP")
        }
    })
    btnTypeC := widget.NewButtonWithIcon("TYPE-C", iconComputer, func() {
        if onSelect != nil {
            onSelect("TYPE-C")
        }
    })
    btnSize := fyne.NewSize(140, 40)
    lblSize := fyne.NewSize(160, 40)
    leftCol := container.NewVBox(
        container.New(layout.NewGridWrapLayout(btnSize), btnHDMI1),
        container.New(layout.NewGridWrapLayout(btnSize), btnHDMI2),
        container.New(layout.NewGridWrapLayout(btnSize), btnDP),
        container.New(layout.NewGridWrapLayout(btnSize), btnTypeC),
    )
    rightCol := container.NewVBox(
        container.New(layout.NewGridWrapLayout(lblSize), func() fyne.CanvasObject { t := canvas.NewText(remarkFor(display, "HDMI1"), color.White); t.TextSize = theme.TextSize(); return t }()),
        container.New(layout.NewGridWrapLayout(lblSize), func() fyne.CanvasObject { t := canvas.NewText(remarkFor(display, "HDMI2"), color.White); t.TextSize = theme.TextSize(); return t }()),
        container.New(layout.NewGridWrapLayout(lblSize), func() fyne.CanvasObject { t := canvas.NewText(remarkFor(display, "DP"), color.White); t.TextSize = theme.TextSize(); return t }()),
        container.New(layout.NewGridWrapLayout(lblSize), func() fyne.CanvasObject { t := canvas.NewText(remarkFor(display, "TYPE-C"), color.White); t.TextSize = theme.TextSize(); return t }()),
    )
    spacer := container.New(layout.NewGridWrapLayout(fyne.NewSize(10, 1)), canvas.NewRectangle(color.Transparent))
    row := container.NewHBox(leftCol, spacer, rightCol)
    center := container.NewStack(container.NewMax(rect), container.NewCenter(row))
    content := container.NewBorder(title, nil, nil, nil, center)
    card := container.New(layout.NewGridWrapLayout(fyne.NewSize(460, 300)), container.NewPadded(content))
    return card
}

func main() {
    a := app.New()
    w := a.NewWindow("SwitchMon")
    a.SetIcon(assets.ResourceIcon())

    left := makeMonitor("左显示器", "left", func(src string) {
        switchInput(w, "left", src)
    })
    right := makeMonitor("右显示器", "right", func(src string) {
        switchInput(w, "right", src)
    })

    ui := container.NewGridWithColumns(2, left, right)
    w.SetContent(ui)
    w.Resize(ui.MinSize())
    w.CenterOnScreen()
    w.ShowAndRun()
}
func remarkFor(display, source string) string {
    if display == "left" {
        if source == "HDMI1" {
            return "Mac"
        }
        if source == "DP" {
            return "Windows [壮壮]"
        }
        return "[空]"
    }
    if display == "right" {
        if source == "DP" {
            return "Windows"
        }
        if source == "TYPE-C" || source == "typec" {
            return "Mac"
        }
        return "[空]"
    }
    return ""
}
func switchInput(w fyne.Window, display, source string) {
    var args []string
    if display == "left" {
        args = []string{"set", "-feature=ddc", "-nameLike=envy", "-vcp=inputSelect"}
        m := map[string]int{
            "DP":    15,
            "HDMI1": 17,
            "HDMI2": 18,
        }
        if v, ok := m[source]; ok {
            args = append(args, fmt.Sprintf("-value=%d", v))
        } else {
            args = append(args, "-value=0")
        }
    } else if display == "right" {
        args = []string{"set", "-feature=ddc", "-nameLike=u32", "-vcp=inputSelect"}
        m := map[string]int{
            "DP":      15,
            "HDMI1":   17,
            "HDMI2":   18,
            "TYPE-C":  25,
            "typec":   25,
        }
        if v, ok := m[source]; ok {
            args = append(args, fmt.Sprintf("-value=%d", v))
        } else {
            args = append(args, "-value=0")
        }
    } else {
        args = []string{"set", "-feature=ddc", "-vcp=inputSelect", source}
    }

    cmd := exec.Command("/Applications/BetterDisplay.app/Contents/MacOS/BetterDisplay", args...)

    _,err := cmd.CombinedOutput()
    if err != nil {
        dialog.ShowError(err, w)
        return
    }
}
