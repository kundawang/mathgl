// This file is generated from mgl32/project_test.go; DO NOT EDIT

// Copyright 2014 The go-gl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import (
	"math"
	"testing"
)

func TestProject(t *testing.T) {
	t.Parallel()

	obj := Vec3{1002, 960, 0}
	modelview := Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 203, 1, 0, 1}
	projection := Mat4{0.0013020833721384406, 0, 0, 0, -0, -0.0020833334419876337, -0, -0, -0, -0, -1, -0, -1, 1, 0, 1}
	initialX, initialY, width, height := 0, 0, 1536, 960
	win := Project(obj, modelview, projection, initialX, initialY, width, height)
	answer := Vec3{1205.0000359117985, -1.0000501200556755, 0.5} // From glu.Project()

	if !win.ApproxEqualThreshold(answer, 1e-4) {
		t.Errorf("Project does something weird, differs from expected by of %v", win.Sub(answer).Len())
	}

	objr, err := UnProject(win, modelview, projection, initialX, initialY, width, height)
	if err != nil {
		t.Errorf("UnProject returned error: %v", err)
	}
	if !objr.ApproxEqualThreshold(obj, 1e-4) {
		t.Errorf("UnProject(%v) != %v (got %v)", win, obj, objr)
	}
}

// Test from
// http://stackoverflow.com/questions/38471708/opengl-glm-project-method-giving-unexpected-results
func TestProjectNonOneW(t *testing.T) {
	t.Parallel()

	obj := Vec3{5, 0, 0}

	projection := Perspective(
		DegToRad(45), // Field of view (45 degrees).
		800.0/600.0,  // Aspect ratio.
		0.1,          // Near Z at 0.1.
		10)           // Far Z at 10.
	camera := LookAtV(
		Vec3{0, 0.1, 10}, // Camera out on Z and slightly above.
		Vec3{0, 0, 0},    // Looking at the origin.
		Vec3{0, 1, 0})    // Up is positive Y.
	model := Ident4()               // Simple model matrix, to avoid confusion.
	modelView := camera.Mul4(model) // The model-view matrix (== camera, here).

	win := Project(obj, modelView, projection, 0, 0, 800, 600)

	t.Logf("Test:   (%v, %v, %v)", win[0], win[1], win[2])

	answer := Vec3{762.114, 300, 1} // verified with glm

	if !win.ApproxEqualThreshold(answer, 1e-4) {
		t.Errorf("Project does not properly do perspective division, differs from expected by %v", win.Sub(answer).Len())
	}
}

func TestUnprojectSingular(t *testing.T) {
	if _, err := UnProject(Vec3{}, Mat4{}, Mat4{}, 0, 0, 2048, 1152); err == nil {
		t.Errorf("Did not get error from UnProject on singular matrix")
	} else {
		t.Logf("Successfully got error on UnProject: %v", err)
	}
}

func TestLookAtV(t *testing.T) {
	// http://www.euclideanspace.com/maths/algebra/matrix/transforms/examples/index.htm

	tests := []struct {
		Description     string
		Eye, Center, Up Vec3
		Expected        Mat4
	}{
		{
			"forward",
			Vec3{0, 0, 0},
			Vec3{0, 0, -1},
			Vec3{0, 1, 0},
			Ident4(),
		},
		{
			"heading 90 degree",
			Vec3{0, 0, 0},
			Vec3{1, 0, 0},
			Vec3{0, 1, 0},
			Mat4{
				0, 0, -1, 0,
				0, 1, 0, 0,
				1, 0, 0, 0,
				0, 0, 0, 1,
			},
		},
		{
			"heading 180 degree",
			Vec3{0, 0, 0},
			Vec3{0, 0, 1},
			Vec3{0, 1, 0},
			Mat4{
				-1, 0, 0, 0,
				0, 1, 0, 0,
				0, 0, -1, 0,
				0, 0, 0, 1,
			},
		},
		{
			"attitude 90 degree",
			Vec3{0, 0, 0},
			Vec3{0, 0, -1},
			Vec3{1, 0, 0},
			Mat4{
				0, 1, 0, 0,
				-1, 0, 0, 0,
				0, 0, 1, 0,
				0, 0, 0, 1,
			},
		},
		{
			"bank 90 degree",
			Vec3{0, 0, 0},
			Vec3{0, -1, 0},
			Vec3{0, 0, -1},
			Mat4{
				1, 0, 0, 0,
				0, 0, 1, 0,
				0, -1, 0, 0,
				0, 0, 0, 1,
			},
		},
	}

	threshold := float64(math.Pow(10, -2))
	for _, c := range tests {
		if r := LookAtV(c.Eye, c.Center, c.Up); !r.ApproxEqualThreshold(c.Expected, threshold) {
			t.Errorf("%v failed: LookAtV(%v, %v, %v) != %v (got %v)", c.Description, c.Eye, c.Center, c.Up, c.Expected, r)
		}

		if r := LookAt(c.Eye[0], c.Eye[1], c.Eye[2], c.Center[0], c.Center[1], c.Center[2], c.Up[0], c.Up[1], c.Up[2]); !r.ApproxEqualThreshold(c.Expected, threshold) {
			t.Errorf("%v failed: LookAt(%v, %v, %v) != %v (got %v)", c.Description, c.Eye, c.Center, c.Up, c.Expected, r)
		}
	}
}

