package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_ck_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v6 == int32(0) {
		v28 = F__mi_ck_write_btree(m, l0, l1, l2, l3)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			return v28
		}
	} else {
		v11 = v6 + l1*int32(340)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		if v12 == int32(0) {
			v28 = F__mi_ck_write_btree(m, l0, l1, l2, l3)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				return v28
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 576, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 284, 4)))
			v21 = F_tree_insert(m, v11, l2, v18+l3, v20)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v21 != 0 {
					v25 = int32(0)
				} else {
					v25 = int32(128)
				}
				return v25
			}
		}
	}
}
func F__mi_cmp_static_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v5&int32(16) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = F_my_b_flush_io_cache(m, l0+int32(376), int32(1))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v20 = v5
	goto L3
L3:
	;
	if v20&int32(4) == int32(0) {
		v77 = v3
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return int32(0)
L5:
	;
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(-1)
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	v20 = v19
	goto L3
L9:
	;
	return v77
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 268, 4)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 532, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v27, v29, v30, int32(4))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v33 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(-1)
L13:
	;
	goto L14
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 268, 4)))
	v40 = int32(0)
	if v39 == v40 {
		v64 = v40
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v64 == int32(0) {
		v77 = v3
		goto L9
	} else {
		goto L24
	}
L16:
	;
	goto L15
L17:
	;
	v45 = v37
	v46 = l1
	v47 = v39
	goto L18
L18:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v51 == v52 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v64 = v51 - v52
	goto L16
L20:
	;
	v54 = int32(1)
	v59 = v47 - v54
	if v59 != 0 {
		v45 = v45 + v54
		v46 = v46 + v54
		v47 = v59
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v64 = v40
	goto L16
L24:
	;
	v69 = m.G1
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(123)
	v77 = int32(1)
	goto L9
}
func F__mi_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v113 int32
	_ = v113
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v158 int32
	_ = v158
	var v173 int32
	_ = v173
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l2 == int64(-1) {
		v12 = l2
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 560, 4)))
		if v7&int32(5) != 0 {
			v12 = l2
		} else {
			v10 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 272, 4))))
			v11 = base.I64_div_u_s(l2, v10)
			v12 = v11
		}
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 576, 4)))
	switch v13 - int32(2) {
	case 0:
		v128 = base.I32_wrap_i64(v12)
		v129 = int32(8)
		v135 = v128<<(uint(v129)%32) | int32(base.Ui32(v128&int32(65280))>>(uint(v129)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v135)
		return
	case 1:
		v117 = int64(base.Ui64(v12) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v117)
		v119 = base.I32_wrap_i64(v12)
		v120 = int32(8)
		v126 = v119<<(uint(v120)%32) | int32(base.Ui32(v119&int32(65280))>>(uint(v120)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v126)
		return
	case 2:
		v99 = base.I32_wrap_i64(v12)
		v113 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v99) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v99)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v99)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v99)
		base.Simd_p_v128_store32_lane(m, l1, v113, v113, __sv1, __sv1__h)
		return
	case 3:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v12)
		v83 = base.I32_wrap_i64(v12)
		v96 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v12) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v83)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v83)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v83)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v96, v96, __sv5, __sv5__h)
		return
	case 4:
		v49 = base.I32_wrap_i64(v12)
		v50 = int32(8)
		v56 = v49<<(uint(v50)%32) | int32(base.Ui32(v49&int32(65280))>>(uint(v50)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v56)
		v75 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v12) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v49)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v49)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v75, v75, __sv9, __sv9__h)
		return
	case 5:
		v17 = int64(base.Ui64(v12) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v17)
		v19 = base.I32_wrap_i64(v12)
		v20 = int32(8)
		v26 = v19<<(uint(v20)%32) | int32(base.Ui32(v19&int32(65280))>>(uint(v20)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v26)
		v46 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v12) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v19)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v46, v46, __sv13, __sv13__h)
		return
	case 6:
		v158 = base.I32_wrap_i64(v12)
		v173 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v12) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v158)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v158)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v158)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v158)
		base.Simd_p_v128_store64_lane(m, l1, v173, v173, __sv17, __sv17__h)
		return
	default:
		F_abort(m)
		mBase = m.M
		v138 = m.ExcPending
		if v138 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__mi_find_half_pos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = l0 + int32(2)
	v17 = l2 + v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v26 = v19 | v20<<(uint(int32(8))%32)&int32(32512) - v16
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v27&int32(46) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v79
L2:
	;
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v32
	v34 = l0 + v32
	v37 = base.I32_div_u_s(v26, v34<<(uint(int32(1))%32))
	v39 = v17 + v34*v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v39 + v34
	if v34 == int32(0) {
		v79 = v39
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v45)
	v59 = v17
	goto L6
L5:
	;
	base.MemoryCopy(m, l3, v39, v34)
	v79 = v39
	goto L1
L6:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l0, v13+int32(12), l3)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v73
	v79 = v59
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v66 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v79 = int32(0)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if base.Ui32(v73) < base.Ui32(v17+int32(base.Ui32(v26)>>(uint(int32(1))%32))-l0-int32(2)) {
		v59 = v73
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L7
}
func F__mi_new(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v93 int64
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int64(-1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 2))))
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v15<<(uint(int32(3))%32))), 0, 8)))
	if v19 == v12 {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8)))
		v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 8)))
		v25 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
		if base.Ui64(v24-v25) <= base.Ui64(v23) {
			v28 = m.G1
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(136)
			v102 = int64(-1)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v23 + v25
			v93 = v23
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 200, 1))))
			v99 = v97 | int32(32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 200, 1))) = uint8(v99)
			v102 = v93
		}
		m.G0 = v10 + int32(16)
		return v102
	} else {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 472, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 592, 4)))
		v39 = int32(8)
		v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
		v44 = F_key_cache_read(m, v37, v38, v19, v10+v39, v39, v42, int32(0))
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int64(0)
		} else {
			if v44 == int32(0) {
				v93 = v12
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
				v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 2))))
				v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v57 = int64(56)
				v59 = int64(65280)
				v61 = int64(40)
				v64 = int64(16711680)
				v66 = int64(24)
				v68 = int64(4278190080)
				v70 = int64(8)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52<<(uint(int32(3))%32))), 0, 8))) = v56<<(uint(v57)%64) | v56&v59<<(uint(v61)%64) | (v56&v64<<(uint(v66)%64) | v56&v68<<(uint(v70)%64)) | (int64(base.Ui64(v56)>>(uint(v70)%64))&v68 | int64(base.Ui64(v56)>>(uint(v66)%64))&v64 | (int64(base.Ui64(v56)>>(uint(v61)%64))&v59 | int64(base.Ui64(v56)>>(uint(v57)%64))))
				v93 = v19
			}
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 200, 1))))
			v99 = v97 | int32(32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 200, 1))) = uint8(v99)
			v102 = v93
			m.G0 = v10 + int32(16)
			return v102
		}
	}
}
func F__mi_print_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var __phi32 int32
	_ = __phi32
	var v33 int32
	_ = v33
	var __phi33 int32
	_ = __phi33
	var v34 int32
	_ = v34
	var __phi34 int32
	_ = __phi34
	var v38 int32
	_ = v38
	var __phi38 int32
	_ = __phi38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v225 int64
	_ = v225
	var v227 int64
	_ = v227
	var v229 int64
	_ = v229
	var v232 int64
	_ = v232
	var v234 int64
	_ = v234
	var v236 int64
	_ = v236
	var v238 int64
	_ = v238
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v267 int64
	_ = v267
	var v269 int64
	_ = v269
	var v271 int64
	_ = v271
	var v274 int64
	_ = v274
	var v276 int64
	_ = v276
	var v278 int64
	_ = v278
	var v280 int64
	_ = v280
	var v301 int64
	_ = v301
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v328 int64
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v336 int64
	_ = v336
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v346 int64
	_ = v346
	var v351 int32
	_ = v351
	var v357 int64
	_ = v357
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v421 int64
	_ = v421
	var v423 int64
	_ = v423
	var v426 int64
	_ = v426
	var v428 int64
	_ = v428
	var v430 int64
	_ = v430
	var v432 int64
	_ = v432
	var v453 int64
	_ = v453
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v488 int64
	_ = v488
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v498 int64
	_ = v498
	var v503 int32
	_ = v503
	var v509 int64
	_ = v509
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v636 int32
	_ = v636
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	v13 = m.G0
	v15 = v13 - int32(256)
	m.G0 = v15
	v20 = F_fwrite(m, int32(8912227), int32(6), int32(1), l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	if v22 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v661 = F_fwrite(m, int32(8950848), int32(2), int32(1), l0)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L1
	} else {
		goto L113
	}
L4:
	;
	if l3 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	__phi32 = l1
	__phi33 = l2
	__phi34 = int32(0)
	__phi38 = l1 + int32(20)
	v32 = __phi32
	v33 = __phi33
	v34 = __phi34
	v38 = __phi38
	goto L6
L6:
	;
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L3
L8:
	;
	F_fputc(m, int32(45), l0)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 2))))
	v47 = v33 + v46
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 2))))
	if v48&int32(16) != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L10
L12:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 1))))
	if v636 == int32(0) {
		goto L3
	} else {
		goto L111
	}
L13:
	;
	v52 = v33 + int32(1)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v53 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v63 = v33
	v64 = v47
	goto L15
L15:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	switch v66 - int32(1) {
	case 0, 6:
		goto L33
	case 1:
		goto L34
	case 2:
		goto L31
	case 3:
		goto L29
	case 4:
		goto L25
	case 5:
		goto L24
	case 7:
		goto L30
	case 8:
		goto L28
	case 9:
		goto L23
	case 10:
		goto L22
	case 11:
		goto L27
	case 12:
		goto L26
	case 13:
		goto L32
	case 14, 15, 16, 17:
		goto L20
	case 18:
		goto L21
	default:
		v626 = v63
		goto L12
	}
L16:
	;
	v59 = F_fwrite(m, int32(8760815), int32(4), int32(1), l0)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v63 = v52
	v64 = v47 + int32(1)
	goto L15
L19:
	;
	v626 = v52
	goto L12
L20:
	;
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v603 != int32(255) {
		goto L107
	} else {
		goto L108
	}
L21:
	;
	v573 = F_fwrite(m, int32(8421840), int32(2), int32(1), l0)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L1
	} else {
		goto L99
	}
L22:
	;
	v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v419 = int64(56)
	v421 = int64(65280)
	v423 = int64(40)
	v426 = int64(16711680)
	v428 = int64(24)
	v430 = int64(4278190080)
	v432 = int64(8)
	v453 = v418<<(uint(v419)%64) | v418&v421<<(uint(v423)%64) | (v418&v426<<(uint(v428)%64) | v418&v430<<(uint(v432)%64)) | (int64(base.Ui64(v418)>>(uint(v432)%64))&v430 | int64(base.Ui64(v418)>>(uint(v428)%64))&v426 | (int64(base.Ui64(v418)>>(uint(v423)%64))&v421 | int64(base.Ui64(v418)>>(uint(v419)%64))))
	v455 = v15 + int32(224)
	v461 = m.G0
	v463 = v461 - int32(80)
	if int64(0) <= v453 {
		goto L80
	} else {
		goto L81
	}
