package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func createDir(dirPath string) error {
	return os.MkdirAll(dirPath, 0755)
}

func listFilesInDir(dirPath string, d fs.DirEntry, err error) error {
	// 1. 先處理錯誤：如果進不去某個資料夾，可以選擇跳過或報錯
	if err != nil {
		return err
	}

	// 2. 排除資料夾，遇到資料夾回傳空值
	if d.IsDir() {
		return nil
	}

	// 3. 只針對.txt和.log檔案
	ext := filepath.Ext(dirPath)
	if ext == ".txt" || ext == ".log" {
		fmt.Printf("找到符合條件的檔案: %s\n", dirPath)
	}
	return nil
}

func compressionFileToZip(dir, name string) (*os.File, error) {
	localTime, _ := time.LoadLocation("Asia/Taipei")
	nowTime := time.Now().In(localTime)
	timeStamp := nowTime.Format("200601021504")
	filename := fmt.Sprintf("%s-%s-encode.zip", timeStamp, name)
	fullPath := filepath.Join(dir, filename)
	fmt.Printf("filename: %s", fullPath)

	encodeZipName, err := os.Create(fullPath)
	if err != nil {
		return nil, err
	}

	return encodeZipName, nil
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

	compressBtn := widget.NewButton("封裝檔案", func() {
		filepath.WalkDir(encodeDir, listFilesInDir)
		// archiveFile, err := compressionFileToZip(encodeDir, "test")
		// if err != nil {
		// 	dialog.ShowError(err, myWindow)
		// 	return
		// }
		// defer archiveFile.Close()
		// archiveWriter := zip.NewWriter(archive)
	})

	compressionTab := container.NewTabItem(
		"封裝",
		container.NewVBox(widget.NewLabel("封裝資料夾路徑: "+encodeDir), compressBtn),
	)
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