func TestOrtho(t *testing.T) {
	tests := []struct {
		Left, Right,
		Bottom, Top,
		Near, Far float64
		Expected Mat4
	}{
		{
			-1.0, 1.0, -1.0, 1.0, 1.0, -1.0,
			Ident4(),
		}, {
			-10.0, 10.0, -10.0, 10.0, 0.0, 100.0,
			Mat4{0.1, 0.0, 0.0, 0.0, 0.0, 0.1, 0.0, 0.0, 0.0, 0.0, -0.02, 0.0, 0.0, 0.0, -1.0, 1.0},
		}, {
			0.0, 10.0, 0.0, 10.0, 0.0, 100.0,
			Mat4{0.2, 0.0, 0.0, 0.0, 0.0, 0.2, 0.0, 0.0, 0.0, 0.0, -0.02, 0.0, -1.0, -1.0, -1.0, 1.0},
		},
	}

	for _, c := range tests {
		if r := Ortho(c.Left, c.Right, c.Bottom, c.Top, c.Near, c.Far); !r.ApproxEqualThreshold(c.Expected, 1e-4) {
			t.Errorf("Ortho(%v, %v, %v, %v, %v, %v) != %v (got %v)", c.Left, c.Right, c.Bottom, c.Top, c.Near, c.Far, c.Expected, r)
		}
	}
}

func TestOrtho2D(t *testing.T) {
	tests := []struct {
		Left, Right,
		Bottom, Top float64
		Expected Mat4
	}{
		{
			-1.0, 1.0, -1.0, 1.0,
			Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, -1, 0, 0, 0, 0, 1},
		}, {
			-10.0, 10.0, -10.0, 10.0,
			Mat4{0.1, 0.0, 0.0, 0.0, 0.0, 0.1, 0.0, 0.0, 0.0, 0.0, -1.0, 0.0, 0.0, 0.0, 0.0, 1.0},
		}, {
			0.0, 10.0, 0.0, 10.0,
			Mat4{0.2, 0.0, 0.0, 0.0, 0.0, 0.2, 0.0, 0.0, 0.0, 0.0, -1.0, 0.0, -1.0, -1.0, 0.0, 1.0},
		},
	}

	for _, c := range tests {
		if r := Ortho2D(c.Left, c.Right, c.Bottom, c.Top); !r.ApproxEqualThreshold(c.Expected, 1e-4) {
			t.Errorf("Ortho2D(%v, %v, %v, %v) != %v (got %v)", c.Left, c.Right, c.Bottom, c.Top, c.Expected, r)
		}
	}
}

func TestPerspective(t *testing.T) {
	tests := []struct {
		Fovy, Aspect,
		Near, Far float64
		Expected Mat4
	}{
		{
			DegToRad(450.0), 1.0, -1.0, 1.0,
			Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, -1, 0, 0, 1, 0},
		}, {
			DegToRad(45.0), 4.0 / 3.0, 0.1, 100.0,
			Mat4{1.810660, 0.0, 0.0, 0.0, 0.0, 2.4142134, 0.0, 0.0, 0.0, 0.0, -1.002002, -1.0, 0.0, 0.0, -0.2002002, 0.0},
		}, {
			DegToRad(90.0), 16.0 / 9.0, -1.0, 1.0,
			Mat4{0.562500, 0.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0, -0.0, -1.0, 0.0, 0.0, 1.0, 0.0},
		},
	}

	for _, c := range tests {
		if r := Perspective(c.Fovy, c.Aspect, c.Near, c.Far); !r.ApproxEqualThreshold(c.Expected, 1e-4) {
			t.Errorf("Perspective(%v, %v, %v, %v) != %v (got %v)", c.Fovy, c.Aspect, c.Near, c.Far, c.Expected, r)
		}
	}
}

