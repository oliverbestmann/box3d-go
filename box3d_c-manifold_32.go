//go:build arm || (tinygo && wasm)

package b3

import (
	"unsafe"
	"reflect"
)

var _ unsafe.Pointer
var _ reflect.Type

func b3ResizeContactManifolds(tls *_Stack, world2 uintptr, contact uintptr, count2 int32) {
	var manifolds, v2, v6 uintptr
	var oldCount, v3 int32
	var v1 bool
	_, _, _, _, _, _ = manifolds, oldCount, v1, v2, v3, v6
	if v1 = !!(0 <= count2 && count2 <= int32(_B3_MAX_MANIFOLDS)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+7220, __ccgo_ts+7043, int32FromInt32(146))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	oldCount = (*b3Contact)(unsafe.Pointer(contact)).ManifoldCount
	if oldCount != count2 {
		// Zeroed by the allocator.
		v2 = world2
		v3 = oldCount
		if v3 == int32FromInt32(0) {
			goto _4
		}
		if v1 = !!(v3 <= int32FromInt32(_B3_MAX_MANIFOLDS)); !v1 {
			b3InternalAssert(tls, __ccgo_ts+7260, __ccgo_ts+608, int32FromInt32(371))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		__builtin_b3LockMutex(tls, (*b3World)(unsafe.Pointer(v2)).ManifoldAllocatorMutex)
		b3FreeElement(tls, v2+2624+uintptr(v3)*28-uintptr(1)*28, (*b3Contact)(unsafe.Pointer(contact)).Manifolds)
		__builtin_b3UnlockMutex(tls, (*b3World)(unsafe.Pointer(v2)).ManifoldAllocatorMutex)
	_4:
		;
		v2 = world2
		v3 = count2
		if v3 == int32FromInt32(0) {
			v6 = uintptrFromInt32(0)
			goto _9
		}
		if v1 = !!(v3 <= int32FromInt32(_B3_MAX_MANIFOLDS)); !v1 {
			b3InternalAssert(tls, __ccgo_ts+7260, __ccgo_ts+608, int32FromInt32(354))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		__builtin_b3LockMutex(tls, (*b3World)(unsafe.Pointer(v2)).ManifoldAllocatorMutex)
		manifolds = b3AllocateElement(tls, v2+2624+uintptr(v3)*28-uintptr(1)*28)
		__builtin_b3UnlockMutex(tls, (*b3World)(unsafe.Pointer(v2)).ManifoldAllocatorMutex)
		memset(tls, manifolds, 0, uint32(uint32FromInt32(v3)*uint32(268)))
		v6 = manifolds
		goto _9
	_9:
		(*b3Contact)(unsafe.Pointer(contact)).Manifolds = v6
		(*b3Contact)(unsafe.Pointer(contact)).ManifoldCount = count2
	} else {
		if count2 > 0 {
			memset(tls, (*b3Contact)(unsafe.Pointer(contact)).Manifolds, 0, uint32(uint32FromInt32(count2)*uint32(268)))
		}
	}
}

func b3UpdateRecycledManifolds(tls *_Stack, contact uintptr, bodySimA uintptr, bodySimB uintptr) {
	var b6, c, dc, dp, normal, rA, rB, t1, t2, t3, v10, v12, v13, v15, v17, v18, v20, v21, v31, v32, v33, v35, v37, v38, v40, v42, v43, v45, v46, v59, v6, v64, v65, v68, v69, v7, v71, v72, v73, v75, v76, v77, v79, v8, v80 Vec3
	var dqA, dqB, q, v1, v2, v24, v26, v27, v29, v30, v4, v49, v5, v51, v54 Quat
	var manifold, manifolds, mp uintptr
	var manifoldCount, manifoldIndex, pointCount, pointIndex int32
	var matrixA, matrixB, v52, v55, v63, v67 Matrix3
	var xw, xx, xy, xz, yw, yy, yz, zw, zz, v11, v16, v22, v36, v41, v47, v81 float32
	var v57, v58 Pos
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b6, c, dc, dp, dqA, dqB, manifold, manifoldCount, manifoldIndex, manifolds, matrixA, matrixB, mp, normal, pointCount, pointIndex, q, rA, rB, t1, t2, t3, xw, xx, xy, xz, yw, yy, yz, zw, zz, v1, v10, v11, v12, v13, v15, v16, v17, v18, v2, v20, v21, v22, v24, v26, v27, v29, v30, v31, v32, v33, v35, v36, v37, v38, v4, v40, v41, v42, v43, v45, v46, v47, v49, v5, v51, v52, v54, v55, v57, v58, v59, v6, v63, v64, v65, v67, v68, v69, v7, v71, v72, v73, v75, v76, v77, v79, v8, v80, v81
	v1 = (*b3Contact)(unsafe.Pointer(contact)).CachedRotationA
	v2 = Quat{
		V: Vec3{
			X: -v1.V.X,
			Y: -v1.V.Y,
			Z: -v1.V.Z,
		},
		S: v1.S,
	}
	goto _3
_3:
	v4 = (*b3BodySim)(unsafe.Pointer(bodySimA)).Transform.Q
	v5 = v2
	v6 = v4.V
	v7 = v5.V
	c.X = float32(v6.Y*v7.Z) - float32(v6.Z*v7.Y)
	c.Y = float32(v6.Z*v7.X) - float32(v6.X*v7.Z)
	c.Z = float32(v6.X*v7.Y) - float32(v6.Y*v7.X)
	v8 = c
	goto _9
_9:
	t1 = v8
	v10 = t1
	v11 = v4.S
	v12 = v5.V
	v13 = Vec3{
		X: v10.X + float32(v11*v12.X),
		Y: v10.Y + float32(v11*v12.Y),
		Z: v10.Z + float32(v11*v12.Z),
	}
	goto _14
_14:
	t2 = v13
	v15 = t2
	v16 = v5.S
	v17 = v4.V
	v18 = Vec3{
		X: v15.X + float32(v16*v17.X),
		Y: v15.Y + float32(v16*v17.Y),
		Z: v15.Z + float32(v16*v17.Z),
	}
	goto _19
_19:
	t3 = v18
	v20 = v4.V
	v21 = v5.V
	v22 = float32(v20.X*v21.X) + float32(v20.Y*v21.Y) + float32(v20.Z*v21.Z)
	goto _23
_23:
	q = Quat{
		V: t3,
		S: float32(v4.S*v5.S) - v22,
	}
	v24 = q
	goto _25
_25:
	dqA = v24
	v26 = (*b3Contact)(unsafe.Pointer(contact)).CachedRotationB
	v27 = Quat{
		V: Vec3{
			X: -v26.V.X,
			Y: -v26.V.Y,
			Z: -v26.V.Z,
		},
		S: v26.S,
	}
	goto _28
_28:
	v29 = (*b3BodySim)(unsafe.Pointer(bodySimB)).Transform.Q
	v30 = v27
	v31 = v29.V
	v32 = v30.V
	c.X = float32(v31.Y*v32.Z) - float32(v31.Z*v32.Y)
	c.Y = float32(v31.Z*v32.X) - float32(v31.X*v32.Z)
	c.Z = float32(v31.X*v32.Y) - float32(v31.Y*v32.X)
	v33 = c
	goto _34
_34:
	t1 = v33
	v35 = t1
	v36 = v29.S
	v37 = v30.V
	v38 = Vec3{
		X: v35.X + float32(v36*v37.X),
		Y: v35.Y + float32(v36*v37.Y),
		Z: v35.Z + float32(v36*v37.Z),
	}
	goto _39
_39:
	t2 = v38
	v40 = t2
	v41 = v30.S
	v42 = v29.V
	v43 = Vec3{
		X: v40.X + float32(v41*v42.X),
		Y: v40.Y + float32(v41*v42.Y),
		Z: v40.Z + float32(v41*v42.Z),
	}
	goto _44
_44:
	t3 = v43
	v45 = v29.V
	v46 = v30.V
	v47 = float32(v45.X*v46.X) + float32(v45.Y*v46.Y) + float32(v45.Z*v46.Z)
	goto _48
_48:
	q = Quat{
		V: t3,
		S: float32(v29.S*v30.S) - v47,
	}
	v49 = q
	goto _50
_50:
	dqB = v49
	v51 = dqA
	xx = float32(v51.V.X * v51.V.X)
	yy = float32(v51.V.Y * v51.V.Y)
	zz = float32(v51.V.Z * v51.V.Z)
	xy = float32(v51.V.X * v51.V.Y)
	xz = float32(v51.V.X * v51.V.Z)
	xw = float32(v51.V.X * v51.S)
	yz = float32(v51.V.Y * v51.V.Z)
	yw = float32(v51.V.Y * v51.S)
	zw = float32(v51.V.Z * v51.S)
	v52 = Matrix3{
		Cx: Vec3{
			X: float32FromFloat32(1) - float32(float32FromFloat32(2)*(yy+zz)),
			Y: float32(float32FromFloat32(2) * (xy + zw)),
			Z: float32(float32FromFloat32(2) * (xz - yw)),
		},
		Cy: Vec3{
			X: float32(float32FromFloat32(2) * (xy - zw)),
			Y: float32FromFloat32(1) - float32(float32FromFloat32(2)*(xx+zz)),
			Z: float32(float32FromFloat32(2) * (yz + xw)),
		},
		Cz: Vec3{
			X: float32(float32FromFloat32(2) * (xz + yw)),
			Y: float32(float32FromFloat32(2) * (yz - xw)),
			Z: float32FromFloat32(1) - float32(float32FromFloat32(2)*(xx+yy)),
		},
	}
	goto _53
_53:
	matrixA = v52
	v54 = dqB
	xx = float32(v54.V.X * v54.V.X)
	yy = float32(v54.V.Y * v54.V.Y)
	zz = float32(v54.V.Z * v54.V.Z)
	xy = float32(v54.V.X * v54.V.Y)
	xz = float32(v54.V.X * v54.V.Z)
	xw = float32(v54.V.X * v54.S)
	yz = float32(v54.V.Y * v54.V.Z)
	yw = float32(v54.V.Y * v54.S)
	zw = float32(v54.V.Z * v54.S)
	v55 = Matrix3{
		Cx: Vec3{
			X: float32FromFloat32(1) - float32(float32FromFloat32(2)*(yy+zz)),
			Y: float32(float32FromFloat32(2) * (xy + zw)),
			Z: float32(float32FromFloat32(2) * (xz - yw)),
		},
		Cy: Vec3{
			X: float32(float32FromFloat32(2) * (xy - zw)),
			Y: float32FromFloat32(1) - float32(float32FromFloat32(2)*(xx+zz)),
			Z: float32(float32FromFloat32(2) * (yz + xw)),
		},
		Cz: Vec3{
			X: float32(float32FromFloat32(2) * (xz + yw)),
			Y: float32(float32FromFloat32(2) * (yz - xw)),
			Z: float32FromFloat32(1) - float32(float32FromFloat32(2)*(xx+yy)),
		},
	}
	goto _56
_56:
	matrixB = v55
	v57 = (*b3BodySim)(unsafe.Pointer(bodySimB)).Center
	v58 = (*b3BodySim)(unsafe.Pointer(bodySimA)).Center
	v59 = Vec3{
		X: v57.X - v58.X,
		Y: v57.Y - v58.Y,
		Z: v57.Z - v58.Z,
	}
	goto _60
_60:
	// Minimize round-off.
	dc = v59
	manifoldCount = (*b3Contact)(unsafe.Pointer(contact)).ManifoldCount
	manifolds = (*b3Contact)(unsafe.Pointer(contact)).Manifolds
	manifoldIndex = 0
	for {
		if !(manifoldIndex < manifoldCount) {
			break
		}
		manifold = manifolds + uintptr(manifoldIndex)*268
		normal = (*Manifold)(unsafe.Pointer(manifold)).Normal
		pointCount = (*Manifold)(unsafe.Pointer(manifold)).PointCount
		pointIndex = 0
		for {
			if !(pointIndex < pointCount) {
				break
			}
			// Keep anchors but update separation, same as sub-stepping. This eliminates jitter.
			mp = manifold + uintptr(pointIndex)*56
			v63 = matrixA
			v64 = (*ManifoldPoint)(unsafe.Pointer(mp)).AnchorA
			b6 = Vec3{
				X: float32(v63.Cx.X*v64.X) + float32(v63.Cy.X*v64.Y) + float32(v63.Cz.X*v64.Z),
				Y: float32(v63.Cx.Y*v64.X) + float32(v63.Cy.Y*v64.Y) + float32(v63.Cz.Y*v64.Z),
				Z: float32(v63.Cx.Z*v64.X) + float32(v63.Cy.Z*v64.Y) + float32(v63.Cz.Z*v64.Z),
			}
			v65 = b6
			goto _66
		_66:
			rA = v65
			v67 = matrixB
			v68 = (*ManifoldPoint)(unsafe.Pointer(mp)).AnchorB
			b6 = Vec3{
				X: float32(v67.Cx.X*v68.X) + float32(v67.Cy.X*v68.Y) + float32(v67.Cz.X*v68.Z),
				Y: float32(v67.Cx.Y*v68.X) + float32(v67.Cy.Y*v68.Y) + float32(v67.Cz.Y*v68.Z),
				Z: float32(v67.Cx.Z*v68.X) + float32(v67.Cy.Z*v68.Y) + float32(v67.Cz.Z*v68.Z),
			}
			v69 = b6
			goto _70
		_70:
			rB = v69
			v71 = rB
			v72 = rA
			v73 = Vec3{
				X: v71.X - v72.X,
				Y: v71.Y - v72.Y,
				Z: v71.Z - v72.Z,
			}
			goto _74
		_74:
			v75 = dc
			v76 = v73
			v77 = Vec3{
				X: v75.X + v76.X,
				Y: v75.Y + v76.Y,
				Z: v75.Z + v76.Z,
			}
			goto _78
		_78:
			dp = v77
			v79 = dp
			v80 = normal
			v81 = float32(v79.X*v80.X) + float32(v79.Y*v80.Y) + float32(v79.Z*v80.Z)
			goto _82
		_82:
			(*ManifoldPoint)(unsafe.Pointer(mp)).Separation = (*ManifoldPoint)(unsafe.Pointer(mp)).BaseSeparation + v81
			(*ManifoldPoint)(unsafe.Pointer(mp)).NormalVelocity = float32FromFloat32(0)
			(*ManifoldPoint)(unsafe.Pointer(mp)).Persisted = boolUint8(true1 != 0)
			goto _62
		_62:
			;
			pointIndex = pointIndex + 1
		}
		goto _61
	_61:
		;
		manifoldIndex = manifoldIndex + 1
	}
}

// C documentation
//
//	// Reduce the manifold points to a maximum of 4 points.
//	// Note: this modifies the input point array to improve performance
func b3ReduceManifoldPoints(tls *_Stack, manifold uintptr, capacity int32, points uintptr, count int32) {
	var a10, a8, a9, b5, b6, bestScore, bestSignedArea, bias, c1, distanceSquared, lengthSquared, s, score, score1, score2, score3, separation, sign, signedArea, speculativeDistance, tolSqr, u1, u2, u3, v11, v20, v23, v28, v30, v31, v32, v34, v51, v53, v54, v56 float32
	var a11, b7, ba, c, c2, d, normal, p, p1, p2, p3, searchDirection, u, v1, v10, v14, v15, v16, v18, v19, v2, v22, v24, v25, v27, v3, v36, v37, v38, v41, v42, v43, v45, v46, v47, v49, v5, v50, v6, v60, v61, v62, v64, v9 Vec3
	var bestIndex, i, index, index1, index2, index3 int32
	var pt uintptr
	var v35 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a10, a11, a8, a9, b5, b6, b7, ba, bestIndex, bestScore, bestSignedArea, bias, c, c1, c2, d, distanceSquared, i, index, index1, index2, index3, lengthSquared, normal, p, p1, p2, p3, pt, s, score, score1, score2, score3, searchDirection, separation, sign, signedArea, speculativeDistance, tolSqr, u, u1, u2, u3, v1, v10, v11, v14, v15, v16, v18, v19, v2, v20, v22, v23, v24, v25, v27, v28, v3, v30, v31, v32, v34, v35, v36, v37, v38, v41, v42, v43, v45, v46, v47, v49, v5, v50, v51, v53, v54, v56, v6, v60, v61, v62, v64, v9
	if capacity < int32(4) {
		return
	}
	if count <= int32(4) {
		i = 0
		for {
			if !(i < count) {
				break
			}
			*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points+uintptr(i)*28)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(i)*28))
			goto _1
		_1:
			;
			i = i + 1
		}
		(*LocalManifold)(unsafe.Pointer(manifold)).PointCount = count
		return
	}
	normal = (*LocalManifold)(unsafe.Pointer(manifold)).Normal
	// float linearSlop = B3_LINEAR_SLOP;
	speculativeDistance = float32(float32FromFloat32(4) * float32(float32FromFloat32(0.005)*b3GetLengthUnitsPerMeter(tls)))
	tolSqr = float32(speculativeDistance * speculativeDistance)
	// This bias is very important for contact point consistency across time steps.
	// It creates a pecking order to avoid flickering between candidates with similar scores.
	bias = float32FromFloat32(0.95)
	// Step 1: find extreme point that is touching
	bestIndex = -int32(1)
	bestScore = -float32FromFloat32(3.4028234663852886e+38)
	v2 = normal
	if v2.X < -float32FromFloat32(0.5) || float32FromFloat32(0.5) < v2.X {
		a8 = float32FromFloat32(0.67)
		b5 = -float32FromFloat32(0.42)
		p = Vec3{
			X: float32(a8*v2.Y) + float32(b5*v2.Z),
			Y: float32(-a8 * v2.X),
			Z: float32(-b5 * v2.X),
		}
	} else {
		if v2.Y < -float32FromFloat32(0.5) || float32FromFloat32(0.5) < v2.Y {
			a9 = float32FromFloat32(0.67)
			c1 = -float32FromFloat32(0.42)
			p = Vec3{
				X: float32(a9 * v2.Y),
				Y: float32(-a9*v2.X) + float32(c1*v2.Z),
				Z: float32(-c1 * v2.Y),
			}
		} else {
			a10 = float32FromFloat32(0.67)
			b6 = -float32FromFloat32(0.42)
			p = Vec3{
				X: float32(a10 * v2.Z),
				Y: float32(b6 * v2.Z),
				Z: float32(-a10*v2.X) - float32(b6*v2.Y),
			}
		}
	}
	v5 = p
	lengthSquared = float32(v5.X*v5.X) + float32(v5.Y*v5.Y) + float32(v5.Z*v5.Z)
	if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
		s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
		u = Vec3{
			X: float32(s * v5.X),
			Y: float32(s * v5.Y),
			Z: float32(s * v5.Z),
		}
		v6 = u
		goto _7
	}
	v6 = Vec3{}
	goto _7
