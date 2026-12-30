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
	mask := dilateMask(src, thickness, alphaThreshold)

	black := color.NRGBA{0, 0, 0, math.MaxUint8}

	for x := range src.Bounds().Max.X {
		for y := range src.Bounds().Max.Y {
			c := src.NRGBAAt(x, y)
			if c.A > alphaThreshold {
				continue
			}

			if mask[x][y] {
				src.SetNRGBA(x, y, black)
			}
		}
	}
}

func dilateMask(src *image.NRGBA, radius int, alphaThreshold uint8) [][]bool {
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

func maskTouchesImageAt(x, y int, src *image.NRGBA, radius int, alphaThreshold uint8) bool {
	for maskX := x - radius; maskX < x+radius; maskX++ {
		for maskY := y - radius; maskY < y+radius; maskY++ {
			if c := src.NRGBAAt(maskX, maskY); c.A > alphaThreshold {
				return true
			}
		}
	}

	return false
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
