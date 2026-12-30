package main

import (
	"errors"
	_ "image/png"
	"log/slog"

	"dev.kaesebrot.eu/go/pixelflut-client/internal/img"
	"dev.kaesebrot.eu/go/pixelflut-client/internal/pixelflut"
)

func main() {
	if err := run(); err != nil {
		slog.Error("error", slog.Any("err", err))
	}
}

type ClientOptions struct {
	TargetServer string `koanf:"server"`
}

const (
	pixelflutServer = "localhost:1337"
	threads         = 8
	imageSrc        = "assets/dvd-video.png"
)

var (
	canvasX, canvasY int
)

func run() (err error) {
	srcImg, err := img.ReadImageToNRGBA(imageSrc)
	if err != nil {
		return err
	}
	img := img.ResizeImage(0.05, srcImg)

	client, err := pixelflut.New(pixelflutServer, threads, img, 30, 120, 60, 3, 240)
	if err != nil {
		return err
	}

	if err := client.Init(); err != nil {
		return err
	}
	defer func() {
		errors.Join(err, client.Close())
	}()

	client.StartThreads()

	return nil
}
