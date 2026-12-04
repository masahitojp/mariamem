package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16825564, 0, 4)))
	if v12 == v14 {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16825564, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v17
		m.G0 = v10 + int32(16)
		return
	} else {
		if l3 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			F_lex_string_casedn_root(m, v10, v19, v12, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v23
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v25
				v30 = v23
				if v30 != 0 {
					v34 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v10+int32(8))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						if v34 == int32(0) {
							v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v40
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						}
						m.G0 = v10 + int32(16)
						return
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					m.G0 = v10 + int32(16)
					return
				}
			}
		} else {
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v27
			v30 = base.I32_wrap_i64(v27)
			if v30 != 0 {
				v34 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v10+int32(8))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					if v34 == int32(0) {
						v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v40
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					}
					m.G0 = v10 + int32(16)
					return
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				m.G0 = v10 + int32(16)
				return
			}
		}
	}
}
func F__ZN11Query_cache10invalidateEP3THDP5TABLEc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v5 == int32(0) {
		if l2 == int32(0) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 336, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 340, 4)))
			F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v26, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				return
			}
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
			if v10&int32(24) == int32(0) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 336, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 340, 4)))
				F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v26, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return
				} else {
					return
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 520, 4)))
				v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					if v18 != int32(4) {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 336, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 340, 4)))
						F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v26, v27)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return
						} else {
							return
						}
					} else {
						F__ZN3THD17add_changed_tableEP5TABLE(m, l0, l1)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F__ZN11Query_cache14get_free_blockEmcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v196 int32
	_ = v196
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v282 int32
	_ = v282
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v19 = int32(0)
	v20 = v13
	goto L1
L1:
	;
	v26 = int32(1)
	v27 = int32(base.Ui32(v19+v20) >> (uint(v26) % 32))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v27*int32(12))), 0, 4)))
	v34 = base.B2i32(base.Ui32(l1) < base.Ui32(v33))
	if base.Ui32(l1) < base.Ui32(v33) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v38 = int32(0)
	if v35 != 0 {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	v35 = v27 + v26
	goto L5
L4:
	;
	v35 = v19
	goto L5
L5:
	;
	if base.Ui32(l1) < base.Ui32(v33) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v36 = v20
	goto L8
L7:
	;
	v36 = v27
	goto L8
L8:
	;
	if base.Ui32(v35) < base.Ui32(v36) {
		v19 = v35
		v20 = v36
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L2
L10:
	;
	v42 = v12 + v35*int32(12)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v47 = base.I32_div_u_s(l1-v44, v46)
	v50 = v43 - v47
	goto L12
L11:
	;
	v50 = v38
	goto L12
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v54 = v51 + v50<<(uint(int32(3))%32)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v55 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	return v282
L14:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 28, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v244<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 16, 4)))
	if v237 == v251 {
		goto L71
	} else {
		goto L72
	}
L15:
	;
	if v50 == int32(0) {
		v178 = v99
		goto L43
	} else {
		goto L44
	}
L16:
	;
	v99 = v38
	v102 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if base.Ui32(v61) < base.Ui32(l1) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v99 = v38
	v102 = v60
	goto L15
L20:
	;
	goto L21
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v63) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v237 = v59
	goto L14
L23:
	;
	goto L24
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v66) {
		v237 = v65
		goto L14
	} else {
		goto L25
	}
L25:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v69) {
		v237 = v68
		goto L14
	} else {
		goto L26
	}
L26:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v72) {
		v237 = v71
		goto L14
	} else {
		goto L27
	}
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v75) {
		v237 = v74
		goto L14
	} else {
		goto L28
	}
