package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9ha_myisam16change_table_ptrEP5TABLEP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = l2 + int32(440)
	base.MemoryFill(m, l0+int32(432), int32(0), int32(632))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v14 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 144, 4))) = l1
	} else {
	}
	return
}
func F__ZN9ha_myisam16remember_rnd_posEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v27 int32
	_ = v27
	var v42 int32
	_ = v42
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v142 int32
	_ = v142
	var v146 int64
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 224, 8)))
	switch v3 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))) = uint8(v5)
	case 1:
		v157 = base.I32_wrap_i64(v5)
		v158 = int32(8)
		v164 = v157<<(uint(v158)%32) | int32(base.Ui32(v157&int32(65280))>>(uint(v158)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 2))) = uint16(v164)
	case 2:
		v146 = int64(base.Ui64(v5) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))) = uint8(v146)
		v148 = base.I32_wrap_i64(v5)
		v149 = int32(8)
		v155 = v148<<(uint(v149)%32) | int32(base.Ui32(v148&int32(65280))>>(uint(v149)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1, 2))) = uint16(v155)
	case 3:
		v128 = base.I32_wrap_i64(v5)
		v142 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v128) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v128)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v128)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v128)
		base.Simd_p_v128_store32_lane(m, v2, v142, v142, __sv1, __sv1__h)
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 1))) = uint8(v5)
		v112 = base.I32_wrap_i64(v5)
		v125 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v112)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v112)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v112)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, v2, v125, v125, __sv5, __sv5__h)
	case 5:
		v78 = base.I32_wrap_i64(v5)
		v79 = int32(8)
		v85 = v78<<(uint(v79)%32) | int32(base.Ui32(v78&int32(65280))>>(uint(v79)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 2))) = uint16(v85)
		v104 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v78)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v78)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, v2, v104, v104, __sv9, __sv9__h)
	case 6:
		v46 = int64(base.Ui64(v5) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 1))) = uint8(v46)
		v48 = base.I32_wrap_i64(v5)
		v49 = int32(8)
		v55 = v48<<(uint(v49)%32) | int32(base.Ui32(v48&int32(65280))>>(uint(v49)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 5, 2))) = uint16(v55)
		v75 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v48)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, v2, v75, v75, __sv13, __sv13__h)
	case 7:
		v27 = base.I32_wrap_i64(v5)
		v42 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v27)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v27)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v27)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v27)
		base.Simd_p_v128_store64_lane(m, v2, v42, v42, __sv17, __sv17__h)
	default:
	}
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 308, 4))) = v169 | int32(2)
	return int32(0)
}
func F__ZN9ha_myisam5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 160, 4)))
	v6 = F__ZN7handler5cloneEPKcP11st_mem_root(m, l0, v5, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1240, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v12
		} else {
		}
		return v6
	}
}
func F__ZN9ha_myisam8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 308, 4))) = v4 & int32(1025)
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 232, 8)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 512, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32, int64, int32) int32)(m, v3, l1, v8, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		return v12
	}
}
