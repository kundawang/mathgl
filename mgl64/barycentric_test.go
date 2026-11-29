// This file is generated from mgl32/barycentric_test.go; DO NOT EDIT

// Copyright 2024 The go-gl/mathgl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import "testing"

// weightsApproxEqual compares two barycentric weight quadruples componentwise
// with an absolute threshold, which is the right comparison for the zero
// weights produced on faces and edges.
func weightsApproxEqual(a, b [4]float64, threshold float64) bool {
	for i := range a {
		if Abs(a[i]-b[i]) > threshold {
			return false
		}
	}
	return true
}

func TestBarycentricTetrahedronCanonical(t *testing.T) {
	t.Parallel()

	// Tetrahedron spanned by the origin and the three unit axes.
	a := Vec3{0, 0, 0}
	b := Vec3{1, 0, 0}
	c := Vec3{0, 1, 0}
	d := Vec3{0, 0, 1}
	p := Vec3{0.2, 0.3, 0.1}

	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		t.Fatalf("BarycentricTetrahedron rejected a well-formed tetrahedron")
	}

	want := [4]float64{0.4, 0.2, 0.3, 0.1}
	if !weightsApproxEqual(weights, want, 1e-6) {
		t.Errorf("BarycentricTetrahedron() = %v, want %v", weights, want)
	}

	// The weights must form a partition of unity.
	sum := weights[0] + weights[1] + weights[2] + weights[3]
	if !FloatEqualThreshold(sum, 1, 1e-6) {
		t.Errorf("weights sum to %v, want 1", sum)
	}

	// The weighted vertex sum must reconstruct the query point.
	got := a.Mul(weights[0]).Add(b.Mul(weights[1])).Add(c.Mul(weights[2])).Add(d.Mul(weights[3]))
	if !got.ApproxEqualThreshold(p, 1e-6) {
		t.Errorf("reconstructed point %v, want %v", got, p)
	}
}

func TestBarycentricTetrahedronGeneral(t *testing.T) {
	t.Parallel()

	a := Vec3{1, 2, 3}
	b := Vec3{4, 0, 1}
	c := Vec3{2, 5, 2}
	d := Vec3{0, 1, 6}

	// Pick known weights, build the point from them and recover the weights.
	want := [4]float64{0.15, 0.35, 0.25, 0.25}
	p := InterpolateVec3Barycentric(want, a, b, c, d)

	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		t.Fatalf("BarycentricTetrahedron rejected a well-formed tetrahedron")
	}
	if !weightsApproxEqual(weights, want, 1e-5) {
		t.Errorf("BarycentricTetrahedron() = %v, want %v", weights, want)
	}

	got := InterpolateVec3Barycentric(weights, a, b, c, d)
	if !got.ApproxEqualThreshold(p, 1e-5) {
		t.Errorf("reconstructed point %v, want %v", got, p)
	}
}

func TestBarycentricTetrahedronReversedOrder(t *testing.T) {
	t.Parallel()

	// Same canonical cell with b and c swapped. The orientation flips, but the
	// weight attached to each (permuted) vertex must be unchanged.
	a := Vec3{0, 0, 0}
	b := Vec3{1, 0, 0}
	c := Vec3{0, 1, 0}
	d := Vec3{0, 0, 1}
	p := Vec3{0.2, 0.3, 0.1}

	weights, ok := BarycentricTetrahedron(p, a, c, b, d)
	if !ok {
		t.Fatalf("BarycentricTetrahedron rejected a reversed tetrahedron")
	}
	want := [4]float64{0.4, 0.3, 0.2, 0.1} // weights follow the permuted vertices
	if !weightsApproxEqual(weights, want, 1e-6) {
		t.Errorf("reversed BarycentricTetrahedron() = %v, want %v", weights, want)
	}

	// A full reverse (negative orientation) of the general tetrahedron.
	ga := Vec3{1, 2, 3}
	gb := Vec3{4, 0, 1}
	gc := Vec3{2, 5, 2}
	gd := Vec3{0, 1, 6}
	gWant := [4]float64{0.2, 0.1, 0.4, 0.3}
	gp := InterpolateVec3Barycentric(gWant, ga, gb, gc, gd)

	gWeights, ok := BarycentricTetrahedron(gp, gd, gc, gb, ga)
	if !ok {
		t.Fatalf("BarycentricTetrahedron rejected a fully reversed tetrahedron")
	}
	gPermuted := [4]float64{gWant[3], gWant[2], gWant[1], gWant[0]}
	if !weightsApproxEqual(gWeights, gPermuted, 1e-5) {
		t.Errorf("fully reversed BarycentricTetrahedron() = %v, want %v", gWeights, gPermuted)
	}
}

