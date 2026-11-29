// This file is generated from mgl32/frame_test.go; DO NOT EDIT

// Copyright 2026 The go-gl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import (
	"math"
	"math/rand"
	"testing"
)

// frameTolerance is generous enough for float32 accumulation over the
// short paths used in these tests, while still catching real errors.
const (
	frameTolerance = 1e-5 // comparisons against expected vectors
	frameOrthoTol  = 1e-6 // residual of a dot product of unit vectors
	frameUnitTol   = 1e-6 // residual of a unit-vector length
)

func assertFiniteVec3(t *testing.T, v Vec3, label string) {
	t.Helper()
	if !vec3IsFinite(v) {
		t.Errorf("%s is not finite: %v", label, v)
	}
}

// assertFrame checks the invariants every returned frame must satisfy:
// unit length, mutual orthogonality and the right-handed relation
// B = T x N.
func assertFrame(t *testing.T, i int, tn, n, b Vec3) {
	t.Helper()
	assertFiniteVec3(t, tn, "tangent")
	assertFiniteVec3(t, n, "normal")
	assertFiniteVec3(t, b, "binormal")

	if d := float64(math.Abs(float64(tn.Len() - 1))); d > frameUnitTol {
		t.Errorf("frame %d: tangent not unit length: %v (len %v)", i, tn, tn.Len())
	}
	if d := float64(math.Abs(float64(n.Len() - 1))); d > frameUnitTol {
		t.Errorf("frame %d: normal not unit length: %v (len %v)", i, n, n.Len())
	}
	if d := float64(math.Abs(float64(b.Len() - 1))); d > frameUnitTol {
		t.Errorf("frame %d: binormal not unit length: %v (len %v)", i, b, b.Len())
	}
	if d := tn.Dot(n); float64(math.Abs(float64(d))) > frameOrthoTol {
		t.Errorf("frame %d: tangent dot normal = %v, want 0", i, d)
	}
	if d := tn.Dot(b); float64(math.Abs(float64(d))) > frameOrthoTol {
		t.Errorf("frame %d: tangent dot binormal = %v, want 0", i, d)
	}
	if d := n.Dot(b); float64(math.Abs(float64(d))) > frameOrthoTol {
		t.Errorf("frame %d: normal dot binormal = %v, want 0", i, d)
	}
	if got := tn.Cross(n); !got.ApproxEqualThreshold(b, frameTolerance) {
		t.Errorf("frame %d: tangent cross normal = %v, want binormal %v", i, got, b)
	}
}

// TestParallelTransportStraightLine checks the core requirement: along a
// straight line parallel to the Z axis, every up direction stays exactly
// the initial hint, with no twist at any point.
func TestParallelTransportStraightLine(t *testing.T) {
	t.Parallel()

	points := []Vec3{
		{0, 0, 0},
		{0, 0, 1},
		{0, 0, 2},
	}
	up := Vec3{0, 1, 0}

	tangents, normals, binormals := ParallelTransportFrames(points, up)
	if len(tangents) != len(points) || len(normals) != len(points) || len(binormals) != len(points) {
		t.Fatalf("got frame counts %d/%d/%d, want %d each", len(tangents), len(normals), len(binormals), len(points))
	}

	wantTangent := Vec3{0, 0, 1}
	wantNormal := Vec3{0, 1, 0}
	wantBinormal := Vec3{-1, 0, 0} // B = T x N = +Z x +Y = -X
	for i := range points {
		assertFrame(t, i, tangents[i], normals[i], binormals[i])
		if !tangents[i].ApproxEqualThreshold(wantTangent, frameTolerance) {
			t.Errorf("frame %d: tangent = %v, want %v", i, tangents[i], wantTangent)
		}
		if !normals[i].ApproxEqualThreshold(wantNormal, frameTolerance) {
			t.Errorf("frame %d: normal = %v, want constant %v", i, normals[i], wantNormal)
		}
		if !binormals[i].ApproxEqualThreshold(wantBinormal, frameTolerance) {
			t.Errorf("frame %d: binormal = %v, want constant %v", i, binormals[i], wantBinormal)
		}
	}
}

// TestParallelTransportClosedSeam walks around a planar square loop and
// requires the frame transported across the closing seam to match the
// initial frame: parallel transport around a planar loop must return the
// same orientation it started with.
func TestParallelTransportClosedSeam(t *testing.T) {
	t.Parallel()

	points := []Vec3{
		{0, 0, 0},
		{1, 0, 0},
		{1, 1, 0},
		{0, 1, 0},
		{0, 0, 0}, // explicit duplicate endpoint: closed path
	}
	up := Vec3{0, 0, 1}

	tangents, normals, binormals := ParallelTransportFrames(points, up)
	wantCount := 4 // duplicated endpoint is removed
	if len(tangents) != wantCount || len(normals) != wantCount || len(binormals) != wantCount {
		t.Fatalf("got frame counts %d/%d/%d, want %d each", len(tangents), len(normals), len(binormals), wantCount)
	}
	for i := range tangents {
		assertFrame(t, i, tangents[i], normals[i], binormals[i])
	}

	// Transport the initial frame across the closing segment explicitly;
	// it must coincide with the frame used at the first point.
	lastTangent := points[0].Sub(points[3]).Normalize()
	seamN, seamB := transportFrame(lastTangent, tangents[0], normals[3], binormals[3])
	if !seamN.ApproxEqualThreshold(normals[0], frameTolerance) {
		t.Errorf("closing seam normal = %v, want initial normal %v", seamN, normals[0])
	}
	if !seamB.ApproxEqualThreshold(binormals[0], frameTolerance) {
		t.Errorf("closing seam binormal = %v, want initial binormal %v", seamB, binormals[0])
	}

	// On a planar loop every frame must keep the plane normal as its up.
	for i, n := range normals {
		if !n.ApproxEqualThreshold(up, frameTolerance) {
			t.Errorf("frame %d: normal = %v, want constant plane normal %v", i, n, up)
		}
	}
}