_7:
	v3 = v6
	goto _4
_4:
	// Arbitrary tangent direction
	// b3Vec3 perp1 = b3Perp( normal );
	// b3Vec3 perp2 = b3Cross( perp1, normal );
	// b3Vec3 searchDirection = -0.4535961214255773f * perp1 + 0.8912073600614354f * perp2;
	searchDirection = v3
	index = 0
	for {
		if !(index < count) {
			break
		}
		pt = points + uintptr(index)*28
		if (*LocalManifoldPoint)(unsafe.Pointer(pt)).Separation > speculativeDistance {
			goto _8
		}
		v2 = searchDirection
		v3 = (*LocalManifoldPoint)(unsafe.Pointer(pt)).Point
		v11 = float32(v2.X*v3.X) + float32(v2.Y*v3.Y) + float32(v2.Z*v3.Z)
		goto _12
	_12:
		// The deeper the better
		score = -(*LocalManifoldPoint)(unsafe.Pointer(pt)).Separation + v11
		if float32(bias*score) > bestScore {
			bestIndex = index
			bestScore = score
		}
		goto _8
	_8:
		;
		index = index + 1
	}
	if bestIndex == -int32(1) {
		(*LocalManifold)(unsafe.Pointer(manifold)).PointCount = 0
		return
	}
	*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(bestIndex)*28))
	(*LocalManifold)(unsafe.Pointer(manifold)).PointCount = int32(1)
	// Remove best point from array
	*(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(bestIndex)*28)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(count-int32(1))*28))
	count = count - int32(1)
	a11 = (*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points))).Point
	// Step 2: Find farthest point in 2D
	bestScore = float32FromFloat32(0)
	bestIndex = -int32(1)
	index1 = 0
	for {
		if !(index1 < count) {
			break
		}
		p1 = (*(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(index1)*28))).Point
		v2 = p1
		v3 = a11
		v5 = Vec3{
			X: v2.X - v3.X,
			Y: v2.Y - v3.Y,
			Z: v2.Z - v3.Z,
		}
		goto _17
	_17:
		d = v5
		v6 = d
		v9 = normal
		v11 = float32(v6.X*v9.X) + float32(v6.Y*v9.Y) + float32(v6.Z*v9.Z)
		goto _21
	_21:
		v10 = d
		v20 = v11
		v14 = normal
		v15 = Vec3{
			X: v10.X - float32(v20*v14.X),
			Y: v10.Y - float32(v20*v14.Y),
			Z: v10.Z - float32(v20*v14.Z),
		}
		goto _26
	_26:
		v1 = v15
		v16 = v1
		v23 = float32(v16.X*v16.X) + float32(v16.Y*v16.Y) + float32(v16.Z*v16.Z)
		goto _29
	_29:
		distanceSquared = v23
		v28 = float32FromFloat32(0)
		v30 = -(*(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(index1)*28))).Separation
		if v28 > v30 {
			v32 = v28
		} else {
			v32 = v30
		}
		v31 = v32
		goto _33
	_33:
		separation = v31
		score1 = distanceSquared + float32(float32(float32FromFloat32(4)*separation)*separation)
		if float32(bias*score1) > bestScore {
			bestScore = score1
			bestIndex = index1
		}
		goto _13
	_13:
		;
		index1 = index1 + 1
	}
	if bestScore < tolSqr {
		return
	}
	if v35 = !!(0 <= bestIndex && bestIndex < count); !v35 {
		b3InternalAssert(tls, __ccgo_ts+9456, __ccgo_ts+9377, int32FromInt32(886))
	}
	_ = v35 || bool(int32FromInt32(0) != 0)
	*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points+1*28)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(bestIndex)*28))
	(*LocalManifold)(unsafe.Pointer(manifold)).PointCount = int32(2)
	// Remove best point from array
	*(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(bestIndex)*28)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(count-int32(1))*28))
	count = count - int32(1)
	b7 = (*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points+1*28))).Point
	// Step 3: Find the point with the maximum triangular area
	bestScore = tolSqr
	bestIndex = -int32(1)
	bestSignedArea = float32FromFloat32(0)
	v2 = b7
	v3 = a11
	v5 = Vec3{
		X: v2.X - v3.X,
		Y: v2.Y - v3.Y,
		Z: v2.Z - v3.Z,
	}
	goto _39
