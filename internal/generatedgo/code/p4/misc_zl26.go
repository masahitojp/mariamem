package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL26bkah_range_seq_skip_recordPvS_Ph(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 136, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = l0 + int32(4)
	v19 = l1
	v20 = l2
	v21 = v15
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v13 + int32(16)
	return
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v30 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L3
L6:
	;
	v95 = int32(4)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v99 != 0 {
		v18 = v18 + v95
		v19 = v19 + v95
		v20 = v20 + v95
		v21 = v99
		goto L4
	} else {
		goto L28
	}
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 444, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	if v42&int32(255) != 0 {
		goto L6
	} else {
		goto L13
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 484, 4)))
	if v34 == int32(0) {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 102, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v42 = v38 & v39
	goto L8
L12:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 506, 1))))
	v42 = v37
	goto L8
L13:
	;
	goto L7
L14:
	;
	return
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 152, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 240, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v58
	goto L6
L19:
	;
	if v61 == int32(15) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 108, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4)))
	m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v13+int32(4), v48, v58+v67, v52, v52, v69+v67, v56, int32(64))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 108, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	m.T0[v85].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v13+int32(4), v48, v58, v52, v52, v82, v52, int32(64))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L14
	} else {
		goto L27
	}
L23:
	;
	if v67 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v56)
	goto L18
L25:
	;
	goto L26
L26:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 2))) = uint16(v56)
	goto L18
L27:
	;
	goto L18
L28:
	;
	goto L5
}
func F__ZL26create_json_schema_minimumP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16749160)
		} else {
		}
		return v7
	}
}
func F__ZL26get_partition_id_range_colP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v235 int32
	_ = v235
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v350 int32
	_ = v350
	v4 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v20 = v18 - int32(1)
	if v20 == v4 {
		goto L8
	} else {
		goto L9
	}
L1:
	;
	return v350
L2:
	;
	v350 = int32(0)
	goto L1
L3:
	;
	v265 = int32(160)
	if v16 == int32(0) {
		v350 = v265
		goto L1
	} else {
		goto L59
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v235
	if v235 != v20 {
		goto L2
	} else {
		goto L58
	}
L5:
	;
	v235 = v125 + int32(base.Ui32(v186^int32(-1))>>(uint(int32(31))%32))
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
	goto L3
L7:
	;
	if v125 == v20 {
		goto L6
	} else {
		goto L39
	}
L8:
	;
	v125 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	if v16 == int32(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v30 = v20
	v40 = v4
	goto L12
L12:
	;
	v44 = int32(1)
	v47 = int32(base.Ui32(v30+v40+v44) >> (uint(v44) % 32))
	v51 = v17 + v47*v16*int32(20)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4)))
	v54 = v51
	v58 = v53
	v60 = v16 << (uint(int32(2)) % 32)
	goto L15
L13:
	;
	v125 = v118
	goto L7
L14:
	;
	v117 = base.B2i32(int32(0) <= v112)
	if int32(0) <= v112 {
		goto L32
	} else {
		goto L33
	}
L15:
	;
	v69 = int32(-1)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(16))), 0, 1))))
	if v72 != 0 {
		v112 = v69
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v112 = int32(0)
	goto L14
L17:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(17))), 0, 1))))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	if v77 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v102 = int32(4)
	v105 = v60 - v102
	if v105 != 0 {
		v54 = v54 + int32(20)
		v58 = v58 + v102
		v60 = v105
		goto L15
	} else {
		goto L31
	}
L19:
	;
	if v83&int32(255) != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 102, 1))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v83 = v78 & v79
	goto L19
L21:
	;
	goto L22
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 506, 1))))
	v83 = v82
	goto L19
L23:
	;
	if v75&int32(1) != 0 {
		goto L18
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v88 = int32(1)
	if v75&v88 != 0 {
		v112 = v88
		goto L14
	} else {
		goto L27
	}
L26:
	;
	v112 = v69
	goto L14
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 268, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32, int32) int32)(m, v76, v91, v92)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	if v95 != 0 {
		v112 = v95
		goto L14
	} else {
		goto L30
	}
