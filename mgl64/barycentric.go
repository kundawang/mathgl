// This file is generated from mgl32/barycentric.go; DO NOT EDIT

// Copyright 2024 The go-gl/mathgl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import "math"

// BarycentricTolerance is the relative tolerance used by the barycentric
// helpers. BarycentricTetrahedron treats a cell whose volume is below this
// fraction of the cube of its longest edge as nearly degenerate, and
// BarycentricInside lets a weight differ from 0 or 1 by this fraction before
// declaring a point outside the cell.
//
// The variable is exported so callers dealing with unusually scaled meshes can
// adjust the threshold; it is not mutex protected, so do not change it while
// concurrent barycentric computations are running.
var BarycentricTolerance float64 = 1e-6

// isFinite reports whether f is neither a NaN nor an infinity.
func isFinite(f float64) bool {
	return !math.IsNaN(float64(f)) && !math.IsInf(float64(f), 0)
}

// BarycentricTetrahedron computes the four barycentric weights of the point p
// with respect to the tetrahedron with vertices a, b, c and d. The returned
// weights satisfy
//
//	w0 + w1 + w2 + w3 == 1
//	p == a*w0 + b*w1 + c*w2 + d*w3
//
// up to floating-point rounding. The weights are affine, so they remain
// meaningful for points outside the cell: a negative weight (or a weight
// greater than one) means p lies past the face opposite the corresponding
// vertex.
//
// The result is independent of the vertex ordering: reversing any vertices
// negates every sub-volume and the total volume alike, and the signs cancel
// in the ratios, leaving the same weights attached to the same vertices.
//
// ok is false when the tetrahedron is degenerate or nearly degenerate (its
// volume is zero or too small relative to its edge lengths, for example four
// coplanar or coincident points), or when any input component is not finite
// (a NaN or an infinity). In those cases the weights are the zero value.
//
// Points exactly on a face, an edge or at a vertex are supported: the
// corresponding weights are zero (or one) up to rounding. Use
// TetrahedronContains to distinguish interior and boundary points from
// outside points.
func BarycentricTetrahedron(p, a, b, c, d Vec3) (weights [4]float64, ok bool) {
	if !(isFinite(p.X()) && isFinite(p.Y()) && isFinite(p.Z()) &&
		isFinite(a.X()) && isFinite(a.Y()) && isFinite(a.Z()) &&
		isFinite(b.X()) && isFinite(b.Y()) && isFinite(b.Z()) &&
		isFinite(c.X()) && isFinite(c.Y()) && isFinite(c.Z()) &&
		isFinite(d.X()) && isFinite(d.Y()) && isFinite(d.Z())) {
		return [4]float64{}, false
	}

	// Build the edge frame from a. The signed volume of the tetrahedron is
	// det(v0, v1, v2) / 6; the shared factor of six cancels in every ratio,
	// so the scalar triple products are used directly.
	v0 := b.Sub(a)
	v1 := c.Sub(a)
	v2 := d.Sub(a)
	vp := p.Sub(a)

	cross01 := v0.Cross(v1)
	totalVol := cross01.Dot(v2)

	// A scale-invariant degeneracy test: a unit-sized tetrahedron has a
	// triple product of order scale^3, so a volume below
	// BarycentricTolerance*scale^3 cannot be solved stably.
	scale := v0.Len()
	if l := v1.Len(); l > scale {
		scale = l
	}
	if l := v2.Len(); l > scale {
		scale = l
	}
	if scale == 0 || Abs(totalVol) < BarycentricTolerance*scale*scale*scale {
		return [4]float64{}, false
	}

	// Each sub-volume replaces one edge frame vector by vp. The signed ratios
	// are independent of the vertex ordering: permuting two vertices negates
	// the total volume and every sub-volume alike, so the division still
	// returns the same weight attached to the same vertex.
	w1 := vp.Cross(v1).Dot(v2) / totalVol
	w2 := v0.Cross(vp).Dot(v2) / totalVol
	w3 := cross01.Dot(vp) / totalVol
	w0 := 1 - w1 - w2 - w3

	// Normalize so the weights sum to exactly one even after rounding. This
	// keeps the reconstructed position on the affine plane of the cell.
	// A finite but extremely distant query point can make the raw sum cancel
	// to zero or overflow; in that regime exact normalization is impossible,
	// so the unnormalized affine coefficients are returned instead.
	sum := w0 + w1 + w2 + w3
	if sum == 0 || !isFinite(sum) {
		return [4]float64{w0, w1, w2, w3}, true
	}
	return [4]float64{w0 / sum, w1 / sum, w2 / sum, w3 / sum}, true
}

