//go:build arm || (tinygo && wasm)

package b3

import (
	"unsafe"
	"reflect"
)

var _ unsafe.Pointer
var _ reflect.Type

func b3CreateHeightField(tls *_Stack, data uintptr) (r4 uintptr) {
	var above, below, clockwise, left, right uint8
	var bottomCellIndex, c1, c2, c3, c4, cellColumnCount, cellCount, cellIndex, cellRowCount, column, column1, columnCount, flags1, flags2, flagsOffset, heightCount, heightsOffset, i, i1, i11, i111, i112, i113, i12, i121, i122, i123, i2, i21, i211, i212, i213, i22, i221, i3, i4, index, index11, index12, index21, index22, leftCellIndex, materialOffset, r, r1, r2, r3, rightCellIndex, row, row1, rowCount, topCellIndex, triangleCount, triangleIndex, triangleIndex1, triangleIndex2, vertexFlagOffset int32
	var byteCount, v2, v4 size_t
	var c, center1, center2, n, n1, n2, n3, next, next1, normal1, normal11, normal12, normal2, normal21, normal22, point1, point12, point21, scale, u, v46, v47, v48, v50, v51, v52, v54, v55, v56, v58, v59, v60, v61, v63, v64 Vec3
	var clampedHeight, cos5Deg, cosAngle, cosAngle1, cosAngle2, cosAngle3, cosAngle4, h11, h111, h12, h121, h122, h123, h21, h211, h212, h213, h22, h221, height, height11, height12, height21, height22, invHeightScale, lengthSquared, lowerHeightBound, s, scaledHeight, separation, separation1, separation2, separation3, separation4, upperHeightBound, x1, x11, x12, x13, x14, x2, x21, x22, x23, x24, z1, z11, z12, z13, z14, z2, z21, z22, z23, z24, v13, v14, v15, v17, v19, v20, v21, v22, v24, v25 float32
	var compressedHeights, decompressedHeights, flags, heights, hf, materialIndices, vertexBits, vertexFlags, v319 uintptr
	var plane, plane11, plane2, v78 Plane
	var vs, vs0, vs1, vs11, vs2, vs3 [3]Vec3
	var v1 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = above, below, bottomCellIndex, byteCount, c, c1, c2, c3, c4, cellColumnCount, cellCount, cellIndex, cellRowCount, center1, center2, clampedHeight, clockwise, column, column1, columnCount, compressedHeights, cos5Deg, cosAngle, cosAngle1, cosAngle2, cosAngle3, cosAngle4, decompressedHeights, flags, flags1, flags2, flagsOffset, h11, h111, h12, h121, h122, h123, h21, h211, h212, h213, h22, h221, height, height11, height12, height21, height22, heightCount, heights, heightsOffset, hf, i, i1, i11, i111, i112, i113, i12, i121, i122, i123, i2, i21, i211, i212, i213, i22, i221, i3, i4, index, index11, index12, index21, index22, invHeightScale, left, leftCellIndex, lengthSquared, lowerHeightBound, materialIndices, materialOffset, n, n1, n2, n3, next, next1, normal1, normal11, normal12, normal2, normal21, normal22, plane, plane11, plane2, point1, point12, point21, r, r1, r2, r3, right, rightCellIndex, row, row1, rowCount, s, scale, scaledHeight, separation, separation1, separation2, separation3, separation4, topCellIndex, triangleCount, triangleIndex, triangleIndex1, triangleIndex2, u, upperHeightBound, vertexBits, vertexFlagOffset, vertexFlags, vs, vs0, vs1, vs11, vs2, vs3, x1, x11, x12, x13, x14, x2, x21, x22, x23, x24, z1, z11, z12, z13, z14, z2, z21, z22, z23, z24, v1, v13, v14, v15, v17, v19, v2, v20, v21, v22, v24, v25, v319, v4, v46, v47, v48, v50, v51, v52, v54, v55, v56, v58, v59, v60, v61, v63, v64, v78
	columnCount = (*HeightFieldDef)(unsafe.Pointer(data)).CountX
	rowCount = (*HeightFieldDef)(unsafe.Pointer(data)).CountZ
	heightCount = columnCount * rowCount
	if v1 = !!(heightCount >= int32FromInt32(4)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12345, __ccgo_ts+12362, int32FromInt32(155))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	cellCount = (columnCount - int32(1)) * (rowCount - int32(1))
	triangleCount = int32(2) * cellCount
	v2 = (uint32(96) + uint32(7)) & ^uint32FromUint32(7)
	goto _3
_3:
	// Single blob: struct followed by the height, material, and flag arrays. Layout
	// mirrors b3HullData/b3MeshData so the recording path can copy it with one memcpy.
	byteCount = v2
	heightsOffset = int32FromUint32(byteCount)
	v4 = (uint32(uint32FromInt32(heightCount)*uint32(2)) + uint32(7)) & ^uint32FromUint32(7)
	goto _5
_5:
	byteCount = byteCount + v4
	materialOffset = int32FromUint32(byteCount)
	v2 = (uint32(uint32FromInt32(cellCount)*uint32(1)) + uint32(7)) & ^uint32FromUint32(7)
	goto _7
_7:
	byteCount = byteCount + v2
	flagsOffset = int32FromUint32(byteCount)
	v2 = (uint32(uint32FromInt32(triangleCount)*uint32(1)) + uint32(7)) & ^uint32FromUint32(7)
	goto _9
_9:
	byteCount = byteCount + v2
	vertexFlagOffset = int32FromUint32(byteCount)
	v2 = (uint32FromInt32((heightCount+int32FromInt32(7))/int32FromInt32(8)) + uint32(7)) & ^uint32FromUint32(7)
	goto _11
_11:
	byteCount = byteCount + v2
	// Zero the whole blob so alignment padding is defined. The construction-time hash
	// sweeps raw bytes and would otherwise pick up uninitialized padding.
	hf = b3Alloc(tls, byteCount)
	memset(tls, hf, 0, byteCount)
	(*HeightFieldData)(unsafe.Pointer(hf)).Version = uint64(0x5A69A297D7ACE1CD)
	(*HeightFieldData)(unsafe.Pointer(hf)).ByteCount = int32FromUint32(byteCount)
	(*HeightFieldData)(unsafe.Pointer(hf)).Scale = (*HeightFieldDef)(unsafe.Pointer(data)).Scale
	(*HeightFieldData)(unsafe.Pointer(hf)).ColumnCount = columnCount
	(*HeightFieldData)(unsafe.Pointer(hf)).RowCount = rowCount
	(*HeightFieldData)(unsafe.Pointer(hf)).HeightsOffset = heightsOffset
	(*HeightFieldData)(unsafe.Pointer(hf)).MaterialOffset = materialOffset
	(*HeightFieldData)(unsafe.Pointer(hf)).FlagsOffset = flagsOffset
	(*HeightFieldData)(unsafe.Pointer(hf)).VertexFlagOffset = vertexFlagOffset
	(*HeightFieldData)(unsafe.Pointer(hf)).Clockwise = (*HeightFieldDef)(unsafe.Pointer(data)).ClockwiseWinding
	compressedHeights = uintptr(int32(hf) + heightsOffset)
	materialIndices = uintptr(int32(hf) + materialOffset)
	flags = uintptr(int32(hf) + flagsOffset)
	heights = (*HeightFieldDef)(unsafe.Pointer(data)).heights
	if v1 = !!((*HeightFieldDef)(unsafe.Pointer(data)).GlobalMinimumHeight <= (*HeightFieldDef)(unsafe.Pointer(data)).GlobalMaximumHeight); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12392, __ccgo_ts+12362, int32FromInt32(194))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	(*HeightFieldData)(unsafe.Pointer(hf)).MinHeight = (*HeightFieldDef)(unsafe.Pointer(data)).GlobalMinimumHeight
	(*HeightFieldData)(unsafe.Pointer(hf)).MaxHeight = (*HeightFieldDef)(unsafe.Pointer(data)).GlobalMaximumHeight
	v13 = (*HeightFieldData)(unsafe.Pointer(hf)).MaxHeight - (*HeightFieldData)(unsafe.Pointer(hf)).MinHeight
	v14 = float32(float32FromFloat32(0.005) * b3GetLengthUnitsPerMeter(tls))
	if v13 > v14 {
		v17 = v13
	} else {
		v17 = v14
	}
	v15 = v17
	goto _16
