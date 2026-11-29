// This file is generated from mgl32/distortion_test.go; DO NOT EDIT

// Copyright 2024 The go-gl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import (
	"testing"
)

// The explicit value checks in this file are written against float32
// arithmetic; the same source is rewritten for mgl64 where the looser
// thresholds are still met with plenty of margin.
const (
	distortExactThreshold  = float64(1e-6)
	distortRoundThreshold  = float64(1e-5)
	distortStrictThreshold = float64(1e-9)
)

func TestDistortK1Only(t *testing.T) {
	t.Parallel()

	d := DistortionCoeffs{Radial: [3]float64{0.1, 0, 0}}

	// r^2 = 1 at (1, 0), so the radial multiplier is 1 + 0.1 = 1.1.
	got, err := d.Distort(Vec2{1, 0})
	if err != nil {
		t.Fatalf("Distort returned unexpected error: %v", err)
	}
	want := Vec2{1.1, 0}
	if !got.ApproxEqualThreshold(want, distortExactThreshold) {
		t.Errorf("Distort(1,0) with k1=0.1 = %v, want %v", got, want)
	}

	// Inverting must recover the original point.
	back, err := d.Undistort(got)
	if err != nil {
		t.Fatalf("Undistort returned unexpected error: %v", err)
	}
	if !back.ApproxEqualThreshold(Vec2{1, 0}, distortRoundThreshold) {
		t.Errorf("Undistort(%v) = %v, want approximately (1, 0)", got, back)
	}
}

func TestDistortZeroCoeffsIdentity(t *testing.T) {
	t.Parallel()

	var d DistortionCoeffs
	points := []Vec2{
		{0, 0},
		{1, 0},
		{-3.5, 2.25},
		{1e6, -1e6},
		// Large enough that r^2 would overflow: with zero coefficients the
		// identity must hold regardless, without an overflow error.
		{MaxValue / 2, MaxValue / 2},
	}
	for _, p := range points {
		fwd, err := d.Distort(p)
		if err != nil {
			t.Errorf("Distort(%v) returned unexpected error: %v", p, err)
			continue
		}
		if fwd != p {
			t.Errorf("Distort with zero coeffs changed %v to %v", p, fwd)
		}
		inv, err := d.Undistort(p)
		if err != nil {
			t.Errorf("Undistort(%v) returned unexpected error: %v", p, err)
			continue
		}
		if inv != p {
			t.Errorf("Undistort with zero coeffs changed %v to %v", p, inv)
		}
	}
}

func TestDistortPrincipalPoint(t *testing.T) {
	t.Parallel()

	// The principal point (origin) is a fixed point even with tangential
	// distortion active, and must not require special-cased division.
	d := DistortionCoeffs{
		Radial:     [3]float64{0.2, -0.1, 0.05},
		Tangential: [2]float64{0.01, -0.02},
	}
	got, err := d.Distort(Vec2{0, 0})
	if err != nil {
		t.Fatalf("Distort at principal point returned error: %v", err)
	}
	if got != (Vec2{0, 0}) {
		t.Errorf("Distort(0,0) = %v, want (0, 0)", got)
	}
	back, err := d.Undistort(Vec2{0, 0})
	if err != nil {
		t.Fatalf("Undistort at principal point returned error: %v", err)
	}
	if back != (Vec2{0, 0}) {
		t.Errorf("Undistort(0,0) = %v, want (0, 0)", back)
	}
}

func TestDistortRoundTrip(t *testing.T) {
	t.Parallel()

	d := DistortionCoeffs{
		Radial:     [3]float64{-0.2, 0.1, -0.02},
		Tangential: [2]float64{0.01, -0.015},
	}
	points := []Vec2{
		{0.1, 0.1},
		{0.5, -0.25},
		{-0.7, 0.3},
		{1, 1},
		{-1.2, -0.4},
	}
	for _, p := range points {
		fwd, err := d.Distort(p)
		if err != nil {
			t.Errorf("Distort(%v) returned unexpected error: %v", p, err)
			continue
		}
		back, err := d.Undistort(fwd)
		if err != nil {
			t.Errorf("Undistort(Distort(%v)) returned unexpected error: %v", p, err)
			continue
		}
		if !back.ApproxEqualThreshold(p, distortRoundThreshold) {
			t.Errorf("round trip mismatch for %v: distorted %v, undistorted %v", p, fwd, back)
		}

		// The undistorted solution must itself re-project onto the
		// distorted input within solver precision.
		reproj, err := d.Distort(back)
		if err != nil {
			t.Errorf("re-distort returned unexpected error: %v", err)
			continue
		}
		if !reproj.ApproxEqualThreshold(fwd, distortStrictThreshold) {
			t.Errorf("reprojection %v differs from distorted point %v", reproj, fwd)
		}
	}
}

