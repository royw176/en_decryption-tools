package main

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func createDir(dirPath string) error {
	return os.MkdirAll(dirPath, 0755)
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("")

	//判斷路徑是否存在
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	encodeDir := filepath.Join(exeDir, "sha256-encode")
	if err := createDir(encodeDir); err != nil {
		dialog.ShowError(err, myWindow)
		return
	}
	decodeDir := filepath.Join(exeDir, "sha256-decode")
	if err := createDir(decodeDir); err != nil {
		dialog.ShowError(err, myWindow)
		return
	}

	compressionTab := container.NewTabItem("封裝", widget.NewLabel("封裝資料夾路徑: "+encodeDir))
	verifyTab := container.NewTabItem("驗證", widget.NewLabel("驗證資料夾路徑: "+decodeDir))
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
