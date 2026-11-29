// This file is generated from mgl32/project.go; DO NOT EDIT

// Copyright 2014 The go-gl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import (
	"errors"
	"math"
)

func Ortho(left, right, bottom, top, near, far float64) Mat4 {
	rml, tmb, fmn := (right - left), (top - bottom), (far - near)

	return Mat4{float64(2. / rml), 0, 0, 0, 0, float64(2. / tmb), 0, 0, 0, 0, float64(-2. / fmn), 0, float64(-(right + left) / rml), float64(-(top + bottom) / tmb), float64(-(far + near) / fmn), 1}
}

// Equivalent to Ortho with the near and far planes being -1 and 1, respectively
func Ortho2D(left, right, bottom, top float64) Mat4 {
	return Ortho(left, right, bottom, top, -1, 1)
}

func Perspective(fovy, aspect, near, far float64) Mat4 {
	// fovy = (fovy * math.Pi) / 180.0 // convert from degrees to radians
	nmf, f := near-far, float64(1./math.Tan(float64(fovy)/2.0))

	return Mat4{float64(f / aspect), 0, 0, 0, 0, float64(f), 0, 0, 0, 0, float64((near + far) / nmf), -1, 0, 0, float64((2. * far * near) / nmf), 0}
}

func Frustum(left, right, bottom, top, near, far float64) Mat4 {
	rml, tmb, fmn := (right - left), (top - bottom), (far - near)
	A, B, C, D := (right+left)/rml, (top+bottom)/tmb, -(far+near)/fmn, -(2*far*near)/fmn

	return Mat4{float64((2. * near) / rml), 0, 0, 0, 0, float64((2. * near) / tmb), 0, 0, float64(A), float64(B), float64(C), -1, 0, 0, float64(D), 0}
}

// obliqueSign returns -1, 0 or +1 according to the sign of x. It matches the
// sign function used by the oblique near-plane construction.
func obliqueSign(x float64) float64 {
	switch {
	case x < 0:
		return -1
	case x > 0:
		return 1
	}
	return 0
}

// obliqueFinite reports whether v is neither NaN nor an infinity.
func obliqueFinite(v float64) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// ObliqueNearClip returns a copy of a standard OpenGL perspective projection
// in which the near clipping plane has been replaced by an arbitrary plane.
// The result is a skewed (oblique) frustum whose near face is the given plane,
// which is the projection needed for planar reflections (mirrors) and portals:
// placing the clipping plane on the mirror or portal surface clips everything
// on the camera's side of that surface instead of letting it show through.
//
// projection must be a standard OpenGL perspective projection, as produced by
// Perspective or Frustum: finite, column major, with the perspective divide in
// the last row. It is not modified; the result is a new matrix.
//
// plane is the clipping plane in camera space, given as the homogeneous
// equation plane[0]*x + plane[1]*y + plane[2]*z + plane[3] = 0. The half-space
// in which this expression is positive is kept and the other half-space is
// clipped. The camera sits at the origin looking down the negative Z axis and
// is expected on the negative side, so the plane lies in front of it. The
// normal (plane[0], plane[1], plane[2]) need not be normalized, and multiplying
// the whole plane by -1 (reversing its orientation) yields the same matrix.
//
// Points exactly on plane project to a normalized device depth of -1, points
// between the camera and the plane are clipped, and points beyond it keep their
// depth ordering. The X and Y rows of projection are untouched, so the on-screen
// framing of the visible half-space does not move.
//
// A zero matrix and a non-nil error are returned, rather than a matrix
// containing NaN or infinity, when the inputs are unusable:
//
//   - projection is non-finite or is not a standard perspective projection
//     (for example the zero matrix, an orthographic or an identity matrix);
//   - the plane contains non-finite values or has a zero-length normal;
//   - the plane passes through the camera (the near plane would be degenerate);
//   - the plane faces away from the camera or is parallel, or nearly parallel,
//     to the view direction, so it does not bound a visible volume in front of
//     the camera (a tolerance of 1e-6 is used for the direction test);
//   - the plane does not intersect the camera frustum at all (for example a
//     plane beyond the far plane);
//   - the resulting matrix would contain a non-finite value.
func ObliqueNearClip(projection Mat4, plane Vec4) (Mat4, error) {
	// The construction below assumes the standard OpenGL perspective layout,
	// namely columns 0, 1 and 3 of the form below with a -1 in the perspective
	// divide slot. Under that layout the determinant is m[0]*m[5]*m[14], so
	// these checks also guarantee that the matrix is invertible.
	for _, v := range projection {
		if !obliqueFinite(v) {
			return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a finite projection matrix")
		}
	}
	if projection[1] != 0 || projection[2] != 0 || projection[3] != 0 ||
		projection[4] != 0 || projection[6] != 0 || projection[7] != 0 ||
		projection[11] != -1 || projection[12] != 0 || projection[13] != 0 || projection[15] != 0 ||
		projection[0] == 0 || projection[5] == 0 || projection[14] == 0 {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a standard OpenGL perspective projection")
	}

	for _, v := range plane {
		if !obliqueFinite(v) {
			return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a finite clipping plane")
		}
	}

	// Normalize the plane. math.Hypot avoids overflowing when the coefficients
	// are very large.
	nx, ny, nz, d := plane[0], plane[1], plane[2], plane[3]
	length := float64(math.Hypot(math.Hypot(float64(nx), float64(ny)), float64(nz)))
	if length == 0 {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a non-zero plane normal")
	}
	nx, ny, nz, d = nx/length, ny/length, nz/length, d/length
	if !obliqueFinite(nx) || !obliqueFinite(ny) || !obliqueFinite(nz) || !obliqueFinite(d) {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip could not normalize the clipping plane")
	}

	// Orient the plane so that the camera (at the origin) lies on its negative
	// side and the visible half-space lies in front of it. This makes reversing
	// the plane's orientation produce exactly the same projection.
	if d > 0 {
		nx, ny, nz, d = -nx, -ny, -nz, -d
	}
	if d == 0 {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a clipping plane that does not pass through the camera")
	}
	// A plane whose normal points away from the camera bounds only the space
	// behind it, which the camera never sees, so there is nothing to clip
	// against.
	if nz > 0 {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a clipping plane facing the camera")
	}
	// A near plane parallel (or nearly parallel) to the view direction has no
	// well-defined depth in front of the camera; reject it instead of dividing
	// by a vanishing denominator. The tolerance is relative to the plane normal,
	// which is unit length at this point. This also covers the exactly
	// perpendicular case nz == 0.
	if nz > -1e-6 {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a clipping plane that is not parallel to the view direction")
	}

	// Find a point q on the far plane at the corner of the clip volume that
	// lies in the direction of the plane normal. Lengyel's construction uses
	// the inverse of the projection evaluated at the far-plane corner
	// (sign(nx), sign(ny), 1, 1); for the standard perspective layout this has
	// the closed form below, which avoids inverting the whole matrix.
	qx := (obliqueSign(nx) + projection[8]) / projection[0]
	qy := (obliqueSign(ny) + projection[9]) / projection[5]
	qz := float64(-1)
	qw := (1 + projection[10]) / projection[14]
	if !obliqueFinite(qx) || !obliqueFinite(qy) || !obliqueFinite(qz) || !obliqueFinite(qw) {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip requires an invertible projection matrix")
	}

	// Scale the plane so that its value at q becomes two, which maps q onto the
	// new near plane. A non-positive value here means the plane does not cut the
	// frustum in front of the camera.
	den := nx*qx + ny*qy + nz*qz + d*qw
	if !obliqueFinite(den) || den <= 0 {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip requires a clipping plane that intersects the camera frustum")
	}
	scale := 2 / den
	if !obliqueFinite(scale) {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip scaling factor is not finite")
	}
	c0, c1, c2, c3 := nx*scale, ny*scale, nz*scale, d*scale
	if !obliqueFinite(c0) || !obliqueFinite(c1) || !obliqueFinite(c2) || !obliqueFinite(c3) {
		return Mat4{}, errors.New("mgl64: ObliqueNearClip produced a non-finite clipping plane")
	}

	// Replace the third row of the projection (array indices 2, 6, 10 and 14 in
	// column-major order) with the scaled plane.
	result := projection
	result[2] = c0
	result[6] = c1
	result[10] = c2 + 1
	result[14] = c3

	for _, v := range result {
		if !obliqueFinite(v) {
			return Mat4{}, errors.New("mgl64: ObliqueNearClip produced a non-finite matrix")
		}
	}

	return result, nil
}

