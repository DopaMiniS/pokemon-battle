package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func notice(s string) {
	title, _ := syscall.UTF16PtrFromString("포켓몬스터 모험의 시작")
	msg, _ := syscall.UTF16PtrFromString(s)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
}
func launch(dir, url string) error {
	for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
		for _, root := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			base := os.Getenv(root)
			if !filepath.IsAbs(base) {
				continue
			}
			path := filepath.Join(base, rel)
			if _, e := os.Stat(path); e != nil {
				continue
			}
			cmd := exec.Command(path, "--user-data-dir="+filepath.Join(dir, "Profile"), "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--disable-features=msEdgeStartupBoost", "--window-size=1200,900", "--app="+url)
			if e := cmd.Start(); e != nil {
				continue
			}
			return cmd.Wait()
		}
	}
	return fmt.Errorf("Microsoft Edge 또는 Google Chrome을 설치한 뒤 다시 실행해 주세요.")
}