func TestDistortRadialSymmetry(t *testing.T) {
	t.Parallel()

	// Pure radial distortion preserves the angle and radius: points on the
	// same undistorted radius land on the same distorted radius.
	d := DistortionCoeffs{Radial: [3]float64{0.1, 0.05, 0.01}}
	a, err := d.Distort(Vec2{0.8, 0})
	if err != nil {
		t.Fatalf("Distort returned unexpected error: %v", err)
	}
	b, err := d.Distort(Vec2{0, -0.8})
	if err != nil {
		t.Fatalf("Distort returned unexpected error: %v", err)
	}
	if !a.ApproxEqualThreshold(Vec2{-b[1], b[0]}, distortExactThreshold) {
		t.Errorf("radial distortion not symmetric: %v vs %v", a, b)
	}
}

func TestDistortNonFiniteInput(t *testing.T) {
	t.Parallel()

	d := DistortionCoeffs{Radial: [3]float64{0.1, 0, 0}}
	badPoints := []Vec2{
		{NaN, 0},
		{0, InfPos},
		{InfNeg, NaN},
	}
	for _, p := range badPoints {
		if got, err := d.Distort(p); err != ErrNonFiniteInput {
			t.Errorf("Distort(%v) error = %v, want ErrNonFiniteInput (got %v)", p, err, got)
		} else if got != (Vec2{}) {
			t.Errorf("Distort(%v) returned non-zero result %v on failure", p, got)
		}
		if got, err := d.Undistort(p); err != ErrNonFiniteInput {
			t.Errorf("Undistort(%v) error = %v, want ErrNonFiniteInput (got %v)", p, err, got)
		} else if got != (Vec2{}) {
			t.Errorf("Undistort(%v) returned non-zero result %v on failure", p, got)
		}
	}

	badCoeffs := []DistortionCoeffs{
		{Radial: [3]float64{NaN, 0, 0}},
		{Tangential: [2]float64{0, InfPos}},
		{Radial: [3]float64{0, 0, InfNeg}},
	}
	for _, bc := range badCoeffs {
		if _, err := bc.Distort(Vec2{1, 0}); err != ErrNonFiniteInput {
			t.Errorf("Distort with coeffs %v returned error %v, want ErrNonFiniteInput", bc, err)
		}
		if _, err := bc.Undistort(Vec2{1, 0}); err != ErrNonFiniteInput {
			t.Errorf("Undistort with coeffs %v returned error %v, want ErrNonFiniteInput", bc, err)
		}
	}
}

func TestDistortExtremeRadius(t *testing.T) {
	t.Parallel()

	// Strong positive radial distortion at an extreme radius overflows the
	// r^6 term. The failure must be reported, not returned as Inf/NaN.
	d := DistortionCoeffs{Radial: [3]float64{0, 0, 1}}
	p := Vec2{MaxValue / 4, 0}
	got, err := d.Distort(p)
	if err != ErrDistortOverflow {
		t.Errorf("Distort(extreme) error = %v, want ErrDistortOverflow (got %v)", err, got)
	}
	if got != (Vec2{}) {
		t.Errorf("Distort(extreme) returned non-zero result %v on failure", got)
	}
}

func TestUndistortNonConvergent(t *testing.T) {
	t.Parallel()

	// With k1 = -1 the radial map r -> r(1 - r^2) folds over: its maximum
	// distorted radius is reached at r^2 = 1/3, so a distorted point at
	// radius 1 has no undistorted preimage. The solver must fail cleanly.
	d := DistortionCoeffs{Radial: [3]float64{-1, 0, 0}}
	got, err := d.Undistort(Vec2{1, 0})
	if err == nil {
		t.Errorf("Undistort with folded distortion map returned no error (got %v)", got)
	} else if err != ErrUndistortNoConvergence && err != ErrUndistortSingular {
		t.Errorf("Undistort returned unexpected error %v", err)
	}
	if got != (Vec2{}) {
		t.Errorf("Undistort returned non-zero result %v on failure", got)
	}
}
