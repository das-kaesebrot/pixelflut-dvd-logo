package pixelflut

import (
	"bufio"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

func (pf *PixelflutClient) GeneratePixelData() {
	imgSize := pf.img.Bounds()

	for {
		var sb strings.Builder

		for x := 0; x < imgSize.Bounds().Max.X; x++ {
			for y := 0; y < imgSize.Bounds().Max.Y; y++ {
				c := pf.img.RGBA64At(x, y)
				canvasPosX, canvasPosY := int(pf.offset.X.Load())+x, int(pf.offset.Y.Load())+y
				if c.A < 248 {
					continue
				}
				slog.Debug("drawing at", slog.Int("x", canvasPosX), slog.Int("y", canvasPosY))
				fmt.Fprintf(&sb, template, canvasPosX, canvasPosY, c.R, c.G, c.B, 255)
			}
		}

		built := sb.String()

		for n := range pf.threads {
			pf.data[n] = built
		}
	}
}

func (pf *PixelflutClient) GenerateOffset() {
	rect := pf.img.Bounds()

	pf.offset.X.Store(0)
	pf.offset.Y.Store(0)

	for {
		start := time.Now()
		bounce := false
		x, y := pf.offset.X.Load(), pf.offset.Y.Load()

		if pf.offset.HorizontalDriftRight {
			x++
		} else {
			x--
		}

		if x+int32(rect.Dx()) >= pf.canvas.MaxX-1 {
			pf.offset.HorizontalDriftRight = false
			bounce = true
			slog.Info("Bounce bottom")
		}

		if x < pf.canvas.MinX {
			pf.offset.HorizontalDriftRight = true
			bounce = true
			slog.Info("Bounce top")
		}

		if pf.offset.VerticalDriftRight {
			y++
		} else {
			y--
		}

		if y+int32(rect.Dy()) >= pf.canvas.MaxY-1 {
			pf.offset.VerticalDriftRight = false
			bounce = true
			slog.Info("Bounce right")
		}

		if y < pf.canvas.MinY {
			pf.offset.VerticalDriftRight = true
			bounce = true
			slog.Info("Bounce left")
		}

		pf.offset.X.Store(x)
		pf.offset.Y.Store(y)

		if bounce {
			// change color
		}

		sleepTime := time.Second - time.Since(start)
		if sleepTime < 0 {
			sleepTime = 0
		}

		slog.Info("canvas offset", slog.Int("x", int(x)), slog.Int("y", int(y)))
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

	wg.Go(pf.GenerateOffset)
	wg.Go(pf.GeneratePixelData)

	for threadNum := range pf.threads {
		wg.Go(func() {
			pf.WriteThread(threadNum)
		})
	}

	wg.Wait()
}