func TestFrustum(t *testing.T) {
	tests := []struct {
		Left, Right,
		Bottom, Top,
		Near, Far float64
		Expected Mat4
	}{
		{
			-1.0, 1.0, -1.0, 1.0, 1.0, 2.0,
			Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, -3, -1, 0, 0, -4, 0},
		},
		// TODO: more tests
	}

	for _, c := range tests {
		if r := Frustum(c.Left, c.Right, c.Bottom, c.Top, c.Near, c.Far); !r.ApproxEqualThreshold(c.Expected, 1e-4) {
			t.Errorf("Frustum(%v, %v, %v, %v, %v, %v) != %v (got %v)", c.Left, c.Right, c.Bottom, c.Top, c.Near, c.Far, c.Expected, r)
		}
	}
}

// obliqueClip applies a projection matrix to a camera-space point and returns
// the normalized device coordinates together with the homogeneous clip-space z,
// w and whether the point survives OpenGL's near (-w <= z) clipping test.
func obliqueClip(projection Mat4, p Vec3) (ndc Vec3, clipZ, clipW float64, kept bool) {
	clip := projection.Mul4x1(p.Vec4(1))
	clipZ, clipW = clip[2], clip[3]
	if clipW != 0 {
		ndc = Vec3{clip[0] / clipW, clip[1] / clipW, clip[2] / clipW}
	}
	return ndc, clipZ, clipW, clipZ >= -clipW
}

// onPlanePoint returns a point on the plane plus a*t1+b*t2, where t1 and t2
// span the plane. The plane must be normalized.
func onPlanePoint(plane Vec4, a, b float64) Vec3 {
	n := Vec3{plane[0], plane[1], plane[2]}
	p0 := n.Mul(-plane[3])
	helper := Vec3{1, 0, 0}
	if Abs(n[0]) > 0.9 {
		helper = Vec3{0, 1, 0}
	}
	t1 := n.Cross(helper).Normalize()
	t2 := n.Cross(t1)
	return p0.Add(t1.Mul(a)).Add(t2.Mul(b))
}

// normalizedPlane scales the plane so its normal has unit length.
func normalizedPlane(plane Vec4) Vec4 {
	n := Vec3{plane[0], plane[1], plane[2]}
	return plane.Mul(1 / n.Len())
}

func TestObliqueNearClipPlaneMapsToNearPlane(t *testing.T) {
	t.Parallel()

	projections := []struct {
		name string
		proj Mat4
	}{
		{"Perspective", Perspective(DegToRad(60), 16.0/9.0, 0.1, 100)},
		{"Perspective narrow", Perspective(DegToRad(25), 1, 0.5, 40)},
		{"Perspective wide", Perspective(DegToRad(110), 4.0/3.0, 0.05, 250)},
		{"Frustum asymmetric", Frustum(-0.3, 1.1, -0.7, 0.9, 0.2, 50)},
	}

	planes := []struct {
		name  string
		plane Vec4
	}{
		{"axis aligned", Vec4{0, 0, -1, -2}},
		{"near", Vec4{0, 0, -1, -0.05}},
		{"tilted", Vec4{0.3, 0.4, -0.8, -2}},
		{"off axis", Vec4{0.2, -0.1, -1, -2.5}},
	}

	for _, pc := range projections {
		for _, pl := range planes {
			plane := normalizedPlane(pl.plane)

			skewed, err := ObliqueNearClip(pc.proj, plane)
			if err != nil {
				t.Fatalf("%v / %v: unexpected error: %v", pc.name, pl.name, err)
			}

			// Every visible point on the plane must land exactly on z_ndc = -1.
			checked := 0
			for a := float64(-4); a <= 4; a++ {
				for b := float64(-4); b <= 4; b++ {
					p := onPlanePoint(plane, a, b)
					ndc, _, w, _ := obliqueClip(skewed, p)
					if w <= 0 {
						continue // behind the camera; not part of the visible plane
					}
					checked++
					if !FloatEqualThreshold(ndc[2], -1, 1e-4) {
						t.Errorf("%v / %v: point %v on plane maps to z_ndc %v, want -1", pc.name, pl.name, p, ndc[2])
					}
				}
			}
			if checked == 0 {
				t.Errorf("%v / %v: no visible points on the plane", pc.name, pl.name)
			}
		}
	}
}