L23:
	;
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v267 = int64(56)
	v269 = int64(65280)
	v271 = int64(40)
	v274 = int64(16711680)
	v276 = int64(24)
	v278 = int64(4278190080)
	v280 = int64(8)
	v301 = v266<<(uint(v267)%64) | v266&v269<<(uint(v271)%64) | (v266&v274<<(uint(v276)%64) | v266&v278<<(uint(v280)%64)) | (int64(base.Ui64(v266)>>(uint(v280)%64))&v278 | int64(base.Ui64(v266)>>(uint(v276)%64))&v274 | (int64(base.Ui64(v266)>>(uint(v271)%64))&v269 | int64(base.Ui64(v266)>>(uint(v267)%64))))
	v303 = v15 + int32(224)
	v309 = m.G0
	v311 = v309 - int32(80)
	if int64(0) <= v301 {
		goto L58
	} else {
		goto L59
	}
L24:
	;
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v225 = int64(56)
	v227 = int64(65280)
	v229 = int64(40)
	v232 = int64(16711680)
	v234 = int64(24)
	v236 = int64(4278190080)
	v238 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 8))) = v224<<(uint(v225)%64) | v224&v227<<(uint(v229)%64) | (v224&v232<<(uint(v234)%64) | v224&v236<<(uint(v238)%64)) | (int64(base.Ui64(v224)>>(uint(v238)%64))&v236 | int64(base.Ui64(v224)>>(uint(v234)%64))&v232 | (int64(base.Ui64(v224)>>(uint(v229)%64))&v227 | int64(base.Ui64(v224)>>(uint(v225)%64))))
	v264 = F_fprintf(m, l0, int32(8608952), v15+int32(176))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L1
	} else {
		goto L54
	}
L25:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v211 = int32(8)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 8))) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(base.Ui32((v205^base.I32_rotr(v205, int32(16)))&int32(-16711936))>>(uint(v211)%32)) ^ base.I32_rotr(v205, v211)))
	v222 = F_fprintf(m, l0, int32(8608952), v15+int32(160))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L1
	} else {
		goto L53
	}
L26:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 2, 1))))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 4))) = v190 | v191<<(uint(int32(8))%32) | v195<<(uint(int32(16))%32)
	v203 = F_fprintf(m, l0, int32(8428459), v15+int32(144))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L1
	} else {
		goto L52
	}
L27:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v168 = v166 << (uint(int32(8)) % 32)
	v169 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v173 = v169 & int32(255) << (uint(int32(16)) % 32)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 2, 1))))
	if v169 < int32(0) {
		goto L48
	} else {
		goto L49
	}
L28:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v155 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4))) = int32(base.Ui32((v149^base.I32_rotr(v149, int32(16)))&int32(-16711936))>>(uint(v155)%32)) ^ base.I32_rotr(v149, v155)
	v164 = F_fprintf(m, l0, int32(8428459), v15+int32(112))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L1
	} else {
		goto L47
	}
L29:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v138 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = int32(base.Ui32((v132^base.I32_rotr(v132, int32(16)))&int32(-16711936))>>(uint(v138)%32)) ^ base.I32_rotr(v132, v138)
	v147 = F_fprintf(m, l0, int32(8665634), v15+int32(96))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L1
	} else {
		goto L46
	}
L30:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v121 | v122<<(uint(int32(8))%32)
	v130 = F_fprintf(m, l0, int32(8432008), v15+int32(80))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L1
	} else {
		goto L45
	}
L31:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))))
	v109 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = base.I32_extend16_s(v108<<(uint(v109)%32) | int32(base.Ui32(v108)>>(uint(v109)%32)))
	v119 = F_fprintf(m, l0, int32(8697972), v15-int32(-64))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L44
	}
L32:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v101
	v106 = F_fprintf(m, l0, int32(8697972), v15+int32(48))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L1
	} else {
		goto L43
	}
L33:
	;
	if v48&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	if v48&int32(1) != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	if v46 != int32(1) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v73
	v76 = F_fprintf(m, l0, int32(8697972), v15)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v626 = v63 + int32(1)
	goto L12
L38:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v82
	v85 = v63 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v85
	v90 = F_fprintf(m, l0, int32(8505369), v15+int32(32))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L1
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v46
	v99 = F_fprintf(m, l0, int32(8505369), v15+int32(16))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L42
	}
L41:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v626 = v85 + v92
	goto L12
L42:
	;
	v626 = v64
	goto L12
L43:
	;
	v626 = v64
	goto L12
L44:
	;
	v626 = v64
	goto L12
L45:
	;
	v626 = v64
	goto L12
L46:
	;
	v626 = v64
	goto L12
L47:
	;
	v626 = v64
	goto L12
L48:
	;
	v183 = v174 | v168 | v173 | int32(-16777216)
	goto L50
L49:
	;
	v183 = v174 | v173 | v168
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4))) = v183
	v188 = F_fprintf(m, l0, int32(8665634), v15+int32(128))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v626 = v64
	goto L12
L52:
	;
	v626 = v64
	goto L12
L53:
	;
	v626 = v64
	goto L12
L54:
	;
	v626 = v64
	goto L12
L55:
	;
	v416 = F_fputs(m, v15+int32(224), l0)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L1
	} else {
		goto L76
	}
L56:
	;
	goto L55
L57:
	;
	v330 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 64, 1))) = uint8(v330)
	v333 = v311 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v328) {
		goto L63
	} else {
		goto L64
	}
L58:
	;
	if v301 != int64(0) {
		v328 = v301
		v329 = v303
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v316 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))) = uint8(v316)
	v328 = int64(0) - v301
	v329 = v15 + int32(225)
	goto L57
L61:
	;
	v324 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 2))) = uint16(v324)
	goto L56
L62:
	;
	v396 = v329 - int32(1)
	v397 = v388
	goto L73
L63:
	;
	v336 = v328
	v339 = v333
	goto L66
L64:
	;
	v357 = v328
	v360 = v333
	goto L65
L65:
	;
	v367 = base.I32_wrap_i64(v357)
	v368 = v360
	goto L70
L66:
	;
	v344 = v339 - int32(1)
	v346 = base.I64_div_u_s(v336, int64(10))
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v336+v346*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))) = uint8(v351)
	if base.Ui64(int64(21474836479)) < base.Ui64(v336) {
		v336 = v346
		v339 = v344
		goto L66
	} else {
		goto L68
	}
L67:
	;
	if base.Ui64(v336) < base.Ui64(int64(10)) {
		v388 = v344
		goto L62
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v357 = v346
	v360 = v344
	goto L65
L70:
	;
	v373 = v368 - int32(1)
	v375 = base.I32_div_u_s(v367, int32(10))
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v375*int32(246)+v367)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))) = uint8(v381)
	if base.Ui32(int32(9)) < base.Ui32(v367) {
		v367 = v375
		v368 = v373
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v388 = v373
	goto L62
L72:
	;
	goto L71
L73:
	;
	v401 = int32(1)
	v402 = v396 + v401
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v403)
	if v403 != 0 {
		v396 = v402
		v397 = v397 + v401
		goto L73
	} else {
		goto L75
	}
L74:
	;
	goto L56
L75:
	;
	goto L74
L76:
	;
	v626 = v64
	goto L12
L77:
	;
	v568 = F_fputs(m, v15+int32(224), l0)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L1
	} else {
		goto L98
	}
L78:
	;
	goto L77
L79:
	;
	v482 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 64, 1))) = uint8(v482)
	v485 = v463 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v453) {
		goto L85
	} else {
		goto L86
	}
L80:
	;
	if v453 != int64(0) {
		goto L79
	} else {
		goto L83
	}
L81:
	;
	goto L80
L83:
	;
	v476 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 2))) = uint16(v476)
	goto L78
L84:
	;
	v548 = v455 - int32(1)
	v549 = v540
	goto L95
L85:
	;
	v488 = v453
	v491 = v485
	goto L88
L86:
	;
	v509 = v453
	v512 = v485
	goto L87
L87:
	;
	v519 = base.I32_wrap_i64(v509)
	v520 = v512
	goto L92
L88:
	;
	v496 = v491 - int32(1)
	v498 = base.I64_div_u_s(v488, int64(10))
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v488+v498*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))) = uint8(v503)
	if base.Ui64(int64(21474836479)) < base.Ui64(v488) {
		v488 = v498
		v491 = v496
		goto L88
	} else {
		goto L90
	}
L89:
	;
	if base.Ui64(v488) < base.Ui64(int64(10)) {
		v540 = v496
		goto L84
	} else {
		goto L91
	}
L90:
	;
	goto L89
L91:
	;
	v509 = v498
	v512 = v496
	goto L87
L92:
	;
	v525 = v520 - int32(1)
	v527 = base.I32_div_u_s(v519, int32(10))
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v527*int32(246)+v519)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 1))) = uint8(v533)
	if base.Ui32(int32(9)) < base.Ui32(v519) {
		v519 = v527
		v520 = v525
		goto L92
	} else {
		goto L94
	}
L93:
	;
	v540 = v525
	goto L84
L94:
	;
	goto L93
L95:
	;
	v553 = int32(1)
	v554 = v548 + v553
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 1))) = uint8(v555)
	if v555 != 0 {
		v548 = v554
		v549 = v549 + v553
		goto L95
	} else {
		goto L97
	}
L96:
	;
	goto L78
L97:
	;
	goto L96
L98:
	;
	v626 = v64
	goto L12
L99:
	;
	v575 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 2))))
	if v575 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v626 = v64
	goto L12
L101:
	;
	goto L102
L102:
	;
	v586 = int32(0)
	goto L103
L103:
	;
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v586)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4))) = v592
	v597 = F_fprintf(m, l0, int32(8421760), v15+int32(192))
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L1
	} else {
		goto L105
	}
L104:
	;
	v626 = v64
	goto L12
L105:
	;
	v600 = v586 + int32(1)
	v601 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 2))))
	if base.Ui32(v600) < base.Ui32(v601) {
		v586 = v600
		goto L103
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	v613 = v603
	v614 = int32(1)
	goto L109
L108:
	;
	v607 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 2, 1))))
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v613 = v607 | v608<<(uint(int32(8))%32)
	v614 = int32(3)
	goto L109
L109:
	;
	v615 = v614 + v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4))) = v615
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4))) = v613
	v621 = F_fprintf(m, l0, int32(8505369), v15+int32(208))
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L1
	} else {
		goto L110
	}
L110:
	;
	v626 = v615 + v613
	goto L12