_16:
	height = v15
	(*HeightFieldData)(unsafe.Pointer(hf)).HeightScale = height / float32(int32FromInt32(_UINT16_MAX3))
	lowerHeightBound = (*HeightFieldData)(unsafe.Pointer(hf)).MaxHeight
	upperHeightBound = (*HeightFieldData)(unsafe.Pointer(hf)).MinHeight
	invHeightScale = float32FromFloat32(1) / (*HeightFieldData)(unsafe.Pointer(hf)).HeightScale
	i = 0
	for {
		if !(i < heightCount) {
			break
		}
		v13 = *(*float32)(unsafe.Add(nil, heights+uintptr(i)*4))
		v14 = (*HeightFieldData)(unsafe.Pointer(hf)).MinHeight
		v15 = (*HeightFieldData)(unsafe.Pointer(hf)).MaxHeight
		if v13 < v14 {
			v19 = v14
		} else {
			if v15 < v13 {
				v20 = v15
			} else {
				v20 = v13
			}
			v19 = v20
		}
		v17 = v19
		goto _23
	_23:
		clampedHeight = v17
		scaledHeight = float32((clampedHeight - (*HeightFieldData)(unsafe.Pointer(hf)).MinHeight) * invHeightScale)
		v21 = scaledHeight
		v22 = float32(int32FromInt32(_UINT16_MAX3))
		if v21 < v22 {
			v25 = v21
		} else {
			v25 = v22
		}
		v24 = v25
		goto _29
	_29:
		*(*uint16_t)(unsafe.Add(nil, compressedHeights+uintptr(i)*2)) = uint16(v24)
		v13 = lowerHeightBound
		v14 = clampedHeight
		if v13 < v14 {
			v17 = v13
		} else {
			v17 = v14
		}
		v15 = v17
		goto _34
	_34:
		lowerHeightBound = v15
		v13 = upperHeightBound
		v14 = clampedHeight
		if v13 > v14 {
			v17 = v13
		} else {
			v17 = v14
		}
		v15 = v17
		goto _39
	_39:
		upperHeightBound = v15
		goto _18
	_18:
		;
		i = i + 1
	}
	// Use decompressed heights for accurate convexity metrics.
	decompressedHeights = b3Alloc(tls, uint32(uint32FromInt32(heightCount)*uint32(4)))
	i1 = 0
	for {
		if !(i1 < heightCount) {
			break
		}
		*(*float32)(unsafe.Add(nil, decompressedHeights+uintptr(i1)*4)) = (*HeightFieldData)(unsafe.Pointer(hf)).MinHeight + float32((*HeightFieldData)(unsafe.Pointer(hf)).HeightScale*float32(*(*uint16_t)(unsafe.Add(nil, compressedHeights+uintptr(i1)*2))))
		goto _41
	_41:
		;
		i1 = i1 + 1
	}
	heights = decompressedHeights
	if (*HeightFieldDef)(unsafe.Pointer(data)).materialIndices != uintptrFromInt32(0) {
		i2 = 0
		for {
			if !(i2 < cellCount) {
				break
			}
			*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(i2))) = *(*uint8_t)(unsafe.Add(nil, (*HeightFieldDef)(unsafe.Pointer(data)).materialIndices+uintptr(i2)))
			goto _42
		_42:
			;
			i2 = i2 + 1
		}
	} else {
		i3 = 0
		for {
			if !(i3 < cellCount) {
				break
			}
			*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(i3))) = uint8(0)
			goto _43
		_43:
			;
			i3 = i3 + 1
		}
	}
	(*HeightFieldData)(unsafe.Pointer(hf)).Aabb.LowerBound = Vec3{
		Y: float32((*HeightFieldData)(unsafe.Pointer(hf)).Scale.Y * lowerHeightBound),
	}
	(*HeightFieldData)(unsafe.Pointer(hf)).Aabb.UpperBound = Vec3{
		X: float32((*HeightFieldData)(unsafe.Pointer(hf)).Scale.X * float32((*HeightFieldData)(unsafe.Pointer(hf)).ColumnCount-int32FromInt32(1))),
		Y: float32((*HeightFieldData)(unsafe.Pointer(hf)).Scale.Y * upperHeightBound),
		Z: float32((*HeightFieldData)(unsafe.Pointer(hf)).Scale.Z * float32((*HeightFieldData)(unsafe.Pointer(hf)).RowCount-int32FromInt32(1))),
	}
	cos5Deg = float32FromFloat32(0.9962)
	scale = (*HeightFieldData)(unsafe.Pointer(hf)).Scale
	triangleIndex = 0
	row = 0
	for {
		if !(row < rowCount-int32(1)) {
			break
		}
		column = 0
		for {
			if !(column < columnCount-int32(1)) {
				break
			}
			// todo compute convexity flags
			// This requires a couple things
			// - determine all 3 adjacent triangles for each triangle
			// - consider clockwise winding
			// - consider borders where there is no adjacent triangle
			triangleIndex1 = triangleIndex
			triangleIndex2 = triangleIndex + int32(1)
			triangleIndex = triangleIndex + int32(2)
			cellIndex = row*(columnCount-int32(1)) + column
			if int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(cellIndex)))) == int32(_B3_HEIGHT_FIELD_HOLE1) {
				goto _45
			}
			flags1 = 0
			flags2 = 0
			index11 = row*columnCount + column
			index12 = index11 + int32(1)
			index21 = (row+int32(1))*columnCount + column
			index22 = index21 + int32(1)
			height11 = *(*float32)(unsafe.Add(nil, heights+uintptr(index11)*4))
			height12 = *(*float32)(unsafe.Add(nil, heights+uintptr(index12)*4))
			height21 = *(*float32)(unsafe.Add(nil, heights+uintptr(index21)*4))
			height22 = *(*float32)(unsafe.Add(nil, heights+uintptr(index22)*4))
			x1 = float32(column)
			x2 = float32(column + int32FromInt32(1))
			z1 = float32(row)
			z2 = float32(row + int32FromInt32(1))
			v46 = scale
			v47 = Vec3{
				X: x1,
				Y: height11,
				Z: z1,
			}
			v48 = Vec3{
				X: float32(v46.X * v47.X),
				Y: float32(v46.Y * v47.Y),
				Z: float32(v46.Z * v47.Z),
			}
			goto _49
		_49:
			vs0[0] = v48
			v46 = scale
			v47 = Vec3{
				X: x1,
				Y: height21,
				Z: z2,
			}
			v48 = Vec3{
				X: float32(v46.X * v47.X),
				Y: float32(v46.Y * v47.Y),
				Z: float32(v46.Z * v47.Z),
			}
			goto _53
		_53:
			vs0[int32(1)] = v48
			v46 = scale
			v47 = Vec3{
				X: x2,
				Y: height12,
				Z: z1,
			}
			v48 = Vec3{
				X: float32(v46.X * v47.X),
				Y: float32(v46.Y * v47.Y),
				Z: float32(v46.Z * v47.Z),
			}
			goto _57
		_57:
			vs0[int32(2)] = v48
			v46 = vs0[0]
			v47 = vs0[int32(1)]
			v48 = v46
			v50 = Vec3{
				X: v47.X - v48.X,
				Y: v47.Y - v48.Y,
				Z: v47.Z - v48.Z,
			}
			goto _62
		_62:
			v51 = vs0[int32(2)]
			v52 = v46
			v54 = Vec3{
				X: v51.X - v52.X,
				Y: v51.Y - v52.Y,
				Z: v51.Z - v52.Z,
			}
			goto _66
		_66:
			v55 = v50
			v56 = v54
			c.X = float32(v55.Y*v56.Z) - float32(v55.Z*v56.Y)
			c.Y = float32(v55.Z*v56.X) - float32(v55.X*v56.Z)
			c.Z = float32(v55.X*v56.Y) - float32(v55.Y*v56.X)
			v58 = c
			goto _70
		_70:
			plane.Normal = v58
			v59 = plane.Normal
			lengthSquared = float32(v59.X*v59.X) + float32(v59.Y*v59.Y) + float32(v59.Z*v59.Z)
			if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
				s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
				u = Vec3{
					X: float32(s * v59.X),
					Y: float32(s * v59.Y),
					Z: float32(s * v59.Z),
				}
				v60 = u
				goto _73
			}
			v60 = Vec3{}
			goto _73
		_73:
			plane.Normal = v60
			v61 = plane.Normal
			v63 = v46
			v13 = float32(v61.X*v63.X) + float32(v61.Y*v63.Y) + float32(v61.Z*v63.Z)
			goto _77
		_77:
			plane.Offset = v13
			v78 = plane
			goto _79
		_79:
			plane11 = v78
			v46 = vs0[0]
			v47 = vs0[int32(1)]
			v48 = Vec3{
				X: v46.X + v47.X,
				Y: v46.Y + v47.Y,
				Z: v46.Z + v47.Z,
			}
			goto _83
		_83:
			v50 = v48
			v51 = vs0[int32(2)]
			v52 = Vec3{
				X: v50.X + v51.X,
				Y: v50.Y + v51.Y,
				Z: v50.Z + v51.Z,
			}
			goto _87
		_87:
			v13 = float32FromFloat32(1) / float32FromFloat32(3)
			v54 = v52
			v55 = Vec3{
				X: float32(v13 * v54.X),
				Y: float32(v13 * v54.Y),
				Z: float32(v13 * v54.Z),
			}
			goto _91
		_91:
			center1 = v55
			v46 = scale
			v47 = Vec3{
				X: x2,
				Y: height22,
				Z: z2,
			}
			v48 = Vec3{
				X: float32(v46.X * v47.X),
				Y: float32(v46.Y * v47.Y),
				Z: float32(v46.Z * v47.Z),
			}
			goto _95
		_95:
			vs11[0] = v48
			v46 = scale
			v47 = Vec3{
				X: x2,
				Y: height12,
				Z: z1,
			}
			v48 = Vec3{
				X: float32(v46.X * v47.X),
				Y: float32(v46.Y * v47.Y),
				Z: float32(v46.Z * v47.Z),
			}
			goto _99
		_99:
			vs11[int32(1)] = v48
			v46 = scale
			v47 = Vec3{
				X: x1,
				Y: height21,
				Z: z2,
			}
			v48 = Vec3{
				X: float32(v46.X * v47.X),
				Y: float32(v46.Y * v47.Y),
				Z: float32(v46.Z * v47.Z),
			}
			goto _103
		_103:
			vs11[int32(2)] = v48
			v46 = vs11[0]
			v47 = vs11[int32(1)]
			v48 = v46
			v50 = Vec3{
				X: v47.X - v48.X,
				Y: v47.Y - v48.Y,
				Z: v47.Z - v48.Z,
			}
			goto _108
		_108:
			v51 = vs11[int32(2)]
			v52 = v46
			v54 = Vec3{
				X: v51.X - v52.X,
				Y: v51.Y - v52.Y,
				Z: v51.Z - v52.Z,
			}
			goto _112
		_112:
			v55 = v50
			v56 = v54
			c.X = float32(v55.Y*v56.Z) - float32(v55.Z*v56.Y)
			c.Y = float32(v55.Z*v56.X) - float32(v55.X*v56.Z)
			c.Z = float32(v55.X*v56.Y) - float32(v55.Y*v56.X)
			v58 = c
			goto _116
		_116:
			plane.Normal = v58
			v59 = plane.Normal
			lengthSquared = float32(v59.X*v59.X) + float32(v59.Y*v59.Y) + float32(v59.Z*v59.Z)
			if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
				s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
				u = Vec3{
					X: float32(s * v59.X),
					Y: float32(s * v59.Y),
					Z: float32(s * v59.Z),
				}
				v60 = u
				goto _119
			}
			v60 = Vec3{}
			goto _119
		_119:
			plane.Normal = v60
			v61 = plane.Normal
			v63 = v46
			v13 = float32(v61.X*v63.X) + float32(v61.Y*v63.Y) + float32(v61.Z*v63.Z)
			goto _123
		_123:
			plane.Offset = v13
			v78 = plane
			goto _125
		_125:
			plane2 = v78
			v46 = vs11[0]
			v47 = vs11[int32(1)]
			v48 = Vec3{
				X: v46.X + v47.X,
				Y: v46.Y + v47.Y,
				Z: v46.Z + v47.Z,
			}
			goto _129
		_129:
			v50 = v48
			v51 = vs11[int32(2)]
			v52 = Vec3{
				X: v50.X + v51.X,
				Y: v50.Y + v51.Y,
				Z: v50.Z + v51.Z,
			}
			goto _133
		_133:
			v13 = float32FromFloat32(1) / float32FromFloat32(3)
			v54 = v52
			v55 = Vec3{
				X: float32(v13 * v54.X),
				Y: float32(v13 * v54.Y),
				Z: float32(v13 * v54.Z),
			}
			goto _137
		_137:
			center2 = v55
			v78 = plane11
			v46 = v78.Normal
			v47 = vs11[0]
			v14 = float32(v46.X*v47.X) + float32(v46.Y*v47.Y) + float32(v46.Z*v47.Z)
			goto _144
		_144:
			v13 = v14 - v78.Offset
			goto _140
		_140:
			separation = v13
			v48 = plane11.Normal
			v50 = plane2.Normal
			v15 = float32(v48.X*v50.X) + float32(v48.Y*v50.Y) + float32(v48.Z*v50.Z)
			goto _148
		_148:
			cosAngle = v15
			if separation > float32FromFloat32(0) || cosAngle > cos5Deg {
				flags1 = flags1 | int32(b3_concaveEdge2)
				flags2 = flags2 | int32(b3_concaveEdge2)
			}
			if separation < float32FromFloat32(0) || cosAngle > cos5Deg {
				flags1 = flags1 | int32(b3_inverseConcaveEdge2)
				flags2 = flags2 | int32(b3_inverseConcaveEdge2)
			}
			_ = uint32FromInt64(4)
			_ = uint32FromInt64(4)
			// top
			topCellIndex = (row-int32(1))*(columnCount-int32(1)) + column
			if row > 0 && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(topCellIndex)))) != int32(_B3_HEIGHT_FIELD_HOLE1) {
				if v1 = !!(0 <= topCellIndex && topCellIndex < cellCount); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12447, __ccgo_ts+12362, int32FromInt32(328))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				r = row - int32(1)
				c1 = column
				i11 = r*columnCount + c1
				i12 = i11 + int32(1)
				i21 = (r+int32(1))*columnCount + c1
				i22 = i21 + int32(1)
				if v1 = !!(i21 == index11); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12493, __ccgo_ts+12362, int32FromInt32(338))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				if v1 = !!(i22 == index12); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12508, __ccgo_ts+12362, int32FromInt32(339))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				// float h11 = heights[i11];
				h12 = *(*float32)(unsafe.Add(nil, heights+uintptr(i12)*4))
				h21 = *(*float32)(unsafe.Add(nil, heights+uintptr(i21)*4))
				h22 = *(*float32)(unsafe.Add(nil, heights+uintptr(i22)*4))
				x11 = float32(c1)
				x21 = float32(c1 + int32FromInt32(1))
				z11 = float32(r)
				z21 = float32(r + int32FromInt32(1))
				v46 = scale
				v47 = Vec3{
					X: x21,
					Y: h22,
					Z: z21,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _155
			_155:
				vs[0] = v48
				v46 = scale
				v47 = Vec3{
					X: x21,
					Y: h12,
					Z: z11,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _159
			_159:
				vs[int32(1)] = v48
				v46 = scale
				v47 = Vec3{
					X: x11,
					Y: h21,
					Z: z21,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _163
			_163:
				vs[int32(2)] = v48
				v46 = vs[int32(1)]
				v47 = vs[0]
				v48 = Vec3{
					X: v46.X - v47.X,
					Y: v46.Y - v47.Y,
					Z: v46.Z - v47.Z,
				}
				goto _167
			_167:
				v50 = vs[int32(2)]
				v51 = vs[0]
				v52 = Vec3{
					X: v50.X - v51.X,
					Y: v50.Y - v51.Y,
					Z: v50.Z - v51.Z,
				}
				goto _171
			_171:
				v54 = v48
				v55 = v52
				c.X = float32(v54.Y*v55.Z) - float32(v54.Z*v55.Y)
				c.Y = float32(v54.Z*v55.X) - float32(v54.X*v55.Z)
				c.Z = float32(v54.X*v55.Y) - float32(v54.Y*v55.X)
				v56 = c
				goto _175
			_175:
				v58 = v56
				lengthSquared = float32(v58.X*v58.X) + float32(v58.Y*v58.Y) + float32(v58.Z*v58.Z)
				if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
					s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
					u = Vec3{
						X: float32(s * v58.X),
						Y: float32(s * v58.Y),
						Z: float32(s * v58.Z),
					}
					v59 = u
					goto _178
				}
				v59 = Vec3{}
				goto _178
			_178:
				n = v59
				v78 = plane11
				v60 = v78.Normal
				v61 = vs[int32(1)]
				v14 = float32(v60.X*v61.X) + float32(v60.Y*v61.Y) + float32(v60.Z*v61.Z)
				goto _185
			_185:
				v13 = v14 - v78.Offset
				goto _181
			_181:
				separation1 = v13
				v63 = plane11.Normal
				v64 = n
				v15 = float32(v63.X*v64.X) + float32(v63.Y*v64.Y) + float32(v63.Z*v64.Z)
				goto _189
			_189:
				cosAngle1 = v15
				if separation1 > float32FromFloat32(0) || cosAngle1 > cos5Deg {
					flags1 = flags1 | int32(b3_concaveEdge3)
				}
				if separation1 < float32FromFloat32(0) || cosAngle1 > cos5Deg {
					flags1 = flags1 | int32(b3_inverseConcaveEdge3)
				}
			}
			bottomCellIndex = (row+int32(1))*(columnCount-int32(1)) + column
			if row+int32(1) < rowCount-int32(1) && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(bottomCellIndex)))) != int32(_B3_HEIGHT_FIELD_HOLE1) {
				if v1 = !!(0 <= bottomCellIndex && bottomCellIndex < cellCount); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12523, __ccgo_ts+12362, int32FromInt32(374))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				r1 = row + int32(1)
				c2 = column
				i111 = r1*columnCount + c2
				i121 = i111 + int32(1)
				i211 = (r1+int32(1))*columnCount + c2
				// int i22 = i21 + 1;
				if v1 = !!(i111 == index21); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12575, __ccgo_ts+12362, int32FromInt32(384))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				if v1 = !!(i121 == index22); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12590, __ccgo_ts+12362, int32FromInt32(385))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				h11 = *(*float32)(unsafe.Add(nil, heights+uintptr(i111)*4))
				h121 = *(*float32)(unsafe.Add(nil, heights+uintptr(i121)*4))
				h211 = *(*float32)(unsafe.Add(nil, heights+uintptr(i211)*4))
				// float h22 = heights[i22];
				x12 = float32(c2)
				x22 = float32(c2 + int32FromInt32(1))
				z12 = float32(r1)
				z22 = float32(r1 + int32FromInt32(1))
				v46 = scale
				v47 = Vec3{
					X: x12,
					Y: h11,
					Z: z12,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _196
			_196:
				vs1[0] = v48
				v46 = scale
				v47 = Vec3{
					X: x12,
					Y: h211,
					Z: z22,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _200
			_200:
				vs1[int32(1)] = v48
				v46 = scale
				v47 = Vec3{
					X: x22,
					Y: h121,
					Z: z12,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _204
			_204:
				vs1[int32(2)] = v48
				v46 = vs1[int32(1)]
				v47 = vs1[0]
				v48 = Vec3{
					X: v46.X - v47.X,
					Y: v46.Y - v47.Y,
					Z: v46.Z - v47.Z,
				}
				goto _208
			_208:
				v50 = vs1[int32(2)]
				v51 = vs1[0]
				v52 = Vec3{
					X: v50.X - v51.X,
					Y: v50.Y - v51.Y,
					Z: v50.Z - v51.Z,
				}
				goto _212
			_212:
				v54 = v48
				v55 = v52
				c.X = float32(v54.Y*v55.Z) - float32(v54.Z*v55.Y)
				c.Y = float32(v54.Z*v55.X) - float32(v54.X*v55.Z)
				c.Z = float32(v54.X*v55.Y) - float32(v54.Y*v55.X)
				v56 = c
				goto _216
			_216:
				v58 = v56
				lengthSquared = float32(v58.X*v58.X) + float32(v58.Y*v58.Y) + float32(v58.Z*v58.Z)
				if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
					s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
					u = Vec3{
						X: float32(s * v58.X),
						Y: float32(s * v58.Y),
						Z: float32(s * v58.Z),
					}
					v59 = u
					goto _219
				}
				v59 = Vec3{}
				goto _219
			_219:
				n1 = v59
				v78 = plane2
				v60 = v78.Normal
				v61 = vs1[int32(1)]
				v14 = float32(v60.X*v61.X) + float32(v60.Y*v61.Y) + float32(v60.Z*v61.Z)
				goto _226
			_226:
				v13 = v14 - v78.Offset
				goto _222
			_222:
				separation2 = v13
				v63 = plane2.Normal
				v64 = n1
				v15 = float32(v63.X*v64.X) + float32(v63.Y*v64.Y) + float32(v63.Z*v64.Z)
				goto _230
			_230:
				cosAngle2 = v15
				if separation2 > float32FromFloat32(0) || cosAngle2 > cos5Deg {
					flags2 = flags2 | int32(b3_concaveEdge3)
				}
				if separation2 < float32FromFloat32(0) || cosAngle2 > cos5Deg {
					flags2 = flags2 | int32(b3_inverseConcaveEdge3)
				}
			}
			leftCellIndex = row*(columnCount-int32(1)) + column - int32(1)
			if column-int32(1) >= 0 && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(leftCellIndex)))) != int32(_B3_HEIGHT_FIELD_HOLE1) {
				if v1 = !!(0 <= leftCellIndex && leftCellIndex < cellCount); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12605, __ccgo_ts+12362, int32FromInt32(420))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				r2 = row
				c3 = column - int32(1)
				i112 = r2*columnCount + c3
				i122 = i112 + int32(1)
				i212 = (r2+int32(1))*columnCount + c3
				i221 = i212 + int32(1)
				if v1 = !!(i122 == index11); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12653, __ccgo_ts+12362, int32FromInt32(430))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				if v1 = !!(i221 == index21); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12668, __ccgo_ts+12362, int32FromInt32(431))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				// float h11 = heights[i11];
				h122 = *(*float32)(unsafe.Add(nil, heights+uintptr(i122)*4))
				h212 = *(*float32)(unsafe.Add(nil, heights+uintptr(i212)*4))
				h221 = *(*float32)(unsafe.Add(nil, heights+uintptr(i221)*4))
				x13 = float32(c3)
				x23 = float32(c3 + int32FromInt32(1))
				z13 = float32(r2)
				z23 = float32(r2 + int32FromInt32(1))
				v46 = scale
				v47 = Vec3{
					X: x23,
					Y: h221,
					Z: z23,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _237
			_237:
				vs2[0] = v48
				v46 = scale
				v47 = Vec3{
					X: x23,
					Y: h122,
					Z: z13,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _241
			_241:
				vs2[int32(1)] = v48
				v46 = scale
				v47 = Vec3{
					X: x13,
					Y: h212,
					Z: z23,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _245
			_245:
				vs2[int32(2)] = v48
				v46 = vs2[int32(1)]
				v47 = vs2[0]
				v48 = Vec3{
					X: v46.X - v47.X,
					Y: v46.Y - v47.Y,
					Z: v46.Z - v47.Z,
				}
				goto _249
			_249:
				v50 = vs2[int32(2)]
				v51 = vs2[0]
				v52 = Vec3{
					X: v50.X - v51.X,
					Y: v50.Y - v51.Y,
					Z: v50.Z - v51.Z,
				}
				goto _253
			_253:
				v54 = v48
				v55 = v52
				c.X = float32(v54.Y*v55.Z) - float32(v54.Z*v55.Y)
				c.Y = float32(v54.Z*v55.X) - float32(v54.X*v55.Z)
				c.Z = float32(v54.X*v55.Y) - float32(v54.Y*v55.X)
				v56 = c
				goto _257
			_257:
				v58 = v56
				lengthSquared = float32(v58.X*v58.X) + float32(v58.Y*v58.Y) + float32(v58.Z*v58.Z)
				if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
					s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
					u = Vec3{
						X: float32(s * v58.X),
						Y: float32(s * v58.Y),
						Z: float32(s * v58.Z),
					}
					v59 = u
					goto _260
				}
				v59 = Vec3{}
				goto _260
			_260:
				n2 = v59
				v78 = plane11
				v60 = v78.Normal
				v61 = vs2[int32(2)]
				v14 = float32(v60.X*v61.X) + float32(v60.Y*v61.Y) + float32(v60.Z*v61.Z)
				goto _267
			_267:
				v13 = v14 - v78.Offset
				goto _263
			_263:
				separation3 = v13
				v63 = plane11.Normal
				v64 = n2
				v15 = float32(v63.X*v64.X) + float32(v63.Y*v64.Y) + float32(v63.Z*v64.Z)
				goto _271
			_271:
				cosAngle3 = v15
				if separation3 > float32FromFloat32(0) || cosAngle3 > cos5Deg {
					flags1 = flags1 | int32(b3_concaveEdge1)
				}
				if separation3 < float32FromFloat32(0) || cosAngle3 > cos5Deg {
					flags1 = flags1 | int32(b3_inverseConcaveEdge1)
				}
			}
			rightCellIndex = row*(columnCount-int32(1)) + column + int32(1)
			if column+int32(1) < columnCount-int32(1) && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(rightCellIndex)))) != int32(_B3_HEIGHT_FIELD_HOLE1) {
				if v1 = !!(0 <= rightCellIndex && rightCellIndex < cellCount); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12683, __ccgo_ts+12362, int32FromInt32(466))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				r3 = row
				c4 = column + int32(1)
				i113 = r3*columnCount + c4
				i123 = i113 + int32(1)
				i213 = (r3+int32(1))*columnCount + c4
				// int i22 = i21 + 1;
				if v1 = !!(i113 == index12); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12733, __ccgo_ts+12362, int32FromInt32(476))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				if v1 = !!(i213 == index22); !v1 {
					b3InternalAssert(tls, __ccgo_ts+12748, __ccgo_ts+12362, int32FromInt32(477))
				}
				_ = v1 || bool(int32FromInt32(0) != 0)
				h111 = *(*float32)(unsafe.Add(nil, heights+uintptr(i113)*4))
				h123 = *(*float32)(unsafe.Add(nil, heights+uintptr(i123)*4))
				h213 = *(*float32)(unsafe.Add(nil, heights+uintptr(i213)*4))
				// float h22 = heights[i22];
				x14 = float32(c4)
				x24 = float32(c4 + int32FromInt32(1))
				z14 = float32(r3)
				z24 = float32(r3 + int32FromInt32(1))
				v46 = scale
				v47 = Vec3{
					X: x14,
					Y: h111,
					Z: z14,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _278
			_278:
				vs3[0] = v48
				v46 = scale
				v47 = Vec3{
					X: x14,
					Y: h213,
					Z: z24,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _282
			_282:
				vs3[int32(1)] = v48
				v46 = scale
				v47 = Vec3{
					X: x24,
					Y: h123,
					Z: z14,
				}
				v48 = Vec3{
					X: float32(v46.X * v47.X),
					Y: float32(v46.Y * v47.Y),
					Z: float32(v46.Z * v47.Z),
				}
				goto _286
			_286:
				vs3[int32(2)] = v48
				v46 = vs3[int32(1)]
				v47 = vs3[0]
				v48 = Vec3{
					X: v46.X - v47.X,
					Y: v46.Y - v47.Y,
					Z: v46.Z - v47.Z,
				}
				goto _290
			_290:
				v50 = vs3[int32(2)]
				v51 = vs3[0]
				v52 = Vec3{
					X: v50.X - v51.X,
					Y: v50.Y - v51.Y,
					Z: v50.Z - v51.Z,
				}
				goto _294
			_294:
				v54 = v48
				v55 = v52
				c.X = float32(v54.Y*v55.Z) - float32(v54.Z*v55.Y)
				c.Y = float32(v54.Z*v55.X) - float32(v54.X*v55.Z)
				c.Z = float32(v54.X*v55.Y) - float32(v54.Y*v55.X)
				v56 = c
				goto _298
			_298:
				v58 = v56
				lengthSquared = float32(v58.X*v58.X) + float32(v58.Y*v58.Y) + float32(v58.Z*v58.Z)
				if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
					s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
					u = Vec3{
						X: float32(s * v58.X),
						Y: float32(s * v58.Y),
						Z: float32(s * v58.Z),
					}
					v59 = u
					goto _301
				}
				v59 = Vec3{}
				goto _301
			_301:
				n3 = v59
				v78 = plane2
				v60 = v78.Normal
				v61 = vs3[int32(2)]
				v14 = float32(v60.X*v61.X) + float32(v60.Y*v61.Y) + float32(v60.Z*v61.Z)
				goto _308
			_308:
				v13 = v14 - v78.Offset
				goto _304
			_304:
				separation4 = v13
				v63 = plane2.Normal
				v64 = n3
				v15 = float32(v63.X*v64.X) + float32(v63.Y*v64.Y) + float32(v63.Z*v64.Z)
				goto _312
			_312:
				cosAngle4 = v15
				if separation4 > float32FromFloat32(0) || cosAngle4 > cos5Deg {
					flags2 = flags2 | int32(b3_concaveEdge1)
				}
				if separation4 < float32FromFloat32(0) || cosAngle4 > cos5Deg {
					flags2 = flags2 | int32(b3_inverseConcaveEdge1)
				}
			}
			if v1 = !!(0 <= flags1 && flags1 <= int32(_UINT8_MAX1)); !v1 {
				b3InternalAssert(tls, __ccgo_ts+12763, __ccgo_ts+12362, int32FromInt32(509))
			}
			_ = v1 || bool(int32FromInt32(0) != 0)
			if v1 = !!(0 <= flags2 && flags2 <= int32(_UINT8_MAX1)); !v1 {
				b3InternalAssert(tls, __ccgo_ts+12798, __ccgo_ts+12362, int32FromInt32(510))
			}
			_ = v1 || bool(int32FromInt32(0) != 0)
			*(*uint8_t)(unsafe.Add(nil, flags+uintptr(triangleIndex1))) = uint8FromInt32(flags1)
			*(*uint8_t)(unsafe.Add(nil, flags+uintptr(triangleIndex2))) = uint8FromInt32(flags2)
			goto _45
		_45:
			;
			column = column + 1
		}
		goto _44
	_44:
		;
		row = row + 1
	}
	if v1 = !!(triangleIndex == triangleCount); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12833, __ccgo_ts+12362, int32FromInt32(517))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	// b3MeshVertexFlags
	vertexFlags = b3Alloc(tls, uint32(uint32FromInt32(heightCount)*uint32(1)))
	memset(tls, vertexFlags, int32(b3_flatVertex), uint32(uint32FromInt32(heightCount)*uint32(1)))
	clockwise = boolUint8(int32FromUint8((*HeightFieldData)(unsafe.Pointer(hf)).Clockwise) != 0)
	cellColumnCount = columnCount - int32(1)
	cellRowCount = rowCount - int32(1)
	row1 = 0
	for {
		if !(row1 < rowCount) {
			break
		}
		column1 = 0
		for {
			if !(column1 < columnCount) {
				break
			}
			index = row1*columnCount + column1
			point1 = b3GetGridPoint(tls, heights, columnCount, scale, row1, column1)
			if column1 < cellColumnCount {
				below = boolUint8(row1 < cellRowCount && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(row1*cellColumnCount+column1)))) != int32(_B3_HEIGHT_FIELD_HOLE1))
				above = boolUint8(row1 > 0 && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr((row1-int32(1))*cellColumnCount+column1)))) != int32(_B3_HEIGHT_FIELD_HOLE1))
				if below != 0 && above != 0 {
					next = b3GetGridPoint(tls, heights, columnCount, scale, row1, column1+int32(1))
					normal1 = b3GetGridTriangleNormal(tls, heights, columnCount, scale, row1, column1, boolUint8(false1 != 0))
					normal2 = b3GetGridTriangleNormal(tls, heights, columnCount, scale, row1-int32(1), column1, boolUint8(true1 != 0))
					b3MarkGridEdge(tls, vertexFlags, index+int32(1), index, next, point1, normal1, normal2, clockwise)
				} else {
					if below != 0 || above != 0 {
						b3MarkGridBoundary(tls, vertexFlags, index, index+int32(1))
					}
				}
			}
			if row1 < cellRowCount {
				right = boolUint8(column1 < cellColumnCount && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(row1*cellColumnCount+column1)))) != int32(_B3_HEIGHT_FIELD_HOLE1))
				left = boolUint8(column1 > 0 && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(row1*cellColumnCount+column1-int32(1))))) != int32(_B3_HEIGHT_FIELD_HOLE1))
				if right != 0 && left != 0 {
					next1 = b3GetGridPoint(tls, heights, columnCount, scale, row1+int32(1), column1)
					normal11 = b3GetGridTriangleNormal(tls, heights, columnCount, scale, row1, column1, boolUint8(false1 != 0))
					normal21 = b3GetGridTriangleNormal(tls, heights, columnCount, scale, row1, column1-int32(1), boolUint8(true1 != 0))
					b3MarkGridEdge(tls, vertexFlags, index, index+columnCount, point1, next1, normal11, normal21, clockwise)
				} else {
					if right != 0 || left != 0 {
						b3MarkGridBoundary(tls, vertexFlags, index, index+columnCount)
					}
				}
			}
			if row1 < cellRowCount && column1 < cellColumnCount && int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(row1*cellColumnCount+column1)))) != int32(_B3_HEIGHT_FIELD_HOLE1) {
				point21 = b3GetGridPoint(tls, heights, columnCount, scale, row1+int32(1), column1)
				point12 = b3GetGridPoint(tls, heights, columnCount, scale, row1, column1+int32(1))
				normal12 = b3GetGridTriangleNormal(tls, heights, columnCount, scale, row1, column1, boolUint8(false1 != 0))
				normal22 = b3GetGridTriangleNormal(tls, heights, columnCount, scale, row1, column1, boolUint8(true1 != 0))
				b3MarkGridEdge(tls, vertexFlags, index+columnCount, index+int32(1), point21, point12, normal12, normal22, clockwise)
			}
			goto _317
		_317:
			;
			column1 = column1 + 1
		}
		goto _316
	_316:
		;
		row1 = row1 + 1
	}
	vertexBits = uintptr(int32(hf) + vertexFlagOffset)
	i4 = 0
	for {
		if !(i4 < heightCount) {
			break
		}
		if int32FromUint8(*(*uint8_t)(unsafe.Add(nil, vertexFlags+uintptr(i4)))) == 0 {
			v319 = vertexBits + uintptr(i4>>int32(3))
			*(*uint8_t)(unsafe.Pointer(v319)) = uint8_t(int32(*(*uint8_t)(unsafe.Pointer(v319))) | int32FromUint8(uint8FromInt32(int32FromInt32(1)<<(i4&int32FromInt32(7)))))
		}
		goto _318
	_318:
		;
		i4 = i4 + 1
	}
	b3Free(tls, vertexFlags, uint32(uint32FromInt32(heightCount)*uint32(1)))
	b3Free(tls, decompressedHeights, uint32(uint32FromInt32(heightCount)*uint32(4)))
	(*HeightFieldData)(unsafe.Pointer(hf)).Hash = uint64(0)
	(*HeightFieldData)(unsafe.Pointer(hf)).Hash = b3Hash64NonZero(tls, hf, (*HeightFieldData)(unsafe.Pointer(hf)).ByteCount)
	return hf
}

