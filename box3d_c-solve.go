//go:build !(arm || (tinygo && wasm))

package b3

import (
	"unsafe"
	"reflect"
)

var _ unsafe.Pointer
var _ reflect.Type

// C documentation
//
//	// Solve contacts: normal, friction and rolling resistance.
func b3SolveContacts_Overflow(tls *_Stack, context uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var P, P1, b8, c, d, deltaImpulse2, dp, ds, normal, oldImpulse1, rA, rA1, rB, rB1, t1, t2, t3, tangent1, tangent2, vA, vB, vr, vrA, vrA1, vrB, vrB1, wA, wB, v11, v12, v13, v14, v16, v18, v19, v21, v22, v23, v25, v27, v29, v30, v33, v34, v35, v36, v38, v4, v40, v41, v43, v44, v45, v47, v49, v5, v51, v52, v54, v55, v56, v58, v59, v6, v60, v62, v63, v67, v68, v69, v71, v72, v73, v75, v76, v77, v79, v80, v81, v83, v84, v85, v87, v88 Vec3
	var b10, c1, deltaImpulse3, newImpulse1, tm, vt, v245, v246, v248, v249 Vec2
	var color, constraint, contactConstraint, contactConstraints, cp, stateA, stateB, states, world, v2, v3 uintptr
	var contactCount, i, indexA, indexB, j, manifoldCount, pointCount, pointIndex int32
	var deltaImpulse, deltaImpulse1, friction, inv_h, lengthSquared, mA, mB, magSqr, maxImpulse, maxImpulse1, maxImpulse2, newImpulse, oldImpulse, rollingResistance, s4, scale, totalNormalImpulse, totalTwistLimit, twistSpeed, velocityBias, vn, v17, v28, v39, v50, v64, v66, v89, v91, v92, v93, v95 float32
	var dqA, dqB, v10, v32 Quat
	var iA, iB, v109 Matrix3
	var v244 b3Matrix2
	var _ /* dummyState at bp+0 */ b3BodyState
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, P1, b10, b8, c, c1, color, constraint, contactConstraint, contactConstraints, contactCount, cp, d, deltaImpulse, deltaImpulse1, deltaImpulse2, deltaImpulse3, dp, dqA, dqB, ds, friction, i, iA, iB, indexA, indexB, inv_h, j, lengthSquared, mA, mB, magSqr, manifoldCount, maxImpulse, maxImpulse1, maxImpulse2, newImpulse, newImpulse1, normal, oldImpulse, oldImpulse1, pointCount, pointIndex, rA, rA1, rB, rB1, rollingResistance, s4, scale, stateA, stateB, states, t1, t2, t3, tangent1, tangent2, tm, totalNormalImpulse, totalTwistLimit, twistSpeed, vA, vB, velocityBias, vn, vr, vrA, vrA1, vrB, vrB1, vt, wA, wB, world, v10, v109, v11, v12, v13, v14, v16, v17, v18, v19, v2, v21, v22, v23, v244, v245, v246, v248, v249, v25, v27, v28, v29, v3, v30, v32, v33, v34, v35, v36, v38, v39, v4, v40, v41, v43, v44, v45, v47, v49, v5, v50, v51, v52, v54, v55, v56, v58, v59, v6, v60, v62, v63, v64, v66, v67, v68, v69, v71, v72, v73, v75, v76, v77, v79, v80, v81, v83, v84, v85, v87, v88, v89, v91, v92, v93, v95
	world = (*b3StepContext)(unsafe.Pointer(context)).World
	color = world + 1168 + uintptr(int32FromInt32(_B3_GRAPH_COLOR_COUNT)-int32FromInt32(1))*120
	contactConstraints = (*b3GraphColor)(unsafe.Pointer(color)).ContactConstraints
	states = (*b3StepContext)(unsafe.Pointer(context)).States
	// This is a dummy state to represent a static body because static bodies have no solver body.
	*(*b3BodyState)(unsafe.Add(nil, bp)) = b3_identityBodyState
	contactCount = (*b3GraphColor)(unsafe.Pointer(color)).Contacts.Count
	inv_h = (*b3StepContext)(unsafe.Pointer(context)).Inv_h
	i = 0
	for {
		if !(i < contactCount) {
			break
		}
		contactConstraint = contactConstraints + uintptr(i)*168
		manifoldCount = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).ManifoldCount
		indexA = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).IndexA
		indexB = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).IndexB
		mA = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).InvMassA
		iA = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).InvIA
		mB = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).InvMassB
		iB = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).InvIB
		if indexA == -int32(1) {
			v2 = bp
		} else {
			v2 = states + uintptr(indexA)*64
		}
		stateA = v2
		vA = (*b3BodyState)(unsafe.Pointer(stateA)).LinearVelocity
		wA = (*b3BodyState)(unsafe.Pointer(stateA)).AngularVelocity
		dqA = (*b3BodyState)(unsafe.Pointer(stateA)).DeltaRotation
		if indexB == -int32(1) {
			v3 = bp
		} else {
			v3 = states + uintptr(indexB)*64
		}
		stateB = v3
		vB = (*b3BodyState)(unsafe.Pointer(stateB)).LinearVelocity
		wB = (*b3BodyState)(unsafe.Pointer(stateB)).AngularVelocity
		dqB = (*b3BodyState)(unsafe.Pointer(stateB)).DeltaRotation
		v4 = (*b3BodyState)(unsafe.Pointer(stateB)).DeltaPosition
		v5 = (*b3BodyState)(unsafe.Pointer(stateA)).DeltaPosition
		v6 = Vec3{
			X: v4.X - v5.X,
			Y: v4.Y - v5.Y,
			Z: v4.Z - v5.Z,
		}
		goto _7
	_7:
		dp = v6
		friction = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).Friction
		rollingResistance = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).RollingResistance
		j = 0
		for {
			if !(j < manifoldCount) {
				break
			}
			constraint = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).Constraints + uintptr(j)*324
			pointCount = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).PointCount
			normal = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).Normal
			totalNormalImpulse = float32FromFloat32(0)
			totalTwistLimit = float32FromFloat32(0)
			pointIndex = 0
			for {
				if !(pointIndex < pointCount) {
					break
				}
				cp = constraint + uintptr(pointIndex)*52
				// Fixed anchor points for applying impulses
				rA = (*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).RA
				rB = (*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).RB
				v10 = dqB
				v11 = rB
				v12 = v10.V
				v13 = v11
				c.X = float32(v12.Y*v13.Z) - float32(v12.Z*v13.Y)
				c.Y = float32(v12.Z*v13.X) - float32(v12.X*v13.Z)
				c.Z = float32(v12.X*v13.Y) - float32(v12.Y*v13.X)
				v14 = c
				goto _15
			_15:
				t1 = v14
				v16 = t1
				v17 = v10.S
				v18 = v11
				v19 = Vec3{
					X: v16.X + float32(v17*v18.X),
					Y: v16.Y + float32(v17*v18.Y),
					Z: v16.Z + float32(v17*v18.Z),
				}
				goto _20
			_20:
				t2 = v19
				v21 = v10.V
				v22 = t2
				c.X = float32(v21.Y*v22.Z) - float32(v21.Z*v22.Y)
				c.Y = float32(v21.Z*v22.X) - float32(v21.X*v22.Z)
				c.Z = float32(v21.X*v22.Y) - float32(v21.Y*v22.X)
				v23 = c
				goto _24
			_24:
				t3 = v23
				v27 = v11
				v28 = float32FromFloat32(2)
				v29 = t3
				v30 = Vec3{
					X: v27.X + float32(v28*v29.X),
					Y: v27.Y + float32(v28*v29.Y),
					Z: v27.Z + float32(v28*v29.Z),
				}
				goto _31
			_31:
				v25 = v30
				goto _26
			_26:
				v32 = dqA
				v33 = rA
				v34 = v32.V
				v35 = v33
				c.X = float32(v34.Y*v35.Z) - float32(v34.Z*v35.Y)
				c.Y = float32(v34.Z*v35.X) - float32(v34.X*v35.Z)
				c.Z = float32(v34.X*v35.Y) - float32(v34.Y*v35.X)
				v36 = c
				goto _37
			_37:
				t1 = v36
				v38 = t1
				v39 = v32.S
				v40 = v33
				v41 = Vec3{
					X: v38.X + float32(v39*v40.X),
					Y: v38.Y + float32(v39*v40.Y),
					Z: v38.Z + float32(v39*v40.Z),
				}
				goto _42
			_42:
				t2 = v41
				v43 = v32.V
				v44 = t2
				c.X = float32(v43.Y*v44.Z) - float32(v43.Z*v44.Y)
				c.Y = float32(v43.Z*v44.X) - float32(v43.X*v44.Z)
				c.Z = float32(v43.X*v44.Y) - float32(v43.Y*v44.X)
				v45 = c
				goto _46
			_46:
				t3 = v45
				v49 = v33
				v50 = float32FromFloat32(2)
				v51 = t3
				v52 = Vec3{
					X: v49.X + float32(v50*v51.X),
					Y: v49.Y + float32(v50*v51.Y),
					Z: v49.Z + float32(v50*v51.Z),
				}
				goto _53
			_53:
				v47 = v52
				goto _48
			_48:
				v54 = v25
				v55 = v47
				v56 = Vec3{
					X: v54.X - v55.X,
					Y: v54.Y - v55.Y,
					Z: v54.Z - v55.Z,
				}
				goto _57
			_57:
				v58 = dp
				v59 = v56
				v60 = Vec3{
					X: v58.X + v59.X,
					Y: v58.Y + v59.Y,
					Z: v58.Z + v59.Z,
				}
				goto _61
			_61:
				// compute current separation
				// this is subject to round-off error if the anchor is far from the body center of mass
				ds = v60
				v62 = ds
				v63 = normal
				v64 = float32(v62.X*v63.X) + float32(v62.Y*v63.Y) + float32(v62.Z*v63.Z)
				goto _65
			_65:
				s4 = v64 + (*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).BaseSeparation
				if s4 > float32FromFloat32(0) {
					v66 = float32(s4 * inv_h)
				} else {
					v66 = float32FromFloat32(0)
				}
				// speculative bias, zero when overlapped
				velocityBias = v66
				v67 = wA
				v68 = rA
				c.X = float32(v67.Y*v68.Z) - float32(v67.Z*v68.Y)
				c.Y = float32(v67.Z*v68.X) - float32(v67.X*v68.Z)
				c.Z = float32(v67.X*v68.Y) - float32(v67.Y*v68.X)
				v69 = c
				goto _70
			_70:
				v71 = vA
				v72 = v69
				v73 = Vec3{
					X: v71.X + v72.X,
					Y: v71.Y + v72.Y,
					Z: v71.Z + v72.Z,
				}
				goto _74
			_74:
				// relative normal velocity at contact
				vrA = v73
				v75 = wB
				v76 = rB
				c.X = float32(v75.Y*v76.Z) - float32(v75.Z*v76.Y)
				c.Y = float32(v75.Z*v76.X) - float32(v75.X*v76.Z)
				c.Z = float32(v75.X*v76.Y) - float32(v75.Y*v76.X)
				v77 = c
				goto _78
			_78:
				v79 = vB
				v80 = v77
				v81 = Vec3{
					X: v79.X + v80.X,
					Y: v79.Y + v80.Y,
					Z: v79.Z + v80.Z,
				}
				goto _82
			_82:
				vrB = v81
				v83 = vrB
				v84 = vrA
				v85 = Vec3{
					X: v83.X - v84.X,
					Y: v83.Y - v84.Y,
					Z: v83.Z - v84.Z,
				}
				goto _86
			_86:
				v87 = v85
				v88 = normal
				v89 = float32(v87.X*v88.X) + float32(v87.Y*v88.Y) + float32(v87.Z*v88.Z)
				goto _90
			_90:
				vn = v89
				// incremental normal impulse
				deltaImpulse = float32(-(*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).NormalMass * (vn + velocityBias))
				v91 = (*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).NormalImpulse + deltaImpulse
				v92 = float32FromFloat32(0)
				if v91 > v92 {
					v95 = v91
				} else {
					v95 = v92
				}
				v93 = v95
				goto _94
			_94:
				// clamp the accumulated impulse
				newImpulse = v93
				deltaImpulse = newImpulse - (*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).NormalImpulse
				(*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).NormalImpulse = newImpulse
				*(*float32)(unsafe.Add(nil, cp+36)) += newImpulse
				totalNormalImpulse = totalNormalImpulse + newImpulse
				totalTwistLimit = totalTwistLimit + float32((*b3ManifoldConstraintPoint)(unsafe.Pointer(cp)).LeverArm*newImpulse)
				v17 = deltaImpulse
				v4 = normal
				v5 = Vec3{
					X: float32(v17 * v4.X),
					Y: float32(v17 * v4.Y),
					Z: float32(v17 * v4.Z),
				}
				goto _99
			_99:
				// apply normal impulse
				P = v5
				v6 = vA
				v28 = mA
				v11 = P
				v12 = Vec3{
					X: v6.X - float32(v28*v11.X),
					Y: v6.Y - float32(v28*v11.Y),
					Z: v6.Z - float32(v28*v11.Z),
				}
				goto _104
			_104:
				vA = v12
				v4 = rA
				v5 = P
				c.X = float32(v4.Y*v5.Z) - float32(v4.Z*v5.Y)
				c.Y = float32(v4.Z*v5.X) - float32(v4.X*v5.Z)
				c.Z = float32(v4.X*v5.Y) - float32(v4.Y*v5.X)
				v6 = c
				goto _108
			_108:
				v109 = iA
				v11 = v6
				b8 = Vec3{
					X: float32(v109.Cx.X*v11.X) + float32(v109.Cy.X*v11.Y) + float32(v109.Cz.X*v11.Z),
					Y: float32(v109.Cx.Y*v11.X) + float32(v109.Cy.Y*v11.Y) + float32(v109.Cz.Y*v11.Z),
					Z: float32(v109.Cx.Z*v11.X) + float32(v109.Cy.Z*v11.Y) + float32(v109.Cz.Z*v11.Z),
				}
				v12 = b8
				goto _112
			_112:
				v13 = wA
				v14 = v12
				v16 = Vec3{
					X: v13.X - v14.X,
					Y: v13.Y - v14.Y,
					Z: v13.Z - v14.Z,
				}
				goto _116
			_116:
				wA = v16
				v4 = vB
				v17 = mB
				v5 = P
				v6 = Vec3{
					X: v4.X + float32(v17*v5.X),
					Y: v4.Y + float32(v17*v5.Y),
					Z: v4.Z + float32(v17*v5.Z),
				}
				goto _121
			_121:
				vB = v6
				v4 = rB
				v5 = P
				c.X = float32(v4.Y*v5.Z) - float32(v4.Z*v5.Y)
				c.Y = float32(v4.Z*v5.X) - float32(v4.X*v5.Z)
				c.Z = float32(v4.X*v5.Y) - float32(v4.Y*v5.X)
				v6 = c
				goto _125
			_125:
				v109 = iB
				v11 = v6
				b8 = Vec3{
					X: float32(v109.Cx.X*v11.X) + float32(v109.Cy.X*v11.Y) + float32(v109.Cz.X*v11.Z),
					Y: float32(v109.Cx.Y*v11.X) + float32(v109.Cy.Y*v11.Y) + float32(v109.Cz.Y*v11.Z),
					Z: float32(v109.Cx.Z*v11.X) + float32(v109.Cy.Z*v11.Y) + float32(v109.Cz.Z*v11.Z),
				}
				v12 = b8
				goto _129
			_129:
				v13 = wB
				v14 = v12
				v16 = Vec3{
					X: v13.X + v14.X,
					Y: v13.Y + v14.Y,
					Z: v13.Z + v14.Z,
				}
				goto _133
			_133:
				wB = v16
				goto _9
			_9:
				;
				pointIndex = pointIndex + 1
			}
			// Central twist friction
			v4 = wB
			v5 = wA
			v6 = Vec3{
				X: v4.X - v5.X,
				Y: v4.Y - v5.Y,
				Z: v4.Z - v5.Z,
			}
			goto _137
		_137:
			v11 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).Normal
			v12 = v6
			v17 = float32(v11.X*v12.X) + float32(v11.Y*v12.Y) + float32(v11.Z*v12.Z)
			goto _141
		_141:
			twistSpeed = v17
			maxImpulse = float32(friction * totalTwistLimit)
			deltaImpulse1 = float32(-(*b3ManifoldConstraint)(unsafe.Pointer(constraint)).TwistMass * twistSpeed)
			oldImpulse = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).TwistImpulse
			v28 = oldImpulse + deltaImpulse1
			v39 = -maxImpulse
			v50 = maxImpulse
			if v28 < v39 {
				v66 = v39
			} else {
				if v50 < v28 {
					v89 = v50
				} else {
					v89 = v28
				}
				v66 = v89
			}
			v64 = v66
			goto _146
		_146:
			(*b3ManifoldConstraint)(unsafe.Pointer(constraint)).TwistImpulse = v64
			deltaImpulse1 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).TwistImpulse - oldImpulse
			v17 = deltaImpulse1
			v4 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).Normal
			v5 = Vec3{
				X: float32(v17 * v4.X),
				Y: float32(v17 * v4.Y),
				Z: float32(v17 * v4.Z),
			}
			goto _152
		_152:
			v109 = iA
			v6 = v5
			b8 = Vec3{
				X: float32(v109.Cx.X*v6.X) + float32(v109.Cy.X*v6.Y) + float32(v109.Cz.X*v6.Z),
				Y: float32(v109.Cx.Y*v6.X) + float32(v109.Cy.Y*v6.Y) + float32(v109.Cz.Y*v6.Z),
				Z: float32(v109.Cx.Z*v6.X) + float32(v109.Cy.Z*v6.Y) + float32(v109.Cz.Z*v6.Z),
			}
			v11 = b8
			goto _156
		_156:
			v12 = wA
			v13 = v11
			v14 = Vec3{
				X: v12.X - v13.X,
				Y: v12.Y - v13.Y,
				Z: v12.Z - v13.Z,
			}
			goto _160
		_160:
			wA = v14
			v17 = deltaImpulse1
			v4 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).Normal
			v5 = Vec3{
				X: float32(v17 * v4.X),
				Y: float32(v17 * v4.Y),
				Z: float32(v17 * v4.Z),
			}
			goto _164
		_164:
			v109 = iB
			v6 = v5
			b8 = Vec3{
				X: float32(v109.Cx.X*v6.X) + float32(v109.Cy.X*v6.Y) + float32(v109.Cz.X*v6.Z),
				Y: float32(v109.Cx.Y*v6.X) + float32(v109.Cy.Y*v6.Y) + float32(v109.Cz.Y*v6.Z),
				Z: float32(v109.Cx.Z*v6.X) + float32(v109.Cy.Z*v6.Y) + float32(v109.Cz.Z*v6.Z),
			}
			v11 = b8
			goto _168
		_168:
			v12 = wB
			v13 = v11
			v14 = Vec3{
				X: v12.X + v13.X,
				Y: v12.Y + v13.Y,
				Z: v12.Z + v13.Z,
			}
			goto _172
		_172:
			wB = v14
			// Rolling resistance
			if rollingResistance > float32FromFloat32(0) {
				v4 = wB
				v5 = wA
				v6 = Vec3{
					X: v4.X - v5.X,
					Y: v4.Y - v5.Y,
					Z: v4.Z - v5.Z,
				}
				goto _176
			_176:
				v109 = (*b3ContactConstraint)(unsafe.Pointer(contactConstraint)).RollingMass
				v11 = v6
				b8 = Vec3{
					X: float32(v109.Cx.X*v11.X) + float32(v109.Cy.X*v11.Y) + float32(v109.Cz.X*v11.Z),
					Y: float32(v109.Cx.Y*v11.X) + float32(v109.Cy.Y*v11.Y) + float32(v109.Cz.Y*v11.Z),
					Z: float32(v109.Cx.Z*v11.X) + float32(v109.Cy.Z*v11.Y) + float32(v109.Cz.Z*v11.Z),
				}
				v12 = b8
				goto _180
			_180:
				v13 = v12
				v14 = Vec3{
					X: -v13.X,
					Y: -v13.Y,
					Z: -v13.Z,
				}
				goto _183
			_183:
				deltaImpulse2 = v14
				oldImpulse1 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).RollingImpulse
				v16 = oldImpulse1
				v18 = deltaImpulse2
				v19 = Vec3{
					X: v16.X + v18.X,
					Y: v16.Y + v18.Y,
					Z: v16.Z + v18.Z,
				}
				goto _187
			_187:
				(*b3ManifoldConstraint)(unsafe.Pointer(constraint)).RollingImpulse = v19
				maxImpulse1 = float32(rollingResistance * totalNormalImpulse)
				v4 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).RollingImpulse
				v5 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).RollingImpulse
				v17 = float32(v4.X*v5.X) + float32(v4.Y*v5.Y) + float32(v4.Z*v5.Z)
				goto _191
			_191:
				magSqr = v17
				if magSqr > float32(maxImpulse1*maxImpulse1)+float32FromFloat32(1.1920928955078125e-07) {
					v28 = maxImpulse1 / sqrtf(tls, magSqr)
					v6 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).RollingImpulse
					v11 = Vec3{
						X: float32(v28 * v6.X),
						Y: float32(v28 * v6.Y),
						Z: float32(v28 * v6.Z),
					}
					goto _195
				_195:
					(*b3ManifoldConstraint)(unsafe.Pointer(constraint)).RollingImpulse = v11
				}
				v4 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).RollingImpulse
				v5 = oldImpulse1
				v6 = Vec3{
					X: v4.X - v5.X,
					Y: v4.Y - v5.Y,
					Z: v4.Z - v5.Z,
				}
				goto _199
			_199:
				deltaImpulse2 = v6
				v109 = iA
				v4 = deltaImpulse2
				b8 = Vec3{
					X: float32(v109.Cx.X*v4.X) + float32(v109.Cy.X*v4.Y) + float32(v109.Cz.X*v4.Z),
					Y: float32(v109.Cx.Y*v4.X) + float32(v109.Cy.Y*v4.Y) + float32(v109.Cz.Y*v4.Z),
					Z: float32(v109.Cx.Z*v4.X) + float32(v109.Cy.Z*v4.Y) + float32(v109.Cz.Z*v4.Z),
				}
				v5 = b8
				goto _203
			_203:
				v6 = wA
				v11 = v5
				v12 = Vec3{
					X: v6.X - v11.X,
					Y: v6.Y - v11.Y,
					Z: v6.Z - v11.Z,
				}
				goto _207
			_207:
				wA = v12
				v109 = iB
				v4 = deltaImpulse2
				b8 = Vec3{
					X: float32(v109.Cx.X*v4.X) + float32(v109.Cy.X*v4.Y) + float32(v109.Cz.X*v4.Z),
					Y: float32(v109.Cx.Y*v4.X) + float32(v109.Cy.Y*v4.Y) + float32(v109.Cz.Y*v4.Z),
					Z: float32(v109.Cx.Z*v4.X) + float32(v109.Cy.Z*v4.Y) + float32(v109.Cz.Z*v4.Z),
				}
				v5 = b8
				goto _211
			_211:
				v6 = wB
				v11 = v5
				v12 = Vec3{
					X: v6.X + v11.X,
					Y: v6.Y + v11.Y,
					Z: v6.Z + v11.Z,
				}
				goto _215
			_215:
				wB = v12
			}
			// Central friction
			tangent1 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).Tangent1
			tangent2 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).Tangent2
			// Fixed anchor points for applying impulses
			rA1 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).CenterA
			rB1 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).CenterB
			v4 = wA
			v5 = rA1
			c.X = float32(v4.Y*v5.Z) - float32(v4.Z*v5.Y)
			c.Y = float32(v4.Z*v5.X) - float32(v4.X*v5.Z)
			c.Z = float32(v4.X*v5.Y) - float32(v4.Y*v5.X)
			v6 = c
			goto _219
		_219:
			v11 = vA
			v12 = v6
			v13 = Vec3{
				X: v11.X + v12.X,
				Y: v11.Y + v12.Y,
				Z: v11.Z + v12.Z,
			}
			goto _223
		_223:
			// Relative tangent velocity at contact
			vrA1 = v13
			v14 = wB
			v16 = rB1
			c.X = float32(v14.Y*v16.Z) - float32(v14.Z*v16.Y)
			c.Y = float32(v14.Z*v16.X) - float32(v14.X*v16.Z)
			c.Z = float32(v14.X*v16.Y) - float32(v14.Y*v16.X)
			v18 = c
			goto _227
		_227:
			v19 = vB
			v21 = v18
			v22 = Vec3{
				X: v19.X + v21.X,
				Y: v19.Y + v21.Y,
				Z: v19.Z + v21.Z,
			}
			goto _231
		_231:
			vrB1 = v22
			v23 = vrB1
			v25 = vrA1
			v27 = Vec3{
				X: v23.X - v25.X,
				Y: v23.Y - v25.Y,
				Z: v23.Z - v25.Z,
			}
			goto _235
		_235:
			vr = v27
			v29 = vr
			v30 = tangent1
			v17 = float32(v29.X*v30.X) + float32(v29.Y*v30.Y) + float32(v29.Z*v30.Z)
			goto _239
		_239:
			v33 = vr
			v34 = tangent2
			v28 = float32(v33.X*v34.X) + float32(v33.Y*v34.Y) + float32(v33.Z*v34.Z)
			goto _243
		_243:
			vt = Vec2{
				X: v17 - (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).TangentVelocity1,
				Y: v28 - (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).TangentVelocity2,
			}
			v244 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).TangentMass
			v245 = vt
			b10 = Vec2{
				X: float32(v244.Cx.X*v245.X) + float32(v244.Cy.X*v245.Y),
				Y: float32(v244.Cx.Y*v245.X) + float32(v244.Cy.Y*v245.Y),
			}
			v246 = b10
			goto _247
		_247:
			// Incremental tangent impulse
			tm = v246
			deltaImpulse3 = Vec2{
				X: -tm.X,
				Y: -tm.Y,
			}
			newImpulse1 = Vec2{
				X: (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).FrictionImpulse.X + deltaImpulse3.X,
				Y: (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).FrictionImpulse.Y + deltaImpulse3.Y,
			}
			maxImpulse2 = float32(friction * totalNormalImpulse)
			v248 = newImpulse1
			v249 = newImpulse1
			v39 = float32(v248.X*v249.X) + float32(v248.Y*v249.Y)
			goto _251
		_251:
			// Clamp the accumulated impulse
			lengthSquared = v39
			if lengthSquared > float32(maxImpulse2*maxImpulse2) {
				scale = maxImpulse2 / sqrtf(tls, lengthSquared)
				newImpulse1.X = float32(newImpulse1.X * scale)
				newImpulse1.Y = float32(newImpulse1.Y * scale)
			}
			v245 = newImpulse1
			v246 = (*b3ManifoldConstraint)(unsafe.Pointer(constraint)).FrictionImpulse
			c1 = Vec2{
				X: v245.X - v246.X,
				Y: v245.Y - v246.Y,
			}
			v248 = c1
			goto _255
		_255:
			deltaImpulse3 = v248
			(*b3ManifoldConstraint)(unsafe.Pointer(constraint)).FrictionImpulse = newImpulse1
			v17 = deltaImpulse3.X
			v4 = tangent1
			v28 = deltaImpulse3.Y
			v5 = tangent2
			d = Vec3{
				X: float32(v17*v4.X) + float32(v28*v5.X),
				Y: float32(v17*v4.Y) + float32(v28*v5.Y),
				Z: float32(v17*v4.Z) + float32(v28*v5.Z),
			}
			v6 = d
			goto _261
		_261:
			// Apply delta impulse
			P1 = v6
			v11 = vA
			v39 = mA
			v12 = P1
			v13 = Vec3{
				X: v11.X - float32(v39*v12.X),
				Y: v11.Y - float32(v39*v12.Y),
				Z: v11.Z - float32(v39*v12.Z),
			}
			goto _266
		_266:
			vA = v13
			v4 = rA1
			v5 = P1
			c.X = float32(v4.Y*v5.Z) - float32(v4.Z*v5.Y)
			c.Y = float32(v4.Z*v5.X) - float32(v4.X*v5.Z)
			c.Z = float32(v4.X*v5.Y) - float32(v4.Y*v5.X)
			v6 = c
			goto _270
		_270:
			v109 = iA
			v11 = v6
			b8 = Vec3{
				X: float32(v109.Cx.X*v11.X) + float32(v109.Cy.X*v11.Y) + float32(v109.Cz.X*v11.Z),
				Y: float32(v109.Cx.Y*v11.X) + float32(v109.Cy.Y*v11.Y) + float32(v109.Cz.Y*v11.Z),
				Z: float32(v109.Cx.Z*v11.X) + float32(v109.Cy.Z*v11.Y) + float32(v109.Cz.Z*v11.Z),
			}
			v12 = b8
			goto _274
		_274:
			v13 = wA
			v14 = v12
			v16 = Vec3{
				X: v13.X - v14.X,
				Y: v13.Y - v14.Y,
				Z: v13.Z - v14.Z,
			}
			goto _278
		_278:
			wA = v16
			v4 = vB
			v17 = mB
			v5 = P1
			v6 = Vec3{
				X: v4.X + float32(v17*v5.X),
				Y: v4.Y + float32(v17*v5.Y),
				Z: v4.Z + float32(v17*v5.Z),
			}
			goto _283
		_283:
			vB = v6
			v4 = rB1
			v5 = P1
			c.X = float32(v4.Y*v5.Z) - float32(v4.Z*v5.Y)
			c.Y = float32(v4.Z*v5.X) - float32(v4.X*v5.Z)
			c.Z = float32(v4.X*v5.Y) - float32(v4.Y*v5.X)
			v6 = c
			goto _287
		_287:
			v109 = iB
			v11 = v6
			b8 = Vec3{
				X: float32(v109.Cx.X*v11.X) + float32(v109.Cy.X*v11.Y) + float32(v109.Cz.X*v11.Z),
				Y: float32(v109.Cx.Y*v11.X) + float32(v109.Cy.Y*v11.Y) + float32(v109.Cz.Y*v11.Z),
				Z: float32(v109.Cx.Z*v11.X) + float32(v109.Cy.Z*v11.Y) + float32(v109.Cz.Z*v11.Z),
			}
			v12 = b8
			goto _291
		_291:
			v13 = wB
			v14 = v12
			v16 = Vec3{
				X: v13.X + v14.X,
				Y: v13.Y + v14.Y,
				Z: v13.Z + v14.Z,
			}
			goto _295
		_295:
			wB = v16
			goto _8
		_8:
			;
			j = j + 1
		}
		if (*b3BodyState)(unsafe.Pointer(stateA)).Flags&uint32(b3_dynamicFlag) != 0 {
			(*b3BodyState)(unsafe.Pointer(stateA)).LinearVelocity = vA
			(*b3BodyState)(unsafe.Pointer(stateA)).AngularVelocity = wA
		}
		if (*b3BodyState)(unsafe.Pointer(stateB)).Flags&uint32(b3_dynamicFlag) != 0 {
			(*b3BodyState)(unsafe.Pointer(stateB)).LinearVelocity = vB
			(*b3BodyState)(unsafe.Pointer(stateB)).AngularVelocity = wB
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func b3SolveContacts_Convex(tls *_Stack, block b3SolverBlock, context uintptr) {
	b3SolveContacts_ConvexW4(tls, block, context)
}

func b3SolveContacts_MeshWide(tls *_Stack, block b3SolverBlock, context uintptr) {
	b3SolveContacts_MeshWideW4(tls, block, context)
}

func b3SolveSimplex2(tls *_Stack, simplex uintptr) (r uint8) {
	var a2, ab, b2, v10, v11, v14, v15, v2, v3, v4, v6, v7 Vec3
	var denominator, divisor, u, v, v12, v16, v8 float32
	var vs uintptr
	var v1 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, ab, b2, denominator, divisor, u, v, vs, v1, v10, v11, v12, v14, v15, v16, v2, v3, v4, v6, v7, v8
	vs = simplex
	if v1 = !!((*Simplex)(unsafe.Pointer(simplex)).Count == int32FromInt32(2)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+10274, __ccgo_ts+10159, int32FromInt32(179))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	// Vertex regions
	//float wAB[3];
	a2 = (*(*SimplexVertex)(unsafe.Add(nil, vs))).W
	b2 = (*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).W
	v2 = b2
	v3 = a2
	v4 = Vec3{
		X: v2.X - v3.X,
		Y: v2.Y - v3.Y,
		Z: v2.Z - v3.Z,
	}
	goto _5
_5:
	ab = v4
	v6 = ab
	v7 = ab
	v8 = float32(v6.X*v7.X) + float32(v6.Y*v7.Y) + float32(v6.Z*v7.Z)
	goto _9
_9:
	// Last element is divisor
	divisor = v8
	v10 = b2
	v11 = ab
	v12 = float32(v10.X*v11.X) + float32(v10.Y*v11.Y) + float32(v10.Z*v11.Z)
	goto _13
_13:
	u = v12
	v14 = a2
	v15 = ab
	v16 = float32(v14.X*v15.X) + float32(v14.Y*v15.Y) + float32(v14.Z*v15.Z)
	goto _17
_17:
	v = -v16
	//wAB[2] = divisor;
	// V( A )
	if v <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	// V( B )
	if u <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = *(*SimplexVertex)(unsafe.Add(nil, vs+1*48))
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	// Edge region
	if divisor <= float32FromFloat32(0) {
		return boolUint8(false1 != 0)
	}
	// VR( AB )
	denominator = float32FromFloat32(1) / divisor
	(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32(denominator * u)
	(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = float32(denominator * v)
	return boolUint8(true1 != 0)
}

func b3SolveSimplex3(tls *_Stack, simplex uintptr) (r uint8) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var divisor, divisor1, divisor2, divisor3 float32
	var v1, v2, v3 SimplexVertex
	var vs uintptr
	var v11 bool
	var _ /* wAB at bp+0 */ [3]float32
	var _ /* wABC at bp+36 */ [4]float32
	var _ /* wBC at bp+12 */ [3]float32
	var _ /* wCA at bp+24 */ [3]float32
	_, _, _, _, _, _, _, _, _ = divisor, divisor1, divisor2, divisor3, v1, v2, v3, vs, v11
	vs = simplex
	if v11 = !!((*Simplex)(unsafe.Pointer(simplex)).Count == int32FromInt32(3)); !v11 {
		b3InternalAssert(tls, __ccgo_ts+10294, __ccgo_ts+10159, int32FromInt32(233))
	}
	_ = v11 || bool(int32FromInt32(0) != 0)
	// Get simplex (be aware of aliasing here!)
	v1 = *(*SimplexVertex)(unsafe.Add(nil, vs))
	v2 = *(*SimplexVertex)(unsafe.Add(nil, vs+1*48))
	v3 = *(*SimplexVertex)(unsafe.Add(nil, vs+2*48))
	b3BarycentricCoordsEdge(tls, bp, v1.W, v2.W)
	b3BarycentricCoordsEdge(tls, bp+12, v2.W, v3.W)
	b3BarycentricCoordsEdge(tls, bp+24, v3.W, v1.W)
	// VR( A )
	if (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+24)))[0] <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = v1
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	// VR( B )
	if (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp)))[0] <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = v2
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	// VR( C )
	if (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+12)))[0] <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = v3
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	b3BarycentricCoordsTri(tls, bp+36, v1.W, v2.W, v3.W)
	// VR( AB )
	if (*(*[4]float32)(unsafe.Add(nil, bp+36)))[int32(2)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = v1
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = v2
		// Normalize
		divisor = (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(2)]
		if divisor <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp)))[0] / divisor
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(1)] / divisor
		return boolUint8(true1 != 0)
	}
	// VR( BC )
	if (*(*[4]float32)(unsafe.Add(nil, bp+36)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+12)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = v2
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = v3
		// Normalize
		divisor1 = (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(2)]
		if divisor1 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp+12)))[0] / divisor1
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(1)] / divisor1
		return boolUint8(true1 != 0)
	}
	// VR( CA )
	if (*(*[4]float32)(unsafe.Add(nil, bp+36)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+24)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = v3
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = v1
		// Normalize
		divisor2 = (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(2)]
		if divisor2 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp+24)))[0] / divisor2
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(1)] / divisor2
		return boolUint8(true1 != 0)
	}
	// Face region
	divisor3 = (*(*[4]float32)(unsafe.Add(nil, bp+36)))[int32(3)]
	if divisor3 <= float32FromFloat32(0) {
		return boolUint8(false1 != 0)
	}
	// VR( ABC )
	(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[4]float32)(unsafe.Add(nil, bp+36)))[0] / divisor3
	(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+36)))[int32(1)] / divisor3
	(*(*SimplexVertex)(unsafe.Add(nil, vs+2*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+36)))[int32(2)] / divisor3
	return boolUint8(true1 != 0)
}