L111:
	;
	if base.Ui32(v626) < base.Ui32(l2+l3) {
		__phi32 = v32 + int32(24)
		__phi33 = v626
		__phi34 = v34 + int32(1)
		__phi38 = v32 + int32(44)
		v32 = __phi32
		v33 = __phi33
		v34 = __phi34
		v38 = __phi38
		goto L6
	} else {
		goto L112
	}
L112:
	;
	goto L7
L113:
	;
	m.G0 = v15 + int32(256)
	return
}
func F__mi_search_pos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) float64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 float64
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v162 int32
	_ = v162
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int64
	_ = v190
	var v197 int64
	_ = v197
	var v205 int64
	_ = v205
	var v211 int64
	_ = v211
	var v219 int64
	_ = v219
	var v229 int64
	_ = v229
	var v240 int64
	_ = v240
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v270 int64
	_ = v270
	var v274 int64
	_ = v274
	var v277 int64
	_ = v277
	var v281 int64
	_ = v281
	var v285 int64
	_ = v285
	var v289 int64
	_ = v289
	var v292 int64
	_ = v292
	var v296 int64
	_ = v296
	var v300 int64
	_ = v300
	var v303 int64
	_ = v303
	var v307 int64
	_ = v307
	var v310 int64
	_ = v310
	var v313 int64
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v320 float64
	_ = v320
	var v321 int32
	_ = v321
	var v326 float64
	_ = v326
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int64
	_ = v347
	var v354 int64
	_ = v354
	var v362 int64
	_ = v362
	var v368 int64
	_ = v368
	var v376 int64
	_ = v376
	var v386 int64
	_ = v386
	var v397 int64
	_ = v397
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v427 int64
	_ = v427
	var v431 int64
	_ = v431
	var v434 int64
	_ = v434
	var v438 int64
	_ = v438
	var v442 int64
	_ = v442
	var v446 int64
	_ = v446
	var v449 int64
	_ = v449
	var v453 int64
	_ = v453
	var v457 int64
	_ = v457
	var v460 int64
	_ = v460
	var v464 int64
	_ = v464
	var v467 int64
	_ = v467
	var v470 int64
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v477 float64
	_ = v477
	var v478 int32
	_ = v478
	var v481 float64
	_ = v481
	var v486 float64
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v509 float64
	_ = v509
	v9 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	if l5 == int64(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v24 + int32(16)
	return v509
L2:
	;
	v509 = float64(0.5)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v29 = float64(-1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v32 = F__mi_fetch_keypage(m, l0, l1, l5, v30, int32(1))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return float64(0)
L6:
	;
	if v32 == int32(0) {
		v509 = v29
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = l5
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v32, l2, l3, l4, v24+int32(4), v41, v24+int32(11))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v47 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 300, 4)))
	v52 = v51
	goto L11
L10:
	;
	v52 = v9
	goto L11
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v55 = v24 + int32(12)
	v56 = m.G0
	v58 = v56 - int32(1216)
	m.G0 = v58
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	v66 = v60 | v61<<(uint(int32(8))%32)&int32(32512)
	if v61 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 300, 4)))
	v71 = v70
	goto L14
L13:
	;
	v71 = v9
	goto L14
L14:
	;
	v73 = v71 + int32(2)
	v74 = v32 + v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1212, 4))) = v74
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v76&int32(40) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	m.G0 = v58 + int32(1216)
	if v45 != 0 {
		goto L33
	} else {
		goto L34
	}
L16:
	;
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v84 = base.I32_div_u_s(v66-v73, v71+v82)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v84
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v89 = base.I32_div_u_s(v53-v74, v71+v87)
	v162 = v89
	goto L15
L17:
	;
	goto L18
L18:
	;
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v90)
	v93 = v32 + v66
	if base.Ui32(v74) < base.Ui32(v93) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v105 = v90
	v112 = v9
	goto L22
L20:
	;
	v140 = v90
	v147 = v9
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v147
	v162 = v140
	goto L15
L22:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v71, v58+int32(1212), v58)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L5
	} else {
		goto L24
	}
L23:
	;
	v140 = v128
	v147 = v125
	goto L21
L24:
	;
	if v119 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v162 = int32(0)
	goto L15
L26:
	;
	goto L27
L27:
	;
	v125 = v112 + int32(1)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1212, 4)))
	if v126 == v53 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v128 = v125
	goto L30
L29:
	;
	v128 = v105
	goto L30
L30:
	;
	if base.Ui32(v126) < base.Ui32(v93) {
		v105 = v128
		v112 = v125
		goto L22
	} else {
		goto L31
	}
L31:
	;
	goto L23
L32:
	;
	if v52 != 0 {
		goto L69
	} else {
		goto L70
	}
L33:
	;
	if v45 == int32(2147483647) {
		v509 = v29
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v326 = float64(1)
	if l4&int32(1) == int32(0) {
		v481 = v326
		goto L32
	} else {
		goto L52
	}
L36:
	;
	if int32(0) < v45 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if v52 == int32(0) {
		v481 = float64(1)
		goto L32
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v186 = v184 - v52
	switch v52 - int32(1) {
	case 0:
		goto L43
	case 1:
		goto L44
	case 2:
		goto L45
	case 3:
		goto L46
	case 4:
		goto L47
	case 5:
		goto L48
	case 6:
		goto L49
	default:
		v310 = int64(-1)
		goto L42
	}
L40:
	;
	goto L39
L41:
	;
	v314 = int32(0)
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 11, 1))))
	v320 = F__mi_search_pos(m, l0, l1, l2, l3, l4, v313, base.B2i32(l6 != v314)&base.B2i32(v316 != v314), l7)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L5
	} else {
		goto L50
	}
L42:
	;
	v313 = v310
	goto L41
L43:
	;
	v307 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v310 = v307 << (uint(int64(10)) % 64)
	goto L42
L44:
	;
	v300 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v303 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))))
	v313 = v300<<(uint(int64(18))%64) | v303<<(uint(int64(10))%64)
	goto L41
L45:
	;
	v289 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))))
	v292 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 2, 1))))
	v296 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v313 = v289<<(uint(int64(18))%64) | v292<<(uint(int64(10))%64) | v296<<(uint(int64(26))%64)
	goto L41
L46:
	;
	v274 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 2, 1))))
	v277 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 3, 1))))
	v281 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))))
	v285 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v313 = v274<<(uint(int64(18))%64) | v277<<(uint(int64(10))%64) | v281<<(uint(int64(26))%64) | v285<<(uint(int64(34))%64)
	goto L41
L47:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(1))), 0, 4)))
	v262 = int32(8)
	v270 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v313 = base.I64_extend_i32_u(int32(base.Ui32((v256^base.I32_rotr(v256, int32(16)))&int32(-16711936))>>(uint(v262)%32))^base.I32_rotr(v256, v262))<<(uint(int64(10))%64) | v270<<(uint(int64(42))%64)
	goto L41
L48:
	;
	v219 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))))
	v229 = int64(8)
	v240 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(4))), 0, 2))))
	v313 = (v219<<(uint(int64(40))%64)&int64(280375465082880) | v219<<(uint(int64(24))%64)&int64(1095216660480) | (v219<<(uint(v229)%64)&int64(4278190080) | int64(base.Ui64(v219)>>(uint(v229)%64))&int64(16711680) | (v240<<(uint(v229)%64)&int64(65280) | int64(base.Ui64(v240<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L41
L49:
	;
	v190 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))))
	v197 = int64(16)
	v205 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 2))))
	v211 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 6, 1))))
	v313 = (v190<<(uint(int64(48))%64) | (v190<<(uint(int64(32))%64)&int64(280375465082880) | v190<<(uint(v197)%64)&int64(1095216660480)) | (v190&int64(4278190080) | v205<<(uint(v197)%64)&int64(16711680) | (v211 | v205&int64(65280)))) << (uint(int64(10)) % 64)
	goto L41
L50:
	;
	if base.F64_lt(v320, float64(0)) == int32(0) {
		v481 = v320
		goto L32
	} else {
		goto L51
	}
L51:
	;
	v509 = v320
	goto L1
L52:
	;
	if v52 == int32(0) {
		v481 = v326
		goto L32
	} else {
		goto L53
	}
L53:
	;
	if l3 == int32(2416) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 2))))
	if v335&int32(17) == int32(1) {
		v481 = v326
		goto L32
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v340 = int32(1)
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v343 = v341 - v52
	switch v52 - v340 {
	case 0:
		goto L60
	case 1:
		goto L61
	case 2:
		goto L62
	case 3:
		goto L63
	case 4:
		goto L64
	case 5:
		goto L65
	case 6:
		goto L66
	default:
		v467 = int64(-1)
		goto L59
	}
L57:
	;
	goto L56
L58:
	;
	v471 = int32(0)
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 11, 1))))
	v477 = F__mi_search_pos(m, l0, l1, l2, l3, v340, v470, base.B2i32(l6 != v471)&base.B2i32(v473 != v471), l7)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L5
	} else {
		goto L67
	}
L59:
	;
	v470 = v467
	goto L58
L60:
	;
	v464 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	v467 = v464 << (uint(int64(10)) % 64)
	goto L59
L61:
	;
	v457 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	v460 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 1, 1))))
	v470 = v457<<(uint(int64(18))%64) | v460<<(uint(int64(10))%64)
	goto L58
L62:
	;
	v446 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 1, 1))))
	v449 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2, 1))))
	v453 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	v470 = v446<<(uint(int64(18))%64) | v449<<(uint(int64(10))%64) | v453<<(uint(int64(26))%64)
	goto L58
L63:
	;
	v431 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2, 1))))
	v434 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 3, 1))))
	v438 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 1, 1))))
	v442 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	v470 = v431<<(uint(int64(18))%64) | v434<<(uint(int64(10))%64) | v438<<(uint(int64(26))%64) | v442<<(uint(int64(34))%64)
	goto L58
L64:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(1))), 0, 4)))
	v419 = int32(8)
	v427 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	v470 = base.I64_extend_i32_u(int32(base.Ui32((v413^base.I32_rotr(v413, int32(16)))&int32(-16711936))>>(uint(v419)%32))^base.I32_rotr(v413, v419))<<(uint(int64(10))%64) | v427<<(uint(int64(42))%64)
	goto L58
L65:
	;
	v376 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4))))
	v386 = int64(8)
	v397 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(4))), 0, 2))))
	v470 = (v376<<(uint(int64(40))%64)&int64(280375465082880) | v376<<(uint(int64(24))%64)&int64(1095216660480) | (v376<<(uint(v386)%64)&int64(4278190080) | int64(base.Ui64(v376)>>(uint(v386)%64))&int64(16711680) | (v397<<(uint(v386)%64)&int64(65280) | int64(base.Ui64(v397<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L58
L66:
	;
	v347 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4))))
	v354 = int64(16)
	v362 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 2))))
	v368 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 6, 1))))
	v470 = (v347<<(uint(int64(48))%64) | (v347<<(uint(int64(32))%64)&int64(280375465082880) | v347<<(uint(v354)%64)&int64(1095216660480)) | (v347&int64(4278190080) | v362<<(uint(v354)%64)&int64(16711680) | (v368 | v362&int64(65280)))) << (uint(int64(10)) % 64)
	goto L58