// TestParallelTransportReversal feeds a path that goes out along +X and
// comes back the same way (a 180-degree reversal with a duplicate
// non-adjacent point). No NaN may appear and the returned frames must
// remain orthonormal. The minimum rotation between antiparallel tangents
// is a 180-degree turn around the binormal (the axis perpendicular to
// both tangents): the normal, lying in the rotation plane, flips sign,
// while the binormal stays constant.
func TestParallelTransportReversal(t *testing.T) {
	t.Parallel()

	points := []Vec3{
		{0, 0, 0},
		{1, 0, 0},
		{0, 0, 0}, // backtrack: exact antiparallel tangent
		{-1, 0, 0},
	}
	up := Vec3{0, 1, 0}

	tangents, normals, binormals := ParallelTransportFrames(points, up)
	if len(tangents) != len(points) {
		t.Fatalf("got %d frames, want %d (non-adjacent duplicates are kept)", len(tangents), len(points))
	}
	for i := range tangents {
		assertFrame(t, i, tangents[i], normals[i], binormals[i])
	}

	wantNormalBefore := Vec3{0, 1, 0}
	wantNormalAfter := Vec3{0, -1, 0} // flipped by the 180-degree turn
	wantBinormal := Vec3{0, 0, 1}     // B = T x N = +X x +Y = +Z, constant through the reversal
	if !binormals[0].ApproxEqualThreshold(wantBinormal, frameTolerance) {
		t.Errorf("frame 0 binormal = %v, want %v", binormals[0], wantBinormal)
	}
	if !normals[0].ApproxEqualThreshold(wantNormalBefore, frameTolerance) {
		t.Errorf("frame 0 normal = %v, want %v", normals[0], wantNormalBefore)
	}
	if !normals[2].ApproxEqualThreshold(wantNormalAfter, frameTolerance) {
		t.Errorf("frame 2 normal = %v, want flipped %v", normals[2], wantNormalAfter)
	}
	if !binormals[2].ApproxEqualThreshold(wantBinormal, frameTolerance) {
		t.Errorf("frame 2 binormal = %v, want constant %v through the reversal", binormals[2], wantBinormal)
	}
	if !tangents[0].ApproxEqualThreshold(Vec3{1, 0, 0}, frameTolerance) {
		t.Errorf("frame 0 tangent = %v, want +X", tangents[0])
	}
	if !tangents[2].ApproxEqualThreshold(Vec3{-1, 0, 0}, frameTolerance) {
		t.Errorf("frame 2 tangent = %v, want -X", tangents[2])
	}
}

// TestParallelTransportInitialUpParallelToTangent covers the case where
// the up-hint is parallel (both same and opposite direction) to the first
// tangent. The hint cannot define a normal, so a perpendicular fallback
// must be chosen without producing NaN.
func TestParallelTransportInitialUpParallelToTangent(t *testing.T) {
	t.Parallel()

	points := []Vec3{{0, 0, 0}, {1, 0, 0}, {2, 0, 0}}

	for _, up := range []Vec3{{1, 0, 0}, {-1, 0, 0}, {0, 0, 0}} {
		tangents, normals, binormals := ParallelTransportFrames(points, up)
		if tangents == nil {
			t.Fatalf("up %v: got nil frames, want a fallback frame", up)
		}
		for i := range tangents {
			assertFrame(t, i, tangents[i], normals[i], binormals[i])
		}
		// A straight line keeps the fallback normal constant.
		if !normals[0].ApproxEqualThreshold(normals[2], frameTolerance) {
			t.Errorf("up %v: normal drifted along the straight line: %v vs %v", up, normals[0], normals[2])
		}
	}
}

