package service

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"

	webpencoder "github.com/gen2brain/webp"
	"github.com/rs/zerolog/log"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

// CompressConfig holds settings for image compression.
type CompressConfig struct {
	Enabled   bool
	Quality   int
	MaxWidth  int
	MaxHeight int
	Format    string // "jpeg", "png", "webp", or "original"/"" to keep original
}

// WatermarkConfig holds settings for watermark overlay.
type WatermarkConfig struct {
	Enabled  bool
	Text     string
	Position string // "bottom-right", "bottom-left", "top-right", "top-left", "center"
	Opacity  float64
	FontSize int
}

// ProcessImage processes image data through compression and watermark pipeline.
// Returns (processedData, newExt, width, height).
// On failure, logs a warning and returns the original data.
func ProcessImage(data []byte, ext string, compress *CompressConfig, watermark *WatermarkConfig) ([]byte, string, int, int) {
	img, format, err := decodeImage(data, ext)
	if err != nil {
		log.Warn().Err(err).Msg("image_processor: failed to decode image, returning original")
		return data, ext, 0, 0
	}

	origBounds := img.Bounds()
	width := origBounds.Dx()
	height := origBounds.Dy()

	// Apply compression if configured.
	if compress != nil && compress.Enabled {
		img = compressImage(img, compress)
		b := img.Bounds()
		width = b.Dx()
		height = b.Dy()
	}

	// Apply watermark if configured.
	if watermark != nil && watermark.Enabled {
		img = applyWatermark(img, watermark)
		b := img.Bounds()
		width = b.Dx()
		height = b.Dy()
	}

	// Determine output format and extension.
	outputFormat := format
	if compress != nil && compress.Enabled {
		requested := strings.ToLower(strings.TrimSpace(compress.Format))
		if requested != "" && requested != "original" {
			outputFormat = requested
		}
	}

	result, err := encodeImage(img, outputFormat, compress)
	if err != nil {
		log.Warn().Err(err).Msg("image_processor: failed to encode image, returning original")
		return data, ext, origBounds.Dx(), origBounds.Dy()
	}

	newExt := formatToExt(outputFormat)
	return result, newExt, width, height
}

// decodeImage decodes image bytes, handling webp specially.
func decodeImage(data []byte, ext string) (image.Image, string, error) {
	r := bytes.NewReader(data)

	// Use the existing dedicated decoder for explicit WebP uploads.
	if strings.EqualFold(ext, ".webp") {
		img, err := webp.Decode(r)
		if err != nil {
			return nil, "webp", err
		}
		return img, "webp", nil
	}

	img, format, err := image.Decode(r)
	if err != nil {
		return nil, "", err
	}
	return img, format, nil
}

// compressImage resizes the image if it exceeds the configured maximum dimensions,
// preserving aspect ratio using CatmullRom interpolation.
func compressImage(img image.Image, cfg *CompressConfig) image.Image {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	maxW := cfg.MaxWidth
	maxH := cfg.MaxHeight
	if maxW <= 0 && maxH <= 0 {
		return img
	}

	scale := 1.0
	if maxW > 0 && w > maxW {
		s := float64(maxW) / float64(w)
		if s < scale {
			scale = s
		}
	}
	if maxH > 0 && h > maxH {
		s := float64(maxH) / float64(h)
		if s < scale {
			scale = s
		}
	}

	if scale >= 1.0 {
		return img
	}

	newW := int(float64(w) * scale)
	newH := int(float64(h) * scale)
	if newW < 1 {
		newW = 1
	}
	if newH < 1 {
		newH = 1
	}

	rect := image.Rect(0, 0, newW, newH)
	dst := image.NewRGBA(rect)
	xdraw.CatmullRom.Scale(dst, rect, img, bounds, xdraw.Over, nil)
	return dst
}

