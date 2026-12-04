package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL21fil_page_compress_lowPKhPhmmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v16 = v15 - l2
	switch l3 - int32(1) {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v16
		v23 = F_compress2(m, l1+l2, v12+int32(12), l0, v15, l4)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v94 = int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v94 = v27
			}
			m.G0 = v12 + int32(16)
			return v94
		}
	case 1:
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622452, 0, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
		v32 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+l2, v15, v16)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			v94 = v32
			m.G0 = v12 + int32(16)
			return v94
		}
	case 2:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v16
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622368, 0, 4)))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
		v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v15, l1+l2, v12+int32(12), l1+v15)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return int32(0)
		} else {
			if v42 != 0 {
				v94 = int32(0)
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				if base.Ui32(v16) < base.Ui32(v44) {
					v94 = int32(0)
				} else {
					v94 = v44
				}
			}
			m.G0 = v12 + int32(16)
			return v94
		}
	case 3:
		v46 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v46
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622352, 0, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
		v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, v46, v46, l0, v15, l1+l2, v12+int32(12), v16)
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return int32(0)
		} else {
			if v56 != 0 {
				v94 = int32(0)
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				if base.Ui32(v16) < base.Ui32(v58) {
					v94 = int32(0)
				} else {
					v94 = v58
				}
			}
			m.G0 = v12 + int32(16)
			return v94
		}
	case 4:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v16
		v65 = int32(0)
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622408, 0, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
		v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1+l2, v12+int32(12), l0, v15, int32(1), v65, v65)
		mBase = m.M
		v71 = m.ExcPending
		if v71 != 0 {
			return int32(0)
		} else {
			if v70 != 0 {
				v94 = int32(0)
			} else {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				if base.Ui32(v16) < base.Ui32(v72) {
					v94 = int32(0)
				} else {
					v94 = v72
				}
			}
			m.G0 = v12 + int32(16)
			return v94
		}
	case 5:
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622432, 0, 4)))
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
		v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v78 = m.ExcPending
		if v78 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v77
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622432, 0, 4)))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
			v88 = m.T0[v87].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v81, l1+l2, v12+int32(12))
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				if v88 != 0 {
					v94 = int32(0)
				} else {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if base.Ui32(v90) <= base.Ui32(v16) {
						v94 = v90
					} else {
						v94 = int32(0)
					}
				}
				m.G0 = v12 + int32(16)
				return v94
			}
		}
	default:
		v94 = int32(0)
		m.G0 = v12 + int32(16)
		return v94
	}
}
func F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	v7 = m.G0
	v9 = v7 - int32(368)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v11 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8453057), int32(8702712), int32(4433))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L6
	} else {
		goto L30
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v14 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477617), int32(8702712), int32(4432))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L6
	} else {
		goto L29
	}
L5:
	;
	v18 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(16), v14)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18
	if l1 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v21 = l1
	goto L10
L9:
	;
	v21 = l0
	goto L10
L10:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	m.G0 = v9 + int32(368)
	return
L12:
	;
	v27 = int32(0)
	goto L15
L13:
	;
	goto L14
L14:
	;
	v58 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 360, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(12406)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(12407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v58
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v67
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 8))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9 + int32(356)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v74 != 0 {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v31) <= base.Ui32(v27) {
		goto L11
	} else {
		goto L17
	}
L16:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824650), int32(8702712), int32(4450))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L6
	} else {
		goto L21
	}
L17:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 4))) = v9 + int32(16)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v42 = F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m, v37, v33+v27, v33+v31, v9+int32(356))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v46
	v48 = v42 + v27
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 360, 4)))
	F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m, v21, v9, v48-v49)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v42 != 0 {
		v27 = v48
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v77 = m.T0[v74].(func(*base.Module, int32) int32)(m, v9+int32(16))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v9+int32(16))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v84 == int32(0) {
		goto L11
	} else {
		goto L27
	}
