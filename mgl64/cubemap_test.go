// This file is generated from mgl32/cubemap_test.go; DO NOT EDIT

// Copyright 2026 The go-gl/mathgl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import (
	"math"
	"testing"
)

// cubeFloatClose reports whether a and b agree to within tol. Unlike
// FloatEqualThreshold it uses a plain absolute difference, so values that are
// near zero are compared on the same terms as any other value; cube map
// coordinates sit exactly on 0 and 1 at face edges and corners.
func cubeFloatClose(a, b, tol float64) bool {
	return Abs(a-b) <= tol
}

func cubeVec2Close(a, b Vec2, tol float64) bool {
	return cubeFloatClose(a[0], b[0], tol) && cubeFloatClose(a[1], b[1], tol)
}

func cubeVec3Close(a, b Vec3, tol float64) bool {
	return cubeFloatClose(a[0], b[0], tol) &&
		cubeFloatClose(a[1], b[1], tol) &&
		cubeFloatClose(a[2], b[2], tol)
}

// TestCubeFaceAxisCenters checks the price of admission: the outward axis of
// every face lands at the face centre, and the centre reconstructs to that
// same axis.
func TestCubeFaceAxisCenters(t *testing.T) {
	t.Parallel()

	faces := []CubeFace{
		CubeFacePosX, CubeFaceNegX,
		CubeFacePosY, CubeFaceNegY,
		CubeFacePosZ, CubeFaceNegZ,
	}
	axes := []Vec3{
		{1, 0, 0}, {-1, 0, 0},
		{0, 1, 0}, {0, -1, 0},
		{0, 0, 1}, {0, 0, -1},
	}

	for i, face := range faces {
		if !face.IsValid() {
			t.Errorf("face %d reported invalid", i)
		}
		axis := axes[i]
		if got := face.Axis(); !cubeVec3Close(got, axis, 0) {
			t.Errorf("face %v Axis() = %v, want %v", face, got, axis)
		}

		gotFace, uv, ok := DirectionToCubeFace(axis)
		if !ok {
			t.Fatalf("DirectionToCubeFace(%v) failed", axis)
		}
		if gotFace != face {
			t.Errorf("DirectionToCubeFace(%v) face = %v, want %v", axis, gotFace, face)
		}
		if !cubeVec2Close(uv, Vec2{0.5, 0.5}, 0) {
			t.Errorf("DirectionToCubeFace(%v) uv = %v, want (0.5, 0.5)", axis, uv)
		}

		dir, ok := CubeFaceToDirection(face, Vec2{0.5, 0.5})
		if !ok {
			t.Fatalf("CubeFaceToDirection(%v, centre) failed", face)
		}
		if !cubeVec3Close(dir, axis, 1e-7) {
			t.Errorf("CubeFaceToDirection(%v, centre) = %v, want %v", face, dir, axis)
		}
	}
}

