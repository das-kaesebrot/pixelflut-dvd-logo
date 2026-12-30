package img

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"log/slog"
	"math"
	"math/rand/v2"
	"os"

	"golang.org/x/image/draw"
)

func ReadImageToNRGBA(source string) (*image.NRGBA, error) {
	b, err := os.ReadFile(source)
	if err != nil {
		return nil, err
	}

	i, imgType, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}

	slog.Debug("type", slog.String("img_type", imgType))

	if img, ok := i.(*image.NRGBA); ok {
		return img, nil
	}

	return nil, errors.New("supplied image is not RGBA")
}

func ResizeImage(scaleFactor float32, src *image.NRGBA) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, int(float32(src.Bounds().Max.X)*scaleFactor), int(float32(src.Bounds().Max.Y)*scaleFactor)))

	draw.NearestNeighbor.Scale(dst, dst.Rect, src, src.Bounds(), draw.Over, nil)
	return dst
}

func AddStroke(src *image.NRGBA, thickness int, alphaThreshold uint8) {
	copied := new(image.NRGBA)
	*copied = *src

	aThreshold := uint32(alphaThreshold)
	aThreshold |= aThreshold << 8

	for x := range src.Bounds().Max.X {
		for y := range src.Bounds().Max.Y {
			c := copied.At(x, y)
			_, _, _, a := c.RGBA()
			if a < aThreshold {
				continue
			}

			apply_stroke := false
			for offset := range thickness {
				apply_stroke = isTransparent(copied.At(x-offset, y), aThreshold) ||
					isTransparent(copied.At(x+offset, y), aThreshold) ||
					isTransparent(copied.At(x, y-offset), aThreshold) ||
					isTransparent(copied.At(x, y+offset), aThreshold)
			}

			if apply_stroke {
				src.Set(x, y, color.NRGBA{0, 0, 0, 0})
			}
		}
	}
}

func isTransparent(c color.Color, aThreshold uint32) bool {
	_, _, _, a := c.RGBA()
	return a < aThreshold
}

func AddColorOverlay(src *image.NRGBA, c color.NRGBA) error {
	for x := range src.Bounds().Max.X {
		for y := range src.Bounds().Max.Y {
			cOld := src.At(x, y)
			cOldCasted, ok := cOld.(color.NRGBA)
			if !ok {
				return errors.New("color is not of expected type NRGBA")
			}
			c.A = cOldCasted.A
			src.Set(x, y, c)
		}
	}

	return nil
}

func GetRandomColor() color.NRGBA {
	return color.NRGBA{
		R: uint8(rand.IntN(math.MaxUint8)),
		G: uint8(rand.IntN(math.MaxUint8)),
		B: uint8(rand.IntN(math.MaxUint8)),
		A: math.MaxUint8,
	}
}