// fontPatterns maps ASCII characters to a 3x5 pixel grid (3 columns, 5 rows).
// Each uint8 represents a 3-bit row where bit 2 = left, bit 1 = center, bit 0 = right.
var fontPatterns = map[rune][]uint8{
	'A': {0b010, 0b101, 0b111, 0b101, 0b101},
	'B': {0b110, 0b101, 0b110, 0b101, 0b110},
	'C': {0b111, 0b100, 0b100, 0b100, 0b111},
	'D': {0b110, 0b101, 0b101, 0b101, 0b110},
	'E': {0b111, 0b100, 0b110, 0b100, 0b111},
	'F': {0b111, 0b100, 0b110, 0b100, 0b100},
	'G': {0b111, 0b100, 0b101, 0b101, 0b111},
	'H': {0b101, 0b101, 0b111, 0b101, 0b101},
	'I': {0b111, 0b010, 0b010, 0b010, 0b111},
	'J': {0b001, 0b001, 0b001, 0b101, 0b010},
	'K': {0b101, 0b110, 0b100, 0b110, 0b101},
	'L': {0b100, 0b100, 0b100, 0b100, 0b111},
	'M': {0b101, 0b111, 0b111, 0b101, 0b101},
	'N': {0b101, 0b111, 0b111, 0b101, 0b101},
	'O': {0b010, 0b101, 0b101, 0b101, 0b010},
	'P': {0b110, 0b101, 0b110, 0b100, 0b100},
	'Q': {0b010, 0b101, 0b101, 0b011, 0b011},
	'R': {0b110, 0b101, 0b110, 0b110, 0b101},
	'S': {0b111, 0b100, 0b010, 0b001, 0b111},
	'T': {0b111, 0b010, 0b010, 0b010, 0b010},
	'U': {0b101, 0b101, 0b101, 0b101, 0b111},
	'V': {0b101, 0b101, 0b101, 0b101, 0b010},
	'W': {0b101, 0b101, 0b111, 0b111, 0b101},
	'X': {0b101, 0b101, 0b010, 0b101, 0b101},
	'Y': {0b101, 0b101, 0b010, 0b010, 0b010},
	'Z': {0b111, 0b001, 0b010, 0b100, 0b111},
	'0': {0b111, 0b101, 0b101, 0b101, 0b111},
	'1': {0b010, 0b110, 0b010, 0b010, 0b111},
	'2': {0b111, 0b001, 0b111, 0b100, 0b111},
	'3': {0b111, 0b001, 0b011, 0b001, 0b111},
	'4': {0b101, 0b101, 0b111, 0b001, 0b001},
	'5': {0b111, 0b100, 0b111, 0b001, 0b111},
	'6': {0b111, 0b100, 0b111, 0b101, 0b111},
	'7': {0b111, 0b001, 0b001, 0b001, 0b001},
	'8': {0b111, 0b101, 0b111, 0b101, 0b111},
	'9': {0b111, 0b101, 0b111, 0b001, 0b111},
	' ': {0b000, 0b000, 0b000, 0b000, 0b000},
	'.': {0b000, 0b000, 0b000, 0b000, 0b010},
	'-': {0b000, 0b000, 0b111, 0b000, 0b000},
}