// TestCubeFaceKnownCoordinates pins the per-face orientation and the image V
// axis: u grows to the right of the face image and v grows downward, with
// v = 0 on the top row. Side faces have +Y at the top; the +Y face has -Z at
// the top; the -Y face has +Z at the top.
func TestCubeFaceKnownCoordinates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		dir  Vec3
		face CubeFace
		uv   Vec2
	}{
		// +X: seen from outside, u grows towards -Z, v grows towards -Y.
		{Vec3{1, 0, 0}, CubeFacePosX, Vec2{0.5, 0.5}},
		{Vec3{2, 1, 0}, CubeFacePosX, Vec2{0.5, 0.25}},
		{Vec3{2, -1, 0}, CubeFacePosX, Vec2{0.5, 0.75}},
		{Vec3{2, 0, 1}, CubeFacePosX, Vec2{0.25, 0.5}},
		{Vec3{2, 0, -1}, CubeFacePosX, Vec2{0.75, 0.5}},

		// -X: u grows towards +Z, v grows towards -Y.
		{Vec3{-1, 0, 0}, CubeFaceNegX, Vec2{0.5, 0.5}},
		{Vec3{-2, 1, 0}, CubeFaceNegX, Vec2{0.5, 0.25}},
		{Vec3{-2, -1, 0}, CubeFaceNegX, Vec2{0.5, 0.75}},
		{Vec3{-2, 0, 1}, CubeFaceNegX, Vec2{0.75, 0.5}},
		{Vec3{-2, 0, -1}, CubeFaceNegX, Vec2{0.25, 0.5}},

		// +Y: u grows towards +X, v grows towards +Z, so the top row is -Z.
		{Vec3{0, 1, 0}, CubeFacePosY, Vec2{0.5, 0.5}},
		{Vec3{1, 2, 0}, CubeFacePosY, Vec2{0.75, 0.5}},
		{Vec3{-1, 2, 0}, CubeFacePosY, Vec2{0.25, 0.5}},
		{Vec3{0, 2, 1}, CubeFacePosY, Vec2{0.5, 0.75}},
		{Vec3{0, 2, -1}, CubeFacePosY, Vec2{0.5, 0.25}},

		// -Y: u grows towards +X, v grows towards -Z, so the top row is +Z.
		{Vec3{0, -1, 0}, CubeFaceNegY, Vec2{0.5, 0.5}},
		{Vec3{1, -2, 0}, CubeFaceNegY, Vec2{0.75, 0.5}},
		{Vec3{-1, -2, 0}, CubeFaceNegY, Vec2{0.25, 0.5}},
		{Vec3{0, -2, 1}, CubeFaceNegY, Vec2{0.5, 0.25}},
		{Vec3{0, -2, -1}, CubeFaceNegY, Vec2{0.5, 0.75}},

		// +Z: u grows towards +X, v grows towards -Y.
		{Vec3{0, 0, 1}, CubeFacePosZ, Vec2{0.5, 0.5}},
		{Vec3{1, 0, 2}, CubeFacePosZ, Vec2{0.75, 0.5}},
		{Vec3{-1, 0, 2}, CubeFacePosZ, Vec2{0.25, 0.5}},
		{Vec3{0, 1, 2}, CubeFacePosZ, Vec2{0.5, 0.25}},
		{Vec3{0, -1, 2}, CubeFacePosZ, Vec2{0.5, 0.75}},

		// -Z: u grows towards -X, v grows towards -Y.
		{Vec3{0, 0, -1}, CubeFaceNegZ, Vec2{0.5, 0.5}},
		{Vec3{1, 0, -2}, CubeFaceNegZ, Vec2{0.25, 0.5}},
		{Vec3{-1, 0, -2}, CubeFaceNegZ, Vec2{0.75, 0.5}},
		{Vec3{0, 1, -2}, CubeFaceNegZ, Vec2{0.5, 0.25}},
		{Vec3{0, -1, -2}, CubeFaceNegZ, Vec2{0.5, 0.75}},
	}

	for _, tc := range tests {
		face, uv, ok := DirectionToCubeFace(tc.dir)
		if !ok {
			t.Errorf("DirectionToCubeFace(%v) failed", tc.dir)
			continue
		}
		if face != tc.face {
			t.Errorf("DirectionToCubeFace(%v) face = %v, want %v", tc.dir, face, tc.face)
		}
		if !cubeVec2Close(uv, tc.uv, 1e-6) {
			t.Errorf("DirectionToCubeFace(%v) uv = %v, want %v", tc.dir, uv, tc.uv)
		}

		// The reconstructed direction is exactly the input direction, before
		// any normalization question arises.
		want := tc.dir.Normalize()
		got, ok := CubeFaceToDirection(face, uv)
		if !ok {
			t.Errorf("CubeFaceToDirection(%v, %v) failed", face, uv)
			continue
		}
		if !cubeVec3Close(got, want, 1e-6) {
			t.Errorf("CubeFaceToDirection(%v, %v) = %v, want %v", face, uv, got, want)
		}
	}
}

