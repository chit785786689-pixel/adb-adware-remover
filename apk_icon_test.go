package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func makeValidPNGBytes(t *testing.T, size int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{R: uint8((x * 7) % 255), G: uint8((y * 5) % 255), B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode failed: %v", err)
	}
	return buf.Bytes()
}

func TestExtractAPKMetaHeuristicPNG(t *testing.T) {
	pngSmall := makeValidPNGBytes(t, 24)
	pngLarge := makeValidPNGBytes(t, 72)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)

	writeFile := func(name string, data []byte) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}

	// Include a 9-patch (must be skipped), a low-res mdpi icon, and a high-res xxhdpi launcher icon
	writeFile("res/drawable-xxhdpi/bg.9.png", pngLarge)
	writeFile("res/mipmap-mdpi-v4/ic_launcher.png", pngSmall)
	writeFile("res/mipmap-xxhdpi-v4/ic_launcher.png", pngLarge)
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}

	tmpAPK := filepath.Join(t.TempDir(), "test.apk")
	if err := os.WriteFile(tmpAPK, zipBuf.Bytes(), 0o644); err != nil {
		t.Fatalf("write tmp apk: %v", err)
	}

	meta, err := ExtractAPKMetaFromFile(tmpAPK)
	if err != nil {
		t.Fatalf("ExtractAPKMetaFromFile failed: %v", err)
	}
	if meta.ContentType != "image/png" {
		t.Errorf("expected image/png, got %q", meta.ContentType)
	}
	if !bytes.Equal(meta.IconData, pngLarge) {
		t.Errorf("expected xxhdpi icon (%d bytes), got %d bytes", len(pngLarge), len(meta.IconData))
	}
}