func TestObliqueNearClipClippingDirection(t *testing.T) {
	t.Parallel()

	proj := Perspective(DegToRad(60), 16.0/9.0, 0.1, 100)
	plane := Vec4{0, 0, -1, -2}

	skewed, err := ObliqueNearClip(proj, plane)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	n := Vec3{plane[0], plane[1], plane[2]}.Normalize()
	onPlane := onPlanePoint(plane, 0, 0)

	// Points between the camera and the plane (on the camera's side) are clipped;
	// points beyond the plane are kept.
	cameraSide := []float64{0.01, 0.5, 1.0, 1.5, 1.99}
	for _, d := range cameraSide {
		p := onPlane.Add(n.Mul(-d)) // move towards the camera
		_, _, w, kept := obliqueClip(skewed, p)
		if w <= 0 {
			t.Fatalf("point %v unexpectedly behind the camera (w=%v)", p, w)
		}
		if kept {
			t.Errorf("point %v (%.2f in front of the plane) was not clipped", p, d)
		}
	}
	farSide := []float64{0.01, 0.5, 1.0, 5.0}
	for _, d := range farSide {
		p := onPlane.Add(n.Mul(d)) // move away from the camera, beyond the plane
		_, _, w, kept := obliqueClip(skewed, p)
		if w <= 0 {
			t.Fatalf("point %v unexpectedly behind the camera (w=%v)", p, w)
		}
		if !kept {
			t.Errorf("point %v (%.2f beyond the plane) was incorrectly clipped", p, d)
		}
	}

	// Along the view axis the plane at z = -2 must be the new near plane: the
	// near side is clipped and the far side survives.
	for _, z := range []float64{-0.1, -1.0, -1.999} {
		_, _, w, kept := obliqueClip(skewed, Vec3{0, 0, z})
		if w <= 0 || kept {
			t.Errorf("z=%v (between camera and plane) not clipped (kept=%v, w=%v)", z, kept, w)
		}
	}
	for _, z := range []float64{-2.001, -5, -50, -99} {
		_, _, w, kept := obliqueClip(skewed, Vec3{0, 0, z})
		if w <= 0 || !kept {
			t.Errorf("z=%v (beyond plane) incorrectly clipped (kept=%v, w=%v)", z, kept, w)
		}
	}
}

func TestObliqueNearClipOrientationAndScale(t *testing.T) {
	t.Parallel()

	proj := Perspective(DegToRad(60), 16.0/9.0, 0.1, 100)
	plane := Vec4{0.3, 0.4, -0.8, -2}

	base, err := ObliqueNearClip(proj, plane)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Reversing the plane's orientation describes the same geometric plane and
	// must give the same matrix.
	reversed, err := ObliqueNearClip(proj, plane.Mul(-1))
	if err != nil {
		t.Fatalf("reversed plane: unexpected error: %v", err)
	}
	if !reversed.ApproxEqualThreshold(base, 1e-5) {
		t.Errorf("reversed orientation changed the matrix:\n%v\nvs\n%v", reversed, base)
	}

	// Scaling the plane (leaving the normal unnormalized) must not change it.
	for _, s := range []float64{0.001, 0.1, 3, 1000} {
		scaled, err := ObliqueNearClip(proj, plane.Mul(s))
		if err != nil {
			t.Fatalf("scaled plane (%v): unexpected error: %v", s, err)
		}
		if !scaled.ApproxEqualThreshold(base, 1e-4) {
			t.Errorf("scaling the plane by %v changed the matrix (max diff exceeds tolerance):\n%v\nvs\n%v", s, scaled, base)
		}
	}

	// A plane coincident with the default near plane (z = -near) must reduce to
	// the original projection.
	nearCoincident, err := ObliqueNearClip(proj, Vec4{0, 0, -1, -0.1})
	if err != nil {
		t.Fatalf("near-coincident plane: unexpected error: %v", err)
	}
	if !nearCoincident.ApproxEqualThreshold(proj, 1e-5) {
		t.Errorf("plane on the default near plane did not reproduce the original projection:\n%v\nvs\n%v", nearCoincident, proj)
	}
}