L30:
	;
	goto L18
L31:
	;
	goto L16
L32:
	;
	v118 = v30
	goto L34
L33:
	;
	v118 = v47 - int32(1)
	goto L34
L34:
	;
	if int32(0) <= v112 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v121 = v47 + int32(1)
	goto L37
L36:
	;
	v121 = v40
	goto L37
L37:
	;
	if base.Ui32(v121) < base.Ui32(v118) {
		v30 = v118
		v40 = v121
		goto L12
	} else {
		goto L38
	}
L38:
	;
	goto L13
L39:
	;
	if v16 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v235 = v125 + int32(1)
	goto L4
L41:
	;
	v146 = v17 + v125*v16*int32(20)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 88, 4)))
	v149 = v146
	v153 = v148
	v155 = v16 << (uint(int32(2)) % 32)
	goto L42
L42:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(16))), 0, 1))))
	if v166 != 0 {
		v235 = v125
		goto L4
	} else {
		goto L44
	}
L43:
	;
	goto L40
L44:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
	if v168 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(17))), 0, 1))))
	if v174 != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 102, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v174 = v169 & v170
	goto L45
L47:
	;
	goto L48
L48:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 4)))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 506, 1))))
	v174 = v173
	goto L45
L49:
	;
	v191 = int32(4)
	v194 = v155 - v191
	if v194 != 0 {
		v149 = v149 + int32(20)
		v153 = v153 + v191
		v155 = v194
		goto L42
	} else {
		goto L57
	}
L50:
	;
	if v177&int32(1) != 0 {
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if v177&int32(1) != 0 {
		goto L40
	} else {
		goto L54
	}
L53:
	;
	v235 = v125
	goto L4
L54:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 268, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int32, int32) int32)(m, v167, v182, v183)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L28
	} else {
		goto L55
	}
L55:
	;
	if v186 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	goto L43
L58:
	;
	goto L3
L59:
	;
	v273 = v17 + v16*v20*int32(20)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 88, 4)))
	v276 = v273
	v280 = v275
	v282 = v16 << (uint(int32(2)) % 32)
	goto L60
L60:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(16))), 0, 1))))
	if v293 != 0 {
		goto L2
	} else {
		goto L62
	}
L61:
	;
	if int32(0) <= v315 {
		v350 = v265
		goto L1
	} else {
		goto L77
	}
L62:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(17))), 0, 1))))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
	if v298 != 0 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	goto L61
L64:
	;
	v320 = int32(4)
	v323 = v282 - v320
	if v323 != 0 {
		v276 = v276 + int32(20)
		v280 = v280 + v320
		v282 = v323
		goto L60
	} else {
		goto L76
	}
L65:
	;
	if v304&int32(255) != 0 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 102, 1))))
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	v304 = v299 & v300
	goto L65
L67:
	;
	goto L68
L68:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 12, 4)))
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 506, 1))))
	v304 = v303
	goto L65
L69:
	;
	if v296&int32(1) != 0 {
		goto L64
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	if v296&int32(1) != 0 {
		v350 = v265
		goto L1
	} else {
		goto L73
	}
L72:
	;
	goto L2
L73:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 268, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32, int32, int32) int32)(m, v297, v311, v312)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L28
	} else {
		goto L74
	}
L74:
	;
	if v315 != 0 {
		goto L63
	} else {
		goto L75
	}
L75:
	;
	goto L64
L76:
	;
	v350 = v265
	goto L1
