//go:build arm || (tinygo && wasm)

package b3

import "unsafe"

var _ unsafe.Pointer

type _BoneId1 = int32

type _BoneId = int32

type _Bone struct {
	BodyId         BodyId
	JointId        JointId
	AnchorId       BodyId
	AnchorJointId  JointId
	LocalFrameA    Transform
	LocalFrameB    Transform
	ReferenceFrame Transform
	JointType      JointType
	SwingLimit     float32
	TwistLimit     Vec2
	JointFriction  float32
	ParentIndex    int32
}

type _Human struct {
	Bones            [12]_Bone
	FilterJoints     [9]JointId
	FilterJointCount int32
	FrictionTorque   float32
	IsSpawned        uint8
}

type _RagdollGroup struct {
	Humans [2]_Human
}

type _FallingRagdollData struct {
	Groups      [4]_RagdollGroup
	GridMesh    uintptr
	TorusMesh   uintptr
	ColumnCount int32
	ColumnIndex int32
	StepCount   int32
	SleepStep   int32
	Hash        uint32
}

type _WavePileData struct {
	Bodies      [100]BodyId
	HeightField uintptr
	StepCount   int32
	SleepStep   int32
	Hash        uint32
}

type _QuerySpawnData struct {
	Bodies            [50]BodyId
	SpawnCount        int32
	QueryHitCount     int32
	QueryHash         uint32
	StepCount         int32
	SleepStep         int32
	Hash              uint32
	RayOrigin         Pos
	RayTranslation    Vec3
	RayPoint          Pos
	RayNormal         Vec3
	RayDidHit         uint8
	OverlapBounds     AABB
	OverlapCount      int32
	CastFraction      float32
	LastSpawnPosition Pos
}

type _FallingHingeData struct {
	BodyIds   uintptr
	BodyCount int32
	StepCount int32
	SleepStep int32
	Hash      uint32
}

func _CreateGroup1(tls *_Stack, data uintptr, worldId WorldId, rowIndex int32, columnIndex int32) {
	var colorize uint8
	var dampingRatio, frictionTorque, groupDistance, hertz, span float32
	var groupIndex, i int32
	var human uintptr
	var position Pos
	_, _, _, _, _, _, _, _, _, _ = colorize, dampingRatio, frictionTorque, groupDistance, groupIndex, hertz, human, i, position, span
	groupIndex = rowIndex*int32(_RAGDOLL_GRID_COUNT) + columnIndex
	span = float32(float32FromInt32(_RAGDOLL_GRID_COUNT) * float32FromFloat32(15))
	groupDistance = float32(float32FromFloat32(1)*span) / float32FromInt32(_RAGDOLL_GRID_COUNT)
	position.X = float32(-float32FromFloat32(0.5)*span) + float32(groupDistance*(float32(columnIndex)+float32FromFloat32(0.5)))
	position.Y = float32FromFloat32(15)
	position.Z = float32(-float32FromFloat32(0.5)*span) + float32(groupDistance*(float32(rowIndex)+float32FromFloat32(0.5)))
	frictionTorque = float32FromFloat32(5)
	hertz = float32FromFloat32(1)
	dampingRatio = float32FromFloat32(0.7)
	colorize = boolUint8(false1 != 0)
	i = 0
	for {
		if !(i < int32(_RAGDOLL_GROUP_SIZE)) {
			break
		}
		human = data + uintptr(groupIndex)*3528 + uintptr(i)*1764
		_CreateHuman(tls, human, worldId, position, frictionTorque, hertz, dampingRatio, groupIndex, uintptrFromInt32(0), colorize)
		position.X += float32FromFloat32(0.75)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _CreateFallingRagdolls(tls *_Stack, worldId WorldId) (r _FallingRagdollData) {
	bp := tls.Alloc(14368)
	defer tls.Free(14368)
	var body BodyId
	var halfMeshGridRows, i, j int32
	var meshGridCellWidth, span float32
	var _ /* bodyDef at bp+14144 */ BodyDef
	var _ /* data at bp+0 */ _FallingRagdollData
	var _ /* shapeDef at bp+14248 */ cShapeDef
	_, _, _, _, _, _ = body, halfMeshGridRows, i, j, meshGridCellWidth, span
	*(*_FallingRagdollData)(unsafe.Add(nil, bp)) = _FallingRagdollData{}
	halfMeshGridRows = int32(4)
	meshGridCellWidth = float32FromFloat32(15) / float32(float32FromFloat32(2)*float32(halfMeshGridRows))
	(*(*_FallingRagdollData)(unsafe.Add(nil, bp))).GridMesh = b3CreateGridMesh(tls, int32(2)*halfMeshGridRows, int32(2)*halfMeshGridRows, meshGridCellWidth, 0, boolUint8(true1 != 0))
	(*(*_FallingRagdollData)(unsafe.Add(nil, bp))).TorusMesh = b3CreateTorusMesh(tls, int32(16), int32(16), float32(float32FromFloat32(0.25)*float32FromFloat32(15)), float32FromFloat32(1))
	span = float32(float32FromFloat32(15) * float32FromInt32(_RAGDOLL_GRID_COUNT))
	*(*BodyDef)(unsafe.Add(nil, bp+14144)) = b3DefaultBodyDef(tls)
	*(*cShapeDef)(unsafe.Add(nil, bp+14248)) = b3DefaultShapeDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+14144))).Position.X = float32(-float32FromFloat32(0.5)*span) + float32(float32FromFloat32(0.5)*float32FromFloat32(15))
	i = 0
	for {
		if !(i < int32(_RAGDOLL_GRID_COUNT)) {
			break
		}
		(*(*BodyDef)(unsafe.Add(nil, bp+14144))).Position.Z = float32(-float32FromFloat32(0.5)*span) + float32(float32FromFloat32(0.5)*float32FromFloat32(15))
		j = 0
		for {
			if !(j < int32(_RAGDOLL_GRID_COUNT)) {
				break
			}
			body = b3CreateBody(tls, worldId, bp+14144)
			b3CreateMeshShape(tls, body, bp+14248, (*(*_FallingRagdollData)(unsafe.Add(nil, bp))).GridMesh, b3Vec3_one)
			b3CreateMeshShape(tls, body, bp+14248, (*(*_FallingRagdollData)(unsafe.Add(nil, bp))).TorusMesh, b3Vec3_one)
			_CreateGroup1(tls, bp, worldId, i, j)
			(*(*BodyDef)(unsafe.Add(nil, bp+14144))).Position.Z += float32FromFloat32(15)
			goto _2
		_2:
			;
			j = j + 1
		}
		(*(*BodyDef)(unsafe.Add(nil, bp+14144))).Position.X += float32FromFloat32(15)
		goto _1
	_1:
		;
		i = i + 1
	}
	return *(*_FallingRagdollData)(unsafe.Add(nil, bp))
}

func _UpdateFallingRagdolls(tls *_Stack, worldId WorldId, data uintptr) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var awakeCount, b, groupIndex, i, j, k int32
	var bodyEvents b3BodyEvents
	var bodyId BodyId
	var human uintptr
	var _ /* xf at bp+0 */ WorldTransform
	_, _, _, _, _, _, _, _, _ = awakeCount, b, bodyEvents, bodyId, groupIndex, human, i, j, k
	if (*_FallingRagdollData)(unsafe.Pointer(data)).Hash == uint32(0) {
		bodyEvents = b3World_GetBodyEvents(tls, worldId)
		if bodyEvents.MoveCount == 0 {
			awakeCount = b3World_GetAwakeBodyCount(tls, worldId)
			(*_FallingRagdollData)(unsafe.Pointer(data)).Hash = uint32(_B3_HASH_INIT)
			i = 0
			for {
				if !(i < int32(_RAGDOLL_GRID_COUNT)) {
					break
				}
				j = 0
				for {
					if !(j < int32(_RAGDOLL_GRID_COUNT)) {
						break
					}
					k = 0
					for {
						if !(k < int32(_RAGDOLL_GROUP_SIZE)) {
							break
						}
						groupIndex = i*int32(_RAGDOLL_GRID_COUNT) + j
						human = data + uintptr(groupIndex)*3528 + uintptr(k)*1764
						b = 0
						for {
							if !(b < int32(bone_count)) {
								break
							}
							bodyId = (*(*_Bone)(unsafe.Add(nil, human+uintptr(b)*140))).BodyId
							*(*WorldTransform)(unsafe.Add(nil, bp)) = b3Body_GetTransform(tls, bodyId)
							(*_FallingRagdollData)(unsafe.Pointer(data)).Hash = b3Hash(tls, (*_FallingRagdollData)(unsafe.Pointer(data)).Hash, bp, int32(28))
							goto _4
						_4:
							;
							b = b + 1
						}
						goto _3
					_3:
						;
						k = k + 1
					}
					goto _2
				_2:
					;
					j = j + 1
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			(*_FallingRagdollData)(unsafe.Pointer(data)).SleepStep = (*_FallingRagdollData)(unsafe.Pointer(data)).StepCount
		}
	}
	*(*int32)(unsafe.Add(nil, data+14128)) += int32(1)
	return boolUint8((*_FallingRagdollData)(unsafe.Pointer(data)).Hash != uint32(0))
}

func _DestroyFallingRagdolls(tls *_Stack, data uintptr) {
	b3DestroyMesh(tls, (*_FallingRagdollData)(unsafe.Pointer(data)).GridMesh)
	b3DestroyMesh(tls, (*_FallingRagdollData)(unsafe.Pointer(data)).TorusMesh)
	(*_FallingRagdollData)(unsafe.Pointer(data)).GridMesh = uintptrFromInt32(0)
	(*_FallingRagdollData)(unsafe.Pointer(data)).TorusMesh = uintptrFromInt32(0)
}

func _CreateWavePile(tls *_Stack, worldId WorldId) (r1 _WavePileData) {
	bp := tls.Alloc(2000)
	defer tls.Free(2000)
	var bodyId, groundId BodyId
	var cs2, cs3 CosSin
	var extent, r, spacing, sqrt1MinusU1, sqrtU1, u1, u2, u3, v11, v14, v16, v19, v4, v5, v6, v9 float32
	var fieldCount, i, index, j, layer, v12, v17, v7 int32
	var fieldScale, jitter, v, v21 Vec3
	var q, v38 Quat
	var rock uintptr
	var x uint32_t
	var _ /* bodyDef at bp+1776 */ BodyDef
	var _ /* bodyDef at bp+816 */ BodyDef
	var _ /* box at bp+1032 */ BoxHull
	var _ /* capsule at bp+1744 */ Capsule
	var _ /* data at bp+0 */ _WavePileData
	var _ /* shapeDef at bp+1880 */ cShapeDef
	var _ /* shapeDef at bp+920 */ cShapeDef
	var _ /* sphere at bp+1728 */ Sphere
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bodyId, cs2, cs3, extent, fieldCount, fieldScale, groundId, i, index, j, jitter, layer, q, r, rock, spacing, sqrt1MinusU1, sqrtU1, u1, u2, u3, v, x, v11, v12, v14, v16, v17, v19, v21, v38, v4, v5, v6, v7, v9
	*(*_WavePileData)(unsafe.Add(nil, bp)) = _WavePileData{}
	g_randomSeed = uint32(52977)
	// Height fields grow from a corner, offset the body to center the patch.
	fieldCount = int32(21)
	fieldScale = Vec3{
		X: float32FromFloat32(1),
		Y: float32FromFloat32(0.6),
		Z: float32FromFloat32(1),
	}
	(*(*_WavePileData)(unsafe.Add(nil, bp))).HeightField = b3CreateWave(tls, fieldCount, fieldCount, fieldScale, float32FromFloat32(0.08), float32FromFloat32(0.06), boolUint8(false1 != 0))
	extent = float32(fieldScale.X * float32(fieldCount-int32FromInt32(1)))
	*(*BodyDef)(unsafe.Add(nil, bp+816)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+816))).Position.X = float32(-float32FromFloat32(0.5) * extent)
	(*(*BodyDef)(unsafe.Add(nil, bp+816))).Position.Z = float32(-float32FromFloat32(0.5) * extent)
	groundId = b3CreateBody(tls, worldId, bp+816)
	*(*cShapeDef)(unsafe.Add(nil, bp+920)) = b3DefaultShapeDef(tls)
	b3CreateHeightFieldShape(tls, groundId, bp+920, (*(*_WavePileData)(unsafe.Add(nil, bp))).HeightField)
	rock = b3CreateRock(tls, float32FromFloat32(0.55))
	*(*BoxHull)(unsafe.Add(nil, bp+1032)) = b3MakeBoxHull(tls, float32FromFloat32(0.45), float32FromFloat32(0.3), float32FromFloat32(0.55))
	*(*Sphere)(unsafe.Add(nil, bp+1728)) = Sphere{
		Center: b3Vec3_zero,
		Radius: float32FromFloat32(0.5),
	}
	*(*Capsule)(unsafe.Add(nil, bp+1744)) = Capsule{
		Center1: Vec3{
			Y: -float32FromFloat32(0.3),
		},
		Center2: Vec3{
			Y: float32FromFloat32(0.3),
		},
		Radius: float32FromFloat32(0.35),
	}
	*(*BodyDef)(unsafe.Add(nil, bp+1776)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+1776))).Type1 = int32(b3_dynamicBody)
	// Rolling resistance so the pile sleeps quickly.
	*(*cShapeDef)(unsafe.Add(nil, bp+1880)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1880))).BaseMaterial.RollingResistance = float32FromFloat32(0.3)
	spacing = float32FromFloat32(1.7)
	index = 0
	layer = 0
	for {
		if !(layer < int32(_WAVE_PILE_LAYERS)) {
			break
		}
		i = 0
		for {
			if !(i < int32(_WAVE_PILE_GRID)) {
				break
			}
			j = 0
			for {
				if !(j < int32(_WAVE_PILE_GRID)) {
					break
				}
				v4 = -float32FromFloat32(0.3)
				v5 = float32FromFloat32(0.3)
				v6 = v4
				x = g_randomSeed
				x = x ^ x<<int32(13)
				x = x ^ x>>int32(17)
				x = x ^ x<<int32(5)
				g_randomSeed = x
				v7 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
				goto _8
			_8:
				r = float32(v7 & int32FromInt32(_RAND_LIMIT))
				r = r / float32FromInt32(_RAND_LIMIT)
				r = float32((v5-v6)*r) + v6
				v9 = r
				goto _10
			_10:
				v.X = v9
				v11 = v4
				x = g_randomSeed
				x = x ^ x<<int32(13)
				x = x ^ x>>int32(17)
				x = x ^ x<<int32(5)
				g_randomSeed = x
				v12 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
				goto _13
			_13:
				r = float32(v12 & int32FromInt32(_RAND_LIMIT))
				r = r / float32FromInt32(_RAND_LIMIT)
				r = float32((v5-v11)*r) + v11
				v14 = r
				goto _15
			_15:
				v.Y = v14
				v16 = v4
				x = g_randomSeed
				x = x ^ x<<int32(13)
				x = x ^ x>>int32(17)
				x = x ^ x<<int32(5)
				g_randomSeed = x
				v17 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
				goto _18
			_18:
				r = float32(v17 & int32FromInt32(_RAND_LIMIT))
				r = r / float32FromInt32(_RAND_LIMIT)
				r = float32((v5-v16)*r) + v16
				v19 = r
				goto _20
			_20:
				v.Z = v19
				v21 = v
				goto _22
			_22:
				jitter = v21
				(*(*BodyDef)(unsafe.Add(nil, bp+1776))).Position.X = float32(spacing*(float32(i)-float32(float32FromFloat32(0.5)*float32(int32FromInt32(_WAVE_PILE_GRID)-int32FromInt32(1))))) + jitter.X
				(*(*BodyDef)(unsafe.Add(nil, bp+1776))).Position.Y = float32FromFloat32(2.5) + float32(float32FromFloat32(1.6)*float32(layer)) + float32(float32FromFloat32(0.3)*jitter.Y)
				(*(*BodyDef)(unsafe.Add(nil, bp+1776))).Position.Z = float32(spacing*(float32(j)-float32(float32FromFloat32(0.5)*float32(int32FromInt32(_WAVE_PILE_GRID)-int32FromInt32(1))))) + jitter.Z
				v4 = float32FromFloat32(0)
				x = g_randomSeed
				x = x ^ x<<int32(13)
				x = x ^ x>>int32(17)
				x = x ^ x<<int32(5)
				g_randomSeed = x
				v7 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
				goto _25
			_25:
				r = float32(v7 & int32FromInt32(_RAND_LIMIT))
				r = r / float32FromInt32(_RAND_LIMIT)
				r = float32((float32FromFloat32(1)-v4)*r) + v4
				v5 = r
				goto _27
			_27:
				u1 = v5
				v6 = float32FromFloat32(0)
				x = g_randomSeed
				x = x ^ x<<int32(13)
				x = x ^ x>>int32(17)
				x = x ^ x<<int32(5)
				g_randomSeed = x
				v12 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
				goto _30
			_30:
				r = float32(v12 & int32FromInt32(_RAND_LIMIT))
				r = r / float32FromInt32(_RAND_LIMIT)
				r = float32((float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))-v6)*r) + v6
				v9 = r
				goto _32
			_32:
				u2 = v9
				v11 = float32FromFloat32(0)
				x = g_randomSeed
				x = x ^ x<<int32(13)
				x = x ^ x>>int32(17)
				x = x ^ x<<int32(5)
				g_randomSeed = x
				v17 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
				goto _35
			_35:
				r = float32(v17 & int32FromInt32(_RAND_LIMIT))
				r = r / float32FromInt32(_RAND_LIMIT)
				r = float32((float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))-v11)*r) + v11
				v14 = r
				goto _37
			_37:
				u3 = v14
				sqrt1MinusU1 = sqrtf(tls, float32FromFloat32(1)-u1)
				sqrtU1 = sqrtf(tls, u1)
				cs2 = b3ComputeCosSin(tls, u2)
				cs3 = b3ComputeCosSin(tls, u3)
				q.V.X = float32(sqrt1MinusU1 * cs2.Sine)
				q.V.Y = float32(sqrt1MinusU1 * cs2.Cosine)
				q.V.Z = float32(sqrtU1 * cs3.Sine)
				q.S = float32(sqrtU1 * cs3.Cosine)
				v38 = q
				goto _39
			_39:
				(*(*BodyDef)(unsafe.Add(nil, bp+1776))).Rotation = v38
				bodyId = b3CreateBody(tls, worldId, bp+1776)
				*(*BodyId)(unsafe.Add(nil, bp+uintptr(index)*8)) = bodyId
				switch index % int32FromInt32(4) {
				case 0:
					b3CreateSphereShape(tls, bodyId, bp+1880, bp+1728)
				case int32(1):
					b3CreateCapsuleShape(tls, bodyId, bp+1880, bp+1744)
				case int32(2):
					b3CreateHullShape(tls, bodyId, bp+1880, bp+1032)
				default:
					b3CreateHullShape(tls, bodyId, bp+1880, rock)
					break
				}
				index = index + int32(1)
				goto _3
			_3:
				;
				j = j + 1
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		goto _1
	_1:
		;
		layer = layer + 1
	}
	// The world keeps its own copy.
	b3DestroyHull(tls, rock)
	return *(*_WavePileData)(unsafe.Add(nil, bp))
}

func _UpdateWavePile(tls *_Stack, worldId WorldId, data uintptr) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i int32
	var _ /* xf at bp+0 */ WorldTransform
	_ = i
	if (*_WavePileData)(unsafe.Pointer(data)).Hash == uint32(0) {
		if b3World_GetAwakeBodyCount(tls, worldId) == 0 {
			(*_WavePileData)(unsafe.Pointer(data)).Hash = uint32(_B3_HASH_INIT)
			i = 0
			for {
				if !(i < int32(_WAVE_PILE_BODY_COUNT)) {
					break
				}
				*(*WorldTransform)(unsafe.Add(nil, bp)) = b3Body_GetTransform(tls, *(*BodyId)(unsafe.Add(nil, data+uintptr(i)*8)))
				(*_WavePileData)(unsafe.Pointer(data)).Hash = b3Hash(tls, (*_WavePileData)(unsafe.Pointer(data)).Hash, bp, int32(28))
				goto _1
			_1:
				;
				i = i + 1
			}
			(*_WavePileData)(unsafe.Pointer(data)).SleepStep = (*_WavePileData)(unsafe.Pointer(data)).StepCount
		}
	}
	*(*int32)(unsafe.Add(nil, data+804)) += int32(1)
	return boolUint8((*_WavePileData)(unsafe.Pointer(data)).Hash != uint32(0))
}

func _DestroyWavePile(tls *_Stack, data uintptr) {
	b3DestroyHeightField(tls, (*_WavePileData)(unsafe.Pointer(data)).HeightField)
	(*_WavePileData)(unsafe.Pointer(data)).HeightField = uintptrFromInt32(0)
}

type _QuerySpawnOverlapContext struct {
	Data  uintptr
	Count int32
}

func _QuerySpawnOverlapCallback(tls *_Stack, _shapeId ShapeId, context uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*ShapeId)(unsafe.Pointer(bp)) = _shapeId
	var overlap uintptr
	_ = overlap
	overlap = context
	*(*int32)(unsafe.Add(nil, overlap+4)) += int32(1)
	*(*int32)(unsafe.Add(nil, (*_QuerySpawnOverlapContext)(unsafe.Pointer(overlap)).Data+404)) += int32(1)
	(*_QuerySpawnData)(unsafe.Pointer((*_QuerySpawnOverlapContext)(unsafe.Pointer(overlap)).Data)).QueryHash = b3Hash(tls, (*_QuerySpawnData)(unsafe.Pointer((*_QuerySpawnOverlapContext)(unsafe.Pointer(overlap)).Data)).QueryHash, bp, int32(4))
	return boolUint8(true1 != 0)
}

func _QuerySpawnCastCallback(tls *_Stack, shapeId ShapeId, point Pos, normal Vec3, fraction float32, userMaterialId uint64, triangleIndex int32, childIndex int32, context uintptr) (r float32) {
	var closest uintptr
	_ = closest
	_ = shapeId
	_ = point
	_ = normal
	_ = userMaterialId
	_ = triangleIndex
	_ = childIndex
	closest = context
	*(*float32)(unsafe.Add(nil, closest)) = fraction
	return fraction
}

func _QuerySpawnOnce(tls *_Stack, worldId WorldId, data uintptr) {
	bp := tls.Alloc(1072)
	defer tls.Free(1072)
	var aabb AABB
	var bodyId BodyId
	var center, rayTranslation, v1, v2, v11, v21, v35, v38, v39 Vec3
	var cs2, cs21, cs3, cs31 CosSin
	var extent, r, size, sqrt1MinusU1, sqrt1MinusU11, sqrtU1, sqrtU11, u1, u11, u2, u21, u3, u31, v111, v13, v16, v20, v23, v25, v28, v3, v30, v33, v37, v6, v8 float32
	var filter QueryFilter
	var q, v113 Quat
	var rayOrigin, spawnPosition, v, v18, v45, v47 Pos
	var x uint32_t
	var v14, v211, v26, v31, v4, v9 int32
	var _ /* bodyDef at bp+104 */ BodyDef
	var _ /* box at bp+368 */ BoxHull
	var _ /* capsule at bp+336 */ Capsule
	var _ /* fraction at bp+72 */ float32
	var _ /* overlap at bp+64 */ _QuerySpawnOverlapContext
	var _ /* proxy at bp+88 */ cShapeProxy
	var _ /* proxyPoint at bp+76 */ Vec3
	var _ /* ray at bp+0 */ RayResult
	var _ /* shapeDef at bp+208 */ cShapeDef
	var _ /* sphere at bp+320 */ Sphere
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aabb, bodyId, center, cs2, cs21, cs3, cs31, extent, filter, q, r, rayOrigin, rayTranslation, size, spawnPosition, sqrt1MinusU1, sqrt1MinusU11, sqrtU1, sqrtU11, u1, u11, u2, u21, u3, u31, v, v1, v2, x, v11, v111, v113, v13, v14, v16, v18, v21, v20, v211, v23, v25, v26, v28, v3, v30, v31, v33, v35, v37, v38, v39, v4, v45, v47, v6, v8, v9
	filter = b3DefaultQueryFilter(tls)
	v11 = Vec3{
		X: -float32FromFloat32(12),
		Y: -float32FromFloat32(12),
		Z: -float32FromFloat32(12),
	}
	v21 = Vec3{
		X: float32FromFloat32(12),
		Y: float32FromFloat32(12),
		Z: float32FromFloat32(12),
	}
	v3 = v11.X
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v4 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _5
_5:
	r = float32(v4 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v21.X-v3)*r) + v3
	v6 = r
	goto _7
_7:
	v.X = v6
	v8 = v11.Y
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v9 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _10
_10:
	r = float32(v9 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v21.Y-v8)*r) + v8
	v111 = r
	goto _12
_12:
	v.Y = v111
	v13 = v11.Z
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v14 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _15
_15:
	r = float32(v14 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v21.Z-v13)*r) + v13
	v16 = r
	goto _17
_17:
	v.Z = v16
	v18 = v
	goto _19
_19:
	// Ray result decides the spawn position, a miss seeds the cloud near the origin.
	rayOrigin = v18
	v20 = float32FromFloat32(0)
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v211 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _22
_22:
	r = float32(v211 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((float32FromFloat32(1)-v20)*r) + v20
	v23 = r
	goto _24
_24:
	u1 = v23
	v25 = float32FromFloat32(0)
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v26 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _27
_27:
	r = float32(v26 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))-v25)*r) + v25
	v28 = r
	goto _29
_29:
	u2 = v28
	v30 = float32FromFloat32(0)
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v31 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _32
_32:
	r = float32(v31 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))-v30)*r) + v30
	v33 = r
	goto _34
_34:
	u3 = v33
	sqrt1MinusU1 = sqrtf(tls, float32FromFloat32(1)-u1)
	sqrtU1 = sqrtf(tls, u1)
	cs2 = b3ComputeCosSin(tls, u2)
	cs3 = b3ComputeCosSin(tls, u3)
	v2.X = float32(sqrt1MinusU1 * cs2.Sine)
	v2.Y = float32(sqrt1MinusU1 * cs2.Cosine)
	v2.Z = float32(sqrtU1 * cs3.Sine)
	v35 = v2
	goto _36
_36:
	v37 = float32FromFloat32(30)
	v38 = v35
	v39 = Vec3{
		X: float32(v37 * v38.X),
		Y: float32(v37 * v38.Y),
		Z: float32(v37 * v38.Z),
	}
	goto _40
