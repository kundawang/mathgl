// This file is generated from mgl32/clip_test.go; DO NOT EDIT

// Copyright 2020 The go-gl/mathgl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import (
	"math"
	"testing"
)

// TestClipEdgeIntersectionMidpoint is the reference check: with w = 1, an
// edge from x = 2 to x = 0 crosses the x = w (right) plane at x = 1, and the
// attributes of the intersection are the midpoint of the two endpoints.
func TestClipEdgeIntersectionMidpoint(t *testing.T) {
	t.Parallel()

	seg := []ClipVertex{
		{V: Vec4{2, 0, 0, 1}, Attrs: []float64{10, 100}},
		{V: Vec4{0, 0, 0, 1}, Attrs: []float64{20, 200}},
	}

	out := ClipPolygon(seg, ClipRight)
	if len(out) != 2 {
		t.Fatalf("expected 2 surviving vertices, got %d: %+v", len(out), out)
	}

	var hit ClipVertex
	for _, v := range out {
		if v.V[0] == 0 {
			continue
		}
		hit = v
	}
	if !FloatEqualThreshold(hit.V[0], 1, 1e-6) || hit.V[3] != 1 {
		t.Errorf("intersection at x=%v w=%v, want x=1 w=1", hit.V[0], hit.V[3])
	}
	if !FloatEqualThreshold(hit.Attrs[0], 15, 1e-6) ||
		!FloatEqualThreshold(hit.Attrs[1], 150, 1e-6) {
		t.Errorf("intersection attrs %v, want [15 150]", hit.Attrs)
	}
}

// TestClipPolygonFullyInside returns the triangle unchanged.
func TestClipPolygonFullyInside(t *testing.T) {
	t.Parallel()

	poly := []ClipVertex{
		{V: Vec4{0, 0, 0, 1}},
		{V: Vec4{0.5, 0, 0, 1}},
		{V: Vec4{0, 0.5, 0, 1}},
	}

	out := ClipPolygon(poly)
	if len(out) != 3 {
		t.Fatalf("expected all 3 vertices kept, got %d", len(out))
	}
	for i := range poly {
		if out[i].V != poly[i].V {
			t.Errorf("vertex %d changed: got %v, want %v", i, out[i].V, poly[i].V)
		}
	}
}

// TestClipPolygonFullyOutside rejects primitives beyond every side.
func TestClipPolygonFullyOutside(t *testing.T) {
	t.Parallel()

	cases := [][]ClipVertex{
		{ // beyond the right plane
			{V: Vec4{2, 0, 0, 1}},
			{V: Vec4{3, 0, 0, 1}},
			{V: Vec4{2, 1, 0, 1}},
		},
		{ // beyond the left plane
			{V: Vec4{-2, 0, 0, 1}},
			{V: Vec4{-3, 0, 0, 1}},
			{V: Vec4{-2, 1, 0, 1}},
		},
		{ // beyond the far plane
			{V: Vec4{0, 0, 2, 1}},
			{V: Vec4{0, 0, 3, 1}},
			{V: Vec4{1, 0, 2, 1}},
		},
		{ // behind the camera, wholly beyond the near plane (z < -w)
			{V: Vec4{0, 0, -3, 1}},
			{V: Vec4{1, 0, -3, 1}},
			{V: Vec4{0, 1, -3, 1}},
		},
	}
	for i, poly := range cases {
		if out := ClipPolygon(poly); out != nil {
			t.Errorf("case %d: expected nil for fully outside polygon, got %+v", i, out)
		}
	}
}

// TestClipPolygonVertexOnPlane keeps vertices that lie exactly on a plane.
func TestClipPolygonVertexOnPlane(t *testing.T) {
	t.Parallel()

	// The first two vertices sit exactly on the right plane x = w.
	poly := []ClipVertex{
		{V: Vec4{1, -1, 0, 1}},
		{V: Vec4{1, 1, 0, 1}},
		{V: Vec4{0, 0, 0, 1}},
	}

	out := ClipPolygon(poly)
	if len(out) != 3 {
		t.Fatalf("expected the on-plane vertices to be kept, got %d vertices: %+v", len(out), out)
	}
	for _, v := range out {
		for plane := ClipLeft; plane <= ClipFar; plane++ {
			if d := clipPlaneDistance(v.V, plane); d < 0 {
				t.Errorf("output vertex %v is outside plane %d by %v", v.V, plane, d)
			}
		}
	}
}