L28:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v78) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v237 = v77
	goto L14
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v61) <= base.Ui32(l1) {
		v95 = v60
		v96 = v61
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if base.Ui32(l1) <= base.Ui32(v96) {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if base.Ui32(v82) <= base.Ui32(l1) {
		v95 = v81
		v96 = v82
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if base.Ui32(v85) <= base.Ui32(l1) {
		v95 = v84
		v96 = v85
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	if base.Ui32(v88) <= base.Ui32(l1) {
		v95 = v87
		v96 = v88
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if base.Ui32(v91) <= base.Ui32(l1) {
		v95 = v90
		v96 = v91
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v95 = v93
	v96 = v94
	goto L32
L38:
	;
	v237 = v95
	goto L14
L39:
	;
	goto L40
L40:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
	v99 = v98
	v102 = v77
	goto L15
L41:
	;
	if v178 != 0 {
		v237 = v178
		goto L14
	} else {
		goto L68
	}
L42:
	;
	if v102 != 0 {
		goto L59
	} else {
		goto L60
	}
L43:
	;
	if l2 != 0 {
		goto L41
	} else {
		goto L57
	}
L44:
	;
	if v99 != 0 {
		v178 = v99
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v107 = v50 - int32(1)
	if v107 <= int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v164<<(uint(int32(3))%32))), 4, 4)))
	v178 = v173
	goto L43
L47:
	;
	v150 = v107 & (v107 >> (uint(int32(31)) % 32))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v150<<(uint(int32(3))%32))), 0, 4)))
	if v154 != 0 {
		v164 = v150
		goto L46
	} else {
		goto L55
	}
L48:
	;
	v119 = v50
	v120 = v50<<(uint(int32(3))%32) + v51 - int32(8)
	goto L49
L49:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v126 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v164 = v119 - int32(1)
	goto L46
L51:
	;
	v132 = v119 - int32(1)
	if int32(2) <= v132 {
		v119 = v132
		v120 = v120 - int32(8)
		goto L49
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	goto L50
L54:
	;
	goto L47
L55:
	;
	if l2 == int32(0) {
		goto L42
	} else {
		goto L56
	}
L56:
	;
	return int32(0)
L57:
	;
	if v178 != 0 {
		goto L41
	} else {
		goto L58
	}
L58:
	;
	goto L42
L59:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if base.Ui32(l3) < base.Ui32(v196) {
		v237 = v102
		goto L14
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v209 = v50<<(uint(int32(3))%32) + v51 + int32(4)
	v210 = v50
	goto L63
L62:
	;
	goto L61
L63:
	;
	v216 = v210 + int32(1)
	v220 = v209 + int32(8)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(4))), 0, 4)))
	if v221 == int32(0) {
		v209 = v220
		v210 = v216
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v224 = int32(0)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if base.Ui32(v225) <= base.Ui32(v216) {
		v282 = v224
		goto L13
	} else {
		goto L66
	}
L65:
	;
	goto L64
L66:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 20, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	if base.Ui32(v229) < base.Ui32(l3) {
		v282 = v224
		goto L13
	} else {
		goto L67
	}
L67:
	;
	v237 = v228
	goto L14
L68:
	;
	return int32(0)
L69:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v266 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v265 - v266
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v269 - v270
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v273 - v266
	v282 = v237
	goto L13
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4))) = v260
	goto L69
L71:
	;
	v260 = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 20, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 16, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	if v237 != v258 {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v260 = v256
	goto L70
}
func F__ZN11Query_cache16lock_and_suspendEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = int32(691)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(8705257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(8800898)
	v24 = v6 + int32(8)
	if v11 != 0 {
		v25 = int32(18550156)
		if v11 == int32(0) {
			v31 = F__current_thd(m)
			mBase = m.M
			v32 = v31
		} else {
			v32 = v11
		}
		if v24 != 0 {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 7168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 7164, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v35
		} else {
		}
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550156, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 7168, 4))) = v37
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550156, 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 7164, 4))) = v39
	} else {
	}
	v42 = F___pthread_mutex_lock(m, int32(27407508))
	mBase = m.M
	v43 = int32(27407496)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4))) = v45 + int32(1)
	for {
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407500, 0, 4)))
		if v53 != 0 {
			v57 = F___pthread_cond_timedwait(m, int32(27407444), int32(27407508), int32(0))
			mBase = m.M
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407500, 0, 4))) = int32(1)
	v61 = int32(27407444)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407444, 0, 4)))
	if v63 == int32(0) {
		v67 = F___private_cond_signal(m, v61, int32(-1))
		mBase = m.M
	} else {
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407444, 12, 4)))
		if v68 != 0 {
			v70 = int32(27407452)
			for {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407452, 0, 4)))
				v77 = base.AtomicRmwCmpxchg32(m, v70, int32(0), v73, v73+int32(1))
				if v73 != v77 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v70, int32(2147483647))
			mBase = m.M
		} else {
		}
	}
	v88 = F___pthread_mutex_unlock(m, int32(27407508))
	mBase = m.M
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v92 != 0 {
		v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
		if v92 == int32(0) {
			v99 = F__current_thd(m)
			mBase = m.M
			v100 = v99
		} else {
			v100 = v92
		}
		if v24 != 0 {
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 7168, 4))) = v105
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 7164, 4))) = v107
		} else {
		}
	} else {
	}
	m.G0 = v6 + int32(32)
	return
}
func F__ZN11Query_cache5flushEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN11Query_cache16lock_and_suspendEv(m)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	return
L5:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407404, 0, 4)))
	if v9 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v103 = F___pthread_mutex_lock(m, int32(27407508))
	mBase = m.M
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407500, 0, 4))) = v105
	v107 = int32(27407444)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407444, 0, 4)))
	if v109 == v105 {
		goto L40
	} else {
		goto L41
	}