L27:
	;
	v89 = m.T0[v84].(func(*base.Module, int32) int32)(m, v9+int32(16))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	goto L11
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL21handle_list_of_fieldsP3THD13List_iteratorIKcEP5TABLEP14partition_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v77 int64
	_ = v77
	var v79 int64
	_ = v79
	var v82 int64
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v304
L2:
	;
	v301 = F__ZL18set_up_field_arrayP3THDP5TABLEb(m, l0, l2, l4)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L15
	} else {
		goto L55
	}
L3:
	;
	v21 = v19
	v25 = v18
	goto L6
L4:
	;
	goto L5
L5:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 316, 4)))
	if v177 != int32(2) {
		goto L2
	} else {
		goto L33
	}
L6:
	;
	v32 = F_strlen(m, v21)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v21
	v36 = v15 + int32(8)
	v37 = int32(0)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	if v39 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v145 = int32(0)
	F_my_error(m, int32(1488), v145, v145)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L15
	} else {
		goto L28
	}
L8:
	;
	goto L7
L9:
	;
	if v135 == int32(0) {
		goto L8
	} else {
		goto L26
	}
L10:
	;
	v135 = v117
	goto L9
L11:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v117 = v110
	goto L10
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v44 = F_my_hash_search(m, v38+int32(4), v42, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v57 = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	if v58 == v57 {
		v135 = v57
		goto L9
	} else {
		goto L19
	}
L15:
	;
	return int32(0)
L16:
	;
	if v44 == int32(0) {
		v117 = v37
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	if v50 == int32(0) {
		v117 = v37
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 252, 4)))
	v99 = v50 + (v44 - v54)
	goto L11
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v61 == int32(0) {
		v99 = v58
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v65 = v58
	v70 = v61
	goto L21
L21:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 8)))
	v79 = int64(32)
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v77), base.I32_wrap_i64(int64(base.Ui64(v77)>>(uint(v79)%64))), base.I32_wrap_i64(v82), base.I32_wrap_i64(int64(base.Ui64(v82)>>(uint(v79)%64))), int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	v99 = v96
	goto L11
L23:
	;
	if v91 == int32(0) {
		v99 = v65
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v96 = v65 + int32(4)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if v97 != 0 {
		v65 = v96
		v70 = v97
		goto L21
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 96, 4))) = v138 | int32(262144)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v143 != 0 {
		v21 = v143
		v25 = v142
		goto L6
	} else {
		goto L27
	}
L27:
	;
	goto L2
L28:
	;
	v149 = int32(1)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(116))), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v153 == int32(0) {
		v304 = v149
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v160 = v152 + int32(4)
	v163 = v153
	goto L30
L30:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 96, 4))) = v170 & int32(-262145)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	if v174 != 0 {
		v160 = v160 + int32(4)
		v163 = v174
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v304 = v149
	goto L1
L32:
	;
	goto L31
L33:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 684, 4)))
	if v181 != int32(64) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v181*int32(120))), 16, 4)))
	if v188 == int32(0) {
		goto L2
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 727, 1))))
	if v267 != 0 {
		goto L46
	} else {
		goto L47
	}
L37:
	;
	v191 = int32(0)
	if v188 != int32(1) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v200 = v181 * int32(120)
	v202 = int32(28)
	v206 = v191
	goto L41
L39:
	;
	v245 = v191
	goto L40
L40:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v181*int32(120))), 72, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v245*int32(28))), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 96, 4))) = v261 | int32(262144)
	v265 = F__ZL18set_up_field_arrayP3THDP5TABLEb(m, l0, l2, l4)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L15
	} else {
		goto L45
	}
L41:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v200)), 72, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v202-int32(28))), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 96, 4)))
	v221 = int32(262144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 96, 4))) = v220 | v221
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v200)), 72, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v202)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 96, 4))) = v229 | v221
	v236 = v206 + int32(2)
	if v188&int32(-2) != v236 {
		v202 = v202 + int32(56)
		v206 = v236
		goto L41
	} else {
		goto L43
	}
