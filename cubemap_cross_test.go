// Copyright 2026 The go-gl/mathgl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package mathgl_test holds tests that exercise both scalar packages together.
// The mgl32 and mgl64 packages are generated from the same sources, so the
// most useful cross-check is that they produce the same results for the same
// input within a tolerance appropriate to single precision.
package mathgl_test

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/go-gl/mathgl/mgl64"
)

// cubeSampleDirs returns a deterministic spread of directions that lands on
// every face, on several edges and corners, and inside the faces.
func cubeSampleDirs() [][3]float64 {
	dirs := [][3]float64{
		{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1},
		{1, 1, 0}, {1, 0, -1}, {0, -1, 1}, {-1, 1, 1}, {1, -1, -1},
		{3, -2, 1}, {-0.1, 0.7, 0.2}, {0.3, 0.3, -0.4}, {2, 2, -3},
	}
	for i := 0; i < 64; i++ {
		z := 1 - 2*(float64(i)+0.5)/64
		r := math.Sqrt(math.Max(0, 1-z*z))
		phi := float64(i) * 2.399963229728653
		dirs = append(dirs, [3]float64{r * math.Cos(phi), r * math.Sin(phi), z})
	}
	return dirs
}

// TestCubeFaceCrossPrecision checks that mgl32 and mgl64 select the same face
// and nearly identical coordinates and reconstructed directions.
func TestCubeFaceCrossPrecision(t *testing.T) {
	t.Parallel()

	for _, d := range cubeSampleDirs() {
		d32 := mgl32.Vec3{float32(d[0]), float32(d[1]), float32(d[2])}
		d64 := mgl64.Vec3{d[0], d[1], d[2]}

		f32, uv32, ok32 := mgl32.DirectionToCubeFace(d32)
		f64, uv64, ok64 := mgl64.DirectionToCubeFace(d64)
		if ok32 != ok64 {
			t.Fatalf("direction %v: ok differs, mgl32 %v mgl64 %v", d, ok32, ok64)
		}
		if !ok32 {
			continue
		}
		if int(f32) != int(f64) {
			t.Errorf("direction %v: face differs, mgl32 %v mgl64 %v", d, f32, f64)
		}
		if math.Abs(float64(uv32[0]-float32(uv64[0]))) > 1e-6 ||
			math.Abs(float64(uv32[1]-float32(uv64[1]))) > 1e-6 {
			t.Errorf("direction %v: uv differs, mgl32 %v mgl64 %v", d, uv32, uv64)
		}

		r32, ok32 := mgl32.CubeFaceToDirection(f32, uv32)
		r64, ok64 := mgl64.CubeFaceToDirection(f64, uv64)
		if !ok32 || !ok64 {
			t.Fatalf("direction %v: reconstruction failed", d)
		}
		diff := math.Abs(float64(r32[0])-r64[0]) +
			math.Abs(float64(r32[1])-r64[1]) +
			math.Abs(float64(r32[2])-r64[2])
		if diff > 1e-6 {
			t.Errorf("direction %v: reconstructed direction differs by %v (mgl32 %v, mgl64 %v)",
				d, diff, r32, r64)
		}
	}
}

// TestCubeFaceCrossNames checks that the six face constants and their strings
// line up between the packages.
func TestCubeFaceCrossNames(t *testing.T) {
	t.Parallel()

	names32 := []mgl32.CubeFace{
		mgl32.CubeFacePosX, mgl32.CubeFaceNegX,
		mgl32.CubeFacePosY, mgl32.CubeFaceNegY,
		mgl32.CubeFacePosZ, mgl32.CubeFaceNegZ,
	}
	names64 := []mgl64.CubeFace{
		mgl64.CubeFacePosX, mgl64.CubeFaceNegX,
		mgl64.CubeFacePosY, mgl64.CubeFaceNegY,
		mgl64.CubeFacePosZ, mgl64.CubeFaceNegZ,
	}

	for i := range names32 {
		if int(names32[i]) != i || int(names64[i]) != i {
			t.Errorf("face %d has value mgl32 %d mgl64 %d", i, int(names32[i]), int(names64[i]))
		}
		if names32[i].String() != names64[i].String() {
			t.Errorf("face %d string differs: mgl32 %q mgl64 %q",
				i, names32[i].String(), names64[i].String())
		}
		a32 := names32[i].Axis()
		a64 := names64[i].Axis()
		if float64(a32[0]) != a64[0] || float64(a32[1]) != a64[1] || float64(a32[2]) != a64[2] {
			t.Errorf("face %d axis differs: mgl32 %v mgl64 %v", i, a32, a64)
		}
	}
}