// TestCubeFaceRoundTrip feeds in axis, edge, corner and arbitrary directions
// at several magnitudes and checks that the face coordinate reconstructs the
// same direction once normalized.
func TestCubeFaceRoundTrip(t *testing.T) {
	t.Parallel()

	dirs := []Vec3{
		{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1},
		// Edges and corners (many are main-axis ties).
		{1, 1, 0}, {1, -1, 0}, {-1, 1, 0}, {-1, -1, 0},
		{1, 0, 1}, {1, 0, -1}, {-1, 0, 1}, {-1, 0, -1},
		{0, 1, 1}, {0, 1, -1}, {0, -1, 1}, {0, -1, -1},
		{1, 1, 1}, {1, 1, -1}, {1, -1, 1}, {1, -1, -1},
		{-1, 1, 1}, {-1, 1, -1}, {-1, -1, 1}, {-1, -1, -1},
		// Skewed directions.
		{3, -2, 1}, {-0.1, 0.7, 0.2}, {0.3, 0.3, -0.4}, {2, 2, -3},
	}

	scales := []float64{1, 7, 0.001}

	for _, base := range dirs {
		want := base.Normalize()
		for _, s := range scales {
			dir := base.Mul(s)

			face, uv, ok := DirectionToCubeFace(dir)
			if !ok {
				t.Errorf("DirectionToCubeFace(%v*%v) failed", base, s)
				continue
			}
			if !face.IsValid() {
				t.Errorf("DirectionToCubeFace(%v*%v) returned invalid face %v", base, s, face)
			}
			if uv[0] < 0 || uv[0] > 1 || uv[1] < 0 || uv[1] > 1 {
				t.Errorf("DirectionToCubeFace(%v*%v) uv %v outside [0,1]", base, s, uv)
			}

			got, ok := CubeFaceToDirection(face, uv)
			if !ok {
				t.Errorf("CubeFaceToDirection(%v, %v) failed", face, uv)
				continue
			}
			if !cubeVec3Close(got, want, 2e-6) {
				t.Errorf("round trip %v*%v via %v %v = %v, want %v",
					base, s, face, uv, got, want)
			}
			// normalize(dir) and normalize(-dir) differ; the sign must be
			// preserved, not dropped.
			if got.Dot(want) <= 0 {
				t.Errorf("round trip %v*%v flipped the direction: got %v, want %v",
					base, s, got, want)
			}
		}
	}
}

// TestCubeFaceTiesAndBoundaries checks exact main-axis ties and face edges.
// Every tied face contains the direction, so the returned coordinates must
// reconstruct it. The tie-break precedence is X, then Y, then Z, which keeps
// the choice deterministic and away from unrelated faces.
func TestCubeFaceTiesAndBoundaries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		dir  Vec3
		face CubeFace
		uv   Vec2
	}{
		// Two-way ties.
		{Vec3{1, 1, 0}, CubeFacePosX, Vec2{0.5, 0}},
		{Vec3{1, 0, 1}, CubeFacePosX, Vec2{0, 0.5}},
		{Vec3{0, 1, 1}, CubeFacePosY, Vec2{0.5, 1}},
		{Vec3{-1, -1, 0}, CubeFaceNegX, Vec2{0.5, 1}},
		{Vec3{-1, 0, -1}, CubeFaceNegX, Vec2{0, 0.5}},
		{Vec3{0, -1, -1}, CubeFaceNegY, Vec2{0.5, 1}},
		// Three-way ties (cube corners).
		{Vec3{1, 1, 1}, CubeFacePosX, Vec2{0, 0}},
		{Vec3{1, 1, -1}, CubeFacePosX, Vec2{1, 0}},
		{Vec3{1, -1, 1}, CubeFacePosX, Vec2{0, 1}},
		{Vec3{1, -1, -1}, CubeFacePosX, Vec2{1, 1}},
	}

	for _, tc := range tests {
		face, uv, ok := DirectionToCubeFace(tc.dir)
		if !ok {
			t.Errorf("DirectionToCubeFace(%v) failed", tc.dir)
			continue
		}
		if face != tc.face {
			t.Errorf("DirectionToCubeFace(%v) face = %v, want %v", tc.dir, face, tc.face)
		}
		if !cubeVec2Close(uv, tc.uv, 0) {
			t.Errorf("DirectionToCubeFace(%v) uv = %v, want %v", tc.dir, uv, tc.uv)
		}

		// The chosen face must actually contain the direction: its axis must
		// not point away from it.
		if face.Axis().Dot(tc.dir) <= 0 {
			t.Errorf("DirectionToCubeFace(%v) chose face %v whose axis %v points away",
				tc.dir, face, face.Axis())
		}

		got, ok := CubeFaceToDirection(face, uv)
		if !ok {
			t.Errorf("CubeFaceToDirection(%v, %v) failed", face, uv)
			continue
		}
		if !cubeVec3Close(got, tc.dir.Normalize(), 1e-6) {
			t.Errorf("corner %v via %v %v = %v, want %v",
				tc.dir, face, uv, got, tc.dir.Normalize())
		}
	}
}

