package pixelflut

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"net"
	"strconv"
	"strings"

	"dev.kaesebrot.eu/go/pixelflut-client/internal/img"
)

type PixelflutClient struct {
	addr string

	conn    *net.TCPConn
	threads int
	data    []string

	offset PixelflutOffset
	canvas PixelflutCanvas

	img *image.NRGBA
}

type PixelflutOffset struct {
	X float64
	Y float64

	HorizontalDriftRight bool
	VerticalDriftRight   bool

	Framerate int

	DriftFactorX int
	DriftFactorY int
}

type PixelflutCanvas struct {
	MinX int32
	MinY int32
	MaxX int32
	MaxY int32
}

const (
	template = "PX %d %d %02x%02x%02x%02x\n"
)

func New(addr string, threads int, img *image.NRGBA, framerate int, driftX int, driftY int) (*PixelflutClient, error) {
	return new(PixelflutClient{
		conn:    nil,
		data:    make([]string, threads),
		threads: threads,
		addr:    addr,
		img:     img,
		offset: PixelflutOffset{
			HorizontalDriftRight: true,
			VerticalDriftRight:   true,
			Framerate:            framerate,
			DriftFactorX:         driftX,
			DriftFactorY:         driftY,
		},
	}), nil
}

func (pf *PixelflutClient) Init() (err error) {
	slog.Info("Connecting", slog.String("server", pf.addr))
	var conn *net.TCPConn

	defer func() {
		if err != nil && conn != nil {
			err = errors.Join(err, conn.Close())
		}
	}()

	tcpAddr, err := net.ResolveTCPAddr("tcp", pf.addr)
	if err != nil {
		return err
	}

	conn, err = net.DialTCP("tcp", nil, tcpAddr)
	if err != nil {
		return err
	}
	conn.SetNoDelay(true)
	pf.conn = conn

	slog.Info("Connected")

	if err := pf.SetCanvasSize(); err != nil {
		return err
	}

	randomColor := img.GetRandomColor()
	slog.Info("set color overlay to",
		slog.Int("r", int(randomColor.R)),
		slog.Int("g", int(randomColor.G)),
		slog.Int("b", int(randomColor.B)))
	if err := img.AddColorOverlay(pf.img, randomColor, 248); err != nil {
		return err
	}

	slog.Info("Canvas size", slog.Int("canvas_x", int(pf.canvas.MaxX)), slog.Int("canvas_y", int(pf.canvas.MaxY)))

	return nil
}

func (pf *PixelflutClient) Close() error {
	return pf.conn.Close()
}

func (pf *PixelflutClient) SetCanvasSize() error {
	_, err := fmt.Fprint(pf.conn, "SIZE")
	if err != nil {
		return err
	}
	reader := bufio.NewReader(pf.conn)
	returnedSize, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	returnedSize = strings.TrimSpace(returnedSize)

	splitSize := strings.Split(returnedSize, " ")
	if len(splitSize) != 3 {
		return errors.New("error splitting size response")
	}

	x, err := strconv.Atoi(splitSize[1])
	if err != nil {
		return err
	}
	y, err := strconv.Atoi(splitSize[2])
	if err != nil {
		return err
	}

	pf.canvas = PixelflutCanvas{
		MinX: 0,
		MinY: 0,
		MaxX: int32(x),
		MaxY: int32(y),
	}

	return nil
}