L67:
	;
	if base.F64_lt(v477, float64(0)) != 0 {
		v509 = v477
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v481 = v477
	goto L32
L69:
	;
	v486 = float64(0)
	goto L71
L70:
	;
	v486 = float64(1)
	goto L71
L71:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v489 = int32(1)
	if v52 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v494 = v489
	goto L74
L73:
	;
	v494 = (l6 ^ v489) & int32(255)
	goto L74
L74:
	;
	v509 = base.F64_div(base.F64_sub(base.F64_add(v481, base.F64_convert_i32_u(v162)), v486), base.F64_convert_i32_u(v488+v494))
	goto L1
}
func F__mi_test_if_changed(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4)))
	if v5 != v6 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 548, 4)))
		if v14 != v5 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 472, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 592, 4)))
			v21 = F_flush_key_blocks(m, v16, v17, v4+int32(480), int32(1))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 4)))
				v26 = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4))) = v26
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v28
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v30
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v32 | int32(4)
				v36 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v36
				return v36
			}
		} else {
			v26 = v5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v32 | int32(4)
			v36 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v36
			return v36
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
		if v8 != v9 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 548, 4)))
			if v14 != v5 {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 472, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 592, 4)))
				v21 = F_flush_key_blocks(m, v16, v17, v4+int32(480), int32(1))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 4)))
					v26 = v25
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4))) = v26
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v28
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v30
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v32 | int32(4)
					v36 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v36
					return v36
				}
			} else {
				v26 = v5
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4))) = v26
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v28
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v30
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v32 | int32(4)
				v36 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v36
				return v36
			}
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
			if v11 == v12 {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				return base.B2i32(v40&int32(142) != int32(2))
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 548, 4)))
				if v14 != v5 {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 472, 4)))
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 592, 4)))
					v21 = F_flush_key_blocks(m, v16, v17, v4+int32(480), int32(1))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 4)))
						v26 = v25
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4))) = v26
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v28
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v30
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v32 | int32(4)
						v36 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v36
						return v36
					}
				} else {
					v26 = v5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4))) = v26
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v28
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v30
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v32 | int32(4)
					v36 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v36
					return v36
				}
			}
		}
	}
}
func F_mi_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100858, 1))) = uint8(v9)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100808, 4))) = v11 | int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m, l0, int32(15999968), l1, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F_mi_rfirst(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v6 | int32(32)
	v10 = F_mi_rnext(m, l0, l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_mi_rprev(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v195 int64
	_ = v195
	var v202 int64
	_ = v202
	var v210 int64
	_ = v210
	var v216 int64
	_ = v216
	var v224 int64
	_ = v224
	var v234 int64
	_ = v234
	var v245 int64
	_ = v245
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v275 int64
	_ = v275
	var v279 int64
	_ = v279
	var v282 int64
	_ = v282
	var v286 int64
	_ = v286
	var v290 int64
	_ = v290
	var v294 int64
	_ = v294
	var v297 int64
	_ = v297
	var v301 int64
	_ = v301
	var v305 int64
	_ = v305
	var v308 int64
	_ = v308
	var v312 int64
	_ = v312
	var v315 int64
	_ = v315
	var v318 int64
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v330 int64
	_ = v330
	var v337 int64
	_ = v337
	var v345 int64
	_ = v345
	var v351 int64
	_ = v351
	var v359 int64
	_ = v359
	var v369 int64
	_ = v369
	var v380 int64
	_ = v380
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v410 int64
	_ = v410
	var v414 int64
	_ = v414
	var v417 int64
	_ = v417
	var v421 int64
	_ = v421
	var v425 int64
	_ = v425
	var v429 int64
	_ = v429
	var v432 int64
	_ = v432
	var v436 int64
	_ = v436
	var v440 int64
	_ = v440
	var v443 int64
	_ = v443
	var v447 int64
	_ = v447
	var v450 int64
	_ = v450
	var v453 int64
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v527 int32
	_ = v527
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v555 int64
	_ = v555
	var v556 int64
	_ = v556
	var v558 int64
	_ = v558
	var v560 int64
	_ = v560
	var v563 int64
	_ = v563
	var v565 int64
	_ = v565
	var v567 int64
	_ = v567
	var v569 int64
	_ = v569
	var v591 int64
	_ = v591
	var v600 int64
	_ = v600
	var v608 int64
	_ = v608
	var v614 int64
	_ = v614
	var v620 int64
	_ = v620
	var v630 int64
	_ = v630
	var v641 int64
	_ = v641
	var v653 int64
	_ = v653
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v671 int64
	_ = v671
	var v672 int64
	_ = v672
	var v676 int64
	_ = v676
	var v680 int64
	_ = v680
	var v684 int64
	_ = v684
	var v685 int64
	_ = v685
	var v689 int64
	_ = v689
	var v693 int64
	_ = v693
	var v694 int64
	_ = v694
	var v699 int64
	_ = v699
	var v700 int32
	_ = v700
	var v703 int64
	_ = v703
	var v705 int64
	_ = v705
	var v710 int32
	_ = v710
	var v712 int64
	_ = v712
	var v714 int32
	_ = v714
	var v716 int64
	_ = v716
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v741 int32
	_ = v741
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v769 int64
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v777 int64
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v799 int64
	_ = v799
	var v806 int32
	_ = v806
	var v812 int64
	_ = v812
	var v819 int32
	_ = v819
	var v820 int64
	_ = v820
	var v821 int32
	_ = v821
	var v822 int64
	_ = v822
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int64
	_ = v834
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int64
	_ = v838
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v846 int64
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v862 int32
	_ = v862
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v912 int32
	_ = v912
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int64
	_ = v948
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v957 int64
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = F__mi_check_index(m, l0, l2)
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
	if v17 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = m.G1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v29 != int64(-1) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	return v27
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v44 != int32(2) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v42 = int32(16)
	v43 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v35 = int32(16)
	v36 = v34 & v35
	v42 = v36 ^ v35
	v43 = int32(base.Ui32(v36) >> (uint(int32(4)) % 32))
	goto L7
L11:
	;
	v59 = F__mi_test_if_changed(m, l0)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L16
	}
L12:
	;
	v49 = F__mi_readinfo(m, l0, int32(0), int32(1))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v49 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v53 = m.G1
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(368))), 0, 4)))
	goto L15
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	return v57
L16:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 644, 1))))
	if v61 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 792, 4)))
	v65 = v62 + v17*int32(36)
	v68 = F___pthread_rwlock_tryrdlock(m, v65)
	mBase = m.M
	if v68 != int32(10) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	if v43 != 0 {
		goto L46
	} else {
		goto L47
	}
L20:
	;
	goto L19
L21:
	;
	goto L20
L22:
	;
	v73 = int32(-100)
	goto L23
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v75 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v88 = F___pthread_rwlock_tryrdlock(m, v65)
	mBase = m.M
	if v88 != int32(10) {
		goto L21
	} else {
		goto L31
	}
L25:
	;
	goto L24
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v78 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v79 = base.AtomicFence(m)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v80 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v83 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v84 = base.AtomicFence(m)
	v86 = v73 + int32(2)
	if v86 != 0 {
		v73 = v86
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	goto L32
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v95 = int32(2147483647)
	if v94&v95 != v95 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L21
L34:
	;
	v130 = F___pthread_rwlock_tryrdlock(m, v65)
	mBase = m.M
	if v130 == int32(10) {
		goto L32
	} else {
		goto L44
	}
L35:
	;
	goto L36
L36:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v106 = base.AtomicRmwCmpxchg32(m, v65, int32(4), v102, v102+int32(1))
	if v102 != v106 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v108 = int32(-1)
	v110 = base.AtomicRmwCmpxchg32(m, v65, int32(0), v94, v108)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v113 = F___timedwait(m, v65, v108)
	mBase = m.M
	goto L39
L38:
	;
	goto L37
L39:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v121 = base.AtomicRmwCmpxchg32(m, v65, int32(4), v117, v117-int32(1))
	if v117 != v121 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v113 == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v113 != int32(27) {
		goto L21
	} else {
		goto L43
	}
L43:
	;
	goto L34
L44:
	;
	goto L33
L45:
	;
	v796 = int32(1)
	if v795 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L46:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 420, 4)))
	v139 = v136 + v17*int32(68)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v17<<(uint(int32(3))%32))), 0, 8)))
	v145 = m.G0
	v147 = v145 - int32(16)
	m.G0 = v147
	if v144 == int64(-1) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 420, 4)))
	v760 = v757 + v17*int32(68)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v59 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L49:
	;
	m.G0 = v147 + int32(16)
	v795 = v741
	goto L45
L50:
	;
	v151 = m.G1
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(368))), 0, 4)))
	goto L53
L51:
	;
	goto L52
L52:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v162 = F__mi_fetch_keypage(m, l0, v139, v144, v160, int32(0))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L1
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(120)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v741 = int32(-1)
	goto L49
L54:
	;
	if v162 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	goto L58
L56:
	;
	goto L57
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v741 = int32(-1)
	goto L49
L58:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
	v180 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v185 = v179 | v180<<(uint(int32(8))%32)&int32(32512)
	v186 = v160 + v185
	if int32(0) <= v180 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L57
L60:
	;
	v719 = F__mi_fetch_keypage(m, l0, v139, v716, v160, int32(0))
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L1
	} else {
		goto L117
	}
L61:
	;
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 6, 1))))
	if v463&int32(40) == int32(0) {
		goto L86
	} else {
		goto L87
	}
L62:
	;
	v191 = v186 - int32(0)
	switch int32(-1) {
	case 0:
		goto L67
	case 1:
		goto L68
	case 2:
		goto L69
	case 3:
		goto L70
	case 4:
		goto L71
	case 5:
		goto L72
	case 6:
		goto L73
	default:
		v315 = int64(-1)
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 300, 4)))
	v326 = v186 - v324
	switch v324 - int32(1) {
	case 0:
		goto L77
	case 1:
		goto L78
	case 2:
		goto L79
	case 3:
		goto L80
	case 4:
		goto L81
	case 5:
		goto L82
	case 6:
		goto L83
	default:
		v450 = int64(-1)
		goto L76
	}
L65:
	;
	if v318 != int64(-1) {
		v716 = v318
		goto L60
	} else {
		goto L74
	}
L66:
	;
	v318 = v315
	goto L65
L67:
	;
	v312 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v315 = v312 << (uint(int64(10)) % 64)
	goto L66
L68:
	;
	v305 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v308 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1, 1))))
	v318 = v305<<(uint(int64(18))%64) | v308<<(uint(int64(10))%64)
	goto L65
L69:
	;
	v294 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1, 1))))
	v297 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 2, 1))))
	v301 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v318 = v294<<(uint(int64(18))%64) | v297<<(uint(int64(10))%64) | v301<<(uint(int64(26))%64)
	goto L65
