package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
)

func main() {
	if err := run(); err != nil {
		slog.Error("error", slog.Any("err", err))
	}
}

const (
	template         = "PX %d %d %02x%02x%02x\n"
	r, g, b          = 255, 0, 218
	canvasX, canvasY = 1920 * 4, 1080
	offsetX, offsetY = 5760 + 960, 540
	sizeX, sizeY     = 128, 128
	pixelflutServer  = "flood.c3pixelflut.de:1337"
	threads          = 8
)

var (
	conn *net.TCPConn
	data []string
)

func run() error {
	slog.Info("Connecting", slog.String("server", pixelflutServer))

	tcpAddr, err := net.ResolveTCPAddr("tcp", pixelflutServer)
	if err != nil {
		return err
	}

	conn, err = net.DialTCP("tcp", nil, tcpAddr)
	if err != nil {
		return err
	}
	conn.SetNoDelay(true)

	slog.Info("Connected")

	var wg sync.WaitGroup

	data = make([]string, threads)

	wg.Go(generateImage)

	for threadNum := range threads {
		wg.Go(func() {
			writeThread(threadNum)
		})
	}

	wg.Wait()
	return nil
}

func generateImage() {
	for {
		var sb strings.Builder

		for x := offsetX; x < offsetX+sizeX; x++ {
			for y := offsetY; y < offsetY+sizeY; y++ {
				fmt.Fprintf(&sb, template, x, y, r, g, b)
			}
		}

		built := sb.String()

		for n := range threads {
			data[n] = built
		}
	}
}

func writeThread(i int) {
	connbuf := bufio.NewWriter(conn)

	for {
		fmt.Fprint(connbuf, data[i])
	}
}

func readImageToRGBA() {

}