// TestCubeFaceSeamContinuity walks directions across the +X/+Z seam. The face
// index and u jump at the seam (the two faces meet along +X's u = 0 edge and
// +Z's u = 1 edge), but the reconstructed world direction must stay
// continuous and on the unit sphere.
func TestCubeFaceSeamContinuity(t *testing.T) {
	t.Parallel()

	const steps = 51
	const step = 0.002 // radians
	quarter := float64(math.Pi / 4)

	var prev Vec3
	for i := 0; i < steps; i++ {
		theta := quarter + (float64(i)-float64(steps-1)/2)*step
		dir := Vec3{float64(math.Cos(float64(theta))), 0, float64(math.Sin(float64(theta)))}

		face, uv, ok := DirectionToCubeFace(dir)
		if !ok {
			t.Fatalf("DirectionToCubeFace(%v) failed", dir)
		}
		if face != CubeFacePosX && face != CubeFacePosZ {
			t.Fatalf("direction %v across the +X/+Z seam chose unrelated face %v", dir, face)
		}
		if theta < quarter && face != CubeFacePosX {
			t.Errorf("direction %v (theta %.4f < pi/4, i.e. x > z) chose %v, want +X", dir, theta, face)
		}
		if theta > quarter && face != CubeFacePosZ {
			t.Errorf("direction %v (theta %.4f > pi/4, i.e. z > x) chose %v, want +Z", dir, theta, face)
		}
		// The directions stay on the equator, so v is the same on both sides
		// of the seam.
		if !cubeFloatClose(uv[1], 0.5, 1e-6) {
			t.Errorf("direction %v on the equator has v = %v, want 0.5", dir, uv[1])
		}

		got, ok := CubeFaceToDirection(face, uv)
		if !ok {
			t.Fatalf("CubeFaceToDirection(%v, %v) failed", face, uv)
		}
		if !cubeVec3Close(got, dir, 1e-5) {
			t.Errorf("direction %v via %v %v = %v", dir, face, uv, got)
		}

		if i > 0 {
			// Adjacent samples are one step apart on the unit circle; the
			// reconstructed directions must not jump by more than that.
			if d := got.Sub(prev).Len(); d > 2*step {
				t.Errorf("seam jump between samples: reconstructed directions differ by %v (step %v)", d, step)
			}
		}
		prev = got
	}
}