func TestBarycentricTetrahedronBoundaries(t *testing.T) {
	t.Parallel()

	a := Vec3{0, 0, 0}
	b := Vec3{1, 0, 0}
	c := Vec3{0, 1, 0}
	d := Vec3{0, 0, 1}

	cases := []struct {
		name string
		p    Vec3
		want [4]float64
	}{
		{"face opposite a", Vec3{0.33, 0.33, 0.34}, [4]float64{0, 0.33, 0.33, 0.34}},
		{"face opposite d", Vec3{0.25, 0.25, 0}, [4]float64{0.5, 0.25, 0.25, 0}},
		{"edge ab midpoint", Vec3{0.5, 0, 0}, [4]float64{0.5, 0.5, 0, 0}},
		{"edge cd midpoint", Vec3{0, 0.5, 0.5}, [4]float64{0, 0, 0.5, 0.5}},
		{"vertex a", a, [4]float64{1, 0, 0, 0}},
		{"vertex d", d, [4]float64{0, 0, 0, 1}},
	}

	for _, tc := range cases {
		weights, ok := BarycentricTetrahedron(tc.p, a, b, c, d)
		if !ok {
			t.Errorf("%s: BarycentricTetrahedron rejected a boundary point", tc.name)
			continue
		}
		if !weightsApproxEqual(weights, tc.want, 1e-5) {
			t.Errorf("%s: weights = %v, want %v", tc.name, weights, tc.want)
		}
		if !TetrahedronContains(tc.p, a, b, c, d) {
			t.Errorf("%s: TetrahedronContains = false, want true", tc.name)
		}
		if !BarycentricInside(weights) {
			t.Errorf("%s: BarycentricInside = false, want true", tc.name)
		}

		reconstructed := InterpolateVec3Barycentric(weights, a, b, c, d)
		if !reconstructed.ApproxEqualThreshold(tc.p, 1e-5) {
			t.Errorf("%s: reconstructed point %v, want %v", tc.name, reconstructed, tc.p)
		}
	}
}

func TestBarycentricTetrahedronDegenerate(t *testing.T) {
	t.Parallel()

	// Four coplanar vertices: zero volume.
	if _, ok := BarycentricTetrahedron(
		Vec3{0.2, 0.2, 0},
		Vec3{0, 0, 0}, Vec3{1, 0, 0}, Vec3{0, 1, 0}, Vec3{1, 1, 0},
	); ok {
		t.Error("coplanar tetrahedron should be reported as degenerate")
	}

	// Coincident vertices: zero edge length.
	if _, ok := BarycentricTetrahedron(
		Vec3{0, 0, 0},
		Vec3{1, 1, 1}, Vec3{1, 1, 1}, Vec3{1, 1, 1}, Vec3{1, 1, 1},
	); ok {
		t.Error("coincident-vertex tetrahedron should be reported as degenerate")
	}

	// Nearly degenerate: the fourth vertex is almost in the plane of the other
	// three, so the volume is far below the scale-cubed tolerance.
	if _, ok := BarycentricTetrahedron(
		Vec3{0.2, 0.3, 0},
		Vec3{0, 0, 0}, Vec3{1, 0, 0}, Vec3{0, 1, 0}, Vec3{1, 1, 1e-9},
	); ok {
		t.Error("nearly coplanar tetrahedron should be reported as degenerate")
	}

	if TetrahedronContains(
		Vec3{0.2, 0.2, 0},
		Vec3{0, 0, 0}, Vec3{1, 0, 0}, Vec3{0, 1, 0}, Vec3{1, 1, 0},
	) {
		t.Error("TetrahedronContains should be false for a degenerate cell")
	}
}