_40:
	rayTranslation = v39
	*(*RayResult)(unsafe.Add(nil, bp)) = b3World_CastRayClosest(tls, worldId, rayOrigin, rayTranslation, filter)
	if (*(*RayResult)(unsafe.Add(nil, bp))).Hit != 0 {
		*(*int32)(unsafe.Add(nil, data+404)) += int32(1)
		(*_QuerySpawnData)(unsafe.Pointer(data)).QueryHash = b3Hash(tls, (*_QuerySpawnData)(unsafe.Pointer(data)).QueryHash, bp+40, int32(4))
		(*_QuerySpawnData)(unsafe.Pointer(data)).QueryHash = b3Hash(tls, (*_QuerySpawnData)(unsafe.Pointer(data)).QueryHash, bp+20, int32(12))
		v3 = float32FromFloat32(1.2)
		v11 = (*(*RayResult)(unsafe.Add(nil, bp))).Normal
		v21 = Vec3{
			X: float32(v3 * v11.X),
			Y: float32(v3 * v11.Y),
			Z: float32(v3 * v11.Z),
		}
		goto _44
	_44:
		v18 = (*(*RayResult)(unsafe.Add(nil, bp))).Point
		v35 = v21
		v45 = Pos{
			X: v18.X + v35.X,
			Y: v18.Y + v35.Y,
			Z: v18.Z + v35.Z,
		}
		goto _48
	_48:
		spawnPosition = v45
	} else {
		v11 = Vec3{
			X: -float32FromFloat32(6),
			Y: -float32FromFloat32(6),
			Z: -float32FromFloat32(6),
		}
		v21 = Vec3{
			X: float32FromFloat32(6),
			Y: float32FromFloat32(6),
			Z: float32FromFloat32(6),
		}
		v3 = v11.X
		x = g_randomSeed
		x = x ^ x<<int32(13)
		x = x ^ x>>int32(17)
		x = x ^ x<<int32(5)
		g_randomSeed = x
		v4 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
		goto _53
	_53:
		r = float32(v4 & int32FromInt32(_RAND_LIMIT))
		r = r / float32FromInt32(_RAND_LIMIT)
		r = float32((v21.X-v3)*r) + v3
		v6 = r
		goto _55
	_55:
		v.X = v6
		v8 = v11.Y
		x = g_randomSeed
		x = x ^ x<<int32(13)
		x = x ^ x>>int32(17)
		x = x ^ x<<int32(5)
		g_randomSeed = x
		v9 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
		goto _58
	_58:
		r = float32(v9 & int32FromInt32(_RAND_LIMIT))
		r = r / float32FromInt32(_RAND_LIMIT)
		r = float32((v21.Y-v8)*r) + v8
		v111 = r
		goto _60
	_60:
		v.Y = v111
		v13 = v11.Z
		x = g_randomSeed
		x = x ^ x<<int32(13)
		x = x ^ x>>int32(17)
		x = x ^ x<<int32(5)
		g_randomSeed = x
		v14 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
		goto _63
	_63:
		r = float32(v14 & int32FromInt32(_RAND_LIMIT))
		r = r / float32FromInt32(_RAND_LIMIT)
		r = float32((v21.Z-v13)*r) + v13
		v16 = r
		goto _65
	_65:
		v.Z = v16
		v18 = v
		goto _67
	_67:
		spawnPosition = v18
	}
	(*_QuerySpawnData)(unsafe.Pointer(data)).RayOrigin = rayOrigin
	(*_QuerySpawnData)(unsafe.Pointer(data)).RayTranslation = rayTranslation
	(*_QuerySpawnData)(unsafe.Pointer(data)).RayDidHit = (*(*RayResult)(unsafe.Add(nil, bp))).Hit
	if (*(*RayResult)(unsafe.Add(nil, bp))).Hit != 0 {
		v18 = (*(*RayResult)(unsafe.Add(nil, bp))).Point
	} else {
		v45 = rayOrigin
		v11 = rayTranslation
		v47 = Pos{
			X: v45.X + v11.X,
			Y: v45.Y + v11.Y,
			Z: v45.Z + v11.Z,
		}
		goto _72
	_72:
		v18 = v47
	}
	(*_QuerySpawnData)(unsafe.Pointer(data)).RayPoint = v18
	if (*(*RayResult)(unsafe.Add(nil, bp))).Hit != 0 {
		v11 = (*(*RayResult)(unsafe.Add(nil, bp))).Normal
	} else {
		v11 = b3Vec3_zero
	}
	(*_QuerySpawnData)(unsafe.Pointer(data)).RayNormal = v11
	v3 = -float32FromFloat32(10)
	v6 = float32FromFloat32(10)
	v8 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v4 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _78
_78:
	r = float32(v4 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v8)*r) + v8
	v111 = r
	goto _80
_80:
	v1.X = v111
	v13 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v9 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _83
_83:
	r = float32(v9 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v13)*r) + v13
	v16 = r
	goto _85
_85:
	v1.Y = v16
	v20 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v14 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _88
_88:
	r = float32(v14 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v20)*r) + v20
	v23 = r
	goto _90
_90:
	v1.Z = v23
	v11 = v1
	goto _92
_92:
	// Overlap count picks the shape type.
	center = v11
	v25 = float32FromFloat32(1)
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v211 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _95
_95:
	r = float32(v211 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((float32FromFloat32(4)-v25)*r) + v25
	v28 = r
	goto _97
_97:
	extent = v28
	aabb.LowerBound = Vec3{
		X: center.X - extent,
		Y: center.Y - extent,
		Z: center.Z - extent,
	}
	aabb.UpperBound = Vec3{
		X: center.X + extent,
		Y: center.Y + extent,
		Z: center.Z + extent,
	}
	*(*_QuerySpawnOverlapContext)(unsafe.Add(nil, bp+64)) = _QuerySpawnOverlapContext{
		Data: data,
	}
	b3World_OverlapAABB(tls, worldId, aabb, filter, __ccgo_fp(_QuerySpawnOverlapCallback), bp+64)
	(*_QuerySpawnData)(unsafe.Pointer(data)).OverlapBounds = aabb
	(*_QuerySpawnData)(unsafe.Pointer(data)).OverlapCount = (*(*_QuerySpawnOverlapContext)(unsafe.Add(nil, bp+64))).Count
	// Sphere cast fraction sets the spawn size.
	*(*float32)(unsafe.Add(nil, bp+72)) = float32FromFloat32(1)
	*(*Vec3)(unsafe.Add(nil, bp+76)) = b3Vec3_zero
	*(*cShapeProxy)(unsafe.Add(nil, bp+88)) = cShapeProxy{
		Points: bp + 76,
		Count:  int32(1),
		Radius: float32FromFloat32(0.5),
	}
	b3World_CastShape(tls, worldId, rayOrigin, bp+88, rayTranslation, filter, __ccgo_fp(_QuerySpawnCastCallback), bp+72)
	if *(*float32)(unsafe.Add(nil, bp+72)) < float32FromFloat32(1) {
		*(*int32)(unsafe.Add(nil, data+404)) += int32(1)
		(*_QuerySpawnData)(unsafe.Pointer(data)).QueryHash = b3Hash(tls, (*_QuerySpawnData)(unsafe.Pointer(data)).QueryHash, bp+72, int32(4))
	}
	(*_QuerySpawnData)(unsafe.Pointer(data)).CastFraction = *(*float32)(unsafe.Add(nil, bp+72))
	size = float32FromFloat32(0.3) + float32(float32FromFloat32(0.2)**(*float32)(unsafe.Add(nil, bp+72)))
	// Damping guarantees everything comes to rest.
	*(*BodyDef)(unsafe.Add(nil, bp+104)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+104))).Type1 = int32(b3_dynamicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp+104))).Position = spawnPosition
	v3 = float32FromFloat32(0)
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v4 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _100
_100:
	r = float32(v4 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((float32FromFloat32(1)-v3)*r) + v3
	v6 = r
	goto _102
_102:
	u11 = v6
	v8 = float32FromFloat32(0)
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v9 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _105
_105:
	r = float32(v9 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))-v8)*r) + v8
	v111 = r
	goto _107
_107:
	u21 = v111
	v13 = float32FromFloat32(0)
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v14 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _110
_110:
	r = float32(v14 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))-v13)*r) + v13
	v16 = r
	goto _112
_112:
	u31 = v16
	sqrt1MinusU11 = sqrtf(tls, float32FromFloat32(1)-u11)
	sqrtU11 = sqrtf(tls, u11)
	cs21 = b3ComputeCosSin(tls, u21)
	cs31 = b3ComputeCosSin(tls, u31)
	q.V.X = float32(sqrt1MinusU11 * cs21.Sine)
	q.V.Y = float32(sqrt1MinusU11 * cs21.Cosine)
	q.V.Z = float32(sqrtU11 * cs31.Sine)
	q.S = float32(sqrtU11 * cs31.Cosine)
	v113 = q
	goto _114
_114:
	(*(*BodyDef)(unsafe.Add(nil, bp+104))).Rotation = v113
	v3 = -float32FromFloat32(0.2)
	v6 = float32FromFloat32(0.2)
	v8 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v4 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _119
_119:
	r = float32(v4 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v8)*r) + v8
	v111 = r
	goto _121
_121:
	v1.X = v111
	v13 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v9 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _124
_124:
	r = float32(v9 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v13)*r) + v13
	v16 = r
	goto _126
_126:
	v1.Y = v16
	v20 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v14 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _129
_129:
	r = float32(v14 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v20)*r) + v20
	v23 = r
	goto _131
_131:
	v1.Z = v23
	v11 = v1
	goto _133
_133:
	(*(*BodyDef)(unsafe.Add(nil, bp+104))).LinearVelocity = v11
	v3 = -float32FromFloat32(0.5)
	v6 = float32FromFloat32(0.5)
	v8 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v4 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _138
_138:
	r = float32(v4 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v8)*r) + v8
	v111 = r
	goto _140
_140:
	v1.X = v111
	v13 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v9 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _143
_143:
	r = float32(v9 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v13)*r) + v13
	v16 = r
	goto _145
_145:
	v1.Y = v16
	v20 = v3
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v14 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _148
_148:
	r = float32(v14 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v6-v20)*r) + v20
	v23 = r
	goto _150
_150:
	v1.Z = v23
	v11 = v1
	goto _152
_152:
	(*(*BodyDef)(unsafe.Add(nil, bp+104))).AngularVelocity = v11
	(*(*BodyDef)(unsafe.Add(nil, bp+104))).LinearDamping = float32FromFloat32(1)
	(*(*BodyDef)(unsafe.Add(nil, bp+104))).AngularDamping = float32FromFloat32(1)
	bodyId = b3CreateBody(tls, worldId, bp+104)
	*(*cShapeDef)(unsafe.Add(nil, bp+208)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+208))).BaseMaterial.RollingResistance = float32FromFloat32(0.2)
	switch ((*_QuerySpawnData)(unsafe.Pointer(data)).SpawnCount + (*(*_QuerySpawnOverlapContext)(unsafe.Add(nil, bp+64))).Count) % int32FromInt32(3) {
	case 0:
		*(*Sphere)(unsafe.Add(nil, bp+320)) = Sphere{
			Center: b3Vec3_zero,
			Radius: size,
		}
		b3CreateSphereShape(tls, bodyId, bp+208, bp+320)
	case int32(1):
		*(*Capsule)(unsafe.Add(nil, bp+336)) = Capsule{
			Center1: Vec3{
				Y: -size,
			},
			Center2: Vec3{
				Y: size,
			},
			Radius: float32(float32FromFloat32(0.7) * size),
		}
		b3CreateCapsuleShape(tls, bodyId, bp+208, bp+336)
	default:
		*(*BoxHull)(unsafe.Add(nil, bp+368)) = b3MakeBoxHull(tls, size, float32(float32FromFloat32(0.7)*size), float32(float32FromFloat32(0.5)*size))
		b3CreateHullShape(tls, bodyId, bp+208, bp+368)
		break
	}
	*(*BodyId)(unsafe.Add(nil, data+uintptr((*_QuerySpawnData)(unsafe.Pointer(data)).SpawnCount)*8)) = bodyId
	*(*int32)(unsafe.Add(nil, data+400)) += int32(1)
	(*_QuerySpawnData)(unsafe.Pointer(data)).LastSpawnPosition = spawnPosition
}

func _CreateQuerySpawn(tls *_Stack, worldId WorldId) (r _QuerySpawnData) {
	var data _QuerySpawnData
	_ = data
	data = _QuerySpawnData{}
	g_randomSeed = uint32(71689)
	// Empty space, motion comes only from spawn velocities and overlap pushes.
	b3World_SetGravity(tls, worldId, b3Vec3_zero)
	return data
}

func _UpdateQuerySpawn(tls *_Stack, worldId WorldId, data uintptr) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i int32
	var _ /* xf at bp+0 */ WorldTransform
	_ = i
	if (*_QuerySpawnData)(unsafe.Pointer(data)).SpawnCount < int32(_QUERY_SPAWN_COUNT) {
		_QuerySpawnOnce(tls, worldId, data)
	} else {
		if (*_QuerySpawnData)(unsafe.Pointer(data)).Hash == uint32(0) && b3World_GetAwakeBodyCount(tls, worldId) == 0 {
			(*_QuerySpawnData)(unsafe.Pointer(data)).Hash = uint32(_B3_HASH_INIT)
			i = 0
			for {
				if !(i < int32(_QUERY_SPAWN_COUNT)) {
					break
				}
				*(*WorldTransform)(unsafe.Add(nil, bp)) = b3Body_GetTransform(tls, *(*BodyId)(unsafe.Add(nil, data+uintptr(i)*8)))
				(*_QuerySpawnData)(unsafe.Pointer(data)).Hash = b3Hash(tls, (*_QuerySpawnData)(unsafe.Pointer(data)).Hash, bp, int32(28))
				goto _1
			_1:
				;
				i = i + 1
			}
			(*_QuerySpawnData)(unsafe.Pointer(data)).SleepStep = (*_QuerySpawnData)(unsafe.Pointer(data)).StepCount
		}
	}
	*(*int32)(unsafe.Add(nil, data+412)) += int32(1)
	return boolUint8((*_QuerySpawnData)(unsafe.Pointer(data)).Hash != uint32(0))
}

func _DestroyQuerySpawn(tls *_Stack, data uintptr) {
	_ = data
}

func _CreateFallingHinges(tls *_Stack, worldId WorldId) (r _FallingHingeData) {
	bp := tls.Alloc(1984)
	defer tls.Free(1984)
	var aa, angle, dx, h, offset, x, xBase, v12, v13, v15, v3, v8 float32
	var bodyCount, bodyIndex, columnCount, i, j, rowCount int32
	var bodyId, groundId, prevBodyId BodyId
	var bodyIds uintptr
	var cs CosSin
	var data _FallingHingeData
	var q, v17 Quat
	var v10 uint8
	var v16 bool
	var v4, v5, v6, v7 Vec3
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+1880 */ BodyDef
	var _ /* box at bp+104 */ BoxHull
	var _ /* box at bp+912 */ BoxHull
	var _ /* jointDef at bp+1720 */ RevoluteJointDef
	var _ /* shapeDef at bp+1608 */ cShapeDef
	var _ /* shapeDef at bp+800 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aa, angle, bodyCount, bodyId, bodyIds, bodyIndex, columnCount, cs, data, dx, groundId, h, i, j, offset, prevBodyId, q, rowCount, x, xBase, v10, v12, v13, v15, v16, v17, v3, v4, v5, v6, v7, v8
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
		Y: -float32FromFloat32(1),
	}
	groundId = b3CreateBody(tls, worldId, bp)
	*(*BoxHull)(unsafe.Add(nil, bp+104)) = b3MakeBoxHull(tls, float32FromFloat32(40), float32FromFloat32(1), float32FromFloat32(40))
	*(*cShapeDef)(unsafe.Add(nil, bp+800)) = b3DefaultShapeDef(tls)
	b3CreateHullShape(tls, groundId, bp+800, bp+104)
	columnCount = int32(4)
	rowCount = int32(20)
	bodyCount = rowCount * columnCount
	bodyIds = calloc(tls, uint32FromInt32(bodyCount), uint32(8))
	h = float32FromFloat32(0.25)
	*(*BoxHull)(unsafe.Add(nil, bp+912)) = b3MakeBoxHull(tls, h, h, h)
	*(*cShapeDef)(unsafe.Add(nil, bp+1608)) = b3DefaultShapeDef(tls)
	*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720)) = b3DefaultRevoluteJointDef(tls)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).EnableLimit = boolUint8(true1 != 0)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).LowerAngle = float32(-float32FromFloat32(0.1) * float32FromFloat32(3.14159265359))
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).UpperAngle = float32(float32FromFloat32(0.2) * float32FromFloat32(3.14159265359))
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).EnableSpring = boolUint8(true1 != 0)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Hertz = float32FromFloat32(1)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).DampingRatio = float32FromFloat32(1)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).EnableMotor = boolUint8(true1 != 0)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).MaxMotorTorque = float32FromFloat32(0.25)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Base.LocalFrameA.P = Vec3{
		X: -h,
		Y: h,
	}
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Base.LocalFrameB.P = Vec3{
		X: -h,
		Y: -h,
	}
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Base.ConstraintHertz = float32FromFloat32(60)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Base.ConstraintDampingRatio = float32FromFloat32(0)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Base.DrawScale = float32FromFloat32(0.5)
	bodyIndex = 0
	offset = float32(float32FromFloat32(0.4) * h)
	dx = float32(float32FromFloat32(10) * h)
	xBase = float32(float32(-float32FromFloat32(0.5)*dx) * (float32(columnCount) - float32FromFloat32(1)))
	j = 0
	for {
		if !(j < columnCount) {
			break
		}
		x = xBase + float32(float32(j)*dx)
		prevBodyId = b3_nullBodyId
		i = 0
		for {
			if !(i < rowCount) {
				break
			}
			*(*BodyDef)(unsafe.Add(nil, bp+1880)) = b3DefaultBodyDef(tls)
			(*(*BodyDef)(unsafe.Add(nil, bp+1880))).Type1 = int32(b3_dynamicBody)
			(*(*BodyDef)(unsafe.Add(nil, bp+1880))).Position.X = x + float32(offset*float32(i))
			(*(*BodyDef)(unsafe.Add(nil, bp+1880))).Position.Y = h + float32(float32(float32FromFloat32(2)*h)*float32(i))
			if i&int32(1) == 0 {
				v3 = -float32FromFloat32(0.1)
			} else {
				v3 = float32FromFloat32(0.1)
			}
			// this tests the deterministic cosine and sine functions
			angle = v3
			v4 = b3Vec3_axisZ
			v5 = v4
			v6 = v5
			v7 = v5
			v8 = float32(v6.X*v7.X) + float32(v6.Y*v7.Y) + float32(v6.Z*v7.Z)
			goto _9
		_9:
			aa = v8
			v12 = float32FromFloat32(1) - aa
			if v12 < float32FromInt32(0) {
				v15 = -v12
			} else {
				v15 = v12
			}
			v13 = v15
			goto _14
		_14:
			v10 = boolUint8(v13 < float32(float32FromFloat32(100)*float32FromFloat32(1.1920928955078125e-07)))
			goto _11
		_11:
			;
			if v16 = !!(v10 != 0); !v16 {
				b3InternalAssert(tls, __ccgo_ts+43103, __ccgo_ts+6108, int32FromInt32(561))
			}
			_ = v16 || bool(int32FromInt32(0) != 0)
			cs = b3ComputeCosSin(tls, float32(float32FromFloat32(0.5)*angle))
			q = Quat{
				V: Vec3{
					X: float32(cs.Sine * v4.X),
					Y: float32(cs.Sine * v4.Y),
					Z: float32(cs.Sine * v4.Z),
				},
				S: cs.Cosine,
			}
			v17 = q
			goto _18
		_18:
			(*(*BodyDef)(unsafe.Add(nil, bp+1880))).Rotation = v17
			bodyId = b3CreateBody(tls, worldId, bp+1880)
			if i&int32(1) == 0 {
				prevBodyId = bodyId
			} else {
				(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Base.BodyIdA = prevBodyId
				(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1720))).Base.BodyIdB = bodyId
				b3CreateRevoluteJoint(tls, worldId, bp+1720)
				prevBodyId = b3_nullBodyId
			}
			b3CreateHullShape(tls, bodyId, bp+1608, bp+912)
			*(*BodyId)(unsafe.Add(nil, bodyIds+uintptr(bodyIndex)*8)) = bodyId
			bodyIndex = bodyIndex + int32(1)
			goto _2
		_2:
			;
			i = i + 1
		}
		goto _1
	_1:
		;
		j = j + 1
	}
	data = _FallingHingeData{
		BodyIds:   bodyIds,
		BodyCount: bodyCount,
		SleepStep: -int32(1),
	}
	return data
}

func _UpdateFallingHinges(tls *_Stack, worldId WorldId, data uintptr) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bodyEvents b3BodyEvents
	var i int32
	var _ /* transform at bp+0 */ WorldTransform
	_, _ = bodyEvents, i
	if (*_FallingHingeData)(unsafe.Pointer(data)).Hash == uint32(0) {
		bodyEvents = b3World_GetBodyEvents(tls, worldId)
		if bodyEvents.MoveCount == 0 {
			(*_FallingHingeData)(unsafe.Pointer(data)).Hash = uint32(_B3_HASH_INIT)
			i = 0
			for {
				if !(i < (*_FallingHingeData)(unsafe.Pointer(data)).BodyCount) {
					break
				}
				*(*WorldTransform)(unsafe.Add(nil, bp)) = b3Body_GetTransform(tls, *(*BodyId)(unsafe.Add(nil, (*_FallingHingeData)(unsafe.Pointer(data)).BodyIds+uintptr(i)*8)))
				(*_FallingHingeData)(unsafe.Pointer(data)).Hash = b3Hash(tls, (*_FallingHingeData)(unsafe.Pointer(data)).Hash, bp, int32(28))
				goto _1
			_1:
				;
				i = i + 1
			}
			(*_FallingHingeData)(unsafe.Pointer(data)).SleepStep = (*_FallingHingeData)(unsafe.Pointer(data)).StepCount
		}
	}
	*(*int32)(unsafe.Add(nil, data+8)) += int32(1)
	return boolUint8((*_FallingHingeData)(unsafe.Pointer(data)).Hash != uint32(0))
}

func _DestroyFallingHinges(tls *_Stack, data uintptr) {
	free(tls, (*_FallingHingeData)(unsafe.Pointer(data)).BodyIds)
	(*_FallingHingeData)(unsafe.Pointer(data)).BodyIds = uintptrFromInt32(0)
}

func _CreateHuman(tls *_Stack, human uintptr, worldId WorldId, position Pos, frictionTorque float32, hertz float32, dampingRatio float32, groupIndex int32, userData uintptr, colorize uint8) {
	bp := tls.Alloc(1072)
	defer tls.Free(1072)
	var bodyIdA, bodyIdB BodyId
	var bone, bone1, bone10, bone11, bone12, bone2, bone3, bone4, bone5, bone6, bone7, bone8, bone9, parent, v79 uintptr
	var defaultDensity, lengthSq, s, v67 float32
	var i, i1, i2, v7 int32
	var pantColor, shirtColor, skinColor b3HexColor1
	var qn, v64, v65, v66, v69 Quat
	var skinColors [4]b3HexColor1
	var v3, v5 Pos
	var v4 Vec3
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* capsule at bp+216 */ Capsule
	var _ /* capsule at bp+244 */ Capsule
	var _ /* capsule at bp+272 */ Capsule
	var _ /* capsule at bp+328 */ Capsule
	var _ /* capsule at bp+412 */ Capsule
	var _ /* capsule at bp+496 */ Capsule
	var _ /* capsule at bp+524 */ Capsule
	var _ /* capsule at bp+552 */ Capsule
	var _ /* capsule at bp+580 */ Capsule
	var _ /* filterDef at bp+952 */ FilterJointDef
	var _ /* foot at bp+384 */ Capsule
	var _ /* foot at bp+468 */ Capsule
	var _ /* head at bp+300 */ Capsule
	var _ /* jointDef at bp+608 */ RevoluteJointDef
	var _ /* jointDef at bp+768 */ SphericalJointDef
	var _ /* shapeDef at bp+104 */ cShapeDef
	var _ /* shin at bp+356 */ Capsule
	var _ /* shin at bp+440 */ Capsule
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bodyIdA, bodyIdB, bone, bone1, bone10, bone11, bone12, bone2, bone3, bone4, bone5, bone6, bone7, bone8, bone9, defaultDensity, i, i1, i2, lengthSq, pantColor, parent, qn, s, shirtColor, skinColor, skinColors, v3, v4, v5, v64, v65, v66, v67, v69, v7, v79
	i = 0
	for {
		if !(i < int32(bone_count)) {
			break
		}
		(*(*_Bone)(unsafe.Add(nil, human+uintptr(i)*140))).BodyId = b3_nullBodyId
		(*(*_Bone)(unsafe.Add(nil, human+uintptr(i)*140))).AnchorId = b3_nullBodyId
		(*(*_Bone)(unsafe.Add(nil, human+uintptr(i)*140))).JointId = b3_nullJointId
		(*(*_Bone)(unsafe.Add(nil, human+uintptr(i)*140))).JointFriction = float32FromFloat32(1)
		(*(*_Bone)(unsafe.Add(nil, human+uintptr(i)*140))).ParentIndex = -int32(1)
		goto _1
	_1:
		;
		i = i + 1
	}
	i1 = 0
	for {
		if !(i1 < int32(_FILTER_JOINT_COUNT)) {
			break
		}
		*(*JointId)(unsafe.Add(nil, human+1680+uintptr(i1)*8)) = b3_nullJointId
		goto _2
	_2:
		;
		i1 = i1 + 1
	}
	(*_Human)(unsafe.Pointer(human)).FrictionTorque = frictionTorque
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Type1 = int32(b3_dynamicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp))).UserData = uint64(uint32(userData))
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	defaultDensity = (*(*cShapeDef)(unsafe.Add(nil, bp+104))).Density
	shirtColor = int32(b3_colorMediumTurquoise)
	pantColor = int32(b3_colorDodgerBlue)
	skinColors = [4]b3HexColor1{
		0: int32(b3_colorNavajoWhite),
		1: int32(b3_colorLightYellow),
		2: int32(b3_colorPeru),
		3: int32(b3_colorTan),
	}
	skinColor = skinColors[groupIndex%int32(4)]
	bone = human + uintptr(bone_pelvis)*140
	(*_Bone)(unsafe.Pointer(bone)).ParentIndex = -int32(1)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43126
	(*_Bone)(unsafe.Pointer(bone)).ReferenceFrame = Transform{
		P: Vec3{
			Y: float32FromFloat32(0.996219),
			Z: -float32FromFloat32(0.023868),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(1),
			},
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _6
_6:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = pantColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.6)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+216)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.04),
			Y: float32FromFloat32(1e-06),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.04),
			Y: -float32FromFloat32(1e-06),
		},
		Radius: float32FromFloat32(0.15),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone)).BodyId, bp+104, bp+216)
	bone1 = human + uintptr(bone_spine_01)*140
	(*_Bone)(unsafe.Pointer(bone1)).ParentIndex = int32(bone_pelvis)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43133
	(*_Bone)(unsafe.Pointer(bone1)).ReferenceFrame = Transform{
		P: Vec3{
			Y: float32FromFloat32(1.017288),
			Z: -float32FromFloat32(0.024882),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(1),
			},
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone1)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone1)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _11
_11:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone1)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = -groupIndex
	if colorize != 0 {
		v7 = shirtColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.5)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+244)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.029876),
			Y: -float32FromFloat32(0.146581),
			Z: float32FromFloat32(0.00626),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.029876),
			Y: -float32FromFloat32(0.146574),
			Z: float32FromFloat32(0.00626),
		},
		Radius: float32FromFloat32(0.145663),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone1)).BodyId, bp+104, bp+244)
	(*_Bone)(unsafe.Pointer(bone1)).JointType = int32(b3_sphericalJoint)
	(*_Bone)(unsafe.Pointer(bone1)).LocalFrameA = Transform{
		P: Vec3{
			Y: -float32FromFloat32(0.021069),
			Z: float32FromFloat32(0.001014),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.642737),
			},
			S: -float32FromFloat32(0.766087),
		},
	}
	(*_Bone)(unsafe.Pointer(bone1)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.707107),
			},
			S: -float32FromFloat32(0.707107),
		},
	}
	(*_Bone)(unsafe.Pointer(bone1)).SwingLimit = float32(float32FromFloat32(35) * float32FromFloat32(0.01745329251))
	(*_Bone)(unsafe.Pointer(bone1)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(17.5) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(17.5) * float32FromFloat32(0.01745329251)),
	}
	bone2 = human + uintptr(bone_spine_03)*140
	(*_Bone)(unsafe.Pointer(bone2)).ParentIndex = int32(bone_spine_01)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43142
	(*_Bone)(unsafe.Pointer(bone2)).ReferenceFrame = Transform{
		P: Vec3{
			Y: float32FromFloat32(1.267766),
			Z: -float32FromFloat32(0.02232),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(1),
			},
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone2)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone2)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _16
_16:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone2)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = shirtColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.5)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+272)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.063996),
			Y: -float32FromFloat32(0.117434),
			Z: -float32FromFloat32(0.040199),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.063996),
			Y: -float32FromFloat32(0.117432),
			Z: -float32FromFloat32(0.040199),
		},
		Radius: float32FromFloat32(0.165004),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone2)).BodyId, bp+104, bp+272)
	(*_Bone)(unsafe.Pointer(bone2)).JointType = int32(b3_sphericalJoint)
	(*_Bone)(unsafe.Pointer(bone2)).LocalFrameA = Transform{
		P: Vec3{
			Y: -float32FromFloat32(0.250478),
			Z: -float32FromFloat32(0.002562),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.642766),
			},
			S: -float32FromFloat32(0.766063),
		},
	}
	(*_Bone)(unsafe.Pointer(bone2)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.707107),
			},
			S: -float32FromFloat32(0.707107),
		},
	}
	(*_Bone)(unsafe.Pointer(bone2)).SwingLimit = float32(float32FromFloat32(35) * float32FromFloat32(0.01745329251))
	(*_Bone)(unsafe.Pointer(bone2)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(17.5) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(17.5) * float32FromFloat32(0.01745329251)),
	}
	bone3 = human + uintptr(bone_neck)*140
	(*_Bone)(unsafe.Pointer(bone3)).ParentIndex = int32(bone_spine_03)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43151
	(*_Bone)(unsafe.Pointer(bone3)).ReferenceFrame = Transform{
		P: Vec3{
			Y: float32FromFloat32(1.498783),
			Z: float32FromFloat32(0.024462),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.987879),
			},
			S: float32FromFloat32(0.155228),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone3)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone3)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _21
