package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Field_timestamp_hires13store_TIMEVALERK10my_timeval(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v121 int32
	_ = v121
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v154 int32
	_ = v154
	var v176 int32
	_ = v176
	var v191 int32
	_ = v191
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3, 1))) = uint8(v5)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = int64(base.Ui64(v5) >> (uint(int64(8)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 1))) = uint8(v9)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int64(base.Ui64(v5) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 1))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = int64(base.Ui64(v5) >> (uint(int64(24)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v17)
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v21)<<(uint(int32(3))%32))), 18548192, 8)))
	v26 = base.I64_div_s(v19, v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v29 = v27 + int32(4)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21<<(uint(int32(2))%32))), 18768016, 4)))
	switch v32 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v26)
	case 1:
		v36 = base.I32_wrap_i64(v26)
		v37 = int32(8)
		v43 = v36<<(uint(v37)%32) | int32(base.Ui32(v36&int32(65280))>>(uint(v37)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 2))) = uint16(v43)
	case 2:
		v46 = int64(base.Ui64(v26) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v46)
		v48 = base.I32_wrap_i64(v26)
		v49 = int32(8)
		v55 = v48<<(uint(v49)%32) | int32(base.Ui32(v48&int32(65280))>>(uint(v49)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 2))) = uint16(v55)
	case 3:
		v57 = base.I32_wrap_i64(v26)
		v71 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v57) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v57)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v57)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v57)
		base.Simd_p_v128_store32_lane(m, v29, v71, v71, __sv1, __sv1__h)
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 1))) = uint8(v26)
		v79 = base.I32_wrap_i64(v26)
		v92 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v79)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v79)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v79)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, v29, v92, v92, __sv5, __sv5__h)
	case 5:
		v95 = base.I32_wrap_i64(v26)
		v96 = int32(8)
		v102 = v95<<(uint(v96)%32) | int32(base.Ui32(v95&int32(65280))>>(uint(v96)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 2))) = uint16(v102)
		v121 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v95)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v95)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, v29, v121, v121, __sv9, __sv9__h)
	case 6:
		v125 = int64(base.Ui64(v26) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 1))) = uint8(v125)
		v127 = base.I32_wrap_i64(v26)
		v128 = int32(8)
		v134 = v127<<(uint(v128)%32) | int32(base.Ui32(v127&int32(65280))>>(uint(v128)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 5, 2))) = uint16(v134)
		v154 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v127)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, v29, v154, v154, __sv13, __sv13__h)
	case 7:
		v176 = base.I32_wrap_i64(v26)
		v191 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v176)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v176)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v176)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v176)
		base.Simd_p_v128_store64_lane(m, v29, v191, v191, __sv17, __sv17__h)
	default:
	}
	return
}
