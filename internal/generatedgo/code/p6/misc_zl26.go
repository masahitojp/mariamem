package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v132 int32
	_ = v132
	v4 = int32(0)
	v10 = m.G0
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(12))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v13 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v13
	goto L9
L8:
	;
	goto L9
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v32 = F_alloc_root(m, v28, v29*int32(24))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v32
	if v13 == int32(0) {
		v132 = v4
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return v132
L12:
	;
	if v32 == int32(0) {
		v132 = v4
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v40 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v44 = v40
	v47 = int32(0)
	v49 = v39
	goto L17
L15:
	;
	goto L16
L16:
	;
	v132 = v13
	goto L11
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v52 = v51 + v47
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 8))) = v53
	v55 = int32(0)
	base.Simd_p_fx0(m, v44, v52)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	goto L19
L18:
	;
	goto L16
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v62 = F_alloc_root(m, v60, int32(8))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v62 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L5
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	goto L28
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(18586424)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v62
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v81
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v83 + int32(1)
	goto L24
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v90 = F_alloc_root(m, v88, int32(8))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v90 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if v118 != 0 {
		v44 = v118
		v47 = v47 + int32(24)
		v49 = v117
		goto L17
	} else {
		goto L37
	}
L34:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(18586424)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v90
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v111 + int32(1)
	goto L33