L70:
	;
	v279 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 2, 1))))
	v282 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 3, 1))))
	v286 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1, 1))))
	v290 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v318 = v279<<(uint(int64(18))%64) | v282<<(uint(int64(10))%64) | v286<<(uint(int64(26))%64) | v290<<(uint(int64(34))%64)
	goto L65
L71:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(1))), 0, 4)))
	v267 = int32(8)
	v275 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v318 = base.I64_extend_i32_u(int32(base.Ui32((v261^base.I32_rotr(v261, int32(16)))&int32(-16711936))>>(uint(v267)%32))^base.I32_rotr(v261, v267))<<(uint(int64(10))%64) | v275<<(uint(int64(42))%64)
	goto L65
L72:
	;
	v224 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))))
	v234 = int64(8)
	v245 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(4))), 0, 2))))
	v318 = (v224<<(uint(int64(40))%64)&int64(280375465082880) | v224<<(uint(int64(24))%64)&int64(1095216660480) | (v224<<(uint(v234)%64)&int64(4278190080) | int64(base.Ui64(v224)>>(uint(v234)%64))&int64(16711680) | (v245<<(uint(v234)%64)&int64(65280) | int64(base.Ui64(v245<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L65
L73:
	;
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))))
	v202 = int64(16)
	v210 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 2))))
	v216 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 6, 1))))
	v318 = (v195<<(uint(int64(48))%64) | (v195<<(uint(int64(32))%64)&int64(280375465082880) | v195<<(uint(v202)%64)&int64(1095216660480)) | (v195&int64(4278190080) | v210<<(uint(v202)%64)&int64(16711680) | (v216 | v210&int64(65280)))) << (uint(int64(10)) % 64)
	goto L65
L74:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v460 = int32(0)
	v461 = int32(0)
	v462 = v322
	goto L61
L75:
	;
	if v453 != int64(-1) {
		v716 = v453
		goto L60
	} else {
		goto L84
	}
L76:
	;
	v453 = v450
	goto L75
L77:
	;
	v447 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v450 = v447 << (uint(int64(10)) % 64)
	goto L76
L78:
	;
	v440 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v443 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 1, 1))))
	v453 = v440<<(uint(int64(18))%64) | v443<<(uint(int64(10))%64)
	goto L75
L79:
	;
	v429 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 1, 1))))
	v432 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 2, 1))))
	v436 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v453 = v429<<(uint(int64(18))%64) | v432<<(uint(int64(10))%64) | v436<<(uint(int64(26))%64)
	goto L75
L80:
	;
	v414 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 2, 1))))
	v417 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 3, 1))))
	v421 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 1, 1))))
	v425 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v453 = v414<<(uint(int64(18))%64) | v417<<(uint(int64(10))%64) | v421<<(uint(int64(26))%64) | v425<<(uint(int64(34))%64)
	goto L75
L81:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+int32(1))), 0, 4)))
	v402 = int32(8)
	v410 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v453 = base.I64_extend_i32_u(int32(base.Ui32((v396^base.I32_rotr(v396, int32(16)))&int32(-16711936))>>(uint(v402)%32))^base.I32_rotr(v396, v402))<<(uint(int64(10))%64) | v410<<(uint(int64(42))%64)
	goto L75
L82:
	;
	v359 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))))
	v369 = int64(8)
	v380 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+int32(4))), 0, 2))))
	v453 = (v359<<(uint(int64(40))%64)&int64(280375465082880) | v359<<(uint(int64(24))%64)&int64(1095216660480) | (v359<<(uint(v369)%64)&int64(4278190080) | int64(base.Ui64(v359)>>(uint(v369)%64))&int64(16711680) | (v380<<(uint(v369)%64)&int64(65280) | int64(base.Ui64(v380<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L75
L83:
	;
	v330 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))))
	v337 = int64(16)
	v345 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 2))))
	v351 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 6, 1))))
	v453 = (v330<<(uint(int64(48))%64) | (v330<<(uint(int64(32))%64)&int64(280375465082880) | v330<<(uint(v337)%64)&int64(1095216660480)) | (v330&int64(4278190080) | v345<<(uint(v337)%64)&int64(16711680) | (v351 | v345&int64(65280)))) << (uint(int64(10)) % 64)
	goto L75
L84:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 300, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v460 = v457
	v461 = v324
	v462 = v458
	goto L61
L85:
	;
	if v527 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L86:
	;
	v468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v468
	v470 = v468 + v460
	v471 = v186 - v470
	if v185-v470 <= int32(0) {
		v527 = v471
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v482 = v160 + v460 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = v482
	v484 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))) = uint8(v484)
	if base.Ui32(v186) <= base.Ui32(v482) {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 14, 2))))
	v476 = v460 + v475
	if v476 == int32(0) {
		v527 = v471
		goto L85
	} else {
		goto L90
	}
L90:
	;
	base.MemoryCopy(m, v462, v471, v476)
	v527 = v471
	goto L85
L91:
	;
	v527 = v482
	goto L85
L92:
	;
	goto L93
L93:
	;
	v489 = v482
	goto L94
L94:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 48, 4)))
	v505 = m.T0[v504].(func(*base.Module, int32, int32, int32, int32) int32)(m, v139, v460, v147+int32(12), v462)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L1
	} else {
		goto L97
	}
L95:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 464, 4)))
	F_mi_report_error(m, int32(126), v514)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L1
	} else {
		goto L100
	}
L96:
	;
	goto L95
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v505
	if v505 == int32(0) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4)))
	if base.Ui32(v510) < base.Ui32(v186) {
		v489 = v510
		goto L94
	} else {
		goto L99
	}
L99:
	;
	v527 = v489
	goto L85
L100:
	;
	v517 = m.G1
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517+int32(368))), 0, 4)))
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = int32(126)
	v741 = int32(-1)
	goto L49
L102:
	;
	v741 = int32(-1)
	goto L49
L103:
	;
	goto L104
L104:
	;
	v542 = int32(0)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 576, 4)))
	v552 = v544 + v545 - (v542 + v550)
	switch v550 - int32(2) {
	case 0:
		goto L107
	case 1:
		goto L108
	case 2:
		goto L109
	case 3:
		goto L110
	case 4:
		goto L111
	case 5:
		goto L112
	case 6:
		goto L113
	default:
		v699 = int64(0)
		goto L106
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v186
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v705
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v461
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v186
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v710
	v712 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v712
	v714 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 2))) = uint16(v714)
	v741 = v542
	goto L49
L106:
	;
	v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 560, 1))))
	if v700&int32(5) != 0 {
		goto L114
	} else {
		goto L115
	}
L107:
	;
	v693 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 1, 1))))
	v694 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 1))))
	v699 = v693 | v694<<(uint(int64(8))%64)
	goto L106
L108:
	;
	v684 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 2, 1))))
	v685 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 1, 1))))
	v689 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 1))))
	v699 = v684 | v685<<(uint(int64(8))%64) | v689<<(uint(int64(16))%64)
	goto L106
L109:
	;
	v671 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 3, 1))))
	v672 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 2, 1))))
	v676 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 1, 1))))
	v680 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 1))))
	v699 = v671 | v672<<(uint(int64(8))%64) | v676<<(uint(int64(16))%64) | v680<<(uint(int64(24))%64)
	goto L106
L110:
	;
	v653 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 1))))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+int32(1))), 0, 4)))
	v664 = int32(8)
	v699 = v653<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v658^base.I32_rotr(v658, int32(16)))&int32(-16711936))>>(uint(v664)%32))^base.I32_rotr(v658, v664))
	goto L106
L111:
	;
	v620 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4))))
	v630 = int64(8)
	v641 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+int32(4))), 0, 2))))
	v699 = v620<<(uint(int64(40))%64)&int64(280375465082880) | v620<<(uint(int64(24))%64)&int64(1095216660480) | (v620<<(uint(v630)%64)&int64(4278190080) | int64(base.Ui64(v620)>>(uint(v630)%64))&int64(16711680) | (v641<<(uint(v630)%64)&int64(65280) | int64(base.Ui64(v641<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L106
L112:
	;
	v591 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4))))
	v600 = int64(16)
	v608 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 4, 2))))
	v614 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 6, 1))))
	v699 = v591<<(uint(int64(48))%64)&int64(71776119061217280) | (v591<<(uint(int64(32))%64)&int64(280375465082880) | v591<<(uint(v600)%64)&int64(1095216660480)) | (v591&int64(4278190080) | v608<<(uint(v600)%64)&int64(16711680) | (v614 | v608&int64(65280)))
	goto L106
L113:
	;
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 8)))
	v556 = int64(56)
	v558 = int64(65280)
	v560 = int64(40)
	v563 = int64(16711680)
	v565 = int64(24)
	v567 = int64(4278190080)
	v569 = int64(8)
	v699 = v555<<(uint(v556)%64) | v555&v558<<(uint(v560)%64) | (v555&v563<<(uint(v565)%64) | v555&v567<<(uint(v569)%64)) | (int64(base.Ui64(v555)>>(uint(v569)%64))&v567 | int64(base.Ui64(v555)>>(uint(v565)%64))&v563 | (int64(base.Ui64(v555)>>(uint(v560)%64))&v558 | int64(base.Ui64(v555)>>(uint(v556)%64))))
	goto L106
L114:
	;
	v705 = v699
	goto L116
L115:
	;
	v703 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 272, 4))))
	v705 = v699 * v703
	goto L116
L116:
	;
	goto L105
L117:
	;
	if v719 != 0 {
		goto L58
	} else {
		goto L118
	}
L118:
	;
	goto L59
L119:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v769 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765+v17<<(uint(int32(3))%32))), 0, 8)))
	v770 = F__mi_search_next(m, l0, v760, v761, v764, v42, v769)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L1
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v777 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773+v17<<(uint(int32(3))%32))), 0, 8)))
	v778 = F__mi_search(m, l0, v760, v761, int32(2416), v42, v777)
	mBase = m.M
	v779 = m.ExcPending
	if v779 != 0 {
		goto L1
	} else {
		goto L123
	}
L122:
	;
	v795 = v770
	goto L45
L123:
	;
	v795 = v778
	goto L45
L124:
	;
	v799 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8)))
	v806 = v796
	v812 = v799
	goto L128
L125:
	;
	v862 = v796
	goto L126
L126:
	;
	v875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 644, 1))))
	if v875 != 0 {
		goto L148
	} else {
		goto L149
	}
L127:
	;
	v862 = v854 | base.B2i32(v853 != int32(1))
	goto L126
L128:
	;
	v819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 644, 1))))
	if v819 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	v853 = v833
	v854 = int32(1)
	goto L127
L130:
	;
	v834 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8)))
	if v812 != v834 {
		goto L141
	} else {
		goto L142
	}
L131:
	;
	v820 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v822 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 40, 8)))
	if base.Ui64(v822) <= base.Ui64(v820) {
		v833 = v806
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))))
	if v825 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	goto L133
