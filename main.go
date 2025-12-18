package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("")

	hello := widget.NewLabel("Hello Fyne!")
	myWindow.SetContent(container.NewVBox(
		hello,
		widget.NewButton("Hi!", func() {
			hello.SetText("Welcome :)")
		}),
	))

	compressionTab := container.NewTabItem("封裝", widget.NewLabel("封裝資料夾路徑:"))
	verifyTab := container.NewTabItem("驗證", widget.NewLabel("驗證資料夾路徑:"))
	infoTab := container.NewTabItem("資訊", widget.NewLabel("Info!"))

	allTab := container.NewAppTabs(
		compressionTab,
		verifyTab,
		infoTab,
	)

	allTab.SetTabLocation(container.TabLocationTop)

	myWindow.SetContent(allTab)
	myWindow.Resize(fyne.NewSize(700, 400))
	myWindow.ShowAndRun()
}
