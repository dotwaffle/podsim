package main

import "math"

// cabinFittings returns the fixed fittings that use separate finishes.
func cabinFittings() []part {
	trim := part{name: "trim"}
	metal := part{name: "metal"}
	floor := part{name: "floor", project: boxProjection(cabinTile)}
	for _, screen := range cabinScreens {
		if screen.name != "banner" {
			addScreenFrame(&trim, screen)
		}
	}
	// The defroster grilles sit on the dashboard behind the instruments.
	for _, side := range []float64{-1, 1} {
		for j := range 5 {
			z := 1.22 + float64(j)*0.022
			addBox(&trim, vec3{side*0.31 - 0.12, -0.05, z}, vec3{side*0.31 + 0.12, -0.044, z + 0.009})
		}
		addDoorFittings(&trim, &metal, &floor, side)
	}
	addWindscreenGasket(&trim)
	addBox(&floor, vec3{-0.51, -0.59, -1.14}, vec3{0.51, -0.55, 1.22})
	return []part{trim, metal, floor}
}

// addWindscreenGasket follows the arch of the front pillar and the sill of the glass dome.
func addWindscreenGasket(trim *part) {
	const z = modelLength/2 - noseLength + pillarInset
	onArch := func(j int) vec3 {
		p := sectionPoint(j, z, pillarInset/noseLength)
		return vec3{p.X * 0.92, bodyCenter + (p.Y-bodyCenter)*0.92, z}
	}
	for j := -2; j < sectionPoints/2+2; j++ {
		addTube(trim, onArch(j), onArch(j+1), 0.021)
	}
	for _, side := range []float64{-1, 1} {
		start := onArch(-2)
		start.X *= side
		for _, point := range []vec3{{0.49, -0.17, 1.67}, {0.38, -0.15, 1.80}, {0.25, -0.10, 1.89}, {0.12, -0.025, 1.96}, {0, 0.105, 1.982}} {
			point.X *= side
			addTube(trim, start, point, 0.013)
			start = point
		}
	}
}

func addDoorFittings(trim, metal, floor *part, side float64) {
	// A grab rail stands inside the forward jamb. Its short elbows meet the lining.
	for _, z := range []float64{pillarHalfWidth / 2, doorFront + 0.055} {
		path := []vec3{
			{side * 0.69, -0.10, z}, {side * 0.62, -0.10, z},
			{side * 0.596, -0.065, z}, {side * 0.596, 0.48, z},
			{side * 0.607, 0.512, z}, {side * 0.65, 0.53, z},
		}
		for j := 1; j < len(path); j++ {
			addTube(metal, path[j-1], path[j], 0.015)
		}
	}
	// The rubber threshold has raised metal strips under the door.
	x := 0.518 * side
	addBox(floor, vec3{x - 0.033, -0.557, doorRear}, vec3{x + 0.033, -0.51, doorFront})
	for _, offset := range []float64{-0.020, 0, 0.020} {
		addBox(metal, vec3{x + offset - 0.003, -0.511, doorRear}, vec3{x + offset + 0.003, -0.507, doorFront})
	}
	// The fixed jambs line the opening even when the leaf slides back.
	for _, z := range []float64{doorRear - 0.012, doorFront + 0.012} {
		for j := -4; j < 4; j++ {
			start, end := sectionPoint(j, z, 0), sectionPoint(j+1, z, 0)
			start.X, end.X = side*(start.X-0.02), side*(end.X-0.02)
			addTube(trim, start, end, 0.015)
		}
	}
}

// addTube adds a round rail from a to b with flat ends.
func addTube(p *part, a, b vec3, radius float64) {
	const sides = 8
	axis := b.sub(a).unit()
	ref := vec3{0, 0, 1}
	if math.Abs(axis.Z) > 0.9 {
		ref = vec3{0, 1, 0}
	}
	u := axis.cross(ref).unit()
	v := axis.cross(u)
	radial := func(i int) vec3 {
		angle := 2 * math.Pi * float64(i%sides) / sides
		return u.scale(math.Cos(angle)).add(v.scale(math.Sin(angle)))
	}
	for i := range sides {
		n, next := radial(i), radial(i+1)
		an, bn := a.add(n.scale(radius)), b.add(n.scale(radius))
		aNext, bNext := a.add(next.scale(radius)), b.add(next.scale(radius))
		p.addTriangle(an, aNext, bNext, n, next, next)
		p.addTriangle(an, bNext, bn, n, next, n)
		p.addTriangle(b, bn, bNext, axis, axis, axis)
		neg := axis.scale(-1)
		p.addTriangle(a, aNext, an, neg, neg, neg)
	}
}

// addCushion rounds the shoulders and corners of a seat pad.
func addCushion(p *part, x, front float64) {
	type edge struct{ x, z float64 }
	// The perimeter winds counterclockwise from above.
	outline := [...]edge{
		{-0.244, -0.045}, {-0.205, -0.006}, {0.205, -0.006}, {0.244, -0.045},
		{0.244, -0.425}, {0.205, -0.465}, {-0.205, -0.465}, {-0.244, -0.425},
	}
	corner := func(i int, height, scale float64) vec3 {
		e := outline[i%len(outline)]
		return vec3{x + e.x*scale, height, front - 0.235 + (e.z+0.235)*scale}
	}
	for i := range outline {
		a, b := corner(i, -0.48, 0.96), corner(i+1, -0.48, 0.96)
		c, d := corner(i, -0.385, 1), corner(i+1, -0.385, 1)
		e, f := corner(i, -0.353, 0.90), corner(i+1, -0.353, 0.90)
		addFlatQuad(p, b, d, c, a)
		addFlatQuad(p, d, f, e, c)
		up := vec3{0, 1, 0}
		p.addTriangle(vec3{x, e.Y, front - 0.235}, e, f, up, up, up)
		down := up.scale(-1)
		p.addTriangle(vec3{x, a.Y, front - 0.235}, b, a, down, down, down)
	}
}