_21:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone3)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = skinColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.2)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.05)
	*(*Capsule)(unsafe.Add(nil, bp+300)) = Capsule{
		Center1: Vec3{
			Y: -float32FromFloat32(0.21234),
		},
		Center2: Vec3{
			Y: -float32FromFloat32(0.08734),
		},
		Radius: float32FromFloat32(0.11),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone3)).BodyId, bp+104, bp+300)
	(*_Bone)(unsafe.Pointer(bone3)).JointType = int32(b3_sphericalJoint)
	(*_Bone)(unsafe.Pointer(bone3)).LocalFrameA = Transform{
		P: Vec3{
			Y: -float32FromFloat32(0.231017),
			Z: -float32FromFloat32(0.046781),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.516157),
				Y: -float32FromFloat32(2e-06),
				Z: float32FromFloat32(3e-06),
			},
			S: -float32FromFloat32(0.856494),
		},
	}
	(*_Bone)(unsafe.Pointer(bone3)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.707108),
				Y: -float32FromFloat32(2e-06),
				Z: float32FromFloat32(2e-06),
			},
			S: -float32FromFloat32(0.707106),
		},
	}
	(*_Bone)(unsafe.Pointer(bone3)).SwingLimit = float32(float32FromFloat32(30) * float32FromFloat32(0.01745329251))
	(*_Bone)(unsafe.Pointer(bone3)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(17.5) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(17.5) * float32FromFloat32(0.01745329251)),
	}
	bone4 = human + uintptr(bone_thigh_l)*140
	(*_Bone)(unsafe.Pointer(bone4)).ParentIndex = int32(bone_pelvis)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43159
	(*_Bone)(unsafe.Pointer(bone4)).ReferenceFrame = Transform{
		P: Vec3{
			X: float32FromFloat32(0.092175),
			Y: float32FromFloat32(0.971562),
			Z: -float32FromFloat32(0.011177),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.471412),
				Y: float32FromFloat32(0.52951),
				Z: -float32FromFloat32(0.499888),
			},
			S: -float32FromFloat32(0.497495),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone4)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone4)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _26
_26:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone4)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = -groupIndex
	if colorize != 0 {
		v7 = pantColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.6)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+328)) = Capsule{
		Center1: Vec3{
			X: -float32FromFloat32(0.047269),
			Y: float32FromFloat32(1e-06),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.379769),
			Y: float32FromFloat32(5e-06),
		},
		Radius: float32FromFloat32(0.091539),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone4)).BodyId, bp+104, bp+328)
	(*_Bone)(unsafe.Pointer(bone4)).JointType = int32(b3_sphericalJoint)
	(*_Bone)(unsafe.Pointer(bone4)).LocalFrameA = Transform{
		P: Vec3{
			X: float32FromFloat32(0.092175),
			Y: float32FromFloat32(0.024656),
			Z: -float32FromFloat32(0.012691),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.460186),
				Y: -float32FromFloat32(0.365368),
				Z: -float32FromFloat32(0.637662),
			},
			S: float32FromFloat32(0.498118),
		},
	}
	(*_Bone)(unsafe.Pointer(bone4)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.499997),
				Y: -float32FromFloat32(0.500003),
				Z: float32FromFloat32(0.500002),
			},
			S: float32FromFloat32(0.499998),
		},
	}
	(*_Bone)(unsafe.Pointer(bone4)).SwingLimit = float32(float32FromFloat32(30) * float32FromFloat32(0.01745329251))
	(*_Bone)(unsafe.Pointer(bone4)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(10) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(10) * float32FromFloat32(0.01745329251)),
	}
	bone5 = human + uintptr(bone_calf_l)*140
	(*_Bone)(unsafe.Pointer(bone5)).ParentIndex = int32(bone_thigh_l)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43167
	(*_Bone)(unsafe.Pointer(bone5)).ReferenceFrame = Transform{
		P: Vec3{
			X: float32FromFloat32(0.11872),
			Y: float32FromFloat32(0.534541),
			Z: -float32FromFloat32(0.035362),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.521188),
				Y: float32FromFloat32(0.480597),
				Z: -float32FromFloat32(0.54638),
			},
			S: -float32FromFloat32(0.445935),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone5)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone5)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _31
_31:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone5)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = pantColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.1)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0)
	*(*Capsule)(unsafe.Add(nil, bp+356)) = Capsule{
		Center1: Vec3{
			X: -float32FromFloat32(0.445),
			Y: float32FromFloat32(1e-06),
		},
		Center2: Vec3{
			X: float32FromFloat32(0.005),
			Y: -float32FromFloat32(1e-06),
		},
		Radius: float32FromFloat32(0.08),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone5)).BodyId, bp+104, bp+356)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Density = float32(float32FromFloat32(0.5) * defaultDensity)
	*(*Capsule)(unsafe.Add(nil, bp+384)) = Capsule{
		Center1: Vec3{
			X: -float32FromFloat32(0.456371),
			Y: float32FromFloat32(0.129321),
			Z: float32FromFloat32(1.3e-05),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.359977),
			Y: float32FromFloat32(0.014394),
			Z: float32FromFloat32(1.3e-05),
		},
		Radius: float32FromFloat32(0.07),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone5)).BodyId, bp+104, bp+384)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Density = defaultDensity
	(*_Bone)(unsafe.Pointer(bone5)).JointType = int32(b3_revoluteJoint)
	(*_Bone)(unsafe.Pointer(bone5)).LocalFrameA = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.438494),
			Y: -float32FromFloat32(0.000175),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.344866),
				Y: -float32FromFloat32(0.938652),
				Z: float32FromFloat32(2e-06),
			},
			S: -float32FromFloat32(8e-06),
		},
	}
	(*_Bone)(unsafe.Pointer(bone5)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.008182),
				Y: -float32FromFloat32(0.999967),
				Z: float32FromFloat32(1e-06),
			},
			S: -float32FromFloat32(7e-06),
		},
	}
	(*_Bone)(unsafe.Pointer(bone5)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(30) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(30) * float32FromFloat32(0.01745329251)),
	}
	bone6 = human + uintptr(bone_thigh_r)*140
	(*_Bone)(unsafe.Pointer(bone6)).ParentIndex = int32(bone_pelvis)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43174
	(*_Bone)(unsafe.Pointer(bone6)).ReferenceFrame = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.092175),
			Y: float32FromFloat32(0.971562),
			Z: -float32FromFloat32(0.011177),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.497495),
				Y: float32FromFloat32(0.499888),
				Z: float32FromFloat32(0.52951),
			},
			S: -float32FromFloat32(0.471412),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone6)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone6)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _36
_36:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone6)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = -groupIndex
	if colorize != 0 {
		v7 = pantColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.6)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+412)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.047269),
			Y: -float32FromFloat32(1e-06),
		},
		Center2: Vec3{
			X: float32FromFloat32(0.379769),
			Y: -float32FromFloat32(5e-06),
		},
		Radius: float32FromFloat32(0.092587),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone6)).BodyId, bp+104, bp+412)
	(*_Bone)(unsafe.Pointer(bone6)).JointType = int32(b3_sphericalJoint)
	(*_Bone)(unsafe.Pointer(bone6)).LocalFrameA = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.092175),
			Y: float32FromFloat32(0.024656),
			Z: -float32FromFloat32(0.012691),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.380666),
				Y: float32FromFloat32(0.491846),
				Z: float32FromFloat32(0.488644),
			},
			S: -float32FromFloat32(0.611889),
		},
	}
	(*_Bone)(unsafe.Pointer(bone6)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.500002),
				Y: float32FromFloat32(0.499998),
				Z: -float32FromFloat32(0.499998),
			},
			S: float32FromFloat32(0.500002),
		},
	}
	(*_Bone)(unsafe.Pointer(bone6)).SwingLimit = float32(float32FromFloat32(30) * float32FromFloat32(0.01745329251))
	(*_Bone)(unsafe.Pointer(bone6)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(10) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(10) * float32FromFloat32(0.01745329251)),
	}
	bone7 = human + uintptr(bone_calf_r)*140
	(*_Bone)(unsafe.Pointer(bone7)).ParentIndex = int32(bone_thigh_r)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43182
	(*_Bone)(unsafe.Pointer(bone7)).ReferenceFrame = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.11872),
			Y: float32FromFloat32(0.534541),
			Z: -float32FromFloat32(0.035362),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.445935),
				Y: float32FromFloat32(0.54638),
				Z: float32FromFloat32(0.480597),
			},
			S: -float32FromFloat32(0.521188),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone7)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone7)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _41
_41:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone7)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = pantColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.1)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0)
	*(*Capsule)(unsafe.Add(nil, bp+440)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.445),
			Y: -float32FromFloat32(2e-06),
			Z: float32FromFloat32(3e-06),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.005),
			Z: float32FromFloat32(3e-06),
		},
		Radius: float32FromFloat32(0.08),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone7)).BodyId, bp+104, bp+440)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Density = float32(float32FromFloat32(0.5) * defaultDensity)
	*(*Capsule)(unsafe.Add(nil, bp+468)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.369113),
			Y: -float32FromFloat32(0.00683),
			Z: float32FromFloat32(1.7e-05),
		},
		Center2: Vec3{
			X: float32FromFloat32(0.465507),
			Y: -float32FromFloat32(0.121757),
			Z: float32FromFloat32(1.7e-05),
		},
		Radius: float32FromFloat32(0.07),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone7)).BodyId, bp+104, bp+468)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Density = defaultDensity
	(*_Bone)(unsafe.Pointer(bone7)).JointType = int32(b3_revoluteJoint)
	(*_Bone)(unsafe.Pointer(bone7)).LocalFrameA = Transform{
		P: Vec3{
			X: float32FromFloat32(0.438494),
			Y: float32FromFloat32(0.000175),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(7e-06),
				Y: float32FromFloat32(5e-06),
				Z: -float32FromFloat32(0.34486),
			},
			S: -float32FromFloat32(0.938654),
		},
	}
	(*_Bone)(unsafe.Pointer(bone7)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(6e-06),
				Y: float32FromFloat32(5e-06),
				Z: float32FromFloat32(0.008188),
			},
			S: -float32FromFloat32(0.999966),
		},
	}
	(*_Bone)(unsafe.Pointer(bone7)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(30) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(30) * float32FromFloat32(0.01745329251)),
	}
	bone8 = human + uintptr(bone_upper_arm_l)*140
	(*_Bone)(unsafe.Pointer(bone8)).ParentIndex = int32(bone_spine_03)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43189
	(*_Bone)(unsafe.Pointer(bone8)).ReferenceFrame = Transform{
		P: Vec3{
			X: float32FromFloat32(0.185817),
			Y: float32FromFloat32(1.44363),
			Z: float32FromFloat32(0.031306),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.56022),
				Y: -float32FromFloat32(0.307179),
				Z: float32FromFloat32(0.366233),
			},
			S: -float32FromFloat32(0.676512),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone8)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone8)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _46
_46:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone8)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = shirtColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.6)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+496)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.296038),
			Y: float32FromFloat32(0.004386),
			Z: -float32FromFloat32(0.000794),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.016086),
			Y: float32FromFloat32(0.004384),
			Z: -float32FromFloat32(0.016127),
		},
		Radius: float32FromFloat32(0.065),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone8)).BodyId, bp+104, bp+496)
	(*_Bone)(unsafe.Pointer(bone8)).JointType = int32(b3_sphericalJoint)
	(*_Bone)(unsafe.Pointer(bone8)).LocalFrameA = Transform{
		P: Vec3{
			X: float32FromFloat32(0.185817),
			Y: -float32FromFloat32(0.175865),
			Z: -float32FromFloat32(0.053625),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.559466),
				Y: -float32FromFloat32(0.213784),
				Z: -float32FromFloat32(0.670199),
			},
			S: float32FromFloat32(0.438323),
		},
	}
	(*_Bone)(unsafe.Pointer(bone8)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.500953),
				Y: -float32FromFloat32(0.502617),
				Z: -float32FromFloat32(0.509318),
			},
			S: -float32FromFloat32(0.486844),
		},
	}
	(*_Bone)(unsafe.Pointer(bone8)).SwingLimit = float32(float32FromFloat32(45) * float32FromFloat32(0.01745329251))
	(*_Bone)(unsafe.Pointer(bone8)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(20) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(20) * float32FromFloat32(0.01745329251)),
	}
	(*_Bone)(unsafe.Pointer(bone8)).JointFriction = float32FromFloat32(0.8)
	bone9 = human + uintptr(bone_lower_arm_l)*140
	(*_Bone)(unsafe.Pointer(bone9)).ParentIndex = int32(bone_upper_arm_l)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43200
	(*_Bone)(unsafe.Pointer(bone9)).ReferenceFrame = Transform{
		P: Vec3{
			X: float32FromFloat32(0.347683),
			Y: float32FromFloat32(1.193455),
			Z: float32FromFloat32(0.029378),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.406736),
				Y: -float32FromFloat32(0.493012),
				Z: float32FromFloat32(0.089135),
			},
			S: -float32FromFloat32(0.763911),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone9)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone9)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _51
_51:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone9)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = skinColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.3)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+524)) = Capsule{
		Center1: Vec3{
			X: float32FromFloat32(0.312329),
			Y: -float32FromFloat32(0.008256),
			Z: -float32FromFloat32(0.016454),
		},
		Center2: Vec3{
			X: float32FromFloat32(0.033153),
			Y: float32FromFloat32(0.008259),
			Z: -float32FromFloat32(0.002741),
		},
		Radius: float32FromFloat32(0.06),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone9)).BodyId, bp+104, bp+524)
	(*_Bone)(unsafe.Pointer(bone9)).JointType = int32(b3_revoluteJoint)
	(*_Bone)(unsafe.Pointer(bone9)).LocalFrameA = Transform{
		P: Vec3{
			X: float32FromFloat32(0.297979),
			Y: float32FromFloat32(0.000361),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.916726),
				Y: float32FromFloat32(0.399352),
				Z: float32FromFloat32(0.000839),
			},
			S: -float32FromFloat32(0.011456),
		},
	}
	(*_Bone)(unsafe.Pointer(bone9)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.999922),
				Y: -float32FromFloat32(0.003857),
				Z: float32FromFloat32(0.004659),
			},
			S: -float32FromFloat32(0.010908),
		},
	}
	(*_Bone)(unsafe.Pointer(bone9)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(35) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(35) * float32FromFloat32(0.01745329251)),
	}
	(*_Bone)(unsafe.Pointer(bone9)).JointFriction = float32FromFloat32(0.06)
	bone10 = human + uintptr(bone_upper_arm_r)*140
	(*_Bone)(unsafe.Pointer(bone10)).ParentIndex = int32(bone_spine_03)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43211
	(*_Bone)(unsafe.Pointer(bone10)).ReferenceFrame = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.185817),
			Y: float32FromFloat32(1.44363),
			Z: float32FromFloat32(0.031306),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.676512),
				Y: float32FromFloat32(0.366233),
				Z: float32FromFloat32(0.307179),
			},
			S: float32FromFloat32(0.56022),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone10)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone10)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _56
_56:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone10)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = shirtColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.6)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+552)) = Capsule{
		Center1: Vec3{
			X: -float32FromFloat32(0.300237),
			Y: -float32FromFloat32(1e-06),
			Z: -float32FromFloat32(0.000319),
		},
		Center2: Vec3{
			X: float32FromFloat32(0.011887),
			Y: float32FromFloat32(1e-06),
			Z: float32FromFloat32(0.015013),
		},
		Radius: float32FromFloat32(0.065),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone10)).BodyId, bp+104, bp+552)
	(*_Bone)(unsafe.Pointer(bone10)).JointType = int32(b3_sphericalJoint)
	(*_Bone)(unsafe.Pointer(bone10)).LocalFrameA = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.185817),
			Y: -float32FromFloat32(0.175865),
			Z: -float32FromFloat32(0.053625),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.213793),
				Y: float32FromFloat32(0.559449),
				Z: float32FromFloat32(0.438334),
			},
			S: -float32FromFloat32(0.670204),
		},
	}
	(*_Bone)(unsafe.Pointer(bone10)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.509319),
				Y: float32FromFloat32(0.486843),
				Z: float32FromFloat32(0.500954),
			},
			S: -float32FromFloat32(0.502617),
		},
	}
	(*_Bone)(unsafe.Pointer(bone10)).SwingLimit = float32(float32FromFloat32(45) * float32FromFloat32(0.01745329251))
	(*_Bone)(unsafe.Pointer(bone10)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(20) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(20) * float32FromFloat32(0.01745329251)),
	}
	(*_Bone)(unsafe.Pointer(bone10)).JointFriction = float32FromFloat32(0.8)
	bone11 = human + uintptr(bone_lower_arm_r)*140
	(*_Bone)(unsafe.Pointer(bone11)).ParentIndex = int32(bone_upper_arm_r)
	(*(*BodyDef)(unsafe.Add(nil, bp))).name = __ccgo_ts + 43222
	(*_Bone)(unsafe.Pointer(bone11)).ReferenceFrame = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.347683),
			Y: float32FromFloat32(1.193455),
			Z: float32FromFloat32(0.029378),
		},
		Q: Quat{
			V: Vec3{
				X: float32FromFloat32(0.763911),
				Y: float32FromFloat32(0.089135),
				Z: float32FromFloat32(0.493012),
			},
			S: float32FromFloat32(0.406736),
		},
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = (*_Bone)(unsafe.Pointer(bone11)).ReferenceFrame.Q
	v3 = position
	v4 = (*_Bone)(unsafe.Pointer(bone11)).ReferenceFrame.P
	v5 = Pos{
		X: v3.X + v4.X,
		Y: v3.Y + v4.Y,
		Z: v3.Z + v4.Z,
	}
	goto _61
_61:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = v5
	(*_Bone)(unsafe.Pointer(bone11)).BodyId = b3CreateBody(tls, worldId, bp)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.GroupIndex = 0
	if colorize != 0 {
		v7 = skinColor
	} else {
		v7 = 0
	}
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.CustomColor = uint32FromInt32(v7)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.3)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	*(*Capsule)(unsafe.Add(nil, bp+580)) = Capsule{
		Center1: Vec3{
			X: -float32FromFloat32(0.312649),
			Y: -float32FromFloat32(3e-06),
			Z: float32FromFloat32(0.016471),
		},
		Center2: Vec3{
			X: -float32FromFloat32(0.032986),
			Z: float32FromFloat32(0.002732),
		},
		Radius: float32FromFloat32(0.06),
	}
	b3CreateCapsuleShape(tls, (*_Bone)(unsafe.Pointer(bone11)).BodyId, bp+104, bp+580)
	(*_Bone)(unsafe.Pointer(bone11)).JointType = int32(b3_revoluteJoint)
	(*_Bone)(unsafe.Pointer(bone11)).LocalFrameA = Transform{
		P: Vec3{
			X: -float32FromFloat32(0.297979),
			Y: -float32FromFloat32(0.000361),
		},
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.405444),
				Y: float32FromFloat32(0.914059),
				Z: float32FromFloat32(0.010541),
			},
			S: float32FromFloat32(0.000852),
		},
	}
	(*_Bone)(unsafe.Pointer(bone11)).LocalFrameB = Transform{
		Q: Quat{
			V: Vec3{
				X: -float32FromFloat32(0.002794),
				Y: float32FromFloat32(0.999936),
				Z: float32FromFloat32(0.010042),
			},
			S: float32FromFloat32(0.004364),
		},
	}
	(*_Bone)(unsafe.Pointer(bone11)).TwistLimit = Vec2{
		X: float32(-float32FromFloat32(35) * float32FromFloat32(0.01745329251)),
		Y: float32(float32FromFloat32(35) * float32FromFloat32(0.01745329251)),
	}
	(*_Bone)(unsafe.Pointer(bone11)).JointFriction = float32FromFloat32(0.06)
	i2 = int32(1)
	for {
		if !(i2 < int32(bone_count)) {
			break
		}
		bone12 = human + uintptr(i2)*140
		parent = human + uintptr((*_Bone)(unsafe.Pointer(bone12)).ParentIndex)*140
		bodyIdA = (*_Bone)(unsafe.Pointer(parent)).BodyId
		bodyIdB = (*_Bone)(unsafe.Pointer(bone12)).BodyId
		v64 = (*_Bone)(unsafe.Pointer(bone12)).LocalFrameA.Q
		v65 = v64
		v66 = v64
		v67 = float32(v65.V.X*v66.V.X) + float32(v65.V.Y*v66.V.Y) + float32(v65.V.Z*v66.V.Z) + float32(v65.S*v66.S)
		goto _68
	_68:
		lengthSq = v67
		if lengthSq > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
			s = float32FromFloat32(1) / sqrtf(tls, lengthSq)
			qn = Quat{
				V: Vec3{
					X: float32(s * v64.V.X),
					Y: float32(s * v64.V.Y),
					Z: float32(s * v64.V.Z),
				},
				S: float32(s * v64.S),
			}
			v69 = qn
			goto _70
		}
		v69 = b3Quat_identity
		goto _70
	_70:
		(*_Bone)(unsafe.Pointer(bone12)).LocalFrameA.Q = v69
		v64 = (*_Bone)(unsafe.Pointer(bone12)).LocalFrameB.Q
		v65 = v64
		v66 = v64
		v67 = float32(v65.V.X*v66.V.X) + float32(v65.V.Y*v66.V.Y) + float32(v65.V.Z*v66.V.Z) + float32(v65.S*v66.S)
		goto _75
	_75:
		lengthSq = v67
		if lengthSq > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
			s = float32FromFloat32(1) / sqrtf(tls, lengthSq)
			qn = Quat{
				V: Vec3{
					X: float32(s * v64.V.X),
					Y: float32(s * v64.V.Y),
					Z: float32(s * v64.V.Z),
				},
				S: float32(s * v64.S),
			}
			v69 = qn
			goto _77
		}
		v69 = b3Quat_identity
		goto _77
	_77:
		(*_Bone)(unsafe.Pointer(bone12)).LocalFrameB.Q = v69
		if (*_Bone)(unsafe.Pointer(bone12)).JointType == int32(b3_revoluteJoint) {
			*(*RevoluteJointDef)(unsafe.Add(nil, bp+608)) = b3DefaultRevoluteJointDef(tls)
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).Base.BodyIdA = bodyIdA
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).Base.BodyIdB = bodyIdB
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).Base.LocalFrameA = (*_Bone)(unsafe.Pointer(bone12)).LocalFrameA
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).Base.LocalFrameB = (*_Bone)(unsafe.Pointer(bone12)).LocalFrameB
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).EnableLimit = boolUint8(true1 != 0)
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).LowerAngle = (*_Bone)(unsafe.Pointer(bone12)).TwistLimit.X
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).UpperAngle = (*_Bone)(unsafe.Pointer(bone12)).TwistLimit.Y
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).EnableSpring = boolUint8(hertz > float32FromFloat32(0))
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).Hertz = hertz
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).DampingRatio = dampingRatio
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).EnableMotor = boolUint8(true1 != 0)
			(*(*RevoluteJointDef)(unsafe.Add(nil, bp+608))).MaxMotorTorque = float32((*_Bone)(unsafe.Pointer(bone12)).JointFriction * frictionTorque)
			(*_Bone)(unsafe.Pointer(bone12)).JointId = b3CreateRevoluteJoint(tls, worldId, bp+608)
		} else {
			if (*_Bone)(unsafe.Pointer(bone12)).JointType == int32(b3_sphericalJoint) {
				*(*SphericalJointDef)(unsafe.Add(nil, bp+768)) = b3DefaultSphericalJointDef(tls)
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).Base.BodyIdA = bodyIdA
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).Base.BodyIdB = bodyIdB
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).Base.LocalFrameA = (*_Bone)(unsafe.Pointer(bone12)).LocalFrameA
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).Base.LocalFrameB = (*_Bone)(unsafe.Pointer(bone12)).LocalFrameB
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).EnableConeLimit = boolUint8(true1 != 0)
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).ConeAngle = (*_Bone)(unsafe.Pointer(bone12)).SwingLimit
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).EnableTwistLimit = boolUint8(true1 != 0)
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).LowerTwistAngle = (*_Bone)(unsafe.Pointer(bone12)).TwistLimit.X
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).UpperTwistAngle = (*_Bone)(unsafe.Pointer(bone12)).TwistLimit.Y
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).EnableSpring = boolUint8(hertz > float32FromFloat32(0))
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).Hertz = hertz
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).DampingRatio = dampingRatio
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).EnableMotor = boolUint8(true1 != 0)
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+768))).MaxMotorTorque = float32((*_Bone)(unsafe.Pointer(bone12)).JointFriction * frictionTorque)
				(*_Bone)(unsafe.Pointer(bone12)).JointId = b3CreateSphericalJoint(tls, worldId, bp+768)
			}
		}
		goto _63
	_63:
		;
		i2 = i2 + 1
	}
	// Disable some collisions
	(*_Human)(unsafe.Pointer(human)).FilterJointCount = 0
	*(*FilterJointDef)(unsafe.Add(nil, bp+952)) = b3DefaultFilterJointDef(tls)
	(*(*FilterJointDef)(unsafe.Add(nil, bp+952))).Base.BodyIdA = (*(*_Bone)(unsafe.Add(nil, human+uintptr(bone_thigh_l)*140))).BodyId
	(*(*FilterJointDef)(unsafe.Add(nil, bp+952))).Base.BodyIdB = (*(*_Bone)(unsafe.Add(nil, human+uintptr(bone_thigh_r)*140))).BodyId
	v79 = human + 1752
	v7 = *(*int32)(unsafe.Pointer(v79))
	*(*int32)(unsafe.Pointer(v79)) = *(*int32)(unsafe.Pointer(v79)) + 1
	*(*JointId)(unsafe.Add(nil, human+1680+uintptr(v7)*8)) = b3CreateFilterJoint(tls, worldId, bp+952)
	(*(*FilterJointDef)(unsafe.Add(nil, bp+952))).Base.BodyIdA = (*(*_Bone)(unsafe.Add(nil, human+uintptr(bone_neck)*140))).BodyId
	(*(*FilterJointDef)(unsafe.Add(nil, bp+952))).Base.BodyIdB = (*(*_Bone)(unsafe.Add(nil, human+uintptr(bone_upper_arm_l)*140))).BodyId
	v79 = human + 1752
	v7 = *(*int32)(unsafe.Pointer(v79))
	*(*int32)(unsafe.Pointer(v79)) = *(*int32)(unsafe.Pointer(v79)) + 1
	*(*JointId)(unsafe.Add(nil, human+1680+uintptr(v7)*8)) = b3CreateFilterJoint(tls, worldId, bp+952)
	(*(*FilterJointDef)(unsafe.Add(nil, bp+952))).Base.BodyIdA = (*(*_Bone)(unsafe.Add(nil, human+uintptr(bone_neck)*140))).BodyId
	(*(*FilterJointDef)(unsafe.Add(nil, bp+952))).Base.BodyIdB = (*(*_Bone)(unsafe.Add(nil, human+uintptr(bone_upper_arm_r)*140))).BodyId
	v79 = human + 1752
	v7 = *(*int32)(unsafe.Pointer(v79))
	*(*int32)(unsafe.Pointer(v79)) = *(*int32)(unsafe.Pointer(v79)) + 1
	*(*JointId)(unsafe.Add(nil, human+1680+uintptr(v7)*8)) = b3CreateFilterJoint(tls, worldId, bp+952)
	(*_Human)(unsafe.Pointer(human)).IsSpawned = boolUint8(true1 != 0)
}

