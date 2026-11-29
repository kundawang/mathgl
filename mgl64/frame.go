// This file is generated from mgl32/frame.go; DO NOT EDIT

// Copyright 2026 The go-gl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import "math"

// Degenerate thresholds used while building a parallel-transport frame.
// They are intentionally conservative: the inputs are already unit
// vectors at the point where they are used, so values this close to +/-1
// only occur when the vectors are (up to floating point error) collinear.
const (
	// frameParallelDot is the dot threshold at which two unit tangents
	// are treated as identical: the minimum rotation between them is the
	// identity and Rodrigues' formula would divide by a zero rotation
	// axis.
	frameParallelDot = 1.0 - 1e-6
	// frameReversalDot is the dot threshold at which two unit tangents are
	// treated as a 180-degree reversal. Rodrigues' formula is numerically
	// unstable there because the rotation axis is ill-defined.
	frameReversalDot = -1.0 + 1e-6
	// frameMinNormalLen is the minimum length of the Gram-Schmidt result
	// before it is normalized. Below it the result is numerically
	// indistinguishable from a collapse onto the tangent.
	frameMinNormalLen = 1e-6
)

// ParallelTransportFrames builds a continuous orthonormal local frame
// (tangent, normal and binormal) along a sampled 3D path using parallel
// transport. Unlike constructing an orientation at every sample from a
// fixed world-up vector, parallel transport carries the previous frame
// onto each new segment with the smallest possible rotation, so the
// orientation does not suddenly flip on steep slopes and no twist is
// introduced beyond what the geometry of the path requires.
//
// points holds the sampled positions and initialUp is the preferred
// up-hint at the first point. Each returned slice has the same length,
// one frame per valid point. The frame vectors satisfy:
//
//   - T, N and B are unit length;
//   - N is perpendicular to T and B = T cross N, so (T, N, B) is
//     right-handed;
//   - consecutive frames differ only by the minimum rotation that maps
//     one tangent onto the next (plus Gram-Schmidt re-orthogonalization).
//
// Invalid input is repaired rather than propagated:
//
//   - Points containing NaN or +/-Inf, and segments whose length is zero
//     or too small to normalize, are skipped. Non-adjacent repeated
//     points are kept, so 180-degree reversals are supported.
//   - If initialUp is not finite, it is replaced by (0, 1, 0). If the
//     (possibly replaced) hint is parallel to the first tangent, a
//     perpendicular fallback is chosen, so the initial frame is always
//     well-defined.
//   - If the last point equals the first one, the path is treated as
//     closed: the duplicated endpoint is removed and the frame is
//     transported across the closing seam, so the frame at the end joins
//     the one at the beginning without a discontinuity.
//   - If fewer than two distinct valid points remain, all three slices
//     are nil.
//
// The result never contains NaN or +/-Inf.
func ParallelTransportFrames(points []Vec3, initialUp Vec3) (tangents, normals, binormals []Vec3) {
	// Drop non-finite points and consecutive duplicates. A duplicate of
	// an earlier, non-adjacent point is preserved: backtracking paths are
	// valid and handled by the reversal branch of the transport step.
	cleaned := make([]Vec3, 0, len(points))
	for _, p := range points {
		if !vec3IsFinite(p) {
			continue
		}
		if len(cleaned) > 0 && p == cleaned[len(cleaned)-1] {
			continue
		}
		cleaned = append(cleaned, p)
	}
	if len(cleaned) < 2 {
		return nil, nil, nil
	}

	// Detect a closed path before the endpoint becomes adjacent to its
	// duplicate: removing the repeated last point leaves one segment per
	// unique point plus a real closing segment back to the first one.
	closed := cleaned[len(cleaned)-1] == cleaned[0]
	if closed {
		cleaned = cleaned[:len(cleaned)-1]
		if len(cleaned) < 2 {
			return nil, nil, nil
		}
	}

	// Build the normalized tangent of every segment. Segments whose
	// direction cannot be computed safely (zero length, or
	// overflow/underflow in the length) are recorded as nil so the points
	// at their ends can fall back to a neighboring segment instead of
	// producing a non-finite tangent.
	segTangents := make([]Vec3, len(cleaned))
	valid := make([]bool, len(cleaned))
	for i := 0; i < len(cleaned)-1; i++ {
		if t, ok := safeNormalize(cleaned[i+1].Sub(cleaned[i])); ok {
			segTangents[i] = t
			valid[i] = true
		}
	}
	if closed {
		if t, ok := safeNormalize(cleaned[0].Sub(cleaned[len(cleaned)-1])); ok {
			segTangents[len(cleaned)-1] = t
			valid[len(cleaned)-1] = true
		}
	}

	// A point only contributes a frame if a usable segment touches it.
	// For an open path the last point uses the tangent of the segment
	// arriving at it; every other point uses the tangent of its leaving
	// segment, falling back to the incoming segment when the leaving one
	// is degenerate.
	keep := make([]bool, len(cleaned))
	pointTangent := make([]Vec3, len(cleaned))
	for i := range cleaned {
		switch {
		case valid[i]:
			keep[i] = true
			pointTangent[i] = segTangents[i]
		case i > 0 && valid[i-1]:
			keep[i] = true
			pointTangent[i] = segTangents[i-1]
		case closed && valid[0]:
			// Only reachable for the last unique point of a closed path
			// whose closing segment is degenerate.
			keep[i] = true
			pointTangent[i] = segTangents[0]
		}
	}

	// Collapse to the surviving points, each carrying its tangent.
	frameTangents := make([]Vec3, 0, len(cleaned))
	for i := range cleaned {
		if keep[i] {
			frameTangents = append(frameTangents, pointTangent[i])
		}
	}
	if len(frameTangents) < 2 {
		return nil, nil, nil
	}

	// Build the initial normal from the up-hint by removing its component
	// along the first tangent. If the hint is unusable or parallel to the
	// tangent, pick any vector perpendicular to it.
	up := initialUp
	if !vec3IsFinite(up) {
		up = Vec3{0, 1, 0}
	}
	t0 := frameTangents[0]
	normal := up.Sub(t0.Mul(up.Dot(t0)))
	if normal.Len() < frameMinNormalLen || !vec3IsFinite(normal) {
		normal = vec3Perpendicular(t0)
	} else {
		normal = normal.Normalize()
	}
	binormal := t0.Cross(normal).Normalize()

	n := len(frameTangents)
	tangents = make([]Vec3, n)
	normals = make([]Vec3, n)
	binormals = make([]Vec3, n)
	tangents[0] = t0
	normals[0] = normal
	binormals[0] = binormal

	// Every later frame is obtained by minimum-rotation transport of the
	// previous frame onto the next tangent. For a closed path the final
	// step crosses the seam back onto the first tangent.
	for i := 1; i < n; i++ {
		normal, binormal = transportFrame(
			frameTangents[i-1], frameTangents[i], normal, binormal)
		tangents[i] = frameTangents[i]
		normals[i] = normal
		binormals[i] = binormal
	}

	if !closed {
		// The final point of an open path reuses the frame of the segment
		// arriving at it: no orientation change is introduced at the end.
		tangents[n-1] = frameTangents[n-2]
		normals[n-1] = normals[n-2]
		binormals[n-1] = binormals[n-2]
	}
	return tangents, normals, binormals
}

