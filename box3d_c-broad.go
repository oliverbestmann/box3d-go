//go:build !(arm || (tinygo && wasm))

package b3

import (
	"unsafe"
	"reflect"
)

var _ unsafe.Pointer
var _ reflect.Type

func b3CreateBroadPhase(tls *_Stack, bp uintptr, capacity uintptr) {
	var dynamicCapacity, kinematicCapacity, staticCapacity, v1, v2, v3, v5 int32
	_, _, _, _, _, _, _ = dynamicCapacity, kinematicCapacity, staticCapacity, v1, v2, v3, v5
	v1 = int32(32)
	v2 = int32(2) * (*Capacity)(unsafe.Pointer(capacity)).ContactCount
	if v1 > v2 {
		v5 = v1
	} else {
		v5 = v2
	}
	v3 = v5
	goto _4
_4:
	(*b3BroadPhase)(unsafe.Pointer(bp)).PairSet = b3CreateSet(tls, v3)
	v1 = int32(16)
	v2 = (*Capacity)(unsafe.Pointer(capacity)).StaticShapeCount
	if v1 > v2 {
		v5 = v1
	} else {
		v5 = v2
	}
	v3 = v5
	goto _9
_9:
	staticCapacity = v3
	*(*b3DynamicTree)(unsafe.Add(nil, bp+uintptr(b3_staticBody)*112)) = b3DynamicTree_Create(tls, staticCapacity)
	kinematicCapacity = int32(16)
	*(*b3DynamicTree)(unsafe.Add(nil, bp+uintptr(b3_kinematicBody)*112)) = b3DynamicTree_Create(tls, kinematicCapacity)
	v1 = int32(16)
	v2 = (*Capacity)(unsafe.Pointer(capacity)).DynamicShapeCount
	if v1 > v2 {
		v5 = v1
	} else {
		v5 = v2
	}
	v3 = v5
	goto _14
_14:
	dynamicCapacity = v3
	*(*b3DynamicTree)(unsafe.Add(nil, bp+uintptr(b3_dynamicBody)*112)) = b3DynamicTree_Create(tls, dynamicCapacity)
	(*b3BroadPhase)(unsafe.Pointer(bp)).MovedSiblings = uintptrFromInt32(0)
	(*b3BroadPhase)(unsafe.Pointer(bp)).CrossContext = uintptrFromInt32(0)
}

func b3DestroyBroadPhase(tls *_Stack, bp uintptr) {
	var i int32
	_ = i
	i = 0
	for {
		if !(i < int32(b3_bodyTypeCount)) {
			break
		}
		b3DynamicTree_Destroy(tls, bp+uintptr(i)*112)
		goto _1
	_1:
		;
		i = i + 1
	}
	b3DestroySet(tls, bp+352)
	memset(tls, bp, 0, uint64(368))
}

func b3BroadPhase_CreateProxy(tls *_Stack, bp uintptr, proxyType BodyType, aabb AABB, categoryBits uint64, shapeIndex int32, forcePairCreation uint8) (r int32) {
	var mark uint8
	var proxyId, proxyKey int32
	var v1 bool
	_, _, _, _ = mark, proxyId, proxyKey, v1
	if v1 = !!(0 <= proxyType && proxyType < int32(b3_bodyTypeCount)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+4245, __ccgo_ts+4292, int32FromInt32(57))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	mark = boolUint8(proxyType != int32(b3_staticBody) || forcePairCreation != 0)
	proxyId = b3CreateTreeProxyInternal(tls, bp+uintptr(proxyType)*112, aabb, categoryBits, uint64FromInt32(shapeIndex), mark)
	proxyKey = proxyId<<int32(2) | proxyType
	return proxyKey
}

func b3BroadPhase_DestroyProxy(tls *_Stack, bp uintptr, proxyKey int32) {
	var proxyId int32
	var proxyType b3BodyType1
	var v1 bool
	_, _, _ = proxyId, proxyType, v1
	proxyType = proxyKey & int32FromInt32(3)
	proxyId = proxyKey >> int32(2)
	if v1 = !!(0 <= proxyType && proxyType < int32(b3_bodyTypeCount)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+4245, __ccgo_ts+4292, int32FromInt32(71))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	b3DynamicTree_DestroyProxy(tls, bp+uintptr(proxyType)*112, proxyId)
}

