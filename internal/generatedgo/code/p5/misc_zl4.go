package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL40create_json_schema_additional_propertiesP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(48))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = int32(0)
			v18 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(18586424)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16748580)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v6 + int32(32)
		} else {
		}
		return v6
	}
}
func F__ZL41btr_page_get_father_node_ptr_for_validatePtP16mem_block_info_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v23 = int32(1)
	v29 = v20&(v22-v23)&int32(65535) - int32(99)
	if v23<<(uint(v29)%32)&int32(139269) != 0 {
		v37 = base.B2i32(base.Ui32(v29) <= base.Ui32(int32(17)))
	} else {
		v37 = v5
	}
	if v37 == int32(0) {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4)))
		v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 2))))
		v42 = int32(8)
		v48 = (v41<<(uint(v42)%32) | int32(base.Ui32(v41)>>(uint(v42)%32))) & int32(65535)
		v52 = F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m, v17, v20, int32(0), l1, v48)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return int32(0)
		} else {
			v57 = F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t(m, v48+int32(1), v52, int32(1), l2, l3)
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return int32(0)
			} else {
				if v57 == int32(0) {
					v61 = int32(0)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v67 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v62, v17, l0, v61, int32(-1), v14+int32(12))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2, 2))))
						v71 = v69 - int32(1)
						if v71 != 0 {
							v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v71<<(uint(int32(1))%32))), 4, 2))))
							v78 = v75 & int32(16383)
						} else {
							v78 = v61
						}
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v62)), 0, 4)))
						v87 = int32(8)
						if int32(base.Ui32((v81^base.I32_rotr(v81, int32(16)))&int32(-16711936))>>(uint(v87)%32))^base.I32_rotr(v81, v87) == v19 {
							v93 = v67
						} else {
							v93 = int32(0)
						}
						v96 = v93
						m.G0 = v14 + int32(16)
						return v96
					}
				} else {
					v96 = v5
					m.G0 = v14 + int32(16)
					return v96
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8884700), int32(8703279), int32(724))
		mBase = m.M
		v106 = m.ExcPending
		if v106 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL41create_json_schema_unevaluated_propertiesP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(48))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = int32(0)
			v18 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(18586424)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16748676)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v6 + int32(32)
		} else {
		}
		return v6
	}
}
func F__ZL41get_corresponding_item_for_in_subq_havingP3THDP4ItemP17Item_in_subselect(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v140 int64
	_ = v140
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v147 int64
	_ = v147
	var v153 int64
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 808, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v51 = int32(0)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v52 == v51 {
		v163 = v51
		goto L19
	} else {
		goto L20
	}
L2:
	;
	return int32(0)
L3:
	;
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v15 = v10 + int32(132)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 1))))
	if v16 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v41 = F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m, l1, l2+int32(300))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L2
	} else {
		goto L17
	}
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v20 = v19
	goto L9
L8:
	;
	v20 = v15
	goto L9
L9:
	;
	v24 = v20
	goto L10
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v48 = v35
	goto L1
L12:
	;
	return int32(0)
L13:
	;
	goto L14
L14:
	;
	v35 = F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m, v30, l2+int32(300))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	if v35 == int32(0) {
		v24 = v29
		goto L10
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	if v41 != 0 {
		v48 = v41
		goto L1
	} else {
		goto L18
	}
L18:
	;
	return int32(0)
L19:
	;
	return v163
L20:
	;
	goto L21
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v57 = F_alloc_root(m, v55, int32(160))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v57 == int32(0) {
		v163 = v51
		goto L19
	} else {
		goto L26
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L2
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	v71 = int32(16786520)
	v74 = v52 + int32(52)
	v76 = int32(0)
	v77 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v77
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 10, 1))) = uint8(v76)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 2))) = uint16(v76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v76
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 28, 4))) = v77
	v93, v93__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v57, int32(32), v93, v93__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 2))) = uint16(v76)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 68, 8))) = int64(-72057594037927932)
	v100 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 76, 1))) = uint8(v100)
	if v86&int32(4096) != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v155 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 156, 1))) = uint8(v155)
	v157 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 152, 4))) = v157
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 148, 1))) = uint8(v157)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(16272464)
	v163 = v57
	goto L19
L28:
	;
	v106 = int32(223)
	goto L30
