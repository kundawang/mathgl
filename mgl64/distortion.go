// This file is generated from mgl32/distortion.go; DO NOT EDIT

// Copyright 2024 The go-gl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import (
	"errors"
	"math"
)

// DistortionCoeffs holds the radial and tangential lens distortion
// coefficients of the OpenCV pinhole camera model, applied to normalized
// image plane coordinates (x, y) where x = X/Z and y = Y/Z in camera space.
// The principal point is implicitly at the origin of this coordinate system.
//
// Radial contains up to three radial coefficients k1, k2 and k3, and
// Tangential contains the two tangential coefficients p1 and p2. Trailing
// entries that are not needed may be left zero; a fully zero-valued
// DistortionCoeffs is the identity transform.
type DistortionCoeffs struct {
	Radial     [3]float64 // k1, k2, k3
	Tangential [2]float64 // p1, p2
}

// Errors returned by Distort and Undistort. The functions never propagate
// NaN or Inf: on failure they return a zero Vec2 together with one of these
// errors.
var (
	// ErrNonFiniteInput is returned when an input point or coefficient is
	// NaN or +/-Inf.
	ErrNonFiniteInput = errors.New("distortion: input contains a non-finite value")

	// ErrDistortOverflow is returned when distorting a point would produce
	// a non-finite (NaN or +/-Inf) result, typically because the point lies
	// at an extreme radius where the polynomial overflows.
	ErrDistortOverflow = errors.New("distortion: distorted point is not finite (extreme radius or coefficients)")

	// ErrUndistortSingular is returned when the inverse problem has no
	// locally invertible solution at the requested point, for example
	// because the distortion map folds over there.
	ErrUndistortSingular = errors.New("distortion: undistortion Jacobian is singular")

	// ErrUndistortNoConvergence is returned when the iterative inverse
	// solver cannot reach the requested precision (the parameters may be
	// non-convergent or the point may not have an undistorted preimage).
	ErrUndistortNoConvergence = errors.New("distortion: undistortion did not converge")
)

// undistortMaxIter bounds the Newton iterations used by Undistort.
const undistortMaxIter = 25

// machineEpsilon computes the floating-point rounding unit (the distance
// from 1.0 to the next representable value) at runtime, so that the same
// source serves both mgl32 and mgl64.
func machineEpsilon() float64 {
	eps := float64(1)
	for 1+eps/2 != 1 {
		eps /= 2
	}
	return eps
}

func isFinite(v float64) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func (d DistortionCoeffs) finite() bool {
	for _, k := range d.Radial {
		if !isFinite(k) {
			return false
		}
	}
	for _, p := range d.Tangential {
		if !isFinite(p) {
			return false
		}
	}
	return true
}

// distortTerms evaluates the OpenCV distortion model together with the
// partial derivatives needed by the Newton solver in Undistort. All inputs
// must already be finite.
func (d DistortionCoeffs) distortTerms(x, y float64) (xd, yd, j00, j01, j10, j11 float64) {
	x2, y2 := x*x, y*y
	xy := x * y
	r2 := x2 + y2

	k1, k2, k3 := d.Radial[0], d.Radial[1], d.Radial[2]
	p1, p2 := d.Tangential[0], d.Tangential[1]

	// Radial multiplier: 1 + k1*r^2 + k2*r^4 + k3*r^6
	radial := float64(1) + r2*(k1+r2*(k2+r2*k3))

	// Tangential terms
	tx := float64(2)*p1*xy + p2*(r2+float64(2)*x2)
	ty := p1*(r2+float64(2)*y2) + float64(2)*p2*xy

	xd = x*radial + tx
	yd = y*radial + ty

	// Derivatives of the radial multiplier with respect to r^2, and of
	// r^2 with respect to x and y.
	dRadialDr2 := k1 + r2*(float64(2)*k2+r2*float64(3)*k3)
	dr2dx, dr2dy := float64(2)*x, float64(2)*y

	// d(x*radial)/dx, d(y*radial)/dx and the y counterparts
	dxrDx := radial + x*dRadialDr2*dr2dx
	dyrDy := radial + y*dRadialDr2*dr2dy
	dxrDy := x * dRadialDr2 * dr2dy
	dyrDx := y * dRadialDr2 * dr2dx

	// Tangential derivatives
	dTxDx := float64(2)*p1*y + p2*(float64(6)*x)
	dTxDy := float64(2)*p1*x + p2*(float64(2)*y)
	dTyDx := p1*(float64(2)*x) + float64(2)*p2*y
	dTyDy := p1*(float64(6)*y) + float64(2)*p2*x

	j00 = dxrDx + dTxDx
	j01 = dxrDy + dTxDy
	j10 = dyrDx + dTyDx
	j11 = dyrDy + dTyDy
	return xd, yd, j00, j01, j10, j11
}