L37:
	;
	goto L18
}
func F__ZL26create_json_schema_max_lenP3THD(m *base.Module, l0 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16749508)
		} else {
		}
		return v7
	}
}
func F__ZL26innobase_fts_count_matchesP14st_ft_info_ext(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v8 int64
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	if v3 == int32(0) {
		return int64(0)
	} else {
		v8 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4))))
		return v8
	}
}
func F__ZL26replace_where_subconditionP4JOINPP4ItemS2_S2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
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
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v8 == l2 {
		v44 = l1
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = l3
	if l4 == int32(0) {
		goto L1
	} else {
		goto L17
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	if v12 != int32(11) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v18 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v24 = v17 + int32(4)
	v28 = v18
	v29 = v17
	goto L8
L8:
	;
	if l2 == v28 {
		v44 = v24
		goto L2
	} else {
		goto L10
	}
L9:
	;
	goto L1
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v33 == int32(11) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	F__ZL26replace_where_subconditionP4JOINPP4ItemS2_S2_b(m, l0, v24, l2, l3, l4)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v42 != 0 {
		v24 = v39 + int32(4)
		v28 = v42
		v29 = v39
		goto L8
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	goto L9
L17:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, l3, v53, v44)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	goto L1
}
func F__ZL26row_ins_foreign_report_errPKcP9que_thr_tP14dict_foreign_tPKhPK8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int64
	_ = v136
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int64
	_ = v152
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v6
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v20 != 0 {
		m.G0 = v13 + int32(48)
		return
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
		v23 = int32(40)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v23)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v23)), 0, 4)))
		F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t(m, v28, l2)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			v116 = v6
			v117 = v6
			v119 = int32(m.ExcTag)
			v120 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v13
			if v117 < int32(0) {
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
				if v116 == int32(0) {
				} else {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v129 == int32(0) {
					} else {
						v133 = F_malloc_usable_size(m, v116)
						mBase = m.M
						v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
					}
				}
				F_dlfree(m, v116)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v119)
				m.ExcVals[0] = uint64(v120)
				m.ExcPending = 1
			}
			return
		} else {
			F__ZL25row_ins_foreign_trx_printP5trx_t(m, v28)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v116 = v6
				v117 = v6
				v119 = int32(m.ExcTag)
				v120 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				if v117 < int32(0) {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
					if v116 == int32(0) {
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v129 == int32(0) {
						} else {
							v133 = F_malloc_usable_size(m, v116)
							mBase = m.M
							v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
						}
					}
					F_dlfree(m, v116)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v119)
					m.ExcVals[0] = uint64(v120)
					m.ExcPending = 1
				}
				return
			} else {
				v36 = F_fwrite(m, int32(8923731), int32(39), int32(1), v22)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v116 = v6
					v117 = v6
					v119 = int32(m.ExcTag)
					v120 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					if v117 < int32(0) {
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
						if v116 == int32(0) {
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v129 == int32(0) {
							} else {
								v133 = F_malloc_usable_size(m, v116)
								mBase = m.M
								v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
							}
						}
						F_dlfree(m, v116)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v119)
						m.ExcVals[0] = uint64(v120)
						m.ExcPending = 1
					}
					return
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v22, v28, v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						v116 = v6
						v117 = v6
						v119 = int32(m.ExcTag)
						v120 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						if v117 < int32(0) {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
							if v116 == int32(0) {
							} else {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v129 == int32(0) {
								} else {
									v133 = F_malloc_usable_size(m, v116)
									mBase = m.M
									v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
								}
							}
							F_dlfree(m, v116)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v119)
							m.ExcVals[0] = uint64(v120)
							m.ExcPending = 1
						}
						return
					} else {
						v44 = F_fwrite(m, int32(8947620), int32(2), int32(1), v22)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							v116 = v6
							v117 = v6
							v119 = int32(m.ExcTag)
							v120 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							if v117 < int32(0) {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
								if v116 == int32(0) {
								} else {
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v129 == int32(0) {
									} else {
										v133 = F_malloc_usable_size(m, v116)
										mBase = m.M
										v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
									}
								}
								F_dlfree(m, v116)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v119)
								m.ExcVals[0] = uint64(v120)
								m.ExcPending = 1
							}
							return
						} else {
							F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m, v13+int32(20), v28, l2, int32(1))
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								v116 = v6
								v117 = v6
								v119 = int32(m.ExcTag)
								v120 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								if v117 < int32(0) {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
									if v116 == int32(0) {
									} else {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v129 == int32(0) {
										} else {
											v133 = F_malloc_usable_size(m, v116)
											mBase = m.M
											v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
										}
									}
									F_dlfree(m, v116)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v119)
									m.ExcVals[0] = uint64(v120)
									m.ExcPending = 1
								}
								return
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v51
								v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = v53
								v55 = base.I32_wrap_i64(v53)
								v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 43, 1))))
								if v58 < int32(0) {
									v61 = v55
								} else {
									v61 = v13 + int32(32)
								}
								v62 = F_fputs(m, v61, v22)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									v116 = v55
									v117 = v58
									v119 = int32(m.ExcTag)
									v120 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v13
									if v117 < int32(0) {
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
										if v116 == int32(0) {
										} else {
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v129 == int32(0) {
											} else {
												v133 = F_malloc_usable_size(m, v116)
												mBase = m.M
												v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
											}
										}
										F_dlfree(m, v116)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v119)
										m.ExcVals[0] = uint64(v120)
										m.ExcPending = 1
									}
									return
								} else {
									F_fputc(m, int32(10), v22)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										v116 = v55
										v117 = v58
										v119 = int32(m.ExcTag)
										v120 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v13
										if v117 < int32(0) {
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
											if v116 == int32(0) {
											} else {
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v129 == int32(0) {
												} else {
													v133 = F_malloc_usable_size(m, v116)
													mBase = m.M
													v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
												}
											}
											F_dlfree(m, v116)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v119)
											m.ExcVals[0] = uint64(v120)
											m.ExcPending = 1
										}
										return
									} else {
										v67 = F_fputs(m, l0, v22)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											v116 = v55
											v117 = v58
											v119 = int32(m.ExcTag)
											v120 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v13
											if v117 < int32(0) {
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
												if v116 == int32(0) {
												} else {
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v129 == int32(0) {
													} else {
														v133 = F_malloc_usable_size(m, v116)
														mBase = m.M
														v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
													}
												}
												F_dlfree(m, v116)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v119)
												m.ExcVals[0] = uint64(v120)
												m.ExcPending = 1
											}
											return
										} else {
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v70
											v75 = F_fprintf(m, v22, int32(8506647), v13+int32(16))
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												v116 = v55
												v117 = v58
												v119 = int32(m.ExcTag)
												v120 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v13
												if v117 < int32(0) {
													v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
													if v116 == int32(0) {
													} else {
														v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v129 == int32(0) {
														} else {
															v133 = F_malloc_usable_size(m, v116)
															mBase = m.M
															v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
														}
													}
													F_dlfree(m, v116)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v119)
													m.ExcVals[0] = uint64(v120)
													m.ExcPending = 1
												}
												return
											} else {
												v80 = F_fwrite(m, int32(8947234), int32(8), int32(1), v22)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													v116 = v55
													v117 = v58
													v119 = int32(m.ExcTag)
													v120 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v13
													if v117 < int32(0) {
														v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
														if v116 == int32(0) {
														} else {
															v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v129 == int32(0) {
															} else {
																v133 = F_malloc_usable_size(m, v116)
																mBase = m.M
																v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
															}
														}
														F_dlfree(m, v116)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v119)
														m.ExcVals[0] = uint64(v120)
														m.ExcPending = 1
													}
													return
												} else {
													F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m, v22, l4)
													mBase = m.M
													v83 = m.ExcPending
													if v83 != 0 {
														v116 = v55
														v117 = v58
														v119 = int32(m.ExcTag)
														v120 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v13
														if v117 < int32(0) {
															v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
															if v116 == int32(0) {
															} else {
																v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v129 == int32(0) {
																} else {
																	v133 = F_malloc_usable_size(m, v116)
																	mBase = m.M
																	v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																}
															}
															F_dlfree(m, v116)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v119)
															m.ExcVals[0] = uint64(v120)
															m.ExcPending = 1
														}
														return
													} else {
														v87 = F_fwrite(m, int32(8925151), int32(20), int32(1), v22)
														mBase = m.M
														v88 = m.ExcPending
														if v88 != 0 {
															v116 = v55
															v117 = v58
															v119 = int32(m.ExcTag)
															v120 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v13
															if v117 < int32(0) {
																v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																if v116 == int32(0) {
																} else {
																	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																	if v129 == int32(0) {
																	} else {
																		v133 = F_malloc_usable_size(m, v116)
																		mBase = m.M
																		v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																	}
																}
																F_dlfree(m, v116)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v119)
																m.ExcVals[0] = uint64(v120)
																m.ExcPending = 1
															}
															return
														} else {
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
															F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v22, v28, v89)
															mBase = m.M
															v91 = m.ExcPending
															if v91 != 0 {
																v116 = v55
																v117 = v58
																v119 = int32(m.ExcTag)
																v120 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v13
																if v117 < int32(0) {
																	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																	if v116 == int32(0) {
																	} else {
																		v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																		if v129 == int32(0) {
																		} else {
																			v133 = F_malloc_usable_size(m, v116)
																			mBase = m.M
																			v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																		}
																	}
																	F_dlfree(m, v116)
																	mBase = m.M
																} else {
																}
																{
																	m.ExcTag = uint32(v119)
																	m.ExcVals[0] = uint64(v120)
																	m.ExcPending = 1
																}
																return
															} else {
																v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
																v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v93
																v96 = F_fprintf(m, v22, int32(8506663), v13)
																mBase = m.M
																v97 = m.ExcPending
																if v97 != 0 {
																	v116 = v55
																	v117 = v58
																	v119 = int32(m.ExcTag)
																	v120 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v13
																	if v117 < int32(0) {
																		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																		if v116 == int32(0) {
																		} else {
																			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																			if v129 == int32(0) {
																			} else {
																				v133 = F_malloc_usable_size(m, v116)
																				mBase = m.M
																				v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																			}
																		}
																		F_dlfree(m, v116)
																		mBase = m.M
																	} else {
																	}
																	{
																		m.ExcTag = uint32(v119)
																		m.ExcVals[0] = uint64(v120)
																		m.ExcPending = 1
																	}
																	return
																} else {
																	if l3 != 0 {
																		v101 = F_fwrite(m, int32(8947358), int32(21), int32(1), v22)
																		mBase = m.M
																		v102 = m.ExcPending
																		if v102 != 0 {
																			v116 = v55
																			v117 = v58
																			v119 = int32(m.ExcTag)
																			v120 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v13
																			if v117 < int32(0) {
																				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																				if v116 == int32(0) {
																				} else {
																					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																					if v129 == int32(0) {
																					} else {
																						v133 = F_malloc_usable_size(m, v116)
																						mBase = m.M
																						v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																					}
																				}
																				F_dlfree(m, v116)
																				mBase = m.M
																			} else {
																			}
																			{
																				m.ExcTag = uint32(v119)
																				m.ExcVals[0] = uint64(v120)
																				m.ExcPending = 1
																			}
																			return
																		} else {
																			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
																			F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t(m, v22, l3, v103)
																			mBase = m.M
																			v105 = m.ExcPending
																			if v105 != 0 {
																				v116 = v55
																				v117 = v58
																				v119 = int32(m.ExcTag)
																				v120 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v13
																				if v117 < int32(0) {
																					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																					if v116 == int32(0) {
																					} else {
																						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																						if v129 == int32(0) {
																						} else {
																							v133 = F_malloc_usable_size(m, v116)
																							mBase = m.M
																							v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																						}
																					}
																					F_dlfree(m, v116)
																					mBase = m.M
																				} else {
																				}
																				{
																					m.ExcTag = uint32(v119)
																					m.ExcVals[0] = uint64(v120)
																					m.ExcPending = 1
																				}
																				return
																			} else {
																				F_fputc(m, int32(10), v22)
																				mBase = m.M
																				v113 = m.ExcPending
																				if v113 != 0 {
																					v116 = v55
																					v117 = v58
																					v119 = int32(m.ExcTag)
																					v120 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v13
																					if v117 < int32(0) {
																						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																						if v116 == int32(0) {
																						} else {
																							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																							if v129 == int32(0) {
																							} else {
																								v133 = F_malloc_usable_size(m, v116)
																								mBase = m.M
																								v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																							}
																						}
																						F_dlfree(m, v116)
																						mBase = m.M
																					} else {
																					}
																					{
																						m.ExcTag = uint32(v119)
																						m.ExcVals[0] = uint64(v120)
																						m.ExcPending = 1
																					}
																					return
																				} else {
																					v115 = F___pthread_mutex_unlock(m, int32(27619004))
																					mBase = m.M
																					if int32(0) <= v58 {
																					} else {
																						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																						if v55 == int32(0) {
																						} else {
																							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																							if v145 == int32(0) {
																							} else {
																								v149 = F_malloc_usable_size(m, v55)
																								mBase = m.M
																								v152 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v149))
																							}
																						}
																						F_dlfree(m, v55)
																						mBase = m.M
																					}
																					m.G0 = v13 + int32(48)
																					return
																				}
																			}
																		}
																	} else {
																		v109 = F_fwrite(m, int32(8937815), int32(30), int32(1), v22)
																		mBase = m.M
																		v110 = m.ExcPending
																		if v110 != 0 {
																			v116 = v55
																			v117 = v58
																			v119 = int32(m.ExcTag)
																			v120 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v13
																			if v117 < int32(0) {
																				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																				if v116 == int32(0) {
																				} else {
																					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																					if v129 == int32(0) {
																					} else {
																						v133 = F_malloc_usable_size(m, v116)
																						mBase = m.M
																						v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																					}
																				}
																				F_dlfree(m, v116)
																				mBase = m.M
																			} else {
																			}
																			{
																				m.ExcTag = uint32(v119)
																				m.ExcVals[0] = uint64(v120)
																				m.ExcPending = 1
																			}
																			return
																		} else {
																			F_fputc(m, int32(10), v22)
																			mBase = m.M
																			v113 = m.ExcPending
																			if v113 != 0 {
																				v116 = v55
																				v117 = v58
																				v119 = int32(m.ExcTag)
																				v120 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v13
																				if v117 < int32(0) {
																					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																					if v116 == int32(0) {
																					} else {
																						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																						if v129 == int32(0) {
																						} else {
																							v133 = F_malloc_usable_size(m, v116)
																							mBase = m.M
																							v136 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v133))
																						}
																					}
																					F_dlfree(m, v116)
																					mBase = m.M
																				} else {
																				}
																				{
																					m.ExcTag = uint32(v119)
																					m.ExcVals[0] = uint64(v120)
																					m.ExcPending = 1
																				}
																				return
																			} else {
																				v115 = F___pthread_mutex_unlock(m, int32(27619004))
																				mBase = m.M
																				if int32(0) <= v58 {
																				} else {
																					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
																					if v55 == int32(0) {
																					} else {
																						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																						if v145 == int32(0) {
																						} else {
																							v149 = F_malloc_usable_size(m, v55)
																							mBase = m.M
																							v152 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v149))
																						}
																					}
																					F_dlfree(m, v55)
																					mBase = m.M
																				}
																				m.G0 = v13 + int32(48)
																				return
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