// C documentation
//
//	// Decode the four corner vertices of a height field cell into local space.
//	// Output order matches the index naming used throughout this file:
//	// corners[0] = (column, row), corners[1] = (column + 1, row),
//	// corners[2] = (column, row + 1), corners[3] = (column + 1, row + 1).
func b3GetHeightFieldCellCorners(tls *_Stack, hf1 uintptr, row int32, column int32, corners uintptr) {
	var columnCount, index11, index12, index21, index22 int32
	var height11, height12, height21, height22, heightScale, minHeight, x1, x2, z1, z2 float32
	var heights, v2, v3 uintptr
	var scale, v5, v6, v7 Vec3
	var v1 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = columnCount, height11, height12, height21, height22, heightScale, heights, index11, index12, index21, index22, minHeight, scale, x1, x2, z1, z2, v1, v2, v3, v5, v6, v7
	if v1 = !!(0 <= row && row < (*HeightFieldData)(unsafe.Pointer(hf1)).RowCount-int32(1) && 0 <= column && column < (*HeightFieldData)(unsafe.Pointer(hf1)).ColumnCount-int32(1)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12864, __ccgo_ts+12362, int32FromInt32(606))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	columnCount = (*HeightFieldData)(unsafe.Pointer(hf1)).ColumnCount
	index11 = row*columnCount + column
	index12 = index11 + int32(1)
	index21 = (row+int32(1))*columnCount + column
	index22 = index21 + int32(1)
	minHeight = (*HeightFieldData)(unsafe.Pointer(hf1)).MinHeight
	heightScale = (*HeightFieldData)(unsafe.Pointer(hf1)).HeightScale
	v2 = hf1
	if (*HeightFieldData)(unsafe.Pointer(v2)).HeightsOffset == int32FromInt32(0) {
		v3 = uintptrFromInt32(0)
		goto _4
	}
	v3 = uintptr(int32(v2) + (*HeightFieldData)(unsafe.Pointer(v2)).HeightsOffset)
	goto _4
_4:
	heights = v3
	height11 = minHeight + float32(heightScale*float32(*(*uint16_t)(unsafe.Add(nil, heights+uintptr(index11)*2))))
	height12 = minHeight + float32(heightScale*float32(*(*uint16_t)(unsafe.Add(nil, heights+uintptr(index12)*2))))
	height21 = minHeight + float32(heightScale*float32(*(*uint16_t)(unsafe.Add(nil, heights+uintptr(index21)*2))))
	height22 = minHeight + float32(heightScale*float32(*(*uint16_t)(unsafe.Add(nil, heights+uintptr(index22)*2))))
	x1 = float32(column)
	x2 = float32(column + int32FromInt32(1))
	z1 = float32(row)
	z2 = float32(row + int32FromInt32(1))
	scale = (*HeightFieldData)(unsafe.Pointer(hf1)).Scale
	v5 = scale
	v6 = Vec3{
		X: x1,
		Y: height11,
		Z: z1,
	}
	v7 = Vec3{
		X: float32(v5.X * v6.X),
		Y: float32(v5.Y * v6.Y),
		Z: float32(v5.Z * v6.Z),
	}
	goto _8
_8:
	*(*Vec3)(unsafe.Add(nil, corners)) = v7
	v5 = scale
	v6 = Vec3{
		X: x2,
		Y: height12,
		Z: z1,
	}
	v7 = Vec3{
		X: float32(v5.X * v6.X),
		Y: float32(v5.Y * v6.Y),
		Z: float32(v5.Z * v6.Z),
	}
	goto _12
_12:
	*(*Vec3)(unsafe.Add(nil, corners+1*12)) = v7
	v5 = scale
	v6 = Vec3{
		X: x1,
		Y: height21,
		Z: z2,
	}
	v7 = Vec3{
		X: float32(v5.X * v6.X),
		Y: float32(v5.Y * v6.Y),
		Z: float32(v5.Z * v6.Z),
	}
	goto _16
_16:
	*(*Vec3)(unsafe.Add(nil, corners+2*12)) = v7
	v5 = scale
	v6 = Vec3{
		X: x2,
		Y: height22,
		Z: z2,
	}
	v7 = Vec3{
		X: float32(v5.X * v6.X),
		Y: float32(v5.Y * v6.Y),
		Z: float32(v5.Z * v6.Z),
	}
	goto _20
_20:
	*(*Vec3)(unsafe.Add(nil, corners+3*12)) = v7
}

