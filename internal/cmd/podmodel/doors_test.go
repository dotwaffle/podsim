package main

import (
	"fmt"
	"strings"
	"testing"
)

// A platform observer must see through the whole doorway when the leaf moves away.
func TestModelDoorway(t *testing.T) {
	base := encodedModel(t)
	for _, length := range classLengths {
		for _, side := range []struct {
			name string
			sign float64
		}{{"Left", 1}, {"Right", -1}} {
			t.Run(fmt.Sprintf("%gm/%s", length, side.name), func(t *testing.T) {
				closed := base.stretched(length)
				open := base.stretched(length)
				prefix := "door" + side.name
				for name := range open.parts {
					if strings.HasPrefix(name, prefix) {
						delete(open.parts, name)
					}
				}
				for _, z := range []float64{0.205, 0.56, 0.94} {
					for _, row := range []struct {
						y    float64
						part string
					}{{-0.32, "Shell"}, {0.23, "Glass"}, {0.65, "Glass"}} {
						stationZ, _ := stretchZ(z, length/modelLength)
						origin := vec3{1.5 * side.sign, row.y, stationZ}
						ray := vec3{-side.sign, 0, 0}
						if got, _ := firstHit(closed, origin, ray); got != prefix+row.part {
							t.Fatalf("closed door at y=%g z=%g: hit %q, want %q", row.y, z, got, prefix+row.part)
						}
						// The seats reach x = +/-0.5 m. The open doorway must give a clear view at least that far.
						if got, d := firstHit(open, origin, ray); d < 0.99 {
							t.Fatalf("open door at y=%g z=%g: %s blocks the opening at %.3f m", row.y, z, got, d)
						}
					}
				}
			})
		}
	}
}

func TestModelBoardingFittings(t *testing.T) {
	m := encodedModel(t)
	for _, sign := range []float64{-1, 1} {
		rail := vec3{sign * 0.596, 0.35, 1.055}
		if got, _ := firstHit(m, eye, rail.sub(eye).unit()); got != "metal" {
			t.Errorf("grab rail on side %g: first surface %q", sign, got)
		}
		if got, _ := firstHit(m, vec3{sign * 0.518, -0.18, 0.5}, vec3{0, -1, 0}); got != "metal" {
			t.Errorf("threshold on side %g: first surface %q", sign, got)
		}
	}
}