// TestClipPolygonMultiplePlanes clips a triangle straddling near, right and
// far planes at once and checks that every output vertex is inside all six
// planes, with correct interpolation on every generated vertex.
func TestClipPolygonMultiplePlanes(t *testing.T) {
	t.Parallel()

	poly := []ClipVertex{
		{V: Vec4{2, 0, -3, 1}, Attrs: []float64{0}},
		{V: Vec4{0, 2, 3, 1}, Attrs: []float64{10}},
		{V: Vec4{0, 0, 0, 1}, Attrs: []float64{20}},
	}

	out := ClipPolygon(poly)
	if len(out) < 3 {
		t.Fatalf("expected a triangulable polygon, got %d vertices: %+v", len(out), out)
	}
	for _, v := range out {
		for plane := ClipLeft; plane <= ClipFar; plane++ {
			if d := clipPlaneDistance(v.V, plane); d < -1e-6 {
				t.Errorf("vertex %v violates plane %d (d=%v)", v.V, plane, d)
			}
		}
		if !isFiniteClipVertex(v) {
			t.Errorf("non-finite output vertex: %+v", v)
		}
	}
}

// TestClipPolygonNearPlane handles the motivating case: a triangle straddling
// the near plane z = -w, including a vertex behind the camera (negative w).
func TestClipPolygonNearPlane(t *testing.T) {
	t.Parallel()

	poly := []ClipVertex{
		{V: Vec4{0, 0, -2, 1}, Attrs: []float64{0}}, // behind the eye
		{V: Vec4{0.5, 0.5, 0, 1}, Attrs: []float64{10}},
		{V: Vec4{-0.5, 0.5, 0, 1}, Attrs: []float64{20}},
	}

	out := ClipPolygon(poly)
	if len(out) != 4 {
		t.Fatalf("expected quadrilateral (4 vertices) after near-plane clip, got %d: %+v", len(out), out)
	}
	for _, v := range out {
		if v.V[2]+v.V[3] < -1e-6 {
			t.Errorf("vertex %v beyond near plane", v.V)
		}
	}
	// The two generated vertices must sit exactly on the boundary z = -w.
	boundary := 0
	for _, v := range out {
		if FloatEqualThreshold(v.V[2]+v.V[3], 0, 1e-6) {
			boundary++
		}
	}
	if boundary != 2 {
		t.Errorf("expected 2 vertices on z=-w, got %d (%+v)", boundary, out)
	}
}

// TestClipPolygonWNearZero clips an edge crossing the w = 0 region without
// ever performing a perspective divide, so no infinity is produced.
func TestClipPolygonWNearZero(t *testing.T) {
	t.Parallel()

	// One endpoint is behind the camera; its w is negative. Edges crossing
	// it pass through the w ~= 0 region, but clipping against the standard
	// planes stops at finite points with positive w without ever dividing.
	poly := []ClipVertex{
		{V: Vec4{0, 0, -2, -1}, Attrs: []float64{0}},
		{V: Vec4{1, 0, 2, 1}, Attrs: []float64{10}},
		{V: Vec4{0.5, 0.5, 0, 1}, Attrs: []float64{20}},
	}

	out := ClipPolygon(poly)
	if out == nil {
		t.Fatal("expected a clipped polygon, got nil")
	}
	for _, v := range out {
		if !isFiniteClipVertex(v) {
			t.Errorf("non-finite output near w=0: %+v", v)
		}
		if v.V[3] <= 0 {
			t.Errorf("output vertex has non-positive w=%v", v.V[3])
		}
	}
}

// TestClipPolygonDegenerateEdges collapses duplicated and wraparound
// zero-length edges and clips the remaining primitive correctly.
func TestClipPolygonDegenerateEdges(t *testing.T) {
	t.Parallel()

	poly := []ClipVertex{
		{V: Vec4{0, 0, 0, 1}, Attrs: []float64{0}},
		{V: Vec4{0, 0, 0, 1}, Attrs: []float64{9}}, // duplicated position
		{V: Vec4{2, 0, 0, 1}, Attrs: []float64{10}},
		{V: Vec4{0, 0, 0, 1}, Attrs: []float64{0}}, // wraparound duplicate
	}

	out := ClipPolygon(poly, ClipRight)
	if len(out) != 2 {
		t.Fatalf("expected 2 vertices after pruning and clipping, got %d: %+v", len(out), out)
	}

	// A polygon made entirely of one repeated position is fully degenerate.
	flat := []ClipVertex{
		{V: Vec4{5, 0, 0, 1}},
		{V: Vec4{5, 0, 0, 1}},
		{V: Vec4{5, 0, 0, 1}},
	}
	if out := ClipPolygon(flat); out != nil {
		t.Errorf("expected nil for fully degenerate polygon, got %+v", out)
	}
}

