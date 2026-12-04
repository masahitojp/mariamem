package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6UUIDv79constructEPc(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v97 int32
	_ = v97
	v5 = int32(8)
	v8 = F_my_random_bytes(m, l0+v5, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if v8 != 0 {
			v10 = m.G1
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
			v14 = int32(0)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v13, v14, int32(1105), int32(8582716), v14)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				v23 = m.G0
				v24 = int32(16)
				v25 = v23 - v24
				m.G0 = v25
				v28 = F___clock_gettime(m, int32(0), v25)
				mBase = m.M
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
				v30 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))))
				m.G0 = v25 + v24
				v37 = base.I64_div_u_s(v30, int64(1000))
				v40 = F___pthread_mutex_lock(m, int32(27751032))
				mBase = m.M
				v41 = int32(27751024)
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751024, 0, 8)))
				v45 = v43 + int64(1)
				v47 = (v29*int64(1000000) + v37) << (uint(int64(2)) % 64)
				if base.Ui64(v47) < base.Ui64(v45) {
					v49 = v45
				} else {
					v49 = v47
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751024, 0, 8))) = v49
				v52 = F___pthread_mutex_unlock(m, int32(27751032))
				mBase = m.M
				v53 = int64(4000)
				v54 = base.I64_div_u_s(v49, v53)
				v57 = v49 - v54*v53
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))) = uint8(v57)
				v59 = base.I32_wrap_i64(v54)
				v60 = int32(8)
				v66 = v59<<(uint(v60)%32) | int32(base.Ui32(v59&int32(65280))>>(uint(v60)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v66)
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
				v72 = v68&int32(63) | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v72)
				v78 = int32(base.Ui32(base.I32_wrap_i64(v57))>>(uint(v60)%32)) | int32(112)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v78)
				v97 = int32(0)
				__sv4, __sv4__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v54) >> (uint(int64(40)) % 64))))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v54)>>(uint(int64(32))%64))))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v59)>>(uint(int32(24))%32)))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v59)>>(uint(int32(16))%32)))
				base.Simd_p_v128_store32_lane(m, l0, v97, v97, __sv1, __sv1__h)
				return
			}
		} else {
			v23 = m.G0
			v24 = int32(16)
			v25 = v23 - v24
			m.G0 = v25
			v28 = F___clock_gettime(m, int32(0), v25)
			mBase = m.M
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
			v30 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))))
			m.G0 = v25 + v24
			v37 = base.I64_div_u_s(v30, int64(1000))
			v40 = F___pthread_mutex_lock(m, int32(27751032))
			mBase = m.M
			v41 = int32(27751024)
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751024, 0, 8)))
			v45 = v43 + int64(1)
			v47 = (v29*int64(1000000) + v37) << (uint(int64(2)) % 64)
			if base.Ui64(v47) < base.Ui64(v45) {
				v49 = v45
			} else {
				v49 = v47
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751024, 0, 8))) = v49
			v52 = F___pthread_mutex_unlock(m, int32(27751032))
			mBase = m.M
			v53 = int64(4000)
			v54 = base.I64_div_u_s(v49, v53)
			v57 = v49 - v54*v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))) = uint8(v57)
			v59 = base.I32_wrap_i64(v54)
			v60 = int32(8)
			v66 = v59<<(uint(v60)%32) | int32(base.Ui32(v59&int32(65280))>>(uint(v60)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v66)
			v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
			v72 = v68&int32(63) | int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v72)
			v78 = int32(base.Ui32(base.I32_wrap_i64(v57))>>(uint(v60)%32)) | int32(112)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v78)
			v97 = int32(0)
			__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v54) >> (uint(int64(40)) % 64))))
			__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v54)>>(uint(int64(32))%64))))
			__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v59)>>(uint(int32(24))%32)))
			__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v59)>>(uint(int32(16))%32)))
			base.Simd_p_v128_store32_lane(m, l0, v97, v97, __sv5, __sv5__h)
			return
		}
	}
}
func F__ZN6Unique5flushEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v9 + v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
	v17, v17__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(32), v17, v17__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8))) = base.I64_extend_i32_u(v9)
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v23 = int32(40)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v27 == int32(2) {
		v30 = v23
	} else {
		v30 = int32(16)
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v23+v30)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v22 + base.I64_extend_i32_s(v32-v33)
	v38 = int32(1)
	v40 = l0 + int32(200)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	if v43 != 0 {
		v44 = int32(11789)
	} else {
		v44 = int32(11790)
	}
	v45 = F_tree_walk(m, v40, v44, l0)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		return int32(0)
	} else {
		if v45 != 0 {
			v55 = v38
			m.G0 = v7 + int32(48)
			return v55
		} else {
			v49 = F_insert_dynamic(m, l0, v7)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v49 != 0 {
					v55 = v38
					m.G0 = v7 + int32(48)
					return v55
				} else {
					v51 = int32(0)
					v53 = F_delete_tree(m, v40, v51)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						v55 = v51
						m.G0 = v7 + int32(48)
						return v55
					}
				}
			}
		}
	}
}