func TestBarycentricTetrahedronOutside(t *testing.T) {
	t.Parallel()

	a := Vec3{0, 0, 0}
	b := Vec3{1, 0, 0}
	c := Vec3{0, 1, 0}
	d := Vec3{0, 0, 1}
	p := Vec3{-0.2, 0.3, 0.1} // past the face opposite b

	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		t.Fatal("BarycentricTetrahedron rejected an outside query against a valid cell")
	}
	if !(weights[1] < 0) {
		t.Errorf("outside point: expected a negative weight, got %v", weights)
	}
	if BarycentricInside(weights) {
		t.Errorf("BarycentricInside = true for outside point %v", weights)
	}
	if TetrahedronContains(p, a, b, c, d) {
		t.Error("TetrahedronContains = true for an outside point")
	}

	// Affine weights remain valid outside: they still sum to one and
	// reconstruct the query point.
	sum := weights[0] + weights[1] + weights[2] + weights[3]
	if !FloatEqualThreshold(sum, 1, 1e-6) {
		t.Errorf("outside-point weights sum to %v, want 1", sum)
	}
	reconstructed := InterpolateVec3Barycentric(weights, a, b, c, d)
	if !reconstructed.ApproxEqualThreshold(p, 1e-6) {
		t.Errorf("outside point reconstructed as %v, want %v", reconstructed, p)
	}
}

func TestBarycentricTetrahedronNonFinite(t *testing.T) {
	t.Parallel()

	a := Vec3{0, 0, 0}
	b := Vec3{1, 0, 0}
	c := Vec3{0, 1, 0}
	d := Vec3{0, 0, 1}

	nonFinitePoints := []Vec3{
		{NaN, 0, 0},
		{0, InfPos, 0},
		{0, 0, InfNeg},
	}
	for _, p := range nonFinitePoints {
		if _, ok := BarycentricTetrahedron(p, a, b, c, d); ok {
			t.Errorf("non-finite point %v should be rejected", p)
		}
		if TetrahedronContains(p, a, b, c, d) {
			t.Errorf("TetrahedronContains = true for non-finite point %v", p)
		}
	}

	bad := Vec3{NaN, 1, 1}
	if _, ok := BarycentricTetrahedron(Vec3{0.1, 0.1, 0.1}, a, bad, c, d); ok {
		t.Error("non-finite vertex should be rejected")
	}
}

func TestBarycentricTetrahedronExtremePoint(t *testing.T) {
	t.Parallel()

	a := Vec3{0, 0, 0}
	b := Vec3{1, 0, 0}
	c := Vec3{0, 1, 0}
	d := Vec3{0, 0, 1}

	// A finite but extremely distant point overflows the float32 weight range.
	// The helper must return finite weights instead of NaN produced by a
	// zero-sum normalization, and the point must read as outside the cell.
	p := Vec3{1e30, 1e30, 1e30}
	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		t.Fatal("a finite query against a valid cell must not fail")
	}
	for i, w := range weights {
		if !isFinite(w) {
			t.Fatalf("weight %d is not finite: %v (weights %v)", i, w, weights)
		}
	}
	if BarycentricInside(weights) {
		t.Errorf("extreme point should be outside, weights %v", weights)
	}
	if TetrahedronContains(p, a, b, c, d) {
		t.Error("TetrahedronContains = true for an extreme outside point")
	}
}

