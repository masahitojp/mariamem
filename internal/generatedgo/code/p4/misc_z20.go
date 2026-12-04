package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	v8 = m.G0
	v10 = v8 - int32(1056)
	m.G0 = v10
	v14 = F__Z21tablename_to_filenamePKcPcm(m, l2, v10+int32(544))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(1056)
	return v250
L2:
	;
	v245 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v245)
	v250 = v245
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v14 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if l5&int32(3) != 0 {
		v66 = l5
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if v66&int32(3) != 0 {
		goto L22
	} else {
		goto L23
	}
L7:
	;
	v27 = l3
	v28 = int32(8573974)
	goto L10
L8:
	;
	if v44 == int32(0) {
		v66 = l5
		goto L6
	} else {
		goto L14
	}
L9:
	;
	goto L8
L10:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v32 == int32(0) {
		v44 = int32(1)
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v44 = int32(0)
	goto L9
L12:
	;
	v35 = int32(1)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v32 == v37 {
		v27 = v27 + v35
		v28 = v28 + v35
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v48 = F_strlen(m, l3)
	mBase = m.M
	if base.Ui32(int32(63)) < base.Ui32(v48) {
		v66 = l5
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v57 = F_fn_format(m, v10+int32(32), l3, v10+int32(544), int32(27401568), int32(0))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v63 = F_access(m, v10+int32(32), int32(0))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if v63 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v65 = l5
	goto L20
L19:
	;
	v65 = int32(3)
	goto L20
L20:
	;
	v66 = v65
	goto L6
L21:
	;
	v108 = l0 + l1
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
	v112 = l1 - int32(3)
	if v112 == int32(0) {
		v130 = l0
		goto L40
	} else {
		goto L41
	}
L22:
	;
	goto L27
L23:
	;
	goto L24
L24:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v97 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L25:
	;
	goto L21
L26:
	;
	goto L25
L27:
	;
	v73 = v10 + int32(32)
	v74 = l3
	v75 = int32(511)
	goto L30
L29:
	;
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v91)
	goto L26
L30:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v77)
	if v77 == int32(0) {
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v81 = int32(1)
	v82 = v73 + v81
	v86 = v75 - v81
	if v86 != 0 {
		v73 = v82
		v74 = v74 + v81
		v75 = v86
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v100 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v100)
	goto L21
L35:
	;
	goto L36
L36:
	;
	v104 = F__Z21tablename_to_filenamePKcPcm(m, l3, v10+int32(32))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L3
	} else {
		goto L37
	}
L37:
	;
	if v104 == int32(0) {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	goto L21
L39:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130-int32(1))), 0, 1))))
	if v136 != int32(47) {
		goto L46
	} else {
		goto L47
	}
L40:
	;
	goto L39
L41:
	;
	v116 = l0
	v117 = v110
	v118 = v112
	goto L42
L42:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v120)
	if v120 == int32(0) {
		v130 = v116
		goto L40
	} else {
		goto L44
	}
L43:
	;
	v130 = v125
	goto L40
L44:
	;
	v124 = int32(1)
	v125 = v116 + v124
	v129 = v118 - v124
	if v129 != 0 {
		v116 = v125
		v117 = v117 + v124
		v118 = v129
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v139 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v139)
	v143 = v130 + int32(1)
	goto L48
L47:
	;
	v143 = v130
	goto L48
L48:
	;
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v144
	v150 = v10 + int32(544)
	v151 = int32(16)
	v154 = m.G0
	v156 = v154 - v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4))) = v10 + v151
	if v150 == v144 {
		v186 = v143
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v193 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 2))) = uint16(v193)
	v195 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l4
	v199 = v186 + int32(1)
	v202 = v10 + int32(32)
	v204 = m.G0
	v206 = v204 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 12, 4))) = v10
	if v202 == v195 {
		v236 = v199
		goto L64
	} else {
		goto L65
	}
L50:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v191)
	goto L49
L51:
	;
	v160 = v143 + (v108 - v143 - int32(2))
	v161 = v143
	v163 = v150
	goto L52
L52:
	;
	if v161 == v160 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v186 = v167
	goto L50
L54:
	;
	v186 = v160
	goto L50
L55:
	;
	goto L56
L56:
	;
	v167 = v161
	v169 = v163
	goto L58
L57:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4))) = v181 + int32(4)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	if v185 != 0 {
		v161 = v167
		v163 = v185
		goto L52
	} else {
		goto L62
	}
L58:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v172)
	if v172 == int32(0) {
		goto L57
	} else {
		goto L60
	}
L59:
	;
	v186 = v160
	goto L50
L60:
	;
	v176 = int32(1)
	v179 = v167 + v176
	if v179 != v160 {
		v167 = v179
		v169 = v169 + v176
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	goto L53
L63:
	;
	v250 = v236 - l0
	goto L1
L64:
	;
	v241 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v241)
	goto L63
L65:
	;
	v210 = v199 + (v108 - v199)
	v211 = v199
	v213 = v202
	goto L66
L66:
	;
	if v211 == v210 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v236 = v217
	goto L64
L68:
	;
	v236 = v210
	goto L64
L69:
	;
	goto L70
L70:
	;
	v217 = v211
	v219 = v213
	goto L72
L71:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 12, 4))) = v231 + int32(4)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	if v235 != 0 {
		v211 = v217
		v213 = v235
		goto L66
	} else {
		goto L76
	}
L72:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v222)
	if v222 == int32(0) {
		goto L71
	} else {
		goto L74
	}
L73:
	;
	v236 = v210
	goto L64
