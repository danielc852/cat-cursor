package main

import (
	"image"
	"image/draw"
	"image/gif"
	"os"
	"testing"
)

func TestPreviewLoop(t *testing.T) {
	file, err := os.Open("../../docs/demo.gif")
	if os.IsNotExist(err) {
		t.Skip("run go run ./cmd/demo to generate the preview")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	movie, err := gif.DecodeAll(file)
	if err != nil {
		t.Fatal(err)
	}
	if movie.Config.Width != 680 || movie.Config.Height != 244 || len(movie.Image) < 150 || movie.LoopCount != 0 {
		t.Fatal("missing or incomplete preview")
	}
	base := movie.Image[0]
	end := image.NewRGBA(base.Bounds())
	hundredths := 0
	for i, frame := range movie.Image {
		if !frame.Bounds().In(base.Bounds()) || movie.Delay[i] < 4 || movie.Disposal[i] != gif.DisposalNone {
			t.Fatalf("bad frame %d", i)
		}
		hundredths += movie.Delay[i]
		draw.Draw(end, frame.Bounds(), frame, frame.Bounds().Min, draw.Src)
	}
	if hundredths != 872 {
		t.Fatalf("unexpected duration %d", hundredths)
	}
	changed := 0
	for y := 0; y < end.Rect.Dy(); y++ {
		for x := 0; x < end.Rect.Dx(); x++ {
			if base.At(x, y) != end.RGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed > 1800 {
		t.Fatalf("loop jumps by %d pixels", changed)
	}
	t.Logf("preview decoded %d frames, %.2fs, %d pixels changed across loop", len(movie.Image), float64(hundredths)/100, changed)
}