func LookAt(eyeX, eyeY, eyeZ, centerX, centerY, centerZ, upX, upY, upZ float64) Mat4 {
	return LookAtV(Vec3{eyeX, eyeY, eyeZ}, Vec3{centerX, centerY, centerZ}, Vec3{upX, upY, upZ})
}

// LookAtV generates a transform matrix from world space into the specific eye space
func LookAtV(eye, center, up Vec3) Mat4 {
	f := center.Sub(eye).Normalize()
	s := f.Cross(up.Normalize()).Normalize()
	u := s.Cross(f)

	M := Mat4{
		s[0], u[0], -f[0], 0,
		s[1], u[1], -f[1], 0,
		s[2], u[2], -f[2], 0,
		0, 0, 0, 1,
	}

	return M.Mul4(Translate3D(float64(-eye[0]), float64(-eye[1]), float64(-eye[2])))
}

// Transform a set of coordinates from object space (in obj) to window coordinates (with depth)
//
// Window coordinates are continuous, not discrete (well, as continuous as an IEEE Floating Point can be), so you won't get exact pixel locations
// without rounding or similar
func Project(obj Vec3, modelview, projection Mat4, initialX, initialY, width, height int) (win Vec3) {
	obj4 := obj.Vec4(1)

	vpp := projection.Mul4(modelview).Mul4x1(obj4)
	vpp = vpp.Mul(1 / vpp.W())
	win[0] = float64(initialX) + (float64(width)*(vpp[0]+1))/2
	win[1] = float64(initialY) + (float64(height)*(vpp[1]+1))/2
	win[2] = (vpp[2] + 1) / 2

	return win
}

// Transform a set of window coordinates to object space. If your MVP (projection.Mul(modelview) matrix is not invertible, this will return an error
//
// Note that the projection may not be perfect if you use strict pixel locations rather than the exact values given by Projectf.
// (It's still unlikely to be perfect due to precision errors, but it will be closer)
func UnProject(win Vec3, modelview, projection Mat4, initialX, initialY, width, height int) (obj Vec3, err error) {
	inv := projection.Mul4(modelview).Inv()
	var blank Mat4
	if inv == blank {
		return Vec3{}, errors.New("Could not find matrix inverse (projection times modelview is probably non-singular)")
	}

	obj4 := inv.Mul4x1(Vec4{
		(2 * (win[0] - float64(initialX)) / float64(width)) - 1,
		(2 * (win[1] - float64(initialY)) / float64(height)) - 1,
		2*win[2] - 1,
		1.0,
	})
	obj = obj4.Vec3()

	//if obj4[3] > MinValue {}
	obj[0] /= obj4[3]
	obj[1] /= obj4[3]
	obj[2] /= obj4[3]

	return obj, nil
}