// TestCubeFaceSharedEdges checks the seam in both directions. Every edge of
// every face is shared with exactly one neighbouring face, and a point on the
// shared edge must decode to the same world direction from either side. This
// is the property that keeps bilinear filtering at the seam continuous and
// prevents a boundary coordinate from being attributed to the wrong face.
func TestCubeFaceSharedEdges(t *testing.T) {
	t.Parallel()

	faces := []CubeFace{
		CubeFacePosX, CubeFaceNegX,
		CubeFacePosY, CubeFaceNegY,
		CubeFacePosZ, CubeFaceNegZ,
	}

	// Midpoints and near-corner points along the four edges of each face.
	edgeParams := []float64{0, 0.25, 0.5, 0.75, 1}

	for _, face := range faces {
		for _, p := range edgeParams {
			edges := []Vec2{
				{0, p}, // left edge
				{1, p}, // right edge
				{p, 0}, // top edge
				{p, 1}, // bottom edge
			}
			for _, uv := range edges {
				dir, ok := CubeFaceToDirection(face, uv)
				if !ok {
					t.Fatalf("CubeFaceToDirection(%v, %v) failed on a shared edge", face, uv)
				}

				// The axis with the largest component must be the face's own
				// axis (or a tie): the reconstructed point lies on the plane
				// of this face, not inside another face.
				if face.Axis().Dot(dir) <= 0 {
					t.Errorf("edge point %v of %v decoded to %v, which points away from the face",
						uv, face, dir)
				}

				// Re-encoding that direction must decode back to the same
				// direction. On a shared edge the direction is an exact tie
				// between two main axes, so the tie-break may attribute it to
				// either of the two touching faces; both must contain it.
				gotFace, gotUV, ok := DirectionToCubeFace(dir)
				if !ok {
					t.Fatalf("DirectionToCubeFace(%v) failed on an edge direction", dir)
				}
				if gotFace.Axis().Dot(dir) <= 0 {
					t.Errorf("edge point %v of %v re-encoded to face %v, which does not contain %v",
						uv, face, gotFace, dir)
				}
				if gotFace != face {
					// A different face is only acceptable when the direction
					// is a tie among the main axes, i.e. two |components|
					// are equal and maximal.
					ax, ay, az := Abs(dir[0]), Abs(dir[1]), Abs(dir[2])
					ma := ax
					if ay > ma {
						ma = ay
					}
					if az > ma {
						ma = az
					}
					ties := 0
					for _, c := range [3]float64{ax, ay, az} {
						if cubeFloatClose(c, ma, 1e-6) {
							ties++
						}
					}
					if ties < 2 {
						t.Errorf("edge point %v of %v re-encoded to non-tied face %v for direction %v",
							uv, face, gotFace, dir)
					}
				}
				back, ok := CubeFaceToDirection(gotFace, gotUV)
				if !ok {
					t.Fatalf("CubeFaceToDirection(%v, %v) failed on re-encoding", gotFace, gotUV)
				}
				if !cubeVec3Close(back, dir, 1e-6) {
					t.Errorf("edge point %v of %v decodes to %v then %v", uv, face, dir, back)
				}
			}
		}
	}

	// Two concrete points on the +X/+Z seam decode identically from either
	// face: +X's left edge u = 0 is +Z's right edge u = 1.
	fromX, okX := CubeFaceToDirection(CubeFacePosX, Vec2{0, 0.5})
	fromZ, okZ := CubeFaceToDirection(CubeFacePosZ, Vec2{1, 0.5})
	if !okX || !okZ {
		t.Fatal("seam edge decode failed")
	}
	if !cubeVec3Close(fromX, fromZ, 1e-7) {
		t.Errorf("+X u=0 gives %v but +Z u=1 gives %v", fromX, fromZ)
	}
}

// TestCubeFaceNonUnitAndSign checks scale invariance and that negation flips
// to the opposite face while keeping the same in-face coordinate magnitudes.
func TestCubeFaceNonUnitAndSign(t *testing.T) {
	t.Parallel()

	dirs := []Vec3{
		{1, 0, 0}, {0, 1, 0}, {0, 0, 1},
		{2, -3, 0.5}, {-0.25, 0.5, 0.75}, {1, 1, 1}, {0, 0.2, -0.9},
	}
	scales := []float64{0.0001, 0.5, 3, 1000}

	opposite := map[CubeFace]CubeFace{
		CubeFacePosX: CubeFaceNegX, CubeFaceNegX: CubeFacePosX,
		CubeFacePosY: CubeFaceNegY, CubeFaceNegY: CubeFacePosY,
		CubeFacePosZ: CubeFaceNegZ, CubeFaceNegZ: CubeFacePosZ,
	}

	for _, base := range dirs {
		face, uv, ok := DirectionToCubeFace(base)
		if !ok {
			t.Fatalf("DirectionToCubeFace(%v) failed", base)
		}

		for _, s := range scales {
			f2, uv2, ok := DirectionToCubeFace(base.Mul(s))
			if !ok {
				t.Errorf("DirectionToCubeFace(%v*%v) failed", base, s)
				continue
			}
			if f2 != face {
				t.Errorf("scaling %v by %v changed face from %v to %v", base, s, face, f2)
			}
			if !cubeVec2Close(uv2, uv, 1e-6) {
				t.Errorf("scaling %v by %v changed uv from %v to %v", base, s, uv, uv2)
			}

			f3, _, ok := DirectionToCubeFace(base.Mul(-s))
			if !ok {
				t.Errorf("DirectionToCubeFace(-%v*%v) failed", base, s)
				continue
			}
			if f3 != opposite[face] {
				t.Errorf("negating %v*%v gave face %v, want opposite %v",
					base, s, f3, opposite[face])
			}
		}
	}
}