func b3SolveSimplex4(tls *_Stack, simplex uintptr) (r uint8) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var divisor, divisor1, divisor10, divisor2, divisor3, divisor4, divisor5, divisor6, divisor7, divisor8, divisor9 float32
	var vertexA, vertexB, vertexC, vertexD SimplexVertex
	var vs uintptr
	var v1 bool
	var _ /* wAB at bp+0 */ [3]float32
	var _ /* wABCD at bp+136 */ [5]float32
	var _ /* wABD at bp+88 */ [4]float32
	var _ /* wAC at bp+12 */ [3]float32
	var _ /* wACB at bp+72 */ [4]float32
	var _ /* wAD at bp+24 */ [3]float32
	var _ /* wADC at bp+104 */ [4]float32
	var _ /* wBC at bp+36 */ [3]float32
	var _ /* wBCD at bp+120 */ [4]float32
	var _ /* wCD at bp+48 */ [3]float32
	var _ /* wDB at bp+60 */ [3]float32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = divisor, divisor1, divisor10, divisor2, divisor3, divisor4, divisor5, divisor6, divisor7, divisor8, divisor9, vertexA, vertexB, vertexC, vertexD, vs, v1
	vs = simplex
	// Get simplex (be aware of aliasing here!)
	if v1 = !!((*Simplex)(unsafe.Pointer(simplex)).Count == int32FromInt32(4)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+10314, __ccgo_ts+10159, int32FromInt32(366))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	vertexA = *(*SimplexVertex)(unsafe.Add(nil, vs))
	vertexB = *(*SimplexVertex)(unsafe.Add(nil, vs+1*48))
	vertexC = *(*SimplexVertex)(unsafe.Add(nil, vs+2*48))
	vertexD = *(*SimplexVertex)(unsafe.Add(nil, vs+3*48))
	b3BarycentricCoordsEdge(tls, bp, vertexA.W, vertexB.W)
	b3BarycentricCoordsEdge(tls, bp+12, vertexA.W, vertexC.W)
	b3BarycentricCoordsEdge(tls, bp+24, vertexA.W, vertexD.W)
	b3BarycentricCoordsEdge(tls, bp+36, vertexB.W, vertexC.W)
	b3BarycentricCoordsEdge(tls, bp+48, vertexC.W, vertexD.W)
	b3BarycentricCoordsEdge(tls, bp+60, vertexD.W, vertexB.W)
	// VR( A )
	if (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(1)] <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexA
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	// VR( B )
	if (*(*[3]float32)(unsafe.Add(nil, bp)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+60)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+36)))[int32(1)] <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexB
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	// VR( C )
	if (*(*[3]float32)(unsafe.Add(nil, bp+12)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+36)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+48)))[int32(1)] <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexC
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	// VR( D )
	if (*(*[3]float32)(unsafe.Add(nil, bp+24)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+48)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+60)))[int32(1)] <= float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(1)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexD
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = float32FromFloat32(1)
		return boolUint8(true1 != 0)
	}
	b3BarycentricCoordsTri(tls, bp+72, vertexA.W, vertexC.W, vertexB.W)
	b3BarycentricCoordsTri(tls, bp+88, vertexA.W, vertexB.W, vertexD.W)
	b3BarycentricCoordsTri(tls, bp+104, vertexA.W, vertexD.W, vertexC.W)
	b3BarycentricCoordsTri(tls, bp+120, vertexB.W, vertexC.W, vertexD.W)
	// VR( AB )
	if (*(*[4]float32)(unsafe.Add(nil, bp+88)))[int32(2)] <= float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+72)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexA
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexB
		// Normalize
		divisor = (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(2)]
		if divisor <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp)))[0] / divisor
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp)))[int32(1)] / divisor
		return boolUint8(true1 != 0)
	}
	// VR( AC )
	if (*(*[4]float32)(unsafe.Add(nil, bp+72)))[int32(2)] <= float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+104)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+12)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexA
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexC
		// Normalize
		divisor1 = (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(2)]
		if divisor1 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp+12)))[0] / divisor1
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp+12)))[int32(1)] / divisor1
		return boolUint8(true1 != 0)
	}
	// VR( AD )
	if (*(*[4]float32)(unsafe.Add(nil, bp+104)))[int32(2)] <= float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+88)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+24)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexA
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexD
		// Normalize
		divisor2 = (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(2)]
		if divisor2 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp+24)))[0] / divisor2
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp+24)))[int32(1)] / divisor2
		return boolUint8(true1 != 0)
	}
	// VR( BC )
	if (*(*[4]float32)(unsafe.Add(nil, bp+72)))[0] <= float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+120)))[int32(2)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+36)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+36)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexB
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexC
		// Normalize
		divisor3 = (*(*[3]float32)(unsafe.Add(nil, bp+36)))[int32(2)]
		if divisor3 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp+36)))[0] / divisor3
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp+36)))[int32(1)] / divisor3
		return boolUint8(true1 != 0)
	}
	// VR( CD )
	if (*(*[4]float32)(unsafe.Add(nil, bp+104)))[0] <= float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+120)))[0] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+48)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+48)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexC
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexD
		// Normalize
		divisor4 = (*(*[3]float32)(unsafe.Add(nil, bp+48)))[int32(2)]
		if divisor4 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp+48)))[0] / divisor4
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp+48)))[int32(1)] / divisor4
		return boolUint8(true1 != 0)
	}
	// VR( DB )
	if (*(*[4]float32)(unsafe.Add(nil, bp+88)))[0] <= float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+120)))[int32(1)] <= float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+60)))[0] > float32FromFloat32(0) && (*(*[3]float32)(unsafe.Add(nil, bp+60)))[int32(1)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(2)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexD
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexB
		// Normalize
		divisor5 = (*(*[3]float32)(unsafe.Add(nil, bp+60)))[int32(2)]
		if divisor5 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[3]float32)(unsafe.Add(nil, bp+60)))[0] / divisor5
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[3]float32)(unsafe.Add(nil, bp+60)))[int32(1)] / divisor5
		return boolUint8(true1 != 0)
	}
	b3BarycentricCoordsTet(tls, bp+136, vertexA.W, vertexB.W, vertexC.W, vertexD.W)
	// VR( ACB )
	if (*(*[5]float32)(unsafe.Add(nil, bp+136)))[int32(3)] < float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+72)))[0] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+72)))[int32(1)] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+72)))[int32(2)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(3)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexA
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexC
		*(*SimplexVertex)(unsafe.Add(nil, vs+2*48)) = vertexB
		// Normalize
		divisor6 = (*(*[4]float32)(unsafe.Add(nil, bp+72)))[int32(3)]
		if divisor6 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[4]float32)(unsafe.Add(nil, bp+72)))[0] / divisor6
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+72)))[int32(1)] / divisor6
		(*(*SimplexVertex)(unsafe.Add(nil, vs+2*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+72)))[int32(2)] / divisor6
		return boolUint8(true1 != 0)
	}
	// VR( ABD )
	if (*(*[5]float32)(unsafe.Add(nil, bp+136)))[int32(2)] < float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+88)))[0] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+88)))[int32(1)] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+88)))[int32(2)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(3)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexA
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexB
		*(*SimplexVertex)(unsafe.Add(nil, vs+2*48)) = vertexD
		// Normalize
		divisor7 = (*(*[4]float32)(unsafe.Add(nil, bp+88)))[int32(3)]
		if divisor7 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[4]float32)(unsafe.Add(nil, bp+88)))[0] / divisor7
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+88)))[int32(1)] / divisor7
		(*(*SimplexVertex)(unsafe.Add(nil, vs+2*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+88)))[int32(2)] / divisor7
		return boolUint8(true1 != 0)
	}
	// VR( ADC )
	if (*(*[5]float32)(unsafe.Add(nil, bp+136)))[int32(1)] < float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+104)))[0] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+104)))[int32(1)] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+104)))[int32(2)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(3)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexA
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexD
		*(*SimplexVertex)(unsafe.Add(nil, vs+2*48)) = vertexC
		// Normalize
		divisor8 = (*(*[4]float32)(unsafe.Add(nil, bp+104)))[int32(3)]
		if divisor8 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[4]float32)(unsafe.Add(nil, bp+104)))[0] / divisor8
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+104)))[int32(1)] / divisor8
		(*(*SimplexVertex)(unsafe.Add(nil, vs+2*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+104)))[int32(2)] / divisor8
		return boolUint8(true1 != 0)
	}
	// VR( BCD )
	if (*(*[5]float32)(unsafe.Add(nil, bp+136)))[0] < float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+120)))[0] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+120)))[int32(1)] > float32FromFloat32(0) && (*(*[4]float32)(unsafe.Add(nil, bp+120)))[int32(2)] > float32FromFloat32(0) {
		// Reduce simplex
		(*Simplex)(unsafe.Pointer(simplex)).Count = int32(3)
		*(*SimplexVertex)(unsafe.Add(nil, vs)) = vertexB
		*(*SimplexVertex)(unsafe.Add(nil, vs+1*48)) = vertexC
		*(*SimplexVertex)(unsafe.Add(nil, vs+2*48)) = vertexD
		// Normalize
		divisor9 = (*(*[4]float32)(unsafe.Add(nil, bp+120)))[int32(3)]
		if divisor9 <= float32FromFloat32(0) {
			return boolUint8(false1 != 0)
		}
		(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[4]float32)(unsafe.Add(nil, bp+120)))[0] / divisor9
		(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+120)))[int32(1)] / divisor9
		(*(*SimplexVertex)(unsafe.Add(nil, vs+2*48))).A = (*(*[4]float32)(unsafe.Add(nil, bp+120)))[int32(2)] / divisor9
		return boolUint8(true1 != 0)
	}
	// *** Inside tetrahedron ***
	divisor10 = (*(*[5]float32)(unsafe.Add(nil, bp+136)))[int32(4)]
	if divisor10 <= float32FromFloat32(0) {
		return boolUint8(false1 != 0)
	}
	// VR( ABCD )
	(*(*SimplexVertex)(unsafe.Add(nil, vs))).A = (*(*[5]float32)(unsafe.Add(nil, bp+136)))[0] / divisor10
	(*(*SimplexVertex)(unsafe.Add(nil, vs+1*48))).A = (*(*[5]float32)(unsafe.Add(nil, bp+136)))[int32(1)] / divisor10
	(*(*SimplexVertex)(unsafe.Add(nil, vs+2*48))).A = (*(*[5]float32)(unsafe.Add(nil, bp+136)))[int32(2)] / divisor10
	(*(*SimplexVertex)(unsafe.Add(nil, vs+3*48))).A = (*(*[5]float32)(unsafe.Add(nil, bp+136)))[int32(3)] / divisor10
	return boolUint8(true1 != 0)
}

/// Used to detect bad values. In float mode positions greater than about 16km have precision
/// problems, so 100km is a safe limit. Large world mode keeps coordinates accurate much farther
/// from the origin, so the sanity limit widens to keep valid far-field positions from tripping it.

/// Maximum parallel workers. Used for some fixed size arrays.

/// Maximum number of tasks queued per world step. b3EnqueueTaskCallback will never be called
/// more than this per world step. This is related to B3_MAX_WORKERS. With 32 workers,
/// the maximum observed task count is 130. This allows an external task system to use a fixed
/// size array for Box3D task, which may help with creating stable user task pointers.

/// Maximum number of colors in the constraint graph. Constraints that cannot
/// find a color are added to the overflow set which are solved single-threaded.
/// The compound barrel benchmark has minor overflow with 24 colors

/// A small length used as a collision and constraint tolerance. Usually it is
/// chosen to be numerically significant, but visually insignificant. In meters.
/// @warning modifying this can have a significant impact on stability

/// The minimum length of a capsules. Very short capsules should be created as spheres
/// to avoid numerical problems.

/// Minimum contact point friction weight, lower bound for speculative points. Made small
/// enough to be washed away by weights that hit 1.

/// The distance between shapes where they are considered overlapped. This is needed
/// because GJK may return small positive values for overlapped shapes in degenerate
/// configurations.

/// Maximum number of simultaneous worlds that can be allocated

/// The maximum rotation of a body per time step. This limit is very large and is used
/// to prevent numerical problems. You shouldn't need to adjust this.
/// @warning increasing this to 0.5f * B3_PI or greater will break continuous collision.

/// @warning modifying this can have a significant impact on performance and stability

/// The rest offset is used for mesh contact to reduce ghost collisions and assist with CCD.
/// The rest offset adjusts the contact point separation value, making the solver push the shapes
/// apart by this distance.
/// Must be at least B3_LINEAR_SLOP and less than B3_SPECULATIVE_DISTANCE.

/// The default contact recycling distance.

/// The default contact recycling world angle threshold. For performance this value
/// is cos(angle/2)^2. This value corresponds to 10 degrees.

/// This is used to fatten AABBs in the dynamic tree. This allows proxies
/// to move by a small amount without triggering a tree adjustment. This is in meters.
/// @warning modifying this can have a significant impact on performance

/// Per-shape AABB margin is a fraction of the shape extent (capped by B3_MAX_AABB_MARGIN).
/// Small shapes get small margins; large shapes are clamped to the cap.

/// The time that a body must be still before it will go to sleep. In seconds.

/// The maximum number of restitution iterations. Needed to avoid a solver overflow.

/// The maximum number of contact manifolds between shape pairs. Excess manifolds are dropped using heuristics until
/// this number is reached. Culling can lead to contact dither across time steps. Contact recycling mitigates the
/// dithering.

/// The maximum number of contact points between two touching shapes.
/// The default and minimum is 4 and this case uses a fast approximate hull to reduce the
/// point count. A larger value builds a 2D convex hull of the candidate points and then
/// simplifies it to the target by dropping the vertices that contribute the least area.
/// Useful for testing, but I don't recommend shipping with it adjusted.
/// WARNING: if you change this you risk breaking ABI and a corrupted runtime.

/// The number of iterations for gyroscopic torques.

/// The maximum number of convex hull vertices. This is fixed for performance reasons.

/// The maximum number of convex hull faces.

/// The maximum number of convex hull edges. Full edges, not half-edges.

/// Relative tolerance used to determine if two edges are parallel.

/// The maximum number points to use for shape cast proxies (swept point cloud).

/// These generous limits allow for easy hashing. See b3ShapePairKey.