// applyWatermark renders watermark text onto the image as a pixel pattern
// at the specified position with the configured opacity.
// A semi-transparent dark background strip is drawn behind the text.
func applyWatermark(img image.Image, cfg *WatermarkConfig) image.Image {
	bounds := img.Bounds()
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, img, bounds.Min, draw.Src)

	text := cfg.Text
	if text == "" {
		return dst
	}

	fontSize := cfg.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}
	opacity := cfg.Opacity
	if opacity <= 0 {
		opacity = 0.5
	}
	if opacity > 1.0 {
		opacity = 1.0
	}

	// Fit the complete label and its padding, so small images never keep only
	// the background strip while all lettering is outside the image.
	upperText := []rune(strings.ToUpper(text))
	scale := fontSize / 5
	if scale < 1 {
		scale = 1
	}
	scale = min(scale, bounds.Dx()/(len(upperText)*4+3), bounds.Dy()/9)
	if scale < 1 {
		return dst // Even the smallest complete label cannot fit.
	}
	charW := 3 * scale
	charH := 5 * scale
	gap := scale // 1-pixel gap between characters (scaled)

	totalW := len(upperText)*(charW+gap) - gap
	if totalW < 0 {
		totalW = 0
	}
	totalH := charH

	// Calculate padding around text.
	padding := scale * 2
	bgW := totalW + padding*2
	bgH := totalH + padding*2

	// Determine watermark position.
	wx, wy := watermarkPosition(bounds.Dx(), bounds.Dy(), bgW, bgH, cfg.Position)
	wx += bounds.Min.X
	wy += bounds.Min.Y

	// Draw semi-transparent dark background strip.
	bgColor := color.NRGBA{R: 0, G: 0, B: 0, A: uint8(opacity * 100)}
	draw.Draw(dst, image.Rect(wx, wy, wx+bgW, wy+bgH), image.NewUniform(bgColor), image.Point{}, draw.Over)

	// Draw each character.
	textColor := color.NRGBA{R: 255, G: 255, B: 255, A: uint8(opacity * 255)}
	textStartX := wx + padding
	textStartY := wy + padding

	for i, ch := range upperText {
		pattern, ok := fontPatterns[ch]
		if !ok {
			// Skip unsupported characters.
			continue
		}

		charOriginX := textStartX + i*(charW+gap)
		charOriginY := textStartY

		drawChar(dst, pattern, charOriginX, charOriginY, scale, textColor, bounds)
	}

	return dst
}

// drawChar renders a single character pattern onto the destination image.
func drawChar(dst *image.RGBA, pattern []uint8, ox, oy, scale int, c color.NRGBA, bounds image.Rectangle) {
	brush := image.NewUniform(c)
	for row := 0; row < 5; row++ {
		bits := pattern[row]
		for col := 0; col < 3; col++ {
			if bits&(1<<(2-col)) == 0 {
				continue
			}
			px, py := ox+col*scale, oy+row*scale
			draw.Draw(dst, image.Rect(px, py, px+scale, py+scale).Intersect(bounds), brush, image.Point{}, draw.Over)
		}
	}
}

// watermarkPosition returns the top-left (x, y) coordinates for a watermark
// of size ww x wh within an image of size iw x ih, based on the position string.
func watermarkPosition(iw, ih, ww, wh int, position string) (int, int) {
	margin := 8
	x, y := iw-ww-margin, ih-wh-margin
	switch strings.ToLower(position) {
	case "top-left":
		x, y = margin, margin
	case "top-right":
		x, y = iw-ww-margin, margin
	case "center":
		x, y = (iw-ww)/2, (ih-wh)/2
	case "bottom-left":
		x, y = margin, ih-wh-margin
	}
	return max(0, min(x, iw-ww)), max(0, min(y, ih-wh))
}

// encodeImage encodes the image into the specified format.
// Falls back to JPEG for unknown formats.
func encodeImage(img image.Image, format string, compress *CompressConfig) ([]byte, error) {
	var buf bytes.Buffer
	quality := 85
	if compress != nil && compress.Quality > 0 && compress.Quality <= 100 {
		quality = compress.Quality
	}

	switch strings.ToLower(format) {
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
	case "webp":
		if err := webpencoder.Encode(&buf, img, webpencoder.Options{Quality: quality, Method: 4}); err != nil {
			return nil, err
		}
	case "gif":
		if err := gif.Encode(&buf, img, nil); err != nil {
			return nil, err
		}
	case "jpeg", "jpg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
	default:
		// Default to JPEG for unknown formats.
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}

// formatToExt returns the file extension for a given image format string.
func formatToExt(format string) string {
	switch strings.ToLower(format) {
	case "png":
		return ".png"
	case "jpeg", "jpg":
		return ".jpg"
	case "gif":
		return ".gif"
	case "webp":
		return ".webp"
	default:
		return ".jpg"
	}
}