L29:
	;
	v106 = int32(255)
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = v106
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 60, 8))) = v109
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 52, 8))) = v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v57
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2320, 4)))
	if v116 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(16261360)
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 68, 2))))
	v134 = v132 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 68, 2))) = uint16(v134)
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 84, 8))) = v136
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 92, 8))) = v138
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v68 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 100, 8))) = v140
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 112, 8))) = v143
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = v145
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 128, 8))) = v147
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 52, 8))) = v153
	goto L27
L32:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 560, 4)))
	v120 = int32(1)
	if base.Ui32(v120) < base.Ui32(v119-v120) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 512, 4))) = v124 + int32(1)
	goto L31
}
func F__ZL41innobase_query_caching_of_table_permittedP3THDPKcjPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int64
	_ = v154
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v188 int32
	_ = v188
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	v10 = m.G0
	v12 = v10 - int32(1008)
	m.G0 = v12
	v14 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if base.Ui32(l2) < base.Ui32(int32(999)) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.G0 = v12 + int32(1008)
	return v296
L4:
	;
	if v215 != 0 {
		goto L63
	} else {
		goto L64
	}
L5:
	;
	v296 = int32(0)
	goto L3
L6:
	;
	v226 = base.AtomicRmwSub32(m, v173, int32(352), int32(1))
	goto L5
L7:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1432, 1))))
	v21 = int32(3)
	if v20&v21 == v21 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8809505), int32(8706166), int32(3209))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L1
	} else {
		goto L62
	}
L10:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v25&int32(24) != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v31 = F__Z20normalize_table_namePcmPKc(m, v12, int32(1000), l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L14
	}
L12:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1488, 4)))
	if v28 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v296 = int32(1)
	goto L3
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	goto L18
L15:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1433, 1))))
	if v100 != 0 {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v60 = l0 + v57<<(uint(int32(5))%32)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(0))), 7560, 4)))
	if v64 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	v54 = v40 + int32(20)
	goto L16
L21:
	;
	goto L15
L22:
	;
	v66 = v60 + int32(7556)
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 1))) = uint8(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v35
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v66
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4)))
	v77 = v73 | base.B2i32(v74 == v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v77)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 44, 4)))
	if v80 == int32(-1) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 68, 8))) = v83
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 64, 4))) = v86
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 56, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 44, 8))) = int64(85899345921)
	goto L25
L24:
	;
	goto L25
L25:
	;
	if v35 == int32(27471048) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
	if v96 != 0 {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
	goto L21
L28:
	;
	v173 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v12, int32(0), int32(1))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L1
	} else {
		goto L44
	}
L29:
	;
	v101 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1433, 1))) = uint8(v101)
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v103&int32(24) == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	goto L33
L31:
	;
	goto L28
L32:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v131 = l0 + v128<<(uint(int32(5))%32)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(12))), 7560, 4)))
	if v135 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	v113 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v112 | v113
	v117 = v111 + int32(4)
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
	if v118 != v113 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v112 | int32(8193)
	goto L32
L37:
	;
	goto L31
L38:
	;
	v137 = v131 + int32(7568)
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 1))) = uint8(v138)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4))) = v35
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v137
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4)))
	v148 = v144 | base.B2i32(v145 == v138)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v148)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 44, 4)))
	if v151 == int32(-1) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 68, 8))) = v154
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 64, 4))) = v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 56, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 44, 8))) = int64(85899345921)
	goto L41
L40:
	;
	goto L41
L41:
	;
	if v35 == int32(27471048) {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
	if v167 != 0 {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
	goto L37
L44:
	;
	if v173 == int32(0) {
		v296 = int32(0)
		goto L3
	} else {
		goto L45
	}
L45:
	;
	F__Z28trx_start_if_not_started_lowP5trx_tb(m, v14, int32(0))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v181 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v173, int32(384), 8)))))
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8)))
	if base.B2i32(v182 != int64(0))&base.B2i32(base.Ui64(v182) < base.Ui64(v181)) != 0 {
		goto L6
	} else {
		goto L47
	}
