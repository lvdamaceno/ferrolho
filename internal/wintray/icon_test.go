package wintray

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestIconPNG(t *testing.T) {
	locked, open := iconPNG(32, false), iconPNG(32, true)
	if bytes.Equal(locked, open) {
		t.Fatal("travado e aberto precisam ser diferentes")
	}
	img, err := png.Decode(bytes.NewReader(locked))
	if err != nil || img.Bounds().Dx() != 32 {
		t.Fatal(err)
	}
	if dir := os.Getenv("ICON_OUT"); dir != "" { // conferir o desenho a olho
		for n, size := range map[string]int{"big": 160, "small": 16} {
			_ = os.WriteFile(dir+"/locked-"+n+".png", iconPNG(size, false), 0o600)
			_ = os.WriteFile(dir+"/open-"+n+".png", iconPNG(size, true), 0o600)
		}
	}
}