L135:
	;
	v829 = int32(0)
	v830 = F_mi_check_index_tuple_real(m, l0, v17, l1)
	mBase = m.M
	v831 = m.ExcPending
	if v831 != 0 {
		goto L1
	} else {
		goto L138
	}
L136:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v826 != 0 {
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v853 = int32(1)
	v854 = int32(0)
	goto L127
L138:
	;
	if v830 != 0 {
		v853 = v830
		v854 = v829
		goto L127
	} else {
		goto L139
	}
L139:
	;
	v833 = v829
	goto L130
L140:
	;
	goto L129
L141:
	;
	v836 = F_mi_yield_and_check_if_killed(m, l0, v17)
	mBase = m.M
	v837 = m.ExcPending
	if v837 != 0 {
		goto L1
	} else {
		goto L144
	}
L142:
	;
	v838 = v812
	goto L143
L143:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 420, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v846 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844+v17<<(uint(int32(3))%32))), 0, 8)))
	v847 = F__mi_search_next(m, l0, v839+v17*int32(68), v841, v842, int32(16), v846)
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L1
	} else {
		goto L146
	}
L144:
	;
	if v836 != 0 {
		goto L140
	} else {
		goto L145
	}
L145:
	;
	v838 = v834
	goto L143
L146:
	;
	if v847 == int32(0) {
		v806 = v833
		v812 = v838
		goto L128
	} else {
		goto L147
	}
L147:
	;
	goto L140
L148:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 792, 4)))
	v879 = v876 + v17*int32(36)
	goto L152
L149:
	;
	goto L150
L150:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v912&int32(1025) | int32(32)
	if v862 != 0 {
		goto L165
	} else {
		goto L166
	}
L151:
	;
	goto L150
L152:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 4, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 0, 4)))
	v891 = int32(1)
	v895 = v890 & int32(2147483647)
	if v895 != v891 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	if v902 != 0 {
		goto L161
	} else {
		goto L162
	}
L154:
	;
	v898 = v890 - v891
	goto L156
L155:
	;
	v898 = int32(0)
	goto L156
L156:
	;
	if v895 != int32(2147483647) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v902 = v898
	goto L159
L158:
	;
	v902 = int32(0)
	goto L159
L159:
	;
	v904 = base.AtomicRmwCmpxchg32(m, v879, int32(0), v890, v902)
	if v904 != v890 {
		goto L152
	} else {
		goto L160
	}
L160:
	;
	goto L153
L161:
	;
	goto L151
L162:
	;
	v906 = int32(0)
	if base.B2i32(v889 == v906)&base.B2i32(v906 <= v890) != 0 {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	F___wasilibc_futex_wake_wasix(m, v879, v895)
	mBase = m.M
	goto L161
L164:
	;
	v968 = m.G1
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968+int32(368))), 0, 4)))
	goto L187
L165:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 620, 4)))
	if v919 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	if l1 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L168:
	;
	v923 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v924 = m.ExcPending
	if v924 != 0 {
		goto L1
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	v925 = m.G1
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925+int32(368))), 0, 4)))
	goto L172
L171:
	;
	goto L170
L172:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 0, 4)))
	if v929 != int32(120) {
		goto L164
	} else {
		goto L173
	}
L173:
	;
	v932 = m.G1
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932+int32(368))), 0, 4)))
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 0, 4))) = int32(137)
	goto L164
L175:
	;
	return v966
L176:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940)), 620, 4)))
	if v941 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	v957 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v959 = m.T0[v958].(func(*base.Module, int32, int64, int32) int32)(m, l0, v957, l1)
	mBase = m.M
	v960 = m.ExcPending
	if v960 != 0 {
		goto L1
	} else {
		goto L185
	}
L179:
	;
	v945 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L1
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	v948 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v948 != int64(-1) {
		v966 = int32(0)
		goto L175
	} else {
		goto L183
	}
L182:
	;
	goto L181
L183:
	;
	v951 = m.G1
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951+int32(368))), 0, 4)))
	goto L184
L184:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 4)))
	return v955
L185:
	;
	if v959 != 0 {
		goto L164
	} else {
		goto L186
	}
L186:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v961 | int32(2)
	v966 = int32(0)
	goto L175
L187:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 0, 4)))
	return v972
}
func F_mi_write(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v143 int64
	_ = v143
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v350 int32
	_ = v350
	var v352 int64
	_ = v352
	var v353 int64
	_ = v353
	var v358 int32
	_ = v358
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int64
	_ = v410
	var v411 int64
	_ = v411
	var v412 int64
	_ = v412
	var v413 int64
	_ = v413
	var v414 int64
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v427 int64
	_ = v427
	var v430 int64
	_ = v430
	var v434 float32
	_ = v434
	var v435 float32
	_ = v435
	var v438 float32
	_ = v438
	var v440 float64
	_ = v440
	var v441 float64
	_ = v441
	var v444 float64
	_ = v444
	var v446 int64
	_ = v446
	var v447 int64
	_ = v447
	var v448 int64
	_ = v448
	var v449 int64
	_ = v449
	var v450 int64
	_ = v450
	var v453 int64
	_ = v453
	var v454 int64
	_ = v454
	var v458 int64
	_ = v458
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int64
	_ = v478
	var v479 int64
	_ = v479
	var v480 int64
	_ = v480
	var v481 int64
	_ = v481
	var v482 int64
	_ = v482
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v495 int64
	_ = v495
	var v498 int64
	_ = v498
	var v502 float32
	_ = v502
	var v503 float32
	_ = v503
	var v506 float32
	_ = v506
	var v508 float64
	_ = v508
	var v509 float64
	_ = v509
	var v512 float64
	_ = v512
	var v514 int64
	_ = v514
	var v515 int64
	_ = v515
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v518 int64
	_ = v518
	var v521 int64
	_ = v521
	var v522 int64
	_ = v522
	var v526 int64
	_ = v526
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int64
	_ = v533
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v668 int32
	_ = v668
	var v676 int32
	_ = v676
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v694 int64
	_ = v694
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v762 int32
	_ = v762
	var v771 int32
	_ = v771
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v967 int32
	_ = v967
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1018 int32
	_ = v1018
	v3 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 562, 1))))
	if v16&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(368))), 0, 4)))
	goto L4
L2:
	;
	goto L3
L3:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 644, 1))))
	v28 = int32(1)
	v30 = F__mi_readinfo(m, l0, v28, v28)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v23 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v23
	return v23
L5:
	;
	return int32(0)
L6:
	;
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v34 = m.G1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(368))), 0, 4)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 8)))
	if v40 != int64(-1) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	return v38
L11:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 256, 8)))
	if v49 != int64(1) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))))
	if v43 == int32(0) {
		v48 = v40
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 8)))
	v48 = v47
	goto L11
L15:
	;
	goto L14
L16:
	;
	return v1018
L17:
	;
	v990 = m.G1
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990+int32(368))), 0, 4)))
	goto L310
L18:
	;
	v971 = m.G1
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971+int32(368))), 0, 4)))
	goto L309
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 8)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 240, 8)))
	if base.Ui64(v62) <= base.Ui64(v61) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 8)))
	if v52 != int64(1) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
	if v56 != int64(1) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v967 = int32(135)
	goto L18
L23:
	;
	v967 = int32(136)
	goto L18
L24:
	;
	goto L25
L25:
	;
	v65 = F__mi_mark_file_changed(m, l0)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	if v65 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 19, 1))))
	if v67 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v72 = int32(2)
	v73 = v3
	v74 = v67
	goto L31
L29:
	;
	goto L30
L30:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 304, 4)))
	if v122 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L31:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 8)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 424, 4)))
	v85 = v84 + v72
	v86 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if base.I32_wrap_i64(int64(base.Ui64(v83)>>(uint(v86)%64))&int64(1)) != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	v92 = v85 - int32(2)
	v93 = F_mi_unique_hash(m, v92, l1)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L5
	} else {
		goto L36
	}
L34:
	;
	v99 = v74
	goto L35
L35:
	;
	v103 = v73 + int32(1)
	if base.Ui32(v103) < base.Ui32(v99&int32(255)) {
		v72 = v72 + int32(12)
		v73 = v103
		v74 = v99
		goto L31
	} else {
		goto L39
	}
L36:
	;
	v96 = F_mi_check_unique(m, l0, v92, l1, v93, int64(-1))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	if v96 != 0 {
		goto L17
	} else {
		goto L38
	}
L38:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 19, 1))))
	v99 = v98
	goto L35
L39:
	;
	goto L32
L40:
	;
	v577 = m.G1
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577+int32(368))), 0, 4)))
	goto L194
L41:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 520, 4)))
	if v369 != 0 {
		goto L123
	} else {
		goto L124
	}
L42:
	;
	v358 = int32(0)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v127 = int32(0)
	v132 = v127
	v134 = v127
	v135 = int32(24)
	v139 = v3
	v142 = int64(0)
	goto L45
L45:
	;
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 8)))
	if int64(base.Ui64(v143)>>(uint(v142)%64))&int64(1) == int64(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v358 = v350
	goto L41
L47:
	;
	v350 = v132 + int32(1)
	v352 = v142 + int64(1)
	v353 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 304, 4))))
	if base.Ui64(v352) < base.Ui64(v353) {
		v132 = v350
		v134 = v134 + int32(340)
		v135 = v135 + int32(68)
		v139 = v139 + int32(36)
		v142 = v352
		goto L45
	} else {
		goto L122
	}
L48:
	;
	if v27 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 420, 4)))
	v242 = v239 + v238*int32(68)
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 8, 1))))
	if v243 == int32(4) {
		goto L85
	} else {
		goto L86
	}
L50:
	;
	v236 = int32(0)
	v238 = base.I32_wrap_i64(v142)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v153 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v153)), 0, 4)))
	if v156 != 0 {
		v236 = int32(0)
		v238 = v132
		goto L49
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 4)))
	v159 = v158 + v139
	v162 = F___pthread_rwlock_trywrlock(m, v159)
	mBase = m.M
	if v162 != int32(10) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L55
L57:
	;
	v228 = int32(1)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 420, 4)))
	v230 = v229 + v135
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = v231 + v228
	v236 = v228
	v238 = v132
	goto L49
L58:
	;
	goto L57
L59:
	;
	v167 = int32(-100)
	goto L60
L60:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v169 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v182 = F___pthread_rwlock_trywrlock(m, v159)
	mBase = m.M
	if v182 != int32(10) {
		goto L58
	} else {
		goto L68
	}
L62:
	;
	goto L61