// TestParallelTransportInvalidInputs checks that NaN/Inf coordinates,
// consecutive duplicate points and degenerate point lists never produce
// NaN frames and never panic.
func TestParallelTransportInvalidInputs(t *testing.T) {
	t.Parallel()

	nan := float64(math.NaN())
	inf := float64(math.Inf(1))
	cases := []struct {
		name   string
		points []Vec3
		up     Vec3
		wantN  int // expected number of returned frames
	}{
		{
			name:   "empty",
			points: nil,
			up:     Vec3{0, 1, 0},
			wantN:  0,
		},
		{
			name:   "single point",
			points: []Vec3{{1, 2, 3}},
			up:     Vec3{0, 1, 0},
			wantN:  0,
		},
		{
			name: "all duplicates",
			points: []Vec3{
				{1, 1, 1},
				{1, 1, 1},
				{1, 1, 1},
			},
			up:    Vec3{0, 1, 0},
			wantN: 0,
		},
		{
			name: "non-finite points and consecutive duplicates",
			points: []Vec3{
				{0, 0, 0},
				{nan, 1, 2},
				{inf, -inf, 0},
				{0, 0, 0}, // consecutive duplicate of the previous valid point, skipped
				{1, 0, 0},
				{1, 0, 0}, // consecutive duplicate, skipped
				{2, 0, 0},
			},
			up:    Vec3{0, 1, 0},
			wantN: 3,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tangents, normals, binormals := ParallelTransportFrames(c.points, c.up)
			if len(tangents) != c.wantN || len(normals) != c.wantN || len(binormals) != c.wantN {
				t.Fatalf("got frame counts %d/%d/%d, want %d each", len(tangents), len(normals), len(binormals), c.wantN)
			}
			for i := range tangents {
				assertFrame(t, i, tangents[i], normals[i], binormals[i])
			}
		})
	}

	// A non-finite initial up-hint falls back to the default (0, 1, 0).
	tangents, normals, _ := ParallelTransportFrames(
		[]Vec3{{0, 0, 0}, {0, 0, 1}},
		Vec3{nan, inf, 0},
	)
	if tangents == nil {
		t.Fatal("non-finite up-hint produced nil frames")
	}
	if !normals[0].ApproxEqualThreshold(Vec3{0, 1, 0}, frameTolerance) {
		t.Errorf("normal = %v, want fallback (0,1,0)", normals[0])
	}
}

// TestParallelTransportExtremeScales exercises coordinates at the float32
// range limits, where naive sqrt(x*x) normalization overflows to Inf and
// a length cast back to float32 can become Inf even though Hypot handled
// it. Every returned frame must remain finite and unit length.
func TestParallelTransportExtremeScales(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		s    float64
	}{
		{"max", math.MaxFloat64},
		{"large", 1e30},
		{"tiny", 1e-30},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			points := []Vec3{
				{0.83 * c.s, -0.60 * c.s, 0.43 * c.s},
				{0.64 * c.s, -0.25 * c.s, 0.06 * c.s},
				{0.16 * c.s, -0.49 * c.s, -0.92 * c.s},
				{0.88 * c.s, 0.16 * c.s, 0.91 * c.s},
				{-0.15 * c.s, -0.68 * c.s, 0.58 * c.s},
			}
			tangents, normals, binormals := ParallelTransportFrames(points, Vec3{0, 1, 0})
			if tangents == nil {
				t.Fatalf("scale %g: got nil frames", c.s)
			}
			for i := range tangents {
				assertFrame(t, i, tangents[i], normals[i], binormals[i])
			}
		})
	}
}

// TestParallelTransportRandomWalk runs many arbitrary polylines, including
// sharp and reversing turns, and checks the frame invariants at every
// point plus the minimum-rotation property between adjacent frames:
// transporting the previous normal must reproduce the next normal.
func TestParallelTransportRandomWalk(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(42))
	for iter := 0; iter < 200; iter++ {
		count := 2 + rng.Intn(20)
		points := make([]Vec3, count)
		for i := range points {
			points[i] = Vec3{
				rng.Float64()*2 - 1,
				rng.Float64()*2 - 1,
				rng.Float64()*2 - 1,
			}
			// Occasionally force a duplicate or exact reversal.
			if i > 0 && rng.Intn(8) == 0 {
				points[i] = points[i-1]
			}
		}

		up := Vec3{rng.Float64()*2 - 1, rng.Float64()*2 - 1, rng.Float64()*2 - 1}
		tangents, normals, binormals := ParallelTransportFrames(points, up)
		if tangents == nil {
			continue // degenerate input is allowed to yield no frames
		}
		if len(tangents) != len(normals) || len(normals) != len(binormals) {
			t.Fatalf("iter %d: mismatched frame counts", iter)
		}

		for i := range tangents {
			assertFrame(t, i, tangents[i], normals[i], binormals[i])
		}

		// Every interior frame must be exactly the minimum-rotation
		// transport of its predecessor.
		for i := 1; i < len(tangents); i++ {
			gotN, gotB := transportFrame(tangents[i-1], tangents[i], normals[i-1], binormals[i-1])
			if !gotN.ApproxEqualThreshold(normals[i], frameTolerance) {
				t.Errorf("iter %d frame %d: unexpected twist, normal %v vs transported %v", iter, i, normals[i], gotN)
			}
			if !gotB.ApproxEqualThreshold(binormals[i], frameTolerance) {
				t.Errorf("iter %d frame %d: binormal %v vs transported %v", iter, i, binormals[i], gotB)
			}
		}
	}
}
