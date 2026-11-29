// This file is generated from mgl32/cubemap.go; DO NOT EDIT

// Copyright 2026 The go-gl/mathgl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

// CubeFace identifies one of the six faces of a cube map, in the order used by
// OpenGL's cube map targets: +X, -X, +Y, -Y, +Z, -Z. The values are zero-based
// indexes into that order, not the OpenGL enumerant values themselves.
//
// A cube map is addressed by a direction rather than by a two-dimensional
// coordinate: the direction is projected onto the face plane of the axis with
// the largest absolute component. DirectionToCubeFace performs that projection
// and CubeFaceToDirection inverts it.
//
// Each face image follows the OpenGL cube map layout. Written as (u axis,
// up direction at v = 0), where u grows to the right and v grows downward in
// the stored image, the orientation of the six faces is
//
//	face   u axis (right)   v = 0 edge (top)
//	+X     -Z               +Y
//	-X     +Z               +Y
//	+Y     +X               -Z
//	-Y     +X               +Z
//	+Z     +X               +Y
//	-Z     -X               +Y
//
// This is the standard OpenGL cube map orientation: the four side faces appear
// as seen from outside the cube with world +Y up, and the +Y and -Y faces are
// seen from above and below. The second coordinate is OpenGL's t; this package
// names it v.
type CubeFace int

// The CubeFace constants enumerate the six cube map faces in OpenGL target
// order.
const (
	CubeFacePosX CubeFace = iota
	CubeFaceNegX
	CubeFacePosY
	CubeFaceNegY
	CubeFacePosZ
	CubeFaceNegZ
)

// String returns the face's outward axis in signed form, such as "+X", or
// "CubeFace(invalid)" if f is outside the six valid faces.
func (f CubeFace) String() string {
	switch f {
	case CubeFacePosX:
		return "+X"
	case CubeFaceNegX:
		return "-X"
	case CubeFacePosY:
		return "+Y"
	case CubeFaceNegY:
		return "-Y"
	case CubeFacePosZ:
		return "+Z"
	case CubeFaceNegZ:
		return "-Z"
	default:
		return "CubeFace(invalid)"
	}
}

// IsValid reports whether f is one of the six cube map faces.
func (f CubeFace) IsValid() bool {
	return f >= CubeFacePosX && f <= CubeFaceNegZ
}

// Axis returns the outward unit axis through the centre of the face. It
// returns the zero vector when f is not a valid face.
func (f CubeFace) Axis() Vec3 {
	switch f {
	case CubeFacePosX:
		return Vec3{1, 0, 0}
	case CubeFaceNegX:
		return Vec3{-1, 0, 0}
	case CubeFacePosY:
		return Vec3{0, 1, 0}
	case CubeFaceNegY:
		return Vec3{0, -1, 0}
	case CubeFacePosZ:
		return Vec3{0, 0, 1}
	case CubeFaceNegZ:
		return Vec3{0, 0, -1}
	default:
		return Vec3{}
	}
}

