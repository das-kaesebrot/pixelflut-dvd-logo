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

func AddStroke(src *image.RGBA, thickness int, alphaThreshold uint8) {
	mask := dilateMask(src, thickness, alphaThreshold)

	black := color.RGBA{0, 0, 0, math.MaxUint8}

	for x := range src.Bounds().Max.X {
		for y := range src.Bounds().Max.Y {
			c := src.RGBAAt(x, y)
			if c.A > alphaThreshold {
				continue
			}

			if mask[x][y] {
				src.SetRGBA(x, y, black)
			}
		}
	}
}

func dilateMask(src *image.RGBA, radius int, alphaThreshold uint8) [][]bool {
	mask := make([][]bool, src.Bounds().Max.X)

	for x := range src.Bounds().Max.X {
		line := make([]bool, src.Bounds().Max.Y)
		for y := range src.Bounds().Max.Y {
			line[y] = maskTouchesImageAt(x, y, src, radius, alphaThreshold)
		}
		mask[x] = line
	}

	return mask
}

func maskTouchesImageAt(x, y int, src *image.RGBA, radius int, alphaThreshold uint8) bool {
	for maskX := x - radius; maskX < x+radius; maskX++ {
		for maskY := y - radius; maskY < y+radius; maskY++ {
			if c := src.RGBAAt(maskX, maskY); c.A > alphaThreshold {
				return true
			}
		}
	}

	return false
}

func AddColorOverlay(src *image.RGBA, c color.RGBA) error {
	for x := range src.Bounds().Max.X {
		for y := range src.Bounds().Max.Y {
			cOld := src.At(x, y)
			cOldCasted, ok := cOld.(color.RGBA)
			if !ok {
				return errors.New("color is not of expected type NRGBA")
			}
			c.A = cOldCasted.A
			src.Set(x, y, c)
		}
	}

	return nil
}

func GetRandomColor() color.RGBA {
	return color.RGBA{
		R: uint8(rand.IntN(math.MaxUint8)),
		G: uint8(rand.IntN(math.MaxUint8)),
		B: uint8(rand.IntN(math.MaxUint8)),
		A: math.MaxUint8,
	}
}

func Clone(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, src, b.Min, draw.Src)
	return dst
}