func _DestroyHuman(tls *_Stack, human uintptr) {
	var i, i1, i2 int32
	_, _, _ = i, i1, i2
	i = 0
	for {
		if !(i < (*_Human)(unsafe.Pointer(human)).FilterJointCount) {
			break
		}
		b3DestroyJoint(tls, *(*JointId)(unsafe.Add(nil, human+1680+uintptr(i)*8)), boolUint8(false1 != 0))
		*(*JointId)(unsafe.Add(nil, human+1680+uintptr(i)*8)) = b3_nullJointId
		goto _1
	_1:
		;
		i = i + 1
	}
	i1 = 0
	for {
		if !(i1 < int32(bone_count)) {
			break
		}
		if (*(*_Bone)(unsafe.Add(nil, human+uintptr(i1)*140))).JointId.Index1 == 0 {
			goto _2
		}
		b3DestroyJoint(tls, (*(*_Bone)(unsafe.Add(nil, human+uintptr(i1)*140))).JointId, boolUint8(false1 != 0))
		(*(*_Bone)(unsafe.Add(nil, human+uintptr(i1)*140))).JointId = b3_nullJointId
		goto _2
	_2:
		;
		i1 = i1 + 1
	}
	i2 = 0
	for {
		if !(i2 < int32(bone_count)) {
			break
		}
		if (*(*_Bone)(unsafe.Add(nil, human+uintptr(i2)*140))).BodyId.Index1 == 0 {
			goto _3
		}
		b3DestroyBody(tls, (*(*_Bone)(unsafe.Add(nil, human+uintptr(i2)*140))).BodyId)
		(*(*_Bone)(unsafe.Add(nil, human+uintptr(i2)*140))).BodyId = b3_nullBodyId
		goto _3
	_3:
		;
		i2 = i2 + 1
	}
	(*_Human)(unsafe.Pointer(human)).IsSpawned = boolUint8(false1 != 0)
}

func _Human_SetVelocity(tls *_Stack, human uintptr, velocity Vec3) {
	var bodyId BodyId
	var i int32
	_, _ = bodyId, i
	i = 0
	for {
		if !(i < int32(bone_count)) {
			break
		}
		bodyId = (*(*_Bone)(unsafe.Add(nil, human+uintptr(i)*140))).BodyId
		if bodyId.Index1 == 0 {
			goto _1
		}
		b3Body_SetLinearVelocity(tls, bodyId, velocity)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _Human_ApplyRandomAngularImpulse(tls *_Stack, human uintptr, magnitude float32) {
	var impulse, range1, v, v1, v2, v21, v4, v5 Vec3
	var r, v11, v14, v16, v19, v6, v9 float32
	var x uint32_t
	var v12, v17, v7 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = impulse, r, range1, v, x, v1, v11, v12, v14, v16, v17, v19, v2, v21, v4, v5, v6, v7, v9
	range1 = Vec3{
		X: magnitude,
		Y: magnitude,
		Z: magnitude,
	}
	v1 = range1
	v2 = Vec3{
		X: -v1.X,
		Y: -v1.Y,
		Z: -v1.Z,
	}
	goto _3
_3:
	v4 = v2
	v5 = range1
	v6 = v4.X
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v7 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _8
_8:
	r = float32(v7 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v5.X-v6)*r) + v6
	v9 = r
	goto _10
_10:
	v.X = v9
	v11 = v4.Y
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v12 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _13
_13:
	r = float32(v12 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v5.Y-v11)*r) + v11
	v14 = r
	goto _15
_15:
	v.Y = v14
	v16 = v4.Z
	x = g_randomSeed
	x = x ^ x<<int32(13)
	x = x ^ x>>int32(17)
	x = x ^ x<<int32(5)
	g_randomSeed = x
	v17 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
	goto _18
_18:
	r = float32(v17 & int32FromInt32(_RAND_LIMIT))
	r = r / float32FromInt32(_RAND_LIMIT)
	r = float32((v5.Z-v16)*r) + v16
	v19 = r
	goto _20
_20:
	v.Z = v19
	v21 = v
	goto _22
_22:
	impulse = v21
	b3Body_ApplyAngularImpulse(tls, (*(*_Bone)(unsafe.Add(nil, human+uintptr(bone_spine_01)*140))).BodyId, impulse, boolUint8(true1 != 0))
}

