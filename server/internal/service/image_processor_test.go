package service

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"

	"golang.org/x/image/webp"
)

func TestWatermarkCompositesWithoutErasingSourceAlpha(t *testing.T) {
	for _, alpha := range []uint8{255, 128} {
		t.Run(fmt.Sprint(alpha), func(t *testing.T) {
			source := image.NewNRGBA(image.Rect(0, 0, 96, 64))
			draw.Draw(source, source.Bounds(), image.NewUniform(color.NRGBA{R: 40, G: 100, B: 160, A: alpha}), image.Point{}, draw.Src)
			result := applyWatermark(source, &WatermarkConfig{Enabled: true, Text: "A", FontSize: 10, Opacity: 0.3, Position: "center"})
			changed := false
			for y := 0; y < 64; y++ {
				for x := 0; x < 96; x++ {
					_, _, _, before := source.At(x, y).RGBA()
					_, _, _, after := result.At(x, y).RGBA()
					if after < before {
						t.Fatalf("watermark erased source alpha at (%d,%d): %d -> %d", x, y, before, after)
					}
					if color.NRGBAModel.Convert(source.At(x, y)) != color.NRGBAModel.Convert(result.At(x, y)) {
						changed = true
					}
				}
			}
			if !changed {
				t.Fatal("watermark must still visibly change the source")
			}
		})
	}
}

func TestProcessImageWebPWatermarkOpacityPointThreeKeepsOpaqueImage(t *testing.T) {
	data, ext, w, h := ProcessImage(testPNG(t, false), ".png", &CompressConfig{Enabled: true, Format: "webp", Quality: 80}, &WatermarkConfig{Enabled: true, Text: "Gulu Blog", FontSize: 24, Opacity: 0.3, Position: "center"})
	decoded, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if ext != ".webp" || w != 64 || h != 32 {
		t.Fatalf("metadata=%s,%dx%d", ext, w, h)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			_, _, _, alpha := decoded.At(x, y).RGBA()
			if alpha != 0xffff {
				t.Fatalf("0.3 watermark punched a transparent hole in encoded WebP at (%d,%d): alpha=%d", x, y, alpha)
			}
		}
	}
}

func TestProcessImageWebPWatermarkTextFitsSmallImages(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		fontSize      int
	}{
		{"regular", 320, 160, 24},
		{"short banner", 160, 12, 24},
		{"large font on small image", 64, 32, 72},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := image.NewNRGBA(image.Rect(0, 0, tc.width, tc.height))
			draw.Draw(source, source.Bounds(), image.NewUniform(color.NRGBA{R: 80, G: 80, B: 80, A: 255}), image.Point{}, draw.Src)
			var pngData bytes.Buffer
			if err := png.Encode(&pngData, source); err != nil {
				t.Fatal(err)
			}
			data, _, _, _ := ProcessImage(pngData.Bytes(), ".png", &CompressConfig{Enabled: true, Format: "webp", Quality: 80}, &WatermarkConfig{Enabled: true, Text: "Gulu Blog", FontSize: tc.fontSize, Opacity: 0.3, Position: "bottom-right"})
			decoded, err := webp.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < tc.height; y++ {
				for x := 0; x < tc.width; x++ {
					r, g, b, _ := decoded.At(x, y).RGBA()
					if r > 100*257 && g > 100*257 && b > 100*257 {
						return // Visible white lettering, rather than only a dark strip.
					}
				}
			}
			t.Fatal("Gulu Blog lettering was clipped away; only the background strip remains")
		})
	}
}