L42:
	;
	if v188&int32(1) == int32(0) {
		goto L2
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v245 = v236
	goto L40
L45:
	;
	v304 = v265
	goto L1
L46:
	;
	v273 = int32(1)
	goto L48
L47:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 432, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
	v273 = v272
	goto L48
L48:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 136, 4)))
	if v274 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v276 = m.T0[v274].(func(*base.Module) int32)(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L15
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v284 = int32(0)
	F_my_error(m, int32(1488), v284, v284)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L15
	} else {
		goto L54
	}
L52:
	;
	v278 = int32(9)
	if v276&v278 == v278 {
		v304 = int32(0)
		goto L1
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v304 = int32(1)
	goto L1
L55:
	;
	v304 = v301
	goto L1
}
func F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v223 int64
	_ = v223
	var v226 int64
	_ = v226
	var v230 int64
	_ = v230
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int64
	_ = v246
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v252 int64
	_ = v252
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l2 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return
L2:
	;
	v172 = int32(-80)
	goto L73
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8544259), int32(8706166), int32(18565))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L19
	} else {
		goto L72
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v14 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760716), int32(8706166), int32(18522))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L19
	} else {
		goto L71
	}
L7:
	;
	v127 = F__Z16srv_mon_get_info12monitor_id_t(m, v27)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L19
	} else {
		goto L53
	}
L8:
	;
	if l3 == int32(1) {
		goto L2
	} else {
		goto L38
	}
L9:
	;
	v15 = F_strlen(m, v14)
	mBase = m.M
	v16 = int32(37)
	v17 = F___strchrnul(m, v14, v16)
	mBase = m.M
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v19 == v16 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	if l0 != 0 {
		goto L32
	} else {
		goto L33
	}
L12:
	;
	if v23 != 0 {
		goto L8
	} else {
		goto L16
	}
L13:
	;
	v23 = v17
	goto L15
L14:
	;
	v23 = int32(0)
	goto L15
L15:
	;
	goto L12
L16:
	;
	v27 = int32(0)
	goto L17
L17:
	;
	v35 = F__Z16srv_mon_get_name12monitor_id_t(m, v27)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	switch v27 - int32(197) {
	case 0:
		goto L8
	case 1:
		goto L1
	default:
		goto L29
	}
L19:
	;
	return
L20:
	;
	if v35 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v37 = F_strlen(m, v35)
	mBase = m.M
	v38 = v37
	goto L23
L22:
	;
	v38 = int32(0)
	goto L23
L23:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v14, v15, v35, v38, int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	if v44 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v47 = v27 + int32(1)
	if v47 != int32(196) {
		v27 = v47
		goto L17
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L18
L28:
	;
	goto L1
L29:
	;
	if v27 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	goto L11
L31:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L37
	}
L32:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1230), int32(8849398), int32(0))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L19
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	F__Z15sql_print_errorPKcz(m, int32(8949713), int32(0))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L19
	} else {
		goto L36
	}
L35:
	;
	goto L31
L36:
	;
	goto L31
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L1
L38:
	;
	v89 = int32(-80)
	goto L39
L39:
	;
	v97 = v89 + int32(80)
	v98 = F__Z16srv_mon_get_name12monitor_id_t(m, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L19
	} else {
		goto L41
	}
L40:
	;
	goto L1
L41:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v102 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v101, v98, v14)
	mBase = m.M
	if v102 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v124 = v89 + int32(1)
	if v124 != int32(116) {
		v89 = v124
		goto L39
	} else {
		goto L52
	}
L43:
	;
	v103 = F__Z16srv_mon_get_info12monitor_id_t(m, v97)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L19
	} else {
		goto L44
	}
L44:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	if v105&int32(17) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	F__ZL25innodb_monitor_set_optionPK14monitor_info_t12mon_option_t(m, v103, l3)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L19
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	if v105&int32(16) == int32(0) {
		goto L42
	} else {
		goto L49
	}
L48:
	;
	goto L42
L49:
	;
	if base.Ui32(int32(24)) < base.Ui32(v89) {
		goto L42
	} else {
		goto L50
	}
L50:
	;
	F__Z26srv_mon_set_module_control12monitor_id_t12mon_option_t(m, int32(80), l3)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L19
	} else {
		goto L51
	}
L51:
	;
	goto L42
L52:
	;
	goto L40
