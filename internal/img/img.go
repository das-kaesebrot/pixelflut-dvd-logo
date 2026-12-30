package img

import (
	"bytes"
	"errors"
	"image"
	"log/slog"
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