// transportFrame rotates normal by the minimum rotation mapping from
// onto to, then re-orthogonalizes it against to and derives the binormal
// as to x normal. The result is an orthonormal right-handed pair (N, B).
// It never returns non-finite vectors, including the case where from and
// to are exact opposites (a 180-degree reversal). The binormal argument
// is unused: deriving B from T and N guarantees the right-handed relation
// exactly instead of accumulating drift in a separately rotated copy.
func transportFrame(from, to, normal, binormal Vec3) (Vec3, Vec3) {
	d := float64(math.Max(-1, math.Min(1, float64(from.Dot(to)))))

	var rotated Vec3
	switch {
	case d >= frameParallelDot:
		// Identical tangents (common after a duplicate point is skipped):
		// the minimum rotation is the identity, so the normal carries
		// over unchanged. Taking this branch explicitly avoids a 0/0 in
		// Rodrigues' formula below.
		rotated = normal
	case d <= frameReversalDot:
		// Antiparallel tangents: any axis perpendicular to the tangents
		// is a minimum (180-degree) rotation. vec3Perpendicular always
		// yields a finite unit vector.
		axis := vec3Perpendicular(from)
		// Rodrigues with theta = pi: v' = -v + 2*(axis dot v)*axis.
		rotated = normal.Mul(-1).Add(axis.Mul(2 * axis.Dot(normal)))
	default:
		// axis = from x to is the unnormalized minimum-rotation axis.
		// Rodrigues' formula applied without normalizing it:
		//	v' = v + axis x v + axis x (axis x v) / (1 + d)
		axis := from.Cross(to)
		cross1 := axis.Cross(normal)
		cross2 := axis.Cross(cross1)
		rotated = normal.Add(cross1).Add(cross2.Mul(1.0 / (1.0 + d)))
	}

	// Re-orthogonalize against the new tangent to remove accumulated
	// floating-point drift and guarantee N is perpendicular to T.
	normal = rotated.Sub(to.Mul(rotated.Dot(to)))
	if normal.Len() < frameMinNormalLen || !vec3IsFinite(normal) {
		// The rotation landed (up to rounding) on the tangent itself, so
		// Gram-Schmidt collapses. This happens at a reversal whose axis
		// is parallel to the old normal; pick any vector perpendicular
		// to the new tangent instead.
		normal = vec3Perpendicular(to)
	} else {
		normal = normal.Normalize()
	}
	binormal = to.Cross(normal).Normalize()
	return normal, binormal
}