func testPNG(t *testing.T, transparent bool) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			a := uint8(255)
			if transparent && x < 32 {
				a = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 3), G: uint8(y * 7), B: 90, A: a})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessImageWebPMatchesExtensionAndKeepsAlpha(t *testing.T) {
	source := testPNG(t, true)
	data, ext, w, h := ProcessImage(source, ".png", &CompressConfig{Enabled: true, Format: "webp", Quality: 80, MaxWidth: 32}, nil)
	if ext != ".webp" {
		t.Fatalf("extension=%s", ext)
	}
	decoded, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("claimed WebP is not valid WebP: %v", err)
	}
	if w != 32 || h != 16 || decoded.Bounds().Dx() != w || decoded.Bounds().Dy() != h {
		t.Errorf("dimensions metadata=%dx%d, image=%v", w, h, decoded.Bounds())
	}
	_, _, _, alpha := decoded.At(1, 1).RGBA()
	if alpha != 0 {
		t.Errorf("transparent PNG alpha lost: %d", alpha)
	}
}

func TestProcessImageOriginalKeepsPNGAndJPEG(t *testing.T) {
	for _, format := range []string{"", "original", "png", "jpeg"} {
		source := testPNG(t, false)
		output := format
		if format == "original" || format == "" {
			output = "png"
		}
		t.Run(format, func(t *testing.T) {
			data, ext, w, h := ProcessImage(source, ".png", &CompressConfig{Enabled: true, Format: format, Quality: 75}, nil)
			if output == "png" {
				if _, err := png.Decode(bytes.NewReader(data)); err != nil {
					t.Errorf("PNG option returned another format: %v", err)
				}
				if ext != ".png" {
					t.Errorf("extension=%s", ext)
				}
			} else {
				if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
					t.Error(err)
				}
				if ext != ".jpg" {
					t.Errorf("extension=%s", ext)
				}
			}
			if w != 64 || h != 32 {
				t.Errorf("dimensions=%dx%d", w, h)
			}
		})
	}
}

func TestProcessImageWebPWatermarkAndReadback(t *testing.T) {
	source := testPNG(t, false)
	data, ext, w, h := ProcessImage(source, ".png", &CompressConfig{Enabled: true, Format: "webp", Quality: 70}, &WatermarkConfig{Enabled: true, Text: "A", FontSize: 10, Opacity: 1, Position: "center"})
	decoded, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if ext != ".webp" || w != 64 || h != 32 {
		t.Errorf("metadata=%s,%dx%d", ext, w, h)
	}
	// The center of the white watermark is visibly different from the source pixel.
	changed := false
	for y := 8; y < 24; y++ {
		for x := 20; x < 44; x++ {
			r, g, b, _ := decoded.At(x, y).RGBA()
			if r > 50000 && g > 50000 && b > 50000 {
				changed = true
			}
		}
	}
	if !changed {
		t.Error("watermark did not change the encoded image")
	}
	kept, keptExt, _, _ := ProcessImage(data, ".webp", &CompressConfig{Enabled: true, Format: "original", Quality: 70}, nil)
	if _, err := webp.Decode(bytes.NewReader(kept)); err != nil {
		t.Errorf("existing WebP not preserved: %v", err)
	}
	if keptExt != ".webp" {
		t.Errorf("readback extension=%s", keptExt)
	}
}

func TestWebPUsesConfiguredQualityAndAcceptsJPEG(t *testing.T) {
	source, err := png.Decode(bytes.NewReader(testPNG(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	low, err := encodeImage(source, "webp", &CompressConfig{Quality: 10})
	if err != nil {
		t.Fatal(err)
	}
	high, err := encodeImage(source, "webp", &CompressConfig{Quality: 95})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(low, high) {
		t.Error("WebP quality setting was ignored")
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, source, nil); err != nil {
		t.Fatal(err)
	}
	data, ext, w, h := ProcessImage(jpg.Bytes(), ".jpg", &CompressConfig{Enabled: true, Format: "webp", Quality: 80, MaxWidth: 16}, nil)
	result, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if ext != ".webp" || w != 16 || h != 8 || result.Bounds().Dx() != 16 || result.Bounds().Dy() != 8 {
		t.Errorf("JPEG conversion mismatch: %s,%dx%d,%v", ext, w, h, result.Bounds())
	}
}
