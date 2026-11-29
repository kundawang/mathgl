// This file is generated from mgl32/shapes_test.go; DO NOT EDIT

// Copyright 2018 The go-gl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.package mgl64_test

package mgl64

import (
	"testing"
)

func TestScreenToGLCoords(t *testing.T) {
	// use a small screen size in order to minimize errors due to fp rounding.
	const (
		sw = 100
		sh = 100
	)
	x, y := ScreenToGLCoords(0, sh-1, sw, sh)
	if x != -1 {
		t.Errorf("x = %f, expected -1.0", x)
	}
	if y != -1 {
		t.Errorf("y = %f, expected -1.0", y)
	}

	x, y = ScreenToGLCoords(sw-1, 0, sw, sh)
	if x != 1 {
		t.Errorf("x = %f, expected 1.0", x)
	}
	if y != 1 {
		t.Errorf("y = %f, expected 1.0", y)
	}
}

func TestGLToScreenCoords(t *testing.T) {
	const (
		sw = 100
		sh = 100
	)
	x, y := GLToScreenCoords(-1, -1, sw, sh)
	if x != 0 {
		t.Errorf("x = %d, expected 0", x)
	}
	if y != sh-1 {
		t.Errorf("y = %d, expected %d", y, sh-1)
	}

	x, y = GLToScreenCoords(1, 1, sw, sh)
	if x != sw-1 {
		t.Errorf("x = %d, expected %d", x, sw-1)
	}
	if y != 0 {
		t.Errorf("y = %d, expected 0", y)
	}
}

func Test_choose(t *testing.T) {

	tests := []struct {
		name string
		n    int
		want []int
	}{
		// test cases.
		{
			name: "C(2,k)",
			n:    2,
			want: []int{1, 2, 1},
		},
		{
			name: "C(3,k)",
			n:    3,
			want: []int{1, 3, 3, 1},
		},
		{
			name: "C(4,k)",
			n:    4,
			want: []int{1, 4, 6, 4, 1},
		},
		{
			name: "C(5,k)",
			n:    5,
			want: []int{1, 5, 10, 10, 5, 1},
		},
		{
			name: "C(6,k)",
			n:    6,
			want: []int{1, 6, 15, 20, 25, 6, 1},
		},
	}
	for _, tt := range tests {
		// t.Run(tt.name, func(t *testing.T) {
		got := []int{}
		fail := false
		for k := 0; k < tt.n; k++ {
			got = append(got, choose(tt.n, k))
			fail = got[k] != tt.want[k]
		}
		if fail {
			t.Errorf("choose() = %v, want %v", got, tt.want)
		}
		// })
	}
}

func TestBezierSplineLengthMap3D_CollinearCubic(t *testing.T) {
	// A cubic bezier with collinear control points 0, 0, 0, 10 traces the
	// x axis from 0 to 10, but its parameter is not proportional to
	// distance: B(t) = 10*t^3, so t=0.5 only reaches x=1.25.
	cPoints := [][]Vec3{
		{
			{0, 0, 0},
			{0, 0, 0},
			{0, 0, 0},
			{10, 0, 0},
		},
	}

	if x := BezierCurve3D(0.5, cPoints[0]).X(); !FloatEqualThreshold(x, 1.25, 1e-4) {
		t.Errorf("BezierCurve3D(0.5).X() = %f, expected 1.25", x)
	}

	m := NewBezierSplineLengthMap3D(100, cPoints)

	if !FloatEqualThreshold(m.TotalLength(), 10.0, 1e-3) {
		t.Errorf("TotalLength() = %f, expected 10.0", m.TotalLength())
	}

	// Halfway along the path must be halfway along the line, x=5.
	p := m.Interpolate(0.5)
	if !FloatEqualThreshold(p.X(), 5.0, 1e-2) {
		t.Errorf("Interpolate(0.5).X() = %f, expected 5.0", p.X())
	}
	if !FloatEqualThreshold(p.Y(), 0.0, 1e-4) || !FloatEqualThreshold(p.Z(), 0.0, 1e-4) {
		t.Errorf("Interpolate(0.5) = %v, expected y=z=0", p)
	}

	// The whole map should stay on the line and advance monotonically.
	prev := float64(-1.0)
	for i := 0; i <= 100; i++ {
		p := m.Interpolate(float64(i) / 100.0)
		if p.X() < prev {
			t.Errorf("Interpolate(%f).X() = %f moved backwards from %f", float64(i)/100.0, p.X(), prev)
		}
		if !FloatEqualThreshold(p.Y(), 0.0, 1e-4) || !FloatEqualThreshold(p.Z(), 0.0, 1e-4) {
			t.Fatalf("Interpolate(%f) = %v left the x axis", float64(i)/100.0, p)
		}
		prev = p.X()
	}
}