// DirectionToCubeFace projects a non-zero direction onto the cube map and
// returns the face it hits together with the texture coordinate on that face.
//
// The direction does not need to be normalized, and any non-zero finite
// magnitude works; only the direction matters. The face is chosen by the
// component with the largest absolute value, and the texture coordinate is
// computed with the OpenGL cube map convention. Writing ma for the largest of
// |x|, |y| and |z|, the auxiliary coordinates sc and tc are
//
//	face   outward axis   sc    tc
//	+X     ( 1, 0, 0)     -z    -y
//	-X     (-1, 0, 0)     +z    -y
//	+Y     ( 0, 1, 0)     +x    +z
//	-Y     ( 0,-1, 0)     +x    -z
//	+Z     ( 0, 0, 1)     +x    -y
//	-Z     ( 0, 0,-1)     -x    -y
//
// and the texture coordinate is
//
//	u = (sc/ma + 1) / 2
//	v = (tc/ma + 1) / 2
//
// Equivalently, u grows to the right and v grows downward in the face image
// with the orientation documented on CubeFace: the side faces put +Y on the
// top row (v = 0) and -Y on the bottom row (v = 1), the +Y face puts -Z on top
// and +Z on the bottom, and the -Y face puts +Z on top and -Z on the bottom.
//
// Exact ties between |x|, |y| and |z| are broken deterministically in X, Y, Z
// order, so for example the direction (1, 0, 1) selects +X rather than +Z.
// Any tied face contains the direction, so the choice only fixes which of the
// touching faces reports the boundary; CubeFaceToDirection maps every such
// boundary coordinate back to the same direction. The returned u and v are
// always in [0, 1].
//
// ok is false for the zero vector and for any direction containing NaN or an
// infinity. In that case face is an invalid CubeFace (IsValid reports false)
// and uv is the zero vector.
func DirectionToCubeFace(dir Vec3) (face CubeFace, uv Vec2, ok bool) {
	for i := 0; i < 3; i++ {
		c := dir[i]
		// NaN is the only value not equal to itself; infinities fall outside
		// the finite range.
		if c != c || c > MaxValue || c < -MaxValue {
			return CubeFace(-1), Vec2{}, false
		}
	}

	ax, ay, az := Abs(dir[0]), Abs(dir[1]), Abs(dir[2])

	var ma, sc, tc float64
	switch {
	case ax >= ay && ax >= az:
		ma = ax
		if dir[0] >= 0 {
			face = CubeFacePosX
			sc, tc = -dir[2], -dir[1]
		} else {
			face = CubeFaceNegX
			sc, tc = dir[2], -dir[1]
		}
	case ay >= az:
		ma = ay
		if dir[1] >= 0 {
			face = CubeFacePosY
			sc, tc = dir[0], dir[2]
		} else {
			face = CubeFaceNegY
			sc, tc = dir[0], -dir[2]
		}
	default:
		ma = az
		if dir[2] >= 0 {
			face = CubeFacePosZ
			sc, tc = dir[0], -dir[1]
		} else {
			face = CubeFaceNegZ
			sc, tc = -dir[0], -dir[1]
		}
	}

	if ma == 0 {
		// All components are zero (or signed zeros): there is no direction.
		return CubeFace(-1), Vec2{}, false
	}

	// sc/ma and tc/ma are in [-1, 1], so both coordinates are in [0, 1].
	// Clamp only absorbs any rounding at the extremes.
	return face, Vec2{
		Clamp(sc/ma*0.5+0.5, 0, 1),
		Clamp(tc/ma*0.5+0.5, 0, 1),
	}, true
}

// CubeFaceToDirection reconstructs the unit direction of a texture coordinate
// on a cube map face. It is the inverse of DirectionToCubeFace: for every
// non-zero finite dir,
//
//	face, uv, ok := DirectionToCubeFace(dir)
//	got, ok := CubeFaceToDirection(face, uv)
//
// yields got equal to dir.Normalize() within floating point rounding. uv
// follows the layout documented on CubeFace and DirectionToCubeFace, so
// (0.5, 0.5) is the face centre, u = 0 and u = 1 are the left and right image
// edges, and v = 0 and v = 1 are the top and bottom image edges.
//
// Boundary coordinates, including face edges and corners shared with other
// faces, are valid and give the direction along that boundary. The
// reconstructed direction is always a unit vector pointing out of the cube.
//
// ok is false when face is not one of the six CubeFace values, or when either
// coordinate is NaN, infinite, or outside [0, 1]. Coordinates outside the face
// are not extrapolated.
func CubeFaceToDirection(face CubeFace, uv Vec2) (Vec3, bool) {
	if !face.IsValid() {
		return Vec3{}, false
	}
	// This rejects NaN, infinities and values outside the face in one check.
	if !(uv[0] >= 0 && uv[0] <= 1) || !(uv[1] >= 0 && uv[1] <= 1) {
		return Vec3{}, false
	}

	// Coordinates in [-1, 1], with a = 2u-1 growing to the right and b = 2v-1
	// growing downward in the image.
	a := uv[0]*2 - 1
	b := uv[1]*2 - 1

	var dir Vec3
	switch face {
	case CubeFacePosX:
		dir = Vec3{1, -b, -a}
	case CubeFaceNegX:
		dir = Vec3{-1, -b, a}
	case CubeFacePosY:
		dir = Vec3{a, 1, b}
	case CubeFaceNegY:
		dir = Vec3{a, -1, -b}
	case CubeFacePosZ:
		dir = Vec3{a, -b, 1}
	case CubeFaceNegZ:
		dir = Vec3{-a, -b, -1}
	}

	return dir.Normalize(), true
}