_39:
	ba = v5
	index2 = 0
	for {
		if !(index2 < count) {
			break
		}
		p2 = (*(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(index2)*28))).Point
		v6 = p2
		v9 = a11
		v10 = Vec3{
			X: v6.X - v9.X,
			Y: v6.Y - v9.Y,
			Z: v6.Z - v9.Z,
		}
		goto _44
	_44:
		v14 = ba
		v15 = v10
		c.X = float32(v14.Y*v15.Z) - float32(v14.Z*v15.Y)
		c.Y = float32(v14.Z*v15.X) - float32(v14.X*v15.Z)
		c.Z = float32(v14.X*v15.Y) - float32(v14.Y*v15.X)
		v16 = c
		goto _48
	_48:
		v18 = normal
		v19 = v16
		v11 = float32(v18.X*v19.X) + float32(v18.Y*v19.Y) + float32(v18.Z*v19.Z)
		goto _52
	_52:
		signedArea = v11
		v20 = signedArea
		if v20 < float32FromInt32(0) {
			v28 = -v20
		} else {
			v28 = v20
		}
		v23 = v28
		goto _55
	_55:
		score2 = v23
		if float32(bias*score2) >= bestScore {
			bestScore = score2
			bestIndex = index2
			bestSignedArea = signedArea
		}
		goto _40
	_40:
		;
		index2 = index2 + 1
	}
	if bestIndex == -int32(1) {
		return
	}
	if v35 = !!(bestIndex != -int32FromInt32(1)); !v35 {
		b3InternalAssert(tls, __ccgo_ts+9492, __ccgo_ts+9377, int32FromInt32(919))
	}
	_ = v35 || bool(int32FromInt32(0) != 0)
	*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points+2*28)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(bestIndex)*28))
	(*LocalManifold)(unsafe.Pointer(manifold)).PointCount = int32(3)
	*(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(bestIndex)*28)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(count-int32(1))*28))
	count = count - int32(1)
	c2 = (*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points+2*28))).Point
	// Step 4: get the point that adds the most area outside the current triangle
	bestScore = tolSqr
	bestIndex = -int32(1)
	if bestSignedArea < float32FromFloat32(0) {
		v11 = -float32FromFloat32(1)
	} else {
		v11 = float32FromFloat32(1)
	}
	sign = v11
	index3 = 0
	for {
		if !(index3 < count) {
			break
		}
		p3 = (*(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(index3)*28))).Point
		v2 = p3
		v3 = a11
		v5 = Vec3{
			X: v2.X - v3.X,
			Y: v2.Y - v3.Y,
			Z: v2.Z - v3.Z,
		}
		goto _63
	_63:
		v6 = v5
		v9 = ba
		c.X = float32(v6.Y*v9.Z) - float32(v6.Z*v9.Y)
		c.Y = float32(v6.Z*v9.X) - float32(v6.X*v9.Z)
		c.Z = float32(v6.X*v9.Y) - float32(v6.Y*v9.X)
		v10 = c
		goto _67
	_67:
		v14 = normal
		v15 = v10
		v20 = float32(v14.X*v15.X) + float32(v14.Y*v15.Y) + float32(v14.Z*v15.Z)
		goto _71
	_71:
		u1 = float32(sign * v20)
		v16 = p3
		v18 = b7
		v19 = Vec3{
			X: v16.X - v18.X,
			Y: v16.Y - v18.Y,
			Z: v16.Z - v18.Z,
		}
		goto _75
	_75:
		v22 = c2
		v24 = b7
		v25 = Vec3{
			X: v22.X - v24.X,
			Y: v22.Y - v24.Y,
			Z: v22.Z - v24.Z,
		}
		goto _79
	_79:
		v27 = v19
		v36 = v25
		c.X = float32(v27.Y*v36.Z) - float32(v27.Z*v36.Y)
		c.Y = float32(v27.Z*v36.X) - float32(v27.X*v36.Z)
		c.Z = float32(v27.X*v36.Y) - float32(v27.Y*v36.X)
		v37 = c
		goto _83
	_83:
		v38 = normal
		v41 = v37
		v23 = float32(v38.X*v41.X) + float32(v38.Y*v41.Y) + float32(v38.Z*v41.Z)
		goto _87
	_87:
		u2 = float32(sign * v23)
		v42 = p3
		v43 = c2
		v45 = Vec3{
			X: v42.X - v43.X,
			Y: v42.Y - v43.Y,
			Z: v42.Z - v43.Z,
		}
		goto _91
	_91:
		v46 = a11
		v47 = c2
		v49 = Vec3{
			X: v46.X - v47.X,
			Y: v46.Y - v47.Y,
			Z: v46.Z - v47.Z,
		}
		goto _95
	_95:
		v50 = v45
		v60 = v49
		c.X = float32(v50.Y*v60.Z) - float32(v50.Z*v60.Y)
		c.Y = float32(v50.Z*v60.X) - float32(v50.X*v60.Z)
		c.Z = float32(v50.X*v60.Y) - float32(v50.Y*v60.X)
		v61 = c
		goto _99
	_99:
		v62 = normal
		v64 = v61
		v28 = float32(v62.X*v64.X) + float32(v62.Y*v64.Y) + float32(v62.Z*v64.Z)
		goto _103
	_103:
		u3 = float32(sign * v28)
		v30 = u2
		v31 = u3
		if v30 > v31 {
			v34 = v30
		} else {
			v34 = v31
		}
		v32 = v34
		goto _107
	_107:
		v51 = u1
		v53 = v32
		if v51 > v53 {
			v56 = v51
		} else {
			v56 = v53
		}
		v54 = v56
		goto _112
	_112:
		score3 = v54
		if float32(bias*score3) > bestScore {
			bestScore = score3
			bestIndex = index3
		}
		goto _59
	_59:
		;
		index3 = index3 + 1
	}
	if bestIndex != -int32(1) {
		*(*LocalManifoldPoint)(unsafe.Add(nil, (*LocalManifold)(unsafe.Pointer(manifold)).points+uintptr((*LocalManifold)(unsafe.Pointer(manifold)).PointCount)*28)) = *(*LocalManifoldPoint)(unsafe.Add(nil, points+uintptr(bestIndex)*28))
		*(*int32)(unsafe.Add(nil, manifold+28)) += int32(1)
	}
}

func b3GetMaxManifoldPoints(tls *_Stack) (r int32) {
	return int32(_B3_MAX_MANIFOLD_POINTS)
}

// C documentation
//
//	// Get the contiguous manifold array that trails the constraint.
func b3GetManifoldsW(tls *_Stack, c uintptr) (r uintptr) {
	return c + uintptrFromInt32(1)*424
}