func TestBezierSplineLengthMap3D_Endpoints(t *testing.T) {
	cPoints := [][]Vec3{
		{{1, 2, 3}, {4, 5, 6}},
		{{4, 5, 6}, {7, 8, 9}, {-1, -2, -3}},
	}
	m := NewBezierSplineLengthMap3D(50, cPoints)

	if got, want := m.Interpolate(0.0), (Vec3{1, 2, 3}); !got.ApproxEqual(want) {
		t.Errorf("Interpolate(0.0) = %v, expected %v", got, want)
	}
	if got, want := m.Interpolate(1.0), (Vec3{-1, -2, -3}); !got.ApproxEqual(want) {
		t.Errorf("Interpolate(1.0) = %v, expected %v", got, want)
	}
}

func TestBezierSplineLengthMap3D_DifferentCurveLengths(t *testing.T) {
	// Two curves of very different lengths: a short one from x=0 to x=1
	// and a long one from x=1 to x=4. Half the total arc length (4) is
	// x=2, which lies a third of the way into the second curve -- not at
	// the boundary between the curves, where an equal-time split would
	// put it.
	cPoints := [][]Vec3{
		{{0, 0, 0}, {1, 0, 0}},
		{{1, 0, 0}, {4, 0, 0}},
	}
	m := NewBezierSplineLengthMap3D(100, cPoints)

	if !FloatEqualThreshold(m.TotalLength(), 4.0, 1e-3) {
		t.Errorf("TotalLength() = %f, expected 4.0", m.TotalLength())
	}
	if x := m.Interpolate(0.5).X(); !FloatEqualThreshold(x, 2.0, 1e-2) {
		t.Errorf("Interpolate(0.5).X() = %f, expected 2.0", x)
	}
	// A quarter of the length is the end of the short curve.
	if x := m.Interpolate(0.25).X(); !FloatEqualThreshold(x, 1.0, 1e-2) {
		t.Errorf("Interpolate(0.25).X() = %f, expected 1.0", x)
	}
}

func TestBezierSplineLengthMap3D_ZeroLengthCurve(t *testing.T) {
	// A degenerate curve whose control points all coincide contributes no
	// length and must not disturb the mapping or cause NaNs.
	cPoints := [][]Vec3{
		{{0, 0, 0}, {1, 0, 0}},
		{{5, 5, 5}, {5, 5, 5}, {5, 5, 5}},
		{{1, 0, 0}, {3, 0, 0}},
	}
	m := NewBezierSplineLengthMap3D(100, cPoints)

	if !FloatEqualThreshold(m.TotalLength(), 3.0, 1e-3) {
		t.Errorf("TotalLength() = %f, expected 3.0", m.TotalLength())
	}
	for i := 0; i <= 100; i++ {
		d := float64(i) / 100.0
		p := m.Interpolate(d)
		if p.X() != p.X() { // NaN check
			t.Fatalf("Interpolate(%f) = %v is NaN", d, p)
		}
	}
	if x := m.Interpolate(0.5).X(); !FloatEqualThreshold(x, 1.5, 1e-2) {
		t.Errorf("Interpolate(0.5).X() = %f, expected 1.5", x)
	}
}

func TestBezierSplineLengthMap3D_Panics(t *testing.T) {
	good := [][]Vec3{{{0, 0, 0}, {1, 0, 0}}}

	mustPanic := func(name string, f func()) {
		defer func() {
			if recover() == nil {
				t.Errorf("%s: expected a panic, got none", name)
			}
		}()
		f()
	}

	mustPanic("no curves", func() { NewBezierSplineLengthMap3D(10, nil) })
	mustPanic("curve without control points", func() {
		NewBezierSplineLengthMap3D(10, [][]Vec3{{{0, 0, 0}, {1, 0, 0}}, {}})
	})
	mustPanic("too few samples", func() { NewBezierSplineLengthMap3D(1, good) })
	mustPanic("zero total length", func() {
		NewBezierSplineLengthMap3D(10, [][]Vec3{{{2, 2, 2}, {2, 2, 2}}})
	})

	m := NewBezierSplineLengthMap3D(10, good)
	mustPanic("dist below 0", func() { m.Interpolate(-0.1) })
	mustPanic("dist above 1", func() { m.Interpolate(1.1) })
}