L53:
	;
	if v127 == int32(0) {
		goto L3
	} else {
		goto L54
	}
L54:
	;
	if l3 == int32(1) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v27 == int32(0) {
		goto L1
	} else {
		goto L68
	}
L56:
	;
	v138 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(v27)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
	if int32(base.Ui32(v138)>>(uint(v27)%32))&int32(1) != 0 {
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if l1 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L58
L60:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v142
	goto L62
L61:
	;
	goto L62
L62:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 1))))
	if v144&int32(1) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	F__Z26srv_mon_set_module_control12monitor_id_t12mon_option_t(m, v27, l3)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L19
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	F__ZL25innodb_monitor_set_optionPK14monitor_info_t12mon_option_t(m, v127, l3)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L19
	} else {
		goto L67
	}
L66:
	;
	goto L1
L67:
	;
	goto L1
L68:
	;
	v153 = F__Z16srv_mon_get_name12monitor_id_t(m, v27)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L19
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v153
	F__Z17sql_print_warningPKcz(m, int32(8855548), v12)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L19
	} else {
		goto L70
	}
L70:
	;
	goto L1
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	v180 = v172 + int32(80)
	v181 = F__Z16srv_mon_get_name12monitor_id_t(m, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L19
	} else {
		goto L75
	}
L74:
	;
	goto L1
L75:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v185 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v184, v181, v14)
	mBase = m.M
	if v185 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v270 = v172 + int32(1)
	if v270 != int32(116) {
		v172 = v270
		goto L73
	} else {
		goto L96
	}
L77:
	;
	v186 = F__Z16srv_mon_get_info12monitor_id_t(m, v180)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L19
	} else {
		goto L78
	}
L78:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 4)))
	if v188&int32(17) != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	if v188&int32(16) == int32(0) {
		goto L76
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 20, 4)))
	v214 = base.AtomicRmwOr32(m, int32(base.Ui32(v206)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), int32(1)<<(uint(v206)%32))
	v218 = v206*int32(96) + int32(27550640)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 88, 4)))
	if v219 != 0 {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	if base.Ui32(int32(24)) < base.Ui32(v172) {
		goto L76
	} else {
		goto L83
	}
L83:
	;
	v199 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569464), int32(0), 4)))))
	if v199&int32(65536) != 0 {
		goto L76
	} else {
		goto L84
	}
L84:
	;
	F__Z26srv_mon_set_module_control12monitor_id_t12mon_option_t(m, int32(80), int32(1))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L19
	} else {
		goto L85
	}
L85:
	;
	goto L76
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 88, 4))) = int32(1)
	v239 = m.G0
	v241 = v239 - int32(16)
	m.G0 = v241
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 8))) = int64(0)
	v246 = int64(1000000000)
	v249 = F___wasi_clock_time_get(m, int32(0), v246, v241+int32(8))
	mBase = m.M
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 8)))
	v252 = base.I64_div_u_s(v250, v246)
	goto L92
L87:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 40, 8)))
	if v220 != int64(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 32, 8)))
	if v223 != int64(0) {
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v226 = int64(9223372036854775807)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 64, 8))) = v226
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 40, 8))) = v226
	v230 = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 56, 8))) = v230
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 32, 8))) = v230
	goto L86
L90:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8))) = v252
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 1))))
	if v258&int32(2) == int32(0) {
		goto L76
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	m.G0 = v241 + int32(16)
	goto L90
L94:
	;
	F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m, v206, int32(1))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L19
	} else {
		goto L95
	}
L95:
	;
	goto L76