func b3GetHeightFieldTriangle(tls *_Stack, heightField uintptr, triangleIndex int32) (r b3Triangle) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var cellIndex, column, columnCount, index11, index12, index21, index22, quadIndex, row int32
	var v1 bool
	var v4, v5 uintptr
	var _ /* B3_SWAP_TEMP at bp+108 */ [4]uint8
	var _ /* B3_SWAP_TEMP at bp+96 */ [12]uint8
	var _ /* corners at bp+48 */ [4]Vec3
	var _ /* triangle at bp+0 */ b3Triangle
	_, _, _, _, _, _, _, _, _, _, _, _ = cellIndex, column, columnCount, index11, index12, index21, index22, quadIndex, row, v1, v4, v5
	if v1 = !!(int32FromInt32(0) <= triangleIndex); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12946, __ccgo_ts+12362, int32FromInt32(637))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	if v1 = !!(triangleIndex < int32FromInt32(2)*((*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount-int32FromInt32(1))*((*HeightFieldData)(unsafe.Pointer(heightField)).RowCount-int32FromInt32(1))); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12965, __ccgo_ts+12362, int32FromInt32(638))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	columnCount = (*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount
	quadIndex = triangleIndex >> int32(1)
	row = quadIndex / (columnCount - int32(1))
	column = quadIndex - row*(columnCount-int32(1))
	index11 = row*columnCount + column
	index12 = index11 + int32(1)
	index21 = (row+int32(1))*columnCount + column
	index22 = index21 + int32(1)
	cellIndex = row*(columnCount-int32(1)) + column
	if v1 = !!(quadIndex == cellIndex); !v1 {
		b3InternalAssert(tls, __ccgo_ts+13050, __ccgo_ts+12362, int32FromInt32(653))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	v4 = heightField
	if (*HeightFieldData)(unsafe.Pointer(v4)).MaterialOffset == int32FromInt32(0) {
		v5 = uintptrFromInt32(0)
		goto _6
	}
	v5 = uintptr(int32(v4) + (*HeightFieldData)(unsafe.Pointer(v4)).MaterialOffset)
	goto _6
_6:
	;
	if v1 = !!(int32FromUint8(*(*uint8_t)(unsafe.Add(nil, v5+uintptr(cellIndex)))) != int32FromInt32(_B3_HEIGHT_FIELD_HOLE1)); !v1 {
		b3InternalAssert(tls, __ccgo_ts+13073, __ccgo_ts+12362, int32FromInt32(654))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	_ = uint32FromInt64(4)
	b3GetHeightFieldCellCorners(tls, heightField, row, column, bp+48)
	if triangleIndex&int32(1) == 0 {
		*(*Vec3)(unsafe.Add(nil, bp)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+48)))[0]
		*(*Vec3)(unsafe.Add(nil, bp+1*12)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+48)))[int32(2)]
		*(*Vec3)(unsafe.Add(nil, bp+2*12)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+48)))[int32(1)]
		(*(*b3Triangle)(unsafe.Add(nil, bp))).I1 = index11
		(*(*b3Triangle)(unsafe.Add(nil, bp))).I2 = index21
		(*(*b3Triangle)(unsafe.Add(nil, bp))).I3 = index12
	} else {
		*(*Vec3)(unsafe.Add(nil, bp)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+48)))[int32(3)]
		*(*Vec3)(unsafe.Add(nil, bp+1*12)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+48)))[int32(1)]
		*(*Vec3)(unsafe.Add(nil, bp+2*12)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+48)))[int32(2)]
		(*(*b3Triangle)(unsafe.Add(nil, bp))).I1 = index22
		(*(*b3Triangle)(unsafe.Add(nil, bp))).I2 = index12
		(*(*b3Triangle)(unsafe.Add(nil, bp))).I3 = index21
	}
	if (*HeightFieldData)(unsafe.Pointer(heightField)).Clockwise != 0 {
		memcpy(tls, bp+96, bp+1*12, uint32(12))
		memcpy(tls, bp+1*12, bp+2*12, uint32(12))
		memcpy(tls, bp+2*12, bp+96, uint32(12))
		memcpy(tls, bp+108, bp+40, uint32(4))
		memcpy(tls, bp+40, bp+44, uint32(4))
		memcpy(tls, bp+44, bp+108, uint32(4))
	}
	return *(*b3Triangle)(unsafe.Add(nil, bp))
}