func b3SolvePlanes(tls *_Stack, targetDelta Vec3, planes uintptr, count int32) (r PlaneSolverResult) {
	var accumulatedPush, push, separation, tolerance, totalPush, v11, v12, v13, v14, v16, v17, v5, v9 float32
	var delta, v18, v7, v8 Vec3
	var i, iteration, planeIndex int32
	var plane1 uintptr
	var v4 Plane
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = accumulatedPush, delta, i, iteration, plane1, planeIndex, push, separation, tolerance, totalPush, v11, v12, v13, v14, v16, v17, v18, v4, v5, v7, v8, v9
	i = 0
	for {
		if !(i < count) {
			break
		}
		(*(*CollisionPlane)(unsafe.Add(nil, planes+uintptr(i)*28))).Push = float32FromFloat32(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	delta = targetDelta
	tolerance = float32(float32FromFloat32(0.005) * b3GetLengthUnitsPerMeter(tls))
	iteration = 0
	for {
		if !(iteration < int32(20)) {
			break
		}
		totalPush = float32FromFloat32(0)
		planeIndex = 0
		for {
			if !(planeIndex < count) {
				break
			}
			plane1 = planes + uintptr(planeIndex)*28
			v4 = (*CollisionPlane)(unsafe.Pointer(plane1)).Plane
			v7 = v4.Normal
			v8 = delta
			v9 = float32(v7.X*v8.X) + float32(v7.Y*v8.Y) + float32(v7.Z*v8.Z)
			goto _10
		_10:
			v5 = v9 - v4.Offset
			goto _6
		_6:
			// Add slop to prevent jitter
			separation = v5 + float32(float32FromFloat32(0.005)*b3GetLengthUnitsPerMeter(tls))
			push = -separation
			// Clamp accumulated push
			accumulatedPush = (*CollisionPlane)(unsafe.Pointer(plane1)).Push
			v11 = (*CollisionPlane)(unsafe.Pointer(plane1)).Push + push
			v12 = float32FromFloat32(0)
			v13 = (*CollisionPlane)(unsafe.Pointer(plane1)).PushLimit
			if v11 < v12 {
				v16 = v12
			} else {
				if v13 < v11 {
					v17 = v13
				} else {
					v17 = v11
				}
				v16 = v17
			}
			v14 = v16
			goto _15
		_15:
			(*CollisionPlane)(unsafe.Pointer(plane1)).Push = v14
			push = (*CollisionPlane)(unsafe.Pointer(plane1)).Push - accumulatedPush
			v7 = delta
			v5 = push
			v8 = (*CollisionPlane)(unsafe.Pointer(plane1)).Plane.Normal
			v18 = Vec3{
				X: v7.X + float32(v5*v8.X),
				Y: v7.Y + float32(v5*v8.Y),
				Z: v7.Z + float32(v5*v8.Z),
			}
			goto _22
		_22:
			delta = v18
			// Track maximum push for convergence
			v5 = push
			if v5 < float32FromInt32(0) {
				v11 = -v5
			} else {
				v11 = v5
			}
			v9 = v11
			goto _25
		_25:
			totalPush = totalPush + v9
			goto _3
		_3:
			;
			planeIndex = planeIndex + 1
		}
		if totalPush < tolerance {
			break
		}
		goto _2
	_2:
		;
		iteration = iteration + 1
	}
	return PlaneSolverResult{
		Delta:          delta,
		IterationCount: iteration,
	}
}

func b3ValidateSolverSets(tls *_Stack, world uintptr) {
	_ = uint64FromInt64(4)
}

// C documentation
//
//	// Continuous collision of dynamic versus static
func b3SolveContinuous(tls *_Stack, world1 uintptr, bodySimIndex int32, taskContext uintptr, dt float32) {
	bp := tls.Alloc(256)
	defer tls.Free(256)
	var aabb1, box1, box2, out, out1, out2, sweptBox, v161, v175, v177, v178 AABB
	var awakeSet, dynamicTree, event, fastBody, fastBodySim, fastBodyState, fastShape, kinematicTree, shape, shape1, shapeFatAABB, shapeFatAABB1, staticTree, v1, v4 uintptr
	var base1, center, v10, v11, v14, v15, v9 Pos
	var c, c1, c2, dv, origin1, radius, rv, t1, t11, t2, t21, t3, t31, v3, v12, v16, v21, v22, v23, v24, v26, v28, v29, v311, v32, v33, v35, v37, v39, v40, v42, v43, v44, v47, v48, v49, v50, v52, v54 Vec3
	var i, newCapacity, newSize, oldSize, proxyId, shapeId, v2, v308, v326, v328 int32
	var isBullet, isShapeFast, v294 uint8
	var lengthSq, rotationChord, s3, safetyFactor, speculativeScalar, timeLoss, v100, v111, v122, v140, v151, v163, v165, v167, v169, v171, v173, v183, v184, v185, v187, v188, v27, v38, v53, v64, v80, v85, v91, v96 float32
	var proxyType b3BodyType1
	var q1, q3, q4, qn, v104, v133, v20, v219, v220, v222, v46, v73, v74, v93 Quat
	var s4, sweep, v18 Sweep
	var transform WorldTransform
	var xf1, xf2, v103 Transform
	var v31, v6, v7 bool
	var _ /* context at bp+0 */ b3ContinuousContext
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aabb1, awakeSet, base1, box1, box2, c, c1, c2, center, dv, dynamicTree, event, fastBody, fastBodySim, fastBodyState, fastShape, i, isBullet, isShapeFast, kinematicTree, lengthSq, newCapacity, newSize, oldSize, origin1, out, out1, out2, proxyId, proxyType, q1, q3, q4, qn, radius, rotationChord, rv, s3, s4, safetyFactor, shape, shape1, shapeFatAABB, shapeFatAABB1, shapeId, speculativeScalar, staticTree, sweep, sweptBox, t1, t11, t2, t21, t3, t31, timeLoss, transform, v3, xf1, xf2, v1, v10, v100, v103, v104, v11, v111, v12, v122, v133, v14, v140, v15, v151, v16, v161, v163, v165, v167, v169, v171, v173, v175, v177, v178, v18, v183, v184, v185, v187, v188, v2, v20, v21, v219, v22, v220, v222, v23, v24, v26, v27, v28, v29, v294, v31, v308, v311, v32, v326, v328, v33, v35, v37, v38, v39, v4, v40, v42, v43, v44, v46, v47, v48, v49, v50, v52, v53, v54, v6, v64, v7, v73, v74, v80, v85, v9, v91, v93, v96
	v1 = world1
	v2 = int32(b3_awakeSet)
	if v2 < int32(b3_firstSleepingSet) {
		if v31 = !!(int32FromInt32(0) <= v2); !v31 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v31 || bool(int32FromInt32(0) != 0)
		v4 = v1 + 4440 + uintptr(v2)*88
		goto _5
	}
	if v6 = !!(0 <= v2-int32(b3_firstSleepingSet) && v2-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v1)).SleepingSets.Count); !v6 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v6 || bool(int32FromInt32(0) != 0)
	v4 = (*b3World)(unsafe.Pointer(v1)).SleepingSets.Data + uintptr(v2-int32(b3_firstSleepingSet))*88
	goto _5
_5:
	awakeSet = v4
	if v7 = !!(0 <= bodySimIndex && bodySimIndex < (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodySims.Count); !v7 {
		b3InternalAssert(tls, __ccgo_ts+36900, __ccgo_ts+36604, int32FromInt32(487))
	}
	_ = v7 || bool(int32FromInt32(0) != 0)
	fastBodySim = (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodySims.Data + uintptr(bodySimIndex)*252
	// Re-center the sweep on the fast body so the TOI and the swept query stay in float precision
	base1 = (*b3BodySim)(unsafe.Pointer(fastBodySim)).Center0
	v1 = fastBodySim
	v9 = base1
	v10 = (*b3BodySim)(unsafe.Pointer(v1)).Center0
	v11 = v9
	v12 = Vec3{
		X: v10.X - v11.X,
		Y: v10.Y - v11.Y,
		Z: v10.Z - v11.Z,
	}
	goto _13
_13:
	s4.C1 = v12
	v14 = (*b3BodySim)(unsafe.Pointer(v1)).Center
	v15 = v9
	v16 = Vec3{
		X: v14.X - v15.X,
		Y: v14.Y - v15.Y,
		Z: v14.Z - v15.Z,
	}
	goto _17
_17:
	s4.C2 = v16
	s4.Q1 = (*b3BodySim)(unsafe.Pointer(v1)).Rotation0
	s4.Q2 = (*b3BodySim)(unsafe.Pointer(v1)).Transform.Q
	s4.LocalCenter = (*b3BodySim)(unsafe.Pointer(v1)).LocalCenter
	v18 = s4
	goto _19
_19:
	sweep = v18
	xf1.Q = sweep.Q1
	v20 = sweep.Q1
	v12 = sweep.LocalCenter
	v16 = v20.V
	v21 = v12
	c.X = float32(v16.Y*v21.Z) - float32(v16.Z*v21.Y)
	c.Y = float32(v16.Z*v21.X) - float32(v16.X*v21.Z)
	c.Z = float32(v16.X*v21.Y) - float32(v16.Y*v21.X)
	v22 = c
	goto _25
_25:
	t1 = v22
	v23 = t1
	v27 = v20.S
	v24 = v12
	v26 = Vec3{
		X: v23.X + float32(v27*v24.X),
		Y: v23.Y + float32(v27*v24.Y),
		Z: v23.Z + float32(v27*v24.Z),
	}
	goto _30
_30:
	t2 = v26
	v28 = v20.V
	v29 = t2
	c.X = float32(v28.Y*v29.Z) - float32(v28.Z*v29.Y)
	c.Y = float32(v28.Z*v29.X) - float32(v28.X*v29.Z)
	c.Z = float32(v28.X*v29.Y) - float32(v28.Y*v29.X)
	v311 = c
	goto _34
_34:
	t3 = v311
	v33 = v12
	v38 = float32FromFloat32(2)
	v35 = t3
	v37 = Vec3{
		X: v33.X + float32(v38*v35.X),
		Y: v33.Y + float32(v38*v35.Y),
		Z: v33.Z + float32(v38*v35.Z),
	}
	goto _41
_41:
	v32 = v37
	goto _36
_36:
	v39 = sweep.C1
	v40 = v32
	v42 = Vec3{
		X: v39.X - v40.X,
		Y: v39.Y - v40.Y,
		Z: v39.Z - v40.Z,
	}
	goto _45
_45:
	xf1.P = v42
	xf2.Q = sweep.Q2
	v20 = sweep.Q2
	v12 = sweep.LocalCenter
	v16 = v20.V
	v21 = v12
	c.X = float32(v16.Y*v21.Z) - float32(v16.Z*v21.Y)
	c.Y = float32(v16.Z*v21.X) - float32(v16.X*v21.Z)
	c.Z = float32(v16.X*v21.Y) - float32(v16.Y*v21.X)
	v22 = c
	goto _51
_51:
	t1 = v22
	v23 = t1
	v27 = v20.S
	v24 = v12
	v26 = Vec3{
		X: v23.X + float32(v27*v24.X),
		Y: v23.Y + float32(v27*v24.Y),
		Z: v23.Z + float32(v27*v24.Z),
	}
	goto _56
_56:
	t2 = v26
	v28 = v20.V
	v29 = t2
	c.X = float32(v28.Y*v29.Z) - float32(v28.Z*v29.Y)
	c.Y = float32(v28.Z*v29.X) - float32(v28.X*v29.Z)
	c.Z = float32(v28.X*v29.Y) - float32(v28.Y*v29.X)
	v311 = c
	goto _60
_60:
	t3 = v311
	v33 = v12
	v38 = float32FromFloat32(2)
	v35 = t3
	v37 = Vec3{
		X: v33.X + float32(v38*v35.X),
		Y: v33.Y + float32(v38*v35.Y),
		Z: v33.Z + float32(v38*v35.Z),
	}
	goto _67
_67:
	v32 = v37
	goto _62
_62:
	v39 = sweep.C2
	v40 = v32
	v42 = Vec3{
		X: v39.X - v40.X,
		Y: v39.Y - v40.Y,
		Z: v39.Z - v40.Z,
	}
	goto _71
_71:
	xf2.P = v42
	staticTree = world1 + 800 + uintptr(b3_staticBody)*112
	kinematicTree = world1 + 800 + uintptr(b3_kinematicBody)*112
	dynamicTree = world1 + 800 + uintptr(b3_dynamicBody)*112
	if v31 = !!(0 <= (*b3BodySim)(unsafe.Pointer(fastBodySim)).BodyId && (*b3BodySim)(unsafe.Pointer(fastBodySim)).BodyId < (*b3World)(unsafe.Pointer(world1)).Bodies.Count); !v31 {
		b3InternalAssert(tls, __ccgo_ts+36818, __ccgo_ts+36604, int32FromInt32(506))
	}
	_ = v31 || bool(int32FromInt32(0) != 0)
	fastBody = (*b3World)(unsafe.Pointer(world1)).Bodies.Data + uintptr((*b3BodySim)(unsafe.Pointer(fastBodySim)).BodyId)*96
	*(*b3ContinuousContext)(unsafe.Add(nil, bp)) = b3ContinuousContext{}
	(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).World = world1
	(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Sweep = sweep
	(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Base = base1
	(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).FastBodySim = fastBodySim
	(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Fraction = float32FromFloat32(1)
	isBullet = boolUint8((*b3BodySim)(unsafe.Pointer(fastBodySim)).Flags&uint32(b3_isBullet) != uint32(0))
	safetyFactor = (*b3Body)(unsafe.Pointer(fastBody)).SafetyFactor
	v20 = sweep.Q1
	v46 = sweep.Q2
	v12 = v46.V
	v16 = v20.V
	c.X = float32(v12.Y*v16.Z) - float32(v12.Z*v16.Y)
	c.Y = float32(v12.Z*v16.X) - float32(v12.X*v16.Z)
	c.Z = float32(v12.X*v16.Y) - float32(v12.Y*v16.X)
	v21 = c
	goto _78
_78:
	t11 = v21
	v22 = t11
	v27 = v20.S
	v23 = v46.V
	v24 = Vec3{
		X: v22.X + float32(v27*v23.X),
		Y: v22.Y + float32(v27*v23.Y),
		Z: v22.Z + float32(v27*v23.Z),
	}
	goto _83
_83:
	t21 = v24
	v26 = t21
	v38 = v46.S
	v28 = v20.V
	v29 = Vec3{
		X: v26.X - float32(v38*v28.X),
		Y: v26.Y - float32(v38*v28.Y),
		Z: v26.Z - float32(v38*v28.Z),
	}
	goto _88
_88:
	t31 = v29
	v311 = v20.V
	v32 = v46.V
	v53 = float32(v311.X*v32.X) + float32(v311.Y*v32.Y) + float32(v311.Z*v32.Z)
	goto _92
_92:
	q1 = Quat{
		V: t31,
		S: float32(v20.S*v46.S) + v53,
	}
	v73 = q1
	goto _94
_94:
	v33 = v73.V
	v35 = v33
	v37 = v33
	v80 = float32(v35.X*v37.X) + float32(v35.Y*v37.Y) + float32(v35.Z*v37.Z)
	goto _101
_101:
	v64 = sqrtf(tls, v80)
	goto _97
_97:
	rotationChord = float32(float32FromFloat32(2) * v64)
	shapeId = (*b3Body)(unsafe.Pointer(fastBody)).HeadShapeId
	for shapeId != -int32(1) {
		if v31 = !!(0 <= shapeId && shapeId < (*b3World)(unsafe.Pointer(world1)).Shapes.Count); !v31 {
			b3InternalAssert(tls, __ccgo_ts+1980, __ccgo_ts+36604, int32FromInt32(522))
		}
		_ = v31 || bool(int32FromInt32(0) != 0)
		fastShape = (*b3World)(unsafe.Pointer(world1)).Shapes.Data + uintptr(shapeId)*208
		shapeId = (*b3Shape)(unsafe.Pointer(fastShape)).NextShapeId
		(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).FastShape = fastShape
		v103 = xf1
		v20 = v103.Q
		v12 = (*b3Shape)(unsafe.Pointer(fastShape)).LocalCentroid
		v16 = v20.V
		v21 = v12
		c.X = float32(v16.Y*v21.Z) - float32(v16.Z*v21.Y)
		c.Y = float32(v16.Z*v21.X) - float32(v16.X*v21.Z)
		c.Z = float32(v16.X*v21.Y) - float32(v16.Y*v21.X)
		v22 = c
		goto _109
	_109:
		t1 = v22
		v23 = t1
		v27 = v20.S
		v24 = v12
		v26 = Vec3{
			X: v23.X + float32(v27*v24.X),
			Y: v23.Y + float32(v27*v24.Y),
			Z: v23.Z + float32(v27*v24.Z),
		}
		goto _114
	_114:
		t2 = v26
		v28 = v20.V
		v29 = t2
		c.X = float32(v28.Y*v29.Z) - float32(v28.Z*v29.Y)
		c.Y = float32(v28.Z*v29.X) - float32(v28.X*v29.Z)
		c.Z = float32(v28.X*v29.Y) - float32(v28.Y*v29.X)
		v311 = c
		goto _118
	_118:
		t3 = v311
		v33 = v12
		v38 = float32FromFloat32(2)
		v35 = t3
		v37 = Vec3{
			X: v33.X + float32(v38*v35.X),
			Y: v33.Y + float32(v38*v35.Y),
			Z: v33.Z + float32(v38*v35.Z),
		}
		goto _125
	_125:
		v32 = v37
		goto _120
	_120:
		rv = v32
		v40 = rv
		v42 = v103.P
		v43 = Vec3{
			X: v40.X + v42.X,
			Y: v40.Y + v42.Y,
			Z: v40.Z + v42.Z,
		}
		goto _131
	_131:
		v39 = v43
		goto _127
	_127:
		(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Centroid1 = v39
		v103 = xf2
		v20 = v103.Q
		v12 = (*b3Shape)(unsafe.Pointer(fastShape)).LocalCentroid
		v16 = v20.V
		v21 = v12
		c.X = float32(v16.Y*v21.Z) - float32(v16.Z*v21.Y)
		c.Y = float32(v16.Z*v21.X) - float32(v16.X*v21.Z)
		c.Z = float32(v16.X*v21.Y) - float32(v16.Y*v21.X)
		v22 = c
		goto _138
	_138:
		t1 = v22
		v23 = t1
		v27 = v20.S
		v24 = v12
		v26 = Vec3{
			X: v23.X + float32(v27*v24.X),
			Y: v23.Y + float32(v27*v24.Y),
			Z: v23.Z + float32(v27*v24.Z),
		}
		goto _143
	_143:
		t2 = v26
		v28 = v20.V
		v29 = t2
		c.X = float32(v28.Y*v29.Z) - float32(v28.Z*v29.Y)
		c.Y = float32(v28.Z*v29.X) - float32(v28.X*v29.Z)
		c.Z = float32(v28.X*v29.Y) - float32(v28.Y*v29.X)
		v311 = c
		goto _147
	_147:
		t3 = v311
		v33 = v12
		v38 = float32FromFloat32(2)
		v35 = t3
		v37 = Vec3{
			X: v33.X + float32(v38*v35.X),
			Y: v33.Y + float32(v38*v35.Y),
			Z: v33.Z + float32(v38*v35.Z),
		}
		goto _154
	_154:
		v32 = v37
		goto _149
	_149:
		rv = v32
		v40 = rv
		v42 = v103.P
		v43 = Vec3{
			X: v40.X + v42.X,
			Y: v40.Y + v42.Y,
			Z: v40.Z + v42.Z,
		}
		goto _160
	_160:
		v39 = v43
		goto _156
	_156:
		(*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Centroid2 = v39
		box1 = (*b3Shape)(unsafe.Pointer(fastShape)).Aabb
		v161 = b3ComputeShapeAABB(tls, fastShape, xf2)
		v9 = base1
		v27 = float32(float64(v9.X + v161.LowerBound.X))
		goto _164
	_164:
		out.LowerBound.X = v27
		v38 = float32(float64(v9.Y + v161.LowerBound.Y))
		goto _166
	_166:
		out.LowerBound.Y = v38
		v53 = float32(float64(v9.Z + v161.LowerBound.Z))
		goto _168
	_168:
		out.LowerBound.Z = v53
		v64 = float32(float64(v9.X + v161.UpperBound.X))
		goto _170
	_170:
		out.UpperBound.X = v64
		v80 = float32(float64(v9.Y + v161.UpperBound.Y))
		goto _172
	_172:
		out.UpperBound.Y = v80
		v85 = float32(float64(v9.Z + v161.UpperBound.Z))
		goto _174
	_174:
		out.UpperBound.Z = v85
		v175 = out
		goto _176
	_176:
		// xf2 is relative to the base, so translate the box back to world space, rounding outward
		box2 = v175
		// Store this to avoid double computation in the case there is no impact event
		(*b3Shape)(unsafe.Pointer(fastShape)).Aabb = box2
		// No continuous collision for meshes
		if (*b3Shape)(unsafe.Pointer(fastShape)).Type1 == int32(b3_meshShape) || (*b3Shape)(unsafe.Pointer(fastShape)).Type1 == int32(b3_heightShape) {
			continue
		}
		// No continuous collision for sensors
		if (*b3Shape)(unsafe.Pointer(fastShape)).SensorIndex != -int32(1) {
			continue
		}
		if int32FromUint8(isBullet) == false1 {
			isShapeFast = b3IsShapeFast(tls, fastShape, (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Centroid1, (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Centroid2, rotationChord, safetyFactor)
			if int32FromUint8(isShapeFast) == false1 {
				continue
			}
		}
		v161 = box1
		v175 = box2
		v12 = v161.LowerBound
		v16 = v175.LowerBound
		v27 = v12.X
		v38 = v16.X
		if v27 < v38 {
			v64 = v27
		} else {
			v64 = v38
		}
		v53 = v64
		goto _186
	_186:
		v80 = v12.Y
		v85 = v16.Y
		if v80 < v85 {
			v96 = v80
		} else {
			v96 = v85
		}
		v91 = v96
		goto _191
	_191:
		v100 = v12.Z
		v111 = v16.Z
		if v100 < v111 {
			v140 = v100
		} else {
			v140 = v111
		}
		v122 = v140
		goto _196
	_196:
		v21 = Vec3{
			X: v53,
			Y: v91,
			Z: v122,
		}
		goto _182
	_182:
		out1.LowerBound = v21
		v22 = v161.UpperBound
		v23 = v175.UpperBound
		v151 = v22.X
		v163 = v23.X
		if v151 > v163 {
			v167 = v151
		} else {
			v167 = v163
		}
		v165 = v167
		goto _205
	_205:
		v169 = v22.Y
		v171 = v23.Y
		if v169 > v171 {
			v183 = v169
		} else {
			v183 = v171
		}
		v173 = v183
		goto _210
	_210:
		v184 = v22.Z
		v185 = v23.Z
		if v184 > v185 {
			v188 = v184
		} else {
			v188 = v185
		}
		v187 = v188
		goto _215
	_215:
		v24 = Vec3{
			X: v165,
			Y: v173,
			Z: v187,
		}
		goto _201
	_201:
		out1.UpperBound = v24
		v177 = out1
		goto _218
	_218:
		sweptBox = v177
		b3DynamicTree_Query(tls, staticTree, sweptBox, uint64FromUint64(0xffffffffffffffff), boolUint8(false1 != 0), __ccgo_fp(b3ContinuousQueryCallback), bp)
		if isBullet != 0 {
			b3DynamicTree_Query(tls, kinematicTree, sweptBox, uint64FromUint64(0xffffffffffffffff), boolUint8(false1 != 0), __ccgo_fp(b3ContinuousQueryCallback), bp)
			b3DynamicTree_Query(tls, dynamicTree, sweptBox, uint64FromUint64(0xffffffffffffffff), boolUint8(false1 != 0), __ccgo_fp(b3ContinuousQueryCallback), bp)
		}
	}
	speculativeScalar = float32(float32FromFloat32(4) * float32(float32FromFloat32(0.005)*b3GetLengthUnitsPerMeter(tls)))
	if (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Fraction < float32FromFloat32(1) {
		v20 = sweep.Q1
		v46 = sweep.Q2
		v27 = (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Fraction
		v73 = v20
		v74 = v46
		v38 = float32(v73.V.X*v74.V.X) + float32(v73.V.Y*v74.V.Y) + float32(v73.V.Z*v74.V.Z) + float32(v73.S*v74.S)
		goto _225
	_225:
		if v38 < float32FromFloat32(0) {
			v20 = Quat{
				V: Vec3{
					X: -v20.V.X,
					Y: -v20.V.Y,
					Z: -v20.V.Z,
				},
				S: -v20.S,
			}
		}
		v12 = v20.V
		v16 = v46.V
		v53 = v27
		if v31 = !!(float32FromFloat32(0) <= v53 && v53 <= float32FromFloat32(1)); !v31 {
			b3InternalAssert(tls, __ccgo_ts+9410, __ccgo_ts+6108, int32FromInt32(395))
		}
		_ = v31 || bool(int32FromInt32(0) != 0)
		c1 = Vec3{
			X: float32((float32FromFloat32(1)-v53)*v12.X) + float32(v53*v16.X),
			Y: float32((float32FromFloat32(1)-v53)*v12.Y) + float32(v53*v16.Y),
			Z: float32((float32FromFloat32(1)-v53)*v12.Z) + float32(v53*v16.Z),
		}
		v21 = c1
		goto _231
	_231:
		q3.V = v21
		q3.S = float32((float32FromFloat32(1)-v27)*v20.S) + float32(v27*v46.S)
		v104 = q3
		v133 = v104
		v219 = v104
		v64 = float32(v133.V.X*v219.V.X) + float32(v133.V.Y*v219.V.Y) + float32(v133.V.Z*v219.V.Z) + float32(v133.S*v219.S)
		goto _238
	_238:
		lengthSq = v64
		if lengthSq > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
			s3 = float32FromFloat32(1) / sqrtf(tls, lengthSq)
			qn = Quat{
				V: Vec3{
					X: float32(s3 * v104.V.X),
					Y: float32(s3 * v104.V.Y),
					Z: float32(s3 * v104.V.Z),
				},
				S: float32(s3 * v104.S),
			}
			v220 = qn
			goto _240
		}
		v220 = b3Quat_identity
		goto _240
	_240:
		v93 = v220
		goto _233
	_233:
		// Handle time of impact event. The sweep is relative to the base, so re-add the base
		// to return the advanced pose to world space.
		q4 = v93
		v22 = sweep.C1
		v23 = sweep.C2
		v80 = (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Fraction
		if v6 = !!(float32FromFloat32(0) <= v80 && v80 <= float32FromFloat32(1)); !v6 {
			b3InternalAssert(tls, __ccgo_ts+9410, __ccgo_ts+6108, int32FromInt32(395))
		}
		_ = v6 || bool(int32FromInt32(0) != 0)
		c1 = Vec3{
			X: float32((float32FromFloat32(1)-v80)*v22.X) + float32(v80*v23.X),
			Y: float32((float32FromFloat32(1)-v80)*v22.Y) + float32(v80*v23.Y),
			Z: float32((float32FromFloat32(1)-v80)*v22.Z) + float32(v80*v23.Z),
		}
		v24 = c1
		goto _246
	_246:
		c2 = v24
		v222 = q4
		v26 = sweep.LocalCenter
		v28 = v222.V
		v29 = v26
		c.X = float32(v28.Y*v29.Z) - float32(v28.Z*v29.Y)
		c.Y = float32(v28.Z*v29.X) - float32(v28.X*v29.Z)
		c.Z = float32(v28.X*v29.Y) - float32(v28.Y*v29.X)
		v311 = c
		goto _252
	_252:
		t1 = v311
		v32 = t1
		v85 = v222.S
		v33 = v26
		v35 = Vec3{
			X: v32.X + float32(v85*v33.X),
			Y: v32.Y + float32(v85*v33.Y),
			Z: v32.Z + float32(v85*v33.Z),
		}
		goto _257
	_257:
		t2 = v35
		v37 = v222.V
		v39 = t2
		c.X = float32(v37.Y*v39.Z) - float32(v37.Z*v39.Y)
		c.Y = float32(v37.Z*v39.X) - float32(v37.X*v39.Z)
		c.Z = float32(v37.X*v39.Y) - float32(v37.Y*v39.X)
		v40 = c
		goto _261
	_261:
		t3 = v40
		v43 = v26
		v91 = float32FromFloat32(2)
		v44 = t3
		v47 = Vec3{
			X: v43.X + float32(v91*v44.X),
			Y: v43.Y + float32(v91*v44.Y),
			Z: v43.Z + float32(v91*v44.Z),
		}
		goto _268
	_268:
		v42 = v47
		goto _263
	_263:
		v48 = c2
		v49 = v42
		v50 = Vec3{
			X: v48.X - v49.X,
			Y: v48.Y - v49.Y,
			Z: v48.Z - v49.Z,
		}
		goto _272
	_272:
		origin1 = v50
		v9 = base1
		v52 = origin1
		v10 = Pos{
			X: v9.X + v52.X,
			Y: v9.Y + v52.Y,
			Z: v9.Z + v52.Z,
		}
		goto _276
	_276:
		// Advance body
		transform = WorldTransform{
			P: v10,
			Q: q4,
		}
		v11 = base1
		v54 = c2
		v14 = Pos{
			X: v11.X + v54.X,
			Y: v11.Y + v54.Y,
			Z: v11.Z + v54.Z,
		}
		goto _280
	_280:
		center = v14
		(*b3BodySim)(unsafe.Pointer(fastBodySim)).Transform = transform
		(*b3BodySim)(unsafe.Pointer(fastBodySim)).Center = center
		(*b3BodySim)(unsafe.Pointer(fastBodySim)).Rotation0 = q4
		(*b3BodySim)(unsafe.Pointer(fastBodySim)).Center0 = center
		*(*uint32_t)(unsafe.Add(nil, fastBodySim+40)) |= uint32(b3_hadTimeOfImpact)
		if v31 = !!(0 <= bodySimIndex && bodySimIndex < (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodyStates.Count); !v31 {
			b3InternalAssert(tls, __ccgo_ts+36973, __ccgo_ts+36604, int32FromInt32(587))
		}
		_ = v31 || bool(int32FromInt32(0) != 0)
		// Timeloss means there is a lost gravity contribution. Other forces and torques are ignored for now.
		fastBodyState = (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodyStates.Data + uintptr(bodySimIndex)*64
		v3 = (*b3BodyState)(unsafe.Pointer(fastBodyState)).LinearVelocity
		timeLoss = float32((float32FromFloat32(1) - (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Fraction) * dt)
		v27 = float32(-timeLoss * (*b3BodySim)(unsafe.Pointer(fastBodySim)).GravityScale)
		v12 = (*b3World)(unsafe.Pointer(world1)).Gravity
		v16 = Vec3{
			X: float32(v27 * v12.X),
			Y: float32(v27 * v12.Y),
			Z: float32(v27 * v12.Z),
		}
		goto _285
	_285:
		dv = v16
		v21 = v3
		v22 = dv
		v23 = Vec3{
			X: v21.X + v22.X,
			Y: v21.Y + v22.Y,
			Z: v21.Z + v22.Z,
		}
		goto _289
	_289:
		(*b3BodyState)(unsafe.Pointer(fastBodyState)).LinearVelocity = v23
		if v31 = !!(0 <= bodySimIndex && bodySimIndex < (*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Count); !v31 {
			b3InternalAssert(tls, __ccgo_ts+37048, __ccgo_ts+36604, int32FromInt32(594))
		}
		_ = v31 || bool(int32FromInt32(0) != 0)
		// The move event was written before CCD, so correct it with the impact pose
		event = (*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Data + uintptr(bodySimIndex)*48
		(*BodyMoveEvent)(unsafe.Pointer(event)).Transform = (*b3BodySim)(unsafe.Pointer(fastBodySim)).Transform
		// Prepare AABBs for broad-phase.
		// Even though a body is fast, it may not move much. So the AABB may not need enlargement.
		shapeId = (*b3Body)(unsafe.Pointer(fastBody)).HeadShapeId
		for shapeId != -int32(1) {
			if v31 = !!(0 <= shapeId && shapeId < (*b3World)(unsafe.Pointer(world1)).Shapes.Count); !v31 {
				b3InternalAssert(tls, __ccgo_ts+1980, __ccgo_ts+36604, int32FromInt32(603))
			}
			_ = v31 || bool(int32FromInt32(0) != 0)
			shape = (*b3World)(unsafe.Pointer(world1)).Shapes.Data + uintptr(shapeId)*208
			// Must recompute aabb at the interpolated transform
			aabb1 = b3ComputeFatShapeAABB(tls, shape, transform, speculativeScalar)
			(*b3Shape)(unsafe.Pointer(shape)).Aabb = aabb1
			shapeFatAABB = (*b3World)(unsafe.Pointer(world1)).FatAABBs.Data + uintptr(shapeId)*24
			v161 = *(*AABB)(unsafe.Add(nil, shapeFatAABB))
			v175 = aabb1
			if v161.LowerBound.X > v175.LowerBound.X || v175.UpperBound.X > v161.UpperBound.X {
				v294 = boolUint8(false1 != 0)
				goto _295
			}
			if v161.LowerBound.Y > v175.LowerBound.Y || v175.UpperBound.Y > v161.UpperBound.Y {
				v294 = boolUint8(false1 != 0)
				goto _295
			}
			if v161.LowerBound.Z > v175.LowerBound.Z || v175.UpperBound.Z > v161.UpperBound.Z {
				v294 = boolUint8(false1 != 0)
				goto _295
			}
			v294 = boolUint8(true1 != 0)
			goto _295
		_295:
			if int32FromUint8(v294) == false1 {
				v177 = aabb1
				v27 = (*b3Shape)(unsafe.Pointer(shape)).AabbMargin
				radius = Vec3{
					X: v27,
					Y: v27,
					Z: v27,
				}
				v12 = v177.LowerBound
				v16 = radius
				v21 = Vec3{
					X: v12.X - v16.X,
					Y: v12.Y - v16.Y,
					Z: v12.Z - v16.Z,
				}
				goto _301
			_301:
				out2.LowerBound = v21
				v22 = v177.UpperBound
				v23 = radius
				v24 = Vec3{
					X: v22.X + v23.X,
					Y: v22.Y + v23.Y,
					Z: v22.Z + v23.Z,
				}
				goto _305
			_305:
				out2.UpperBound = v24
				v178 = out2
				goto _307
			_307:
				*(*AABB)(unsafe.Add(nil, shapeFatAABB)) = v178
				// Regular bodies mark the hierarchy as moved using atomic operations.
				// Bullets are handled separately at a later stage.
				if int32FromUint8(isBullet) == false1 {
					v2 = (*b3Shape)(unsafe.Pointer(shape)).ProxyKey
					proxyType = v2 & int32FromInt32(3)
					proxyId = v2 >> int32(2)
					b3DynamicTree_MarkProxyMoved(tls, world1+800+uintptr(proxyType)*112, proxyId, *(*AABB)(unsafe.Add(nil, shapeFatAABB)))
				} else {
					*(*uint32_t)(unsafe.Add(nil, fastBodySim+40)) |= uint32(b3_enlargeBulletBounds)
				}
			}
			shapeId = (*b3Shape)(unsafe.Pointer(shape)).NextShapeId
		}
	} else {
		// No time of impact event
		// Advance body
		(*b3BodySim)(unsafe.Pointer(fastBodySim)).Rotation0 = (*b3BodySim)(unsafe.Pointer(fastBodySim)).Transform.Q
		(*b3BodySim)(unsafe.Pointer(fastBodySim)).Center0 = (*b3BodySim)(unsafe.Pointer(fastBodySim)).Center
		// Prepare AABBs for broad-phase
		shapeId = (*b3Body)(unsafe.Pointer(fastBody)).HeadShapeId
		for shapeId != -int32(1) {
			if v31 = !!(0 <= shapeId && shapeId < (*b3World)(unsafe.Pointer(world1)).Shapes.Count); !v31 {
				b3InternalAssert(tls, __ccgo_ts+1980, __ccgo_ts+36604, int32FromInt32(641))
			}
			_ = v31 || bool(int32FromInt32(0) != 0)
			shape1 = (*b3World)(unsafe.Pointer(world1)).Shapes.Data + uintptr(shapeId)*208
			// shape->aabb is still valid from above
			shapeFatAABB1 = (*b3World)(unsafe.Pointer(world1)).FatAABBs.Data + uintptr(shapeId)*24
			v161 = *(*AABB)(unsafe.Add(nil, shapeFatAABB1))
			v175 = (*b3Shape)(unsafe.Pointer(shape1)).Aabb
			if v161.LowerBound.X > v175.LowerBound.X || v175.UpperBound.X > v161.UpperBound.X {
				v294 = boolUint8(false1 != 0)
				goto _313
			}
			if v161.LowerBound.Y > v175.LowerBound.Y || v175.UpperBound.Y > v161.UpperBound.Y {
				v294 = boolUint8(false1 != 0)
				goto _313
			}
			if v161.LowerBound.Z > v175.LowerBound.Z || v175.UpperBound.Z > v161.UpperBound.Z {
				v294 = boolUint8(false1 != 0)
				goto _313
			}
			v294 = boolUint8(true1 != 0)
			goto _313
		_313:
			if int32FromUint8(v294) == false1 {
				v177 = (*b3Shape)(unsafe.Pointer(shape1)).Aabb
				v27 = (*b3Shape)(unsafe.Pointer(shape1)).AabbMargin
				radius = Vec3{
					X: v27,
					Y: v27,
					Z: v27,
				}
				v12 = v177.LowerBound
				v16 = radius
				v21 = Vec3{
					X: v12.X - v16.X,
					Y: v12.Y - v16.Y,
					Z: v12.Z - v16.Z,
				}
				goto _319
			_319:
				out2.LowerBound = v21
				v22 = v177.UpperBound
				v23 = radius
				v24 = Vec3{
					X: v22.X + v23.X,
					Y: v22.Y + v23.Y,
					Z: v22.Z + v23.Z,
				}
				goto _323
			_323:
				out2.UpperBound = v24
				v178 = out2
				goto _325
			_325:
				*(*AABB)(unsafe.Add(nil, shapeFatAABB1)) = v178
				if int32FromUint8(isBullet) == false1 {
					v2 = (*b3Shape)(unsafe.Pointer(shape1)).ProxyKey
					proxyType = v2 & int32FromInt32(3)
					proxyId = v2 >> int32(2)
					b3DynamicTree_MarkProxyMoved(tls, world1+800+uintptr(proxyType)*112, proxyId, *(*AABB)(unsafe.Add(nil, shapeFatAABB1)))
				} else {
					*(*uint32_t)(unsafe.Add(nil, fastBodySim+40)) |= uint32(b3_enlargeBulletBounds)
				}
			}
			shapeId = (*b3Shape)(unsafe.Pointer(shape1)).NextShapeId
		}
	}
	// Push sensor hits on the the task context for serial processing.
	i = 0
	for {
		if !(i < (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).SensorCount) {
			break
		}
		// Skip any sensor hits that occurred after a solid hit
		if *(*float32)(unsafe.Add(nil, bp+196+uintptr(i)*4)) < (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).Fraction {
			if (*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Count >= (*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Capacity {
				oldSize = int32FromUint64(uint64FromInt32((*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Capacity) * uint64(8))
				if (*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Capacity == 0 {
					v2 = int32(8)
				} else {
					v2 = int32(2) * (*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Capacity
				}
				newCapacity = v2
				newSize = int32FromUint64(uint64FromInt32(newCapacity) * uint64(8))
				(*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Data = b3GrowAlloc(tls, (*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Data, oldSize, newSize)
				(*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Capacity = newCapacity
			}
			v1 = taskContext + 24 + 8
			v2 = *(*int32)(unsafe.Pointer(v1))
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			*(*b3SensorHit)(unsafe.Add(nil, (*b3TaskContext)(unsafe.Pointer(taskContext)).SensorHits.Data+uintptr(v2)*8)) = *(*b3SensorHit)(unsafe.Add(nil, bp+132+uintptr(i)*8))
		}
		goto _327
	_327:
		;
		i = i + 1
	}
	v2 = (*b3TaskContext)(unsafe.Pointer(taskContext)).DistanceIterations
	v308 = (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).DistanceIterations
	if v2 > v308 {
		v328 = v2
	} else {
		v328 = v308
	}
	v326 = v328
	goto _334
_334:
	(*b3TaskContext)(unsafe.Pointer(taskContext)).DistanceIterations = v326
	v2 = (*b3TaskContext)(unsafe.Pointer(taskContext)).PushBackIterations
	v308 = (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).PushBackIterations
	if v2 > v308 {
		v328 = v2
	} else {
		v328 = v308
	}
	v326 = v328
	goto _339
_339:
	(*b3TaskContext)(unsafe.Pointer(taskContext)).PushBackIterations = v326
	v2 = (*b3TaskContext)(unsafe.Pointer(taskContext)).RootIterations
	v308 = (*(*b3ContinuousContext)(unsafe.Add(nil, bp))).RootIterations
	if v2 > v308 {
		v328 = v2
	} else {
		v328 = v308
	}
	v326 = v328
	goto _344
_344:
	(*b3TaskContext)(unsafe.Pointer(taskContext)).RootIterations = v326
}

// C documentation
//
//	// Parallel solver task
func b3SolverTask(tls *_Stack, taskContext uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var activeColorCount, bodySyncIndex, colorIndex, colorIndex1, colorIndex2, colorIndex3, graphSyncIndex, iterationStageIndex, iterationStageIndex1, j, j1, j2, previousSyncIndex, restitutionIterations, spinCount, stageIndex, stageIndex1, subStepCount, subStepIndex, syncIndex, workerIndex, v1 int32
	var context, profile, stage, stages, workerContext uintptr
	var convexSyncIndex, jointSyncIndex, lastSyncBits, meshSyncIndex, syncBits, syncBits1, v27, v28 uint32_t
	var useBias, v2 uint8
	var v4 bool
	var _ /* ticks at bp+8 */ uint64_t
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = activeColorCount, bodySyncIndex, colorIndex, colorIndex1, colorIndex2, colorIndex3, context, convexSyncIndex, graphSyncIndex, iterationStageIndex, iterationStageIndex1, j, j1, j2, jointSyncIndex, lastSyncBits, meshSyncIndex, previousSyncIndex, profile, restitutionIterations, spinCount, stage, stageIndex, stageIndex1, stages, subStepCount, subStepIndex, syncBits, syncBits1, syncIndex, useBias, workerContext, workerIndex, v1, v2, v27, v28, v4
	workerContext = taskContext
	workerIndex = (*b3WorkerContext)(unsafe.Pointer(workerContext)).WorkerIndex
	context = (*b3WorkerContext)(unsafe.Pointer(workerContext)).Context
	activeColorCount = (*b3StepContext)(unsafe.Pointer(context)).ActiveColorCount
	stages = (*b3StepContext)(unsafe.Pointer(context)).Stages
	profile = (*b3StepContext)(unsafe.Pointer(context)).World + 5308
	v1 = 0
	*(*int32)(unsafe.Pointer(bp)) = v1
	v2 = __builtin___atomic_compare_exchange_n(tls, context+4576, bp, int32(1), boolUint8(false1 != 0), int32(__ATOMIC_SEQ_CST), int32(__ATOMIC_SEQ_CST))
	goto _3
_3:
	if v2 != 0 {
		(*b3StepContext)(unsafe.Pointer(context)).OrchestratorIndex = workerIndex
		// The orchestrator synchronizes the workers and does work itself.
		//
		// This needs to be a task for the main thread because the user's task system may execute
		// the tasks serially and this is the first task. This single task is able to fully
		// complete all work even if all other workers are blocked.
		// Stages are re-used by loops so that I don't need more stages for large substep counts.
		// The sync indices grow monotonically for the body/graph/constraint groupings because they share solver blocks.
		// The stage index and sync indices are combined in to sync bits for atomic synchronization.
		// The workers need to compute the previous sync index for a given stage so that CAS works correctly. This
		// setup makes this easy to do.
		/*
			b3_stagePrepareJoints,
			b3_stagePrepareContacts,
			b3_stageIntegrateVelocities,
			b3_stageWarmStart,
			b3_stageSolve,
			b3_stageIntegratePositions,
			b3_stageRelax,
			b3_stageStoreImpulses
		*/
		*(*uint64_t)(unsafe.Add(nil, bp+8)) = b3GetTicks(tls)
		bodySyncIndex = int32(1)
		stageIndex = 0
		// Prepare joint constraints
		jointSyncIndex = uint32(1)
		syncBits = jointSyncIndex<<int32FromInt32(16) | uint32FromInt32(stageIndex)
		if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(stageIndex)*24))).Type1 == int32(b3_stagePrepareJoints)); !v4 {
			b3InternalAssert(tls, __ccgo_ts+37437, __ccgo_ts+36604, int32FromInt32(1208))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		b3ExecuteMainStage(tls, stages+uintptr(stageIndex)*24, context, syncBits)
		stageIndex = stageIndex + int32(1)
		jointSyncIndex = jointSyncIndex + uint32(1)
		// Prepare convex contact constraints
		convexSyncIndex = uint32(1)
		syncBits = convexSyncIndex<<int32FromInt32(16) | uint32FromInt32(stageIndex)
		if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(stageIndex)*24))).Type1 == int32(b3_stagePrepareWideContacts)); !v4 {
			b3InternalAssert(tls, __ccgo_ts+37486, __ccgo_ts+36604, int32FromInt32(1216))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		b3ExecuteMainStage(tls, stages+uintptr(stageIndex)*24, context, syncBits)
		stageIndex = stageIndex + int32(1)
		convexSyncIndex = convexSyncIndex + uint32(1)
		// Prepare mesh contact constraints
		meshSyncIndex = uint32(1)
		syncBits = meshSyncIndex<<int32FromInt32(16) | uint32FromInt32(stageIndex)
		if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(stageIndex)*24))).Type1 == int32(b3_stagePrepareContacts)); !v4 {
			b3InternalAssert(tls, __ccgo_ts+37541, __ccgo_ts+36604, int32FromInt32(1224))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		b3ExecuteMainStage(tls, stages+uintptr(stageIndex)*24, context, syncBits)
		stageIndex = stageIndex + int32(1)
		meshSyncIndex = meshSyncIndex + uint32(1)
		// Single-threaded overflow work. These constraints don't fit in the graph coloring.
		b3PrepareJoints_Overflow(tls, context)
		b3PrepareContacts_Overflow(tls, context)
		*(*float32)(unsafe.Add(nil, profile+24)) += b3GetMillisecondsAndReset(tls, bp+8)
		graphSyncIndex = int32(1)
		subStepCount = (*b3StepContext)(unsafe.Pointer(context)).SubStepCount
		subStepIndex = 0
		for {
			if !(subStepIndex < subStepCount) {
				break
			}
			// stageIndex restarted each iteration
			// syncBits still increases monotonically because the upper bits increase each iteration
			iterationStageIndex = stageIndex
			// Integrate velocities
			syncBits = uint32FromInt32(bodySyncIndex<<int32(16) | iterationStageIndex)
			if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(iterationStageIndex)*24))).Type1 == int32(b3_stageIntegrateVelocities)); !v4 {
				b3InternalAssert(tls, __ccgo_ts+37592, __ccgo_ts+36604, int32FromInt32(1245))
			}
			_ = v4 || bool(int32FromInt32(0) != 0)
			b3ExecuteMainStage(tls, stages+uintptr(iterationStageIndex)*24, context, syncBits)
			iterationStageIndex = iterationStageIndex + int32(1)
			bodySyncIndex = bodySyncIndex + int32(1)
			*(*float32)(unsafe.Add(nil, profile+28)) += b3GetMillisecondsAndReset(tls, bp+8)
			// Warm start constraints
			b3WarmStartJoints_Overflow(tls, context)
			b3WarmStartContacts_Overflow(tls, context)
			colorIndex = 0
			for {
				if !(colorIndex < activeColorCount) {
					break
				}
				syncBits = uint32FromInt32(graphSyncIndex<<int32(16) | iterationStageIndex)
				if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(iterationStageIndex)*24))).Type1 == int32(b3_stageWarmStart)); !v4 {
					b3InternalAssert(tls, __ccgo_ts+37656, __ccgo_ts+36604, int32FromInt32(1259))
				}
				_ = v4 || bool(int32FromInt32(0) != 0)
				b3ExecuteMainStage(tls, stages+uintptr(iterationStageIndex)*24, context, syncBits)
				iterationStageIndex = iterationStageIndex + int32(1)
				goto _9
			_9:
				;
				colorIndex = colorIndex + 1
			}
			graphSyncIndex = graphSyncIndex + int32(1)
			*(*float32)(unsafe.Add(nil, profile+32)) += b3GetMillisecondsAndReset(tls, bp+8)
			// Solve constraints
			useBias = boolUint8(true1 != 0)
			j = 0
			for {
				if !(j < int32(_ITERATIONS)) {
					break
				}
				// Overflow constraints have lower priority. Typically these are dynamic-vs-dynamic.
				b3SolveJoints_Overflow(tls, context, useBias)
				b3PushContacts_Overflow(tls, context)
				colorIndex1 = 0
				for {
					if !(colorIndex1 < activeColorCount) {
						break
					}
					syncBits = uint32FromInt32(graphSyncIndex<<int32(16) | iterationStageIndex)
					if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(iterationStageIndex)*24))).Type1 == int32(b3_stageSolve)); !v4 {
						b3InternalAssert(tls, __ccgo_ts+37710, __ccgo_ts+36604, int32FromInt32(1278))
					}
					_ = v4 || bool(int32FromInt32(0) != 0)
					b3ExecuteMainStage(tls, stages+uintptr(iterationStageIndex)*24, context, syncBits)
					iterationStageIndex = iterationStageIndex + int32(1)
					goto _12
				_12:
					;
					colorIndex1 = colorIndex1 + 1
				}
				graphSyncIndex = graphSyncIndex + int32(1)
				goto _11
			_11:
				;
				j = j + 1
			}
			*(*float32)(unsafe.Add(nil, profile+36)) += b3GetMillisecondsAndReset(tls, bp+8)
			// Integrate positions
			if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(iterationStageIndex)*24))).Type1 == int32(b3_stageIntegratePositions)); !v4 {
				b3InternalAssert(tls, __ccgo_ts+37760, __ccgo_ts+36604, int32FromInt32(1288))
			}
			_ = v4 || bool(int32FromInt32(0) != 0)
			syncBits = uint32FromInt32(bodySyncIndex<<int32(16) | iterationStageIndex)
			b3ExecuteMainStage(tls, stages+uintptr(iterationStageIndex)*24, context, syncBits)
			iterationStageIndex = iterationStageIndex + int32(1)
			bodySyncIndex = bodySyncIndex + int32(1)
			*(*float32)(unsafe.Add(nil, profile+40)) += b3GetMillisecondsAndReset(tls, bp+8)
			// Relax constraints
			useBias = boolUint8(false1 != 0)
			j1 = 0
			for {
				if !(j1 < int32(_RELAX_ITERATIONS)) {
					break
				}
				b3SolveJoints_Overflow(tls, context, useBias)
				b3SolveContacts_Overflow(tls, context)
				colorIndex2 = 0
				for {
					if !(colorIndex2 < activeColorCount) {
						break
					}
					syncBits = uint32FromInt32(graphSyncIndex<<int32(16) | iterationStageIndex)
					if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(iterationStageIndex)*24))).Type1 == int32(b3_stageRelax)); !v4 {
						b3InternalAssert(tls, __ccgo_ts+37823, __ccgo_ts+36604, int32FromInt32(1306))
					}
					_ = v4 || bool(int32FromInt32(0) != 0)
					b3ExecuteMainStage(tls, stages+uintptr(iterationStageIndex)*24, context, syncBits)
					iterationStageIndex = iterationStageIndex + int32(1)
					goto _16
				_16:
					;
					colorIndex2 = colorIndex2 + 1
				}
				graphSyncIndex = graphSyncIndex + int32(1)
				goto _15
			_15:
				;
				j1 = j1 + 1
			}
			*(*float32)(unsafe.Add(nil, profile+44)) += b3GetMillisecondsAndReset(tls, bp+8)
			goto _7
		_7:
			;
			subStepIndex = subStepIndex + 1
		}
		// Advance the stage according to the sub-stepping tasks just completed
		// integrate velocities / warm start / solve / integrate positions / relax
		stageIndex = stageIndex + (int32(1) + activeColorCount + int32(_ITERATIONS)*activeColorCount + int32(1) + int32(_RELAX_ITERATIONS)*activeColorCount)
		restitutionIterations = (*b3World)(unsafe.Pointer((*b3StepContext)(unsafe.Pointer(context)).World)).RestitutionIterations
		if v4 = restitutionIterations > 0; v4 {
			v1 = atomicLoadNInt32(context+2972, int32FromInt32(__ATOMIC_SEQ_CST))
			goto _19
		_19:
		}
		if v4 && v1 != 0 {
			j2 = 0
			for {
				if !(j2 < restitutionIterations) {
					break
				}
				b3ApplyRestitution_Overflow(tls, context)
				iterationStageIndex1 = stageIndex
				colorIndex3 = 0
				for {
					if !(colorIndex3 < activeColorCount) {
						break
					}
					syncBits = uint32FromInt32(graphSyncIndex<<int32(16) | iterationStageIndex1)
					if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(iterationStageIndex1)*24))).Type1 == int32(b3_stageRestitution)); !v4 {
						b3InternalAssert(tls, __ccgo_ts+37873, __ccgo_ts+36604, int32FromInt32(1331))
					}
					_ = v4 || bool(int32FromInt32(0) != 0)
					b3ExecuteMainStage(tls, stages+uintptr(iterationStageIndex1)*24, context, syncBits)
					iterationStageIndex1 = iterationStageIndex1 + int32(1)
					goto _22
				_22:
					;
					colorIndex3 = colorIndex3 + 1
				}
				graphSyncIndex = graphSyncIndex + int32(1)
				goto _21
			_21:
				;
				j2 = j2 + 1
			}
			*(*float32)(unsafe.Add(nil, profile+48)) += b3GetMillisecondsAndReset(tls, bp+8)
		}
		stageIndex = stageIndex + activeColorCount
		// Store impulses
		b3StoreImpulses_Overflow(tls, context)
		syncBits = convexSyncIndex<<int32FromInt32(16) | uint32FromInt32(stageIndex)
		if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(stageIndex)*24))).Type1 == int32(b3_stageStoreWideImpulses)); !v4 {
			b3InternalAssert(tls, __ccgo_ts+37929, __ccgo_ts+36604, int32FromInt32(1347))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		b3ExecuteMainStage(tls, stages+uintptr(stageIndex)*24, context, syncBits)
		stageIndex = stageIndex + int32(1)
		syncBits = meshSyncIndex<<int32FromInt32(16) | uint32FromInt32(stageIndex)
		if v4 = !!((*(*b3SolverStage)(unsafe.Add(nil, stages+uintptr(stageIndex)*24))).Type1 == int32(b3_stageStoreImpulses)); !v4 {
			b3InternalAssert(tls, __ccgo_ts+37982, __ccgo_ts+36604, int32FromInt32(1352))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		b3ExecuteMainStage(tls, stages+uintptr(stageIndex)*24, context, syncBits)
		stageIndex = stageIndex + int32(1)
		*(*float32)(unsafe.Add(nil, profile+52)) += b3GetMillisecondsAndReset(tls, bp+8)
		// Signal workers to finish
		atomicStoreNUint32(context+4508, uint32(0xffffffff), int32FromInt32(__ATOMIC_SEQ_CST))
		if v4 = !!(stageIndex == (*b3StepContext)(unsafe.Pointer(context)).StageCount); !v4 {
			b3InternalAssert(tls, __ccgo_ts+38031, __ccgo_ts+36604, int32FromInt32(1361))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		return
	}
	// Worker spins and waits for work
	lastSyncBits = uint32(0)
	// uint64_t maxSpinTime = 10;
	for int32(true1) != 0 {
		spinCount = 0
		for {
			v28 = atomicLoadNUint32(context+4508, int32FromInt32(__ATOMIC_SEQ_CST))
			goto _29
		_29:
			v27 = v28
			syncBits1 = v27
			if !(v27 == lastSyncBits) {
				break
			}
			if spinCount > int32(5) {
				b3Yield(tls)
				spinCount = 0
			} else {
				// Using the cycle counter helps to account for variation in mm_pause timing across different
				// CPUs. However, this is X64 only.
				// uint64_t prev = __rdtsc();
				// do
				//{
				//	b3Pause();
				//}
				// while ((__rdtsc() - prev) < maxSpinTime);
				// maxSpinTime += 10;
				b3Pause(tls)
				b3Pause(tls)
				spinCount = spinCount + int32(1)
			}
		}
		if syncBits1 == uint32(0xffffffff) {
			// sentinel hit
			break
		}
		stageIndex1 = int32FromUint32(syncBits1 & uint32(0xFFFF))
		if v4 = !!(stageIndex1 < (*b3StepContext)(unsafe.Pointer(context)).StageCount); !v4 {
			b3InternalAssert(tls, __ccgo_ts+38065, __ccgo_ts+36604, int32FromInt32(1406))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		syncIndex = int32FromUint32(syncBits1 >> int32FromInt32(16) & uint32(0xFFFF))
		if v4 = !!(syncIndex > int32FromInt32(0)); !v4 {
			b3InternalAssert(tls, __ccgo_ts+37423, __ccgo_ts+36604, int32FromInt32(1409))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		previousSyncIndex = syncIndex - int32(1)
		stage = stages + uintptr(stageIndex1)*24
		b3ExecuteStage(tls, stage, context, previousSyncIndex, syncIndex, workerIndex)
		lastSyncBits = syncBits1
	}
}

// C documentation
//
//	// Solve with graph coloring
func b3BeginSolve(tls *_Stack, world1 uintptr, stepContext uintptr) (r uint8) {
	bp := tls.Alloc(400)
	defer tls.Free(400)
	var activeColorCount, awakeBodyCount, c, colorContactCount, colorContactCount1, colorContactCount2, colorContactCountW, colorConvexContactCount, colorConvexContactCount1, colorJointCount, colorMeshContactCount, colorMeshGroupCount, colorMeshGroupCount1, colorMeshGroupCount2, colorWideConstraintCount, contactBase, contactIdCapacity, count, g, graphBlockCount, groupBase, i, i1, i2, i3, i4, i5, i6, i7, i8, j, j1, j2, j3, jointBase, jointCount, jointIdCapacity, k, k1, maxBlockCount, maxManifoldCount, meshContactCount, meshGroupBase, meshGroupCount, meshSlotCount, minBodiesPerBlock, minContactsPerBlock, minJointsPerBlock, newSize, occupancyCount, oldSize, orderBase, overflowCount, overflowManifoldCount, perColorContactCount, perColorJointCount, simdShift, slotCount, stageCount, start, wideBase, wideContactByteCount, wideContactCount, wideMeshConstraintByteCount, wideMeshManifoldByteCount, workerCount, v1, v15, v3, v9 int32
	var awakeSet, baseGraphBlock, bodyBlocks, bucketStarts, color, color1, color2, color3, colors, convexBlocks, graph, graphBlocks, jointBlocks, jointPrepareSpans, meshBlocks, meshLaneOrder, meshManifoldStarts, meshPrepareSpans, order, overflow, specs, specs1, stage, stages, taskContext, wideConstraints, wideMeshConstraints, widePrepareSpans, workerContext, v2, v5 uintptr
	var bodyDim, convexPrepareDim, jointPrepareDim, meshPrepareDim b3BlockDim
	var colorIndex uint8_t
	var colorJointCounts, colorMeshContactCounts, colorMeshGroupCounts, colorWideContactCounts [24]int32
	var graphJointDims, graphMeshContactDims, graphWideContactDims [24]b3BlockDim
	var v4, v7 bool
	var _ /* activeColorIndices at bp+8 */ [24]int32
	var _ /* graphBlockCounts at bp+296 */ [24]int32
	var _ /* graphColorBlocks at bp+104 */ [24]uintptr
	var _ /* setupTicks at bp+0 */ uint64_t
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = activeColorCount, awakeBodyCount, awakeSet, baseGraphBlock, bodyBlocks, bodyDim, bucketStarts, c, color, color1, color2, color3, colorContactCount, colorContactCount1, colorContactCount2, colorContactCountW, colorConvexContactCount, colorConvexContactCount1, colorIndex, colorJointCount, colorJointCounts, colorMeshContactCount, colorMeshContactCounts, colorMeshGroupCount, colorMeshGroupCount1, colorMeshGroupCount2, colorMeshGroupCounts, colorWideConstraintCount, colorWideContactCounts, colors, contactBase, contactIdCapacity, convexBlocks, convexPrepareDim, count, g, graph, graphBlockCount, graphBlocks, graphJointDims, graphMeshContactDims, graphWideContactDims, groupBase, i, i1, i2, i3, i4, i5, i6, i7, i8, j, j1, j2, j3, jointBase, jointBlocks, jointCount, jointIdCapacity, jointPrepareDim, jointPrepareSpans, k, k1, maxBlockCount, maxManifoldCount, meshBlocks, meshContactCount, meshGroupBase, meshGroupCount, meshLaneOrder, meshManifoldStarts, meshPrepareDim, meshPrepareSpans, meshSlotCount, minBodiesPerBlock, minContactsPerBlock, minJointsPerBlock, newSize, occupancyCount, oldSize, order, orderBase, overflow, overflowCount, overflowManifoldCount, perColorContactCount, perColorJointCount, simdShift, slotCount, specs, specs1, stage, stageCount, stages, start, taskContext, wideBase, wideConstraints, wideContactByteCount, wideContactCount, wideMeshConstraintByteCount, wideMeshConstraints, wideMeshManifoldByteCount, widePrepareSpans, workerContext, workerCount, v1, v15, v2, v3, v4, v5, v7, v9
	if (*b3World)(unsafe.Pointer(world1)).SimdWidth == int32(8) {
		v1 = int32(3)
	} else {
		v1 = int32(2)
	}
	simdShift = v1
	// Only count steps that advance the simulation
	*(*uint64_t)(unsafe.Add(nil, world1+5224)) += uint64(1)
	v2 = world1
	v1 = int32(b3_awakeSet)
	if v1 < int32(b3_firstSleepingSet) {
		if v4 = !!(int32FromInt32(0) <= v1); !v4 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		v5 = v2 + 4440 + uintptr(v1)*88
		goto _6
	}
	if v7 = !!(0 <= v1-int32(b3_firstSleepingSet) && v1-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v2)).SleepingSets.Count); !v7 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v7 || bool(int32FromInt32(0) != 0)
	v5 = (*b3World)(unsafe.Pointer(v2)).SleepingSets.Data + uintptr(v1-int32(b3_firstSleepingSet))*88
	goto _6
_6:
	awakeSet = v5
	awakeBodyCount = (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodySims.Count
	if awakeBodyCount == 0 {
		return boolUint8(false1 != 0)
	}
	(*b3StepContext)(unsafe.Pointer(stepContext)).AwakeBodyCount = awakeBodyCount
	// Solve constraints using graph coloring
	*(*uint64_t)(unsafe.Add(nil, bp)) = b3GetTicks(tls)
	// Prepare buffers for continuous collision (fast bodies)
	atomicStoreNInt32(stepContext+2968, 0, int32FromInt32(__ATOMIC_SEQ_CST))
	(*b3StepContext)(unsafe.Pointer(stepContext)).BulletBodies = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(awakeBodyCount)*uint64(4)), __ccgo_ts+38206)
	graph = world1 + 1168
	colors = graph
	(*b3StepContext)(unsafe.Pointer(stepContext)).Sims = (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodySims.Data
	v2 = world1
	v1 = int32(b3_staticSet)
	if v1 < int32(b3_firstSleepingSet) {
		if v4 = !!(int32FromInt32(0) <= v1); !v4 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		v5 = v2 + 4440 + uintptr(v1)*88
		goto _12
	}
	if v7 = !!(0 <= v1-int32(b3_firstSleepingSet) && v1-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v2)).SleepingSets.Count); !v7 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v7 || bool(int32FromInt32(0) != 0)
	v5 = (*b3World)(unsafe.Pointer(v2)).SleepingSets.Data + uintptr(v1-int32(b3_firstSleepingSet))*88
	goto _12