L47:
	;
	v188 = base.AtomicLoad32_8u(m, v14, int32(1384))
	if v188 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1344, 8)))
	if base.Ui64(v191) < base.Ui64(v181) {
		goto L6
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L52
L51:
	;
	goto L50
L52:
	;
	v194 = v173 + int32(280)
	goto L58
L55:
	;
	goto L4
L56:
	;
	v215 = v213
	goto L55
L57:
	;
	v213 = int32(10)
	goto L56
L58:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	switch v201&int32(2147483647) - int32(2147483646) {
	case 0:
		v213 = int32(6)
		goto L56
	case 1:
		goto L57
	default:
		goto L60
	}
L59:
	;
	v215 = int32(0)
	goto L55
L60:
	;
	v209 = base.AtomicRmwCmpxchg32(m, v194, int32(0), v201, v201+int32(1))
	if v209 != v201 {
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L63:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v194)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L1
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 356, 4)))
	goto L67
L66:
	;
	goto L65
L67:
	;
	goto L71
L68:
	;
	v275 = base.AtomicRmwSub32(m, v173, int32(352), int32(1))
	if v237 != 0 {
		v296 = int32(0)
		goto L3
	} else {
		goto L83
	}
L70:
	;
	goto L68
L71:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v249 = int32(1)
	v253 = v248 & int32(2147483647)
	if v253 != v249 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v260 != 0 {
		goto L80
	} else {
		goto L81
	}
L73:
	;
	v256 = v248 - v249
	goto L75
L74:
	;
	v256 = int32(0)
	goto L75
L75:
	;
	if v253 != int32(2147483647) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v260 = v256
	goto L78
L77:
	;
	v260 = int32(0)
	goto L78
L78:
	;
	v262 = base.AtomicRmwCmpxchg32(m, v194, int32(0), v248, v260)
	if v262 != v248 {
		goto L71
	} else {
		goto L79
	}
L79:
	;
	goto L72
L80:
	;
	goto L70
L81:
	;
	v264 = int32(0)
	if base.B2i32(v247 == v264)&base.B2i32(v264 <= v248) != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	F___wasilibc_futex_wake_wasix(m, v194, v253)
	mBase = m.M
	goto L80
L83:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1432, 1))))
	if v277&int32(2) == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v296 = int32(1)
	goto L3
L85:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v283 != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v285 = base.AtomicLoad32_8u(m, v14, int32(1384))
	if v285 != 0 {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	F__Z28trx_start_if_not_started_lowP5trx_tb(m, v14, int32(0))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L1
	} else {
		goto L88
	}
L88:
	;
	F__ZN8ReadView4openEP5trx_t(m, v14+int32(1344), v14)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L1
	} else {
		goto L89
	}
L89:
	;
	goto L84
}
func F__ZL41insert_params_from_actual_params_with_logP18Prepared_statementR4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v15 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v94
L2:
	;
	v84 = F__ZN6String6appendEPKcm(m, l2, v73+v14, v13-v73)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L8
	} else {
		goto L22
	}
L3:
	;
	v73 = int32(0)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v26 = l1
	v28 = int32(0)
	v30 = v19
	goto L6
L6:
	;
	v37 = int32(1)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 68, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32, int32) int32)(m, v39, v23, v40)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v73 = v66
	goto L2
L8:
	;
	return int32(0)
L9:
	;
	if v43 != 0 {
		v94 = v37
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v49 = v40 + int32(88)
	if v40 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v51 = v49
	goto L13
L12:
	;
	v51 = int32(0)
	goto L13
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v54 = F__ZN6String6appendEPKcm(m, l2, v28+v14, v52-v28)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	if v54 != 0 {
		v94 = v37
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32) int32)(m, v49, v23, l2)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if v58 != 0 {
		v94 = v37
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v62 = F__ZN10Item_param17convert_str_valueEP3THD(m, v40, v23)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	if v62 != 0 {
		v94 = v37
		goto L1
	} else {
		goto L19
	}
L19:
	;
	F__ZN10Item_param11sync_clonesEv(m, v40)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v66 = v60 + v61
	v68 = v30 + int32(4)
	if base.Ui32(v68) < base.Ui32(v19+v15<<(uint(int32(2))%32)) {
		v26 = v38
		v28 = v66
		v30 = v68
		goto L6
	} else {
		goto L21
	}
L21:
	;
	goto L7
L22:
	;
	v94 = v84
	goto L1
}