L7:
	;
	F_my_hash_reset(m, int32(27407564))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407548, 0, 4)))
	if v16 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v19 = v16
	goto L10
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v25 = v19 + v20<<(uint(int32(4))%32) + int32(40)
	v28 = F___pthread_rwlock_trywrlock(m, v25)
	mBase = m.M
	if v28 != int32(10) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L6
L12:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407548, 0, 4)))
	F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m, int32(27407404), v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L37
	}
L13:
	;
	goto L12
L14:
	;
	v33 = int32(-100)
	goto L15
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v35 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v48 = F___pthread_rwlock_trywrlock(m, v25)
	mBase = m.M
	if v48 != int32(10) {
		goto L13
	} else {
		goto L23
	}
L17:
	;
	goto L16
L18:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v38 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v39 = base.AtomicFence(m)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v40 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v43 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v44 = base.AtomicFence(m)
	v46 = v33 + int32(2)
	if v46 != 0 {
		v33 = v46
		goto L15
	} else {
		goto L22
	}
L22:
	;
	goto L17
L23:
	;
	goto L24
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v54 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L13
L26:
	;
	v88 = F___pthread_rwlock_trywrlock(m, v25)
	mBase = m.M
	if v88 == int32(10) {
		goto L24
	} else {
		goto L36
	}
L27:
	;
	goto L28
L28:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v64 = base.AtomicRmwCmpxchg32(m, v25, int32(4), v60, v60+int32(1))
	if v60 != v64 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v67 = v54 | int32(-2147483648)
	v69 = base.AtomicRmwCmpxchg32(m, v25, int32(0), v54, v67)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v71 = F___timedwait(m, v25, v67)
	mBase = m.M
	goto L31
L30:
	;
	goto L29
L31:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v79 = base.AtomicRmwCmpxchg32(m, v25, int32(4), v75, v75-int32(1))
	if v75 != v79 {
		goto L31
	} else {
		goto L33
	}
L32:
	;
	if v71 == int32(0) {
		goto L26
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	if v71 != int32(27) {
		goto L13
	} else {
		goto L35
	}
L35:
	;
	goto L26
L36:
	;
	goto L25
L37:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407548, 0, 4)))
	if v100 != 0 {
		v19 = v100
		goto L10
	} else {
		goto L38
	}
L38:
	;
	goto L11
L39:
	;
	v133 = int32(27407496)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4)))
	v137 = v135 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4))) = v137
	if v137 != 0 {
		goto L49
	} else {
		goto L50
	}
L40:
	;
	v113 = F___private_cond_signal(m, v107, int32(1))
	mBase = m.M
	goto L39
L41:
	;
	goto L42
L42:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407444, 12, 4)))
	if v114 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v116 = int32(27407452)
	goto L46
L44:
	;
	goto L45
L45:
	;
	goto L39
L46:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407452, 0, 4)))
	v123 = base.AtomicRmwCmpxchg32(m, v116, int32(0), v119, v119+int32(1))
	if v119 != v123 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	F___wasilibc_futex_wake_wasix(m, v116, int32(1))
	mBase = m.M
	goto L45
L48:
	;
	goto L47
L49:
	;
	v149 = F___pthread_mutex_unlock(m, int32(27407508))
	mBase = m.M
	goto L3
L50:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v140 != int32(1) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F__ZN11Query_cache10free_cacheEv(m)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4))) = int32(2)
	goto L49
}