L74:
	;
	v226 = int32(1)
	v229 = v217 + v226
	if v229 != v210 {
		v217 = v229
		v219 = v219 + v226
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	goto L67
}
func F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v2 = l1
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 == int32(0) {
		m.G0 = v6 + int32(16)
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))) = uint8(v2)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
		v26 = F_my_pwrite(m, v15, v6+int32(15), int32(1), base.I64_extend_i32_u(v12*v20+int32(2)), int32(20))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			if v26 != 0 {
				m.G0 = v6 + int32(16)
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
				v31 = F_my_sync(m, v29, int32(16))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					m.G0 = v6 + int32(16)
					return
				}
			}
		}
	}
}
func F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v8 = m.G0
	v10 = v8 - int32(656)
	m.G0 = v10
	v12 = F_strlen(m, l2)
	mBase = m.M
	v13 = F__Z16pars_info_createv(m)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v18 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v18)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		if v20 == v18 {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824400), int32(8704747), int32(88))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v13, int32(8699204), int32(12387), l3)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v13, int32(8637849), l2, v12)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(8768466)
					F__Z18fts_get_table_namePK11fts_table_tPcb(m, l1, v10, int32(0))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v13, int32(8637301), v10)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v44 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, l1, v13, int32(8803260))
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8617710)
								v48 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, l0, v44)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									F__Z14que_graph_freeP10que_fork_t(m, v44)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(656)
										return v48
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
func F__Z20pars_fetch_statementP10sym_node_tS0_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v190 int32
	_ = v190
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	v4 = int32(0)
	if base.B2i32(l1 == v4) == base.B2i32(l2 != v4) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8869248), int32(8702836), int32(1651))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L10
	} else {
		goto L53
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739678), int32(8702836), int32(1645))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L10
	} else {
		goto L52
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = int32(0)
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8699254), int32(8702836), int32(1638))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L10
	} else {
		goto L51
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(24))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
	v24 = v22 + int32(48)
	if base.Ui32(v19) < base.Ui32(v24) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8699212), int32(8702836), int32(1618))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L10
	} else {
		goto L50
	}
L7:
	;
	v27 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v15, int32(48))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v36 = v16
	v37 = v24
	v38 = v22
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(36))), 0, 4))) = v37
	v42 = v36 + v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(24)
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), l0)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L12
	}
L10:
	;
	return int32(0)
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(36))), 0, 4)))
	v36 = v27
	v37 = v33 + int32(48)
	v38 = v33
	goto L9
L12:
	;
	if l1 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v164 != v79 {
		goto L1
	} else {
		goto L49
	}
L14:
	;
	v154 = int32(0)
	v155 = v81
	goto L46
L15:
	;
	v51 = l1
	goto L18
L16:
	;
	goto L17
L17:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), l2)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L10
	} else {
		goto L27
	}
L18:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), v51)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L10
	} else {
		goto L20
	}
L19:
	;
	v61 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = l1
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 68, 4)))
	if v66 != int32(97) {
		goto L2
	} else {
		goto L22
	}
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8))), 0, 4)))
	if v60 != 0 {
		v51 = v60
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v69
	v72 = l1
	v74 = v61
	goto L23
L23:
	;
	v79 = v74 + int32(1)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	if v80 != 0 {
		v72 = v80
		v74 = v79
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 4)))
	if v81 != 0 {
		goto L14
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v164 = int32(0)
	goto L13
L27:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v88 == int32(0) {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	if v91 == int32(0) {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(8))), 0, 4)))
	if v96 == int32(0) {
		goto L3
	} else {
		goto L30
	}
L30:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v103 = v96
	v105 = v101
	goto L31
L31:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v113 == int32(0) {
		v136 = v112
		v137 = v113
		goto L34
	} else {
		goto L35
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v105
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 68, 4)))
	if v146 != int32(97) {
		goto L2
	} else {
		goto L45
	}
L33:
	;
	if v137-v136 != 0 {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	goto L33
L35:
	;
	if v112 != v113 {
		v136 = v112
		v137 = v113
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v117 = int32(1)
	v121 = v109 + v117
	v122 = v99 + v117
	goto L37
L37:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v126 == int32(0) {
		v136 = v125
		v137 = v126
		goto L34
	} else {
		goto L39
	}
L38:
	;
	v136 = v125
	v137 = v126
	goto L34
L39:
	;
	v129 = int32(1)
	if v125 == v126 {
		v121 = v121 + v129
		v122 = v122 + v129
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v141 = v103 - int32(1)
	if v141 != 0 {
		v103 = v141
		v105 = v105 + v100
		goto L31
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L32
L44:
	;
	goto L3
L45:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v149
	return v42
L46:
	;
	v161 = v154 + int32(1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	if v162 != 0 {
		v154 = v161
		v155 = v162
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v164 = v161
	goto L13
L48:
	;
	goto L47
L49:
	;
	return v42
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z20throw_bounds_warningP3THDPKcbd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	if l2 != 0 {
		v18 = F_my_gcvt(m, l3, int32(1), int32(63), v11+int32(32), int32(0))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
			v24 = v22 & int64(4194304)
			if v24 != int64(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v11 + int32(32)
				F_my_error(m, int32(1231), int32(0), v11)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v52 = base.I32_wrap_i64(int64(base.Ui64(v24) >> (uint(int64(22)) % 64)))
					m.G0 = v11 + int32(96)
					return v52
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v11 + int32(32)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1292), v39, v11+int32(16))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					v52 = base.I32_wrap_i64(int64(base.Ui64(v24) >> (uint(int64(22)) % 64)))
					m.G0 = v11 + int32(96)
					return v52
				}
			}
		}
	} else {
		v52 = int32(0)
		m.G0 = v11 + int32(96)
		return v52
	}
}