func b3GetHeightFieldMaterial(tls *_Stack, heightField uintptr, triangleIndex int32) (r int32) {
	var cellIndex int32
	var v1 bool
	var v3, v4 uintptr
	_, _, _, _ = cellIndex, v1, v3, v4
	if v1 = !!(int32FromInt32(0) <= triangleIndex); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12946, __ccgo_ts+12362, int32FromInt32(690))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	if v1 = !!(triangleIndex < int32FromInt32(2)*((*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount-int32FromInt32(1))*((*HeightFieldData)(unsafe.Pointer(heightField)).RowCount-int32FromInt32(1))); !v1 {
		b3InternalAssert(tls, __ccgo_ts+12965, __ccgo_ts+12362, int32FromInt32(691))
	}
	_ = v1 || bool(int32FromInt32(0) != 0)
	cellIndex = triangleIndex >> int32(1)
	v3 = heightField
	if (*HeightFieldData)(unsafe.Pointer(v3)).MaterialOffset == int32FromInt32(0) {
		v4 = uintptrFromInt32(0)
		goto _5
	}
	v4 = uintptr(int32(v3) + (*HeightFieldData)(unsafe.Pointer(v3)).MaterialOffset)
	goto _5
_5:
	return int32FromUint8(*(*uint8_t)(unsafe.Add(nil, v4+uintptr(cellIndex))))
}

func b3GetHeightFieldNeighborNormal(tls *_Stack, heightField1 uintptr, triangleIndex int32, edgeIndex int32, normal uintptr) (r uint8) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var c, e1, e2, u, v13, v14, v15, v17, v18, v19, v21, v22, v23, v25, v26 Vec3
	var cellColumnCount, cellCount, cellIndex, cellRowCount, column, neighborCell, row, v2 int32
	var lengthSquared, s float32
	var materialIndices, v1, v9 uintptr
	var odd uint8
	var v4, v5 bool
	var _ /* neighbor at bp+0 */ b3Triangle
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, cellColumnCount, cellCount, cellIndex, cellRowCount, column, e1, e2, lengthSquared, materialIndices, neighborCell, odd, row, s, u, v1, v13, v14, v15, v17, v18, v19, v2, v21, v22, v23, v25, v26, v4, v5, v9
	if v4 = 0 <= triangleIndex; v4 {
		v1 = heightField1
		cellCount = ((*HeightFieldData)(unsafe.Pointer(v1)).RowCount - int32(1)) * ((*HeightFieldData)(unsafe.Pointer(v1)).ColumnCount - int32(1))
		v2 = int32(2) * cellCount
		goto _3
	_3:
	}
	if v5 = !!(v4 && triangleIndex < v2); !v5 {
		b3InternalAssert(tls, __ccgo_ts+13155, __ccgo_ts+12362, int32FromInt32(699))
	}
	_ = v5 || bool(int32FromInt32(0) != 0)
	if v4 = !!(0 <= edgeIndex && edgeIndex < int32(3)); !v4 {
		b3InternalAssert(tls, __ccgo_ts+13238, __ccgo_ts+12362, int32FromInt32(700))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	if (*HeightFieldData)(unsafe.Pointer(heightField1)).Clockwise != 0 {
		// Reflected
		edgeIndex = int32(2) - edgeIndex
	}
	cellColumnCount = (*HeightFieldData)(unsafe.Pointer(heightField1)).ColumnCount - int32(1)
	cellRowCount = (*HeightFieldData)(unsafe.Pointer(heightField1)).RowCount - int32(1)
	cellIndex = triangleIndex >> int32(1)
	row = cellIndex / cellColumnCount
	column = cellIndex - row*cellColumnCount
	odd = boolUint8(triangleIndex&int32(1) == int32(1))
	// Get the row and column for the neighbor cell.
	if edgeIndex == 0 {
		if odd != 0 {
			v2 = int32(1)
		} else {
			v2 = -int32(1)
		}
		column = column + v2
	} else {
		if edgeIndex == int32(2) {
			if odd != 0 {
				v2 = int32(1)
			} else {
				v2 = -int32(1)
			}
			row = row + v2
		}
	}
	if row < 0 || row >= cellRowCount || column < 0 || column >= cellColumnCount {
		return boolUint8(false1 != 0)
	}
	neighborCell = row*cellColumnCount + column
	v1 = heightField1
	if (*HeightFieldData)(unsafe.Pointer(v1)).MaterialOffset == int32FromInt32(0) {
		v9 = uintptrFromInt32(0)
		goto _11
	}
	v9 = uintptr(int32(v1) + (*HeightFieldData)(unsafe.Pointer(v1)).MaterialOffset)
	goto _11
_11:
	materialIndices = v9
	if int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(neighborCell)))) == int32(_B3_HEIGHT_FIELD_HOLE1) {
		return boolUint8(false1 != 0)
	}
	if odd != 0 {
		v2 = 0
	} else {
		v2 = int32(1)
	}
	*(*b3Triangle)(unsafe.Add(nil, bp)) = b3GetHeightFieldTriangle(tls, heightField1, int32(2)*neighborCell+v2)
	v13 = *(*Vec3)(unsafe.Add(nil, bp+1*12))
	v14 = *(*Vec3)(unsafe.Add(nil, bp))
	v15 = Vec3{
		X: v13.X - v14.X,
		Y: v13.Y - v14.Y,
		Z: v13.Z - v14.Z,
	}
	goto _16
