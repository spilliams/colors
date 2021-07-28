package generate

import (
	"testing"

	"github.com/spilliams/colors/src/pkg/color"
)

func TestCanIterate(t *testing.T) {
	if canIterate([]*color.Color{color.NewFromRGB("white", 255, 255, 255)}) {
		t.Error("it thinks it can increment on white")
	}
}