L63:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	if v172 != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v173 = base.AtomicFence(m)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v174 == int32(0) {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	if v177 != 0 {
		goto L62
	} else {
		goto L66
	}
L66:
	;
	v178 = base.AtomicFence(m)
	v180 = v167 + int32(2)
	if v180 != 0 {
		v167 = v180
		goto L60
	} else {
		goto L67
	}
L67:
	;
	goto L62
L68:
	;
	goto L69
L69:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v188 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L58
L71:
	;
	v222 = F___pthread_rwlock_trywrlock(m, v159)
	mBase = m.M
	if v222 == int32(10) {
		goto L69
	} else {
		goto L81
	}
L72:
	;
	goto L73
L73:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v198 = base.AtomicRmwCmpxchg32(m, v159, int32(4), v194, v194+int32(1))
	if v194 != v198 {
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v201 = v188 | int32(-2147483648)
	v203 = base.AtomicRmwCmpxchg32(m, v159, int32(0), v188, v201)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	v205 = F___timedwait(m, v159, v201)
	mBase = m.M
	goto L76
L75:
	;
	goto L74
L76:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v213 = base.AtomicRmwCmpxchg32(m, v159, int32(4), v209, v209-int32(1))
	if v209 != v213 {
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v205 == int32(0) {
		goto L71
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	if v205 != int32(27) {
		goto L58
	} else {
		goto L80
	}
L80:
	;
	goto L71
L81:
	;
	goto L70
L82:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v298 & int32(-4097)
	if v236 == int32(0) {
		goto L47
	} else {
		goto L108
	}
L83:
	;
	v566 = v238
	goto L40
L84:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 4)))
	v263 = v260 + v238*int32(36)
	goto L96
L85:
	;
	v246 = F__mi_ft_add(m, l0, v238, v121, l1, v48)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L5
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 60, 4)))
	v251 = F__mi_make_key(m, l0, v238, v121, l1, v48)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L5
	} else {
		goto L91
	}
L88:
	;
	if v246 == int32(0) {
		goto L82
	} else {
		goto L89
	}
L89:
	;
	if v236 != 0 {
		goto L84
	} else {
		goto L90
	}
L90:
	;
	goto L83
L91:
	;
	v253 = m.T0[v250].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v238, v121, v251)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L5
	} else {
		goto L92
	}
L92:
	;
	if v253 == int32(0) {
		goto L82
	} else {
		goto L93
	}
L93:
	;
	if v236 == int32(0) {
		goto L83
	} else {
		goto L94
	}
L94:
	;
	goto L84
L95:
	;
	goto L83
L96:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v275 = int32(1)
	v279 = v274 & int32(2147483647)
	if v279 != v275 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v286 != 0 {
		goto L105
	} else {
		goto L106
	}
L98:
	;
	v282 = v274 - v275
	goto L100
L99:
	;
	v282 = int32(0)
	goto L100
L100:
	;
	if v279 != int32(2147483647) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v286 = v282
	goto L103
L102:
	;
	v286 = int32(0)
	goto L103
L103:
	;
	v288 = base.AtomicRmwCmpxchg32(m, v263, int32(0), v274, v286)
	if v288 != v274 {
		goto L96
	} else {
		goto L104
	}
L104:
	;
	goto L97
L105:
	;
	goto L95
L106:
	;
	v290 = int32(0)
	if base.B2i32(v273 == v290)&base.B2i32(v290 <= v274) != 0 {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	F___wasilibc_futex_wake_wasix(m, v263, v279)
	mBase = m.M
	goto L105
L108:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 4)))
	v307 = v304 + v238*int32(36)
	goto L110
L109:
	;
	goto L47
L110:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v319 = int32(1)
	v323 = v318 & int32(2147483647)
	if v323 != v319 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v330 != 0 {
		goto L119
	} else {
		goto L120
	}
L112:
	;
	v326 = v318 - v319
	goto L114
L113:
	;
	v326 = int32(0)
	goto L114
L114:
	;
	if v323 != int32(2147483647) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v330 = v326
	goto L117
L116:
	;
	v330 = int32(0)
	goto L117
L117:
	;
	v332 = base.AtomicRmwCmpxchg32(m, v307, int32(0), v318, v330)
	if v332 != v318 {
		goto L110
	} else {
		goto L118
	}
L118:
	;
	goto L111
L119:
	;
	goto L109
L120:
	;
	v334 = int32(0)
	if base.B2i32(v317 == v334)&base.B2i32(v334 <= v318) != 0 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	F___wasilibc_futex_wake_wasix(m, v307, v323)
	mBase = m.M
	goto L119
L122:
	;
	goto L46
L123:
	;
	v370 = m.T0[v369].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L5
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v373&int32(32) == int32(0) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v370
	goto L125
L127:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 500, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L5
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4)))
	if v387 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	if v379 != 0 {
		v566 = v358
		goto L40
	} else {
		goto L131
	}
L131:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 48, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 48, 4))) = v382 + v383
	goto L129
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = int32(1031)
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 8))) = v533 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v48
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
	if int32(0) <= v539 {
		goto L183
	} else {
		goto L184
	}
L133:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 96, 8)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 420, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 308, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+v398*int32(68)-int32(36))), 0, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4)))
	v406 = l1 + v405
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 20, 1))))
	switch v407 - int32(2) {
	case 0:
		goto L148
	case 1:
		goto L147
	case 2:
		goto L145
	case 3:
		goto L141
	case 4:
		goto L140
	default:
		v454 = int64(0)
		goto L135
	case 6:
		goto L146
	case 7:
		goto L144
	case 8:
		goto L139
	case 9:
		goto L138
	case 10:
		goto L143
	case 11:
		goto L142
	case 12:
		goto L137
	}
L134:
	;
	if base.Ui64(v458) <= base.Ui64(v391) {
		goto L132
	} else {
		goto L158
	}
L135:
	;
	v458 = v454
	goto L134
L136:
	;
	v450 = int64(0)
	if v450 < v449 {
		goto L155
	} else {
		goto L156
	}
L137:
	;
	v448 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	v449 = v448
	goto L136
L138:
	;
	v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 8)))
	v458 = v447
	goto L134
L139:
	;
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 8)))
	v449 = v446
	goto L136
L140:
	;
	v440 = float64(0)
	v441 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 8)))
	if base.F64_le(v441, v440) != 0 {
		goto L152
	} else {
		goto L153
	}
L141:
	;
	v434 = float32(0)
	v435 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	if base.F32_le(v435, v434) != 0 {
		goto L149
	} else {
		goto L150
	}
L142:
	;
	v427 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 2))))
	v430 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+int32(2))), 0, 1))))
	v458 = v427 | v430<<(uint(int64(16))%64)
	goto L134
L143:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+int32(2))), 0, 1))))
	v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 2))))
	v421 = int32(8)
	v449 = base.I64_extend_i32_s((v417<<(uint(int32(24))%32) | v420<<(uint(v421)%32)) >> (uint(v421) % 32))
	goto L136
L144:
	;
	v414 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4))))
	v458 = v414
	goto L134
L145:
	;
	v413 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4))))
	v449 = v413
	goto L136
L146:
	;
	v412 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 2))))
	v458 = v412
	goto L134
L147:
	;
	v411 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 2))))
	v449 = v411
	goto L136
L148:
	;
	v410 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	v458 = v410
	goto L134
L149:
	;
	v438 = v434
	goto L151
L150:
	;
	v438 = v435
	goto L151
L151:
	;
	v458 = base.I64_trunc_sat_f32_u(v438)
	goto L134
L152:
	;
	v444 = v440
	goto L154
L153:
	;
	v444 = v441
	goto L154
L154:
	;
	v458 = base.I64_trunc_sat_f64_u(v444)
	goto L134
L155:
	;
	v453 = v449
	goto L157
L156:
	;
	v453 = v450
	goto L157
L157:
	;
	v454 = v453
	goto L135
L158:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 420, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 308, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465+v466*int32(68)-int32(36))), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
	v474 = l1 + v473
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 20, 1))))
	switch v475 - int32(2) {
	case 0:
		goto L173
	case 1:
		goto L172
	case 2:
		goto L170
	case 3:
		goto L166
	case 4:
		goto L165
	default:
		v522 = int64(0)
		goto L160
	case 6:
		goto L171
	case 7:
		goto L169
	case 8:
		goto L164
	case 9:
		goto L163
	case 10:
		goto L168
	case 11:
		goto L167
	case 12:
		goto L162
	}
L159:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 96, 8))) = v526
	goto L132
L160:
	;
	v526 = v522
	goto L159
L161:
	;
	v518 = int64(0)
	if v518 < v517 {
		goto L180
	} else {
		goto L181
	}
L162:
	;
	v516 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 1))))
	v517 = v516
	goto L161
L163:
	;
	v515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 8)))
	v526 = v515
	goto L159
L164:
	;
	v514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 8)))
	v517 = v514
	goto L161
L165:
	;
	v508 = float64(0)
	v509 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 8)))
	if base.F64_le(v509, v508) != 0 {
		goto L177
	} else {
		goto L178
	}
L166:
	;
	v502 = float32(0)
	v503 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	if base.F32_le(v503, v502) != 0 {
		goto L174
	} else {
		goto L175
	}
L167:
	;
	v495 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 2))))
	v498 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(2))), 0, 1))))
	v526 = v495 | v498<<(uint(int64(16))%64)
	goto L159
L168:
	;
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(2))), 0, 1))))
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 2))))
	v489 = int32(8)
	v517 = base.I64_extend_i32_s((v485<<(uint(int32(24))%32) | v488<<(uint(v489)%32)) >> (uint(v489) % 32))
	goto L161
L169:
	;
	v482 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4))))
	v526 = v482
	goto L159
L170:
	;
	v481 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4))))
	v517 = v481
	goto L161
L171:
	;
	v480 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 2))))
	v526 = v480
	goto L159
L172:
	;
	v479 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 2))))
	v517 = v479
	goto L161
L173:
	;
	v478 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 1))))
	v526 = v478
	goto L159
L174:
	;
	v506 = v502
	goto L176
L175:
	;
	v506 = v503
	goto L176
L176:
	;
	v526 = base.I64_trunc_sat_f32_u(v506)
	goto L159
L177:
	;
	v512 = v508
	goto L179
L178:
	;
	v512 = v509
	goto L179
L179:
	;
	v526 = base.I64_trunc_sat_f64_u(v512)
	goto L159
L180:
	;
	v521 = v517
	goto L182
L181:
	;
	v521 = v518
	goto L182
L182:
	;
	v522 = v521
	goto L160
L183:
	;
	F__myisam_log_record(m, int32(1), l0, l1, v48, int32(0))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L5
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v547 = F__mi_writeinfo(m, l0, int32(1))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L5
	} else {
		goto L187
	}
L186:
	;
	goto L185
L187:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v549 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	m.T0[v549].(func(*base.Module, int32))(m, v550)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L5
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v555 = int32(0)
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 636, 1))))
	if v556 == v555 {
		v1018 = v555
		goto L16
	} else {
		goto L192
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = int32(0)
	goto L190
L192:
	;
	F_mi_update_status(m, l0)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L5
	} else {
		goto L193
	}
L193:
	;
	return int32(0)
L194:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4)))
	v582 = m.G1
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582+int32(368))), 0, 4)))
	goto L198
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = int32(1029)
	v967 = v581
	goto L18
L196:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 464, 4)))
	F_mi_report_error(m, int32(126), v929)
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L5
	} else {
		goto L307
	}