_16:
	e1 = v15
	v17 = *(*Vec3)(unsafe.Add(nil, bp+2*12))
	v18 = *(*Vec3)(unsafe.Add(nil, bp))
	v19 = Vec3{
		X: v17.X - v18.X,
		Y: v17.Y - v18.Y,
		Z: v17.Z - v18.Z,
	}
	goto _20
_20:
	e2 = v19
	v21 = e1
	v22 = e2
	c.X = float32(v21.Y*v22.Z) - float32(v21.Z*v22.Y)
	c.Y = float32(v21.Z*v22.X) - float32(v21.X*v22.Z)
	c.Z = float32(v21.X*v22.Y) - float32(v21.Y*v22.X)
	v23 = c
	goto _24
_24:
	v25 = v23
	lengthSquared = float32(v25.X*v25.X) + float32(v25.Y*v25.Y) + float32(v25.Z*v25.Z)
	if lengthSquared > float32(float32FromFloat32(1000)*float32FromFloat32(1.1754943508222875e-38)) {
		s = float32FromFloat32(1) / sqrtf(tls, lengthSquared)
		u = Vec3{
			X: float32(s * v25.X),
			Y: float32(s * v25.Y),
			Z: float32(s * v25.Z),
		}
		v26 = u
		goto _27
	}
	v26 = Vec3{}
	goto _27
_27:
	*(*Vec3)(unsafe.Add(nil, normal)) = v26
	return boolUint8(true1 != 0)
}

func b3IsHeightFieldVertexConvex(tls *_Stack, heightField1 uintptr, triangleIndex int32, vertexIndex int32) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var cellCount, cellIndex, column, columnCount, index, row, v2 int32
	var vertexBits, v1 uintptr
	var v4, v5 bool
	var _ /* offsets at bp+0 */ [2][3]int32
	_, _, _, _, _, _, _, _, _, _, _ = cellCount, cellIndex, column, columnCount, index, row, vertexBits, v1, v2, v4, v5
	if v4 = 0 <= triangleIndex; v4 {
		v1 = heightField1
		cellCount = ((*HeightFieldData)(unsafe.Pointer(v1)).RowCount - int32(1)) * ((*HeightFieldData)(unsafe.Pointer(v1)).ColumnCount - int32(1))
		v2 = int32(2) * cellCount
		goto _3
	_3:
	}
	if v5 = !!(v4 && triangleIndex < v2); !v5 {
		b3InternalAssert(tls, __ccgo_ts+13155, __ccgo_ts+12362, int32FromInt32(747))
	}
	_ = v5 || bool(int32FromInt32(0) != 0)
	if v4 = !!(0 <= vertexIndex && vertexIndex < int32(3)); !v4 {
		b3InternalAssert(tls, __ccgo_ts+13270, __ccgo_ts+12362, int32FromInt32(748))
	}
	_ = v4 || bool(int32FromInt32(0) != 0)
	if (*HeightFieldData)(unsafe.Pointer(heightField1)).VertexFlagOffset == 0 {
		return boolUint8(false1 != 0)
	}
	if (*HeightFieldData)(unsafe.Pointer(heightField1)).Clockwise != 0 {
		vertexIndex = (int32(3) - vertexIndex) % int32(3)
	}
	columnCount = (*HeightFieldData)(unsafe.Pointer(heightField1)).ColumnCount
	cellIndex = triangleIndex >> int32(1)
	row = cellIndex / (columnCount - int32(1))
	column = cellIndex - row*(columnCount-int32(1))
	*(*[2][3]int32)(unsafe.Add(nil, bp)) = [2][3]int32{
		0: {
			1: columnCount,
			2: int32(1),
		},
		1: {
			0: columnCount + int32(1),
			1: int32(1),
			2: columnCount,
		},
	}
	index = row*columnCount + column + *(*int32)(unsafe.Add(nil, bp+uintptr(triangleIndex&int32(1))*12+uintptr(vertexIndex)*4))
	vertexBits = uintptr(int32(heightField1) + (*HeightFieldData)(unsafe.Pointer(heightField1)).VertexFlagOffset)
	return boolUint8(int32FromUint8(*(*uint8_t)(unsafe.Add(nil, vertexBits+uintptr(index>>int32(3)))))&(int32(1)<<(index&int32(7))) != 0)
}

func b3GetHeightFieldVertexTriangles(tls *_Stack, heightField uintptr, vertex int32, triangles uintptr) (r int32) {
	var cellColumn, cellColumnCount, cellIndex, cellRow, cellRowCount, column, columnCount, count, i, parity, row int32
	var columnOffsets, firstParity, lastParity, rowOffsets [4]int32
	var materialIndices, v1, v2 uintptr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cellColumn, cellColumnCount, cellIndex, cellRow, cellRowCount, column, columnCount, columnOffsets, count, firstParity, i, lastParity, materialIndices, parity, row, rowOffsets, v1, v2
	columnCount = (*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount
	cellColumnCount = columnCount - int32(1)
	cellRowCount = (*HeightFieldData)(unsafe.Pointer(heightField)).RowCount - int32(1)
	row = vertex / columnCount
	column = vertex - row*columnCount
	rowOffsets = [4]int32{
		2: -int32(1),
		3: -int32(1),
	}
	columnOffsets = [4]int32{
		1: -int32(1),
		3: -int32(1),
	}
	firstParity = [4]int32{
		3: int32(1),
	}
	lastParity = [4]int32{
		1: int32(1),
		2: int32(1),
		3: int32(1),
	}
	v1 = heightField
	if (*HeightFieldData)(unsafe.Pointer(v1)).MaterialOffset == int32FromInt32(0) {
		v2 = uintptrFromInt32(0)
		goto _3
	}
	v2 = uintptr(int32(v1) + (*HeightFieldData)(unsafe.Pointer(v1)).MaterialOffset)
	goto _3
_3:
	materialIndices = v2
	count = 0
	i = 0
	for {
		if !(i < int32(4)) {
			break
		}
		cellRow = row + rowOffsets[i]
		cellColumn = column + columnOffsets[i]
		if cellRow < 0 || cellRow >= cellRowCount || cellColumn < 0 || cellColumn >= cellColumnCount {
			goto _4
		}
		cellIndex = cellRow*cellColumnCount + cellColumn
		if int32FromUint8(*(*uint8_t)(unsafe.Add(nil, materialIndices+uintptr(cellIndex)))) == int32(_B3_HEIGHT_FIELD_HOLE1) {
			goto _4
		}
		parity = firstParity[i]
		for {
			if !(parity <= lastParity[i]) {
				break
			}
			*(*int32)(unsafe.Add(nil, triangles+uintptr(count)*4)) = int32(2)*cellIndex + parity
			count = count + int32(1)
			goto _5
		_5:
			;
			parity = parity + 1
		}
		goto _4
	_4:
		;
		i = i + 1
	}
	return count
}

func b3RayCastHeightField(tls *_Stack, heightField uintptr, input uintptr) (r CastOutput) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ /* shapeCastInput at bp+0 */ cShapeCastInput
	*(*cShapeCastInput)(unsafe.Add(nil, bp)) = cShapeCastInput{}
	(*(*cShapeCastInput)(unsafe.Add(nil, bp))).Proxy = cShapeProxy{
		Points: input,
		Count:  int32(1),
	}
	(*(*cShapeCastInput)(unsafe.Add(nil, bp))).Translation = (*RayCastInput)(unsafe.Pointer(input)).Translation
	(*(*cShapeCastInput)(unsafe.Add(nil, bp))).MaxFraction = (*RayCastInput)(unsafe.Pointer(input)).MaxFraction
	return b3ShapeCastHeightField(tls, heightField, bp)
}