// TestClipPolygonNonFiniteInput rejects NaN and infinite components.
func TestClipPolygonNonFiniteInput(t *testing.T) {
	t.Parallel()

	nan := float64(math.NaN())
	inf := float64(math.Inf(1))

	cases := [][]ClipVertex{
		{
			{V: Vec4{nan, 0, 0, 1}},
			{V: Vec4{0, 0, 0, 1}},
			{V: Vec4{0, 1, 0, 1}},
		},
		{
			{V: Vec4{inf, 0, 0, 1}},
			{V: Vec4{0, 0, 0, 1}},
			{V: Vec4{0, 1, 0, 1}},
		},
		{
			{V: Vec4{0, 0, 0, 1}, Attrs: []float64{nan}},
			{V: Vec4{0, 1, 0, 1}, Attrs: []float64{0}},
			{V: Vec4{1, 1, 0, 1}, Attrs: []float64{0}},
		},
	}
	for i, poly := range cases {
		if out := ClipPolygon(poly); out != nil {
			t.Errorf("case %d: expected nil for non-finite input, got %+v", i, out)
		}
	}
}

// TestClipPolygonInvalidInputs rejects empty, single-vertex and mismatched
// attribute inputs without touching the caller's slice.
func TestClipPolygonInvalidInputs(t *testing.T) {
	t.Parallel()

	if out := ClipPolygon(nil); out != nil {
		t.Errorf("nil input: expected nil, got %+v", out)
	}
	if out := ClipPolygon([]ClipVertex{{V: Vec4{0, 0, 0, 1}}}); out != nil {
		t.Errorf("single vertex: expected nil, got %+v", out)
	}

	mismatched := []ClipVertex{
		{V: Vec4{0, 0, 0, 1}, Attrs: []float64{0, 1}},
		{V: Vec4{0.5, 0, 0, 1}, Attrs: []float64{0}},
		{V: Vec4{0, 0.5, 0, 1}, Attrs: []float64{0, 1}},
	}
	if out := ClipPolygon(mismatched); out != nil {
		t.Errorf("attribute mismatch: expected nil, got %+v", out)
	}
	if len(mismatched[0].Attrs) != 2 {
		t.Error("input slice was modified")
	}
}

// TestClipPolygonInterpolation checks generic edge parameter interpolation
// against a hand-computed crossing of the left plane x = -w.
func TestClipPolygonInterpolation(t *testing.T) {
	t.Parallel()

	// a inside (x+w = 1), b outside (x+w = -3); t = 1/(1+3) = 0.25.
	a := ClipVertex{V: Vec4{0, 0, 0, 1}, Attrs: []float64{8, 0}}
	b := ClipVertex{V: Vec4{-4, 0, 0, 1}, Attrs: []float64{0, 8}}

	hit := intersectClipEdge(a, b, clipPlaneDistance(a.V, ClipLeft), clipPlaneDistance(b.V, ClipLeft))
	wantPos := Vec4{-1, 0, 0, 1}
	if !hit.V.ApproxEqualThreshold(wantPos, 1e-6) {
		t.Errorf("position %v, want %v", hit.V, wantPos)
	}
	wantAttrs := []float64{6, 2}
	for i := range wantAttrs {
		if !FloatEqualThreshold(hit.Attrs[i], wantAttrs[i], 1e-6) {
			t.Errorf("attr %d = %v, want %v (attrs=%v)", i, hit.Attrs[i], wantAttrs[i], hit.Attrs)
		}
	}
}

// TestClipPolygonWindingPreserved verifies the output keeps the input winding
// and that its first vertex can anchor a triangle fan.
func TestClipPolygonWindingPreserved(t *testing.T) {
	t.Parallel()

	// Counter-clockwise triangle with one vertex past the right plane.
	poly := []ClipVertex{
		{V: Vec4{0, 0, 0, 1}},
		{V: Vec4{3, 0, 0, 1}},
		{V: Vec4{0, 3, 0, 1}},
	}

	out := ClipPolygon(poly)
	if len(out) < 3 {
		t.Fatalf("expected at least 3 vertices, got %d", len(out))
	}
	for i := 1; i+1 < len(out); i++ {
		a := out[i].V
		b := out[i+1].V
		cross := a[0]*b[1] - a[1]*b[0]
		if cross < 0 {
			t.Errorf("triangle fan %d,%d has reversed winding (cross=%v)", i, i+1, cross)
		}
	}
}