func TestObliqueNearClipPreservesXY(t *testing.T) {
	t.Parallel()

	// The oblique transform only rewrites the depth row, so the on-screen
	// position of a point must be identical to the original projection's.
	proj := Frustum(-0.3, 1.1, -0.7, 0.9, 0.2, 50)
	plane := Vec4{0.1, -0.2, -0.97, -3}

	skewed, err := ObliqueNearClip(proj, plane)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	points := []Vec3{
		{0, 0, -1}, {0.5, 0.2, -2}, {-0.2, 0.1, -4},
		{1.5, -1, -3}, {-3, 2, -5},
	}
	for _, p := range points {
		orig, _, _, _ := obliqueClip(proj, p)
		skew, _, _, _ := obliqueClip(skewed, p)
		if !FloatEqualThreshold(orig[0], skew[0], 1e-5) || !FloatEqualThreshold(orig[1], skew[1], 1e-5) {
			t.Errorf("point %v moved on screen: original xy %v, skewed xy %v", p, orig, skew)
		}
	}
}

func TestObliqueNearClipDepthOrdering(t *testing.T) {
	t.Parallel()

	proj := Perspective(DegToRad(60), 16.0/9.0, 0.1, 100)
	skewed, err := ObliqueNearClip(proj, Vec4{0, 0, -1, -2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Depth must stay monotonic along the view axis for the surviving region.
	zs := []float64{-2.001, -2.5, -5, -20, -60, -99}
	prev := float64(-2)
	for _, z := range zs {
		ndc, _, w, _ := obliqueClip(skewed, Vec3{0, 0, z})
		if w <= 0 {
			t.Fatalf("z=%v: non-positive w", z)
		}
		if ndc[2] <= prev {
			t.Errorf("depth not increasing: z=%v -> ndc z=%v, previous %v", z, ndc[2], prev)
		}
		prev = ndc[2]
	}
	if prev > 1+1e-4 {
		t.Errorf("far point depth %v exceeds +1", prev)
	}
}

func TestObliqueNearClipErrors(t *testing.T) {
	t.Parallel()

	proj := Perspective(DegToRad(60), 16.0/9.0, 0.1, 100)
	nan := float64(math.NaN())
	inf := float64(math.Inf(1))

	projectionCases := []struct {
		name string
		proj Mat4
	}{
		{"zero", Mat4{}},
		{"identity", Ident4()},
		{"orthographic", Ortho(-1, 1, -1, 1, 0.1, 100)},
		{"non-finite", Mat4{nan, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, -1, 0, 0, 1, 0}},
		{"no perspective divide", Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 1, 1}},
		{"translation term", Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, -1, -1, 5, 0, -0.2, 0}},
	}
	plane := Vec4{0, 0, -1, -2}
	for _, c := range projectionCases {
		if _, err := ObliqueNearClip(c.proj, plane); err == nil {
			t.Errorf("%v: expected an error, got nil", c.name)
		}
	}

	planeCases := []struct {
		name  string
		plane Vec4
	}{
		{"non-finite", Vec4{nan, 0, -1, -2}},
		{"zero normal", Vec4{0, 0, 0, -2}},
		{"through camera", Vec4{0, 0, -1, 0}},
		{"behind camera", Vec4{0, 0, -1, 1}},
		{"parallel to view", Vec4{1, 0, 0, -2}},
		{"nearly parallel", Vec4{1, 0, -1e-9, -2}},
		{"beyond far plane", Vec4{0, 0, -1, -150}},
	}
	for _, c := range planeCases {
		m, err := ObliqueNearClip(proj, c.plane)
		if err == nil {
			t.Errorf("%v: expected an error, got nil", c.name)
		}
		if m != (Mat4{}) {
			t.Errorf("%v: expected the zero matrix on error, got %v", c.name, m)
		}
	}

	// No input combination may leak a non-finite value into the result.
	probes := []Mat4{
		proj,
		Perspective(DegToRad(1), 1e6, 1e-6, 1e6),
		Frustum(-1e3, 1e3, -1e3, 1e3, 1e-3, 1e4),
	}
	planes := []Vec4{
		{0, 0, -1, -2}, {1e-30, 0, -1, -2}, {0, 0, -1e-3, -2},
		{1e30, 1e30, -1e30, -1e30}, {0, 0, -1, -1e-30},
		{inf, 0, -1, -2}, {0, nan, -1, -2},
	}
	for _, p := range probes {
		for _, pl := range planes {
			m, err := ObliqueNearClip(p, pl)
			if err != nil {
				continue
			}
			for _, v := range m {
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					t.Errorf("result contains non-finite value %v for projection %v plane %v", v, p, pl)
				}
			}
		}
	}
}