// TestCubeFaceInvalidInput checks the documented failure cases: the zero
// vector, non-finite components and out-of-range reconstruction inputs.
func TestCubeFaceInvalidInput(t *testing.T) {
	t.Parallel()

	badDirs := []Vec3{
		{0, 0, 0},
		{NaN, 0, 1},
		{0, InfPos, 0},
		{0, 0, InfNeg},
		{-InfPos, 0.5, 0.5},
	}
	for _, dir := range badDirs {
		face, uv, ok := DirectionToCubeFace(dir)
		if ok {
			t.Errorf("DirectionToCubeFace(%v) = (%v, %v, true), want failure", dir, face, uv)
		}
		if face.IsValid() {
			t.Errorf("DirectionToCubeFace(%v) returned valid face %v alongside ok == false", dir, face)
		}
		if uv != (Vec2{}) {
			t.Errorf("DirectionToCubeFace(%v) returned uv %v alongside ok == false", dir, uv)
		}
	}

	badFaces := []CubeFace{CubeFace(-1), CubeFace(6), CubeFace(100)}
	for _, face := range badFaces {
		if dir, ok := CubeFaceToDirection(face, Vec2{0.5, 0.5}); ok {
			t.Errorf("CubeFaceToDirection(%v, centre) = (%v, true), want failure", face, dir)
		}
	}

	badUVs := []Vec2{
		{-0.001, 0.5},
		{1.001, 0.5},
		{0.5, -1e-6},
		{0.5, 1 + 1e-6},
		{NaN, 0.5},
		{0.5, InfPos},
		{InfNeg, InfPos},
	}
	for _, uv := range badUVs {
		if dir, ok := CubeFaceToDirection(CubeFacePosX, uv); ok {
			t.Errorf("CubeFaceToDirection(+X, %v) = (%v, true), want failure", uv, dir)
		}
	}

	// Exactly on the boundary is valid, not an error.
	for _, uv := range []Vec2{{0, 0}, {1, 1}, {0, 1}, {1, 0}} {
		if _, ok := CubeFaceToDirection(CubeFaceNegZ, uv); !ok {
			t.Errorf("CubeFaceToDirection(-Z, %v) failed at a face corner", uv)
		}
	}
}

// TestCubeFaceStringAndIsValid covers the small face helpers.
func TestCubeFaceStringAndIsValid(t *testing.T) {
	t.Parallel()

	want := map[CubeFace]string{
		CubeFacePosX: "+X", CubeFaceNegX: "-X",
		CubeFacePosY: "+Y", CubeFaceNegY: "-Y",
		CubeFacePosZ: "+Z", CubeFaceNegZ: "-Z",
	}
	for face, s := range want {
		if !face.IsValid() {
			t.Errorf("%v reported invalid", face)
		}
		if got := face.String(); got != s {
			t.Errorf("CubeFace(%d).String() = %q, want %q", int(face), got, s)
		}
	}

	for _, face := range []CubeFace{-1, 6, 99} {
		if face.IsValid() {
			t.Errorf("CubeFace(%d).IsValid() = true, want false", int(face))
		}
		if face.Axis() != (Vec3{}) {
			t.Errorf("CubeFace(%d).Axis() = %v, want zero vector", int(face), face.Axis())
		}
	}
}

// TestCubeFaceAllFacesReachable samples a Fibonacci sphere and checks that all
// six faces are produced and that every sample round-trips.
func TestCubeFaceAllFacesReachable(t *testing.T) {
	t.Parallel()

	const n = 4096
	seen := [6]bool{}

	for i := 0; i < n; i++ {
		// Deterministic, near-uniform directions.
		z := 1 - 2*(float64(i)+0.5)/n
		r := float64(math.Sqrt(math.Max(0, 1-float64(z*z))))
		phi := float64(i) * 2.399963229728653
		dir := Vec3{r * float64(math.Cos(float64(phi))), r * float64(math.Sin(float64(phi))), z}

		face, uv, ok := DirectionToCubeFace(dir)
		if !ok {
			t.Fatalf("DirectionToCubeFace(%v) failed", dir)
		}
		seen[face] = true

		got, ok := CubeFaceToDirection(face, uv)
		if !ok {
			t.Fatalf("CubeFaceToDirection(%v, %v) failed", face, uv)
		}
		if !cubeVec3Close(got, dir, 2e-6) {
			t.Fatalf("round trip of %v via %v %v = %v", dir, face, uv, got)
		}
	}

	for face := CubeFace(0); face < 6; face++ {
		if !seen[face] {
			t.Errorf("face %v was never selected by %d sphere samples", face, n)
		}
	}
}