// safeNormalize returns v/v.Len() and true unless v is non-finite or has
// zero length. Vec3.Normalize alone can return +/-Inf or NaN when the
// squared length overflows or underflows; the arithmetic here stays in
// float64 and uses math.Hypot, which neither squares nor overflows until
// the float32 range limit is exceeded, in which case the components are
// pre-scaled by the largest one. The returned vector is always a finite
// unit vector.
func safeNormalize(v Vec3) (Vec3, bool) {
	if !vec3IsFinite(v) {
		return Vec3{}, false
	}
	x, y, z := float64(v[0]), float64(v[1]), float64(v[2])
	length := math.Hypot(math.Hypot(x, y), z)
	if length == 0 {
		return Vec3{}, false
	}
	if math.IsInf(length, 1) {
		// Every component is near the range limit, so even Hypot cannot
		// represent the length. Divide by the largest-magnitude component
		// first: each one then lies in [-1, 1] and the length is finite.
		m := math.Max(math.Abs(x), math.Max(math.Abs(y), math.Abs(z)))
		x, y, z = x/m, y/m, z/m
		length = math.Hypot(math.Hypot(x, y), z)
	}
	inv := 1.0 / length
	r := Vec3{float64(x * inv), float64(y * inv), float64(z * inv)}
	if !vec3IsFinite(r) || math.Abs(float64(r.Len()-1)) > frameMinNormalLen {
		return Vec3{}, false
	}
	return r, true
}

// vec3Perpendicular returns a unit vector perpendicular to v. It picks the
// world axis least aligned with v and crosses it with v, so the result is
// finite and non-zero for every finite v. A non-finite v is treated as a
// zero vector (any axis is then perpendicular) so no NaN propagates.
func vec3Perpendicular(v Vec3) Vec3 {
	if !vec3IsFinite(v) {
		return Vec3{0, 1, 0}
	}
	var axis Vec3
	if Abs(v[0]) <= Abs(v[1]) && Abs(v[0]) <= Abs(v[2]) {
		axis = Vec3{1, 0, 0}
	} else if Abs(v[1]) <= Abs(v[2]) {
		axis = Vec3{0, 1, 0}
	} else {
		axis = Vec3{0, 0, 1}
	}
	if p, ok := safeNormalize(axis.Cross(v)); ok {
		return p
	}
	return Vec3{0, 1, 0}
}

// vec3IsFinite reports whether every component of v is neither NaN nor
// an infinity.
func vec3IsFinite(v Vec3) bool {
	for _, c := range v {
		if math.IsNaN(float64(c)) || math.IsInf(float64(c), 0) {
			return false
		}
	}
	return true
}