L96:
	;
	goto L74
}
func F__ZL21log_page_id_corruptedv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if v11 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v9
		F__Z17sql_print_warningPKcz(m, int32(8426622), v6+int32(16))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v34 = int32(0)
			m.G0 = v6 + int32(32)
			return v34
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v9
		F__Z15sql_print_errorPKcz(m, int32(8852828), v6)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v31 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 1))) = uint8(v31)
			v34 = int32(2)
			m.G0 = v6 + int32(32)
			return v34
		}
	}
}
func F__ZL21my_offset_tzs_get_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	return l0 + v4
}
func F__ZL21row_merge_blocks_copyPK12dict_index_tPK12merge_file_tPhPmPS2_P16ut_stage_alter_tS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v255 int64
	_ = v255
	var v257 int64
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v306 int32
	_ = v306
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int64
	_ = v372
	var v374 int64
	_ = v374
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v443 int32
	_ = v443
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v476 int32
	_ = v476
	v29 = m.G0
	v31 = v29 - int32(16)
	m.G0 = v31
	v37 = F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_(m, l0, v31+int32(12), v31+int32(4), v31)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v47 = v43 * base.I64_extend_i32_u(v45)
	v49 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16859808), v42, l2, v47, v45, int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L7
	}
L3:
	;
	m.G0 = v31 + int32(16)
	return v476
L4:
	;
	v433 = int32(0)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	if v434 == v433 {
		v476 = v433
		goto L3
	} else {
		goto L80
	}
L5:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v86 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l2, v80, l2, l0, l1, l3, v31+int32(8), v81, l5)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L16
	}
L6:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v76 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
	F_posix_fadvise(m, v74, v47, v76, int32(4))
	mBase = m.M
	if v49 != 0 {
		goto L4
	} else {
		goto L15
	}
L7:
	;
	if v49 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v52 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v58 = F__Z21log_tmp_block_encryptPKhmPhyb(m, l2, v56, l5, v47, int32(0))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v58 == int32(0) {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v65 = base.AtomicRmwAdd32(m, int32(27686976), int32(0), int32(1))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	if v67 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	base.MemoryCopy(m, l2, l5, v67)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
	F_posix_fadvise(m, v69, v47, v71, int32(4))
	mBase = m.M
	goto L5
L15:
	;
	goto L5
L16:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	if v89 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v90 = v86
	goto L19
L18:
	;
	v90 = int32(1)
	goto L19
L19:
	;
	if v90 == int32(0) {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	v95 = l2 + v83<<(uint(int32(1))%32)
	if v89 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v102 = v95
	v103 = v81
	v110 = v80
	v115 = v86
	goto L24
L22:
	;
	v272 = v95
	goto L23
L23:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v294 + int32(1)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	if v298 != 0 {
		goto L63
	} else {
		goto L64
	}
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v126 = v103 + int32(4)
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))))
	v129 = v127 & int32(8191)
	v130 = int32(1)
	v131 = v129 + v130
	v133 = base.B2i32(base.Ui32(int32(126)) < base.Ui32(v129))
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 2))))
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v135<<(uint(v130)%32))), 0, 2))))
	v142 = v131 + v133 + v139&int32(16383)
	v143 = v102 + v142
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v147 = v145 << (uint(v130) % 32)
	v148 = l2 + v147
	v149 = v148 + v145
	if base.Ui32(v149) <= base.Ui32(v143) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	if v265 != 0 {
		goto L4
	} else {
		goto L62
	}
L26:
	;
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
	v255 = v253 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v255
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if base.Ui64(v257) < base.Ui64(v255) {
		goto L4
	} else {
		goto L59
	}
L27:
	;
	if base.Ui32(int32(126)) < base.Ui32(v129) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(int32(126)) < base.Ui32(v129) {
		goto L53
	} else {
		goto L54
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 131073, 1))) = uint8(v131)
	v160 = int32(base.Ui32(v131)>>(uint(int32(8))%32)) | int32(-128)
	v161 = v110 + int32(131074)
	goto L32
L31:
	;
	v160 = v131
	v161 = v110 + int32(131073)
	goto L32
L32:
	;
	v162 = v149 - v102
	v164 = v110 + int32(131072)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v160)
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 2))))
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v166<<(uint(int32(1))%32))), 0, 2))))
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))))
	v175 = v173 & int32(8191)
	v176 = v170&int32(16383) + v175
	if v176 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	base.MemoryCopy(m, v161, v124-v175, v176)
	goto L35
L34:
	;
	goto L35