L197:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v610 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L198:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	if v586 == int32(121) {
		goto L197
	} else {
		goto L199
	}
L199:
	;
	v589 = m.G1
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589+int32(368))), 0, 4)))
	goto L200
L200:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	if v593 == int32(135) {
		goto L197
	} else {
		goto L201
	}
L201:
	;
	v596 = m.G1
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596+int32(368))), 0, 4)))
	goto L202
L202:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 4)))
	if v600 == int32(158) {
		goto L197
	} else {
		goto L203
	}
L203:
	;
	v603 = m.G1
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603+int32(368))), 0, 4)))
	goto L204
L204:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	if v607 != int32(128) {
		goto L196
	} else {
		goto L205
	}
L205:
	;
	goto L197
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = v566
	if v566 == int32(0) {
		goto L195
	} else {
		goto L216
	}
L207:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 304, 4)))
	if v613 == int32(0) {
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v616 = int32(0)
	v622 = v616
	v623 = v616
	v625 = v613
	goto L209
L209:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v632 == int32(0) {
		v643 = v625
		goto L211
	} else {
		goto L212
	}
L210:
	;
	goto L206
L211:
	;
	v647 = v623 + int32(1)
	if base.Ui32(v647) < base.Ui32(v643) {
		v622 = v622 + int32(340)
		v623 = v647
		v625 = v643
		goto L209
	} else {
		goto L215
	}
L212:
	;
	v635 = v622 + v632
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 4)))
	if v636 == int32(0) {
		v643 = v625
		goto L211
	} else {
		goto L213
	}
L213:
	;
	F_reset_tree(m, v635)
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L5
	} else {
		goto L214
	}
L214:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 304, 4)))
	v643 = v641
	goto L211
L215:
	;
	goto L210
L216:
	;
	v668 = int32(340)
	v676 = int32(36)
	v683 = v566*v676 - v676
	v684 = v566 - int32(1)
	v685 = v566*int32(68) - int32(4)
	v686 = v566*v668 - v668
	goto L217
L217:
	;
	v694 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 8)))
	if int64(base.Ui64(v694)>>(uint(base.I64_extend_i32_u(v684))%64))&int64(1) == int64(0) {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 4)))
	v894 = v893 + v683
	goto L295
L219:
	;
	goto L218
L220:
	;
	if v684 == int32(0) {
		goto L195
	} else {
		goto L293
	}
L221:
	;
	v701 = int32(0)
	if v27 == v701 {
		v779 = v701
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 420, 4)))
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v685-int32(56))), 0, 1))))
	if v784 == int32(4) {
		goto L255
	} else {
		goto L256
	}
L223:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v704 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686+v704)), 0, 4)))
	if v706 != 0 {
		v779 = v701
		goto L222
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 4)))
	v708 = v707 + v683
	v711 = F___pthread_rwlock_trywrlock(m, v708)
	mBase = m.M
	if v711 != int32(10) {
		goto L229
	} else {
		goto L230
	}
L227:
	;
	goto L226
L228:
	;
	v779 = int32(1)
	goto L222
L229:
	;
	goto L228
L230:
	;
	v716 = int32(-100)
	goto L231
L231:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	if v718 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	v731 = F___pthread_rwlock_trywrlock(m, v708)
	mBase = m.M
	if v731 != int32(10) {
		goto L229
	} else {
		goto L239
	}
L233:
	;
	goto L232
L234:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	if v721 != 0 {
		goto L233
	} else {
		goto L235
	}
L235:
	;
	v722 = base.AtomicFence(m)
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	if v723 == int32(0) {
		goto L233
	} else {
		goto L236
	}
L236:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	if v726 != 0 {
		goto L233
	} else {
		goto L237
	}
L237:
	;
	v727 = base.AtomicFence(m)
	v729 = v716 + int32(2)
	if v729 != 0 {
		v716 = v729
		goto L231
	} else {
		goto L238
	}
L238:
	;
	goto L233
L239:
	;
	goto L240
L240:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	if v737 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	goto L229
L242:
	;
	v771 = F___pthread_rwlock_trywrlock(m, v708)
	mBase = m.M
	if v771 == int32(10) {
		goto L240
	} else {
		goto L252
	}
L243:
	;
	goto L244
L244:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	v747 = base.AtomicRmwCmpxchg32(m, v708, int32(4), v743, v743+int32(1))
	if v743 != v747 {
		goto L244
	} else {
		goto L246
	}
L245:
	;
	v750 = v737 | int32(-2147483648)
	v752 = base.AtomicRmwCmpxchg32(m, v708, int32(0), v737, v750)
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 8, 4)))
	v754 = F___timedwait(m, v708, v750)
	mBase = m.M
	goto L247
L246:
	;
	goto L245
L247:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	v762 = base.AtomicRmwCmpxchg32(m, v708, int32(4), v758, v758-int32(1))
	if v758 != v762 {
		goto L247
	} else {
		goto L249
	}
L248:
	;
	if v754 == int32(0) {
		goto L242
	} else {
		goto L250
	}
L249:
	;
	goto L248
L250:
	;
	if v754 != int32(27) {
		goto L229
	} else {
		goto L251
	}
L251:
	;
	goto L242
L252:
	;
	goto L241
L253:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 4)))
	v848 = v847 + v683
	goto L281
L254:
	;
	if v779 == int32(0) {
		goto L220
	} else {
		goto L279
	}
L255:
	;
	v787 = F__mi_ft_del(m, l0, v684, v121, l1, v48)
	mBase = m.M
	v788 = m.ExcPending
	if v788 != 0 {
		goto L5
	} else {
		goto L258
	}
L256:
	;
	goto L257
L257:
	;
	v827 = F__mi_make_key(m, l0, v684, v121, l1, v48)
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L5
	} else {
		goto L274
	}
L258:
	;
	if v787 == int32(0) {
		goto L254
	} else {
		goto L259
	}
L259:
	;
	if v779 == int32(0) {
		goto L195
	} else {
		goto L260
	}
L260:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 4)))
	v794 = v793 + v683
	goto L262
L261:
	;
	goto L195
L262:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 4, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	v806 = int32(1)
	v810 = v805 & int32(2147483647)
	if v810 != v806 {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	if v817 != 0 {
		goto L271
	} else {
		goto L272
	}
L264:
	;
	v813 = v805 - v806
	goto L266
L265:
	;
	v813 = int32(0)
	goto L266
L266:
	;
	if v810 != int32(2147483647) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v817 = v813
	goto L269
L268:
	;
	v817 = int32(0)
	goto L269
L269:
	;
	v819 = base.AtomicRmwCmpxchg32(m, v794, int32(0), v805, v817)
	if v819 != v805 {
		goto L262
	} else {
		goto L270
	}
L270:
	;
	goto L263
L271:
	;
	goto L261
L272:
	;
	v821 = int32(0)
	if base.B2i32(v804 == v821)&base.B2i32(v821 <= v805) != 0 {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	F___wasilibc_futex_wake_wasix(m, v794, v810)
	mBase = m.M
	goto L271
L274:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 420, 4)))
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829+v685)), 0, 4)))
	v832 = m.T0[v831].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v684, v121, v827)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L5
	} else {
		goto L275
	}
L275:
	;
	if v779&base.B2i32(v832 != int32(0)) != 0 {
		goto L219
	} else {
		goto L276
	}
L276:
	;
	if v832|(v779^int32(1)) == int32(0) {
		goto L253
	} else {
		goto L277
	}
L277:
	;
	if v832 == int32(0) {
		goto L220
	} else {
		goto L278
	}
L278:
	;
	goto L195
L279:
	;
	goto L253
L280:
	;
	goto L220
L281:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 4, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4)))
	v860 = int32(1)
	v864 = v859 & int32(2147483647)
	if v864 != v860 {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	if v871 != 0 {
		goto L290
	} else {
		goto L291
	}
L283:
	;
	v867 = v859 - v860
	goto L285
L284:
	;
	v867 = int32(0)
	goto L285
L285:
	;
	if v864 != int32(2147483647) {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v871 = v867
	goto L288
L287:
	;
	v871 = int32(0)
	goto L288
L288:
	;
	v873 = base.AtomicRmwCmpxchg32(m, v848, int32(0), v859, v871)
	if v873 != v859 {
		goto L281
	} else {
		goto L289
	}
L289:
	;
	goto L282
L290:
	;
	goto L280
L291:
	;
	v875 = int32(0)
	if base.B2i32(v858 == v875)&base.B2i32(v875 <= v859) != 0 {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	F___wasilibc_futex_wake_wasix(m, v848, v864)
	mBase = m.M
	goto L290
L293:
	;
	v683 = v683 - int32(36)
	v684 = v684 - int32(1)
	v685 = v685 - int32(68)
	v686 = v686 - int32(340)
	goto L217
L294:
	;
	goto L195
L295:
	;
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 4, 4)))
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 4)))
	v906 = int32(1)
	v910 = v905 & int32(2147483647)
	if v910 != v906 {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	if v917 != 0 {
		goto L304
	} else {
		goto L305
	}
L297:
	;
	v913 = v905 - v906
	goto L299
L298:
	;
	v913 = int32(0)
	goto L299
L299:
	;
	if v910 != int32(2147483647) {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v917 = v913
	goto L302
L301:
	;
	v917 = int32(0)
	goto L302
L302:
	;
	v919 = base.AtomicRmwCmpxchg32(m, v894, int32(0), v905, v917)
	if v919 != v905 {
		goto L295
	} else {
		goto L303
	}
L303:
	;
	goto L296
L304:
	;
	goto L294
L305:
	;
	v921 = int32(0)
	if base.B2i32(v904 == v921)&base.B2i32(v921 <= v905) != 0 {
		goto L304
	} else {
		goto L306
	}
L306:
	;
	F___wasilibc_futex_wake_wasix(m, v894, v910)
	mBase = m.M
	goto L304
L307:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 200, 1))))
	v935 = v933 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 200, 1))) = uint8(v935)
	F__mi_report_crashed(m, l0, int32(8706901), int32(227))
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L5
	} else {
		goto L308
	}
L308:
	;
	goto L195
L309:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 0, 4))) = v967
	goto L17
L310:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 4)))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
	if int32(0) <= v996 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1000 = m.G1
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(368))), 0, 4)))
	goto L314
L312:
	;
	goto L313
L313:
	;
	v1008 = F__mi_writeinfo(m, l0, int32(1))
	mBase = m.M
	v1009 = m.ExcPending
	if v1009 != 0 {
		goto L5
	} else {
		goto L316
	}
L314:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 4)))
	F__myisam_log_record(m, int32(1), l0, l1, v48, v1004)
	mBase = m.M
	v1006 = m.ExcPending
	if v1006 != 0 {
		goto L5
	} else {
		goto L315
	}
L315:
	;
	goto L313
L316:
	;
	v1010 = m.G1
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010+int32(368))), 0, 4)))
	goto L317
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 4))) = v994
	v1018 = v994
	goto L16
}
