// This file is generated from mgl32/clip.go; DO NOT EDIT

// Copyright 2020 The go-gl/mathgl Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mgl64

import "math"

// ClipPlane identifies one of the six standard clipping planes of the
// OpenGL-style homogeneous clip volume. The planes are defined in clip space,
// on Vec4 coordinates produced by a projection matrix, before the perspective
// divide (x/w, y/w, z/w). A vertex is on the inside of a plane when its
// signed distance is non-negative.
type ClipPlane int

const (
	// ClipLeft is the -w <= x plane, whose boundary is x = -w.
	ClipLeft ClipPlane = iota
	// ClipRight is the x <= w plane, whose boundary is x = w.
	ClipRight
	// ClipBottom is the -w <= y plane, whose boundary is y = -w.
	ClipBottom
	// ClipTop is the y <= w plane, whose boundary is y = w.
	ClipTop
	// ClipNear is the -w <= z plane, whose boundary is z = -w.
	ClipNear
	// ClipFar is the z <= w plane, whose boundary is z = w.
	ClipFar
)

// ClipVertex is a vertex in homogeneous clip space. V holds the position
// (typically the output of a projection matrix, before the perspective
// divide) and Attrs holds an arbitrary, fixed-size set of scalar vertex
// attributes, such as texture coordinates or colors flattened one value per
// element. Every vertex of a polygon must carry the same number of
// attributes; intersection vertices receive interpolated attribute slices of
// the same length.
type ClipVertex struct {
	V     Vec4
	Attrs []float64
}

// ClipPolygon clips a convex polygon given in homogeneous clip space against
// the standard clip planes, before the perspective divide. Clipping in
// homogeneous space keeps primitives that straddle the near plane (or the
// w = 0 plane behind the camera) geometrically correct, instead of producing
// the huge distortions that result from dividing by a near-zero w first.
//
// poly holds the polygon vertices in order (either winding); it may also
// hold a two-vertex line segment. When planes is empty, all six standard
// planes (-w <= x, y, z <= w) are used; otherwise only the given planes are
// applied, in the given order.
//
// The returned vertices are in the same winding order as the input and form
// a convex polygon that can be rasterized directly or triangulated as a
// triangle fan around its first vertex. New vertices created where an edge
// crosses a plane have their position and attributes linearly interpolated
// along the edge by the plane parameter.
//
// ClipPolygon returns nil when the primitive is clipped away entirely, when
// the result degenerates (fewer than two surviving vertices), or when the
// input is invalid: fewer than two vertices, vertices whose attribute slices
// differ in length, or any non-finite (NaN or infinite) position or
// attribute value. The input slice is not modified and the projection
// matrix APIs are unaffected.
func ClipPolygon(poly []ClipVertex, planes ...ClipPlane) []ClipVertex {
	if len(poly) < 2 {
		return nil
	}

	nAttrs := len(poly[0].Attrs)
	for _, v := range poly {
		if len(v.Attrs) != nAttrs || !isFiniteClipVertex(v) {
			return nil
		}
	}

	// Drop degenerate edges (repeated positions, including the wraparound
	// edge) before clipping so they cannot produce zero-length crossings.
	in := pruneDuplicatePositions(poly)
	if len(in) < 2 {
		return nil
	}

	if len(planes) == 0 {
		planes = []ClipPlane{ClipLeft, ClipRight, ClipBottom, ClipTop, ClipNear, ClipFar}
	}

	for _, plane := range planes {
		if len(in) < 2 {
			return nil
		}
		out := make([]ClipVertex, 0, len(in)+2)

		for i, cur := range in {
			prev := in[(i-1+len(in))%len(in)]
			dPrev := clipPlaneDistance(prev.V, plane)
			dCur := clipPlaneDistance(cur.V, plane)
			prevInside := dPrev >= 0
			curInside := dCur >= 0

			switch {
			case prevInside && curInside:
				// Wholly inside: keep the current endpoint.
				out = append(out, cur)
			case prevInside && !curInside:
				// Leaving the volume: emit only the intersection.
				out = append(out, intersectClipEdge(prev, cur, dPrev, dCur))
			case !prevInside && curInside:
				// Entering the volume: emit the intersection, then the
				// current endpoint.
				out = append(out, intersectClipEdge(prev, cur, dPrev, dCur), cur)
			}
		}

		// Consecutive crossings can land on the same point when an edge
		// runs along a plane; prune those degenerate edges as well.
		in = pruneDuplicatePositions(out)
	}

	if len(in) < 2 {
		return nil
	}
	return in
}

