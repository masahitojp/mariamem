package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Json_schema_const8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	v9 = m.G0
	v11 = v9 - int32(144)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	base.MemoryCopy(m, v11+int32(40), l1, int32(104))
	v21 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 30, 8))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
	v30 = int32(1)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v13 != v31 {
		v182 = v30
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 1))))
	if v185 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L2:
	;
	if int32(4) < v13 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v182 = int32(0)
	goto L1
L4:
	;
	goto L5
L5:
	;
	goto L7
L6:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v124 = F_strlen(m, v123)
	mBase = m.M
	if v122 == v124 {
		goto L33
	} else {
		goto L34
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
	if int32(2) < v36 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	v99 = int32(m.ExcTag)
	v100 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 1))))
	if v103 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v47 = v15 + v14
	goto L12
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4)))
	v43 = F_json_skip_to_level(m, v11+int32(40), v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	v49 = l0 + int32(140)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
	v52 = v47 - v15
	v54 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = v50
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 104, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v51 + v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v58
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 96, 4))) = v54
	goto L15
L13:
	;
	if v43 != 0 {
		v182 = v30
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	v47 = v45
	goto L12
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
	if v72 != int32(3) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v75 = F_json_read_value(m, v49)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	v94 = F__ZN6String6appendEPKcmPK15charset_info_st(m, v11+int32(16), v51, v52, v93)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L9
	} else {
		goto L23
	}
L19:
	;
	v77 = int32(1)
	if v75 != 0 {
		v182 = v77
		goto L1
	} else {
		goto L20
	}
L20:
	;
	F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array(m, v49, v11+int32(16), v11+int32(12), l0+int32(36), l0+int32(244))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v88 == int32(0) {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v182 = v77
	goto L1
L23:
	;
	goto L8
L24:
	;
	v106 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 1))) = uint8(v106)
	goto L27
L25:
	;
	goto L26
L26:
	;
	{
		m.ExcTag = uint32(v99)
		m.ExcVals[0] = uint64(v100)
		m.ExcPending = 1
	}
	goto L31
L27:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	F_my_free(m, v108)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	return int32(0)
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v126 = int32(0)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if v122 == v126 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v182 = int32(1)
	goto L1
L36:
	;
	if v176 == int32(0) {
		v182 = v126
		goto L1
	} else {
		goto L51
	}
L37:
	;
	v176 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	if v133 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	v176 = v167 - v169
	goto L36
L41:
	;
	v165 = v127
	v167 = int32(0)
	goto L40
L42:
	;
	goto L43
L43:
	;
	v137 = int32(1)
	v141 = v123 + v137
	v142 = v127
	v143 = v122 - v137
	v144 = v133
	goto L45
L44:
	;
	v165 = v161
	v167 = v163
	goto L40
L45:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v144 != v146 {
		v161 = v142
		v163 = v144
		goto L44
	} else {
		goto L47
	}
L46:
	;
	v161 = v155
	v163 = int32(0)
	goto L44
L47:
	;
	if v146 == int32(0) {
		v161 = v142
		v163 = v144
		goto L44
	} else {
		goto L48
	}
L48:
	;
	if v143 == int32(0) {
		v161 = v142
		v163 = v144
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v152 = int32(1)
	v155 = v142 + v152
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	if v156 != 0 {
		v141 = v141 + v152
		v142 = v155
		v143 = v143 - v152
		v144 = v156
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	goto L35
L52:
	;
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 1))) = uint8(v188)
	goto L55
L53:
	;
	goto L54
L54:
	;
	m.G0 = v11 + int32(144)
	return v182
L55:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	F_my_free(m, v190)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L31
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Json_schema_items14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	switch v13 - int32(1) {
	case 0:
		v20 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, l0+int32(32), l6)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v31 = v20
			m.G0 = v10 + int32(16)
			return v31
		}
	default:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8477979)
		F_my_error(m, int32(4193), int32(0), v10)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v31 = int32(1)
			m.G0 = v10 + int32(16)
			return v31
		}
	case 4:
		v31 = v12
		m.G0 = v10 + int32(16)
		return v31
	case 5:
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v16)
		v31 = v12
		m.G0 = v10 + int32(16)
		return v31
	}
}
func F__ZN17Json_writer_arrayD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16762568)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 == int32(0) {
		if l0 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v10&int32(1) != 0 {
			if l0 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		} else {
			F__ZN11Json_writer9end_arrayEv(m, v7)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if l0 == int32(0) {
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v24 == int32(0) {
					} else {
						v28 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			}
		}
	}
}
