package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Field_time_hires5resetEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v96 int32
	_ = v96
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v129 int32
	_ = v129
	var v151 int32
	_ = v151
	var v166 int32
	_ = v166
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4<<(uint(int32(2))%32))), 18768080, 4)))
	switch v7 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v2)
	case 1:
		v11 = base.I32_wrap_i64(v2)
		v12 = int32(8)
		v18 = v11<<(uint(v12)%32) | int32(base.Ui32(v11&int32(65280))>>(uint(v12)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v18)
	case 2:
		v21 = int64(base.Ui64(v2) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v21)
		v23 = base.I32_wrap_i64(v2)
		v24 = int32(8)
		v30 = v23<<(uint(v24)%32) | int32(base.Ui32(v23&int32(65280))>>(uint(v24)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 2))) = uint16(v30)
	case 3:
		v32 = base.I32_wrap_i64(v2)
		v46 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v32) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v32)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v32)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v32)
		base.Simd_p_v128_store32_lane(m, v3, v46, v46, __sv1, __sv1__h)
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v2)
		v54 = base.I32_wrap_i64(v2)
		v67 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v54)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v54)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v54)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v67, v67, __sv5, __sv5__h)
	case 5:
		v70 = base.I32_wrap_i64(v2)
		v71 = int32(8)
		v77 = v70<<(uint(v71)%32) | int32(base.Ui32(v70&int32(65280))>>(uint(v71)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 2))) = uint16(v77)
		v96 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v2)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v70)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v70)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v96, v96, __sv9, __sv9__h)
	case 6:
		v100 = int64(base.Ui64(v2) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v100)
		v102 = base.I32_wrap_i64(v2)
		v103 = int32(8)
		v109 = v102<<(uint(v103)%32) | int32(base.Ui32(v102&int32(65280))>>(uint(v103)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 5, 2))) = uint16(v109)
		v129 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v2)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v2)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v102)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v129, v129, __sv13, __sv13__h)
	case 7:
		v151 = base.I32_wrap_i64(v2)
		v166 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v2)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v2)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v2)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v151)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v151)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v151)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v151)
		base.Simd_p_v128_store64_lane(m, v3, v166, v166, __sv17, __sv17__h)
	default:
	}
	return int32(0)
}
func F__ZN16Field_timestamp04sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l0, v9, v7+int32(44))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v18 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
			v24 = v19
		} else {
			v20 = m.G1
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
			v24 = v23
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
		v29 = F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t(m, v24, v7+int32(8), v14, v27, int32(0))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 96, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, l1, v7+int32(8), int32(0))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(48)
				return v36
			}
		}
	}
}