// Distort applies radial and tangential lens distortion to a point given in
// normalized camera coordinates, returning the distorted normalized
// coordinates. With all coefficients zero the point is returned unchanged.
// A non-finite input or a result that overflows to NaN/Inf yields a zero
// Vec2 and an error instead of propagating the non-finite value.
func (d DistortionCoeffs) Distort(p Vec2) (Vec2, error) {
	if !d.finite() || !isFinite(p[0]) || !isFinite(p[1]) {
		return Vec2{}, ErrNonFiniteInput
	}

	// Zero coefficients make the map the identity; take the shortcut so the
	// result is exact even at radii where the polynomial would overflow.
	if d.Radial == [3]float64{} && d.Tangential == [2]float64{} {
		return Vec2{p[0], p[1]}, nil
	}

	xd, yd, _, _, _, _ := d.distortTerms(p[0], p[1])
	if !isFinite(xd) || !isFinite(yd) {
		return Vec2{}, ErrDistortOverflow
	}
	return Vec2{xd, yd}, nil
}

// Undistort inverts the distortion model: given a distorted point in
// normalized camera coordinates, it recovers the undistorted point such that
// Distort(Undistort(p)) approximately equals p. With all coefficients zero
// the point is returned unchanged.
//
// The inverse is found with Newton's method on the two-dimensional
// distortion map. Non-finite input, a singular Jacobian, failure to
// converge to machine precision within the iteration budget, or a solution
// that does not reproduce the input all produce a zero Vec2 and an error
// rather than a NaN result.
func (d DistortionCoeffs) Undistort(p Vec2) (Vec2, error) {
	if !d.finite() || !isFinite(p[0]) || !isFinite(p[1]) {
		return Vec2{}, ErrNonFiniteInput
	}

	// Zero coefficients mean the distortion map is the identity; avoid the
	// solver entirely so the result is exactly the input.
	if d.Radial == [3]float64{} && d.Tangential == [2]float64{} {
		return Vec2{p[0], p[1]}, nil
	}

	eps := machineEpsilon()
	tol := float64(8) * eps
	detLimit := float64(16) * eps

	// Initial guess: the distorted point itself.
	x, y := p[0], p[1]

	for i := 0; i < undistortMaxIter; i++ {
		fx, fy, j00, j01, j10, j11 := d.distortTerms(x, y)
		if !isFinite(fx) || !isFinite(fy) || !isFinite(j00) || !isFinite(j01) ||
			!isFinite(j10) || !isFinite(j11) {
			return Vec2{}, ErrUndistortNoConvergence
		}

		// Residual f(x) - p.
		ex, ey := fx-p[0], fy-p[1]

		det := j00*j11 - j01*j10
		scale := float64(1) + absMax4(j00, j01, j10, j11)
		if !isFinite(det) || Abs(det) < detLimit*scale*scale {
			return Vec2{}, ErrUndistortSingular
		}

		// Solve J * step = -e via the 2x2 inverse.
		dx := (j11*(-ex) - j01*(-ey)) / det
		dy := (j00*(-ey) - j10*(-ex)) / det
		if !isFinite(dx) || !isFinite(dy) {
			return Vec2{}, ErrUndistortSingular
		}

		x += dx
		y += dy

		pScale := float64(1) + Abs(p[0]) + Abs(p[1])
		if Abs(dx) <= tol*pScale && Abs(dy) <= tol*pScale {
			// Verify the candidate actually maps back onto the input.
			fx, fy, _, _, _, _ = d.distortTerms(x, y)
			if isFinite(fx) && isFinite(fy) &&
				Abs(fx-p[0]) <= float64(8)*tol*pScale &&
				Abs(fy-p[1]) <= float64(8)*tol*pScale {
				return Vec2{x, y}, nil
			}
			// Otherwise keep iterating; the budget below bounds the work.
		}

		// Divergence guard: the preimage of a normalized point cannot be
		// expected to sit orders of magnitude away from it.
		if !isFinite(x) || !isFinite(y) ||
			Abs(x) > float64(1e6)*(float64(1)+Abs(p[0])) ||
			Abs(y) > float64(1e6)*(float64(1)+Abs(p[1])) {
			return Vec2{}, ErrUndistortNoConvergence
		}
	}

	return Vec2{}, ErrUndistortNoConvergence
}

// absMax4 returns the largest absolute value among its four arguments.
func absMax4(a, b, c, d float64) float64 {
	m := Abs(a)
	if Abs(b) > m {
		m = Abs(b)
	}
	if Abs(c) > m {
		m = Abs(c)
	}
	if Abs(d) > m {
		m = Abs(d)
	}
	return m
}