func _Human_SetJointFrictionTorque(tls *_Stack, human uintptr, torque float32) {
	var bone uintptr
	var i int32
	_, _ = bone, i
	(*_Human)(unsafe.Pointer(human)).FrictionTorque = torque
	i = int32(1)
	for {
		if !(i < int32(bone_count)) {
			break
		}
		bone = human + uintptr(i)*140
		if (*_Bone)(unsafe.Pointer(bone)).JointType == int32(b3_revoluteJoint) {
			b3RevoluteJoint_SetMaxMotorTorque(tls, (*_Bone)(unsafe.Pointer(bone)).JointId, float32((*_Bone)(unsafe.Pointer(bone)).JointFriction*torque))
		} else {
			b3SphericalJoint_SetMaxMotorTorque(tls, (*_Bone)(unsafe.Pointer(bone)).JointId, float32((*_Bone)(unsafe.Pointer(bone)).JointFriction*torque))
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _Human_SetJointSpringHertz(tls *_Stack, human uintptr, hertz float32) {
	var bone uintptr
	var i int32
	_, _ = bone, i
	i = int32(1)
	for {
		if !(i < int32(bone_count)) {
			break
		}
		bone = human + uintptr(i)*140
		if (*_Bone)(unsafe.Pointer(bone)).JointType == int32(b3_revoluteJoint) {
			b3RevoluteJoint_SetSpringHertz(tls, (*_Bone)(unsafe.Pointer(bone)).JointId, hertz)
		} else {
			b3SphericalJoint_SetSpringHertz(tls, (*_Bone)(unsafe.Pointer(bone)).JointId, hertz)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _Human_SetJointDampingRatio(tls *_Stack, human uintptr, dampingRatio float32) {
	var bone uintptr
	var i int32
	_, _ = bone, i
	i = int32(1)
	for {
		if !(i < int32(bone_count)) {
			break
		}
		bone = human + uintptr(i)*140
		if (*_Bone)(unsafe.Pointer(bone)).JointType == int32(b3_revoluteJoint) {
			b3RevoluteJoint_SetSpringDampingRatio(tls, (*_Bone)(unsafe.Pointer(bone)).JointId, dampingRatio)
		} else {
			b3SphericalJoint_SetSpringDampingRatio(tls, (*_Bone)(unsafe.Pointer(bone)).JointId, dampingRatio)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _Human_AlignSpring(tls *_Stack, human uintptr, worldId WorldId, groundId BodyId, hertz float32, dampingRatio float32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var bone uintptr
	var c, t1, t2, t3, v10, v12, v14, v15, v17, v18, v3, v4, v5, v7, v9 Vec3
	var q, q1, qb, v1, v2, v21 Quat
	var v13, v19, v8 float32
	var _ /* jointDef at bp+0 */ ParallelJointDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bone, c, q, q1, qb, t1, t2, t3, v1, v10, v12, v13, v14, v15, v17, v18, v19, v2, v21, v3, v4, v5, v7, v8, v9
	bone = human + uintptr(bone_pelvis)*140
	q1 = b3ComputeQuatBetweenUnitVectors(tls, b3Vec3_axisZ, b3Vec3_axisY)
	qb = b3Body_GetRotation(tls, (*_Bone)(unsafe.Pointer(bone)).BodyId)
	*(*ParallelJointDef)(unsafe.Add(nil, bp)) = b3DefaultParallelJointDef(tls)
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).Base.BodyIdA = groundId
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).Base.BodyIdB = (*_Bone)(unsafe.Pointer(bone)).BodyId
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).Base.LocalFrameA.Q = q1
	v1 = qb
	v2 = q1
	v3 = v2.V
	v4 = v1.V
	c.X = float32(v3.Y*v4.Z) - float32(v3.Z*v4.Y)
	c.Y = float32(v3.Z*v4.X) - float32(v3.X*v4.Z)
	c.Z = float32(v3.X*v4.Y) - float32(v3.Y*v4.X)
	v5 = c
	goto _6
_6:
	t1 = v5
	v7 = t1
	v8 = v1.S
	v9 = v2.V
	v10 = Vec3{
		X: v7.X + float32(v8*v9.X),
		Y: v7.Y + float32(v8*v9.Y),
		Z: v7.Z + float32(v8*v9.Z),
	}
	goto _11
_11:
	t2 = v10
	v12 = t2
	v13 = v2.S
	v14 = v1.V
	v15 = Vec3{
		X: v12.X - float32(v13*v14.X),
		Y: v12.Y - float32(v13*v14.Y),
		Z: v12.Z - float32(v13*v14.Z),
	}
	goto _16
_16:
	t3 = v15
	v17 = v1.V
	v18 = v2.V
	v19 = float32(v17.X*v18.X) + float32(v17.Y*v18.Y) + float32(v17.Z*v18.Z)
	goto _20
_20:
	q = Quat{
		V: t3,
		S: float32(v1.S*v2.S) + v19,
	}
	v21 = q
	goto _22
_22:
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).Base.LocalFrameB.Q = v21
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).Base.DrawScale = float32FromFloat32(2)
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).Base.CollideConnected = boolUint8(true1 != 0)
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).Hertz = hertz
	(*(*ParallelJointDef)(unsafe.Add(nil, bp))).DampingRatio = dampingRatio
	(*_Bone)(unsafe.Pointer(bone)).JointId = b3CreateParallelJoint(tls, worldId, bp)
}

func _Human_CreateMotorAnchors(tls *_Stack, human uintptr, worldId WorldId) {
	bp := tls.Alloc(272)
	defer tls.Free(272)
	var bodyTransform WorldTransform
	var bone uintptr
	var i int32
	var _ /* anchorDef at bp+0 */ BodyDef
	var _ /* motorDef at bp+104 */ MotorJointDef
	_, _, _ = bodyTransform, bone, i
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Type1 = int32(b3_kinematicBody)
	*(*MotorJointDef)(unsafe.Add(nil, bp+104)) = b3DefaultMotorJointDef(tls)
	(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).AngularHertz = float32FromFloat32(5)
	(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).AngularDampingRatio = float32FromFloat32(1)
	(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).LinearHertz = float32FromFloat32(5)
	(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).LinearDampingRatio = float32FromFloat32(1)
	(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).MaxSpringForce = float32FromFloat32(3.4028234663852886e+38)
	(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).MaxSpringTorque = float32FromFloat32(3.4028234663852886e+38)
	i = 0
	for {
		if !(i < int32(bone_count)) {
			break
		}
		bone = human + uintptr(i)*140
		bodyTransform = b3Body_GetTransform(tls, (*_Bone)(unsafe.Pointer(bone)).BodyId)
		(*(*BodyDef)(unsafe.Add(nil, bp))).Position = bodyTransform.P
		(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = bodyTransform.Q
		(*_Bone)(unsafe.Pointer(bone)).AnchorId = b3CreateBody(tls, worldId, bp)
		(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).Base.BodyIdA = (*_Bone)(unsafe.Pointer(bone)).AnchorId
		(*(*MotorJointDef)(unsafe.Add(nil, bp+104))).Base.BodyIdB = (*_Bone)(unsafe.Pointer(bone)).BodyId
		(*_Bone)(unsafe.Pointer(bone)).AnchorJointId = b3CreateMotorJoint(tls, worldId, bp+104)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _Human_CreateParallelAnchors(tls *_Stack, human uintptr, worldId WorldId) {
	bp := tls.Alloc(240)
	defer tls.Free(240)
	var bodyTransform WorldTransform
	var bone uintptr
	var c, t1, t2, t3, v10, v11, v13, v15, v16, v18, v19, v4, v5, v6, v8 Vec3
	var frameQuat, q, qFrameWorld, v2, v22, v3 Quat
	var i int32
	var v14, v20, v9 float32
	var _ /* anchorDef at bp+0 */ BodyDef
	var _ /* jointDef at bp+104 */ ParallelJointDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bodyTransform, bone, c, frameQuat, i, q, qFrameWorld, t1, t2, t3, v10, v11, v13, v14, v15, v16, v18, v19, v2, v20, v22, v3, v4, v5, v6, v8, v9
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Type1 = int32(b3_kinematicBody)
	qFrameWorld = b3ComputeQuatBetweenUnitVectors(tls, b3Vec3_axisZ, b3Vec3_axisY)
	*(*ParallelJointDef)(unsafe.Add(nil, bp+104)) = b3DefaultParallelJointDef(tls)
	(*(*ParallelJointDef)(unsafe.Add(nil, bp+104))).Hertz = float32FromFloat32(8)
	(*(*ParallelJointDef)(unsafe.Add(nil, bp+104))).DampingRatio = float32FromFloat32(1)
	(*(*ParallelJointDef)(unsafe.Add(nil, bp+104))).MaxTorque = float32FromFloat32(800)
	i = 0
	for {
		if !(i < int32(bone_count)) {
			break
		}
		bone = human + uintptr(i)*140
		bodyTransform = b3Body_GetTransform(tls, (*_Bone)(unsafe.Pointer(bone)).BodyId)
		(*(*BodyDef)(unsafe.Add(nil, bp))).Position = bodyTransform.P
		(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = bodyTransform.Q
		(*_Bone)(unsafe.Pointer(bone)).AnchorId = b3CreateBody(tls, worldId, bp)
		(*(*ParallelJointDef)(unsafe.Add(nil, bp+104))).Base.BodyIdA = (*_Bone)(unsafe.Pointer(bone)).AnchorId
		(*(*ParallelJointDef)(unsafe.Add(nil, bp+104))).Base.BodyIdB = (*_Bone)(unsafe.Pointer(bone)).BodyId
		v2 = bodyTransform.Q
		v3 = qFrameWorld
		v4 = v3.V
		v5 = v2.V
		c.X = float32(v4.Y*v5.Z) - float32(v4.Z*v5.Y)
		c.Y = float32(v4.Z*v5.X) - float32(v4.X*v5.Z)
		c.Z = float32(v4.X*v5.Y) - float32(v4.Y*v5.X)
		v6 = c
		goto _7
	_7:
		t1 = v6
		v8 = t1
		v9 = v2.S
		v10 = v3.V
		v11 = Vec3{
			X: v8.X + float32(v9*v10.X),
			Y: v8.Y + float32(v9*v10.Y),
			Z: v8.Z + float32(v9*v10.Z),
		}
		goto _12
	_12:
		t2 = v11
		v13 = t2
		v14 = v3.S
		v15 = v2.V
		v16 = Vec3{
			X: v13.X - float32(v14*v15.X),
			Y: v13.Y - float32(v14*v15.Y),
			Z: v13.Z - float32(v14*v15.Z),
		}
		goto _17
	_17:
		t3 = v16
		v18 = v2.V
		v19 = v3.V
		v20 = float32(v18.X*v19.X) + float32(v18.Y*v19.Y) + float32(v18.Z*v19.Z)
		goto _21
	_21:
		q = Quat{
			V: t3,
			S: float32(v2.S*v3.S) + v20,
		}
		v22 = q
		goto _23
	_23:
		frameQuat = v22
		(*(*ParallelJointDef)(unsafe.Add(nil, bp+104))).Base.LocalFrameA.Q = frameQuat
		(*(*ParallelJointDef)(unsafe.Add(nil, bp+104))).Base.LocalFrameB.Q = frameQuat
		(*_Bone)(unsafe.Pointer(bone)).AnchorJointId = b3CreateParallelJoint(tls, worldId, bp+104)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _Human_SetBullet(tls *_Stack, human uintptr, flag uint8) {
	var bone uintptr
	var i int32
	_, _ = bone, i
	i = 0
	for {
		if !(i < int32(bone_count)) {
			break
		}
		bone = human + uintptr(i)*140
		b3Body_SetBullet(tls, (*_Bone)(unsafe.Pointer(bone)).BodyId, flag)
		goto _1
	_1:
		;
		i = i + 1
	}
}

type _MeshDropData struct {
	Mesh      uintptr
	Bodies    [400]BodyId
	StepCount int32
	SleepStep int32
	Hash      uint32
}

func _CreateMeshDrop(tls *_Stack, worldId WorldId, origin Pos) (r1 _MeshDropData) {
	bp := tls.Alloc(4352)
	defer tls.Free(4352)
	var angularVelocity, linearVelocity, v, v20, v39, v42 Vec3
	var bodyId, groundId BodyId
	var cellWidth, columnHz, groundAmplitude, r, rowHz, v10, v13, v15, v18, v22, v23, v24, v27, v29, v3, v32, v34, v37, v4, v5, v8 float32
	var gridCount, gridCount1, i, j, v11, v16, v25, v30, v35, v6 int32
	var x uint32_t
	var v41, v43 Pos
	var _ /* bodyDef at bp+3216 */ BodyDef
	var _ /* bodyDef at bp+4128 */ BodyDef
	var _ /* box at bp+3432 */ BoxHull
	var _ /* data at bp+0 */ _MeshDropData
	var _ /* shapeDef at bp+3320 */ cShapeDef
	var _ /* shapeDef at bp+4232 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = angularVelocity, bodyId, cellWidth, columnHz, gridCount, gridCount1, groundAmplitude, groundId, i, j, linearVelocity, r, rowHz, v, x, v10, v11, v13, v15, v16, v18, v20, v22, v23, v24, v25, v27, v29, v3, v30, v32, v34, v35, v37, v39, v4, v41, v42, v43, v5, v6, v8
	*(*_MeshDropData)(unsafe.Add(nil, bp)) = _MeshDropData{}
	*(*BodyDef)(unsafe.Add(nil, bp+3216)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+3216))).Position = origin
	groundId = b3CreateBody(tls, worldId, bp+3216)
	gridCount = int32(40)
	cellWidth = float32FromFloat32(1)
	rowHz = float32FromFloat32(0.1)
	columnHz = float32FromFloat32(0.2)
	groundAmplitude = float32FromFloat32(0.5)
	(*(*_MeshDropData)(unsafe.Add(nil, bp))).Mesh = b3CreateWaveMesh(tls, gridCount, gridCount, cellWidth, groundAmplitude, rowHz, columnHz)
	*(*cShapeDef)(unsafe.Add(nil, bp+3320)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+3320))).Filter.CategoryBits = uint64(1)
	b3CreateMeshShape(tls, groundId, bp+3320, (*(*_MeshDropData)(unsafe.Add(nil, bp))).Mesh, b3Vec3_one)
	*(*BoxHull)(unsafe.Add(nil, bp+3432)) = b3MakeBoxHull(tls, float32FromFloat32(0.02), float32FromFloat32(0.2), float32FromFloat32(0.04))
	*(*BodyDef)(unsafe.Add(nil, bp+4128)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+4128))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+4232)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+4232))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	// Don't allow shapes to collide with each other.
	(*(*cShapeDef)(unsafe.Add(nil, bp+4232))).Filter.CategoryBits = uint64(2)
	(*(*cShapeDef)(unsafe.Add(nil, bp+4232))).Filter.MaskBits = uint64(1)
	g_randomSeed = uint32(3963634789)
	gridCount1 = int32(_MESH_DROP_GRID_COUNT)
	i = 0
	for {
		if !(i < gridCount1) {
			break
		}
		j = 0
		for {
			if !(j < gridCount1) {
				break
			}
			v3 = -float32FromFloat32(1)
			v4 = float32FromFloat32(1)
			v5 = v3
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v6 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _7
		_7:
			r = float32(v6 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v4-v5)*r) + v5
			v8 = r
			goto _9
		_9:
			v.X = v8
			v10 = v3
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v11 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _12
		_12:
			r = float32(v11 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v4-v10)*r) + v10
			v13 = r
			goto _14
		_14:
			v.Y = v13
			v15 = v3
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v16 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _17
		_17:
			r = float32(v16 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v4-v15)*r) + v15
			v18 = r
			goto _19
		_19:
			v.Z = v18
			v20 = v
			goto _21
		_21:
			linearVelocity = v20
			v22 = -float32FromFloat32(5)
			v23 = float32FromFloat32(5)
			v24 = v22
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v25 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _26
		_26:
			r = float32(v25 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v23-v24)*r) + v24
			v27 = r
			goto _28
		_28:
			v.X = v27
			v29 = v22
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v30 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _31
		_31:
			r = float32(v30 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v23-v29)*r) + v29
			v32 = r
			goto _33
		_33:
			v.Y = v32
			v34 = v22
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v35 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _36
		_36:
			r = float32(v35 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v23-v34)*r) + v34
			v37 = r
			goto _38
		_38:
			v.Z = v37
			v39 = v
			goto _40
		_40:
			angularVelocity = v39
			v41 = origin
			v42 = Vec3{
				X: float32(float32FromFloat32(0.5) * (float32(i) - float32(float32FromFloat32(0.5)*float32(gridCount1)))),
				Y: float32FromFloat32(5),
				Z: float32(float32FromFloat32(0.5) * (float32(j) - float32(float32FromFloat32(0.5)*float32(gridCount1)))),
			}
			v43 = Pos{
				X: v41.X + v42.X,
				Y: v41.Y + v42.Y,
				Z: v41.Z + v42.Z,
			}
			goto _44
		_44:
			(*(*BodyDef)(unsafe.Add(nil, bp+4128))).Position = v43
			(*(*BodyDef)(unsafe.Add(nil, bp+4128))).LinearVelocity = linearVelocity
			(*(*BodyDef)(unsafe.Add(nil, bp+4128))).AngularVelocity = angularVelocity
			bodyId = b3CreateBody(tls, worldId, bp+4128)
			*(*BodyId)(unsafe.Add(nil, bp+4+uintptr(i*gridCount1+j)*8)) = bodyId
			b3CreateHullShape(tls, bodyId, bp+4232, bp+3432)
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return *(*_MeshDropData)(unsafe.Add(nil, bp))
}

func _UpdateMeshDrop(tls *_Stack, worldId WorldId, data uintptr) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bodyCount, i int32
	var _ /* xf at bp+0 */ WorldTransform
	_, _ = bodyCount, i
	if (*_MeshDropData)(unsafe.Pointer(data)).Hash == uint32(0) {
		if b3World_GetAwakeBodyCount(tls, worldId) == 0 {
			(*_MeshDropData)(unsafe.Pointer(data)).Hash = uint32(_B3_HASH_INIT)
			bodyCount = int32FromInt32(_MESH_DROP_GRID_COUNT) * int32FromInt32(_MESH_DROP_GRID_COUNT)
			i = 0
			for {
				if !(i < bodyCount) {
					break
				}
				*(*WorldTransform)(unsafe.Add(nil, bp)) = b3Body_GetTransform(tls, *(*BodyId)(unsafe.Add(nil, data+4+uintptr(i)*8)))
				(*_MeshDropData)(unsafe.Pointer(data)).Hash = b3Hash(tls, (*_MeshDropData)(unsafe.Pointer(data)).Hash, bp, int32(28))
				goto _1
			_1:
				;
				i = i + 1
			}
			(*_MeshDropData)(unsafe.Pointer(data)).SleepStep = (*_MeshDropData)(unsafe.Pointer(data)).StepCount
		}
	}
	*(*int32)(unsafe.Add(nil, data+3204)) += int32(1)
	return boolUint8((*_MeshDropData)(unsafe.Pointer(data)).Hash != uint32(0))
}

func _DestroyMeshDrop(tls *_Stack, data uintptr) {
	b3DestroyMesh(tls, (*_MeshDropData)(unsafe.Pointer(data)).Mesh)
}

type _VillageCast struct {
	Origin   Pos
	Point    Pos
	Normal   Vec3
	Fraction float32
	Hit      uint8
}

type _VillageCurtain struct {
	Casts       uintptr
	CastCount   int32
	Translation Vec3
	Radius      float32
}

var g_groundShapeId = ShapeId{}

func _GetGroundShapeId(tls *_Stack) (r ShapeId) {
	return g_groundShapeId
}

func _ResetGroundShapeId(tls *_Stack) {
	g_groundShapeId = b3_nullShapeId
}

func _CreateJointGrid(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(416)
	defer tls.Free(416)
	var bodies uintptr
	var body BodyId
	var fi, fk float32
	var i, index, k, n, v3 int32
	var _ /* bodyDef at bp+312 */ BodyDef
	var _ /* jointDef at bp+128 */ SphericalJointDef
	var _ /* shapeDef at bp+0 */ cShapeDef
	var _ /* sphere at bp+112 */ Sphere
	_, _, _, _, _, _, _, _, _ = bodies, body, fi, fk, i, index, k, n, v3
	b3World_EnableSleeping(tls, worldId, boolUint8(false1 != 0))
	n = int32(100)
	// Allocate to avoid huge stack usage
	bodies = malloc(tls, uint32(uint32FromInt32(n*n)*uint32(8)))
	index = 0
	*(*cShapeDef)(unsafe.Add(nil, bp)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp))).Filter.CategoryBits = uint64(2)
	(*(*cShapeDef)(unsafe.Add(nil, bp))).Filter.MaskBits = uint64(^uint32FromUint32(2))
	*(*Sphere)(unsafe.Add(nil, bp+112)) = Sphere{
		Radius: float32FromFloat32(0.4),
	}
	*(*SphericalJointDef)(unsafe.Add(nil, bp+128)) = b3DefaultSphericalJointDef(tls)
	*(*BodyDef)(unsafe.Add(nil, bp+312)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+312))).EnableSleep = boolUint8(false1 != 0)
	k = 0
	for {
		if !(k < n) {
			break
		}
		i = 0
		for {
			if !(i < n) {
				break
			}
			fk = float32(k)
			fi = float32(i)
			if i == 0 {
				(*(*BodyDef)(unsafe.Add(nil, bp+312))).Type1 = int32(b3_staticBody)
			} else {
				(*(*BodyDef)(unsafe.Add(nil, bp+312))).Type1 = int32(b3_dynamicBody)
			}
			(*(*BodyDef)(unsafe.Add(nil, bp+312))).Position = Pos{
				X: fk,
				Y: -fi,
			}
			body = b3CreateBody(tls, worldId, bp+312)
			b3CreateSphereShape(tls, body, bp, bp+112)
			if i > 0 {
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.BodyIdA = *(*BodyId)(unsafe.Add(nil, bodies+uintptr(index-int32(1))*8))
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.BodyIdB = body
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.LocalFrameA.P = Vec3{
					Y: -float32FromFloat32(0.5),
				}
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.LocalFrameB.P = Vec3{
					Y: float32FromFloat32(0.5),
				}
				b3CreateSphericalJoint(tls, worldId, bp+128)
			}
			if k > 0 {
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.BodyIdA = *(*BodyId)(unsafe.Add(nil, bodies+uintptr(index-n)*8))
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.BodyIdB = body
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.LocalFrameA.P = Vec3{
					X: float32FromFloat32(0.5),
				}
				(*(*SphericalJointDef)(unsafe.Add(nil, bp+128))).Base.LocalFrameB.P = Vec3{
					X: -float32FromFloat32(0.5),
				}
				b3CreateSphericalJoint(tls, worldId, bp+128)
			}
			v3 = index
			index = index + 1
			*(*BodyId)(unsafe.Add(nil, bodies+uintptr(v3)*8)) = body
			goto _2
		_2:
			;
			i = i + 1
		}
		goto _1
	_1:
		;
		k = k + 1
	}
	free(tls, bodies)
}

// C documentation
//
//	// The 80 block version falls over after 1000 steps.
func _CreateLargePyramid(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(1824)
	defer tls.Free(1824)
	var baseCount, i, j int32
	var bodyId, groundId BodyId
	var h, shift, x, y float32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+912 */ BodyDef
	var _ /* box at bp+104 */ BoxHull
	var _ /* box at bp+1128 */ BoxHull
	var _ /* shapeDef at bp+1016 */ cShapeDef
	var _ /* shapeDef at bp+800 */ cShapeDef
	_, _, _, _, _, _, _, _, _ = baseCount, bodyId, groundId, h, i, j, shift, x, y
	b3World_EnableSleeping(tls, worldId, boolUint8(false1 != 0))
	baseCount = int32(100)
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
		Y: -float32FromFloat32(1),
	}
	groundId = b3CreateBody(tls, worldId, bp)
	*(*BoxHull)(unsafe.Add(nil, bp+104)) = b3MakeBoxHull(tls, float32FromFloat32(400), float32FromFloat32(1), float32FromFloat32(400))
	*(*cShapeDef)(unsafe.Add(nil, bp+800)) = b3DefaultShapeDef(tls)
	g_groundShapeId = b3CreateHullShape(tls, groundId, bp+800, bp+104)
	*(*BodyDef)(unsafe.Add(nil, bp+912)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+912))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+1016)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1016))).Density = float32FromFloat32(100)
	h = float32FromFloat32(0.5)
	*(*BoxHull)(unsafe.Add(nil, bp+1128)) = b3MakeBoxHull(tls, h, h, h)
	shift = float32(float32FromFloat32(1) * h)
	i = 0
	for {
		if !(i < baseCount) {
			break
		}
		y = float32((float32(float32FromFloat32(2)*float32(i)) + float32FromFloat32(1)) * shift)
		j = i
		for {
			if !(j < baseCount) {
				break
			}
			x = float32((float32(i)+float32FromFloat32(1))*shift) + float32(float32(float32FromFloat32(2)*float32(j-i))*shift) - float32(h*float32(baseCount))
			(*(*BodyDef)(unsafe.Add(nil, bp+912))).Position = Pos{
				X: x,
				Y: y,
			}
			bodyId = b3CreateBody(tls, worldId, bp+912)
			b3CreateHullShape(tls, bodyId, bp+1016, bp+1128)
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _CreateWidePyramid(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(1824)
	defer tls.Free(1824)
	var bodyId, groundId BodyId
	var boxSeparation, boxSize, h, halfBoxSize, x, y, z, v4, v5 float32
	var i, j, k, pyramidHeight int32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+1608 */ BodyDef
	var _ /* box at bp+104 */ BoxHull
	var _ /* box at bp+912 */ BoxHull
	var _ /* shapeDef at bp+1712 */ cShapeDef
	var _ /* shapeDef at bp+800 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bodyId, boxSeparation, boxSize, groundId, h, halfBoxSize, i, j, k, pyramidHeight, x, y, z, v4, v5
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
		Y: -float32FromFloat32(1),
	}
	groundId = b3CreateBody(tls, worldId, bp)
	*(*BoxHull)(unsafe.Add(nil, bp+104)) = b3MakeBoxHull(tls, float32FromFloat32(100), float32FromFloat32(1), float32FromFloat32(100))
	*(*cShapeDef)(unsafe.Add(nil, bp+800)) = b3DefaultShapeDef(tls)
	g_groundShapeId = b3CreateHullShape(tls, groundId, bp+800, bp+104)
	boxSize = float32FromFloat32(2)
	boxSeparation = float32FromFloat32(0.5)
	halfBoxSize = float32(float32FromFloat32(0.5) * boxSize)
	pyramidHeight = int32(15)
	h = float32(float64(halfBoxSize) - float64(0.025))
	*(*BoxHull)(unsafe.Add(nil, bp+912)) = b3MakeBoxHull(tls, h, h, h)
	*(*BodyDef)(unsafe.Add(nil, bp+1608)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+1608))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+1712)) = b3DefaultShapeDef(tls)
	i = 0
	for {
		if !(i < pyramidHeight) {
			break
		}
		j = i / int32(2)
		for {
			if !(j < pyramidHeight-(i+int32(1))/int32(2)) {
				break
			}
			k = i / int32(2)
			for {
				if !(k < pyramidHeight-(i+int32(1))/int32(2)) {
					break
				}
				if i&int32(1) != 0 {
					v4 = halfBoxSize
				} else {
					v4 = float32FromFloat32(0)
				}
				x = float32(-pyramidHeight) + float32(boxSize*float32(j)) + v4
				y = float32FromFloat32(1) + float32((boxSize+boxSeparation)*float32(i))
				if i&int32(1) != 0 {
					v5 = halfBoxSize
				} else {
					v5 = float32FromFloat32(0)
				}
				z = float32(-pyramidHeight) + float32(boxSize*float32(k)) + v5
				(*(*BodyDef)(unsafe.Add(nil, bp+1608))).Position = Pos{
					X: x,
					Y: y,
					Z: z,
				}
				bodyId = b3CreateBody(tls, worldId, bp+1608)
				b3CreateHullShape(tls, bodyId, bp+1712, bp+912)
				goto _3
			_3:
				;
				k = k + 1
			}
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _CreateSmallPyramid(tls *_Stack, worldId WorldId, baseCount int32, extent float32, centerX float32, baseZ float32) {
	bp := tls.Alloc(912)
	defer tls.Free(912)
	var bodyId BodyId
	var i, j int32
	var x, y float32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* box at bp+216 */ BoxHull
	var _ /* shapeDef at bp+104 */ cShapeDef
	_, _, _, _, _ = bodyId, i, j, x, y
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Type1 = int32(b3_dynamicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp))).EnableSleep = boolUint8(false1 != 0)
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Density = float32FromFloat32(100)
	*(*BoxHull)(unsafe.Add(nil, bp+216)) = b3MakeBoxHull(tls, extent, extent, extent)
	i = 0
	for {
		if !(i < baseCount) {
			break
		}
		y = float32((float32(float32FromFloat32(2)*float32(i)) + float32FromFloat32(1)) * extent)
		j = i
		for {
			if !(j < baseCount) {
				break
			}
			x = float32((float32(i)+float32FromFloat32(1))*extent) + float32(float32(float32FromFloat32(2)*float32(j-i))*extent) + centerX - float32FromFloat32(0.5)
			(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
				X: x,
				Y: y,
				Z: baseZ,
			}
			bodyId = b3CreateBody(tls, worldId, bp)
			b3CreateHullShape(tls, bodyId, bp+104, bp+216)
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _CreateManyPyramids(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(912)
	defer tls.Free(912)
	var baseCount, columnCount, i, j, rowCount int32
	var baseWidth, baseZ, centerX, deltaZ, extent, groundExtent float32
	var groundId BodyId
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* box at bp+216 */ BoxHull
	var _ /* shapeDef at bp+104 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _ = baseCount, baseWidth, baseZ, centerX, columnCount, deltaZ, extent, groundExtent, groundId, i, j, rowCount
	baseCount = int32(10)
	extent = float32FromFloat32(0.5)
	rowCount = int32(14)
	columnCount = int32(14)
	groundExtent = float32(float32(extent*float32(columnCount)) * (float32(baseCount) + float32FromFloat32(1)))
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
		Y: -float32FromFloat32(1),
	}
	groundId = b3CreateBody(tls, worldId, bp)
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	*(*BoxHull)(unsafe.Add(nil, bp+216)) = b3MakeBoxHull(tls, groundExtent, float32FromFloat32(1), groundExtent)
	g_groundShapeId = b3CreateHullShape(tls, groundId, bp+104, bp+216)
	baseWidth = float32(float32(float32FromFloat32(2)*extent) * float32(baseCount))
	baseZ = -groundExtent + float32(float32FromFloat32(2)*extent)
	deltaZ = float32(float32FromFloat32(2)*(groundExtent-float32(float32FromFloat32(2)*extent))) / (float32(rowCount) - float32FromFloat32(1))
	i = 0
	for {
		if !(i < rowCount) {
			break
		}
		j = 0
		for {
			if !(j < columnCount) {
				break
			}
			centerX = -groundExtent + float32(float32(j)*(baseWidth+float32(float32FromFloat32(2)*extent))) + float32(float32FromFloat32(2)*extent)
			_CreateSmallPyramid(tls, worldId, baseCount, extent, centerX, baseZ)
			goto _2
		_2:
			;
			j = j + 1
		}
		baseZ = baseZ + deltaZ
		goto _1
	_1:
		;
		i = i + 1
	}
}

type _Group struct {
	Humans [3]_Human
}

type _RainData struct {
	Groups      uintptr
	GridMesh    uintptr
	TorusMesh   uintptr
	ColumnCount int32
	ColumnIndex int32
}

func _GetRainCapacity(tls *_Stack, capacity uintptr) {
}

func _CreateRain(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(224)
	defer tls.Free(224)
	var body BodyId
	var halfMeshGridRows, i, j int32
	var meshGridCellWidth, span float32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* shapeDef at bp+104 */ cShapeDef
	_, _, _, _, _, _ = body, halfMeshGridRows, i, j, meshGridCellWidth, span
	memset(tls, uintptr(unsafe.Pointer(&g_rainData)), 0, uint32(20))
	g_rainData.Groups = malloc(tls, uint32(uint32FromInt32(int32FromInt32(_RAIN_GRID_COUNT)*int32FromInt32(_RAIN_GRID_COUNT))*uint32FromInt64(5292)))
	memset(tls, g_rainData.Groups, 0, uint32(uint32FromInt32(int32FromInt32(_RAIN_GRID_COUNT)*int32FromInt32(_RAIN_GRID_COUNT))*uint32FromInt64(5292)))
	halfMeshGridRows = int32(4)
	meshGridCellWidth = float32FromFloat32(15) / float32(float32FromFloat32(2)*float32(halfMeshGridRows))
	g_rainData.GridMesh = b3CreateGridMesh(tls, int32(2)*halfMeshGridRows, int32(2)*halfMeshGridRows, meshGridCellWidth, int32(1), boolUint8(true1 != 0))
	g_rainData.TorusMesh = b3CreateTorusMesh(tls, int32(16), int32(16), float32(float32FromFloat32(0.25)*float32FromFloat32(15)), float32FromFloat32(1))
	span = float32(float32FromFloat32(15) * float32FromInt32(_RAIN_GRID_COUNT))
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position.X = float32(-float32FromFloat32(0.5)*span) + float32(float32FromFloat32(0.5)*float32FromFloat32(15))
	i = 0
	for {
		if !(i < int32(_RAIN_GRID_COUNT)) {
			break
		}
		(*(*BodyDef)(unsafe.Add(nil, bp))).Position.Z = float32(-float32FromFloat32(0.5)*span) + float32(float32FromFloat32(0.5)*float32FromFloat32(15))
		j = 0
		for {
			if !(j < int32(_RAIN_GRID_COUNT)) {
				break
			}
			body = b3CreateBody(tls, worldId, bp)
			b3CreateMeshShape(tls, body, bp+104, g_rainData.GridMesh, b3Vec3_one)
			b3CreateMeshShape(tls, body, bp+104, g_rainData.TorusMesh, b3Vec3_one)
			(*(*BodyDef)(unsafe.Add(nil, bp))).Position.Z += float32FromFloat32(15)
			goto _2
		_2:
			;
			j = j + 1
		}
		(*(*BodyDef)(unsafe.Add(nil, bp))).Position.X += float32FromFloat32(15)
		goto _1
	_1:
		;
		i = i + 1
	}
	// b3World_SetJointTuning( worldId, 60.0f, 1.0f );
}

func _DestroyRain(tls *_Stack) {
	b3DestroyMesh(tls, g_rainData.GridMesh)
	b3DestroyMesh(tls, g_rainData.TorusMesh)
	free(tls, g_rainData.Groups)
	g_rainData.Groups = uintptrFromInt32(0)
}

func _CreateGroup(tls *_Stack, worldId WorldId, rowIndex int32, columnIndex int32) {
	var colorize uint8
	var dampingRatio, frictionTorque, groupDistance, hertz, span float32
	var groupIndex, i int32
	var human uintptr
	var position Pos
	_, _, _, _, _, _, _, _, _, _ = colorize, dampingRatio, frictionTorque, groupDistance, groupIndex, hertz, human, i, position, span
	groupIndex = rowIndex*int32(_RAIN_GRID_COUNT) + columnIndex
	span = float32(float32FromInt32(_RAIN_GRID_COUNT) * float32FromFloat32(15))
	groupDistance = float32(float32FromFloat32(1)*span) / float32FromInt32(_RAIN_GRID_COUNT)
	position.X = float32(-float32FromFloat32(0.5)*span) + float32(groupDistance*(float32(columnIndex)+float32FromFloat32(0.5)))
	position.Y = float32FromFloat32(20)
	position.Z = float32(-float32FromFloat32(0.5)*span) + float32(groupDistance*(float32(rowIndex)+float32FromFloat32(0.5)))
	frictionTorque = float32FromFloat32(5)
	hertz = float32FromFloat32(1)
	dampingRatio = float32FromFloat32(0.7)
	colorize = boolUint8(false1 != 0)
	i = 0
	for {
		if !(i < int32(_RAIN_GROUP_SIZE)) {
			break
		}
		human = g_rainData.Groups + uintptr(groupIndex)*5292 + uintptr(i)*1764
		_CreateHuman(tls, human, worldId, position, frictionTorque, hertz, dampingRatio, groupIndex, uintptrFromInt32(0), colorize)
		position.X += float32FromFloat32(0.75)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _DestroyGroup(tls *_Stack, rowIndex int32, columnIndex int32) {
	var groupIndex, i int32
	_, _ = groupIndex, i
	groupIndex = rowIndex*int32(_RAIN_GRID_COUNT) + columnIndex
	i = 0
	for {
		if !(i < int32(_RAIN_GROUP_SIZE)) {
			break
		}
		_DestroyHuman(tls, g_rainData.Groups+uintptr(groupIndex)*5292+uintptr(i)*1764)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _StepRain(tls *_Stack, worldId WorldId, stepCount int32) {
	var delay, i, i1, increment, v2, v3, v4, v6 int32
	_, _, _, _, _, _, _, _ = delay, i, i1, increment, v2, v3, v4, v6
	delay = int32(0x2F)
	increment = int32(1)
	if stepCount&delay == 0 {
		if g_rainData.ColumnCount < int32(_RAIN_GRID_COUNT) {
			i = 0
			for {
				if !(i < int32(_RAIN_GRID_COUNT)) {
					break
				}
				_CreateGroup(tls, worldId, i, g_rainData.ColumnCount)
				goto _1
			_1:
				;
				i = i + increment
			}
			v2 = g_rainData.ColumnCount + increment
			v3 = int32(_RAIN_GRID_COUNT)
			if v2 < v3 {
				v6 = v2
			} else {
				v6 = v3
			}
			v4 = v6
			goto _5
		_5:
			g_rainData.ColumnCount = v4
		} else {
			i1 = 0
			for {
				if !(i1 < int32(_RAIN_GRID_COUNT)) {
					break
				}
				_DestroyGroup(tls, i1, g_rainData.ColumnIndex)
				_CreateGroup(tls, worldId, i1, g_rainData.ColumnIndex)
				goto _7
			_7:
				;
				i1 = i1 + increment
			}
			g_rainData.ColumnIndex = g_rainData.ColumnIndex + increment
			if g_rainData.ColumnIndex >= int32(_RAIN_GRID_COUNT) {
				g_rainData.ColumnIndex = 0
			}
		}
	}
}

// Static Floor: a huge grid of static box bodies with b3ShapeDef::invokeContactCreation = true,
// plus a small number of dynamic spheres that drop onto it staggered over time. The point of this
// benchmark is to exercise the b3BroadPhase move buffer at steady state when it was once populated
// with ~staticShapeCount entries and now sees only a handful of dynamic moves per step.

type _StaticFloorData struct {
	SpheresDropped int32
}

var g_staticFloorData _StaticFloorData

func _GetLargeWorldCapacity(tls *_Stack, capacity uintptr) {
	var floorCount, v1, v2, v3, v5 int32
	_, _, _, _, _ = floorCount, v1, v2, v3, v5
	floorCount = int32FromInt32(_STATIC_FLOOR_GRID) * int32FromInt32(_STATIC_FLOOR_GRID)
	(*Capacity)(unsafe.Pointer(capacity)).StaticShapeCount = floorCount
	(*Capacity)(unsafe.Pointer(capacity)).StaticBodyCount = floorCount
	(*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount = int32(_STATIC_FLOOR_SPHERES)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicBodyCount = int32(_STATIC_FLOOR_SPHERES)
	v1 = int32(1024)
	v2 = int32FromInt32(8) * int32FromInt32(_STATIC_FLOOR_SPHERES)
	if v1 > v2 {
		v5 = v1
	} else {
		v5 = v2
	}
	v3 = v5
	goto _4
_4:
	(*Capacity)(unsafe.Pointer(capacity)).ContactCount = v3
}

func _CreateLargeWorld(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(912)
	defer tls.Free(912)
	var body BodyId
	var cell, halfSpan, x, z float32
	var gridCount, i, j int32
	var _ /* bodyDef at bp+696 */ BodyDef
	var _ /* box at bp+0 */ BoxHull
	var _ /* shapeDef at bp+800 */ cShapeDef
	_, _, _, _, _, _, _, _ = body, cell, gridCount, halfSpan, i, j, x, z
	memset(tls, uintptr(unsafe.Pointer(&g_staticFloorData)), 0, uint32(4))
	cell = float32FromFloat32(10)
	gridCount = int32(_STATIC_FLOOR_GRID)
	halfSpan = float32(float32(float32FromFloat32(0.5)*cell) * float32(gridCount))
	*(*BoxHull)(unsafe.Add(nil, bp)) = b3MakeBoxHull(tls, float32(float32FromFloat32(0.5)*cell), float32FromFloat32(0.25), float32(float32FromFloat32(0.5)*cell))
	*(*BodyDef)(unsafe.Add(nil, bp+696)) = b3DefaultBodyDef(tls)
	*(*cShapeDef)(unsafe.Add(nil, bp+800)) = b3DefaultShapeDef(tls)
	// The trigger: every static shape gets buffered into the move set on creation.
	(*(*cShapeDef)(unsafe.Add(nil, bp+800))).InvokeContactCreation = boolUint8(true1 != 0)
	i = 0
	for {
		if !(i < gridCount) {
			break
		}
		x = -halfSpan + float32((float32(i)+float32FromFloat32(0.5))*cell)
		j = 0
		for {
			if !(j < gridCount) {
				break
			}
			z = -halfSpan + float32((float32(j)+float32FromFloat32(0.5))*cell)
			(*(*BodyDef)(unsafe.Add(nil, bp+696))).Position = Pos{
				X: x,
				Z: z,
			}
			body = b3CreateBody(tls, worldId, bp+696)
			b3CreateHullShape(tls, body, bp+800, bp)
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _StepLargeWorld(tls *_Stack, worldId WorldId, stepCount int32) {
	bp := tls.Alloc(240)
	defer tls.Free(240)
	var body BodyId
	var gi, gj, idx, side int32
	var halfSpan, inset, usable, x, z float32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* shapeDef at bp+104 */ cShapeDef
	var _ /* sphere at bp+216 */ Sphere
	_, _, _, _, _, _, _, _, _, _ = body, gi, gj, halfSpan, idx, inset, side, usable, x, z
	if g_staticFloorData.SpheresDropped >= int32(_STATIC_FLOOR_SPHERES) {
		return
	}
	if stepCount == 0 {
		return
	}
	if stepCount%int32(_STATIC_FLOOR_DROP_INTERVAL) != 0 {
		return
	}
	// Spread spheres in a coarse grid across the floor so they don't all pile on one box.
	side = int32(1)
	for side*side < int32(_STATIC_FLOOR_SPHERES) {
		side = side + int32(1)
	}
	idx = g_staticFloorData.SpheresDropped
	gi = idx % side
	gj = idx / side
	halfSpan = float32(float32(float32FromFloat32(0.5)*float32FromFloat32(10)) * float32FromInt32(_STATIC_FLOOR_GRID))
	// Confine drops to the inner 80% of the floor so spheres can't roll off the edge.
	inset = float32(float32(float32FromFloat32(0.1)*float32FromFloat32(2)) * halfSpan)
	usable = float32(float32FromFloat32(2)*halfSpan) - float32(float32FromFloat32(2)*inset)
	x = -halfSpan + inset + float32((float32(gi)+float32FromFloat32(0.5))*(usable/float32(side)))
	z = -halfSpan + inset + float32((float32(gj)+float32FromFloat32(0.5))*(usable/float32(side)))
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Type1 = int32(b3_dynamicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
		X: x,
		Y: float32FromFloat32(1.5),
		Z: z,
	}
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	*(*Sphere)(unsafe.Add(nil, bp+216)) = Sphere{
		Radius: float32FromFloat32(0.5),
	}
	body = b3CreateBody(tls, worldId, bp)
	b3CreateSphereShape(tls, body, bp+104, bp+216)
	g_staticFloorData.SpheresDropped += int32(1)
}

func _GetWasherCapacity(tls *_Stack, capacity uintptr) {
	(*Capacity)(unsafe.Pointer(capacity)).StaticShapeCount = int32(16)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount = int32(10000)
	(*Capacity)(unsafe.Pointer(capacity)).StaticBodyCount = int32(16)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicBodyCount = int32(10000)
	(*Capacity)(unsafe.Pointer(capacity)).ContactCount = int32(60000)
}

func _CreateWasher(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(2400)
	defer tls.Free(2400)
	var a11, a21, c, nd, p1, p11, p2, p21, p3, p31, p4, p41, p5, p51, p6, p61, p7, p71, p8, p81, pd, t1, t11, t2, t21, t3, t31, u1, u2, v1, v100, v16, v17, v18, v19, v2, v3, v33, v34, v35, v36, v38, v4, v40, v41, v43, v44, v45, v47, v49, v51, v52, v55, v56, v57, v58, v60, v62, v63, v65, v66, v67, v69, v71, v73, v74, v77, v78, v79, v80, v82, v84, v85, v87, v88, v89, v91, v93, v95, v96, v98 Vec3
	var a6, aa, angle, motorSpeed, r0, r1, r2, x, y, z, v10, v12, v20, v24, v25, v27, v39, v5, v50, v61, v72, v9 float32
	var bodyId, bodyId1, groundId BodyId
	var cs CosSin
	var gridCount, i, i1, j, k int32
	var hull, hull1 uintptr
	var kinematic, v22, v7 uint8
	var q2, q3, qo, v14, v29 Quat
	var v13, v28 bool
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+2176 */ BodyDef
	var _ /* bodyDef at bp+912 */ BodyDef
	var _ /* box at bp+104 */ BoxHull
	var _ /* cube at bp+1480 */ BoxHull
	var _ /* jointDef at bp+1320 */ RevoluteJointDef
	var _ /* points at bp+1128 */ [8]Vec3
	var _ /* points at bp+1224 */ [8]Vec3
	var _ /* shapeDef at bp+1016 */ cShapeDef
	var _ /* shapeDef at bp+2280 */ cShapeDef
	var _ /* shapeDef at bp+800 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a11, a21, a6, aa, angle, bodyId, bodyId1, c, cs, gridCount, groundId, hull, hull1, i, i1, j, k, kinematic, motorSpeed, nd, p1, p11, p2, p21, p3, p31, p4, p41, p5, p51, p6, p61, p7, p71, p8, p81, pd, q2, q3, qo, r0, r1, r2, t1, t11, t2, t21, t3, t31, u1, u2, x, y, z, v1, v10, v100, v12, v13, v14, v16, v17, v18, v19, v2, v20, v22, v24, v25, v27, v28, v29, v3, v33, v34, v35, v36, v38, v39, v4, v40, v41, v43, v44, v45, v47, v49, v5, v50, v51, v52, v55, v56, v57, v58, v60, v61, v62, v63, v65, v66, v67, v69, v7, v71, v72, v73, v74, v77, v78, v79, v80, v82, v84, v85, v87, v88, v89, v9, v91, v93, v95, v96, v98
	kinematic = boolUint8(true1 != 0)
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position.Y = -float32FromFloat32(1)
	groundId = b3CreateBody(tls, worldId, bp)
	*(*BoxHull)(unsafe.Add(nil, bp+104)) = b3MakeBoxHull(tls, float32FromFloat32(60), float32FromFloat32(1), float32FromFloat32(60))
	*(*cShapeDef)(unsafe.Add(nil, bp+800)) = b3DefaultShapeDef(tls)
	g_groundShapeId = b3CreateHullShape(tls, groundId, bp+800, bp+104)
	motorSpeed = float32FromFloat32(25)
	*(*BodyDef)(unsafe.Add(nil, bp+912)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+912))).Position = Pos{
		Y: float32FromFloat32(21),
	}
	if int32FromUint8(kinematic) == int32(true1) {
		(*(*BodyDef)(unsafe.Add(nil, bp+912))).Type1 = int32(b3_kinematicBody)
		(*(*BodyDef)(unsafe.Add(nil, bp+912))).AngularVelocity = Vec3{
			Z: float32(float32FromFloat32(3.14159265359) / float32FromFloat32(180) * motorSpeed),
		}
		(*(*BodyDef)(unsafe.Add(nil, bp+912))).LinearVelocity = Vec3{
			X: float32FromFloat32(0.001),
			Y: -float32FromFloat32(0.002),
		}
	} else {
		(*(*BodyDef)(unsafe.Add(nil, bp+912))).Type1 = int32(b3_dynamicBody)
	}
	bodyId = b3CreateBody(tls, worldId, bp+912)
	*(*cShapeDef)(unsafe.Add(nil, bp+1016)) = b3DefaultShapeDef(tls)
	r0 = float32FromFloat32(14)
	r1 = float32FromFloat32(16)
	r2 = float32FromFloat32(18)
	nd = Vec3{
		Z: -float32FromFloat32(10),
	}
	pd = Vec3{
		Z: float32FromFloat32(10),
	}
	angle = float32FromFloat32(3.14159265359) / float32FromFloat32(18)
	v1 = b3Vec3_axisZ
	v2 = v1
	v3 = v2
	v4 = v2
	v5 = float32(v3.X*v4.X) + float32(v3.Y*v4.Y) + float32(v3.Z*v4.Z)
	goto _6
_6:
	aa = v5
	v9 = float32FromFloat32(1) - aa
	if v9 < float32FromInt32(0) {
		v12 = -v9
	} else {
		v12 = v9
	}
	v10 = v12
	goto _11
_11:
	v7 = boolUint8(v10 < float32(float32FromFloat32(100)*float32FromFloat32(1.1920928955078125e-07)))
	goto _8
_8:
	;
	if v13 = !!(v7 != 0); !v13 {
		b3InternalAssert(tls, __ccgo_ts+43103, __ccgo_ts+6108, int32FromInt32(561))
	}
	_ = v13 || bool(int32FromInt32(0) != 0)
	cs = b3ComputeCosSin(tls, float32(float32FromFloat32(0.5)*angle))
	q2 = Quat{
		V: Vec3{
			X: float32(cs.Sine * v1.X),
			Y: float32(cs.Sine * v1.Y),
			Z: float32(cs.Sine * v1.Z),
		},
		S: cs.Cosine,
	}
	v14 = q2
	goto _15
_15:
	q3 = v14
	v16 = b3Vec3_axisZ
	v17 = v16
	v18 = v17
	v19 = v17
	v20 = float32(v18.X*v19.X) + float32(v18.Y*v19.Y) + float32(v18.Z*v19.Z)
	goto _21
_21:
	aa = v20
	v24 = float32FromFloat32(1) - aa
	if v24 < float32FromInt32(0) {
		v27 = -v24
	} else {
		v27 = v24
	}
	v25 = v27
	goto _26
_26:
	v22 = boolUint8(v25 < float32(float32FromFloat32(100)*float32FromFloat32(1.1920928955078125e-07)))
	goto _23
_23:
	;
	if v28 = !!(v22 != 0); !v28 {
		b3InternalAssert(tls, __ccgo_ts+43103, __ccgo_ts+6108, int32FromInt32(561))
	}
	_ = v28 || bool(int32FromInt32(0) != 0)
	cs = b3ComputeCosSin(tls, float32(float32FromFloat32(0.5)*float32(float32FromFloat32(0.1)*angle)))
	q2 = Quat{
		V: Vec3{
			X: float32(cs.Sine * v16.X),
			Y: float32(cs.Sine * v16.Y),
			Z: float32(cs.Sine * v16.Z),
		},
		S: cs.Cosine,
	}
	v29 = q2
	goto _30
_30:
	qo = v29
	u1 = Vec3{
		X: float32FromFloat32(1),
	}
	i = 0
	for {
		if !(i < int32(36)) {
			break
		}
		if i == int32(35) {
			u2 = Vec3{
				X: float32FromFloat32(1),
			}
		} else {
			v14 = q3
			v1 = u1
			v2 = v14.V
			v3 = v1
			c.X = float32(v2.Y*v3.Z) - float32(v2.Z*v3.Y)
			c.Y = float32(v2.Z*v3.X) - float32(v2.X*v3.Z)
			c.Z = float32(v2.X*v3.Y) - float32(v2.Y*v3.X)
			v4 = c
			goto _37
		_37:
			t1 = v4
			v16 = t1
			v5 = v14.S
			v17 = v1
			v18 = Vec3{
				X: v16.X + float32(v5*v17.X),
				Y: v16.Y + float32(v5*v17.Y),
				Z: v16.Z + float32(v5*v17.Z),
			}
			goto _42
		_42:
			t2 = v18
			v19 = v14.V
			v33 = t2
			c.X = float32(v19.Y*v33.Z) - float32(v19.Z*v33.Y)
			c.Y = float32(v19.Z*v33.X) - float32(v19.X*v33.Z)
			c.Z = float32(v19.X*v33.Y) - float32(v19.Y*v33.X)
			v34 = c
			goto _46
		_46:
			t3 = v34
			v36 = v1
			v9 = float32FromFloat32(2)
			v38 = t3
			v40 = Vec3{
				X: v36.X + float32(v9*v38.X),
				Y: v36.Y + float32(v9*v38.Y),
				Z: v36.Z + float32(v9*v38.Z),
			}
			goto _53
		_53:
			v35 = v40
			goto _48
		_48:
			u2 = v35
		}
		v14 = qo
		v1 = u1
		v2 = v14.V
		v3 = v1
		c.X = float32(v2.Y*v3.Z) - float32(v2.Z*v3.Y)
		c.Y = float32(v2.Z*v3.X) - float32(v2.X*v3.Z)
		c.Z = float32(v2.X*v3.Y) - float32(v2.Y*v3.X)
		v4 = c
		goto _59
	_59:
		t11 = v4
		v16 = t11
		v5 = v14.S
		v17 = v1
		v18 = Vec3{
			X: v16.X - float32(v5*v17.X),
			Y: v16.Y - float32(v5*v17.Y),
			Z: v16.Z - float32(v5*v17.Z),
		}
		goto _64
	_64:
		t21 = v18
		v19 = v14.V
		v33 = t21
		c.X = float32(v19.Y*v33.Z) - float32(v19.Z*v33.Y)
		c.Y = float32(v19.Z*v33.X) - float32(v19.X*v33.Z)
		c.Z = float32(v19.X*v33.Y) - float32(v19.Y*v33.X)
		v34 = c
		goto _68
	_68:
		t31 = v34
		v36 = v1
		v9 = float32FromFloat32(2)
		v38 = t31
		v40 = Vec3{
			X: v36.X + float32(v9*v38.X),
			Y: v36.Y + float32(v9*v38.Y),
			Z: v36.Z + float32(v9*v38.Z),
		}
		goto _75
	_75:
		v35 = v40
		goto _70
	_70:
		a11 = v35
		v29 = qo
		v41 = u2
		v43 = v29.V
		v44 = v41
		c.X = float32(v43.Y*v44.Z) - float32(v43.Z*v44.Y)
		c.Y = float32(v43.Z*v44.X) - float32(v43.X*v44.Z)
		c.Z = float32(v43.X*v44.Y) - float32(v43.Y*v44.X)
		v45 = c
		goto _81
	_81:
		t1 = v45
		v47 = t1
		v10 = v29.S
		v49 = v41
		v51 = Vec3{
			X: v47.X + float32(v10*v49.X),
			Y: v47.Y + float32(v10*v49.Y),
			Z: v47.Z + float32(v10*v49.Z),
		}
		goto _86
	_86:
		t2 = v51
		v52 = v29.V
		v55 = t2
		c.X = float32(v52.Y*v55.Z) - float32(v52.Z*v55.Y)
		c.Y = float32(v52.Z*v55.X) - float32(v52.X*v55.Z)
		c.Z = float32(v52.X*v55.Y) - float32(v52.Y*v55.X)
		v56 = c
		goto _90
	_90:
		t3 = v56
		v58 = v41
		v12 = float32FromFloat32(2)
		v60 = t3
		v62 = Vec3{
			X: v58.X + float32(v12*v60.X),
			Y: v58.Y + float32(v12*v60.Y),
			Z: v58.Z + float32(v12*v60.Z),
		}
		goto _97
	_97:
		v57 = v62
		goto _92
	_92:
		a21 = v57
		v63 = nd
		v20 = r1
		v65 = a11
		v66 = Vec3{
			X: v63.X + float32(v20*v65.X),
			Y: v63.Y + float32(v20*v65.Y),
			Z: v63.Z + float32(v20*v65.Z),
		}
		goto _102
	_102:
		p1 = v66
		v67 = nd
		v24 = r2
		v69 = a11
		v71 = Vec3{
			X: v67.X + float32(v24*v69.X),
			Y: v67.Y + float32(v24*v69.Y),
			Z: v67.Z + float32(v24*v69.Z),
		}
		goto _107
	_107:
		p2 = v71
		v73 = nd
		v25 = r1
		v74 = a21
		v77 = Vec3{
			X: v73.X + float32(v25*v74.X),
			Y: v73.Y + float32(v25*v74.Y),
			Z: v73.Z + float32(v25*v74.Z),
		}
		goto _112
	_112:
		p3 = v77
		v78 = nd
		v27 = r2
		v79 = a21
		v80 = Vec3{
			X: v78.X + float32(v27*v79.X),
			Y: v78.Y + float32(v27*v79.Y),
			Z: v78.Z + float32(v27*v79.Z),
		}
		goto _117
	_117:
		p4 = v80
		v82 = pd
		v39 = r1
		v84 = a11
		v85 = Vec3{
			X: v82.X + float32(v39*v84.X),
			Y: v82.Y + float32(v39*v84.Y),
			Z: v82.Z + float32(v39*v84.Z),
		}
		goto _122
	_122:
		p5 = v85
		v87 = pd
		v50 = r2
		v88 = a11
		v89 = Vec3{
			X: v87.X + float32(v50*v88.X),
			Y: v87.Y + float32(v50*v88.Y),
			Z: v87.Z + float32(v50*v88.Z),
		}
		goto _127
	_127:
		p6 = v89
		v91 = pd
		v61 = r1
		v93 = a21
		v95 = Vec3{
			X: v91.X + float32(v61*v93.X),
			Y: v91.Y + float32(v61*v93.Y),
			Z: v91.Z + float32(v61*v93.Z),
		}
		goto _132
	_132:
		p7 = v95
		v96 = pd
		v72 = r2
		v98 = a21
		v100 = Vec3{
			X: v96.X + float32(v72*v98.X),
			Y: v96.Y + float32(v72*v98.Y),
			Z: v96.Z + float32(v72*v98.Z),
		}
		goto _137
	_137:
		p8 = v100
		*(*[8]Vec3)(unsafe.Add(nil, bp+1128)) = [8]Vec3{
			0: p1,
			1: p2,
			2: p3,
			3: p4,
			4: p5,
			5: p6,
			6: p7,
			7: p8,
		}
		hull = b3CreateHull(tls, bp+1128, int32(8), int32(8))
		b3CreateHullShape(tls, bodyId, bp+1016, hull)
		b3DestroyHull(tls, hull)
		if i%int32(9) == 0 {
			v1 = nd
			v5 = r0
			v2 = u1
			v3 = Vec3{
				X: v1.X + float32(v5*v2.X),
				Y: v1.Y + float32(v5*v2.Y),
				Z: v1.Z + float32(v5*v2.Z),
			}
			goto _142
		_142:
			p11 = v3
			v4 = nd
			v9 = r1
			v16 = u1
			v17 = Vec3{
				X: v4.X + float32(v9*v16.X),
				Y: v4.Y + float32(v9*v16.Y),
				Z: v4.Z + float32(v9*v16.Z),
			}
			goto _147
		_147:
			p21 = v17
			v18 = nd
			v10 = r0
			v19 = u2
			v33 = Vec3{
				X: v18.X + float32(v10*v19.X),
				Y: v18.Y + float32(v10*v19.Y),
				Z: v18.Z + float32(v10*v19.Z),
			}
			goto _152
		_152:
			p31 = v33
			v34 = nd
			v12 = r1
			v35 = u2
			v36 = Vec3{
				X: v34.X + float32(v12*v35.X),
				Y: v34.Y + float32(v12*v35.Y),
				Z: v34.Z + float32(v12*v35.Z),
			}
			goto _157
		_157:
			p41 = v36
			v38 = pd
			v20 = r0
			v40 = u1
			v41 = Vec3{
				X: v38.X + float32(v20*v40.X),
				Y: v38.Y + float32(v20*v40.Y),
				Z: v38.Z + float32(v20*v40.Z),
			}
			goto _162
		_162:
			p51 = v41
			v43 = pd
			v24 = r1
			v44 = u1
			v45 = Vec3{
				X: v43.X + float32(v24*v44.X),
				Y: v43.Y + float32(v24*v44.Y),
				Z: v43.Z + float32(v24*v44.Z),
			}
			goto _167
		_167:
			p61 = v45
			v47 = pd
			v25 = r0
			v49 = u2
			v51 = Vec3{
				X: v47.X + float32(v25*v49.X),
				Y: v47.Y + float32(v25*v49.Y),
				Z: v47.Z + float32(v25*v49.Z),
			}
			goto _172
		_172:
			p71 = v51
			v52 = pd
			v27 = r1
			v55 = u2
			v56 = Vec3{
				X: v52.X + float32(v27*v55.X),
				Y: v52.Y + float32(v27*v55.Y),
				Z: v52.Z + float32(v27*v55.Z),
			}
			goto _177
		_177:
			p81 = v56
			*(*[8]Vec3)(unsafe.Add(nil, bp+1224)) = [8]Vec3{
				0: p11,
				1: p21,
				2: p31,
				3: p41,
				4: p51,
				5: p61,
				6: p71,
				7: p81,
			}
			hull1 = b3CreateHull(tls, bp+1224, int32(8), int32(8))
			b3CreateHullShape(tls, bodyId, bp+1016, hull1)
			b3DestroyHull(tls, hull1)
		}
		u1 = u2
		goto _31
	_31:
		;
		i = i + 1
	}
	if int32FromUint8(kinematic) == false1 {
		*(*RevoluteJointDef)(unsafe.Add(nil, bp+1320)) = b3DefaultRevoluteJointDef(tls)
		(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1320))).Base.BodyIdA = groundId
		(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1320))).Base.BodyIdB = bodyId
		(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1320))).Base.LocalFrameA.P.Y = float32FromFloat32(10)
		(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1320))).MotorSpeed = float32(float32FromFloat32(3.14159265359) / float32FromFloat32(180) * motorSpeed)
		(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1320))).MaxMotorTorque = float32FromFloat32(1e+08)
		(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1320))).EnableMotor = boolUint8(true1 != 0)
		b3CreateRevoluteJoint(tls, worldId, bp+1320)
	}
	gridCount = int32(20)
	a6 = float32FromFloat32(0.2)
	*(*BoxHull)(unsafe.Add(nil, bp+1480)) = b3MakeBoxHull(tls, a6, a6, a6)
	*(*BodyDef)(unsafe.Add(nil, bp+2176)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+2176))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+2280)) = b3DefaultShapeDef(tls)
	x = float32(float32(-float32FromFloat32(2)*a6) * float32(gridCount))
	i1 = 0
	for {
		if !(i1 < gridCount) {
			break
		}
		y = float32(float32(-float32FromFloat32(2)*a6)*float32(gridCount)) + float32FromFloat32(21)
		j = 0
		for {
			if !(j < gridCount) {
				break
			}
			z = float32(float32(-float32FromFloat32(2)*a6) * float32(gridCount))
			k = 0
			for {
				if !(k < gridCount) {
					break
				}
				(*(*BodyDef)(unsafe.Add(nil, bp+2176))).Position = Pos{
					X: x,
					Y: y,
					Z: z,
				}
				bodyId1 = b3CreateBody(tls, worldId, bp+2176)
				b3CreateHullShape(tls, bodyId1, bp+2280, bp+1480)
				z = z + float32(float32FromFloat32(4)*a6)
				goto _180
			_180:
				;
				k = k + 1
			}
			y = y + float32(float32FromFloat32(4)*a6)
			goto _179
		_179:
			;
			j = j + 1
		}
		x = x + float32(float32FromFloat32(4)*a6)
		goto _178
	_178:
		;
		i1 = i1 + 1
	}
}

func _CreateTrees(tls *_Stack, worldId WorldId, scale int32, useHeightField uint8) {
	bp := tls.Alloc(256)
	defer tls.Free(256)
	var aa, amplitude, angularVelocity, cellWidth, columnHz, l, omegaX, omegaZ, r, rowHz, sx, sz, tilt, velocityScale, y, yTilt, z, v10, v12, v5, v9 float32
	var bodyCount, bodyIndex, countX, countZ, hullCount, i, i1, ix, iz, shapeIndex, xCount, zCount int32
	var bodyId, groundId BodyId
	var c, corner, omega, t1, t2, t3, v1, v11, v17, v18, v19, v2, v20, v22, v24, v25, v27, v28, v29, v3, v4 Vec3
	var center, v43, v44 Pos
	var cs, cs1 CosSin
	var heights, materialIndices uintptr
	var hulls [22]uintptr
	var q1, v14 Quat
	var v13 bool
	var v7 uint8
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* hfDef at bp+216 */ HeightFieldDef
	var _ /* shapeDef at bp+104 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aa, amplitude, angularVelocity, bodyCount, bodyId, bodyIndex, c, cellWidth, center, columnHz, corner, countX, countZ, cs, cs1, groundId, heights, hullCount, hulls, i, i1, ix, iz, l, materialIndices, omega, omegaX, omegaZ, q1, r, rowHz, shapeIndex, sx, sz, t1, t2, t3, tilt, v1, velocityScale, xCount, y, yTilt, z, zCount, v11, v10, v12, v13, v14, v17, v18, v19, v2, v20, v22, v24, v25, v27, v28, v29, v3, v4, v43, v44, v5, v7, v9
	memset(tls, uintptr(unsafe.Pointer(&g_treeData)), 0, uint32(8))
	// float tilt = 0.15f * B3_PI;
	tilt = float32(float32FromFloat32(0) * float32FromFloat32(3.14159265359))
	xCount = scale * int32(150)
	// int zCount = BENCHMARK_DEBUG ? 100 : 400;
	zCount = scale * int32(200)
	cellWidth = float32FromFloat32(1) / float32(scale)
	amplitude = float32FromFloat32(0.4)
	rowHz = float32FromFloat32(0.05)
	columnHz = float32FromFloat32(0.1)
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{}
	v11 = Vec3{
		X: float32FromFloat32(1),
	}
	v2 = v11
	v3 = v2
	v4 = v2
	v5 = float32(v3.X*v4.X) + float32(v3.Y*v4.Y) + float32(v3.Z*v4.Z)
	goto _6
_6:
	aa = v5
	v9 = float32FromFloat32(1) - aa
	if v9 < float32FromInt32(0) {
		v12 = -v9
	} else {
		v12 = v9
	}
	v10 = v12
	goto _11
_11:
	v7 = boolUint8(v10 < float32(float32FromFloat32(100)*float32FromFloat32(1.1920928955078125e-07)))
	goto _8
_8:
	;
	if v13 = !!(v7 != 0); !v13 {
		b3InternalAssert(tls, __ccgo_ts+43103, __ccgo_ts+6108, int32FromInt32(561))
	}
	_ = v13 || bool(int32FromInt32(0) != 0)
	cs = b3ComputeCosSin(tls, float32(float32FromFloat32(0.5)*tilt))
	q1 = Quat{
		V: Vec3{
			X: float32(cs.Sine * v11.X),
			Y: float32(cs.Sine * v11.Y),
			Z: float32(cs.Sine * v11.Z),
		},
		S: cs.Cosine,
	}
	v14 = q1
	goto _15
_15:
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = v14
	if useHeightField != 0 {
		corner = Vec3{
			X: float32(float32(-float32FromFloat32(0.5)*cellWidth) * float32(xCount)),
			Z: float32(float32(-float32FromFloat32(0.5)*cellWidth) * float32(zCount)),
		}
		v14 = (*(*BodyDef)(unsafe.Add(nil, bp))).Rotation
		v11 = corner
		v2 = v14.V
		v3 = v11
		c.X = float32(v2.Y*v3.Z) - float32(v2.Z*v3.Y)
		c.Y = float32(v2.Z*v3.X) - float32(v2.X*v3.Z)
		c.Z = float32(v2.X*v3.Y) - float32(v2.Y*v3.X)
		v4 = c
		goto _21
	_21:
		t1 = v4
		v17 = t1
		v5 = v14.S
		v18 = v11
		v19 = Vec3{
			X: v17.X + float32(v5*v18.X),
			Y: v17.Y + float32(v5*v18.Y),
			Z: v17.Z + float32(v5*v18.Z),
		}
		goto _26
	_26:
		t2 = v19
		v20 = v14.V
		v22 = t2
		c.X = float32(v20.Y*v22.Z) - float32(v20.Z*v22.Y)
		c.Y = float32(v20.Z*v22.X) - float32(v20.X*v22.Z)
		c.Z = float32(v20.X*v22.Y) - float32(v20.Y*v22.X)
		v24 = c
		goto _30
	_30:
		t3 = v24
		v27 = v11
		v9 = float32FromFloat32(2)
		v28 = t3
		v29 = Vec3{
			X: v27.X + float32(v9*v28.X),
			Y: v27.Y + float32(v9*v28.Y),
			Z: v27.Z + float32(v9*v28.Z),
		}
		goto _37
	_37:
		v25 = v29
		goto _32
	_32:
		corner = v25
		(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
			X: corner.X,
			Y: corner.Y,
			Z: corner.Z,
		}
	}
	groundId = b3CreateBody(tls, worldId, bp)
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	if useHeightField != 0 {
		countX = xCount + int32(1)
		countZ = zCount + int32(1)
		heights = malloc(tls, uint32(uint32FromInt32(countX*countZ)*uint32(4)))
		materialIndices = calloc(tls, uint32FromInt32(xCount*zCount), uint32(1))
		omegaX = float32(float32(float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))*columnHz) * cellWidth)
		omegaZ = float32(float32(float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))*rowHz) * cellWidth)
		iz = 0
		for {
			if !(iz < countZ) {
				break
			}
			sz = b3ComputeCosSin(tls, float32(omegaZ*float32(iz))).Sine
			ix = 0
			for {
				if !(ix < countX) {
					break
				}
				sx = b3ComputeCosSin(tls, float32(omegaX*float32(ix))).Sine
				*(*float32)(unsafe.Add(nil, heights+uintptr(iz*countX+ix)*4)) = float32(sx * sz)
				goto _39
			_39:
				;
				ix = ix + 1
			}
			goto _38
		_38:
			;
			iz = iz + 1
		}
		*(*HeightFieldDef)(unsafe.Add(nil, bp+216)) = HeightFieldDef{}
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).heights = heights
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).materialIndices = materialIndices
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).Scale = Vec3{
			X: cellWidth,
			Y: amplitude,
			Z: cellWidth,
		}
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).CountX = countX
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).CountZ = countZ
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).GlobalMinimumHeight = -float32FromFloat32(1)
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).GlobalMaximumHeight = float32FromFloat32(1)
		(*(*HeightFieldDef)(unsafe.Add(nil, bp+216))).ClockwiseWinding = boolUint8(false1 != 0)
		g_treeData.HeightField = b3CreateHeightField(tls, bp+216)
		free(tls, heights)
		free(tls, materialIndices)
		b3CreateHeightFieldShape(tls, groundId, bp+104, g_treeData.HeightField)
	} else {
		g_treeData.MeshData = b3CreateWaveMesh(tls, xCount, zCount, cellWidth, amplitude, rowHz, columnHz)
		b3CreateMeshShape(tls, groundId, bp+104, g_treeData.MeshData, b3Vec3_one)
	}
	(*(*BodyDef)(unsafe.Add(nil, bp))).Type1 = int32(b3_dynamicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp))).SleepThreshold = float32FromFloat32(0.2)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Rotation = b3Quat_identity
	bodyCount = int32(50)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.9)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.RollingResistance = float32FromFloat32(0.05)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).UpdateBodyMass = boolUint8(false1 != 0)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Density = float32FromFloat32(1)
	hullCount = int32(22)
	hulls = [22]uintptr{}
	y = float32FromFloat32(1)
	r = float32FromFloat32(0.75)
	l = float32FromFloat32(1.5)
	i = 0
	for {
		if !(i < hullCount) {
			break
		}
		hulls[i] = b3CreateCylinder(tls, l+float32(float32FromFloat32(2)*r), r, y-r, int32(6))
		y = y + (l + float32(float32FromFloat32(2)*r))
		r = float32(float32FromFloat32(0.95) * r)
		goto _40
	_40:
		;
		i = i + 1
	}
	angularVelocity = -float32FromFloat32(0.5)
	z = -float32FromFloat32(70)
	cs1 = b3ComputeCosSin(tls, tilt)
	yTilt = cs1.Sine / cs1.Cosine
	bodyIndex = 0
	for {
		if !(bodyIndex < bodyCount) {
			break
		}
		(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
			Y: float32FromFloat32(1) - float32(z*yTilt),
			Z: z,
		}
		bodyId = b3CreateBody(tls, worldId, bp)
		shapeIndex = 0
		for {
			if !(shapeIndex < int32(22)) {
				break
			}
			// Random rotation provided no benefit to behavior.
			// float angle = B3_PI * RandomFloat();
			// b3Transform xf;
			// xf.p = b3Vec3_zero;
			// xf.q = b3MakeQuatFromAxisAngle( (b3Vec3){ 0.0f, 1.0f, 0.0f }, angle );
			// b3Vec3 scale = {1.0f, 1.0f, 1.0f};
			// b3CreateTransformedHullShape( bodyId, &shapeDef, hulls[shapeIndex], xf, scale );
			b3CreateHullShape(tls, bodyId, bp+104, hulls[shapeIndex])
			goto _42
		_42:
			;
			shapeIndex = shapeIndex + 1
		}
		velocityScale = float32FromFloat32(0.5) + float32(float32FromFloat32(0.5)*float32(bodyIndex))/float32(bodyCount)
		b3Body_ApplyMassFromShapes(tls, bodyId)
		center = b3Body_GetWorldCenter(tls, bodyId)
		omega = Vec3{
			Z: float32(velocityScale * angularVelocity),
		}
		v43 = center
		v44 = (*(*BodyDef)(unsafe.Add(nil, bp))).Position
		v11 = Vec3{
			X: v43.X - v44.X,
			Y: v43.Y - v44.Y,
			Z: v43.Z - v44.Z,
		}
		goto _46
	_46:
		v2 = omega
		v3 = v11
		c.X = float32(v2.Y*v3.Z) - float32(v2.Z*v3.Y)
		c.Y = float32(v2.Z*v3.X) - float32(v2.X*v3.Z)
		c.Z = float32(v2.X*v3.Y) - float32(v2.Y*v3.X)
		v4 = c
		goto _50
	_50:
		v1 = v4
		b3Body_SetAngularVelocity(tls, bodyId, omega)
		b3Body_SetLinearVelocity(tls, bodyId, v1)
		z = z + float32FromFloat32(3)
		angularVelocity = -angularVelocity
		goto _41
	_41:
		;
		bodyIndex = bodyIndex + 1
	}
	i1 = 0
	for {
		if !(i1 < hullCount) {
			break
		}
		b3DestroyHull(tls, hulls[i1])
		goto _51
	_51:
		;
		i1 = i1 + 1
	}
}

func _CreateTrees25(tls *_Stack, worldId WorldId) {
	_CreateTrees(tls, worldId, int32(4), boolUint8(false1 != 0))
}

func _CreateTrees50(tls *_Stack, worldId WorldId) {
	_CreateTrees(tls, worldId, int32(2), boolUint8(false1 != 0))
}

func _CreateTrees100(tls *_Stack, worldId WorldId) {
	_CreateTrees(tls, worldId, int32(1), boolUint8(false1 != 0))
}

func _CreateTrees25HeightField(tls *_Stack, worldId WorldId) {
	_CreateTrees(tls, worldId, int32(4), boolUint8(true1 != 0))
}

func _CreateTrees50HeightField(tls *_Stack, worldId WorldId) {
	_CreateTrees(tls, worldId, int32(2), boolUint8(true1 != 0))
}

func _CreateTrees100HeightField(tls *_Stack, worldId WorldId) {
	_CreateTrees(tls, worldId, int32(1), boolUint8(true1 != 0))
}

func _DestroyTrees(tls *_Stack) {
	if g_treeData.MeshData != uintptrFromInt32(0) {
		b3DestroyMesh(tls, g_treeData.MeshData)
	}
	if g_treeData.HeightField != uintptrFromInt32(0) {
		b3DestroyHeightField(tls, g_treeData.HeightField)
	}
	memset(tls, uintptr(unsafe.Pointer(&g_treeData)), 0, uint32(8))
}

func _CreateMeshDropBenchmark(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(1136)
	defer tls.Free(1136)
	var angularVelocity, linearVelocity, v, v20, v39 Vec3
	var bodyId, groundId BodyId
	var borderCount, gridCount, i, j, meshGridCount, v11, v16, v25, v30, v35, v6 int32
	var cellWidth, columnHz, groundAmplitude, offset, r, rowHz, spacing, v10, v13, v15, v18, v22, v23, v24, v27, v29, v3, v32, v34, v37, v4, v5, v8 float32
	var x uint32_t
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+912 */ BodyDef
	var _ /* box at bp+216 */ BoxHull
	var _ /* shapeDef at bp+1016 */ cShapeDef
	var _ /* shapeDef at bp+104 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = angularVelocity, bodyId, borderCount, cellWidth, columnHz, gridCount, groundAmplitude, groundId, i, j, linearVelocity, meshGridCount, offset, r, rowHz, spacing, v, x, v10, v11, v13, v15, v16, v18, v20, v22, v23, v24, v25, v27, v29, v3, v30, v32, v34, v35, v37, v39, v4, v5, v6, v8
	memset(tls, uintptr(unsafe.Pointer(&g_meshDropData)), 0, uint32(4))
	meshGridCount = int32(120)
	borderCount = int32(10)
	cellWidth = float32FromFloat32(1)
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	groundId = b3CreateBody(tls, worldId, bp)
	rowHz = float32FromFloat32(0.1)
	columnHz = float32FromFloat32(0.2)
	groundAmplitude = float32FromFloat32(0.5)
	g_meshDropData.MeshData = b3CreateWaveMesh(tls, meshGridCount, meshGridCount, cellWidth, groundAmplitude, rowHz, columnHz)
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).Filter.CategoryBits = uint64(1)
	b3CreateMeshShape(tls, groundId, bp+104, g_meshDropData.MeshData, b3Vec3_one)
	*(*BoxHull)(unsafe.Add(nil, bp+216)) = b3MakeBoxHull(tls, float32FromFloat32(0.02), float32FromFloat32(0.2), float32FromFloat32(0.04))
	*(*BodyDef)(unsafe.Add(nil, bp+912)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+912))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+1016)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1016))).BaseMaterial.RollingResistance = float32FromFloat32(0.1)
	// Don't allow shapes to collide with each other.
	(*(*cShapeDef)(unsafe.Add(nil, bp+1016))).Filter.CategoryBits = uint64(2)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1016))).Filter.MaskBits = uint64(1)
	g_randomSeed = uint32(3963634789)
	gridCount = int32(100)
	spacing = float32(cellWidth*float32(meshGridCount-int32FromInt32(2)*borderCount)) / float32(gridCount)
	offset = float32(float32(float32FromFloat32(0.5)*spacing) * float32(int32FromInt32(1)-gridCount))
	i = 0
	for {
		if !(i < gridCount) {
			break
		}
		j = 0
		for {
			if !(j < gridCount) {
				break
			}
			v3 = -float32FromFloat32(1)
			v4 = float32FromFloat32(1)
			v5 = v3
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v6 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _7
		_7:
			r = float32(v6 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v4-v5)*r) + v5
			v8 = r
			goto _9
		_9:
			v.X = v8
			v10 = v3
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v11 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _12
		_12:
			r = float32(v11 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v4-v10)*r) + v10
			v13 = r
			goto _14
		_14:
			v.Y = v13
			v15 = v3
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v16 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _17
		_17:
			r = float32(v16 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v4-v15)*r) + v15
			v18 = r
			goto _19
		_19:
			v.Z = v18
			v20 = v
			goto _21
		_21:
			linearVelocity = v20
			v22 = -float32FromFloat32(5)
			v23 = float32FromFloat32(5)
			v24 = v22
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v25 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _26
		_26:
			r = float32(v25 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v23-v24)*r) + v24
			v27 = r
			goto _28
		_28:
			v.X = v27
			v29 = v22
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v30 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _31
		_31:
			r = float32(v30 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v23-v29)*r) + v29
			v32 = r
			goto _33
		_33:
			v.Y = v32
			v34 = v22
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v35 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _36
		_36:
			r = float32(v35 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v23-v34)*r) + v34
			v37 = r
			goto _38
		_38:
			v.Z = v37
			v39 = v
			goto _40
		_40:
			angularVelocity = v39
			(*(*BodyDef)(unsafe.Add(nil, bp+912))).Position = Pos{
				X: offset + float32(spacing*float32(i)),
				Y: float32FromFloat32(5),
				Z: offset + float32(spacing*float32(j)),
			}
			(*(*BodyDef)(unsafe.Add(nil, bp+912))).LinearVelocity = linearVelocity
			(*(*BodyDef)(unsafe.Add(nil, bp+912))).AngularVelocity = angularVelocity
			bodyId = b3CreateBody(tls, worldId, bp+912)
			b3CreateHullShape(tls, bodyId, bp+1016, bp+216)
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _DestroyMeshDropBenchmark(tls *_Stack) {
	b3DestroyMesh(tls, g_meshDropData.MeshData)
	memset(tls, uintptr(unsafe.Pointer(&g_meshDropData)), 0, uint32(4))
}

type _JunkyardData struct {
	PusherId BodyId
	Degrees  float32
	Radius   float32
}

func _CreateJunkyard(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(4128)
	defer tls.Free(4128)
	var X, Y, Z, count int32
	var bodyId, groundId BodyId
	var height, mHeight float32
	var hull, rockHull uintptr
	var offset, offset1, offset2, offset3 Vec3
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+3696 */ BodyDef
	var _ /* bodyDef at bp+3912 */ BodyDef
	var _ /* box at bp+1608 */ BoxHull
	var _ /* box at bp+216 */ BoxHull
	var _ /* box at bp+2304 */ BoxHull
	var _ /* box at bp+3000 */ BoxHull
	var _ /* box at bp+912 */ BoxHull
	var _ /* shapeDef at bp+104 */ cShapeDef
	var _ /* shapeDef at bp+3800 */ cShapeDef
	var _ /* shapeDef at bp+4016 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = X, Y, Z, bodyId, count, groundId, height, hull, mHeight, offset, offset1, offset2, offset3, rockHull
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position.Y = -float32FromFloat32(1)
	groundId = b3CreateBody(tls, worldId, bp)
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	*(*BoxHull)(unsafe.Add(nil, bp+216)) = b3MakeBoxHull(tls, float32FromFloat32(120), float32FromFloat32(1), float32FromFloat32(120))
	g_groundShapeId = b3CreateHullShape(tls, groundId, bp+104, bp+216)
	offset = Vec3{
		X: -float32FromFloat32(50),
		Y: float32FromFloat32(8),
	}
	*(*BoxHull)(unsafe.Add(nil, bp+912)) = b3MakeOffsetBoxHull(tls, float32FromFloat32(1), float32FromFloat32(8), float32FromFloat32(50), offset)
	b3CreateHullShape(tls, groundId, bp+104, bp+912)
	offset1 = Vec3{
		X: float32FromFloat32(50),
		Y: float32FromFloat32(8),
	}
	*(*BoxHull)(unsafe.Add(nil, bp+1608)) = b3MakeOffsetBoxHull(tls, float32FromFloat32(1), float32FromFloat32(8), float32FromFloat32(50), offset1)
	b3CreateHullShape(tls, groundId, bp+104, bp+1608)
	offset2 = Vec3{
		Y: float32FromFloat32(8),
		Z: -float32FromFloat32(50),
	}
	*(*BoxHull)(unsafe.Add(nil, bp+2304)) = b3MakeOffsetBoxHull(tls, float32FromFloat32(50), float32FromFloat32(8), float32FromFloat32(1), offset2)
	b3CreateHullShape(tls, groundId, bp+104, bp+2304)
	offset3 = Vec3{
		Y: float32FromFloat32(8),
		Z: float32FromFloat32(50),
	}
	*(*BoxHull)(unsafe.Add(nil, bp+3000)) = b3MakeOffsetBoxHull(tls, float32FromFloat32(50), float32FromFloat32(8), float32FromFloat32(1), offset3)
	b3CreateHullShape(tls, groundId, bp+104, bp+3000)
	rockHull = b3CreateRock(tls, float32FromFloat32(1.5))
	count = int32(24)
	height = float32FromFloat32(24)
	*(*BodyDef)(unsafe.Add(nil, bp+3696)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+3696))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+3800)) = b3DefaultShapeDef(tls)
	Y = 0
	for {
		if !(Y < count) {
			break
		}
		X = 0
		for {
			if !(X <= int32(20)) {
				break
			}
			Z = 0
			for {
				if !(Z <= int32(20)) {
					break
				}
				(*(*BodyDef)(unsafe.Add(nil, bp+3696))).Position.X = -float32FromFloat32(40) + float32(float32FromFloat32(4)*float32(X))
				(*(*BodyDef)(unsafe.Add(nil, bp+3696))).Position.Y = float32(float32FromFloat32(4)*float32(Y)) + height + float32FromFloat32(1)
				(*(*BodyDef)(unsafe.Add(nil, bp+3696))).Position.Z = -float32FromFloat32(40) + float32(float32FromFloat32(4)*float32(Z))
				bodyId = b3CreateBody(tls, worldId, bp+3696)
				b3CreateHullShape(tls, bodyId, bp+3800, rockHull)
				goto _3
			_3:
				;
				Z = Z + 1
			}
			goto _2
		_2:
			;
			X = X + 1
		}
		goto _1
	_1:
		;
		Y = Y + 1
	}
	b3DestroyHull(tls, rockHull)
	g_junkyardData.Radius = float32FromFloat32(35)
	mHeight = float32FromFloat32(24)
	hull = b3CreateCylinder(tls, mHeight, float32FromFloat32(4), float32FromFloat32(0), int32(16))
	*(*BodyDef)(unsafe.Add(nil, bp+3912)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+3912))).Type1 = int32(b3_kinematicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp+3912))).Position = Pos{
		X: g_junkyardData.Radius,
	}
	g_junkyardData.PusherId = b3CreateBody(tls, worldId, bp+3912)
	g_junkyardData.Degrees = float32FromFloat32(0)
	*(*cShapeDef)(unsafe.Add(nil, bp+4016)) = b3DefaultShapeDef(tls)
	b3CreateHullShape(tls, g_junkyardData.PusherId, bp+4016, hull)
	b3DestroyHull(tls, hull)
}

func _GetJunkyardCapacity(tls *_Stack, capacity uintptr) {
	(*Capacity)(unsafe.Pointer(capacity)).StaticShapeCount = int32(16)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount = int32FromInt32(20)*int32FromInt32(20)*int32FromInt32(24) + int32FromInt32(1)
	(*Capacity)(unsafe.Pointer(capacity)).StaticBodyCount = int32(16)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicBodyCount = int32FromInt32(20)*int32FromInt32(20)*int32FromInt32(24) + int32FromInt32(1)
	(*Capacity)(unsafe.Pointer(capacity)).ContactCount = int32FromInt32(250) * int32FromInt32(1024)
}

func _StepJunkyard(tls *_Stack, worldId WorldId, stepCount int32) {
	var cs CosSin
	var omega, r, timeStep float32
	var target WorldTransform
	var targetPos Pos
	_, _, _, _, _, _ = cs, omega, r, target, targetPos, timeStep
	_ = worldId
	_ = stepCount
	timeStep = float32FromFloat32(1) / float32FromFloat32(60)
	omega = -float32FromFloat32(6)
	g_junkyardData.Degrees += float32(omega * timeStep)
	cs = b3ComputeCosSin(tls, float32(g_junkyardData.Degrees*float32FromFloat32(3.14159265359))/float32FromFloat32(180))
	r = g_junkyardData.Radius
	targetPos = Pos{
		X: float32(r * cs.Cosine),
		Z: float32(r * cs.Sine),
	}
	target = WorldTransform{
		P: targetPos,
		Q: b3Quat_identity,
	}
	b3Body_SetTargetTransform(tls, g_junkyardData.PusherId, target, timeStep, boolUint8(false1 != 0))
}

// Huge pile of large convexes, ported from PEEL. Each convex is the hull of 32 random points on a
// sphere. A fixed LCG seed makes the hull identical across runs so results compare directly.

func _GetConvexPileCapacity(tls *_Stack, capacity uintptr) {
	(*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount = int32(5120)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicBodyCount = int32(5120)
	(*Capacity)(unsafe.Pointer(capacity)).ContactCount = int32FromInt32(64) * int32FromInt32(1024)
}

func _CreateConvexPile(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(1136)
	defer tls.Free(1136)
	var amplitude, posX, posY, posZ, scatter float32
	var bodyId, groundId BodyId
	var convex uintptr
	var countX, countZ, layer, layers, x, z int32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+912 */ BodyDef
	var _ /* box at bp+104 */ BoxHull
	var _ /* shapeDef at bp+1016 */ cShapeDef
	var _ /* shapeDef at bp+800 */ cShapeDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = amplitude, bodyId, convex, countX, countZ, groundId, layer, layers, posX, posY, posZ, scatter, x, z
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
		Y: -float32FromFloat32(1),
	}
	groundId = b3CreateBody(tls, worldId, bp)
	*(*BoxHull)(unsafe.Add(nil, bp+104)) = b3MakeBoxHull(tls, float32FromFloat32(250), float32FromFloat32(1), float32FromFloat32(250))
	*(*cShapeDef)(unsafe.Add(nil, bp+800)) = b3DefaultShapeDef(tls)
	g_groundShapeId = b3CreateHullShape(tls, groundId, bp+800, bp+104)
	countX = int32(8)
	countZ = int32(8)
	layers = int32(80)
	amplitude = float32FromFloat32(2)
	scatter = float32(float32FromFloat32(2) * amplitude)
	convex = b3CreateComplexHull(tls, amplitude)
	*(*BodyDef)(unsafe.Add(nil, bp+912)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+912))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+1016)) = b3DefaultShapeDef(tls)
	// Grid tall enough to collapse into a pile
	layer = 0
	for {
		if !(layer < layers) {
			break
		}
		z = 0
		for {
			if !(z < countZ) {
				break
			}
			x = 0
			for {
				if !(x < countX) {
					break
				}
				posX = float32((float32(x) - float32(float32FromFloat32(0.5)*float32(countX))) * scatter)
				posZ = float32((float32(z) - float32(float32FromFloat32(0.5)*float32(countZ))) * scatter)
				posY = amplitude + float32(float32(float32FromFloat32(2)*amplitude)*float32(layer))
				(*(*BodyDef)(unsafe.Add(nil, bp+912))).Position = Pos{
					X: posX,
					Y: posY,
					Z: posZ,
				}
				bodyId = b3CreateBody(tls, worldId, bp+912)
				b3CreateHullShape(tls, bodyId, bp+1016, convex)
				goto _3
			_3:
				;
				x = x + 1
			}
			goto _2
		_2:
			;
			z = z + 1
		}
		goto _1
	_1:
		;
		layer = layer + 1
	}
	b3DestroyHull(tls, convex)
}

type _SpinnerData struct {
	CylinderMesh uintptr
	SpinnerId    JointId
}

var g_spinnerData _SpinnerData

// C documentation
//
//	// An inward facing cylinder capped on both ends, axis along z. Every triangle is wound so its
//	// normal points at the axis, which is what holds the contents in. The caps do the same job along
//	// the axis that the 2D loop had for free.
func _CreateInwardCylinderMesh(tls *_Stack, radius float32, halfDepth float32, yCenter float32, segmentCount int32) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var angle, x, y float32
	var centerNegative, centerPositive, i, i1, index, j, triangleCount, vertexCount, v3 int32
	var cs CosSin
	var indices, meshData, vertices uintptr
	var _ /* meshDef at bp+0 */ MeshDef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = angle, centerNegative, centerPositive, cs, i, i1, index, indices, j, meshData, triangleCount, vertexCount, vertices, x, y, v3
	vertexCount = int32(2)*segmentCount + int32(2)
	triangleCount = int32(4) * segmentCount
	vertices = malloc(tls, uint32(uint32FromInt32(vertexCount)*uint32(12)))
	indices = malloc(tls, uint32(uint32FromInt32(int32(3)*triangleCount)*uint32(4)))
	i = 0
	for {
		if !(i < segmentCount) {
			break
		}
		angle = float32(float32(float32FromFloat32(2)*float32FromFloat32(3.14159265359))*float32(i)) / float32(segmentCount)
		cs = b3ComputeCosSin(tls, angle)
		x = float32(radius * cs.Cosine)
		y = float32(radius*cs.Sine) + yCenter
		*(*Vec3)(unsafe.Add(nil, vertices+uintptr(int32(2)*i+0)*12)) = Vec3{
			X: x,
			Y: y,
			Z: -halfDepth,
		}
		*(*Vec3)(unsafe.Add(nil, vertices+uintptr(int32(2)*i+int32(1))*12)) = Vec3{
			X: x,
			Y: y,
			Z: halfDepth,
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	centerNegative = int32(2) * segmentCount
	centerPositive = int32(2)*segmentCount + int32(1)
	*(*Vec3)(unsafe.Add(nil, vertices+uintptr(centerNegative)*12)) = Vec3{
		Y: yCenter,
		Z: -halfDepth,
	}
	*(*Vec3)(unsafe.Add(nil, vertices+uintptr(centerPositive)*12)) = Vec3{
		Y: yCenter,
		Z: halfDepth,
	}
	index = 0
	i1 = 0
	for {
		if !(i1 < segmentCount) {
			break
		}
		j = (i1 + int32(1)) % segmentCount
		// Wall, normal towards the axis
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*i1 + 0
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*i1 + int32(1)
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*j + int32(1)
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*i1 + 0
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*j + int32(1)
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*j + 0
		// Near cap, normal towards positive z
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = centerNegative
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*i1 + 0
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*j + 0
		// Far cap, normal towards negative z
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = centerPositive
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*j + int32(1)
		v3 = index
		index = index + 1
		*(*int32)(unsafe.Add(nil, indices+uintptr(v3)*4)) = int32(2)*i1 + int32(1)
		goto _2
	_2:
		;
		i1 = i1 + 1
	}
	*(*MeshDef)(unsafe.Add(nil, bp)) = MeshDef{}
	(*(*MeshDef)(unsafe.Add(nil, bp))).vertices = vertices
	(*(*MeshDef)(unsafe.Add(nil, bp))).vertexCount = vertexCount
	(*(*MeshDef)(unsafe.Add(nil, bp))).indices = indices
	(*(*MeshDef)(unsafe.Add(nil, bp))).triangleCount = triangleCount
	(*(*MeshDef)(unsafe.Add(nil, bp))).IdentifyEdges = boolUint8(true1 != 0)
	meshData = b3CreateMesh(tls, bp, uintptrFromInt32(0), 0)
	free(tls, vertices)
	free(tls, indices)
	return meshData
}

func _GetSpinnerCapacity(tls *_Stack, capacity uintptr) {
	(*Capacity)(unsafe.Pointer(capacity)).StaticShapeCount = int32(4)
	(*Capacity)(unsafe.Pointer(capacity)).StaticBodyCount = int32(4)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount = int32(2000)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicBodyCount = int32(2000)
	(*Capacity)(unsafe.Pointer(capacity)).ContactCount = int32(20000)
}

// C documentation
//
//	// A paddle on a motor churning a pile of small shapes inside a closed cylinder. The cylinder axis
//	// is z so the cross section matches the 2D benchmark and the hinge, which turns about the local
//	// frame z axis, lines up with it. The paddle circle is internally tangent to the cylinder at the
//	// bottom, so the tip scrapes the floor.
func _CreateSpinner(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(1520)
	defer tls.Free(1520)
	var bodyCount, i int32
	var bodyId, groundId, spinnerId BodyId
	var chordHalfWidth, halfDepth, halfLength, radius, spacing, x, xLimit, y, yCenter, yStart, z, zLimit float32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* bodyDef at bp+1304 */ BodyDef
	var _ /* bodyDef at bp+216 */ BodyDef
	var _ /* jointDef at bp+1128 */ RevoluteJointDef
	var _ /* paddle at bp+320 */ BoxHull
	var _ /* shapeDef at bp+1016 */ cShapeDef
	var _ /* shapeDef at bp+104 */ cShapeDef
	var _ /* shapeDef at bp+1408 */ cShapeDef
	var _ /* sphere at bp+1288 */ Sphere
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bodyCount, bodyId, chordHalfWidth, groundId, halfDepth, halfLength, i, radius, spacing, spinnerId, x, xLimit, y, yCenter, yStart, z, zLimit
	g_spinnerData = _SpinnerData{}
	radius = float32FromFloat32(12)
	halfDepth = float32FromFloat32(1)
	yCenter = radius
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	groundId = b3CreateBody(tls, worldId, bp)
	g_spinnerData.CylinderMesh = _CreateInwardCylinderMesh(tls, radius, halfDepth, yCenter, int32(_SPINNER_SEGMENT_COUNT))
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+104))).BaseMaterial.Friction = float32FromFloat32(0.1)
	b3CreateMeshShape(tls, groundId, bp+104, g_spinnerData.CylinderMesh, b3Vec3_one)
	halfLength = float32(float32FromFloat32(0.5) * radius)
	*(*BodyDef)(unsafe.Add(nil, bp+216)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+216))).Type1 = int32(b3_dynamicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp+216))).Position = Pos{
		Y: yCenter - halfLength,
	}
	(*(*BodyDef)(unsafe.Add(nil, bp+216))).EnableSleep = boolUint8(false1 != 0)
	spinnerId = b3CreateBody(tls, worldId, bp+216)
	*(*BoxHull)(unsafe.Add(nil, bp+320)) = b3MakeBoxHull(tls, float32FromFloat32(0.3), halfLength+float32FromFloat32(0.1), halfDepth+float32FromFloat32(0.1))
	*(*cShapeDef)(unsafe.Add(nil, bp+1016)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1016))).BaseMaterial.Friction = float32FromFloat32(0)
	b3CreateHullShape(tls, spinnerId, bp+1016, bp+320)
	*(*RevoluteJointDef)(unsafe.Add(nil, bp+1128)) = b3DefaultRevoluteJointDef(tls)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1128))).Base.BodyIdA = groundId
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1128))).Base.BodyIdB = spinnerId
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1128))).Base.LocalFrameA.P = Vec3{
		Y: yCenter - halfLength,
	}
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1128))).EnableMotor = boolUint8(true1 != 0)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1128))).MotorSpeed = float32FromFloat32(8)
	(*(*RevoluteJointDef)(unsafe.Add(nil, bp+1128))).MaxMotorTorque = float32FromFloat32(3.4028234663852886e+38)
	g_spinnerData.SpinnerId = b3CreateRevoluteJoint(tls, worldId, bp+1128)
	*(*Sphere)(unsafe.Add(nil, bp+1288)) = Sphere{
		Radius: float32FromFloat32(0.2),
	}
	*(*BodyDef)(unsafe.Add(nil, bp+1304)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+1304))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+1408)) = b3DefaultShapeDef(tls)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1408))).BaseMaterial.Friction = float32FromFloat32(0.1)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1408))).BaseMaterial.Restitution = float32FromFloat32(0.1)
	(*(*cShapeDef)(unsafe.Add(nil, bp+1408))).Density = float32FromFloat32(0.25)
	bodyCount = int32(1500)
	// The grid starts low where the cylinder is narrow, so the span has to fit the chord there
	spacing = float32FromFloat32(0.55)
	yStart = float32FromFloat32(2)
	chordHalfWidth = sqrtf(tls, float32(radius*radius)-float32((yCenter-yStart)*(yCenter-yStart)))
	xLimit = chordHalfWidth - float32(float32FromFloat32(2)*spacing)
	zLimit = halfDepth - float32(float32FromFloat32(2)*(*(*Sphere)(unsafe.Add(nil, bp+1288))).Radius)
	x = -xLimit
	y = yStart
	z = -zLimit
	i = 0
	for {
		if !(i < bodyCount) {
			break
		}
		(*(*BodyDef)(unsafe.Add(nil, bp+1304))).Position = Pos{
			X: x,
			Y: y,
			Z: z,
		}
		bodyId = b3CreateBody(tls, worldId, bp+1304)
		b3CreateSphereShape(tls, bodyId, bp+1408, bp+1288)
		z = z + spacing
		if z > zLimit {
			z = -zLimit
			x = x + spacing
			if x > xLimit {
				x = -xLimit
				y = y + spacing
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _DestroySpinner(tls *_Stack) {
	if g_spinnerData.CylinderMesh != uintptrFromInt32(0) {
		b3DestroyMesh(tls, g_spinnerData.CylinderMesh)
		g_spinnerData.CylinderMesh = uintptrFromInt32(0)
	}
}

// C documentation
//
//	// The motor is unbounded, so a healthy run holds the commanded speed and the angle advances
//	// steadily. A stalling solver shows up here before it shows up in the step time.
func _GetSpinnerAngle(tls *_Stack) (r float32) {
	if int32FromUint8(b3Joint_IsValid(tls, g_spinnerData.SpinnerId)) == false1 {
		return float32FromFloat32(0)
	}
	return b3RevoluteJoint_GetAngle(tls, g_spinnerData.SpinnerId)
}

type _SleepData struct {
	BodyIdA [10]BodyId
	BodyIdB [10]BodyId
}

var g_sleepData _SleepData

// C documentation
//
//	// Reports two bodies that are certain to share a touching contact, so the filter joint below
//	// always lands inside one island.
func _CreateSleepPyramid(tls *_Stack, worldId WorldId, baseCount int32, extent float32, centerX float32, bodyIdA uintptr, bodyIdB uintptr) {
	bp := tls.Alloc(912)
	defer tls.Free(912)
	var bodyId BodyId
	var i, j int32
	var x, y float32
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* box at bp+216 */ BoxHull
	var _ /* shapeDef at bp+104 */ cShapeDef
	_, _, _, _, _ = bodyId, i, j, x, y
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Type1 = int32(b3_dynamicBody)
	(*(*BodyDef)(unsafe.Add(nil, bp))).SleepThreshold = float32FromFloat32(1)
	*(*cShapeDef)(unsafe.Add(nil, bp+104)) = b3DefaultShapeDef(tls)
	*(*BoxHull)(unsafe.Add(nil, bp+216)) = b3MakeBoxHull(tls, extent, extent, extent)
	i = 0
	for {
		if !(i < baseCount) {
			break
		}
		y = float32((float32(float32FromFloat32(2)*float32(i)) + float32FromFloat32(1)) * extent)
		j = i
		for {
			if !(j < baseCount) {
				break
			}
			x = float32((float32(i)+float32FromFloat32(1))*extent) + float32(float32(float32FromFloat32(2)*float32(j-i))*extent) + centerX
			(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
				X: x,
				Y: y,
			}
			bodyId = b3CreateBody(tls, worldId, bp)
			b3CreateHullShape(tls, bodyId, bp+104, bp+216)
			if i == 0 && j == 0 {
				*(*BodyId)(unsafe.Add(nil, bodyIdA)) = bodyId
			} else {
				if i == int32(1) && j == int32(1) {
					// Rests on the base body above, so the pair always has a touching contact
					*(*BodyId)(unsafe.Add(nil, bodyIdB)) = bodyId
				}
			}
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _GetSleepCapacity(tls *_Stack, capacity uintptr) {
	(*Capacity)(unsafe.Pointer(capacity)).StaticShapeCount = int32(4)
	(*Capacity)(unsafe.Pointer(capacity)).StaticBodyCount = int32(4)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount = int32(2200)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicBodyCount = int32(2200)
	(*Capacity)(unsafe.Pointer(capacity)).ContactCount = int32(12000)
}

// C documentation
//
//	// Stress tests waking and sleeping. Each pyramid settles into its own island and the step below
//	// wakes one of them again, so the island splitter never gets to rest.
func _CreateSleep(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(912)
	defer tls.Free(912)
	var baseCount, i int32
	var baseWidth, centerX, extent, pitch, span float32
	var groundId BodyId
	var _ /* bodyDef at bp+0 */ BodyDef
	var _ /* box at bp+104 */ BoxHull
	var _ /* shapeDef at bp+800 */ cShapeDef
	_, _, _, _, _, _, _, _ = baseCount, baseWidth, centerX, extent, groundId, i, pitch, span
	g_sleepData = _SleepData{}
	baseCount = int32(20)
	extent = float32FromFloat32(0.5)
	baseWidth = float32(float32(float32FromFloat32(2)*extent) * float32(baseCount))
	pitch = baseWidth + float32(float32FromFloat32(8)*extent)
	span = float32(pitch * float32(int32FromInt32(_SLEEP_PYRAMID_COUNT)-int32FromInt32(1)))
	*(*BodyDef)(unsafe.Add(nil, bp)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp))).Position = Pos{
		Y: -float32FromFloat32(1),
	}
	groundId = b3CreateBody(tls, worldId, bp)
	*(*BoxHull)(unsafe.Add(nil, bp+104)) = b3MakeBoxHull(tls, float32(float32FromFloat32(0.5)*span)+baseWidth, float32FromFloat32(1), float32FromFloat32(4))
	*(*cShapeDef)(unsafe.Add(nil, bp+800)) = b3DefaultShapeDef(tls)
	g_groundShapeId = b3CreateHullShape(tls, groundId, bp+800, bp+104)
	i = 0
	for {
		if !(i < int32(_SLEEP_PYRAMID_COUNT)) {
			break
		}
		centerX = float32(-float32FromFloat32(0.5)*span) + float32(float32(i)*pitch) - float32(float32FromFloat32(0.5)*baseWidth)
		_CreateSleepPyramid(tls, worldId, baseCount, extent, centerX, uintptr(unsafe.Pointer(&g_sleepData))+uintptr(i)*8, uintptr(unsafe.Pointer(&g_sleepData))+80+uintptr(i)*8)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _StepSleep(tls *_Stack, worldId WorldId, stepCount int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var i int32
	var jointId JointId
	var _ /* jointDef at bp+0 */ FilterJointDef
	_, _ = i, jointId
	_ = stepCount
	i = 0
	for {
		if !(i < int32(_SLEEP_PYRAMID_COUNT)) {
			break
		}
		if int32FromUint8(b3Body_IsAwake(tls, *(*BodyId)(unsafe.Add(nil, uintptr(unsafe.Pointer(&g_sleepData))+uintptr(i)*8)))) == false1 {
			// Creating and destroying a joint engages the island splitter
			*(*FilterJointDef)(unsafe.Add(nil, bp)) = b3DefaultFilterJointDef(tls)
			(*(*FilterJointDef)(unsafe.Add(nil, bp))).Base.BodyIdA = *(*BodyId)(unsafe.Add(nil, uintptr(unsafe.Pointer(&g_sleepData))+uintptr(i)*8))
			(*(*FilterJointDef)(unsafe.Add(nil, bp))).Base.BodyIdB = *(*BodyId)(unsafe.Add(nil, uintptr(unsafe.Pointer(&g_sleepData))+80+uintptr(i)*8))
			jointId = b3CreateFilterJoint(tls, worldId, bp)
			// This wakes the island
			b3DestroyJoint(tls, jointId, boolUint8(true1 != 0))
			// Only one per step
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

// One cast per meter across the full span

type _VillageData struct {
	Compound        uintptr
	Rotation        Quat
	HalfSpan        float32
	CastTranslation Vec3
	CastCount       int32
	Casts           [401]_VillageCast
}

var g_villageData _VillageData

func _GetVillageCapacity(tls *_Stack, capacity uintptr) {
	var bodyCount int32
	_ = bodyCount
	bodyCount = int32FromInt32(_VILLAGE_BODY_GRID) * int32FromInt32(_VILLAGE_BODY_GRID)
	(*Capacity)(unsafe.Pointer(capacity)).StaticShapeCount = int32(1)
	(*Capacity)(unsafe.Pointer(capacity)).StaticBodyCount = int32(1)
	(*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount = bodyCount
	(*Capacity)(unsafe.Pointer(capacity)).DynamicBodyCount = bodyCount
	(*Capacity)(unsafe.Pointer(capacity)).ContactCount = int32(4) * bodyCount
}

func _CreateVillage(tls *_Stack, worldId WorldId) {
	bp := tls.Alloc(1952)
	defer tls.Free(1952)
	var aa, halfSpan, offset, r, radius, radius1, spacing, tileWidth, x1, z, v11, v12, v14, v20, v23, v25, v26, v7 float32
	var bodyGrid, capsuleCount, gridCount, hullCount, i, i1, index, j, j1, meshCount, propCapacity, sphereCount, tileCount, tileIndex, v21, v28, v33 int32
	var bodyId, groundId BodyId
	var capsules, hulls, meshes, spheres, wave uintptr
	var cs CosSin
	var q, v16 Quat
	var v, v3, v4, v5, v6 Vec3
	var x uint32_t
	var v15 bool
	var v9 uint8
	var _ /* bodyDef at bp+1728 */ BodyDef
	var _ /* bodyDef at bp+768 */ BodyDef
	var _ /* box at bp+1032 */ BoxHull
	var _ /* capsule at bp+1000 */ Capsule
	var _ /* def at bp+736 */ CompoundDef
	var _ /* material at bp+0 */ SurfaceMaterial
	var _ /* shapeDef at bp+1832 */ cShapeDef
	var _ /* shapeDef at bp+872 */ cShapeDef
	var _ /* sphere at bp+984 */ Sphere
	var _ /* tile at bp+40 */ BoxHull
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aa, bodyGrid, bodyId, capsuleCount, capsules, cs, gridCount, groundId, halfSpan, hullCount, hulls, i, i1, index, j, j1, meshCount, meshes, offset, propCapacity, q, r, radius, radius1, spacing, sphereCount, spheres, tileCount, tileIndex, tileWidth, v, wave, x, x1, z, v11, v12, v14, v15, v16, v20, v21, v23, v25, v26, v28, v3, v33, v4, v5, v6, v7, v9
	memset(tls, uintptr(unsafe.Pointer(&g_villageData)), 0, uint32(17684))
	g_randomSeed = uint32(2718281828)
	gridCount = int32(_VILLAGE_GRID)
	tileWidth = float32FromInt32(_VILLAGE_TILE_WIDTH)
	halfSpan = float32(float32(float32FromFloat32(0.5)*tileWidth) * float32(gridCount))
	g_villageData.HalfSpan = halfSpan
	tileCount = gridCount * gridCount
	propCapacity = tileCount/int32(8) + int32(1)
	hulls = malloc(tls, uint32(uint32FromInt32(tileCount)*uint32(72)))
	meshes = malloc(tls, uint32(uint32FromInt32(tileCount)*uint32(52)))
	capsules = malloc(tls, uint32(uint32FromInt32(propCapacity)*uint32(72)))
	spheres = malloc(tls, uint32(uint32FromInt32(propCapacity)*uint32(56)))
	*(*SurfaceMaterial)(unsafe.Add(nil, bp)) = b3DefaultSurfaceMaterial(tls)
	*(*BoxHull)(unsafe.Add(nil, bp+40)) = b3MakeBoxHull(tls, float32(float32FromFloat32(0.5)*tileWidth), float32FromFloat32(0.5), float32(float32FromFloat32(0.5)*tileWidth))
	// A wave patch replaces a sparse set of tiles so the compound carries mesh children
	wave = b3CreateWaveMesh(tls, int32(8), int32(8), tileWidth/float32FromFloat32(8), float32FromFloat32(0.25), float32FromFloat32(0.25), float32FromFloat32(0.25))
	hullCount = 0
	meshCount = 0
	capsuleCount = 0
	sphereCount = 0
	i = 0
	for {
		if !(i < gridCount) {
			break
		}
		x1 = -halfSpan + float32((float32(i)+float32FromFloat32(0.5))*tileWidth)
		j = 0
		for {
			if !(j < gridCount) {
				break
			}
			z = -halfSpan + float32((float32(j)+float32FromFloat32(0.5))*tileWidth)
			if i%int32(16) == int32(8) && j%int32(16) == int32(8) {
				*(*cCompoundMeshDef)(unsafe.Add(nil, meshes+uintptr(meshCount)*52)) = cCompoundMeshDef{
					MeshData: wave,
					Transform: Transform{
						P: Vec3{
							X: x1,
							Z: z,
						},
						Q: b3Quat_identity,
					},
					Scale:         b3Vec3_one,
					Materials:     bp,
					MaterialCount: int32(1),
				}
				meshCount = meshCount + int32(1)
				goto _2
			}
			*(*cCompoundHullDef)(unsafe.Add(nil, hulls+uintptr(hullCount)*72)) = cCompoundHullDef{
				Hull: bp + 40,
				Transform: Transform{
					P: Vec3{
						X: x1,
						Y: -float32FromFloat32(0.5),
						Z: z,
					},
					Q: b3Quat_identity,
				},
				Material: *(*SurfaceMaterial)(unsafe.Add(nil, bp)),
			}
			hullCount = hullCount + int32(1)
			tileIndex = i*gridCount + j
			if tileIndex%int32(8) != 0 {
				goto _2
			}
			if tileIndex/int32(8)&int32(1) != 0 {
				radius = float32FromFloat32(0.25)
				*(*CompoundCapsuleDef)(unsafe.Add(nil, capsules+uintptr(capsuleCount)*72)) = CompoundCapsuleDef{
					Capsule: Capsule{
						Center1: Vec3{
							X: x1 - float32FromFloat32(1),
							Y: radius,
							Z: z,
						},
						Center2: Vec3{
							X: x1 + float32FromFloat32(1),
							Y: radius,
							Z: z,
						},
						Radius: radius,
					},
					Material: *(*SurfaceMaterial)(unsafe.Add(nil, bp)),
				}
				capsuleCount = capsuleCount + int32(1)
			} else {
				radius1 = float32FromFloat32(0.5)
				*(*CompoundSphereDef)(unsafe.Add(nil, spheres+uintptr(sphereCount)*56)) = CompoundSphereDef{
					Sphere: Sphere{
						Center: Vec3{
							X: x1,
							Y: radius1,
							Z: z,
						},
						Radius: radius1,
					},
					Material: *(*SurfaceMaterial)(unsafe.Add(nil, bp)),
				}
				sphereCount = sphereCount + int32(1)
			}
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*CompoundDef)(unsafe.Add(nil, bp+736)) = CompoundDef{
		capsules:     capsules,
		capsuleCount: capsuleCount,
		hulls:        hulls,
		hullCount:    hullCount,
		meshes:       meshes,
		meshCount:    meshCount,
		spheres:      spheres,
		sphereCount:  sphereCount,
	}
	g_villageData.Compound = b3CreateCompound(tls, bp+736)
	// The compound clones its inputs
	b3DestroyMesh(tls, wave)
	free(tls, hulls)
	free(tls, meshes)
	free(tls, capsules)
	free(tls, spheres)
	// Rotated so broad-phase lookups transform into the compound frame
	v3 = Vec3{
		Y: float32FromFloat32(1),
	}
	v4 = v3
	v5 = v4
	v6 = v4
	v7 = float32(v5.X*v6.X) + float32(v5.Y*v6.Y) + float32(v5.Z*v6.Z)
	goto _8
_8:
	aa = v7
	v11 = float32FromFloat32(1) - aa
	if v11 < float32FromInt32(0) {
		v14 = -v11
	} else {
		v14 = v11
	}
	v12 = v14
	goto _13
_13:
	v9 = boolUint8(v12 < float32(float32FromFloat32(100)*float32FromFloat32(1.1920928955078125e-07)))
	goto _10
_10:
	;
	if v15 = !!(v9 != 0); !v15 {
		b3InternalAssert(tls, __ccgo_ts+43103, __ccgo_ts+6108, int32FromInt32(561))
	}
	_ = v15 || bool(int32FromInt32(0) != 0)
	cs = b3ComputeCosSin(tls, float32(float32FromFloat32(0.5)*float32(-float32FromFloat32(1.15)*float32FromFloat32(3.14159265359))))
	q = Quat{
		V: Vec3{
			X: float32(cs.Sine * v3.X),
			Y: float32(cs.Sine * v3.Y),
			Z: float32(cs.Sine * v3.Z),
		},
		S: cs.Cosine,
	}
	v16 = q
	goto _17
_17:
	g_villageData.Rotation = v16
	*(*BodyDef)(unsafe.Add(nil, bp+768)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+768))).Rotation = g_villageData.Rotation
	groundId = b3CreateBody(tls, worldId, bp+768)
	*(*cShapeDef)(unsafe.Add(nil, bp+872)) = b3DefaultShapeDef(tls)
	b3CreateBakedCompoundShape(tls, groundId, bp+872, g_villageData.Compound)
	*(*Sphere)(unsafe.Add(nil, bp+984)) = Sphere{
		Radius: float32FromFloat32(0.3),
	}
	*(*Capsule)(unsafe.Add(nil, bp+1000)) = Capsule{
		Center1: Vec3{
			X: -float32FromFloat32(0.3),
		},
		Center2: Vec3{
			X: float32FromFloat32(0.3),
		},
		Radius: float32FromFloat32(0.2),
	}
	*(*BoxHull)(unsafe.Add(nil, bp+1032)) = b3MakeCubeHull(tls, float32FromFloat32(0.3))
	*(*BodyDef)(unsafe.Add(nil, bp+1728)) = b3DefaultBodyDef(tls)
	(*(*BodyDef)(unsafe.Add(nil, bp+1728))).Type1 = int32(b3_dynamicBody)
	*(*cShapeDef)(unsafe.Add(nil, bp+1832)) = b3DefaultShapeDef(tls)
	bodyGrid = int32(_VILLAGE_BODY_GRID)
	spacing = float32FromFloat32(1.6)
	offset = float32(float32(float32FromFloat32(0.5)*spacing) * float32(int32FromInt32(1)-bodyGrid))
	i1 = 0
	for {
		if !(i1 < bodyGrid) {
			break
		}
		j1 = 0
		for {
			if !(j1 < bodyGrid) {
				break
			}
			index = i1*bodyGrid + j1
			v7 = float32FromFloat32(2)
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v21 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _22
		_22:
			r = float32(v21 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((float32FromFloat32(6)-v7)*r) + v7
			v11 = r
			goto _24
		_24:
			(*(*BodyDef)(unsafe.Add(nil, bp+1728))).Position = Pos{
				X: offset + float32(spacing*float32(i1)),
				Y: v11,
				Z: offset + float32(spacing*float32(j1)),
			}
			(*(*BodyDef)(unsafe.Add(nil, bp+1728))).LinearVelocity = b3Vec3_zero
			v7 = -float32FromFloat32(2)
			v11 = float32FromFloat32(2)
			v12 = v7
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v21 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _29
		_29:
			r = float32(v21 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v11-v12)*r) + v12
			v14 = r
			goto _31
		_31:
			v.X = v14
			v20 = v7
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v28 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _34
		_34:
			r = float32(v28 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v11-v20)*r) + v20
			v23 = r
			goto _36
		_36:
			v.Y = v23
			v25 = v7
			x = g_randomSeed
			x = x ^ x<<int32(13)
			x = x ^ x>>int32(17)
			x = x ^ x<<int32(5)
			g_randomSeed = x
			v33 = int32FromUint32(x % uint32FromInt32(int32FromInt32(_RAND_LIMIT)+int32FromInt32(1)))
			goto _39
		_39:
			r = float32(v33 & int32FromInt32(_RAND_LIMIT))
			r = r / float32FromInt32(_RAND_LIMIT)
			r = float32((v11-v25)*r) + v25
			v26 = r
			goto _41
		_41:
			v.Z = v26
			v3 = v
			goto _43
		_43:
			(*(*BodyDef)(unsafe.Add(nil, bp+1728))).AngularVelocity = v3
			// Fast enough to need continuous collision against the compound
			if index%int32(20) == 0 {
				(*(*BodyDef)(unsafe.Add(nil, bp+1728))).Position.Y = float32FromFloat32(20)
				(*(*BodyDef)(unsafe.Add(nil, bp+1728))).LinearVelocity = Vec3{
					Y: -float32FromFloat32(80),
				}
			}
			bodyId = b3CreateBody(tls, worldId, bp+1728)
			switch index % int32FromInt32(3) {
			case 0:
				b3CreateSphereShape(tls, bodyId, bp+1832, bp+984)
			case int32(1):
				b3CreateCapsuleShape(tls, bodyId, bp+1832, bp+1000)
			default:
				b3CreateHullShape(tls, bodyId, bp+1832, bp+1032)
				break
			}
			goto _19
		_19:
			;
			j1 = j1 + 1
		}
		goto _18
	_18:
		;
		i1 = i1 + 1
	}
}

func _VillageCastCallback(tls *_Stack, shapeId ShapeId, point Pos, normal Vec3, fraction float32, userMaterialId uint64, triangleIndex int32, childIndex int32, context uintptr) (r float32) {
	var cast uintptr
	_ = cast
	_ = shapeId
	_ = userMaterialId
	_ = triangleIndex
	_ = childIndex
	// Clipping makes each report closer than the last, so the final one is the closest
	cast = context
	(*_VillageCast)(unsafe.Pointer(cast)).Point = point
	(*_VillageCast)(unsafe.Pointer(cast)).Normal = normal
	(*_VillageCast)(unsafe.Pointer(cast)).Fraction = fraction
	(*_VillageCast)(unsafe.Pointer(cast)).Hit = boolUint8(true1 != 0)
	return fraction
}

// C documentation
//
//	// A curtain of tilted sphere casts, one per meter, sweeps across the compound once per run.
func _StepVillage(tls *_Stack, worldId WorldId, stepIndex int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c, localOrigin, localTranslation, t1, t2, t3, translation, v10, v12, v13, v14, v16, v18, v2, v20, v21, v25, v3, v4, v5, v7, v9 Vec3
	var cast uintptr
	var castCount, i int32
	var filter QueryFilter
	var halfSpan, t, x, v19, v8 float32
	var q1, v1 Quat
	var tilt CosSin
	var v47 Pos
	var _ /* point at bp+0 */ Vec3
	var _ /* proxy at bp+12 */ cShapeProxy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, cast, castCount, filter, halfSpan, i, localOrigin, localTranslation, q1, t, t1, t2, t3, tilt, translation, x, v1, v10, v12, v13, v14, v16, v18, v19, v2, v20, v21, v25, v3, v4, v47, v5, v7, v8, v9
	halfSpan = g_villageData.HalfSpan
	t = float32(stepIndex%int32FromInt32(_VILLAGE_STEP_COUNT)) / float32(int32FromInt32(_VILLAGE_STEP_COUNT)-int32FromInt32(1))
	x = -halfSpan + float32(float32(float32FromFloat32(2)*halfSpan)*t)
	tilt = b3ComputeCosSin(tls, float32(float32FromFloat32(20)/float32FromFloat32(180)*float32FromFloat32(3.14159265359)))
	localTranslation = Vec3{
		X: float32(float32FromFloat32(12) * tilt.Sine),
		Y: float32(-float32FromFloat32(12) * tilt.Cosine),
	}
	// The curtain is laid out in the compound frame
	q1 = g_villageData.Rotation
	v1 = q1
	v2 = localTranslation
	v3 = v1.V
	v4 = v2
	c.X = float32(v3.Y*v4.Z) - float32(v3.Z*v4.Y)
	c.Y = float32(v3.Z*v4.X) - float32(v3.X*v4.Z)
	c.Z = float32(v3.X*v4.Y) - float32(v3.Y*v4.X)
	v5 = c
	goto _6
_6:
	t1 = v5
	v7 = t1
	v8 = v1.S
	v9 = v2
	v10 = Vec3{
		X: v7.X + float32(v8*v9.X),
		Y: v7.Y + float32(v8*v9.Y),
		Z: v7.Z + float32(v8*v9.Z),
	}
	goto _11
_11:
	t2 = v10
	v12 = v1.V
	v13 = t2
	c.X = float32(v12.Y*v13.Z) - float32(v12.Z*v13.Y)
	c.Y = float32(v12.Z*v13.X) - float32(v12.X*v13.Z)
	c.Z = float32(v12.X*v13.Y) - float32(v12.Y*v13.X)
	v14 = c
	goto _15
_15:
	t3 = v14
	v18 = v2
	v19 = float32FromFloat32(2)
	v20 = t3
	v21 = Vec3{
		X: v18.X + float32(v19*v20.X),
		Y: v18.Y + float32(v19*v20.Y),
		Z: v18.Z + float32(v19*v20.Z),
	}
	goto _22
_22:
	v16 = v21
	goto _17
_17:
	translation = v16
	*(*Vec3)(unsafe.Add(nil, bp)) = b3Vec3_zero
	*(*cShapeProxy)(unsafe.Add(nil, bp+12)) = cShapeProxy{
		Points: bp,
		Count:  int32(1),
		Radius: float32FromFloat32(0.05),
	}
	filter = b3DefaultQueryFilter(tls)
	castCount = int32(float32(float32FromFloat32(2)*halfSpan)) + int32(1)
	i = 0
	for {
		if !(i < castCount) {
			break
		}
		localOrigin = Vec3{
			X: x,
			Y: float32FromFloat32(10),
			Z: -halfSpan + float32(i),
		}
		cast = uintptr(unsafe.Pointer(&g_villageData)) + 40 + uintptr(i)*44
		*(*_VillageCast)(unsafe.Add(nil, cast)) = _VillageCast{}
		v1 = q1
		v2 = localOrigin
		v3 = v1.V
		v4 = v2
		c.X = float32(v3.Y*v4.Z) - float32(v3.Z*v4.Y)
		c.Y = float32(v3.Z*v4.X) - float32(v3.X*v4.Z)
		c.Z = float32(v3.X*v4.Y) - float32(v3.Y*v4.X)
		v5 = c
		goto _29
	_29:
		t1 = v5
		v7 = t1
		v8 = v1.S
		v9 = v2
		v10 = Vec3{
			X: v7.X + float32(v8*v9.X),
			Y: v7.Y + float32(v8*v9.Y),
			Z: v7.Z + float32(v8*v9.Z),
		}
		goto _34
	_34:
		t2 = v10
		v12 = v1.V
		v13 = t2
		c.X = float32(v12.Y*v13.Z) - float32(v12.Z*v13.Y)
		c.Y = float32(v12.Z*v13.X) - float32(v12.X*v13.Z)
		c.Z = float32(v12.X*v13.Y) - float32(v12.Y*v13.X)
		v14 = c
		goto _38
	_38:
		t3 = v14
		v18 = v2
		v19 = float32FromFloat32(2)
		v20 = t3
		v21 = Vec3{
			X: v18.X + float32(v19*v20.X),
			Y: v18.Y + float32(v19*v20.Y),
			Z: v18.Z + float32(v19*v20.Z),
		}
		goto _45
	_45:
		v16 = v21
		goto _40
	_40:
		v25 = v16
		v47 = Pos{
			X: v25.X,
			Y: v25.Y,
			Z: v25.Z,
		}
		goto _48
	_48:
		(*_VillageCast)(unsafe.Pointer(cast)).Origin = v47
		(*_VillageCast)(unsafe.Pointer(cast)).Fraction = float32FromFloat32(1)
		b3World_CastShape(tls, worldId, (*_VillageCast)(unsafe.Pointer(cast)).Origin, bp+12, translation, filter, __ccgo_fp(_VillageCastCallback), cast)
		goto _23
	_23:
		;
		i = i + 1
	}
	g_villageData.CastTranslation = translation
	g_villageData.CastCount = castCount
}

func _GetVillageCurtain(tls *_Stack) (r _VillageCurtain) {
	return _VillageCurtain{
		Casts:       uintptr(unsafe.Pointer(&g_villageData)) + 40,
		CastCount:   g_villageData.CastCount,
		Translation: g_villageData.CastTranslation,
		Radius:      float32FromFloat32(0.05),
	}
}

func _DestroyVillage(tls *_Stack) {
	b3DestroyCompound(tls, g_villageData.Compound)
	memset(tls, uintptr(unsafe.Pointer(&g_villageData)), 0, uint32(17684))
}

var g_junkyardData _JunkyardData

var g_meshDropData struct {
	MeshData uintptr
}

var g_rainData _RainData

var g_randomSeed = uint32(_RAND_SEED)

var g_treeData struct {
	MeshData    uintptr
	HeightField uintptr
}