L77:
	;
	goto L2
}
func F__ZL26innodb_sys_tablestats_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18751968)
	return int32(0)
}
func F__ZL26open_proc_table_for_updateP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	v7 = m.G0
	v9 = v7 - int32(1312)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v11
	base.MemoryFill(m, v9+int32(8), int32(0), int32(1304))
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 586, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 564, 4))) = int32(13)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 8))) = v23
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632664, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 8))) = v26
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v9+int32(764), int32(2), base.I32_wrap_i64(v23), base.I32_wrap_i64(v26), int32(4), v18, int32(8595252), int32(2687))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		return int32(0)
	} else {
		v43 = v9 + int32(8)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 556, 4)))
		v46 = F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m, l0, v43, v44, int32(2048))
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			if v46 != 0 {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
				v50 = v48 + int32(312)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 340, 4))) = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 4))) = v50
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 120, 4)))
				m.T0[v56].(func(*base.Module, int32, int32))(m, v53, int32(0))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1208, 1))) = uint8(v60)
					if v46 != 0 {
						v65 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18561432), v46, int32(16768524))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							if v65 == int32(0) {
								v76 = v46
								m.G0 = v9 + int32(1312)
								return v76
							} else {
								v69 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), v9)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										v76 = int32(0)
										m.G0 = v9 + int32(1312)
										return v76
									}
								}
							}
						}
					} else {
						v76 = int32(0)
						m.G0 = v9 + int32(1312)
						return v76
					}
				}
			} else {
				if v46 != 0 {
					v65 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18561432), v46, int32(16768524))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						if v65 == int32(0) {
							v76 = v46
							m.G0 = v9 + int32(1312)
							return v76
						} else {
							v69 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), v9)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v76 = int32(0)
									m.G0 = v9 + int32(1312)
									return v76
								}
							}
						}
					}
				} else {
					v76 = int32(0)
					m.G0 = v9 + int32(1312)
					return v76
				}
			}
		}
	}
}
func F__ZL26purge_coordinator_callbackPv(m *base.Module, l0 int32) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int64
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v248 int64
	_ = v248
	var v251 int32
	_ = v251
	var v252 int64
	_ = v252
	var v254 int64
	_ = v254
	var v260 int64
	_ = v260
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v323 int32
	_ = v323
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v17 = F__ZL11acquire_thdPPv(m, v13+int32(12))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v19 = F__Z10trx_createv(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1464, 4))) = v17
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
	F_thd_set_ha_data(m, v17, v23, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = m.G0
	v28 = v26 - int32(16)
	m.G0 = v28
	v32 = base.AtomicLoad32_8u(m, int32(27587081), int32(0))
	if v32 != int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	m.G0 = v28 + int32(16)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F__ZL11release_thdP5trx_tPv(m, v19, v339)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L1
	} else {
		goto L90
	}
L6:
	;
	v37 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587084), int32(0), 4)))))
	if v37 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	F__ZNSt3__25mutex4lockEv(m, int32(27745872))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621364, 0, 4)))
	v44 = int32(0)
	base.AtomicStore32_8(m, int32(27745896), v44, v44)
	F__ZNSt3__25mutex6unlockEv(m, int32(27745872))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v51 = F__ZN9trx_sys_t12history_sizeEv(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745860, 0, 4))) = v51
	if v51 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v323 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27745864), int32(0), 4))), uint32(v323))
	goto L5
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621196, 0, 4))) = int32(0)
	F__ZN5tpool13waitable_task4waitEv(m, int32(27745760))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L1
	} else {
		goto L88
	}
L13:
	;
	v57 = v51
	v63 = v42
	goto L14
L14:
	;
	v66 = F__Z9trx_purgeP5trx_tmm(m, v19, v63, v57)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	goto L12
L16:
	;
	v71 = int32(0)
	goto L18
L17:
	;
	if base.B2i32(v76 != int32(0)) == int32(0) {
		goto L12
	} else {
		goto L24
	}
L18:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(18656616))), 0, 4)))
	if v76 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L17