func TestTetrahedronInterpolation(t *testing.T) {
	t.Parallel()

	a := Vec3{0, 0, 0}
	b := Vec3{1, 0, 0}
	c := Vec3{0, 1, 0}
	d := Vec3{0, 0, 1}
	p := Vec3{0.2, 0.3, 0.1}
	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		t.Fatal("BarycentricTetrahedron failed")
	}

	// Scalar interpolation: 0.4*10 + 0.2*20 + 0.3*30 + 0.1*40 == 21.
	scalar, ok := InterpolateScalarTetrahedron(p, a, b, c, d, 10, 20, 30, 40)
	if !ok {
		t.Fatal("InterpolateScalarTetrahedron returned ok == false")
	}
	if !FloatEqualThreshold(scalar, 21, 1e-6) {
		t.Errorf("InterpolateScalarTetrahedron = %v, want 21", scalar)
	}
	if want := InterpolateScalarBarycentric(weights, 10, 20, 30, 40); !FloatEqualThreshold(scalar, want, 1e-6) {
		t.Errorf("scalar interpolation %v disagrees with weight-based %v", scalar, want)
	}

	// Vec3 interpolation: using the vertices as attributes recovers p.
	v0 := Vec3{10, 0, -1}
	v1 := Vec3{20, 1, -2}
	v2 := Vec3{30, 2, -3}
	v3 := Vec3{40, 3, -4}
	vec3, ok := InterpolateVec3Tetrahedron(p, a, b, c, d, v0, v1, v2, v3)
	if !ok {
		t.Fatal("InterpolateVec3Tetrahedron returned ok == false")
	}
	wantVec3 := InterpolateVec3Barycentric(weights, v0, v1, v2, v3)
	if !vec3.ApproxEqualThreshold(wantVec3, 1e-5) {
		t.Errorf("InterpolateVec3Tetrahedron = %v, want %v", vec3, wantVec3)
	}

	// Vec4 interpolation, e.g. RGBA colors.
	c0 := Vec4{1, 0, 0, 0.25}
	c1 := Vec4{0, 1, 0, 0.5}
	c2 := Vec4{0, 0, 1, 0.75}
	c3 := Vec4{1, 1, 1, 1}
	vec4, ok := InterpolateVec4Tetrahedron(p, a, b, c, d, c0, c1, c2, c3)
	if !ok {
		t.Fatal("InterpolateVec4Tetrahedron returned ok == false")
	}
	wantVec4 := InterpolateVec4Barycentric(weights, c0, c1, c2, c3)
	for i := 0; i < 4; i++ {
		if !FloatEqualThreshold(vec4[i], wantVec4[i], 1e-6) {
			t.Errorf("InterpolateVec4Tetrahedron = %v, want %v", vec4, wantVec4)
			break
		}
	}

	// Interpolation must fail on a degenerate cell.
	if _, ok := InterpolateScalarTetrahedron(
		Vec3{0.2, 0.2, 0},
		Vec3{0, 0, 0}, Vec3{1, 0, 0}, Vec3{0, 1, 0}, Vec3{1, 1, 0},
		1, 2, 3, 4,
	); ok {
		t.Error("InterpolateScalarTetrahedron should fail on a degenerate cell")
	}
	if _, ok := InterpolateVec3Tetrahedron(
		Vec3{0.2, 0.2, 0},
		Vec3{0, 0, 0}, Vec3{1, 0, 0}, Vec3{0, 1, 0}, Vec3{1, 1, 0},
		v0, v1, v2, v3,
	); ok {
		t.Error("InterpolateVec3Tetrahedron should fail on a degenerate cell")
	}
}

func TestBarycentricInside(t *testing.T) {
	t.Parallel()

	if !BarycentricInside([4]float64{0.25, 0.25, 0.25, 0.25}) {
		t.Error("uniform weights should be inside")
	}
	if BarycentricInside([4]float64{-0.1, 0.5, 0.3, 0.3}) {
		t.Error("a negative weight should be outside")
	}
	if BarycentricInside([4]float64{1.2, 0.2, -0.2, -0.2}) {
		t.Error("a weight above one should be outside")
	}
	if BarycentricInside([4]float64{NaN, 0.5, 0.3, 0.2}) {
		t.Error("a NaN weight should be outside")
	}
	if BarycentricInside([4]float64{InfPos, 0, 0, 0}) {
		t.Error("an infinite weight should be outside")
	}
}