func b3OverlapHeightField(tls *_Stack, shape uintptr, shapeTransform Transform, proxy uintptr) (r uint8) {
	bp := tls.Alloc(1824)
	defer tls.Free(1824)
	var boundsCenter, boundsExtent, boundsMax, boundsMin, v11, v12, v21, v22, v111, v121, v13, v15, v16, v17, v2, v5, v7, v8, v9 b3V32
	var cellIndex, column, maxCol, maxRow, minCol, minRow, row int32
	var material uint8_t
	var output, output1 DistanceOutput
	var scale Vec3
	var tolerance, tolerance1 float32
	var v1, v221, v23, v4 uintptr
	var v211 bool
	var _ /* aabb at bp+1548 */ AABB
	var _ /* buffer at bp+0 */ [128]Vec3
	var _ /* cache at bp+1628 */ SimplexCache
	var _ /* corners at bp+1644 */ [4]Vec3
	var _ /* input at bp+1572 */ cDistanceInput
	var _ /* localProxy at bp+1536 */ cShapeProxy
	var _ /* point11 at bp+1692 */ Vec3
	var _ /* point12 at bp+1704 */ Vec3
	var _ /* point21 at bp+1716 */ Vec3
	var _ /* point22 at bp+1728 */ Vec3
	var _ /* triangleVertices at bp+1740 */ [3]Vec3
	var _ /* triangleVertices at bp+1776 */ [3]Vec3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = boundsCenter, boundsExtent, boundsMax, boundsMin, cellIndex, column, material, maxCol, maxRow, minCol, minRow, output, output1, row, scale, tolerance, tolerance1, v11, v12, v21, v22, v1, v111, v121, v13, v15, v16, v17, v2, v211, v221, v23, v4, v5, v7, v8, v9
	*(*cShapeProxy)(unsafe.Add(nil, bp+1536)) = b3MakeLocalProxy(tls, proxy, shapeTransform, bp)
	*(*AABB)(unsafe.Add(nil, bp+1548)) = b3ComputeProxyAABB(tls, bp+1536)
	scale = (*HeightFieldData)(unsafe.Pointer(shape)).Scale
	minRow = int32(floorf(tls, (*(*AABB)(unsafe.Add(nil, bp+1548))).LowerBound.Z/scale.Z))
	maxRow = int32(floorf(tls, (*(*AABB)(unsafe.Add(nil, bp+1548))).UpperBound.Z/scale.Z))
	minCol = int32(floorf(tls, (*(*AABB)(unsafe.Add(nil, bp+1548))).LowerBound.X/scale.X))
	maxCol = int32(floorf(tls, (*(*AABB)(unsafe.Add(nil, bp+1548))).UpperBound.X/scale.X))
	v1 = bp + 1548
	v2 = b3V32{
		X: *(*float32)(unsafe.Add(nil, v1)),
		Y: *(*float32)(unsafe.Add(nil, v1+1*4)),
		Z: *(*float32)(unsafe.Add(nil, v1+2*4)),
	}
	goto _3
_3:
	boundsMin = v2
	v4 = bp + 1548 + 12
	v5 = b3V32{
		X: *(*float32)(unsafe.Add(nil, v4)),
		Y: *(*float32)(unsafe.Add(nil, v4+1*4)),
		Z: *(*float32)(unsafe.Add(nil, v4+2*4)),
	}
	goto _6
_6:
	boundsMax = v5
	v7 = boundsMin
	v8 = boundsMax
	v9 = b3V32{
		X: v7.X + v8.X,
		Y: v7.Y + v8.Y,
		Z: v7.Z + v8.Z,
	}
	goto _10
_10:
	v111 = b3_halfV
	v121 = v9
	v13 = b3V32{
		X: float32(v111.X * v121.X),
		Y: float32(v111.Y * v121.Y),
		Z: float32(v111.Z * v121.Z),
	}
	goto _14
_14:
	boundsCenter = v13
	v15 = boundsMax
	v16 = boundsCenter
	v17 = b3V32{
		X: v15.X - v16.X,
		Y: v15.Y - v16.Y,
		Z: v15.Z - v16.Z,
	}
	goto _18
_18:
	boundsExtent = v17
	(*(*cDistanceInput)(unsafe.Add(nil, bp+1572))).ProxyB = *(*cShapeProxy)(unsafe.Add(nil, bp+1536))
	(*(*cDistanceInput)(unsafe.Add(nil, bp+1572))).Transform = b3Transform_identity
	(*(*cDistanceInput)(unsafe.Add(nil, bp+1572))).UseRadii = boolUint8(true1 != 0)
	*(*SimplexCache)(unsafe.Add(nil, bp+1628)) = SimplexCache{}
	// Outer loop on rows and inner loop on columns so that triangle indices increase monotonically.
	row = minRow
	for {
		if !(row <= maxRow) {
			break
		}
		if row < 0 || (*HeightFieldData)(unsafe.Pointer(shape)).RowCount-int32(1) <= row {
			goto _19
		}
		column = minCol
		for {
			if !(column <= maxCol) {
				break
			}
			if column < 0 || (*HeightFieldData)(unsafe.Pointer(shape)).ColumnCount-int32(1) <= column {
				goto _20
			}
			cellIndex = row*((*HeightFieldData)(unsafe.Pointer(shape)).ColumnCount-int32(1)) + column
			if v211 = !!(cellIndex < ((*HeightFieldData)(unsafe.Pointer(shape)).RowCount-int32FromInt32(1))*((*HeightFieldData)(unsafe.Pointer(shape)).ColumnCount-int32FromInt32(1))); !v211 {
				b3InternalAssert(tls, __ccgo_ts+13406, __ccgo_ts+12362, int32FromInt32(1301))
			}
			_ = v211 || bool(int32FromInt32(0) != 0)
			v1 = shape
			if (*HeightFieldData)(unsafe.Pointer(v1)).MaterialOffset == int32FromInt32(0) {
				v4 = uintptrFromInt32(0)
				goto _24
			}
			v4 = uintptr(int32(v1) + (*HeightFieldData)(unsafe.Pointer(v1)).MaterialOffset)
			goto _24
		_24:
			material = *(*uint8_t)(unsafe.Add(nil, v4+uintptr(cellIndex)))
			if int32FromUint8(material) == int32(_B3_HEIGHT_FIELD_HOLE1) {
				goto _20
			}
			b3GetHeightFieldCellCorners(tls, shape, row, column, bp+1644)
			*(*Vec3)(unsafe.Add(nil, bp+1692)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+1644)))[0]
			*(*Vec3)(unsafe.Add(nil, bp+1704)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+1644)))[int32(1)]
			*(*Vec3)(unsafe.Add(nil, bp+1716)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+1644)))[int32(2)]
			*(*Vec3)(unsafe.Add(nil, bp+1728)) = (*(*[4]Vec3)(unsafe.Add(nil, bp+1644)))[int32(3)]
			v1 = bp + 1692
			v2 = b3V32{
				X: *(*float32)(unsafe.Add(nil, v1)),
				Y: *(*float32)(unsafe.Add(nil, v1+1*4)),
				Z: *(*float32)(unsafe.Add(nil, v1+2*4)),
			}
			goto _27
		_27:
			v11 = v2
			v4 = bp + 1704
			v5 = b3V32{
				X: *(*float32)(unsafe.Add(nil, v4)),
				Y: *(*float32)(unsafe.Add(nil, v4+1*4)),
				Z: *(*float32)(unsafe.Add(nil, v4+2*4)),
			}
			goto _30
		_30:
			v12 = v5
			v221 = bp + 1716
			v7 = b3V32{
				X: *(*float32)(unsafe.Add(nil, v221)),
				Y: *(*float32)(unsafe.Add(nil, v221+1*4)),
				Z: *(*float32)(unsafe.Add(nil, v221+2*4)),
			}
			goto _33
		_33:
			v21 = v7
			v23 = bp + 1728
			v8 = b3V32{
				X: *(*float32)(unsafe.Add(nil, v23)),
				Y: *(*float32)(unsafe.Add(nil, v23+1*4)),
				Z: *(*float32)(unsafe.Add(nil, v23+2*4)),
			}
			goto _36
		_36:
			v22 = v8
			if b3TestBoundsTriangleOverlap(tls, boundsCenter, boundsExtent, v11, v21, v12) != 0 {
				*(*[3]Vec3)(unsafe.Add(nil, bp+1740)) = [3]Vec3{
					0: *(*Vec3)(unsafe.Add(nil, bp+1692)),
					1: *(*Vec3)(unsafe.Add(nil, bp+1716)),
					2: *(*Vec3)(unsafe.Add(nil, bp+1704)),
				}
				(*(*cDistanceInput)(unsafe.Add(nil, bp+1572))).ProxyA = cShapeProxy{
					Points: bp + 1740,
					Count:  int32(3),
				}
				// reset the cache
				(*(*SimplexCache)(unsafe.Add(nil, bp+1628))).Count = uint16(0)
				// get distance between triangle and query shape
				output = b3ShapeDistance(tls, bp+1572, bp+1628, uintptrFromInt32(0), 0)
				tolerance = float32(float32FromFloat32(0.1) * float32(float32FromFloat32(0.005)*b3GetLengthUnitsPerMeter(tls)))
				if output.Distance < tolerance {
					// overlap detected
					return boolUint8(true1 != 0)
				}
			}
			if b3TestBoundsTriangleOverlap(tls, boundsCenter, boundsExtent, v21, v22, v12) != 0 {
				*(*[3]Vec3)(unsafe.Add(nil, bp+1776)) = [3]Vec3{
					0: *(*Vec3)(unsafe.Add(nil, bp+1728)),
					1: *(*Vec3)(unsafe.Add(nil, bp+1704)),
					2: *(*Vec3)(unsafe.Add(nil, bp+1716)),
				}
				(*(*cDistanceInput)(unsafe.Add(nil, bp+1572))).ProxyA = cShapeProxy{
					Points: bp + 1776,
					Count:  int32(3),
				}
				// reset the cache
				(*(*SimplexCache)(unsafe.Add(nil, bp+1628))).Count = uint16(0)
				// get distance between triangle and query shape
				output1 = b3ShapeDistance(tls, bp+1572, bp+1628, uintptrFromInt32(0), 0)
				tolerance1 = float32(float32FromFloat32(0.1) * float32(float32FromFloat32(0.005)*b3GetLengthUnitsPerMeter(tls)))
				if output1.Distance < tolerance1 {
					// overlap detected
					return boolUint8(true1 != 0)
				}
			}
			goto _20
		_20:
			;
			column = column + 1
		}
		goto _19
	_19:
		;
		row = row + 1
	}
	return boolUint8(false1 != 0)
}