L20:
	;
	if v71 != int32(16256) {
		v71 = v71 + int32(128)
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
	goto L22
L24:
	;
	v91 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587328), int32(0), 4)))))
	if v91 != 0 {
		v137 = v91
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v137 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L26:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621216, 0, 4)))
	if base.Ui32(v93) < base.Ui32(int32(2)) {
		v137 = v91
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621220, 0, 1))))
	if v97 == int32(0) {
		v137 = v91
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v100 = int64(4294967295)
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621224, 0, 8)))
	v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4))))
	v105 = int64(base.Ui64(v102) >> (uint(v104) % 64))
	if base.Ui64(v100) <= base.Ui64(v105) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v108 = v100
	goto L31
L30:
	;
	v108 = v105
	goto L31
L31:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587332, 0, 4)))
	v114 = v111
	goto L32
L32:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	v125 = F__ZN11purge_sys_t17undo_truncate_tryEjj(m, v123+v114, base.I32_wrap_i64(v108))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L34
	}
L33:
	;
	v137 = int32(0)
	goto L25
L34:
	;
	if v125 != 0 {
		v137 = v125
		goto L25
	} else {
		goto L35
	}
L35:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621216, 0, 4)))
	v132 = base.I32_rem_u_s(v114+int32(1), v131)
	if v132 != v111 {
		v114 = v132
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	if v66 == int32(0) {
		goto L11
	} else {
		goto L46
	}
L38:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	m.T0[v159].(func(*base.Module, int32, int32))(m, v156, int32(27745760))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L1
	} else {
		goto L45
	}
L39:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v147 == int32(0) {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	F__ZN5tpool13waitable_task4waitEv(m, int32(27745760))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L1
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	F__Z26trx_purge_truncate_historyv(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	goto L37
L45:
	;
	goto L37
L46:
	;
	v167 = base.AtomicLoad32_8u(m, int32(27587081), int32(0))
	if v167 != int32(1) {
		goto L11
	} else {
		goto L47
	}
L47:
	;
	v172 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587084), int32(0), 4)))))
	if v172 != 0 {
		goto L11
	} else {
		goto L48
	}
L48:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746559, 0, 1))))
	if v174 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v274 = base.AtomicLoad32_8u(m, int32(27745896), int32(0))
	if v274 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L50:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744912, 0, 4)))
	if v176 != 0 {
		goto L11
	} else {
		goto L51
	}
L51:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745860, 0, 4)))
	v180 = v28 + int32(12)
	v181 = int32(0)
	v184 = m.G0
	v186 = v184 - int32(16)
	m.G0 = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4))) = v181
	v193 = F___pthread_mutex_lock(m, int32(18640064))
	mBase = m.M
	v194 = int32(18640128)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640128, 0, 4)))
	if v195 != v194 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v234 = F__ZN9trx_sys_t12history_sizeEv(m)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L1
	} else {
		goto L67
	}
L53:
	;
	v200 = v195
	goto L56
L54:
	;
	goto L55
L55:
	;
	v227 = F___pthread_mutex_unlock(m, int32(18640064))
	mBase = m.M
	if v180 != 0 {
		goto L64
	} else {
		goto L65
	}
L56:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v203 = v186 + int32(12)
	v205 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v200, int32(112), 4)))))
	switch v205 - int32(2) {
	case 0:
		goto L61
	case 1, 2:
		goto L60
	case 3:
		v213 = v203
		goto L59
	default:
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	if v219 != int32(18640128) {
		v200 = v219
		goto L56
	} else {
		goto L63
	}
L59:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4))) = v214 + int32(1)
	goto L58
L60:
	;
	v213 = v186 + int32(8)
	goto L59
L61:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 72, 8)))
	if v208 != int64(0) {
		v213 = v203
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L58
L63:
	;
	goto L57
L64:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = v228
	goto L66
L65:
	;
	goto L66
L66:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 4)))
	m.G0 = v186 + int32(16)
	goto L52