func b3BroadPhase_MoveProxy(tls *_Stack, bp uintptr, proxyKey int32, aabb AABB) {
	var mark uint8
	var proxyId int32
	var proxyType b3BodyType1
	_, _, _ = mark, proxyId, proxyType
	proxyType = proxyKey & int32FromInt32(3)
	proxyId = proxyKey >> int32(2)
	mark = boolUint8(true1 != 0)
	b3DynamicTree_MoveProxyInternal(tls, bp+uintptr(proxyType)*112, proxyId, aabb, mark)
}

func b3BroadPhase_TestOverlap(tls *_Stack, bp uintptr, proxyKeyA int32, proxyKeyB int32) (r uint8) {
	var aabbA, aabbB, v2, v5, v7, v8 AABB
	var proxyIdA, proxyIdB, typeIndexA, typeIndexB int32
	var v1, v4 uintptr
	var v9 uint8
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aabbA, aabbB, proxyIdA, proxyIdB, typeIndexA, typeIndexB, v1, v2, v4, v5, v7, v8, v9
	typeIndexA = proxyKeyA & int32FromInt32(3)
	proxyIdA = proxyKeyA >> int32(2)
	typeIndexB = proxyKeyB & int32FromInt32(3)
	proxyIdB = proxyKeyB >> int32(2)
	v1 = bp + uintptr(typeIndexA)*112
	v2 = (*(*b3TreeNode)(unsafe.Add(nil, (*b3DynamicTree)(unsafe.Pointer(v1)).Nodes+uintptr((*(*b3TreeProxy)(unsafe.Add(nil, (*b3DynamicTree)(unsafe.Pointer(v1)).Proxies+uintptr(proxyIdA)*24))).Node)*32))).Aabb
	goto _3
_3:
	aabbA = v2
	v4 = bp + uintptr(typeIndexB)*112
	v5 = (*(*b3TreeNode)(unsafe.Add(nil, (*b3DynamicTree)(unsafe.Pointer(v4)).Nodes+uintptr((*(*b3TreeProxy)(unsafe.Add(nil, (*b3DynamicTree)(unsafe.Pointer(v4)).Proxies+uintptr(proxyIdB)*24))).Node)*32))).Aabb
	goto _6
_6:
	aabbB = v5
	v7 = aabbA
	v8 = aabbB
	if v7.UpperBound.X < v8.LowerBound.X || v7.LowerBound.X > v8.UpperBound.X {
		v9 = boolUint8(false1 != 0)
		goto _10
	}
	if v7.UpperBound.Y < v8.LowerBound.Y || v7.LowerBound.Y > v8.UpperBound.Y {
		v9 = boolUint8(false1 != 0)
		goto _10
	}
	if v7.UpperBound.Z < v8.LowerBound.Z || v7.LowerBound.Z > v8.UpperBound.Z {
		v9 = boolUint8(false1 != 0)
		goto _10
	}
	v9 = boolUint8(true1 != 0)
	goto _10
_10:
	return v9
}

func b3BroadPhase_GetShapeIndex(tls *_Stack, bp uintptr, proxyKey int32) (r int32) {
	var proxyId1, typeIndex int32
	var v1 uint64_t
	_, _, _ = proxyId1, typeIndex, v1
	typeIndex = proxyKey & int32FromInt32(3)
	proxyId1 = proxyKey >> int32(2)
	v1 = (*(*b3TreeProxy)(unsafe.Add(nil, (*b3DynamicTree)(unsafe.Pointer(bp+uintptr(typeIndex)*112)).Proxies+uintptr(proxyId1)*24))).UserData
	goto _2
_2:
	return int32FromUint64(v1)
}

func b3ValidateBroadPhase(tls *_Stack, bp uintptr) {
	b3DynamicTree_Validate(tls, bp+uintptr(b3_dynamicBody)*112)
	b3DynamicTree_Validate(tls, bp+uintptr(b3_kinematicBody)*112)
	// todo validate every shape AABB is contained in tree AABB
}
