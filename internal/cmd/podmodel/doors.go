package main

import "math"

const (
	// The door fits between the middle pillar and the forward jamb.
	doorRear  = 0.145
	doorFront = 1.0
	sealWidth = 0.022
)

// panels are the exterior and interior skins of a body or a door.
type panels struct{ shell, glass, lining part }

func newPanels(shell, glass, lining string) panels {
	return panels{
		shell:  part{name: shell, finish: "shell", project: shellProjection},
		glass:  part{name: glass, finish: "glass"},
		lining: part{name: lining, finish: "cabin", project: boxProjection(cabinTile)},
	}
}

func addOuter(p *part, q, n [4]vec3) {
	p.addTriangle(q[0], q[1], q[2], n[0], n[1], n[2])
	p.addTriangle(q[0], q[2], q[3], n[0], n[2], n[3])
}

func (p *panels) addPanel(q, n [4]vec3, glazed bool) {
	if glazed {
		addOuter(&p.glass, q, n)
		return
	}
	addOuter(&p.shell, q, n)
	addInside(&p.lining, q, n)
}

type doorLeaf struct {
	panels
	seal part
}

func newDoor(side string, sign float64) doorLeaf {
	name := "door" + side
	leaf := doorLeaf{
		panels: newPanels(name+"Shell", name+"Glass", name+"Lining"),
		seal:   part{name: name + "Seal", finish: "trim"},
	}
	// The glazing bead runs along the belt and the header on both faces.
	for _, j := range []int{-1, 4} {
		edge := sectionPoint(j, 0, 0)
		for _, inset := range []float64{0, cabinInset} {
			x := sign * (edge.X - inset)
			addTube(&leaf.seal, vec3{x, edge.Y, doorRear}, vec3{x, edge.Y, doorFront}, 0.009)
		}
	}
	return leaf
}

// inDoorway tests a face center. The threshold is between two section rows.
func inDoorway(center vec3) bool {
	return center.Z > doorRear && center.Z < doorFront && center.Y > -0.54 && center.Y < 0.84
}

// addPanel assigns the skins and the edge returns to the same moving leaf.
func (d *doorLeaf) addPanel(q, n [4]vec3, center vec3) {
	if center.Z < doorRear+sealWidth || center.Z > doorFront-sealWidth {
		addOuter(&d.seal, q, n)
		addInside(&d.seal, q, n)
	} else {
		d.panels.addPanel(q, n, isGlass(center))
	}
	// Close the four edges between the outer skin and the inside lining.
	for i := range q {
		k := (i + 1) % len(q)
		a, b := q[i], q[k]
		if !doorEdge(a, b) {
			continue
		}
		innerA, innerB := a.sub(n[i].scale(cabinInset)), b.sub(n[k].scale(cabinInset))
		addFlatQuad(&d.seal, b, a, innerA, innerB)
	}
}

func doorEdge(a, b vec3) bool {
	const tolerance = 1e-7
	if math.Abs(a.Z-b.Z) < tolerance {
		return math.Abs(a.Z-doorRear) < tolerance || math.Abs(a.Z-doorFront) < tolerance
	}
	return math.Abs(a.Y-sectionPoint(4, 0, 0).Y) < tolerance || math.Abs(a.Y-sectionPoint(-4, 0, 0).Y) < tolerance
}

func addFlatQuad(p *part, a, b, c, d vec3) {
	n := b.sub(a).cross(c.sub(a)).unit()
	p.addTriangle(a, b, c, n, n, n)
	p.addTriangle(a, c, d, n, n, n)
}