L67:
	;
	if v234 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	if v230 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	if v230 == int32(0) {
		goto L11
	} else {
		goto L80
	}
L71:
	;
	v241 = m.G0
	v243 = v241 - int32(16)
	m.G0 = v243
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 8))) = int64(0)
	v248 = int64(1000000000)
	v251 = F___wasi_clock_time_get(m, int32(0), v248, v243+int32(8))
	mBase = m.M
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 8)))
	v254 = base.I64_div_u_s(v252, v248)
	goto L77
L72:
	;
	if v178 != v234 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v237 != 0 {
		goto L11
	} else {
		goto L74
	}
L74:
	;
	goto L71
L75:
	;
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27745952, 0, 8)))
	if v254-v260 < int64(15) {
		goto L49
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	m.G0 = v243 + int32(16)
	goto L75
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27745952, 0, 8))) = v254
	goto L49
L80:
	;
	goto L49
L81:
	;
	F__ZNSt3__25mutex4lockEv(m, int32(27745872))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L1
	} else {
		goto L84
	}
L82:
	;
	v289 = v63
	goto L83
L83:
	;
	v291 = F__ZN9trx_sys_t12history_sizeEv(m)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L1
	} else {
		goto L86
	}
L84:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621364, 0, 4)))
	v283 = int32(0)
	base.AtomicStore32_8(m, int32(27745896), v283, v283)
	F__ZNSt3__25mutex6unlockEv(m, int32(27745872))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v289 = v281
	goto L83
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745860, 0, 4))) = v291
	if v291 != 0 {
		v57 = v291
		v63 = v289
		goto L14
	} else {
		goto L87
	}
L87:
	;
	goto L15
L88:
	;
	F__Z26trx_purge_truncate_historyv(m)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L1
	} else {
		goto L89
	}
L89:
	;
	goto L11
L90:
	;
	m.G0 = v13 + int32(16)
	return
}
func F__ZL26row_merge_file_create_modePKci(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	v4 = m.G0
	v6 = v4 - int32(672)
	m.G0 = v6
	if l0 != 0 {
		v40 = l0
	} else {
		v10 = int32(27405984)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
		if v14 == int32(0) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v39 = v18
		} else {
			v20 = int32(27406024)
			v21 = F___pthread_mutex_lock(m, v20)
			mBase = m.M
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v23<<(uint(int32(2))%32))), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
			if v23 != v31 {
				v33 = v23 + int32(1)
			} else {
				v33 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4))) = v33
			v35 = F___pthread_mutex_unlock(m, v20)
			mBase = m.M
			v39 = v27
		}
		v40 = v39
	}
	v42 = F_create_temp_file(m, v6+int32(144), v40, int32(8707858))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		return int32(0)
	} else {
		if v42 == int32(-1) {
			v49 = v6 + int32(4)
			base.MemoryFill(m, v49, int32(0), int32(140))
			v55 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v49)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 668, 4))) = int32(8640459)
				v61 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v55, v6+int32(668))
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					v63 = int32(m.ExcTag)
					v64 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					F__ZN2ib5errorD2Ev(m, v55)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
					} else {
						{
							m.ExcTag = uint32(v63)
							m.ExcVals[0] = uint64(v64)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					F__ZN2ib5errorD2Ev(m, v55)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						m.G0 = v6 + int32(672)
						return v42
					}
				}
			}
		} else {
			m.G0 = v6 + int32(672)
			return v42
		}
	}
}
func F__ZL26trx_recover_reset_callbackPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v6 = l0 + int32(12)
	v7 = F___pthread_mutex_lock(m, v6)
	mBase = m.M
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v11 == int32(0) {
	} else {
		v15 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(112), 4)))))
		if v15 != int32(4) {
		} else {
			v18 = int32(3)
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(112), 4))), uint32(v18))
		}
	}
	v21 = F___pthread_mutex_unlock(m, v6)
	mBase = m.M
	return int32(0)
}