// TetrahedronContains reports whether p lies inside the tetrahedron a, b, c, d
// or on its boundary (a face, edge or vertex). It is equivalent to computing
// the barycentric weights and checking that every weight is in [0, 1] within a
// tolerance scaled by the tetrahedron's size.
//
// It returns false for points outside the cell, for degenerate or nearly
// degenerate tetrahedra, and for non-finite input.
func TetrahedronContains(p, a, b, c, d Vec3) bool {
	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		return false
	}
	return BarycentricInside(weights)
}

// BarycentricInside reports whether barycentric weights describe a point inside
// the cell or on its boundary, that is whether every weight is in [0, 1] up to
// the scaled BarycentricTolerance. Weights produced by BarycentricTetrahedron
// always sum to one, so a single negative weight marks an outside point.
func BarycentricInside(weights [4]float64) bool {
	// The tolerance is scaled by the weight magnitudes so that badly scaled
	// tetrahedra do not turn ordinary rounding error into a false negative.
	tol := BarycentricTolerance
	span := float64(1)
	for _, w := range weights {
		if !isFinite(w) {
			return false
		}
		if s := Abs(w); s > span {
			span = s
		}
	}
	tol *= span

	for _, w := range weights {
		if w < -tol || w > 1+tol {
			return false
		}
	}
	return true
}

// InterpolateScalarTetrahedron interpolates the four per-vertex scalar
// attributes s0, s1, s2 and s3 (attached to a, b, c and d respectively) at the
// point p using tetrahedral barycentric weights.
//
// It returns the interpolated value and true on success. It returns zero and
// false when the weights cannot be computed, that is when the tetrahedron is
// degenerate or nearly degenerate or the input is not finite.
func InterpolateScalarTetrahedron(p, a, b, c, d Vec3, s0, s1, s2, s3 float64) (float64, bool) {
	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		return 0, false
	}
	return InterpolateScalarBarycentric(weights, s0, s1, s2, s3), true
}

// InterpolateVec3Tetrahedron interpolates the four per-vertex Vec3 attributes
// v0, v1, v2 and v3 (attached to a, b, c and d respectively) at the point p
// using tetrahedral barycentric weights.
//
// It returns the interpolated vector and true on success. It returns the zero
// vector and false when the weights cannot be computed, that is when the
// tetrahedron is degenerate or nearly degenerate or the input is not finite.
func InterpolateVec3Tetrahedron(p, a, b, c, d Vec3, v0, v1, v2, v3 Vec3) (Vec3, bool) {
	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		return Vec3{}, false
	}
	return InterpolateVec3Barycentric(weights, v0, v1, v2, v3), true
}

// InterpolateVec4Tetrahedron interpolates the four per-vertex Vec4 attributes
// at the point p using tetrahedral barycentric weights. Vec4 attributes cover
// RGBA colors and homogeneous vectors. The ok result follows the same rules as
// InterpolateVec3Tetrahedron.
func InterpolateVec4Tetrahedron(p, a, b, c, d Vec3, v0, v1, v2, v3 Vec4) (Vec4, bool) {
	weights, ok := BarycentricTetrahedron(p, a, b, c, d)
	if !ok {
		return Vec4{}, false
	}
	return InterpolateVec4Barycentric(weights, v0, v1, v2, v3), true
}

// InterpolateScalarBarycentric returns the weighted sum of four scalar
// attributes. The weights are typically produced by BarycentricTetrahedron and
// are expected to sum to one.
func InterpolateScalarBarycentric(weights [4]float64, s0, s1, s2, s3 float64) float64 {
	return weights[0]*s0 + weights[1]*s1 + weights[2]*s2 + weights[3]*s3
}

// InterpolateVec3Barycentric returns the weighted sum of four Vec3 attributes.
// The weights are typically produced by BarycentricTetrahedron and are
// expected to sum to one.
func InterpolateVec3Barycentric(weights [4]float64, v0, v1, v2, v3 Vec3) Vec3 {
	return v0.Mul(weights[0]).Add(v1.Mul(weights[1])).Add(v2.Mul(weights[2])).Add(v3.Mul(weights[3]))
}

// InterpolateVec4Barycentric returns the weighted sum of four Vec4 attributes.
// The weights are typically produced by BarycentricTetrahedron and are
// expected to sum to one.
func InterpolateVec4Barycentric(weights [4]float64, v0, v1, v2, v3 Vec4) Vec4 {
	return v0.Mul(weights[0]).Add(v1.Mul(weights[1])).Add(v2.Mul(weights[2])).Add(v3.Mul(weights[3]))
}
