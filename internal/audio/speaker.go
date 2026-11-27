package audio

import (
	"os/exec"
	"runtime"
)

// Speak pronounces a word asynchronously using the OS built-in TTS when available.
func Speak(word string) {
	if word == "" {
		return
	}
	go func() {
		switch runtime.GOOS {
		case "darwin":
			_ = exec.Command("say", word).Run()
		case "linux":
			if path, err := exec.LookPath("espeak"); err == nil {
				_ = exec.Command(path, word).Run()
			}
		}
	}()
}