_12:
	(*b3StepContext)(unsafe.Pointer(stepContext)).StaticSims = (*b3SolverSet)(unsafe.Pointer(v5)).BodySims.Data
	(*b3StepContext)(unsafe.Pointer(stepContext)).States = (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodyStates.Data
	// count contacts, joints, and colors
	activeColorCount = 0
	i = 0
	for {
		if !(i < int32FromInt32(_B3_GRAPH_COLOR_COUNT)-int32FromInt32(1)) {
			break
		}
		perColorContactCount = (*(*b3GraphColor)(unsafe.Add(nil, colors+uintptr(i)*120))).ConvexContacts.Count + (*(*b3GraphColor)(unsafe.Add(nil, colors+uintptr(i)*120))).Contacts.Count
		perColorJointCount = (*(*b3GraphColor)(unsafe.Add(nil, colors+uintptr(i)*120))).JointSims.Count
		occupancyCount = perColorContactCount + perColorJointCount
		if occupancyCount > 0 {
			v1 = int32(1)
		} else {
			v1 = 0
		}
		activeColorCount = activeColorCount + v1
		goto _14
	_14:
		;
		i = i + 1
	}
	// prepare for move events
	if (*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Capacity < awakeBodyCount {
		oldSize = int32FromUint64(uint64FromInt32((*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Capacity) * uint64(48))
		newSize = int32FromUint64(uint64FromInt32(awakeBodyCount) * uint64(48))
		(*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Data = b3GrowAlloc(tls, (*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Data, oldSize, newSize)
		(*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Capacity = awakeBodyCount
	}
	(*b3World)(unsafe.Pointer(world1)).BodyMoveEvents.Count = awakeBodyCount
	workerCount = (*b3World)(unsafe.Pointer(world1)).WorkerCount
	// Target 4 blocks per worker to allow work stealing
	maxBlockCount = int32(4) * workerCount
	// Body blocks are for parallel iteration over bodies directly (integration, update transforms)
	minBodiesPerBlock = int32(32)
	bodyDim = b3ComputeBlockCount(tls, awakeBodyCount, minBodiesPerBlock, maxBlockCount)
	minContactsPerBlock = int32(4)
	minJointsPerBlock = int32(4)
	graphBlockCount = 0
	// c is the active color index
	wideContactCount = 0
	meshContactCount = 0
	meshGroupCount = 0
	jointCount = 0
	c = 0
	i1 = 0
	for {
		if !(i1 < int32FromInt32(_B3_GRAPH_COLOR_COUNT)-int32FromInt32(1)) {
			break
		}
		color = colors + uintptr(i1)*120
		colorConvexContactCount = (*b3GraphColor)(unsafe.Pointer(color)).ConvexContacts.Count
		colorMeshContactCount = (*b3GraphColor)(unsafe.Pointer(color)).Contacts.Count
		colorJointCount = (*b3GraphColor)(unsafe.Pointer(color)).JointSims.Count
		if colorConvexContactCount+colorMeshContactCount+colorJointCount == 0 {
			goto _16
		}
		(*(*[24]int32)(unsafe.Add(nil, bp+8)))[c] = i1
		if colorConvexContactCount > 0 {
			v1 = (colorConvexContactCount-int32(1))>>simdShift + int32(1)
		} else {
			v1 = 0
		}
		// Ceiling for wide constraint count
		colorWideConstraintCount = v1
		wideContactCount = wideContactCount + colorWideConstraintCount
		colorWideContactCounts[c] = colorWideConstraintCount
		colorMeshContactCounts[c] = colorMeshContactCount
		meshContactCount = meshContactCount + colorMeshContactCount
		if colorMeshContactCount > 0 {
			v1 = (colorMeshContactCount-int32(1))>>simdShift + int32(1)
		} else {
			v1 = 0
		}
		colorMeshGroupCount = v1
		colorMeshGroupCounts[c] = colorMeshGroupCount
		meshGroupCount = meshGroupCount + colorMeshGroupCount
		colorJointCounts[c] = colorJointCount
		jointCount = jointCount + colorJointCount
		// Solver block dimensions
		graphWideContactDims[c] = b3ComputeBlockCount(tls, colorWideConstraintCount, minContactsPerBlock, maxBlockCount)
		graphMeshContactDims[c] = b3ComputeBlockCount(tls, colorMeshGroupCount, minContactsPerBlock, maxBlockCount)
		graphJointDims[c] = b3ComputeBlockCount(tls, colorJointCount, minJointsPerBlock, maxBlockCount)
		graphBlockCount = graphBlockCount + (graphWideContactDims[c].Count + graphMeshContactDims[c].Count + graphJointDims[c].Count)
		c = c + int32(1)
		goto _16
	_16:
		;
		i1 = i1 + 1
	}
	activeColorCount = c
	// Prepare and store run as one flat parallel-for over the entire wide constraint range,
	// partitioned into uniformly sized blocks. Color info is consulted inside the task via
	// a small span array, so blocks do not need to honor color boundaries here.
	convexPrepareDim = b3ComputeBlockCount(tls, wideContactCount, minContactsPerBlock, maxBlockCount)
	meshPrepareDim = b3ComputeBlockCount(tls, meshGroupCount, minContactsPerBlock, maxBlockCount)
	jointPrepareDim = b3ComputeBlockCount(tls, jointCount, minJointsPerBlock, maxBlockCount)
	wideContactByteCount = b3GetWideContactConstraintByteCount(tls, (*b3World)(unsafe.Pointer(world1)).SimdWidth)
	wideConstraints = b3StackAlloc(tls, world1, wideContactCount*wideContactByteCount, __ccgo_ts+38220)
	meshLaneOrder = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(meshContactCount)*uint64(4)), __ccgo_ts+38234)
	meshManifoldStarts = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(meshGroupCount+int32FromInt32(1))*uint64(4)), __ccgo_ts+38250)
	// Sort mesh contacts by manifold count so that contacts with more manifolds are solved
	// together keeping the SIMD lanes fuller and less ragged.
	meshSlotCount = 0
	maxManifoldCount = 0
	i2 = 0
	for {
		if !(i2 < activeColorCount) {
			break
		}
		color1 = colors + uintptr((*(*[24]int32)(unsafe.Add(nil, bp+8)))[i2])*120
		specs = (*b3GraphColor)(unsafe.Pointer(color1)).Contacts.Data
		colorContactCount = colorMeshContactCounts[i2]
		j = 0
		for {
			if !(j < colorContactCount) {
				break
			}
			v1 = maxManifoldCount
			v3 = int32FromUint16((*(*b3ContactSpec)(unsafe.Add(nil, specs+uintptr(j)*12))).ManifoldCount)
			if v1 > v3 {
				v15 = v1
			} else {
				v15 = v3
			}
			v9 = v15
			goto _24
		_24:
			maxManifoldCount = v9
			goto _20
		_20:
			;
			j = j + 1
		}
		goto _19
	_19:
		;
		i2 = i2 + 1
	}
	bucketStarts = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(maxManifoldCount+int32FromInt32(1))*uint64(4)), __ccgo_ts+38271)
	orderBase = 0
	groupBase = 0
	i3 = 0
	for {
		if !(i3 < activeColorCount) {
			break
		}
		color2 = colors + uintptr((*(*[24]int32)(unsafe.Add(nil, bp+8)))[i3])*120
		colorContactCount1 = colorMeshContactCounts[i3]
		if colorContactCount1 == 0 {
			goto _26
		}
		specs1 = (*b3GraphColor)(unsafe.Pointer(color2)).Contacts.Data
		order = meshLaneOrder + uintptr(orderBase)*4
		k = 0
		for {
			if !(k <= maxManifoldCount) {
				break
			}
			*(*int32)(unsafe.Add(nil, bucketStarts+uintptr(k)*4)) = 0
			goto _27
		_27:
			;
			k = k + 1
		}
		j1 = 0
		for {
			if !(j1 < colorContactCount1) {
				break
			}
			*(*int32)(unsafe.Add(nil, bucketStarts+uintptr((*(*b3ContactSpec)(unsafe.Add(nil, specs1+uintptr(j1)*12))).ManifoldCount)*4)) += int32(1)
			goto _28
		_28:
			;
			j1 = j1 + 1
		}
		start = 0
		k1 = maxManifoldCount
		for {
			if !(k1 >= 0) {
				break
			}
			count = *(*int32)(unsafe.Add(nil, bucketStarts+uintptr(k1)*4))
			*(*int32)(unsafe.Add(nil, bucketStarts+uintptr(k1)*4)) = start
			start = start + count
			goto _29
		_29:
			;
			k1 = k1 - 1
		}
		j2 = 0
		for {
			if !(j2 < colorContactCount1) {
				break
			}
			v2 = bucketStarts + uintptr((*(*b3ContactSpec)(unsafe.Add(nil, specs1+uintptr(j2)*12))).ManifoldCount)*4
			v1 = *(*int32)(unsafe.Pointer(v2))
			*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
			*(*int32)(unsafe.Add(nil, order+uintptr(v1)*4)) = j2
			goto _30
		_30:
			;
			j2 = j2 + 1
		}
		colorMeshGroupCount1 = colorMeshGroupCounts[i3]
		g = 0
		for {
			if !(g < colorMeshGroupCount1) {
				break
			}
			slotCount = int32FromUint16((*(*b3ContactSpec)(unsafe.Add(nil, specs1+uintptr(*(*int32)(unsafe.Add(nil, order+uintptr(g<<simdShift)*4)))*12))).ManifoldCount)
			*(*int32)(unsafe.Add(nil, meshManifoldStarts+uintptr(groupBase+g)*4)) = meshSlotCount
			meshSlotCount = meshSlotCount + slotCount
			goto _33
		_33:
			;
			g = g + 1
		}
		orderBase = orderBase + colorContactCount1
		groupBase = groupBase + colorMeshGroupCount1
		goto _26
	_26:
		;
		i3 = i3 + 1
	}
	if v4 = !!(orderBase == meshContactCount); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38284, __ccgo_ts+36604, int32FromInt32(1633))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	if v4 = !!(groupBase == meshGroupCount); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38314, __ccgo_ts+36604, int32FromInt32(1634))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	*(*int32)(unsafe.Add(nil, meshManifoldStarts+uintptr(meshGroupCount)*4)) = meshSlotCount
	b3StackFree(tls, world1, bucketStarts)
	wideMeshConstraintByteCount = b3GetWideMeshConstraintByteCount(tls, (*b3World)(unsafe.Pointer(world1)).SimdWidth)
	wideMeshManifoldByteCount = b3GetWideMeshManifoldByteCount(tls, (*b3World)(unsafe.Pointer(world1)).SimdWidth)
	wideMeshConstraints = b3StackAlloc(tls, world1, meshGroupCount*wideMeshConstraintByteCount+meshSlotCount*wideMeshManifoldByteCount, __ccgo_ts+38342)
	overflow = colors + uintptr(int32FromInt32(_B3_GRAPH_COLOR_COUNT)-int32FromInt32(1))*120
	overflowCount = (*b3GraphColor)(unsafe.Pointer(overflow)).Contacts.Count
	overflowManifoldCount = 0
	i4 = 0
	for {
		if !(i4 < overflowCount) {
			break
		}
		(*(*b3ContactSpec)(unsafe.Add(nil, (*b3GraphColor)(unsafe.Pointer(overflow)).Contacts.Data+uintptr(i4)*12))).ManifoldStart = overflowManifoldCount
		overflowManifoldCount = overflowManifoldCount + int32FromUint16((*(*b3ContactSpec)(unsafe.Add(nil, (*b3GraphColor)(unsafe.Pointer(overflow)).Contacts.Data+uintptr(i4)*12))).ManifoldCount)
		goto _36
	_36:
		;
		i4 = i4 + 1
	}
	(*b3GraphColor)(unsafe.Pointer(overflow)).ContactConstraints = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(overflowCount)*uint64(168)), __ccgo_ts+38364)
	(*b3GraphColor)(unsafe.Pointer(overflow)).ManifoldConstraints = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(overflowManifoldCount)*uint64(324)), __ccgo_ts+38382)
	// Build the span table for the flat prepare/store parallel-for while I slice the
	// wide constraint buffer across colors. One entry per active color plus a sentinel
	// at wideContactCount.
	widePrepareSpans = stepContext + 2992
	meshPrepareSpans = stepContext + 3416
	jointPrepareSpans = stepContext + 4016
	// Distribute transient constraints to each graph color and prepare spans
	wideBase = 0
	contactBase = 0
	meshGroupBase = 0
	jointBase = 0
	i5 = 0
	for {
		if !(i5 < activeColorCount) {
			break
		}
		j3 = (*(*[24]int32)(unsafe.Add(nil, bp+8)))[i5]
		color3 = colors + uintptr(j3)*120
		colorConvexContactCount1 = (*b3GraphColor)(unsafe.Pointer(color3)).ConvexContacts.Count
		(*(*b3WidePrepareSpan)(unsafe.Add(nil, widePrepareSpans+uintptr(i5)*16))).Start = wideBase
		(*(*b3WidePrepareSpan)(unsafe.Add(nil, widePrepareSpans+uintptr(i5)*16))).Count = colorConvexContactCount1
		(*(*b3WidePrepareSpan)(unsafe.Add(nil, widePrepareSpans+uintptr(i5)*16))).Contacts = (*b3GraphColor)(unsafe.Pointer(color3)).ConvexContacts.Data
		if colorConvexContactCount1 == 0 {
			(*b3GraphColor)(unsafe.Pointer(color3)).WideConstraints = uintptrFromInt32(0)
			(*b3GraphColor)(unsafe.Pointer(color3)).WideConstraintCount = 0
		} else {
			(*b3GraphColor)(unsafe.Pointer(color3)).WideConstraints = wideConstraints + uintptr(wideBase*wideContactByteCount)
			colorContactCountW = (colorConvexContactCount1-int32(1))>>simdShift + int32(1)
			(*b3GraphColor)(unsafe.Pointer(color3)).WideConstraintCount = colorContactCountW
			wideBase = wideBase + colorContactCountW
		}
		colorContactCount2 = (*b3GraphColor)(unsafe.Pointer(color3)).Contacts.Count
		(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(i5)*24))).Start = meshGroupBase
		(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(i5)*24))).Count = colorContactCount2
		(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(i5)*24))).Contacts = (*b3GraphColor)(unsafe.Pointer(color3)).Contacts.Data
		(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(i5)*24))).Order = meshLaneOrder + uintptr(contactBase)*4
		if colorContactCount2 == 0 {
			(*b3GraphColor)(unsafe.Pointer(color3)).WideMeshConstraints = uintptrFromInt32(0)
			(*b3GraphColor)(unsafe.Pointer(color3)).WideMeshManifoldStarts = uintptrFromInt32(0)
			(*b3GraphColor)(unsafe.Pointer(color3)).WideMeshConstraintCount = 0
		} else {
			colorMeshGroupCount2 = colorMeshGroupCounts[i5]
			(*b3GraphColor)(unsafe.Pointer(color3)).WideMeshConstraints = wideMeshConstraints + uintptr(meshGroupBase*wideMeshConstraintByteCount) + uintptr(*(*int32)(unsafe.Add(nil, meshManifoldStarts+uintptr(meshGroupBase)*4))*wideMeshManifoldByteCount)
			(*b3GraphColor)(unsafe.Pointer(color3)).WideMeshManifoldStarts = meshManifoldStarts + uintptr(meshGroupBase)*4
			(*b3GraphColor)(unsafe.Pointer(color3)).WideMeshConstraintCount = colorMeshGroupCount2
			meshGroupBase = meshGroupBase + colorMeshGroupCount2
			contactBase = contactBase + colorContactCount2
		}
		(*(*b3JointPrepareSpan)(unsafe.Add(nil, jointPrepareSpans+uintptr(i5)*16))).Start = jointBase
		(*(*b3JointPrepareSpan)(unsafe.Add(nil, jointPrepareSpans+uintptr(i5)*16))).Count = (*b3GraphColor)(unsafe.Pointer(color3)).JointSims.Count
		(*(*b3JointPrepareSpan)(unsafe.Add(nil, jointPrepareSpans+uintptr(i5)*16))).Joints = (*b3GraphColor)(unsafe.Pointer(color3)).JointSims.Data
		jointBase = jointBase + (*b3GraphColor)(unsafe.Pointer(color3)).JointSims.Count
		goto _37
	_37:
		;
		i5 = i5 + 1
	}
	// Sentinels
	(*(*b3WidePrepareSpan)(unsafe.Add(nil, widePrepareSpans+uintptr(activeColorCount)*16))).Start = wideContactCount
	(*(*b3WidePrepareSpan)(unsafe.Add(nil, widePrepareSpans+uintptr(activeColorCount)*16))).Count = 0
	(*(*b3WidePrepareSpan)(unsafe.Add(nil, widePrepareSpans+uintptr(activeColorCount)*16))).Contacts = uintptrFromInt32(0)
	if v4 = !!(wideBase == wideContactCount); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38401, __ccgo_ts+36604, int32FromInt32(1730))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(activeColorCount)*24))).Start = meshGroupCount
	(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(activeColorCount)*24))).Count = 0
	(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(activeColorCount)*24))).Contacts = uintptrFromInt32(0)
	(*(*b3MeshPrepareSpan)(unsafe.Add(nil, meshPrepareSpans+uintptr(activeColorCount)*24))).Order = uintptrFromInt32(0)
	if v4 = !!(contactBase == meshContactCount); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38430, __ccgo_ts+36604, int32FromInt32(1736))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	if v4 = !!(meshGroupBase == meshGroupCount); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38462, __ccgo_ts+36604, int32FromInt32(1737))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	(*(*b3JointPrepareSpan)(unsafe.Add(nil, jointPrepareSpans+uintptr(activeColorCount)*16))).Start = jointCount
	(*(*b3JointPrepareSpan)(unsafe.Add(nil, jointPrepareSpans+uintptr(activeColorCount)*16))).Count = 0
	(*(*b3JointPrepareSpan)(unsafe.Add(nil, jointPrepareSpans+uintptr(activeColorCount)*16))).Joints = uintptrFromInt32(0)
	if v4 = !!(jointBase == jointCount); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38494, __ccgo_ts+36604, int32FromInt32(1742))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	stageCount = 0
	// b3_stagePrepareJoints
	stageCount = stageCount + int32(1)
	// b3_stagePrepareWideContacts
	stageCount = stageCount + int32(1)
	// b3_stagePrepareContacts
	stageCount = stageCount + int32(1)
	// b3_stageIntegrateVelocities
	stageCount = stageCount + int32(1)
	// b3_stageWarmStart
	stageCount = stageCount + activeColorCount
	// b3_stageSolve
	stageCount = stageCount + int32(_ITERATIONS)*activeColorCount
	// b3_stageIntegratePositions
	stageCount = stageCount + int32(1)
	// b3_stageRelax
	stageCount = stageCount + int32(_RELAX_ITERATIONS)*activeColorCount
	// b3_stageRestitution
	stageCount = stageCount + activeColorCount
	// b3_stageStoreWideImpulses
	stageCount = stageCount + int32(1)
	// b3_stageStoreImpulses
	stageCount = stageCount + int32(1)
	stages = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(stageCount)*uint64(24)), __ccgo_ts+38518)
	bodyBlocks = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(bodyDim.Count)*uint64(12)), __ccgo_ts+38525)
	convexBlocks = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(convexPrepareDim.Count)*uint64(12)), __ccgo_ts+38537)
	meshBlocks = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(meshPrepareDim.Count)*uint64(12)), __ccgo_ts+38551)
	jointBlocks = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(jointPrepareDim.Count)*uint64(12)), __ccgo_ts+38563)
	graphBlocks = b3StackAlloc(tls, world1, int32FromUint64(uint64FromInt32(graphBlockCount)*uint64(12)), __ccgo_ts+38576)
	// Prepare body blocks
	b3InitBlocks(tls, bodyBlocks, bodyDim, awakeBodyCount, uint8(b3_bodyBlock), uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	// Prepare blocks as a single flat parallel-for over the whole constraint range.
	// The task walks spans to decode flat slot indices back to per-color arrays.
	b3InitBlocks(tls, convexBlocks, convexPrepareDim, wideContactCount, uint8(b3_wideContactBlock), uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	b3InitBlocks(tls, meshBlocks, meshPrepareDim, meshGroupCount, uint8(b3_contactBlock), uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	b3InitBlocks(tls, jointBlocks, jointPrepareDim, jointCount, uint8(b3_jointBlock), uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	// Prepare graph work blocks. Each color gets joint blocks followed by contact blocks.
	*(*[24]uintptr)(unsafe.Add(nil, bp+104)) = [24]uintptr{}
	baseGraphBlock = graphBlocks
	*(*[24]int32)(unsafe.Add(nil, bp+296)) = [24]int32{}
	i6 = 0
	for {
		if !(i6 < activeColorCount) {
			break
		}
		(*(*[24]uintptr)(unsafe.Add(nil, bp+104)))[i6] = baseGraphBlock
		colorIndex = uint8FromInt32((*(*[24]int32)(unsafe.Add(nil, bp+8)))[i6])
		b3InitBlocks(tls, baseGraphBlock, graphJointDims[i6], colorJointCounts[i6], uint8(b3_graphJointBlock), colorIndex)
		baseGraphBlock = baseGraphBlock + uintptr(graphJointDims[i6].Count)*12
		b3InitBlocks(tls, baseGraphBlock, graphWideContactDims[i6], colorWideContactCounts[i6], uint8(b3_graphWideContactBlock), colorIndex)
		baseGraphBlock = baseGraphBlock + uintptr(graphWideContactDims[i6].Count)*12
		b3InitBlocks(tls, baseGraphBlock, graphMeshContactDims[i6], colorMeshGroupCounts[i6], uint8(b3_graphContactBlock), colorIndex)
		baseGraphBlock = baseGraphBlock + uintptr(graphMeshContactDims[i6].Count)*12
		(*(*[24]int32)(unsafe.Add(nil, bp+296)))[i6] = graphJointDims[i6].Count + graphWideContactDims[i6].Count + graphMeshContactDims[i6].Count
		goto _42
	_42:
		;
		i6 = i6 + 1
	}
	if v4 = !!((int64(baseGraphBlock)-int64(graphBlocks))/12 == int64(graphBlockCount)); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38589, __ccgo_ts+36604, int32FromInt32(1809))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	stage = stages
	stage = b3InitStage(tls, stage, int32(b3_stagePrepareJoints), jointBlocks, jointPrepareDim.Count, uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	stage = b3InitStage(tls, stage, int32(b3_stagePrepareWideContacts), convexBlocks, convexPrepareDim.Count, uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	stage = b3InitStage(tls, stage, int32(b3_stagePrepareContacts), meshBlocks, meshPrepareDim.Count, uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	stage = b3InitStage(tls, stage, int32(b3_stageIntegrateVelocities), bodyBlocks, bodyDim.Count, uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	stage = b3InitColorStages(tls, stage, int32(b3_stageWarmStart), int32(1), activeColorCount, bp+104, bp+296, bp+8)
	stage = b3InitColorStages(tls, stage, int32(b3_stageSolve), int32(_ITERATIONS), activeColorCount, bp+104, bp+296, bp+8)
	stage = b3InitStage(tls, stage, int32(b3_stageIntegratePositions), bodyBlocks, bodyDim.Count, uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	stage = b3InitColorStages(tls, stage, int32(b3_stageRelax), int32(_RELAX_ITERATIONS), activeColorCount, bp+104, bp+296, bp+8)
	stage = b3InitColorStages(tls, stage, int32(b3_stageRestitution), int32(1), activeColorCount, bp+104, bp+296, bp+8)
	stage = b3InitStage(tls, stage, int32(b3_stageStoreWideImpulses), convexBlocks, convexPrepareDim.Count, uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	stage = b3InitStage(tls, stage, int32(b3_stageStoreImpulses), meshBlocks, meshPrepareDim.Count, uint8FromInt32(int32FromInt32(_UINT8_MAX7)))
	if v4 = !!(int32((int64(stage)-int64(stages))/24) == stageCount); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38652, __ccgo_ts+36604, int32FromInt32(1828))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	if v4 = !!(workerCount <= int32FromInt32(_B3_MAX_WORKERS)); !v4 {
		b3InternalAssert(tls, __ccgo_ts+38690, __ccgo_ts+36604, int32FromInt32(1830))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	(*b3StepContext)(unsafe.Pointer(stepContext)).Graph = graph
	(*b3StepContext)(unsafe.Pointer(stepContext)).ActiveColorCount = activeColorCount
	(*b3StepContext)(unsafe.Pointer(stepContext)).WorkerCount = workerCount
	(*b3StepContext)(unsafe.Pointer(stepContext)).StageCount = stageCount
	(*b3StepContext)(unsafe.Pointer(stepContext)).Stages = stages
	(*b3StepContext)(unsafe.Pointer(stepContext)).BodyBlocks = bodyBlocks
	(*b3StepContext)(unsafe.Pointer(stepContext)).ConvexBlocks = convexBlocks
	(*b3StepContext)(unsafe.Pointer(stepContext)).MeshBlocks = meshBlocks
	(*b3StepContext)(unsafe.Pointer(stepContext)).JointBlocks = jointBlocks
	(*b3StepContext)(unsafe.Pointer(stepContext)).GraphBlocks = graphBlocks
	(*b3StepContext)(unsafe.Pointer(stepContext)).WideConstraints = wideConstraints
	(*b3StepContext)(unsafe.Pointer(stepContext)).WideContactCount = wideContactCount
	(*b3StepContext)(unsafe.Pointer(stepContext)).WideMeshConstraints = wideMeshConstraints
	(*b3StepContext)(unsafe.Pointer(stepContext)).WideMeshManifoldStarts = meshManifoldStarts
	(*b3StepContext)(unsafe.Pointer(stepContext)).MeshLaneOrder = meshLaneOrder
	(*b3StepContext)(unsafe.Pointer(stepContext)).OrchestratorIndex = -int32(1)
	atomicStoreNUint32(stepContext+4508, uint32(0), int32FromInt32(__ATOMIC_SEQ_CST))
	atomicStoreNInt32(stepContext+4576, 0, int32FromInt32(__ATOMIC_SEQ_CST))
	(*b3World)(unsafe.Pointer(world1)).Profile.SolverSetup = b3GetMillisecondsAndReset(tls, bp)
	(*b3StepContext)(unsafe.Pointer(stepContext)).ConstraintTicks = b3GetTicks(tls)
	v1 = (*b3IdPool)(unsafe.Pointer(world1 + 4720)).NextIndex
	goto _47
_47:
	jointIdCapacity = v1
	v3 = (*b3IdPool)(unsafe.Pointer(world1 + 4760)).NextIndex
	goto _49
_49:
	contactIdCapacity = v3
	i7 = 0
	for {
		if !(i7 < workerCount) {
			break
		}
		if v4 = !!(0 <= i7 && i7 < (*b3World)(unsafe.Pointer(world1)).TaskContexts.Count); !v4 {
			b3InternalAssert(tls, __ccgo_ts+38720, __ccgo_ts+36604, int32FromInt32(1860))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		taskContext = (*b3World)(unsafe.Pointer(world1)).TaskContexts.Data + uintptr(i7)*3848
		b3SetBitCountAndClear(tls, taskContext+72, uint32FromInt32(jointIdCapacity))
		b3SetBitCountAndClear(tls, taskContext+88, uint32FromInt32(contactIdCapacity))
		(*b3TaskContext)(unsafe.Pointer(taskContext)).HasHitEvents = boolUint8(false1 != 0)
		goto _50
	_50:
		;
		i7 = i7 + 1
	}
	// Split an awake island. This modifies:
	// - stack allocator
	// - world island array and solver set
	// - island indices on bodies, contacts, and joints
	// I'm squeezing this task in here because it may be expensive and this is a safe place to put it.
	// Note: cannot split islands in parallel with FinalizeBodies
	if (*b3World)(unsafe.Pointer(world1)).SplitIslandId != -int32(1) {
		b3AddTask(tls, stepContext, int32(b3_taskIslandSplit), __ccgo_fp(b3SplitIslandTask), world1)
	}
	i8 = 0
	for {
		if !(i8 < workerCount) {
			break
		}
		workerContext = stepContext + 2208 + uintptr(i8)*16
		(*b3WorkerContext)(unsafe.Pointer(workerContext)).Context = stepContext
		(*b3WorkerContext)(unsafe.Pointer(workerContext)).WorkerIndex = i8
		b3AddTask(tls, stepContext, int32(b3_taskSolver), __ccgo_fp(b3SolverTask), workerContext)
		goto _52
	_52:
		;
		i8 = i8 + 1
	}
	return boolUint8(true1 != 0)
}

func b3DestroySolverSet(tls *_Stack, world1 uintptr, setIndex1 int32) {
	var set, v1, v4 uintptr
	var v2 int32
	var v3, v6 bool
	_, _, _, _, _, _ = set, v1, v2, v3, v4, v6
	v1 = world1
	v2 = setIndex1
	if v2 < int32(b3_firstSleepingSet) {
		if v3 = !!(int32FromInt32(0) <= v2); !v3 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v3 || bool(int32FromInt32(0) != 0)
		v4 = v1 + 4440 + uintptr(v2)*88
		goto _5
	}
	if v6 = !!(0 <= v2-int32(b3_firstSleepingSet) && v2-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v1)).SleepingSets.Count); !v6 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v6 || bool(int32FromInt32(0) != 0)
	v4 = (*b3World)(unsafe.Pointer(v1)).SleepingSets.Data + uintptr(v2-int32(b3_firstSleepingSet))*88
	goto _5
_5:
	set = v4
	b3Free(tls, (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Data, uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).BodySims.Capacity)*uint64(252))
	(*b3SolverSet)(unsafe.Pointer(set)).BodySims.Data = uintptrFromInt32(0)
	(*b3SolverSet)(unsafe.Pointer(set)).BodySims.Count = 0
	(*b3SolverSet)(unsafe.Pointer(set)).BodySims.Capacity = 0
	b3Free(tls, (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Data, uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Capacity)*uint64(64))
	(*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Data = uintptrFromInt32(0)
	(*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Count = 0
	(*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Capacity = 0
	b3Free(tls, (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Data, uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Capacity)*uint64(4))
	(*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Data = uintptrFromInt32(0)
	(*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Count = 0
	(*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Capacity = 0
	b3Free(tls, (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Data, uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).JointSims.Capacity)*uint64(460))
	(*b3SolverSet)(unsafe.Pointer(set)).JointSims.Data = uintptrFromInt32(0)
	(*b3SolverSet)(unsafe.Pointer(set)).JointSims.Count = 0
	(*b3SolverSet)(unsafe.Pointer(set)).JointSims.Capacity = 0
	b3Free(tls, (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Data, uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Capacity)*uint64(4))
	(*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Data = uintptrFromInt32(0)
	(*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Count = 0
	(*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Capacity = 0
	b3FreeId(tls, world1+4416, setIndex1)
	*(*b3SolverSet)(unsafe.Add(nil, set)) = b3SolverSet{}
	(*b3SolverSet)(unsafe.Pointer(set)).SetIndex = -int32(1)
}

// C documentation
//
//	// Wake a solver set. Does not merge islands.
//	// Contacts can be in several places:
//	// 1. non-touching contacts in the disabled set
//	// 2. non-touching contacts already in the awake set
//	// 3. touching contacts in the sleeping set
//	// This handles contact types 1 and 3. Type 2 doesn't need any action.
func b3WakeSolverSet(tls *_Stack, world1 uintptr, setIndex1 int32) {
	var awakeSet, bodies, body, contact, contact1, disabledSet, island, islandDst, islandSrc, joint, jointSim, movedContact, set, simDst, simSrc, state, v11, v14, v17, v2, v5, v8 uintptr
	var bodyCount, contactCount, contactId, contactIndex, contactKey, edgeIndex, encodedBodySimIndex, i, i1, i2, i3, islandCount, jointCount, localIndex, movedContactIndex, movedLocalIndex, newCapacity, newCapacity1, newSize, newSize1, oldCapacity, oldSize, oldSize1, v15, v3, v9 int32
	var v1, v10, v13, v16, v19, v4, v7 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = awakeSet, bodies, body, bodyCount, contact, contact1, contactCount, contactId, contactIndex, contactKey, disabledSet, edgeIndex, encodedBodySimIndex, i, i1, i2, i3, island, islandCount, islandDst, islandSrc, joint, jointCount, jointSim, localIndex, movedContact, movedContactIndex, movedLocalIndex, newCapacity, newCapacity1, newSize, newSize1, oldCapacity, oldSize, oldSize1, set, simDst, simSrc, state, v1, v10, v11, v13, v14, v15, v16, v17, v19, v2, v3, v4, v5, v7, v8, v9
	if v1 = !!(setIndex1 >= int32(b3_firstSleepingSet)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+39283, __ccgo_ts+39315, int32FromInt32(38))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	v2 = world1
	v3 = setIndex1
	if v3 < int32(b3_firstSleepingSet) {
		if v1 = !!(int32FromInt32(0) <= v3); !v1 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		v5 = v2 + 4440 + uintptr(v3)*88
		goto _6
	}
	if v4 = !!(0 <= v3-int32(b3_firstSleepingSet) && v3-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v2)).SleepingSets.Count); !v4 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	v5 = (*b3World)(unsafe.Pointer(v2)).SleepingSets.Data + uintptr(v3-int32(b3_firstSleepingSet))*88
	goto _6
_6:
	set = v5
	v8 = world1
	v9 = int32(b3_awakeSet)
	if v9 < int32(b3_firstSleepingSet) {
		if v7 = !!(int32FromInt32(0) <= v9); !v7 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v7 || bool(int32FromInt32(0) != 0)
		v11 = v8 + 4440 + uintptr(v9)*88
		goto _12
	}
	if v10 = !!(0 <= v9-int32(b3_firstSleepingSet) && v9-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v8)).SleepingSets.Count); !v10 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v10 || bool(int32FromInt32(0) != 0)
	v11 = (*b3World)(unsafe.Pointer(v8)).SleepingSets.Data + uintptr(v9-int32(b3_firstSleepingSet))*88
	goto _12
_12:
	awakeSet = v11
	v14 = world1
	v15 = int32(b3_disabledSet)
	if v15 < int32(b3_firstSleepingSet) {
		if v13 = !!(int32FromInt32(0) <= v15); !v13 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v13 || bool(int32FromInt32(0) != 0)
		v17 = v14 + 4440 + uintptr(v15)*88
		goto _18
	}
	if v16 = !!(0 <= v15-int32(b3_firstSleepingSet) && v15-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v14)).SleepingSets.Count); !v16 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v16 || bool(int32FromInt32(0) != 0)
	v17 = (*b3World)(unsafe.Pointer(v14)).SleepingSets.Data + uintptr(v15-int32(b3_firstSleepingSet))*88
	goto _18
_18:
	disabledSet = v17
	bodies = (*b3World)(unsafe.Pointer(world1)).Bodies.Data
	bodyCount = (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Count
	i = 0
	for {
		if !(i < bodyCount) {
			break
		}
		simSrc = (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Data + uintptr(i)*252
		body = bodies + uintptr((*b3BodySim)(unsafe.Pointer(simSrc)).BodyId)*96
		if v19 = !!((*b3Body)(unsafe.Pointer(body)).SetIndex == setIndex1); !v19 {
			b3InternalAssert(tls, __ccgo_ts+39343, __ccgo_ts+39315, int32FromInt32(51))
		}
		_ = v19 || bool(int32FromInt32(0) != 0)
		(*b3Body)(unsafe.Pointer(body)).SetIndex = int32(b3_awakeSet)
		(*b3Body)(unsafe.Pointer(body)).LocalIndex = (*b3SolverSet)(unsafe.Pointer(awakeSet)).BodySims.Count
		// Reset sleep timer
		(*b3Body)(unsafe.Pointer(body)).SleepTime = float32FromFloat32(0)
		v2 = awakeSet
		v5 = awakeSet + 8
		v8 = awakeSet + 12
		v3 = int32(252)
		if *(*int32)(unsafe.Add(nil, v5)) >= *(*int32)(unsafe.Add(nil, v8)) {
			oldCapacity = *(*int32)(unsafe.Add(nil, v8))
			oldSize = oldCapacity * v3
			if oldCapacity == 0 {
				v9 = int32(16)
			} else {
				v9 = int32(2) * oldCapacity
			}
			newCapacity = v9
			newSize = newCapacity * v3
			*(*uintptr)(unsafe.Add(nil, v2)) = b3GrowAlloc(tls, *(*uintptr)(unsafe.Add(nil, v2)), oldSize, newSize)
			*(*int32)(unsafe.Add(nil, v8)) = newCapacity
		}
		v14 = v5
		v15 = *(*int32)(unsafe.Pointer(v14))
		*(*int32)(unsafe.Pointer(v14)) = *(*int32)(unsafe.Pointer(v14)) + 1
		v11 = *(*uintptr)(unsafe.Add(nil, v2)) + uintptr(v15*v3)
		goto _28
	_28:
		simDst = v11
		memcpy(tls, simDst, simSrc, uint64(252))
		v2 = awakeSet + 16
		v5 = awakeSet + 16 + 8
		v8 = awakeSet + 16 + 12
		v3 = int32(64)
		if *(*int32)(unsafe.Add(nil, v5)) >= *(*int32)(unsafe.Add(nil, v8)) {
			oldCapacity = *(*int32)(unsafe.Add(nil, v8))
			oldSize = oldCapacity * v3
			if oldCapacity == 0 {
				v9 = int32(16)
			} else {
				v9 = int32(2) * oldCapacity
			}
			newCapacity = v9
			newSize = newCapacity * v3
			*(*uintptr)(unsafe.Add(nil, v2)) = b3GrowAlloc(tls, *(*uintptr)(unsafe.Add(nil, v2)), oldSize, newSize)
			*(*int32)(unsafe.Add(nil, v8)) = newCapacity
		}
		v14 = v5
		v15 = *(*int32)(unsafe.Pointer(v14))
		*(*int32)(unsafe.Pointer(v14)) = *(*int32)(unsafe.Pointer(v14)) + 1
		v11 = *(*uintptr)(unsafe.Add(nil, v2)) + uintptr(v15*v3)
		goto _37
	_37:
		state = v11
		*(*b3BodyState)(unsafe.Add(nil, state)) = b3_identityBodyState
		(*b3BodyState)(unsafe.Pointer(state)).Flags = (*b3Body)(unsafe.Pointer(body)).Flags
		// Move non-touching contacts from disabled set to awake set.
		encodedBodySimIndex = (*b3Body)(unsafe.Pointer(body)).LocalIndex
		contactKey = (*b3Body)(unsafe.Pointer(body)).HeadContactKey
		for contactKey != -int32(1) {
			edgeIndex = contactKey & int32(1)
			contactId = contactKey >> int32(1)
			if v1 = !!(0 <= contactId && contactId < (*b3World)(unsafe.Pointer(world1)).Contacts.Count); !v1 {
				b3InternalAssert(tls, __ccgo_ts+959, __ccgo_ts+39315, int32FromInt32(73))
			}
			_ = v1 || bool(int32FromInt32(0) != 0)
			contact = (*b3World)(unsafe.Pointer(world1)).Contacts.Data + uintptr(contactId)*216
			contactKey = (*(*b3ContactEdge)(unsafe.Add(nil, contact+12+uintptr(edgeIndex)*12))).NextKey
			if (*b3Contact)(unsafe.Pointer(contact)).SetIndex != int32(b3_disabledSet) {
				if v1 = !!((*b3Contact)(unsafe.Pointer(contact)).SetIndex == int32(b3_awakeSet) || (*b3Contact)(unsafe.Pointer(contact)).SetIndex == setIndex1); !v1 {
					b3InternalAssert(tls, __ccgo_ts+39370, __ccgo_ts+39315, int32FromInt32(78))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				// If this contact is awake but not touching I need to fixup the body sim index here.
				if (*b3Contact)(unsafe.Pointer(contact)).SetIndex == int32(b3_awakeSet) {
					if v1 = !!((*b3Contact)(unsafe.Pointer(contact)).ColorIndex == -int32FromInt32(1)); !v1 {
						b3InternalAssert(tls, __ccgo_ts+29068, __ccgo_ts+39315, int32FromInt32(83))
					}
					_ = v1 || bool(int32FromInt32(0) != 0)
					if edgeIndex == 0 {
						(*b3Contact)(unsafe.Pointer(contact)).EncodedBodySimA = encodedBodySimIndex
					} else {
						(*b3Contact)(unsafe.Pointer(contact)).EncodedBodySimB = encodedBodySimIndex
					}
				}
				continue
			}
			localIndex = (*b3Contact)(unsafe.Pointer(contact)).LocalIndex
			if v1 = !!(0 <= localIndex && localIndex < (*b3SolverSet)(unsafe.Pointer(disabledSet)).ContactIndices.Count); !v1 {
				b3InternalAssert(tls, __ccgo_ts+39436, __ccgo_ts+39315, int32FromInt32(99))
			}
			_ = v1 || bool(int32FromInt32(0) != 0)
			if v1 = !!(*(*int32)(unsafe.Add(nil, (*b3SolverSet)(unsafe.Pointer(disabledSet)).ContactIndices.Data+uintptr(localIndex)*4)) == contactId); !v1 {
				b3InternalAssert(tls, __ccgo_ts+39502, __ccgo_ts+39315, int32FromInt32(100))
			}
			_ = v1 || bool(int32FromInt32(0) != 0)
			if v1 = !!((*b3Contact)(unsafe.Pointer(contact)).Flags&uint32(b3_contactTouchingFlag) == uint32(0) && (*b3Contact)(unsafe.Pointer(contact)).ManifoldCount == 0); !v1 {
				b3InternalAssert(tls, __ccgo_ts+39560, __ccgo_ts+39315, int32FromInt32(102))
			}
			_ = v1 || bool(int32FromInt32(0) != 0)
			(*b3Contact)(unsafe.Pointer(contact)).SetIndex = int32(b3_awakeSet)
			(*b3Contact)(unsafe.Pointer(contact)).LocalIndex = (*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Count
			if (*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Count >= (*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Capacity {
				oldSize1 = int32FromUint64(uint64FromInt32((*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Capacity) * uint64(4))
				if (*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Capacity == 0 {
					v3 = int32(8)
				} else {
					v3 = int32(2) * (*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Capacity
				}
				newCapacity1 = v3
				newSize1 = int32FromUint64(uint64FromInt32(newCapacity1) * uint64(4))
				(*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Data = b3GrowAlloc(tls, (*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Data, oldSize1, newSize1)
				(*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Capacity = newCapacity1
			}
			v2 = awakeSet + 48 + 8
			v3 = *(*int32)(unsafe.Pointer(v2))
			*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
			*(*int32)(unsafe.Add(nil, (*b3SolverSet)(unsafe.Pointer(awakeSet)).ContactIndices.Data+uintptr(v3)*4)) = contactId
			if edgeIndex == 0 {
				(*b3Contact)(unsafe.Pointer(contact)).EncodedBodySimA = encodedBodySimIndex
			} else {
				(*b3Contact)(unsafe.Pointer(contact)).EncodedBodySimB = encodedBodySimIndex
			}
			v2 = (*b3SolverSet)(unsafe.Pointer(disabledSet)).ContactIndices.Data
			v5 = disabledSet + 48 + 8
			v3 = localIndex
			v9 = int32(4)
			if v1 = !!(0 <= v3 && v3 < *(*int32)(unsafe.Add(nil, v5)) && bool(__ccgo_ts+2068 != 0)); !v1 {
				b3InternalAssert(tls, __ccgo_ts+2094, __ccgo_ts+2154, int32FromInt32(166))
			}
			_ = v1 || bool(int32FromInt32(0) != 0)
			*(*int32)(unsafe.Add(nil, v5)) = *(*int32)(unsafe.Add(nil, v5)) - 1
			if v3 != *(*int32)(unsafe.Add(nil, v5)) {
				memcpy(tls, v2+uintptr(v3*v9), v2+uintptr(*(*int32)(unsafe.Add(nil, v5))*v9), uint64FromInt32(v9))
				v15 = *(*int32)(unsafe.Add(nil, v5))
				goto _55
			}
			v15 = -int32(1)
			goto _55
		_55:
			movedLocalIndex = v15
			if movedLocalIndex != -int32(1) {
				// fix moved element
				movedContactIndex = *(*int32)(unsafe.Add(nil, (*b3SolverSet)(unsafe.Pointer(disabledSet)).ContactIndices.Data+uintptr(localIndex)*4))
				if v4 = !!(0 <= movedContactIndex && movedContactIndex < (*b3World)(unsafe.Pointer(world1)).Contacts.Count); !v4 {
					b3InternalAssert(tls, __ccgo_ts+8505, __ccgo_ts+39315, int32FromInt32(122))
				}
				_ = v4 || bool(int32FromInt32(0) != 0)
				movedContact = (*b3World)(unsafe.Pointer(world1)).Contacts.Data + uintptr(movedContactIndex)*216
				if v7 = !!((*b3Contact)(unsafe.Pointer(movedContact)).LocalIndex == movedLocalIndex); !v7 {
					b3InternalAssert(tls, __ccgo_ts+39640, __ccgo_ts+39315, int32FromInt32(123))
				}
				_ = v7 || bool(int32FromInt32(0) != 0)
				(*b3Contact)(unsafe.Pointer(movedContact)).LocalIndex = localIndex
			}
		}
		goto _20
	_20:
		;
		i = i + 1
	}
	// Transfer touching contacts from sleeping set to constraint graph.
	contactCount = (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Count
	i1 = 0
	for {
		if !(i1 < contactCount) {
			break
		}
		contactIndex = *(*int32)(unsafe.Add(nil, (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Data+uintptr(i1)*4))
		if v1 = !!(0 <= contactIndex && contactIndex < (*b3World)(unsafe.Pointer(world1)).Contacts.Count); !v1 {
			b3InternalAssert(tls, __ccgo_ts+39684, __ccgo_ts+39315, int32FromInt32(135))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		contact1 = (*b3World)(unsafe.Pointer(world1)).Contacts.Data + uintptr(contactIndex)*216
		if v4 = !!((*b3Contact)(unsafe.Pointer(contact1)).Flags&uint32(b3_contactTouchingFlag) != 0); !v4 {
			b3InternalAssert(tls, __ccgo_ts+6399, __ccgo_ts+39315, int32FromInt32(136))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		if v1 = !!((*b3Contact)(unsafe.Pointer(contact1)).Flags&uint32(b3_simTouchingFlag) != 0); !v1 {
			b3InternalAssert(tls, __ccgo_ts+39754, __ccgo_ts+39315, int32FromInt32(137))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		if v1 = !!((*b3Contact)(unsafe.Pointer(contact1)).SetIndex == setIndex1); !v1 {
			b3InternalAssert(tls, __ccgo_ts+39790, __ccgo_ts+39315, int32FromInt32(138))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		b3AddContactToGraph(tls, world1, contact1)
		(*b3Contact)(unsafe.Pointer(contact1)).SetIndex = int32(b3_awakeSet)
		goto _58
	_58:
		;
		i1 = i1 + 1
	}
	// transfer joints from sleeping set to awake set
	jointCount = (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Count
	i2 = 0
	for {
		if !(i2 < jointCount) {
			break
		}
		jointSim = (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Data + uintptr(i2)*460
		if v1 = !!(0 <= (*b3JointSim)(unsafe.Pointer(jointSim)).JointId && (*b3JointSim)(unsafe.Pointer(jointSim)).JointId < (*b3World)(unsafe.Pointer(world1)).Joints.Count); !v1 {
			b3InternalAssert(tls, __ccgo_ts+39820, __ccgo_ts+39315, int32FromInt32(150))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		joint = (*b3World)(unsafe.Pointer(world1)).Joints.Data + uintptr((*b3JointSim)(unsafe.Pointer(jointSim)).JointId)*72
		if v4 = !!((*b3Joint)(unsafe.Pointer(joint)).SetIndex == setIndex1); !v4 {
			b3InternalAssert(tls, __ccgo_ts+19036, __ccgo_ts+39315, int32FromInt32(151))
		}
		_ = v4 || bool(int32FromInt32(0) != 0)
		b3AddJointToGraph(tls, world1, jointSim, joint)
		(*b3Joint)(unsafe.Pointer(joint)).SetIndex = int32(b3_awakeSet)
		goto _63
	_63:
		;
		i2 = i2 + 1
	}
	// transfer island from sleeping set to awake set
	// Usually a sleeping set has only one island, but it is possible
	// that joints are created between sleeping islands and they
	// are moved to the same sleeping set.
	islandCount = (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Count
	i3 = 0
	for {
		if !(i3 < islandCount) {
			break
		}
		islandSrc = (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Data + uintptr(i3)*4
		if v1 = !!(0 <= (*b3IslandSim)(unsafe.Pointer(islandSrc)).IslandId && (*b3IslandSim)(unsafe.Pointer(islandSrc)).IslandId < (*b3World)(unsafe.Pointer(world1)).Islands.Count); !v1 {
			b3InternalAssert(tls, __ccgo_ts+39898, __ccgo_ts+39315, int32FromInt32(166))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		island = (*b3World)(unsafe.Pointer(world1)).Islands.Data + uintptr((*b3IslandSim)(unsafe.Pointer(islandSrc)).IslandId)*64
		(*b3Island)(unsafe.Pointer(island)).SetIndex = int32(b3_awakeSet)
		(*b3Island)(unsafe.Pointer(island)).LocalIndex = (*b3SolverSet)(unsafe.Pointer(awakeSet)).IslandSims.Count
		v2 = awakeSet + 64
		v5 = awakeSet + 64 + 8
		v8 = awakeSet + 64 + 12
		v3 = int32(4)
		if *(*int32)(unsafe.Add(nil, v5)) >= *(*int32)(unsafe.Add(nil, v8)) {
			oldCapacity = *(*int32)(unsafe.Add(nil, v8))
			oldSize = oldCapacity * v3
			if oldCapacity == 0 {
				v9 = int32(16)
			} else {
				v9 = int32(2) * oldCapacity
			}
			newCapacity = v9
			newSize = newCapacity * v3
			*(*uintptr)(unsafe.Add(nil, v2)) = b3GrowAlloc(tls, *(*uintptr)(unsafe.Add(nil, v2)), oldSize, newSize)
			*(*int32)(unsafe.Add(nil, v8)) = newCapacity
		}
		v14 = v5
		v15 = *(*int32)(unsafe.Pointer(v14))
		*(*int32)(unsafe.Pointer(v14)) = *(*int32)(unsafe.Pointer(v14)) + 1
		v11 = *(*uintptr)(unsafe.Add(nil, v2)) + uintptr(v15*v3)
		goto _74
	_74:
		islandDst = v11
		memcpy(tls, islandDst, islandSrc, uint64(4))
		goto _66
	_66:
		;
		i3 = i3 + 1
	}
	// destroy the sleeping set
	b3DestroySolverSet(tls, world1, setIndex1)
}

// C documentation
//
//	// This is called when joints are created between sets. I want to allow the sets
//	// to continue sleeping if both are asleep. Otherwise one set is waked.
//	// Islands will get merge when the set is woke.
func b3MergeSolverSets(tls *_Stack, world1 uintptr, setId1 int32, setId2 int32) {
	var bodies, body, contact, island, islandDst, islandSrc, joint, jointDst, jointSrc, set1, set2, simDst, simSrc, tempSet, v12, v17, v3, v6, v9 uintptr
	var bodyCount, contactCount, contactIndex, i, i1, i2, i3, islandCount, islandId, jointCount, newCapacity, newCapacity1, newSize, newSize1, oldCapacity, oldSize, oldSize1, tempId, v10, v20, v4 int32
	var v1, v2, v5, v8 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bodies, body, bodyCount, contact, contactCount, contactIndex, i, i1, i2, i3, island, islandCount, islandDst, islandId, islandSrc, joint, jointCount, jointDst, jointSrc, newCapacity, newCapacity1, newSize, newSize1, oldCapacity, oldSize, oldSize1, set1, set2, simDst, simSrc, tempId, tempSet, v1, v10, v12, v17, v2, v20, v3, v4, v5, v6, v8, v9
	if v1 = !!(setId1 >= int32(b3_firstSleepingSet)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+40609, __ccgo_ts+39315, int32FromInt32(481))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	if v1 = !!(setId2 >= int32(b3_firstSleepingSet)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+40639, __ccgo_ts+39315, int32FromInt32(482))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	v3 = world1
	v4 = setId1
	if v4 < int32(b3_firstSleepingSet) {
		if v1 = !!(int32FromInt32(0) <= v4); !v1 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		v6 = v3 + 4440 + uintptr(v4)*88
		goto _7
	}
	if v2 = !!(0 <= v4-int32(b3_firstSleepingSet) && v4-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v3)).SleepingSets.Count); !v2 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v2 || bool(int32FromInt32(0) != 0)
	v6 = (*b3World)(unsafe.Pointer(v3)).SleepingSets.Data + uintptr(v4-int32(b3_firstSleepingSet))*88
	goto _7
_7:
	set1 = v6
	v9 = world1
	v10 = setId2
	if v10 < int32(b3_firstSleepingSet) {
		if v5 = !!(int32FromInt32(0) <= v10); !v5 {
			b3InternalAssert(tls, __ccgo_ts+594, __ccgo_ts+608, int32FromInt32(306))
		}
		_ = v5 || bool(int32FromInt32(0) != 0)
		v12 = v9 + 4440 + uintptr(v10)*88
		goto _13
	}
	if v8 = !!(0 <= v10-int32(b3_firstSleepingSet) && v10-int32(b3_firstSleepingSet) < (*b3World)(unsafe.Pointer(v9)).SleepingSets.Count); !v8 {
		b3InternalAssert(tls, __ccgo_ts+639, __ccgo_ts+608, int32FromInt32(310))
	}
	_ = v8 || bool(int32FromInt32(0) != 0)
	v12 = (*b3World)(unsafe.Pointer(v9)).SleepingSets.Data + uintptr(v10-int32(b3_firstSleepingSet))*88
	goto _13
_13:
	set2 = v12
	// Move the fewest number of bodies
	if (*b3SolverSet)(unsafe.Pointer(set1)).BodySims.Count < (*b3SolverSet)(unsafe.Pointer(set2)).BodySims.Count {
		tempSet = set1
		set1 = set2
		set2 = tempSet
		tempId = setId1
		setId1 = setId2
		setId2 = tempId
	}
	// transfer bodies
	bodies = (*b3World)(unsafe.Pointer(world1)).Bodies.Data
	bodyCount = (*b3SolverSet)(unsafe.Pointer(set2)).BodySims.Count
	i = 0
	for {
		if !(i < bodyCount) {
			break
		}
		simSrc = (*b3SolverSet)(unsafe.Pointer(set2)).BodySims.Data + uintptr(i)*252
		body = bodies + uintptr((*b3BodySim)(unsafe.Pointer(simSrc)).BodyId)*96
		if v1 = !!((*b3Body)(unsafe.Pointer(body)).SetIndex == setId2); !v1 {
			b3InternalAssert(tls, __ccgo_ts+40669, __ccgo_ts+39315, int32FromInt32(507))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		(*b3Body)(unsafe.Pointer(body)).SetIndex = setId1
		(*b3Body)(unsafe.Pointer(body)).LocalIndex = (*b3SolverSet)(unsafe.Pointer(set1)).BodySims.Count
		v3 = set1
		v6 = set1 + 8
		v9 = set1 + 12
		v4 = int32(252)
		if *(*int32)(unsafe.Add(nil, v6)) >= *(*int32)(unsafe.Add(nil, v9)) {
			oldCapacity = *(*int32)(unsafe.Add(nil, v9))
			oldSize = oldCapacity * v4
			if oldCapacity == 0 {
				v10 = int32(16)
			} else {
				v10 = int32(2) * oldCapacity
			}
			newCapacity = v10
			newSize = newCapacity * v4
			*(*uintptr)(unsafe.Add(nil, v3)) = b3GrowAlloc(tls, *(*uintptr)(unsafe.Add(nil, v3)), oldSize, newSize)
			*(*int32)(unsafe.Add(nil, v9)) = newCapacity
		}
		v17 = v6
		v20 = *(*int32)(unsafe.Pointer(v17))
		*(*int32)(unsafe.Pointer(v17)) = *(*int32)(unsafe.Pointer(v17)) + 1
		v12 = *(*uintptr)(unsafe.Add(nil, v3)) + uintptr(v20*v4)
		goto _23
	_23:
		simDst = v12
		memcpy(tls, simDst, simSrc, uint64(252))
		goto _15
	_15:
		;
		i = i + 1
	}
	// transfer contacts
	contactCount = (*b3SolverSet)(unsafe.Pointer(set2)).ContactIndices.Count
	i1 = 0
	for {
		if !(i1 < contactCount) {
			break
		}
		contactIndex = *(*int32)(unsafe.Add(nil, (*b3SolverSet)(unsafe.Pointer(set2)).ContactIndices.Data+uintptr(i1)*4))
		if v1 = !!(0 <= contactIndex && contactIndex < (*b3World)(unsafe.Pointer(world1)).Contacts.Count); !v1 {
			b3InternalAssert(tls, __ccgo_ts+39684, __ccgo_ts+39315, int32FromInt32(522))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		contact = (*b3World)(unsafe.Pointer(world1)).Contacts.Data + uintptr(contactIndex)*216
		if v2 = !!((*b3Contact)(unsafe.Pointer(contact)).SetIndex == setId2); !v2 {
			b3InternalAssert(tls, __ccgo_ts+40694, __ccgo_ts+39315, int32FromInt32(523))
		}
		_ = v2 || bool(int32FromInt32(0) != 0)
		(*b3Contact)(unsafe.Pointer(contact)).SetIndex = setId1
		(*b3Contact)(unsafe.Pointer(contact)).LocalIndex = (*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Count
		if (*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Count >= (*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Capacity {
			oldSize1 = int32FromUint64(uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Capacity) * uint64(4))
			if (*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Capacity == 0 {
				v4 = int32(8)
			} else {
				v4 = int32(2) * (*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Capacity
			}
			newCapacity1 = v4
			newSize1 = int32FromUint64(uint64FromInt32(newCapacity1) * uint64(4))
			(*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Data = b3GrowAlloc(tls, (*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Data, oldSize1, newSize1)
			(*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Capacity = newCapacity1
		}
		v3 = set1 + 48 + 8
		v4 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
		*(*int32)(unsafe.Add(nil, (*b3SolverSet)(unsafe.Pointer(set1)).ContactIndices.Data+uintptr(v4)*4)) = contactIndex
		goto _26
	_26:
		;
		i1 = i1 + 1
	}
	// transfer joints
	jointCount = (*b3SolverSet)(unsafe.Pointer(set2)).JointSims.Count
	i2 = 0
	for {
		if !(i2 < jointCount) {
			break
		}
		jointSrc = (*b3SolverSet)(unsafe.Pointer(set2)).JointSims.Data + uintptr(i2)*460
		if v1 = !!(0 <= (*b3JointSim)(unsafe.Pointer(jointSrc)).JointId && (*b3JointSim)(unsafe.Pointer(jointSrc)).JointId < (*b3World)(unsafe.Pointer(world1)).Joints.Count); !v1 {
			b3InternalAssert(tls, __ccgo_ts+40722, __ccgo_ts+39315, int32FromInt32(537))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		joint = (*b3World)(unsafe.Pointer(world1)).Joints.Data + uintptr((*b3JointSim)(unsafe.Pointer(jointSrc)).JointId)*72
		if v2 = !!((*b3Joint)(unsafe.Pointer(joint)).SetIndex == setId2); !v2 {
			b3InternalAssert(tls, __ccgo_ts+40800, __ccgo_ts+39315, int32FromInt32(538))
		}
		_ = v2 || bool(int32FromInt32(0) != 0)
		(*b3Joint)(unsafe.Pointer(joint)).SetIndex = setId1
		(*b3Joint)(unsafe.Pointer(joint)).LocalIndex = (*b3SolverSet)(unsafe.Pointer(set1)).JointSims.Count
		v3 = set1 + 32
		v6 = set1 + 32 + 8
		v9 = set1 + 32 + 12
		v4 = int32(460)
		if *(*int32)(unsafe.Add(nil, v6)) >= *(*int32)(unsafe.Add(nil, v9)) {
			oldCapacity = *(*int32)(unsafe.Add(nil, v9))
			oldSize = oldCapacity * v4
			if oldCapacity == 0 {
				v10 = int32(16)
			} else {
				v10 = int32(2) * oldCapacity
			}
			newCapacity = v10
			newSize = newCapacity * v4
			*(*uintptr)(unsafe.Add(nil, v3)) = b3GrowAlloc(tls, *(*uintptr)(unsafe.Add(nil, v3)), oldSize, newSize)
			*(*int32)(unsafe.Add(nil, v9)) = newCapacity
		}
		v17 = v6
		v20 = *(*int32)(unsafe.Pointer(v17))
		*(*int32)(unsafe.Pointer(v17)) = *(*int32)(unsafe.Pointer(v17)) + 1
		v12 = *(*uintptr)(unsafe.Add(nil, v3)) + uintptr(v20*v4)
		goto _41
	_41:
		jointDst = v12
		memcpy(tls, jointDst, jointSrc, uint64(460))
		goto _32
	_32:
		;
		i2 = i2 + 1
	}
	// transfer islands
	islandCount = (*b3SolverSet)(unsafe.Pointer(set2)).IslandSims.Count
	i3 = 0
	for {
		if !(i3 < islandCount) {
			break
		}
		islandSrc = (*b3SolverSet)(unsafe.Pointer(set2)).IslandSims.Data + uintptr(i3)*4
		islandId = (*b3IslandSim)(unsafe.Pointer(islandSrc)).IslandId
		if v1 = !!(0 <= islandId && islandId < (*b3World)(unsafe.Pointer(world1)).Islands.Count); !v1 {
			b3InternalAssert(tls, __ccgo_ts+1117, __ccgo_ts+39315, int32FromInt32(555))
		}
		_ = v1 || bool(int32FromInt32(0) != 0)
		island = (*b3World)(unsafe.Pointer(world1)).Islands.Data + uintptr(islandId)*64
		(*b3Island)(unsafe.Pointer(island)).SetIndex = setId1
		(*b3Island)(unsafe.Pointer(island)).LocalIndex = (*b3SolverSet)(unsafe.Pointer(set1)).IslandSims.Count
		v3 = set1 + 64
		v6 = set1 + 64 + 8
		v9 = set1 + 64 + 12
		v4 = int32(4)
		if *(*int32)(unsafe.Add(nil, v6)) >= *(*int32)(unsafe.Add(nil, v9)) {
			oldCapacity = *(*int32)(unsafe.Add(nil, v9))
			oldSize = oldCapacity * v4
			if oldCapacity == 0 {
				v10 = int32(16)
			} else {
				v10 = int32(2) * oldCapacity
			}
			newCapacity = v10
			newSize = newCapacity * v4
			*(*uintptr)(unsafe.Add(nil, v3)) = b3GrowAlloc(tls, *(*uintptr)(unsafe.Add(nil, v3)), oldSize, newSize)
			*(*int32)(unsafe.Add(nil, v9)) = newCapacity
		}
		v17 = v6
		v20 = *(*int32)(unsafe.Pointer(v17))
		*(*int32)(unsafe.Pointer(v17)) = *(*int32)(unsafe.Pointer(v17)) + 1
		v12 = *(*uintptr)(unsafe.Add(nil, v3)) + uintptr(v20*v4)
		goto _52
	_52:
		islandDst = v12
		memcpy(tls, islandDst, islandSrc, uint64(4))
		goto _44
	_44:
		;
		i3 = i3 + 1
	}
	// destroy the merged set
	// Warning: need to be careful not to destroy things that got transferred, like triangle caches.
	b3DestroySolverSet(tls, world1, setId2)
	b3ValidateSolverSets(tls, world1)
}

// C documentation
//
//	// Solve the normal constraint, friction, and rolling resistance.
func b3SolveContactsW(tls *_Stack, block b3SolverBlock, context uintptr, base uintptr, manifoldStarts uintptr, fixedManifoldCount int32) {
	bp := tls.Alloc(416)
	defer tls.Free(416)
	var P, angularRelativeVelocity, deltaImpulse, dp, dv, gA, gB, normalA, normalB, oldImpulse, rA, rA1, rB, rB1, scaledImpulse, tangent1, tangent2, uA, uB b3Vec3W
	var anyRolling uint8
	var c, v12, v13, v14, v16, v17, v20, v21, v24, v25, v29, v3, v30, v33, v34, v37, v38, v39, v4, v41, v42, v43, v45, v46, v49, v5, v50, v8, v9 b3Vec3W4
	var c1, cm, cp, manifolds, states uintptr
	var deltaImpulse1, newImpulse1, vt b3Vec2W
	var epsilonW, impulse, impulse1, invMass, inv_h, lengthSquared, lengthSquared1, linearNormalVelocity, linearTangentVelocity1, linearTangentVelocity2, manifoldImpulse, mask, mask1, maxImpulse, maxImpulse1, maxLambda, negImpulse, newImpulse, normalSeparation, normalize, normalize1, oldImpulse1, oneW, s3, scale, scale1, totalNormalImpulse, totalTwistLimit, twistSpeed, velocityBias, vn, zeroW b3FloatW
	var i, manifoldCount, manifoldIndex, pointIndex, v2 int32
	var v10, v18, v22, v26, v31, v35, v47, v51 b3FloatW4
	var _ /* bA at bp+0 */ b3BodyStateW
	var _ /* bB at bp+208 */ b3BodyStateW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, angularRelativeVelocity, anyRolling, c, c1, cm, cp, deltaImpulse, deltaImpulse1, dp, dv, epsilonW, gA, gB, i, impulse, impulse1, invMass, inv_h, lengthSquared, lengthSquared1, linearNormalVelocity, linearTangentVelocity1, linearTangentVelocity2, manifoldCount, manifoldImpulse, manifoldIndex, manifolds, mask, mask1, maxImpulse, maxImpulse1, maxLambda, negImpulse, newImpulse, newImpulse1, normalA, normalB, normalSeparation, normalize, normalize1, oldImpulse, oldImpulse1, oneW, pointIndex, rA, rA1, rB, rB1, s3, scale, scale1, scaledImpulse, states, tangent1, tangent2, totalNormalImpulse, totalTwistLimit, twistSpeed, uA, uB, velocityBias, vn, vt, zeroW, v10, v12, v13, v14, v16, v17, v18, v2, v20, v21, v22, v24, v25, v26, v29, v3, v30, v31, v33, v34, v35, v37, v38, v39, v4, v41, v42, v43, v45, v46, v47, v49, v5, v50, v51, v8, v9
	states = (*b3StepContext)(unsafe.Pointer(context)).States
	inv_h = b3SplatW4(tls, (*b3StepContext)(unsafe.Pointer(context)).Inv_h)
	oneW = b3SplatW4(tls, float32FromFloat32(1))
	zeroW = b3ZeroW4(tls)
	epsilonW = b3SplatW4(tls, float32FromFloat32(1.1920928955078125e-07))
	c1 = b3GetConstraintW(tls, base, manifoldStarts, block.StartIndex, fixedManifoldCount)
	i = 0
	for {
		if !(i < int32FromUint16(block.Count)) {
			break
		}
		if fixedManifoldCount > 0 {
			v2 = fixedManifoldCount
		} else {
			v2 = (*b3ContactConstraintWide)(unsafe.Pointer(c1)).ManifoldCount
		}
		manifoldCount = v2
		*(*b3BodyStateW)(unsafe.Add(nil, bp)) = b3GatherBodies(tls, states, c1)
		*(*b3BodyStateW)(unsafe.Add(nil, bp+208)) = b3GatherBodies(tls, states, c1+16)
		anyRolling = boolUint8(int32FromUint8(b3AllZeroW4(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).RollingResistance)) == false1)
		v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).Dp
		v4 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).Dp
		v5 = b3Vec3W4{
			X: b3SubW4(tls, v3.X, v4.X),
			Y: b3SubW4(tls, v3.Y, v4.Y),
			Z: b3SubW4(tls, v3.Z, v4.Z),
		}
		goto _6
	_6:
		dp = v5
		invMass = b3AddW4(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvMassA, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvMassB)
		manifolds = b3GetManifoldsW(tls, c1)
		manifoldIndex = 0
		for {
			if !(manifoldIndex < manifoldCount) {
				break
			}
			cm = manifolds + uintptr(manifoldIndex)*1288
			v8 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal
			v9 = dp
			v10 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v8.X, v9.X), b3MulW4(tls, v8.Y, v9.Y)), b3MulW4(tls, v8.Z, v9.Z))
			goto _11
		_11:
			// Read the normal rather than put on stack to avoid register spills.
			normalSeparation = v10
			normalA = b3InvRotateVectorW(tls, (*(*b3BodyStateW)(unsafe.Add(nil, bp))).Dq, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal)
			normalB = b3InvRotateVectorW(tls, (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).Dq, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal)
			v12 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).V
			v13 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).V
			v14 = b3Vec3W4{
				X: b3SubW4(tls, v12.X, v13.X),
				Y: b3SubW4(tls, v12.Y, v13.Y),
				Z: b3SubW4(tls, v12.Z, v13.Z),
			}
			goto _15
		_15:
			dv = v14
			v16 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal
			v17 = dv
			v18 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v16.X, v17.X), b3MulW4(tls, v16.Y, v17.Y)), b3MulW4(tls, v16.Z, v17.Z))
			goto _19
		_19:
			linearNormalVelocity = v18
			v20 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Tangent1
			v21 = dv
			v22 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v20.X, v21.X), b3MulW4(tls, v20.Y, v21.Y)), b3MulW4(tls, v20.Z, v21.Z))
			goto _23
		_23:
			linearTangentVelocity1 = b3SubW4(tls, v22, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).TangentVelocity1)
			v24 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Tangent2
			v25 = dv
			v26 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v24.X, v25.X), b3MulW4(tls, v24.Y, v25.Y)), b3MulW4(tls, v24.Z, v25.Z))
			goto _27
		_27:
			linearTangentVelocity2 = b3SubW4(tls, v26, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).TangentVelocity2)
			manifoldImpulse = zeroW
			totalNormalImpulse = zeroW
			totalTwistLimit = zeroW
			// Normal contraints
			pointIndex = 0
			for {
				if !(pointIndex < (*b3ContactManifoldWide)(unsafe.Pointer(cm)).PointCount) {
					break
				}
				cp = cm + 456 + uintptr(pointIndex)*208
				// Fixed anchor points for applying impulses
				rA = (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).AnchorAs
				rB = (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).AnchorBs
				v29 = normalB
				v30 = rB
				v31 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v29.X, v30.X), b3MulW4(tls, v29.Y, v30.Y)), b3MulW4(tls, v29.Z, v30.Z))
				goto _32
			_32:
				v33 = normalA
				v34 = rA
				v35 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v33.X, v34.X), b3MulW4(tls, v33.Y, v34.Y)), b3MulW4(tls, v33.Z, v34.Z))
				goto _36
			_36:
				s3 = b3AddW4(tls, b3AddW4(tls, normalSeparation, b3SubW4(tls, v31, v35)), (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).BaseSeparations)
				// Speculative bias, positive if separated and zero if overlapped
				velocityBias = b3MaxW4(tls, zeroW, b3MulW4(tls, s3, inv_h))
				v37 = rA
				v38 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal
				c.X = b3SubW4(tls, b3MulW4(tls, v37.Y, v38.Z), b3MulW4(tls, v37.Z, v38.Y))
				c.Y = b3SubW4(tls, b3MulW4(tls, v37.Z, v38.X), b3MulW4(tls, v37.X, v38.Z))
				c.Z = b3SubW4(tls, b3MulW4(tls, v37.X, v38.Y), b3MulW4(tls, v37.Y, v38.X))
				v39 = c
				goto _40
			_40:
				uA = v39
				v41 = rB
				v42 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal
				c.X = b3SubW4(tls, b3MulW4(tls, v41.Y, v42.Z), b3MulW4(tls, v41.Z, v42.Y))
				c.Y = b3SubW4(tls, b3MulW4(tls, v41.Z, v42.X), b3MulW4(tls, v41.X, v42.Z))
				c.Z = b3SubW4(tls, b3MulW4(tls, v41.X, v42.Y), b3MulW4(tls, v41.Y, v42.X))
				v43 = c
				goto _44
			_44:
				uB = v43
				gA = b3MulMVW(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIA, uA)
				gB = b3MulMVW(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIB, uB)
				v45 = uB
				v46 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W
				v47 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v45.X, v46.X), b3MulW4(tls, v45.Y, v46.Y)), b3MulW4(tls, v45.Z, v46.Z))
				goto _48
			_48:
				v49 = uA
				v50 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W
				v51 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v49.X, v50.X), b3MulW4(tls, v49.Y, v50.Y)), b3MulW4(tls, v49.Z, v50.Z))
				goto _52
			_52:
				vn = b3AddW4(tls, linearNormalVelocity, b3SubW4(tls, v47, v51))
				negImpulse = b3MulW4(tls, (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).NormalMasses, b3AddW4(tls, vn, velocityBias))
				impulse = b3MaxW4(tls, b3NegW4(tls, negImpulse), b3NegW4(tls, (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).NormalImpulses))
				newImpulse = b3AddW4(tls, (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).NormalImpulses, impulse)
				(*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).NormalImpulses = newImpulse
				(*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).TotalNormalImpulses = b3AddW4(tls, (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).TotalNormalImpulses, newImpulse)
				totalNormalImpulse = b3AddW4(tls, totalNormalImpulse, newImpulse)
				totalTwistLimit = b3AddW4(tls, totalTwistLimit, b3MulW4(tls, (*b3ContactConstraintPointWide)(unsafe.Pointer(cp)).LeverArms, newImpulse))
				linearNormalVelocity = b3MulAddW4(tls, linearNormalVelocity, invMass, impulse)
				manifoldImpulse = b3AddW4(tls, manifoldImpulse, impulse)
				v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W
				v10 = impulse
				v4 = gA
				v5 = b3Vec3W4{
					X: b3SubW4(tls, v3.X, b3MulW4(tls, v10, v4.X)),
					Y: b3SubW4(tls, v3.Y, b3MulW4(tls, v10, v4.Y)),
					Z: b3SubW4(tls, v3.Z, b3MulW4(tls, v10, v4.Z)),
				}
				goto _57
			_57:
				(*(*b3BodyStateW)(unsafe.Add(nil, bp))).W = v5
				v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W
				v10 = impulse
				v4 = gB
				v5 = b3Vec3W4{
					X: b3AddW4(tls, v3.X, b3MulW4(tls, v10, v4.X)),
					Y: b3AddW4(tls, v3.Y, b3MulW4(tls, v10, v4.Y)),
					Z: b3AddW4(tls, v3.Z, b3MulW4(tls, v10, v4.Z)),
				}
				goto _62
			_62:
				(*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W = v5
				goto _28
			_28:
				;
				pointIndex = pointIndex + 1
			}
			// Rolling resistance. After normal constraints because it uses the normal impulse.
			if anyRolling != 0 {
				v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W
				v4 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W
				v5 = b3Vec3W4{
					X: b3SubW4(tls, v3.X, v4.X),
					Y: b3SubW4(tls, v3.Y, v4.Y),
					Z: b3SubW4(tls, v3.Z, v4.Z),
				}
				goto _66
			_66:
				// flip A/B order to negate
				deltaImpulse = b3MulMVW(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).RollingMass, v5)
				oldImpulse = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse
				v8 = oldImpulse
				v9 = deltaImpulse
				v12 = b3Vec3W4{
					X: b3AddW4(tls, v8.X, v9.X),
					Y: b3AddW4(tls, v8.Y, v9.Y),
					Z: b3AddW4(tls, v8.Z, v9.Z),
				}
				goto _70
			_70:
				(*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse = v12
				maxImpulse = b3MulW4(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).RollingResistance, totalNormalImpulse)
				v3 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse
				v4 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse
				v10 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v3.X, v4.X), b3MulW4(tls, v3.Y, v4.Y)), b3MulW4(tls, v3.Z, v4.Z))
				goto _74
			_74:
				lengthSquared = v10
				// if ( magSqr > maxLambda * maxLambda + FLT_EPSILON )
				//{
				//	c->rollingImpulse *= maxLambda / sqrtf( magSqr );
				// }
				mask = b3GreaterThanW4(tls, lengthSquared, b3MulAddW4(tls, epsilonW, maxImpulse, maxImpulse))
				// No approximate _mm_rsqrt_ps here to maintain cross-platform determinism
				normalize = b3DivW4(tls, maxImpulse, b3AddW4(tls, b3SqrtW4(tls, lengthSquared), epsilonW))
				scale = b3BlendW4(tls, oneW, normalize, mask)
				v18 = scale
				v5 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse
				v8 = b3Vec3W4{
					X: b3MulW4(tls, v18, v5.X),
					Y: b3MulW4(tls, v18, v5.Y),
					Z: b3MulW4(tls, v18, v5.Z),
				}
				goto _78
			_78:
				// Blend the result to ensure there are no +/-0 determinism problems, since 0 * -1 == -0.
				scaledImpulse = v8
				(*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse.X = b3BlendW4(tls, zeroW, scaledImpulse.X, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingMask)
				(*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse.Y = b3BlendW4(tls, zeroW, scaledImpulse.Y, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingMask)
				(*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse.Z = b3BlendW4(tls, zeroW, scaledImpulse.Z, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingMask)
				v3 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).RollingImpulse
				v4 = oldImpulse
				v5 = b3Vec3W4{
					X: b3SubW4(tls, v3.X, v4.X),
					Y: b3SubW4(tls, v3.Y, v4.Y),
					Z: b3SubW4(tls, v3.Z, v4.Z),
				}
				goto _82
			_82:
				deltaImpulse = v5
				(*(*b3BodyStateW)(unsafe.Add(nil, bp))).W = b3MulSubMVW(tls, (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIA, deltaImpulse)
				(*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W = b3MulAddMVW(tls, (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIB, deltaImpulse)
			}
			// Central twist friction. Friction goes last to improve stacking stability.
			v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W
			v4 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W
			v5 = b3Vec3W4{
				X: b3SubW4(tls, v3.X, v4.X),
				Y: b3SubW4(tls, v3.Y, v4.Y),
				Z: b3SubW4(tls, v3.Z, v4.Z),
			}
			goto _86
		_86:
			v8 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal
			v9 = v5
			v10 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v8.X, v9.X), b3MulW4(tls, v8.Y, v9.Y)), b3MulW4(tls, v8.Z, v9.Z))
			goto _90
		_90:
			twistSpeed = v10
			maxLambda = b3MulW4(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).Friction, totalTwistLimit)
			oldImpulse1 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).TwistImpulse
			impulse1 = b3NegW4(tls, b3MulW4(tls, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).TwistMass, twistSpeed))
			impulse1 = b3MaxW4(tls, b3SubW4(tls, b3NegW4(tls, maxLambda), oldImpulse1), b3MinW4(tls, impulse1, b3SubW4(tls, maxLambda, oldImpulse1)))
			(*b3ContactManifoldWide)(unsafe.Pointer(cm)).TwistImpulse = b3AddW4(tls, oldImpulse1, impulse1)
			v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W
			v10 = impulse1
			v4 = b3MulMVW(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIA, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal)
			v5 = b3Vec3W4{
				X: b3SubW4(tls, v3.X, b3MulW4(tls, v10, v4.X)),
				Y: b3SubW4(tls, v3.Y, b3MulW4(tls, v10, v4.Y)),
				Z: b3SubW4(tls, v3.Z, b3MulW4(tls, v10, v4.Z)),
			}
			goto _95
		_95:
			(*(*b3BodyStateW)(unsafe.Add(nil, bp))).W = v5
			v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W
			v10 = impulse1
			v4 = b3MulMVW(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIB, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal)
			v5 = b3Vec3W4{
				X: b3AddW4(tls, v3.X, b3MulW4(tls, v10, v4.X)),
				Y: b3AddW4(tls, v3.Y, b3MulW4(tls, v10, v4.Y)),
				Z: b3AddW4(tls, v3.Z, b3MulW4(tls, v10, v4.Z)),
			}
			goto _100
		_100:
			(*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W = v5
			// Central friction. Friction goes last to improve stacking stability.
			tangent1 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Tangent1
			tangent2 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Tangent2
			// Fixed anchor points for applying impulses
			rA1 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).CenterA
			rB1 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).CenterB
			v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W
			v4 = rB1
			c.X = b3SubW4(tls, b3MulW4(tls, v3.Y, v4.Z), b3MulW4(tls, v3.Z, v4.Y))
			c.Y = b3SubW4(tls, b3MulW4(tls, v3.Z, v4.X), b3MulW4(tls, v3.X, v4.Z))
			c.Z = b3SubW4(tls, b3MulW4(tls, v3.X, v4.Y), b3MulW4(tls, v3.Y, v4.X))
			v5 = c
			goto _104
		_104:
			v8 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W
			v9 = rA1
			c.X = b3SubW4(tls, b3MulW4(tls, v8.Y, v9.Z), b3MulW4(tls, v8.Z, v9.Y))
			c.Y = b3SubW4(tls, b3MulW4(tls, v8.Z, v9.X), b3MulW4(tls, v8.X, v9.Z))
			c.Z = b3SubW4(tls, b3MulW4(tls, v8.X, v9.Y), b3MulW4(tls, v8.Y, v9.X))
			v12 = c
			goto _108
		_108:
			v13 = v5
			v14 = v12
			v16 = b3Vec3W4{
				X: b3SubW4(tls, v13.X, v14.X),
				Y: b3SubW4(tls, v13.Y, v14.Y),
				Z: b3SubW4(tls, v13.Z, v14.Z),
			}
			goto _112
		_112:
			angularRelativeVelocity = v16
			v17 = angularRelativeVelocity
			v20 = tangent1
			v10 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v17.X, v20.X), b3MulW4(tls, v17.Y, v20.Y)), b3MulW4(tls, v17.Z, v20.Z))
			goto _116
		_116:
			v21 = angularRelativeVelocity
			v24 = tangent2
			v18 = b3AddW4(tls, b3AddW4(tls, b3MulW4(tls, v21.X, v24.X), b3MulW4(tls, v21.Y, v24.Y)), b3MulW4(tls, v21.Z, v24.Z))
			goto _120
		_120:
			// Relative tangent velocity at contact
			vt = b3Vec2W{
				X: b3AddW4(tls, linearTangentVelocity1, v10),
				Y: b3AddW4(tls, linearTangentVelocity2, v18),
			}
			// Incremental tangent impulse
			deltaImpulse1 = b3MulMV2W(tls, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).TangentMass, vt)
			deltaImpulse1 = b3Vec2W{
				X: b3NegW4(tls, deltaImpulse1.X),
				Y: b3NegW4(tls, deltaImpulse1.Y),
			}
			newImpulse1 = b3AddV2W(tls, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).FrictionImpulse, deltaImpulse1)
			maxImpulse1 = b3MulW4(tls, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).Friction, totalNormalImpulse)
			// Clamp the accumulated impulse
			lengthSquared1 = b3AddW4(tls, b3MulW4(tls, newImpulse1.X, newImpulse1.X), b3MulW4(tls, newImpulse1.Y, newImpulse1.Y))
			// Max impulse can be zero
			mask1 = b3GreaterThanW4(tls, lengthSquared1, b3MulW4(tls, maxImpulse1, maxImpulse1))
			// No approximate _mm_rsqrt_ps here to maintain cross-platform determinism. Add epsilon to avoid divide by
			// zero.
			normalize1 = b3DivW4(tls, maxImpulse1, b3AddW4(tls, b3SqrtW4(tls, lengthSquared1), epsilonW))
			scale1 = b3BlendW4(tls, oneW, normalize1, mask1)
			newImpulse1 = b3Vec2W{
				X: b3MulW4(tls, scale1, newImpulse1.X),
				Y: b3MulW4(tls, scale1, newImpulse1.Y),
			}
			deltaImpulse1 = b3Vec2W{
				X: b3SubW4(tls, newImpulse1.X, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).FrictionImpulse.X),
				Y: b3SubW4(tls, newImpulse1.Y, (*b3ContactManifoldWide)(unsafe.Pointer(cm)).FrictionImpulse.Y),
			}
			(*b3ContactManifoldWide)(unsafe.Pointer(cm)).FrictionImpulse = newImpulse1
			v10 = deltaImpulse1.X
			v3 = tangent1
			v4 = b3Vec3W4{
				X: b3MulW4(tls, v10, v3.X),
				Y: b3MulW4(tls, v10, v3.Y),
				Z: b3MulW4(tls, v10, v3.Z),
			}
			goto _124
		_124:
			v18 = deltaImpulse1.Y
			v5 = tangent2
			v8 = b3Vec3W4{
				X: b3MulW4(tls, v18, v5.X),
				Y: b3MulW4(tls, v18, v5.Y),
				Z: b3MulW4(tls, v18, v5.Z),
			}
			goto _128
		_128:
			v9 = v4
			v12 = v8
			v13 = b3Vec3W4{
				X: b3AddW4(tls, v9.X, v12.X),
				Y: b3AddW4(tls, v9.Y, v12.Y),
				Z: b3AddW4(tls, v9.Z, v12.Z),
			}
			goto _132
		_132:
			// Apply delta impulse
			P = v13
			v14 = rA1
			v16 = P
			c.X = b3SubW4(tls, b3MulW4(tls, v14.Y, v16.Z), b3MulW4(tls, v14.Z, v16.Y))
			c.Y = b3SubW4(tls, b3MulW4(tls, v14.Z, v16.X), b3MulW4(tls, v14.X, v16.Z))
			c.Z = b3SubW4(tls, b3MulW4(tls, v14.X, v16.Y), b3MulW4(tls, v14.Y, v16.X))
			v17 = c
			goto _136
		_136:
			(*(*b3BodyStateW)(unsafe.Add(nil, bp))).W = b3MulSubMVW(tls, (*(*b3BodyStateW)(unsafe.Add(nil, bp))).W, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIA, v17)
			v3 = rB1
			v4 = P
			c.X = b3SubW4(tls, b3MulW4(tls, v3.Y, v4.Z), b3MulW4(tls, v3.Z, v4.Y))
			c.Y = b3SubW4(tls, b3MulW4(tls, v3.Z, v4.X), b3MulW4(tls, v3.X, v4.Z))
			c.Z = b3SubW4(tls, b3MulW4(tls, v3.X, v4.Y), b3MulW4(tls, v3.Y, v4.X))
			v5 = c
			goto _140
		_140:
			(*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W = b3MulAddMVW(tls, (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).W, (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvIB, v5)
			v3 = P
			v10 = manifoldImpulse
			v4 = (*b3ContactManifoldWide)(unsafe.Pointer(cm)).Normal
			v5 = b3Vec3W4{
				X: b3AddW4(tls, v3.X, b3MulW4(tls, v10, v4.X)),
				Y: b3AddW4(tls, v3.Y, b3MulW4(tls, v10, v4.Y)),
				Z: b3AddW4(tls, v3.Z, b3MulW4(tls, v10, v4.Z)),
			}
			goto _145
		_145:
			P = v5
			v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp))).V
			v10 = (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvMassA
			v4 = P
			v5 = b3Vec3W4{
				X: b3SubW4(tls, v3.X, b3MulW4(tls, v10, v4.X)),
				Y: b3SubW4(tls, v3.Y, b3MulW4(tls, v10, v4.Y)),
				Z: b3SubW4(tls, v3.Z, b3MulW4(tls, v10, v4.Z)),
			}
			goto _150
		_150:
			(*(*b3BodyStateW)(unsafe.Add(nil, bp))).V = v5
			v3 = (*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).V
			v10 = (*b3ContactConstraintWide)(unsafe.Pointer(c1)).InvMassB
			v4 = P
			v5 = b3Vec3W4{
				X: b3AddW4(tls, v3.X, b3MulW4(tls, v10, v4.X)),
				Y: b3AddW4(tls, v3.Y, b3MulW4(tls, v10, v4.Y)),
				Z: b3AddW4(tls, v3.Z, b3MulW4(tls, v10, v4.Z)),
			}
			goto _155
		_155:
			(*(*b3BodyStateW)(unsafe.Add(nil, bp+208))).V = v5
			goto _7
		_7:
			;
			manifoldIndex = manifoldIndex + 1
		}
		b3ScatterBodies(tls, states, c1, bp)
		b3ScatterBodies(tls, states, c1+16, bp+208)
		c1 = b3NextConstraintW(tls, c1, manifoldCount)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func b3SolveContacts_ConvexW4(tls *_Stack, block b3SolverBlock, context uintptr) {
	b3SolveContactsW(tls, block, context, (*(*b3GraphColor)(unsafe.Add(nil, (*b3StepContext)(unsafe.Pointer(context)).Graph+uintptr(block.ColorIndex)*120))).WideConstraints, uintptrFromInt32(0), int32(1))
}

