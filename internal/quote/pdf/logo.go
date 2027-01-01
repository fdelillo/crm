package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // the logos are JPEG or PNG
	"image/png"

	"github.com/fdelillo/crm/internal/platform/jpegscan"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/quote"
)

// maxLogoPixels bounds what is decoded: a logo has at most 2000 pixels per side (001/DD-31).
const maxLogoPixels = 2000 * 2000

type logoImage struct {
	data          []byte
	width, height int
}

// prepareLogo decodes the whole logo, so a file that is not an image never reaches a document, and gives it in a form every reader of
// PDF draws the same way. An ordinary JPEG (gray or YCbCr) goes as it is. Any other image (a PNG with transparency, interlaced or with
// 16 bits, a CMYK JPEG) is written again as a plain PNG over the white of the page.
func prepareLogo(logo references.DocumentLogo) (logoImage, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(logo.Data))
	if err != nil {
		return logoImage{}, fmt.Errorf("%w: %w", quote.ErrUnreadableLogo, err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxLogoPixels {
		return logoImage{}, fmt.Errorf("%w: %d × %d pixels", quote.ErrUnreadableLogo, cfg.Width, cfg.Height)
	}
	// The upload refuses such a file too, but a logo may have been saved before it did.
	if err := jpegscan.Check(logo.Data); err != nil {
		return logoImage{}, fmt.Errorf("%w: %w", quote.ErrUnreadableLogo, err)
	}
	img, format, err := image.Decode(bytes.NewReader(logo.Data))
	if err != nil {
		return logoImage{}, fmt.Errorf("%w: %w", quote.ErrUnreadableLogo, err)
	}
	out := logoImage{data: logo.Data, width: img.Bounds().Dx(), height: img.Bounds().Dy()}
	if format == "jpeg" {
		switch img.(type) {
		case *image.YCbCr, *image.Gray:
			return out, nil
		}
	}
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, overWhite(img)); err != nil {
		return logoImage{}, fmt.Errorf("pdf: encode logo: %w", err)
	}
	out.data = buf.Bytes()
	return out, nil
}

// overWhite is the image with no transparency. One with a palette keeps it, which is far smaller than its pixels in full color.
func overWhite(img image.Image) image.Image {
	if p, ok := img.(*image.Paletted); ok && len(p.Palette) > 0 {
		opaque := *p
		opaque.Palette = make(color.Palette, len(p.Palette))
		for i, c := range p.Palette {
			opaque.Palette[i] = colorOverWhite(c)
		}
		return &opaque
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Over)
	return out
}

func colorOverWhite(c color.Color) color.Color {
	r, g, b, a := c.RGBA() // premultiplied by the alpha
	over := func(v uint32) uint8 { return uint8((v + 0xffff - a) >> 8) }
	return color.RGBA{R: over(r), G: over(g), B: over(b), A: 0xff}
}
