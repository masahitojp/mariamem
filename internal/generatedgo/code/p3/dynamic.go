package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_delete_dynamic_record_2(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v114 int32
	_ = v114
	var v119 int64
	_ = v119
	var v139 int32
	_ = v139
	var v158 int64
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v180 int64
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 8)))
	v17 = F_update_backward_delete_link_2(m, l0, v16, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 4))) = l2
	v23 = l1
	v27 = v17
	goto L3
L3:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v35 = F__ma_get_block_info(m, l0, v13+int32(72), v34, v23)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L7
	}
L4:
	;
	m.G0 = v13 + int32(144)
	return base.I32_extend8_s(v193)
L5:
	;
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v56 = F__ma_get_block_info(m, l0, v13, v53, v23+base.I64_extend_i32_u(v43))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L13
	}
L7:
	;
	if base.Ui32(v35) <= base.Ui32(int32(3)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4)))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 8)))
	v43 = v39 + base.I32_wrap_i64(v40-v23)
	if base.Ui32(int32(19)) < base.Ui32(v43) {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L1
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	v193 = int32(1)
	goto L5
L13:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 1))) = uint8(v58)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v61 = v60 + v43
	v68 = base.B2i32(v56&int32(4) == v58) | base.B2i32(base.Ui32(int32(16777211)) < base.Ui32(v61))
	if v68 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v69 = v43
	goto L16
L15:
	;
	v69 = v61
	goto L16
L16:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 75, 1))) = uint8(v69)
	v71 = int32(8)
	v72 = int32(base.Ui32(v69) >> (uint(v71) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))) = uint8(v72)
	v74 = int32(16)
	v75 = int32(base.Ui32(v69) >> (uint(v74) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 73, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 200, 8)))
	v86 = int32(1)
	v98 = base.I32_wrap_i64(v78)
	v114 = int32(0)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v78) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v86, base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v98)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v98)>>(uint(v74)%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v98)>>(uint(v71)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v98)
	base.Simd_p_v128_store64_lane(m, v13, int32(76), v114, __sv1, __sv1__h)
	if base.Ui32(v35) <= base.Ui32(v86) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 8)))
	v139 = base.I32_wrap_i64(v119)
	__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v119) >> (uint(int64(56)) % 64))))
	__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v119)>>(uint(int64(48))%64))))
	__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v119)>>(uint(int64(40))%64))))
	__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v119)>>(uint(int64(32))%64))))
	__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(4), int32(base.Ui32(v139)>>(uint(int32(24))%32)))
	__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v139)>>(uint(int32(16))%32)))
	__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v139)>>(uint(int32(8))%32)))
	__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v139)
	v158 = base.Simd_p_i64x2_extract_lane(__sv9, __sv9__h, int32(0))
	goto L19
L18:
	;
	v158 = int64(-1)
	goto L19
L19:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 8))) = v158
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1320, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v13+int32(72), int32(20), v23, int32(4))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v165 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v193 = int32(1)
	goto L5
L22:
	;
	goto L23
L23:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 200, 8))) = v23
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 8))) = v171 + int64(1)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 8))) = v176 + base.I64_extend_i32_u(v69)
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 8)))
	if v68 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v184 = F_unlink_deleted_block_2(m, l0, v13)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L1
	} else {
		goto L27
	}
L25:
	;
	v187 = v27
	goto L26
L26:
	;
	if base.Ui32(v35) < base.Ui32(int32(2)) {
		v23 = v180
		v27 = v187
		goto L3
	} else {
		goto L31
	}
L27:
	;
	if v184 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v186 = int32(1)
	goto L30
L29:
	;
	v186 = v27
	goto L30
L30:
	;
	v187 = v186
	goto L26
L31:
	;
	v193 = v187
	goto L5
}
func F_init_dynamic_array2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	if l5 != 0 {
		v23 = l5
	} else {
		if base.Ui32(l2) <= base.Ui32(int32(480)) {
			v15 = base.I32_div_u_s(int32(8160), l2&int32(65535))
			v16 = v15
		} else {
			v16 = int32(16)
		}
		if base.Ui32(l4) < base.Ui32(int32(9)) {
			v23 = v16
		} else {
			v20 = l4 << (uint(int32(1)) % 32)
			if base.Ui32(v16) < base.Ui32(v20) {
				v22 = v16
			} else {
				v22 = v20
			}
			v23 = v22
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l3
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l6 | int32(256)
		return int32(0)
	} else {
		if l4 == int32(0) {
			return int32(0)
		} else {
			v41 = F_my_malloc(m, l2*l4, l6)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v41
				if v41 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
				}
				return int32(0)
			}
		}
	}
}