L35:
	;
	if v162 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryCopy(m, v102, v164, v162)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v180 + int32(1)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v186 = base.I64_extend_i32_u(v185)
	v188 = v186 * base.I64_extend_i32_u(v180)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v190 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if l5 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v203 = v148
	goto L41
L41:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v207 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16859824), int32(8880238), v206, v203, v188, v185)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L1
	} else {
		goto L47
	}
L42:
	;
	v193 = l5 + v147
	goto L44
L43:
	;
	v193 = int32(0)
	goto L44
L44:
	;
	v195 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v148, v185, v193, v188, int32(1))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	if v195 == int32(0) {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v202 = base.AtomicRmwAdd32(m, int32(27678784), int32(0), int32(1))
	v203 = v193
	goto L41
L47:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	F_posix_fadvise(m, v209, v188, v186, int32(4))
	mBase = m.M
	if v207 != 0 {
		goto L4
	} else {
		goto L48
	}
L48:
	;
	v212 = v142 - v162
	if v212 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	base.MemoryCopy(m, v148, v162+v164, v212)
	goto L51
L50:
	;
	goto L51
L51:
	;
	if l2 == int32(0) {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	v252 = v212 + v148
	goto L26
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))) = uint8(v131)
	v227 = int32(base.Ui32(v131)>>(uint(int32(8))%32)) | int32(-128)
	v228 = v102 + int32(2)
	goto L55
L54:
	;
	v227 = v131
	v228 = v102 + int32(1)
	goto L55
L55:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v227)
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))))
	v232 = v230 & int32(8191)
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 2))))
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v233<<(uint(int32(1))%32))), 0, 2))))
	v240 = v232 + v237&int32(16383)
	if v240 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	base.MemoryCopy(m, v228, v124-v232, v240)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v252 = v143
	goto L26
L59:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v263 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l2, v259, v115, l0, l1, l3, v31+int32(8), v260, l5)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	if v263 != 0 {
		v102 = v252
		v103 = v260
		v110 = v259
		v115 = v263
		goto L24
	} else {
		goto L61
	}
L61:
	;
	goto L25
L62:
	;
	v272 = v252
	goto L23
L63:
	;
	v306 = v298
	goto L66
L64:
	;
	goto L65
L65:
	;
	v358 = int32(0)
	v359 = int32(27621236)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v358)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v364 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v363 + v364
	v368 = v360 << (uint(v364) % 32)
	v369 = l2 + v368
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v372 = base.I64_extend_i32_u(v371)
	v374 = v372 * base.I64_extend_i32_u(v363)
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v376 == v358 {
		goto L71
	} else {
		goto L72
	}
L66:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v37, v306)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L1
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	if v327 != 0 {
		v306 = v327
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v395 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16859824), int32(8880238), v394, v391, v374, v371)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L1
	} else {
		goto L79
	}
L71:
	;
	v391 = v369
	goto L70
L72:
	;
	goto L73
L73:
	;
	if l5 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v381 = v368 + l5
	goto L76
L75:
	;
	v381 = int32(0)
	goto L76
L76:
	;
	v383 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v369, v371, v381, v374, int32(1))
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L1
	} else {
		goto L77
	}
L77:
	;
	if v383 == int32(0) {
		v476 = v358
		goto L3
	} else {
		goto L78
	}
L78:
	;
	v390 = base.AtomicRmwAdd32(m, int32(27678784), int32(0), int32(1))
	v391 = v381
	goto L70
L79:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	F_posix_fadvise(m, v397, v374, v372, int32(4))
	mBase = m.M
	v400 = int32(0)
	v476 = base.B2i32(v395 == v400) & base.B2i32(l2 != v400)
	goto L3
L80:
	;
	v443 = v434
	goto L81
L81:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v37, v443)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L1
	} else {
		goto L83
	}
L82:
	;
	v476 = v433
	goto L3
L83:
	;
	if v465 != 0 {
		v443 = v465
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
}
func F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v205 int32
	_ = v205
	var v209 int64
	_ = v209
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8)))
	if base.Ui64(v16) <= base.Ui64(v15) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8))) = v15 + int64(1)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v26 = m.G0
	v27 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 4))))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 160, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	v37 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v27|v30<<(uint(int64(32))%64), int32(2), int32(0), int32(10), l0, l1)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L8:
	;
	return int32(0)