func b3QueryHeightField(tls *_Stack, heightField uintptr, bounds AABB, __ccgo_fp_fcn uintptr, context uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var cellBound, v121, v122 AABB
	var cellIndex, column, maxCol, maxRow, minCol, minRow, quadIndex, row, triangleIndex int32
	var material uint8_t
	var point11, point12, point21, point22, scale, v26, v27, v28, v45, v46, v47, v7, v8, v9 Vec3
	var v11, v12, v13, v15, v16, v17, v18, v20, v21, v22, v23, v25, v30, v31, v32, v34, v35, v36, v37, v39, v40, v41, v42, v44, v49, v50, v51, v53, v54, v55, v56, v58, v59, v60, v61, v63 float32
	var v123 uint8
	var v3 bool
	var v4, v5 uintptr
	var _ /* corners at bp+0 */ [4]Vec3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cellBound, cellIndex, column, material, maxCol, maxRow, minCol, minRow, point11, point12, point21, point22, quadIndex, row, scale, triangleIndex, v11, v12, v121, v122, v123, v13, v15, v16, v17, v18, v20, v21, v22, v23, v25, v26, v27, v28, v3, v30, v31, v32, v34, v35, v36, v37, v39, v4, v40, v41, v42, v44, v45, v46, v47, v49, v5, v50, v51, v53, v54, v55, v56, v58, v59, v60, v61, v63, v7, v8, v9
	scale = (*HeightFieldData)(unsafe.Pointer(heightField)).Scale
	minRow = int32(floorf(tls, bounds.LowerBound.Z/scale.Z))
	maxRow = int32(floorf(tls, bounds.UpperBound.Z/scale.Z))
	minCol = int32(floorf(tls, bounds.LowerBound.X/scale.X))
	maxCol = int32(floorf(tls, bounds.UpperBound.X/scale.X))
	// Outer loop on rows and inner loop on columns so that triangle indices
	// increase monotonically.
	row = minRow
	for {
		if !(row <= maxRow) {
			break
		}
		if row < 0 || (*HeightFieldData)(unsafe.Pointer(heightField)).RowCount-int32(1) <= row {
			goto _1
		}
		column = minCol
		for {
			if !(column <= maxCol) {
				break
			}
			if column < 0 || (*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount-int32(1) <= column {
				goto _2
			}
			cellIndex = row*((*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount-int32(1)) + column
			if v3 = !!(cellIndex < ((*HeightFieldData)(unsafe.Pointer(heightField)).RowCount-int32FromInt32(1))*((*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount-int32FromInt32(1))); !v3 {
				b3InternalAssert(tls, __ccgo_ts+13471, __ccgo_ts+12362, int32FromInt32(1389))
			}
			_ = v3 || bool(int32FromInt32(0) != 0)
			v4 = heightField
			if (*HeightFieldData)(unsafe.Pointer(v4)).MaterialOffset == int32FromInt32(0) {
				v5 = uintptrFromInt32(0)
				goto _6
			}
			v5 = uintptr(int32(v4) + (*HeightFieldData)(unsafe.Pointer(v4)).MaterialOffset)
			goto _6
		_6:
			material = *(*uint8_t)(unsafe.Add(nil, v5+uintptr(cellIndex)))
			if int32FromUint8(material) == int32(_B3_HEIGHT_FIELD_HOLE1) {
				goto _2
			}
			b3GetHeightFieldCellCorners(tls, heightField, row, column, bp)
			point11 = (*(*[4]Vec3)(unsafe.Add(nil, bp)))[0]
			point12 = (*(*[4]Vec3)(unsafe.Add(nil, bp)))[int32(1)]
			point21 = (*(*[4]Vec3)(unsafe.Add(nil, bp)))[int32(2)]
			point22 = (*(*[4]Vec3)(unsafe.Add(nil, bp)))[int32(3)]
			v7 = point11
			v8 = point12
			v11 = v7.X
			v12 = v8.X
			if v11 < v12 {
				v15 = v11
			} else {
				v15 = v12
			}
			v13 = v15
			goto _14
		_14:
			v16 = v7.Y
			v17 = v8.Y
			if v16 < v17 {
				v20 = v16
			} else {
				v20 = v17
			}
			v18 = v20
			goto _19
		_19:
			v21 = v7.Z
			v22 = v8.Z
			if v21 < v22 {
				v25 = v21
			} else {
				v25 = v22
			}
			v23 = v25
			goto _24
		_24:
			v9 = Vec3{
				X: v13,
				Y: v18,
				Z: v23,
			}
			goto _10
		_10:
			v26 = point21
			v27 = point22
			v30 = v26.X
			v31 = v27.X
			if v30 < v31 {
				v34 = v30
			} else {
				v34 = v31
			}
			v32 = v34
			goto _33
		_33:
			v35 = v26.Y
			v36 = v27.Y
			if v35 < v36 {
				v39 = v35
			} else {
				v39 = v36
			}
			v37 = v39
			goto _38
		_38:
			v40 = v26.Z
			v41 = v27.Z
			if v40 < v41 {
				v44 = v40
			} else {
				v44 = v41
			}
			v42 = v44
			goto _43
		_43:
			v28 = Vec3{
				X: v32,
				Y: v37,
				Z: v42,
			}
			goto _29
		_29:
			v45 = v9
			v46 = v28
			v49 = v45.X
			v50 = v46.X
			if v49 < v50 {
				v53 = v49
			} else {
				v53 = v50
			}
			v51 = v53
			goto _52
		_52:
			v54 = v45.Y
			v55 = v46.Y
			if v54 < v55 {
				v58 = v54
			} else {
				v58 = v55
			}
			v56 = v58
			goto _57
		_57:
			v59 = v45.Z
			v60 = v46.Z
			if v59 < v60 {
				v63 = v59
			} else {
				v63 = v60
			}
			v61 = v63
			goto _62
		_62:
			v47 = Vec3{
				X: v51,
				Y: v56,
				Z: v61,
			}
			goto _48
		_48:
			cellBound.LowerBound = v47
			v7 = point11
			v8 = point12
			v11 = v7.X
			v12 = v8.X
			if v11 > v12 {
				v15 = v11
			} else {
				v15 = v12
			}
			v13 = v15
			goto _71
		_71:
			v16 = v7.Y
			v17 = v8.Y
			if v16 > v17 {
				v20 = v16
			} else {
				v20 = v17
			}
			v18 = v20
			goto _76
		_76:
			v21 = v7.Z
			v22 = v8.Z
			if v21 > v22 {
				v25 = v21
			} else {
				v25 = v22
			}
			v23 = v25
			goto _81
		_81:
			v9 = Vec3{
				X: v13,
				Y: v18,
				Z: v23,
			}
			goto _67
		_67:
			v26 = point21
			v27 = point22
			v30 = v26.X
			v31 = v27.X
			if v30 > v31 {
				v34 = v30
			} else {
				v34 = v31
			}
			v32 = v34
			goto _90
		_90:
			v35 = v26.Y
			v36 = v27.Y
			if v35 > v36 {
				v39 = v35
			} else {
				v39 = v36
			}
			v37 = v39
			goto _95
		_95:
			v40 = v26.Z
			v41 = v27.Z
			if v40 > v41 {
				v44 = v40
			} else {
				v44 = v41
			}
			v42 = v44
			goto _100
		_100:
			v28 = Vec3{
				X: v32,
				Y: v37,
				Z: v42,
			}
			goto _86
		_86:
			v45 = v9
			v46 = v28
			v49 = v45.X
			v50 = v46.X
			if v49 > v50 {
				v53 = v49
			} else {
				v53 = v50
			}
			v51 = v53
			goto _109
		_109:
			v54 = v45.Y
			v55 = v46.Y
			if v54 > v55 {
				v58 = v54
			} else {
				v58 = v55
			}
			v56 = v58
			goto _114
		_114:
			v59 = v45.Z
			v60 = v46.Z
			if v59 > v60 {
				v63 = v59
			} else {
				v63 = v60
			}
			v61 = v63
			goto _119
		_119:
			v47 = Vec3{
				X: v51,
				Y: v56,
				Z: v61,
			}
			goto _105
		_105:
			cellBound.UpperBound = v47
			v121 = bounds
			v122 = cellBound
			if v121.UpperBound.X < v122.LowerBound.X || v121.LowerBound.X > v122.UpperBound.X {
				v123 = boolUint8(false1 != 0)
				goto _124
			}
			if v121.UpperBound.Y < v122.LowerBound.Y || v121.LowerBound.Y > v122.UpperBound.Y {
				v123 = boolUint8(false1 != 0)
				goto _124
			}
			if v121.UpperBound.Z < v122.LowerBound.Z || v121.LowerBound.Z > v122.UpperBound.Z {
				v123 = boolUint8(false1 != 0)
				goto _124
			}
			v123 = boolUint8(true1 != 0)
			goto _124
		_124:
			if v123 != 0 {
				quadIndex = row*((*HeightFieldData)(unsafe.Pointer(heightField)).ColumnCount-int32(1)) + column
				triangleIndex = int32(2) * quadIndex
				if (*HeightFieldData)(unsafe.Pointer(heightField)).Clockwise != 0 {
					(*(*func(*_Stack, Vec3, Vec3, Vec3, int32, uintptr) uint8)(funcPtr(__ccgo_fp_fcn)))(tls, point11, point12, point21, triangleIndex, context)
					(*(*func(*_Stack, Vec3, Vec3, Vec3, int32, uintptr) uint8)(funcPtr(__ccgo_fp_fcn)))(tls, point22, point21, point12, triangleIndex+int32(1), context)
				} else {
					(*(*func(*_Stack, Vec3, Vec3, Vec3, int32, uintptr) uint8)(funcPtr(__ccgo_fp_fcn)))(tls, point11, point21, point12, triangleIndex, context)
					(*(*func(*_Stack, Vec3, Vec3, Vec3, int32, uintptr) uint8)(funcPtr(__ccgo_fp_fcn)))(tls, point22, point12, point21, triangleIndex+int32(1), context)
				}
			}
			goto _2
		_2:
			;
			column = column + 1
		}
		goto _1
	_1:
		;
		row = row + 1
	}
}

func b3DestroyHeightField(tls *_Stack, heightField uintptr) {
	b3Free(tls, heightField, uint32FromInt32((*HeightFieldData)(unsafe.Pointer(heightField)).ByteCount))
}

func b3LoadHeightField(tls *_Stack, fileName uintptr) (r uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var file, heightField uintptr
	var heightCount, i, i1, materialCount int32
	var _ /* clockwise at bp+40 */ int32
	var _ /* data at bp+0 */ HeightFieldDef
	var _ /* materialIndex at bp+44 */ int32
	_, _, _, _, _, _ = file, heightCount, heightField, i, i1, materialCount
	file = uintptrFromInt32(0)
	file = fopen(tls, fileName, __ccgo_ts+13594)
	if file == uintptrFromInt32(0) {
		return uintptrFromInt32(0)
	}
	*(*HeightFieldDef)(unsafe.Add(nil, bp)) = HeightFieldDef{}
	// Read dimensions
	if fscanf(tls, file, __ccgo_ts+13596, vaList(bp+56, bp+20, bp+24)) != int32(2) {
		fclose(tls, file)
		return uintptrFromInt32(0)
	}
	// Read scale
	if fscanf(tls, file, __ccgo_ts+13602, vaList(bp+56, bp+8, bp+8+4, bp+8+8)) != int32(3) {
		fclose(tls, file)
		return uintptrFromInt32(0)
	}
	// Read global height bounds
	if fscanf(tls, file, __ccgo_ts+13611, vaList(bp+56, bp+28, bp+32)) != int32(2) {
		fclose(tls, file)
		return uintptrFromInt32(0)
	}
	if fscanf(tls, file, __ccgo_ts+13617, vaList(bp+56, bp+40)) != int32(1) {
		fclose(tls, file)
		return uintptrFromInt32(0)
	}
	(*(*HeightFieldDef)(unsafe.Add(nil, bp))).ClockwiseWinding = boolUint8(*(*int32)(unsafe.Add(nil, bp+40)) != 0)
	// Allocate and read height data
	heightCount = (*(*HeightFieldDef)(unsafe.Add(nil, bp))).CountX * (*(*HeightFieldDef)(unsafe.Add(nil, bp))).CountZ
	(*(*HeightFieldDef)(unsafe.Add(nil, bp))).heights = b3Alloc(tls, uint32(uint32FromInt32(heightCount)*uint32(4)))
	i = 0
	for {
		if !(i < heightCount) {
			break
		}
		if fscanf(tls, file, __ccgo_ts+13620, vaList(bp+56, (*(*HeightFieldDef)(unsafe.Add(nil, bp))).heights+uintptr(i)*4)) != int32(1) {
			b3Free(tls, (*(*HeightFieldDef)(unsafe.Add(nil, bp))).heights, uint32(uint32FromInt32(heightCount)*uint32(4)))
			fclose(tls, file)
			return uintptrFromInt32(0)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	// Allocate and read material indices
	materialCount = ((*(*HeightFieldDef)(unsafe.Add(nil, bp))).CountX - int32(1)) * ((*(*HeightFieldDef)(unsafe.Add(nil, bp))).CountZ - int32(1))
	(*(*HeightFieldDef)(unsafe.Add(nil, bp))).materialIndices = b3Alloc(tls, uint32(uint32FromInt32(materialCount)*uint32(1)))
	i1 = 0
	for {
		if !(i1 < materialCount) {
			break
		}
		if fscanf(tls, file, __ccgo_ts+13617, vaList(bp+56, bp+44)) != int32(1) {
			b3Free(tls, (*(*HeightFieldDef)(unsafe.Add(nil, bp))).heights, uint32(uint32FromInt32(heightCount)*uint32(4)))
			b3Free(tls, (*(*HeightFieldDef)(unsafe.Add(nil, bp))).materialIndices, uint32(uint32FromInt32(materialCount)*uint32(1)))
			fclose(tls, file)
			return uintptrFromInt32(0)
		}
		*(*uint8_t)(unsafe.Add(nil, (*(*HeightFieldDef)(unsafe.Add(nil, bp))).materialIndices+uintptr(i1))) = uint8FromInt32(*(*int32)(unsafe.Add(nil, bp+44)))
		goto _2
	_2:
		;
		i1 = i1 + 1
	}
	fclose(tls, file)
	// Create height field from loaded data
	heightField = b3CreateHeightField(tls, bp)
	// Clean up temporary allocations
	b3Free(tls, (*(*HeightFieldDef)(unsafe.Add(nil, bp))).heights, uint32(uint32FromInt32(heightCount)*uint32(4)))
	b3Free(tls, (*(*HeightFieldDef)(unsafe.Add(nil, bp))).materialIndices, uint32(uint32FromInt32(materialCount)*uint32(1)))
	return heightField
}

func b3RecInternHeightField(tls *_Stack, rec uintptr, hf uintptr) (r uint32) {
	return b3RecInternBlob(tls, rec, int32(b3_geometryHeightField), hf, (*HeightFieldData)(unsafe.Pointer(hf)).ByteCount)
}
