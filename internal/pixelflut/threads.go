package pixelflut

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"dev.kaesebrot.eu/go/pixelflut-client/internal/img"
)

func (pf *PixelflutClient) DrawImageAtOffset() {
	rect := pf.img.Bounds()

	pf.offset.X = 0.0
	pf.offset.Y = 0.0

	driftFactorXPerFrame := float64(pf.offset.DriftFactorX) / float64(pf.offset.Framerate)
	driftFactorYPerFrame := float64(pf.offset.DriftFactorY) / float64(pf.offset.Framerate)
	frametime := time.Second / time.Duration(pf.offset.Framerate)

	for {
		start := time.Now()
		bounce := false
		x, y := pf.offset.X, pf.offset.Y

		if pf.offset.HorizontalDriftRight {
			x = x + 1.0*driftFactorXPerFrame
		} else {
			x = x - 1.0*driftFactorXPerFrame
		}

		if int32(x+float64(rect.Dx())) >= pf.canvas.MaxX-1 {
			pf.offset.HorizontalDriftRight = false
			bounce = true
			slog.Info("Bounce bottom")
		}

		if int32(x) < pf.canvas.MinX {
			pf.offset.HorizontalDriftRight = true
			bounce = true
			slog.Info("Bounce top")
		}

		if pf.offset.VerticalDriftRight {
			y = y + 1.0*driftFactorYPerFrame
		} else {
			y = y - 1.0*driftFactorYPerFrame
		}

		if int32(y+float64(rect.Dy())) >= pf.canvas.MaxY-1 {
			pf.offset.VerticalDriftRight = false
			bounce = true
			slog.Info("Bounce right")
		}

		if int32(y) < pf.canvas.MinY {
			pf.offset.VerticalDriftRight = true
			bounce = true
			slog.Info("Bounce left")
		}

		pf.offset.X = x
		pf.offset.Y = y

		if bounce {
			randomColor := img.GetRandomColor()
			slog.Info("set color overlay to",
				slog.Int("r", int(randomColor.R)),
				slog.Int("g", int(randomColor.G)),
				slog.Int("b", int(randomColor.B)))

			newImg := img.Clone(pf.imgUnmodified)
			_ = img.AddColorOverlay(newImg, randomColor)
			img.AddStroke(newImg, pf.strokeThickness, pf.alphaThreshold)
			*pf.img = *newImg
		}

		var sb strings.Builder

		for x := 0; x < pf.img.Rect.Bounds().Max.X; x++ {
			for y := 0; y < pf.img.Rect.Bounds().Max.Y; y++ {
				c := pf.img.RGBAAt(x, y)
				canvasPosX, canvasPosY := int(pf.offset.X)+x, int(pf.offset.Y)+y
				if c.A < pf.alphaThreshold {
					continue
				}
				slog.Debug("drawing at", slog.Int("x", canvasPosX), slog.Int("y", canvasPosY))
				fmt.Fprintf(&sb, template, canvasPosX, canvasPosY, c.R, c.G, c.B, 0)
			}
		}

		built := sb.String()

		for n := range pf.threads {
			pf.data[n] = built
		}

		drawTime := time.Since(start)
		sleepTime := frametime - drawTime
		if sleepTime < 0 {
			slog.Warn("negative sleep time", slog.Any("sleep_time", sleepTime))
			sleepTime = 0
		}

		slog.Info("canvas offset", slog.Int("x", int(x)), slog.Int("y", int(y)))

		fmt.Fprintf(os.Stdout, "\033[0K\r [x: %6d] [y: %6d] [draw: %10s]\r", int(x), int(y), drawTime)
		time.Sleep(sleepTime)
	}
}

func (pf *PixelflutClient) WriteThread(i int) {
	connbuf := bufio.NewWriter(pf.conn)

	for {
		fmt.Fprint(connbuf, pf.data[i])
	}
}

func (pf *PixelflutClient) StartThreads() {
	var wg sync.WaitGroup

	wg.Go(pf.DrawImageAtOffset)

	for threadNum := range pf.threads {
		wg.Go(func() {
			pf.WriteThread(threadNum)
		})
	}

	wg.Wait()
}