// clipPlaneDistance returns the signed distance of v from the given clip
// plane. It is non-negative on the inside and zero exactly on the boundary,
// so a vertex with w close to zero needs no special handling.
func clipPlaneDistance(v Vec4, plane ClipPlane) float64 {
	switch plane {
	case ClipLeft:
		return v[0] + v[3]
	case ClipRight:
		return v[3] - v[0]
	case ClipBottom:
		return v[1] + v[3]
	case ClipTop:
		return v[3] - v[1]
	case ClipNear:
		return v[2] + v[3]
	case ClipFar:
		return v[3] - v[2]
	default:
		panic("mathgl: invalid ClipPlane")
	}
}

// intersectClipEdge returns the point where the edge from a to b crosses a
// clip plane. da and db are the endpoints' signed plane distances, with
// da >= 0 > db; the intersection parameter t satisfies
// (1-t)*da + t*db == 0, so t = da/(da-db). The position and all attributes
// are linearly interpolated by t.
func intersectClipEdge(a, b ClipVertex, da, db float64) ClipVertex {
	denom := da - db
	if denom == 0 {
		// Defensive fallback: coincident plane distances mean the edge
		// lies on the plane, in which case the inside endpoint is itself
		// a valid point on it and avoids a division by zero.
		return a
	}
	t := da / denom
	return lerpClipVertex(a, b, t)
}

// lerpClipVertex linearly interpolates the position and every attribute of a
// and b by the parameter t: result = (1-t)*a + t*b.
func lerpClipVertex(a, b ClipVertex, t float64) ClipVertex {
	omt := 1 - t
	result := ClipVertex{
		V: Vec4{
			omt*a.V[0] + t*b.V[0],
			omt*a.V[1] + t*b.V[1],
			omt*a.V[2] + t*b.V[2],
			omt*a.V[3] + t*b.V[3],
		},
		Attrs: make([]float64, len(a.Attrs)),
	}
	for i := range a.Attrs {
		result.Attrs[i] = omt*a.Attrs[i] + t*b.Attrs[i]
	}
	return result
}

// isFiniteClipVertex reports whether every component of the position and
// every attribute is finite (neither NaN nor an infinity).
func isFiniteClipVertex(v ClipVertex) bool {
	for i := 0; i < 4; i++ {
		if !isFiniteFloat(v.V[i]) {
			return false
		}
	}
	for _, attr := range v.Attrs {
		if !isFiniteFloat(attr) {
			return false
		}
	}
	return true
}

// isFiniteFloat reports whether f is neither NaN nor infinite.
func isFiniteFloat(f float64) bool {
	return !math.IsNaN(float64(f)) && !math.IsInf(float64(f), 0)
}

// pruneDuplicatePositions removes consecutive vertices that share an
// identical position, including the edge that wraps from the last vertex
// back to the first. Such pairs are degenerate zero-length edges regardless
// of their attributes. The input slice is left untouched.
func pruneDuplicatePositions(poly []ClipVertex) []ClipVertex {
	if len(poly) < 2 {
		return poly
	}

	out := make([]ClipVertex, 0, len(poly))
	for _, v := range poly {
		if len(out) > 0 && out[len(out)-1].V == v.V {
			continue
		}
		out = append(out, v)
	}
	if len(out) > 1 && out[0].V == out[len(out)-1].V {
		out = out[:len(out)-1]
	}
	return out
}