L9:
	;
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v45 = base.AtomicLoad32_16u(m, v37, int32(30))
	if v45 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v284 = int32(0)
	goto L12
L12:
	;
	return v284
L13:
	;
	goto L24
L14:
	;
	v50 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	base.AtomicStore32_16(m, v37, int32(30), v50)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v54 = base.AtomicLoad32_16u(m, v37, int32(178))
	if v54&int32(16) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L13
L18:
	;
	v59 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v61 = base.AtomicLoad32_16u(m, v37, int32(30))
	if v61 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v74 = base.AtomicRmwOr32_16u(m, v37, int32(178), int32(16))
	goto L17
L22:
	;
	v66 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v66-v61)&int32(65535)) <= base.Ui32(v59) {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	if v79 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v284 = v37
	goto L12
L26:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L8
	} else {
		goto L72
	}
L27:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v88 = l2 + int32(80)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	v90 = v21 + v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v91 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L7
L31:
	;
	if v97 != 0 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v89)), 0, 4))) = v93
	v97 = v93
	goto L31
L33:
	;
	goto L34
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4))) = v95
	v97 = v95
	goto L31
L35:
	;
	v99 = v97 + v89
	goto L37
L36:
	;
	v99 = v88
	goto L37
L37:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v100
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = int64(0)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v104 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v21
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8)))
	v110 = F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t(m, v37, v109, l0)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L26
	} else {
		goto L38
	}
L38:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(int32(base.Ui32(v114)>>(uint(int32(4))%32))) <= base.Ui32(v112) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732407), int32(8703694), int32(1203))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L26
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = v123
	v125 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v125
	base.MemoryCopy(m, v21+int32(16), v14+int32(1612), int32(140))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 8))) = int64(-1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 2))) = uint16(v110)
	v136 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 1))) = uint8(v136)
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1438, 1))))
	if v138 != v125 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L7
L43:
	;
	return v37
L44:
	;
	goto L45
L45:
	;
	v142 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 1))) = uint8(v142)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4)))
	v147 = v144 + v110 + int32(21)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v148&v142 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4)))
	v266 = F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l0, v37, v261+v110+int32(22), int32(0))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L26
	} else {
		goto L71
	}
L47:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	if v153 == int32(1) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v156 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v156)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v163) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L49
L51:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v237&int32(1) != 0 {
		goto L46
	} else {
		goto L69
	}
L52:
	;
	v166 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v37, int32(16), 8))), uint64(v166))
	goto L51
L53:
	;
	goto L54
L54:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v171 = v169 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v171)
	if v169&int32(3) == int32(1) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	goto L51
L56:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v177 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v185 = v182
	v186 = v177 << (uint(int32(3)) % 32)
	goto L58
L58:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	if v189 != v37 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L55
L60:
	;
	v221 = int32(8)
	v224 = v186 - v221
	if v224 != 0 {
		v185 = v185 + v221
		v186 = v224
		goto L58
	} else {
		goto L68
	}
L61:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(4))), 0, 4)))
	if v193&int32(6) == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	if v193&int32(16) != 0 {
		goto L55
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(4))), 0, 4))) = v193 | int32(16)
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v205&int32(8) != 0 {
		goto L55
	} else {
		goto L64
	}
L64:
	;
	v209 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v37, int32(16), 8)))))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v209) < base.Ui64(int64(2)) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v217 = int32(8)
	goto L67
L66:
	;
	v217 = int32(0)
	goto L67
L67:
	;
	v218 = v210&int32(247) | v217
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v218)
	goto L51
L68:
	;
	goto L59
L69:
	;
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v241 = int32(1)
	v243 = v147 - v158
	v246 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v240, v37, v241, v241, v243&int32(65535))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L26
	} else {
		goto L70
	}
L70:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v248)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 516, 4))) = v246 - v250 - int32(7)
	v256 = v243 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v256)
	goto L46
L71:
	;
	goto L25
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