func b3SolveContacts_MeshWideW4(tls *_Stack, block b3SolverBlock, context uintptr) {
	var color uintptr
	_ = color
	color = (*b3StepContext)(unsafe.Pointer(context)).Graph + uintptr(block.ColorIndex)*120
	b3SolveContactsW(tls, block, context, (*b3GraphColor)(unsafe.Pointer(color)).WideMeshConstraints, (*b3GraphColor)(unsafe.Pointer(color)).WideMeshManifoldStarts, 0)
}

// C documentation
//
//	// Solver set: setIndex + 4 arrays (note: contactIndices is int array, not contactSims)
func b3SerSolverSet(tls *_Stack, buf uintptr, set uintptr) {
	b3SnapW_I32(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).SetIndex)
	b3SnapW_I32(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Count)
	if (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Count > 0 {
		b3SnapW_Bytes(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Data, (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Count*int32FromInt64(252))
	}
	b3SnapW_I32(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Count)
	if (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Count > 0 {
		b3SnapW_Bytes(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Data, (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Count*int32FromInt64(64))
	}
	b3SnapW_I32(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Count)
	if (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Count > 0 {
		b3SnapW_Bytes(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Data, (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Count*int32FromInt64(460))
	}
	b3SnapW_I32(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Count)
	if (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Count > 0 {
		b3SnapW_Bytes(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Data, (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Count*int32FromInt64(4))
	}
	b3SnapW_I32(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Count)
	if (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Count > 0 {
		b3SnapW_Bytes(tls, buf, (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Data, (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Count*int32FromInt64(4))
	}
}

func b3DesSolverSet(tls *_Stack, r uintptr, set uintptr) {
	var cnt, cnt1, cnt2, cnt3, cnt4, elemSize, elemSize1, elemSize2, elemSize3, elemSize4, newSize, newSize1, newSize2, newSize3, newSize4, oldSize, oldSize1, oldSize2, oldSize3, oldSize4 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cnt, cnt1, cnt2, cnt3, cnt4, elemSize, elemSize1, elemSize2, elemSize3, elemSize4, newSize, newSize1, newSize2, newSize3, newSize4, oldSize, oldSize1, oldSize2, oldSize3, oldSize4
	(*b3SolverSet)(unsafe.Pointer(set)).SetIndex = b3SnapR_I32(tls, r)
	cnt = b3SnapR_I32(tls, r)
	elemSize = int32FromInt64(252)
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && int32FromUint8(b3SnapCheckCount(tls, r, cnt, elemSize, elemSize)) == false1 {
		(*b3SnapReader)(unsafe.Pointer(r)).Ok = boolUint8(false1 != 0)
	}
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && cnt > 0 {
		if (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Capacity < cnt {
			oldSize = int32FromUint64(uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).BodySims.Capacity) * uint64(252))
			newSize = int32FromUint64(uint64FromInt32(cnt) * uint64(252))
			(*b3SolverSet)(unsafe.Pointer(set)).BodySims.Data = b3GrowAlloc(tls, (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Data, oldSize, newSize)
			(*b3SolverSet)(unsafe.Pointer(set)).BodySims.Capacity = cnt
		}
		(*b3SolverSet)(unsafe.Pointer(set)).BodySims.Count = cnt
		b3SnapR_Bytes(tls, r, (*b3SolverSet)(unsafe.Pointer(set)).BodySims.Data, cnt*elemSize)
	} else {
		if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 {
			(*b3SolverSet)(unsafe.Pointer(set)).BodySims.Count = 0
		}
	}
	cnt1 = b3SnapR_I32(tls, r)
	elemSize1 = int32FromInt64(64)
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && int32FromUint8(b3SnapCheckCount(tls, r, cnt1, elemSize1, elemSize1)) == false1 {
		(*b3SnapReader)(unsafe.Pointer(r)).Ok = boolUint8(false1 != 0)
	}
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && cnt1 > 0 {
		if (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Capacity < cnt1 {
			oldSize1 = int32FromUint64(uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Capacity) * uint64(64))
			newSize1 = int32FromUint64(uint64FromInt32(cnt1) * uint64(64))
			(*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Data = b3GrowAlloc(tls, (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Data, oldSize1, newSize1)
			(*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Capacity = cnt1
		}
		(*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Count = cnt1
		b3SnapR_Bytes(tls, r, (*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Data, cnt1*elemSize1)
	} else {
		if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 {
			(*b3SolverSet)(unsafe.Pointer(set)).BodyStates.Count = 0
		}
	}
	cnt2 = b3SnapR_I32(tls, r)
	elemSize2 = int32FromInt64(460)
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && int32FromUint8(b3SnapCheckCount(tls, r, cnt2, elemSize2, elemSize2)) == false1 {
		(*b3SnapReader)(unsafe.Pointer(r)).Ok = boolUint8(false1 != 0)
	}
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && cnt2 > 0 {
		if (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Capacity < cnt2 {
			oldSize2 = int32FromUint64(uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).JointSims.Capacity) * uint64(460))
			newSize2 = int32FromUint64(uint64FromInt32(cnt2) * uint64(460))
			(*b3SolverSet)(unsafe.Pointer(set)).JointSims.Data = b3GrowAlloc(tls, (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Data, oldSize2, newSize2)
			(*b3SolverSet)(unsafe.Pointer(set)).JointSims.Capacity = cnt2
		}
		(*b3SolverSet)(unsafe.Pointer(set)).JointSims.Count = cnt2
		b3SnapR_Bytes(tls, r, (*b3SolverSet)(unsafe.Pointer(set)).JointSims.Data, cnt2*elemSize2)
	} else {
		if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 {
			(*b3SolverSet)(unsafe.Pointer(set)).JointSims.Count = 0
		}
	}
	cnt3 = b3SnapR_I32(tls, r)
	elemSize3 = int32FromInt64(4)
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && int32FromUint8(b3SnapCheckCount(tls, r, cnt3, elemSize3, elemSize3)) == false1 {
		(*b3SnapReader)(unsafe.Pointer(r)).Ok = boolUint8(false1 != 0)
	}
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && cnt3 > 0 {
		if (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Capacity < cnt3 {
			oldSize3 = int32FromUint64(uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Capacity) * uint64(4))
			newSize3 = int32FromUint64(uint64FromInt32(cnt3) * uint64(4))
			(*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Data = b3GrowAlloc(tls, (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Data, oldSize3, newSize3)
			(*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Capacity = cnt3
		}
		(*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Count = cnt3
		b3SnapR_Bytes(tls, r, (*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Data, cnt3*elemSize3)
	} else {
		if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 {
			(*b3SolverSet)(unsafe.Pointer(set)).ContactIndices.Count = 0
		}
	}
	cnt4 = b3SnapR_I32(tls, r)
	elemSize4 = int32FromInt64(4)
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && int32FromUint8(b3SnapCheckCount(tls, r, cnt4, elemSize4, elemSize4)) == false1 {
		(*b3SnapReader)(unsafe.Pointer(r)).Ok = boolUint8(false1 != 0)
	}
	if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 && cnt4 > 0 {
		if (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Capacity < cnt4 {
			oldSize4 = int32FromUint64(uint64FromInt32((*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Capacity) * uint64(4))
			newSize4 = int32FromUint64(uint64FromInt32(cnt4) * uint64(4))
			(*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Data = b3GrowAlloc(tls, (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Data, oldSize4, newSize4)
			(*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Capacity = cnt4
		}
		(*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Count = cnt4
		b3SnapR_Bytes(tls, r, (*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Data, cnt4*elemSize4)
	} else {
		if (*b3SnapReader)(unsafe.Pointer(r)).Ok != 0 {
			(*b3SolverSet)(unsafe.Pointer(set)).IslandSims.Count = 0
		}
	}
}
