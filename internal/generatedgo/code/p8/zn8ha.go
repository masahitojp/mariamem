package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8ha_maria10store_lockEP3THDPP16st_thr_lock_data13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	if l3 == int32(-1) {
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1156, 4)))
		if v11 != 0 {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			if l3 <= int32(5) {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9620, 4)))
				if v16 == int32(2) {
					v52 = l3
				} else {
					switch v13 {
					case 0, 3:
						v52 = l3
					case 1, 2:
						v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
						if v21&int32(4) == int32(0) {
							v52 = l3
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
							if v28 != int32(1) {
								v52 = int32(6)
							} else {
								v52 = l3
							}
						}
					default:
						if v13 != int32(32) {
							v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
							if v21&int32(4) == int32(0) {
								v52 = l3
							} else {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
								if v28 != int32(1) {
									v52 = int32(6)
								} else {
									v52 = l3
								}
							}
						} else {
							v52 = l3
						}
					}
				}
			} else {
				if l3 != int32(8) {
					v52 = l3
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
					v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
					if v35 == int64(0) {
						v52 = int32(13)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4080, 4)))
						if base.B2i32(v13 == int32(6))&base.B2i32(v40 == int32(2)) != 0 {
							v52 = int32(13)
						} else {
							v44 = int32(8)
							if v13 != int32(30) {
								v52 = v44
							} else {
								if v40 != int32(1) {
									v52 = v44
								} else {
									v52 = int32(13)
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1156, 4))) = v52
		}
	}
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v60 + int32(1124)
	return l2 + int32(4)
}
func F__ZN8ha_maria15disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l2 == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 288, 8))) = int64(0)
		v29 = int32(0)
		m.G0 = v7 + int32(16)
		return v29
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = l1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v21 = F_maria_extra(m, v17, int32(16), v7+int32(8))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v26 = F__ZN8ha_maria4infoEj(m, l0, int32(8))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v29 = int32(0)
				m.G0 = v7 + int32(16)
				return v29
			}
		}
	}
}
func F__ZN8ha_maria15end_bulk_insertEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155, v155__h uint64
	_, _ = v155, v155__h
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v187 int64
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	v2 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1546, 1))))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	if v16 == v2 {
		v91 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v91 != 0 {
		goto L27
	} else {
		goto L28
	}
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 892, 4)))
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = v2
	v25 = v19
	v27 = int32(0)
	v28 = v14
	v29 = v2
	goto L6
L4:
	;
	v65 = v2
	v75 = v16
	goto L5
L5:
	;
	F_my_free(m, v75)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L14
	} else {
		goto L26
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	v34 = v33 + v27
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	v65 = v54
	v75 = v63
	goto L5
L8:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1546, 1))))
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v54 = v23
	v55 = v25
	v56 = v28
	goto L10
L10:
	;
	v60 = v29 + int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 892, 4)))
	if base.Ui32(v60) < base.Ui32(v61) {
		v23 = v54
		v25 = v55
		v27 = v27 + int32(340)
		v28 = v56
		v29 = v60
		goto L6
	} else {
		goto L25
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(328))), 0, 4))) = int32(0)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	v42 = v41
	goto L13
L12:
	;
	v42 = v33
	goto L13
L13:
	;
	v45 = F_delete_tree(m, v42+v27, base.I32_extend8_s(v28))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	if v23 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v49 = v23
	goto L18
L17:
	;
	v49 = v45
	goto L18
L18:
	;
	if v45 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v50 = v49
	goto L21
L20:
	;
	v50 = v23
	goto L21
L21:
	;
	if v45 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v52 = int32(1)
	goto L24
L23:
	;
	v52 = v28
	goto L24
L24:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v54 = v50
	v55 = v53
	v56 = v52
	goto L10
L25:
	;
	goto L7
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = int32(0)
	v91 = v65
	goto L1
L27:
	;
	v92 = m.G1
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(368))), 0, 4)))
	goto L30
L28:
	;
	v98 = v14
	v99 = v2
	goto L29
L29:
	;
	v100 = int32(1)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v105 = F_maria_extra(m, v102, int32(4), int32(0))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L14
	} else {
		goto L31
	}
L30:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v98 = int32(1)
	v99 = v96
	goto L29
L31:
	;
	if v105 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v107 = v100
	goto L34
L33:
	;
	v107 = v98
	goto L34
L34:
	;
	if v91 != 0 {
		v116 = v91
		v117 = v107
		v118 = v99
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v119 = int32(0)
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1277, 1))))
	if v120 == v119 {
		v219 = v116
		v220 = v119
		v223 = v100
		v224 = v118
		goto L39
	} else {
		goto L40
	}
L36:
	;
	if v105 == int32(0) {
		v116 = v91
		v117 = v107
		v118 = v99
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v110 = m.G1
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(368))), 0, 4)))
	goto L38
L38:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v116 = v105
	v117 = int32(1)
	v118 = v114
	goto L35
L39:
	;
	if v117 != 0 {
		v239 = v219
		v241 = v224
		goto L54
	} else {
		goto L55
	}
L40:
	;
	v124 = m.G0
	v126 = v124 - int32(512)
	m.G0 = v126
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 552, 4)))
	if v130 != 0 {
		v194 = int32(0)
		goto L41
	} else {
		goto L42
	}
L41:
	;
	m.G0 = v126 + int32(512)
	if v194 == int32(0) {
		v219 = v116
		v220 = v119
		v223 = v100
		v224 = v118
		goto L39
	} else {
		goto L48
	}
L42:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 32, 4)))
	v132 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 104, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 88, 4))) = int32(-1)
	v139 = int32(8953159)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v126+int32(88), v132, v139, v139, int32(10), v132, int32(8703411), int32(1114))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L14
	} else {
		goto L43
	}
L43:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 2128, 4)))
	v153 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v131+int32(296), v126+int32(88), base.F64_convert_i32_u(v151))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L14
	} else {
		goto L44
	}
L44:
	;
	if v153 != 0 {
		v194 = v153
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v155, v155__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v126, int32(68), v155, v155__h)
	base.Simd_p_v128_store(m, v126, int32(52), v155, v155__h)
	v161 = int32(8724865)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4))) = v161
	v163 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 84, 4))) = v163
	v166 = F_strlen(m, v161)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 760, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 84, 1))) = uint8(base.B2i32(v170 != v163))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 440, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L14
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 44, 4))) = v176
	v179 = F_strlen(m, v176)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 48, 4))) = v179
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	base.Simd_p_fx282(m, v182, v126)
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 8))) = v187
	F__Z14backup_log_ddlPK15backup_log_info(m, v126+int32(12))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L14
	} else {
		goto L47
	}
L47:
	;
	v194 = v153
	goto L41
L48:
	;
	if v116 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v202 = m.G1
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(368))), 0, 4)))
	goto L52
L50:
	;
	v208 = v116
	v209 = v118
	goto L51
L51:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v212 = int32(2)
	v214 = F__ma_flush_table_files(m, v210, int32(3), v212, v212)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L14
	} else {
		goto L53
	}
L52:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v208 = int32(1)
	v209 = v206
	goto L51
L53:
	;
	v219 = v208
	v220 = int32(1)
	v223 = int32(0)
	v224 = v209
	goto L39
L54:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1277, 1))))
	if v242 != 0 {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 1))))
	if v225 != int32(1) {
		v239 = v219
		v241 = v224
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v229 = F__ZN8ha_maria14enable_indexesE6BitmapILj64EEb(m, l0, int64(0), v223)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L14
	} else {
		goto L57
	}
L57:
	;
	if v219 != 0 {
		v239 = v219
		v241 = v224
		goto L54
	} else {
		goto L58
	}
L58:
	;
	if v229 == int32(0) {
		v239 = v219
		v241 = v224
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v233 = m.G1
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+int32(368))), 0, 4)))
	goto L60
L60:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v239 = int32(1)
	v241 = v237
	goto L54
L61:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v246 = F__ma_reenable_logging_for_table(m, v243, base.B2i32(v242 == int32(2)))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L14
	} else {
		goto L64
	}
L62:
	;
	v261 = v239
	v263 = v241
	goto L63
L63:
	;
	if v223 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	if v239 != 0 {
		v257 = v239
		v258 = v241
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1277, 1))) = uint8(v259)
	v261 = v257
	v263 = v258
	goto L63
L66:
	;
	if v220|base.B2i32(v246 == int32(0)) != 0 {
		v257 = v239
		v258 = v241
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v251 = m.G1
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(368))), 0, 4)))
	goto L68
L68:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v257 = int32(1)
	v258 = v255
	goto L65
L69:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v267 = F_maria_delete_all_rows(m, v266)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L14
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v269 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 1))) = uint8(v269)
	if v261 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L71
L73:
	;
	v271 = m.G1
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(368))), 0, 4)))
	goto L76
L74:
	;
	goto L75
L75:
	;
	return v263
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = v263
	goto L75
}
func F__ZN8ha_maria15implicit_commitEP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	if v15 == v3 {
		v185 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v185
L2:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407400, 0, 1))))
	if v19 == int32(0) {
		v185 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v22<<(uint(int32(5))%32))), 7552, 4)))
	goto L4
L4:
	;
	if v26 == int32(0) {
		v185 = v3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l1 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 4))) = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v35
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	switch v29 - int32(1) {
	case 0, 2:
		v185 = v3
		goto L1
	default:
		goto L6
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v12 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = int32(0)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v44 = F_ma_commit(m, v26)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v48 = int32(197)
	goto L15
L14:
	;
	v48 = int32(0)
	goto L15
L15:
	;
	if l1 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	F_thd_set_ha_data(m, l0, v53, int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L11
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v86 = F_trnman_new_trn(m, v83+int32(184))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L11
	} else {
		goto L28
	}
L19:
	;
	if v51 == int32(0) {
		v185 = v48
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v60 = v51
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 8))) = int64(0)
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 672, 8)))
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 680, 8)))
	if v73 != v74 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v185 = v48
	goto L1
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 680, 8))) = v73
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1164, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1328, 4)))
	m.T0[v79].(func(*base.Module, int32))(m, v78)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L11
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v70 != 0 {
		v60 = v70
		goto L21
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	goto L22
L28:
	;
	if v86 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	F_thd_set_ha_data(m, l0, v92, int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L11
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	F_thd_set_ha_data(m, l0, v131, v86)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L11
	} else {
		goto L43
	}
L32:
	;
	if v90 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v97 = v90
	goto L36
L34:
	;
	goto L35
L35:
	;
	v185 = int32(128)
	goto L1
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4))) = int32(0)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 8))) = int64(0)
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 672, 8)))
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 680, 8)))
	if v110 != v111 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L35
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 680, 8))) = v110
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1164, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1328, 4)))
	m.T0[v116].(func(*base.Module, int32))(m, v115)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L11
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v107 != 0 {
		v97 = v107
		goto L36
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	goto L37
L43:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v134 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v136 = v86 + int32(40)
	v138 = v134
	v142 = v48
	goto L47
L45:
	;
	v175 = v48
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 4))) = v32
	v185 = v175
	goto L1
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = int32(0)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 8))) = int64(0)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 1539, 1))))
	if v152 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v175 = v168
	goto L46
L49:
	;
	if v148 != 0 {
		v138 = v148
		v142 = v168
		goto L47
	} else {
		goto L60
	}
L50:
	;
	v154 = F__ma_setup_live_state(m, v138)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L11
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v86
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
	if v158 != 0 {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	if v154 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v156 = int32(128)
	goto L56
L55:
	;
	v156 = v142
	goto L56
L56:
	;
	v168 = v156
	goto L49
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4))) = v138 + int32(8)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v164 = v162
	goto L59
L58:
	;
	v164 = int32(0)
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v138
	v168 = v142
	goto L49
L60:
	;
	goto L48
}
func F__ZN8ha_maria17check_for_upgradeEP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 420, 4)))
	if base.Ui32(v5-int32(1)) <= base.Ui32(int32(100508)) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 956, 1))))
		if v13&int32(1) != 0 {
			v17 = int32(-11)
		} else {
			v17 = int32(0)
		}
	} else {
		v17 = int32(0)
	}
	return v17
}
func F__ZN8ha_maria18update_create_infoEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v6 = F__ZN8ha_maria4infoEj(m, l0, int32(72))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 1))))
		if v8&int32(1) == int32(0) {
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v13
		} else {
		}
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v15
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1268, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
		if v19 == int32(0) {
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v22 != 0 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
				if v23 != 0 {
					v26 = v23
				} else {
					v25 = F__current_thd(m)
					mBase = m.M
					v26 = v25
				}
			} else {
				v25 = F__current_thd(m)
				mBase = m.M
				v26 = v25
			}
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			if v28 == int32(3) {
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1480, 4)))
				if base.Ui32(v34) <= base.Ui32(int32(3)) {
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16006940, 1))))
					v38 = v37
				} else {
					v38 = int32(-1)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = v38
			}
		}
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
		if v42 == int32(0) {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1356, 4)))
			if v49&int32(2048) != 0 {
				v52 = int32(2)
			} else {
				v52 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4))) = v52
		} else {
		}
		return
	}
}
func F__ZN8ha_maria21multi_range_read_initEP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer(m, l0+int32(1280), l0, l1, l2, l3, l4, l5)
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN8ha_maria4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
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
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396648, 0, 8)))
	if v15&int64(15) == int64(0) {
		v20 = l3
	} else {
		v20 = l3 | int32(16)
	}
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395713, 0, 1))))
	if v24 != 0 {
		v25 = v20 | int32(1073741824)
	} else {
		v25 = v20
	}
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 848, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		v34 = F_maria_open(m, l1, l2, v25|int32(64))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v34
			if v34 == int32(0) {
				v39 = m.G1
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(368))), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				if v43 == int32(132) {
					v46 = m.G1
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(372))), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545440, 0, 4)))
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v49, int32(0), int32(1194), v53)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						v56 = m.G1
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(368))), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
						if v60 != 0 {
							v261 = m.G1
							v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(368))), 0, 4)))
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
							return v265
						} else {
							return int32(-1)
						}
					}
				} else {
					v56 = m.G1
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(368))), 0, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
					if v60 != 0 {
						v261 = m.G1
						v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(368))), 0, 4)))
						v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
						return v265
					} else {
						return int32(-1)
					}
				}
			} else {
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395713, 0, 1))))
				if v64 != 0 {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1356, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1356, 4))) = v66 | int32(65536)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v72 = v70
				} else {
					v72 = v34
				}
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1328, 4))) = int32(926)
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 592, 4))) = v77
				if v25&int32(6) != 0 {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v84 = F_maria_extra(m, v81, int32(13), int32(0))
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						v87 = F__ZN8ha_maria4infoEj(m, l0, int32(26))
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							if v25&int32(1) == int32(0) {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v96 = F_maria_extra(m, v93, int32(12), int32(0))
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1480, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = v100
									if v100 != 0 {
										v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v102 | int64(8)
									} else {
									}
									v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
									v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 992, 1))))
									if v110 != 0 {
										v111 = int64(288230376151711744)
									} else {
										v111 = int64(16385)
									}
									v112 = v106 | v111
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v112
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1356, 4)))
									if v115&int32(36) != 0 {
										v119 = v112 | int64(274877906944)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v119
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1356, 4)))
										v123 = v121
										v124 = v119
										v125 = v122
									} else {
										v123 = v114
										v124 = v112
										v125 = v115
									}
									if v125&int32(2048) == int32(0) {
										v137 = v123
										v138 = v124
									} else {
										v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 992, 1))))
										if v130 == int32(0) {
											v137 = v123
											v138 = v124
										} else {
											v134 = v124 | int64(72057594037927936)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v134
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
											v137 = v136
											v138 = v134
										}
									}
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1480, 4)))
									if v139 != 0 {
									} else {
										v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1532, 1))))
										if v140 == int32(0) {
											v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1531, 1))))
											if v143 == int32(0) {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
											}
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
										}
									}
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 644, 4)))
									if v151 != 0 {
										v156 = int32(46)
										v157 = int32(0)
										v159 = v149
										v161 = int32(0)
										for {
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 112, 4)))
											v167 = v166 + v157
											v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1, 1))))
											if v168&int32(64) != 0 {
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1120, 4)))
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(68))), 0, 4)))
												v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v156+int32(34))), 0, 4))) = v180
												v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 112, 4)))
												v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v185 = v184
												v186 = v183
											} else {
												v185 = v165
												v186 = v166
											}
											v188 = int32(28)
											v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1120, 4)))
											v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v156)), 0, 2))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v186+v188)), 0, 4))) = v193
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 260, 4)))
											v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 112, 4)))
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v157+v188)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v157+v188)), 0, 4))) = v205
											v212 = v161 + int32(1)
											v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
											v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 644, 4)))
											if base.Ui32(v212) < base.Ui32(v215) {
												v156 = v156 + int32(116)
												v157 = v157 + int32(120)
												v159 = v213
												v161 = v212
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									v228 = m.G1
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(0)
									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
									v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1444, 4)))
									if v236 != int32(1) {
									} else {
										if v25&int32(4) != 0 {
										} else {
											v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1541, 1))))
											if v241 == int32(0) {
											} else {
												v244 = int32(27398264)
												v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4))) = v246 + int32(1)
											}
										}
									}
									v261 = m.G1
									v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(368))), 0, 4)))
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
									return v265
								}
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1480, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = v100
								if v100 != 0 {
									v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v102 | int64(8)
								} else {
								}
								v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 992, 1))))
								if v110 != 0 {
									v111 = int64(288230376151711744)
								} else {
									v111 = int64(16385)
								}
								v112 = v106 | v111
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v112
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1356, 4)))
								if v115&int32(36) != 0 {
									v119 = v112 | int64(274877906944)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v119
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1356, 4)))
									v123 = v121
									v124 = v119
									v125 = v122
								} else {
									v123 = v114
									v124 = v112
									v125 = v115
								}
								if v125&int32(2048) == int32(0) {
									v137 = v123
									v138 = v124
								} else {
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 992, 1))))
									if v130 == int32(0) {
										v137 = v123
										v138 = v124
									} else {
										v134 = v124 | int64(72057594037927936)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v134
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
										v137 = v136
										v138 = v134
									}
								}
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1480, 4)))
								if v139 != 0 {
								} else {
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1532, 1))))
									if v140 == int32(0) {
										v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1531, 1))))
										if v143 == int32(0) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
									}
								}
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 644, 4)))
								if v151 != 0 {
									v156 = int32(46)
									v157 = int32(0)
									v159 = v149
									v161 = int32(0)
									for {
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 112, 4)))
										v167 = v166 + v157
										v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1, 1))))
										if v168&int32(64) != 0 {
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1120, 4)))
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(68))), 0, 4)))
											v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v156+int32(34))), 0, 4))) = v180
											v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 112, 4)))
											v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v185 = v184
											v186 = v183
										} else {
											v185 = v165
											v186 = v166
										}
										v188 = int32(28)
										v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1120, 4)))
										v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v156)), 0, 2))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v186+v188)), 0, 4))) = v193
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
										v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 260, 4)))
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 112, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v157+v188)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v157+v188)), 0, 4))) = v205
										v212 = v161 + int32(1)
										v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 644, 4)))
										if base.Ui32(v212) < base.Ui32(v215) {
											v156 = v156 + int32(116)
											v157 = v157 + int32(120)
											v159 = v213
											v161 = v212
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v228 = m.G1
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(0)
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
								v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1444, 4)))
								if v236 != int32(1) {
								} else {
									if v25&int32(4) != 0 {
									} else {
										v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1541, 1))))
										if v241 == int32(0) {
										} else {
											v244 = int32(27398264)
											v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4))) = v246 + int32(1)
										}
									}
								}
								v261 = m.G1
								v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(368))), 0, 4)))
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
								return v265
							}
						}
					}
				} else {
					v87 = F__ZN8ha_maria4infoEj(m, l0, int32(26))
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						if v25&int32(1) == int32(0) {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v96 = F_maria_extra(m, v93, int32(12), int32(0))
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
								return int32(0)
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1480, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = v100
								if v100 != 0 {
									v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v102 | int64(8)
								} else {
								}
								v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 992, 1))))
								if v110 != 0 {
									v111 = int64(288230376151711744)
								} else {
									v111 = int64(16385)
								}
								v112 = v106 | v111
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v112
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1356, 4)))
								if v115&int32(36) != 0 {
									v119 = v112 | int64(274877906944)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v119
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1356, 4)))
									v123 = v121
									v124 = v119
									v125 = v122
								} else {
									v123 = v114
									v124 = v112
									v125 = v115
								}
								if v125&int32(2048) == int32(0) {
									v137 = v123
									v138 = v124
								} else {
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 992, 1))))
									if v130 == int32(0) {
										v137 = v123
										v138 = v124
									} else {
										v134 = v124 | int64(72057594037927936)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v134
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
										v137 = v136
										v138 = v134
									}
								}
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1480, 4)))
								if v139 != 0 {
								} else {
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1532, 1))))
									if v140 == int32(0) {
										v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1531, 1))))
										if v143 == int32(0) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
									}
								}
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 644, 4)))
								if v151 != 0 {
									v156 = int32(46)
									v157 = int32(0)
									v159 = v149
									v161 = int32(0)
									for {
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 112, 4)))
										v167 = v166 + v157
										v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1, 1))))
										if v168&int32(64) != 0 {
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1120, 4)))
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(68))), 0, 4)))
											v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v156+int32(34))), 0, 4))) = v180
											v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 112, 4)))
											v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v185 = v184
											v186 = v183
										} else {
											v185 = v165
											v186 = v166
										}
										v188 = int32(28)
										v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1120, 4)))
										v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v156)), 0, 2))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v186+v188)), 0, 4))) = v193
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
										v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 260, 4)))
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 112, 4)))
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v157+v188)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v157+v188)), 0, 4))) = v205
										v212 = v161 + int32(1)
										v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 644, 4)))
										if base.Ui32(v212) < base.Ui32(v215) {
											v156 = v156 + int32(116)
											v157 = v157 + int32(120)
											v159 = v213
											v161 = v212
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v228 = m.G1
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(0)
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
								v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1444, 4)))
								if v236 != int32(1) {
								} else {
									if v25&int32(4) != 0 {
									} else {
										v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1541, 1))))
										if v241 == int32(0) {
										} else {
											v244 = int32(27398264)
											v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4))) = v246 + int32(1)
										}
									}
								}
								v261 = m.G1
								v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(368))), 0, 4)))
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
								return v265
							}
						} else {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1480, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = v100
							if v100 != 0 {
								v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v102 | int64(8)
							} else {
							}
							v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
							v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 992, 1))))
							if v110 != 0 {
								v111 = int64(288230376151711744)
							} else {
								v111 = int64(16385)
							}
							v112 = v106 | v111
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v112
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1356, 4)))
							if v115&int32(36) != 0 {
								v119 = v112 | int64(274877906944)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v119
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1356, 4)))
								v123 = v121
								v124 = v119
								v125 = v122
							} else {
								v123 = v114
								v124 = v112
								v125 = v115
							}
							if v125&int32(2048) == int32(0) {
								v137 = v123
								v138 = v124
							} else {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 992, 1))))
								if v130 == int32(0) {
									v137 = v123
									v138 = v124
								} else {
									v134 = v124 | int64(72057594037927936)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v134
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
									v137 = v136
									v138 = v134
								}
							}
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1480, 4)))
							if v139 != 0 {
							} else {
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1532, 1))))
								if v140 == int32(0) {
									v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1531, 1))))
									if v143 == int32(0) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v138 | int64(2199023255552)
								}
							}
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 644, 4)))
							if v151 != 0 {
								v156 = int32(46)
								v157 = int32(0)
								v159 = v149
								v161 = int32(0)
								for {
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 112, 4)))
									v167 = v166 + v157
									v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1, 1))))
									if v168&int32(64) != 0 {
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1120, 4)))
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(68))), 0, 4)))
										v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v156+int32(34))), 0, 4))) = v180
										v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 112, 4)))
										v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v185 = v184
										v186 = v183
									} else {
										v185 = v165
										v186 = v166
									}
									v188 = int32(28)
									v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
									v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1120, 4)))
									v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v156)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v186+v188)), 0, 4))) = v193
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
									v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 260, 4)))
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 112, 4)))
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v157+v188)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v157+v188)), 0, 4))) = v205
									v212 = v161 + int32(1)
									v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 644, 4)))
									if base.Ui32(v212) < base.Ui32(v215) {
										v156 = v156 + int32(116)
										v157 = v157 + int32(120)
										v159 = v213
										v161 = v212
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v228 = m.G1
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(0)
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1444, 4)))
							if v236 != int32(1) {
							} else {
								if v25&int32(4) != 0 {
								} else {
									v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1541, 1))))
									if v241 == int32(0) {
									} else {
										v244 = int32(27398264)
										v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4))) = v246 + int32(1)
									}
								}
							}
							v261 = m.G1
							v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(368))), 0, 4)))
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
							return v265
						}
					}
				}
			}
		}
	}
}
func F__ZN8ha_maria5extraE17ha_extra_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if l1 == int32(7) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398200, 0, 4)))
		if v12&int32(2048) != 0 {
			v58 = v3
			return v58
		} else {
			if l1 == int32(14) {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 733, 1))))
				if v19 != 0 {
					v58 = v3
					return v58
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
					if v21 == int32(0) {
						v49 = v7
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
						if v25 == int32(0) {
							v49 = v7
						} else {
							v29 = l1 - int32(27)
							if base.Ui32(int32(21)) < base.Ui32(v29) {
								v49 = v7
							} else {
								if int32(1)<<(uint(v29)%32)&int32(2129921) == int32(0) {
									v49 = v7
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v40<<(uint(int32(5))%32))), 7552, 4)))
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v44
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v49 = v47
								}
							}
						}
					}
					v52 = F_maria_extra(m, v49, l1, int32(0))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v8
						v58 = v52
						return v58
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
				if v21 == int32(0) {
					v49 = v7
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
					if v25 == int32(0) {
						v49 = v7
					} else {
						v29 = l1 - int32(27)
						if base.Ui32(int32(21)) < base.Ui32(v29) {
							v49 = v7
						} else {
							if int32(1)<<(uint(v29)%32)&int32(2129921) == int32(0) {
								v49 = v7
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v40<<(uint(int32(5))%32))), 7552, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v44
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v49 = v47
							}
						}
					}
				}
				v52 = F_maria_extra(m, v49, l1, int32(0))
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v8
					v58 = v52
					return v58
				}
			}
		}
	} else {
		if l1 == int32(14) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 733, 1))))
			if v19 != 0 {
				v58 = v3
				return v58
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
				if v21 == int32(0) {
					v49 = v7
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
					if v25 == int32(0) {
						v49 = v7
					} else {
						v29 = l1 - int32(27)
						if base.Ui32(int32(21)) < base.Ui32(v29) {
							v49 = v7
						} else {
							if int32(1)<<(uint(v29)%32)&int32(2129921) == int32(0) {
								v49 = v7
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v40<<(uint(int32(5))%32))), 7552, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v44
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v49 = v47
							}
						}
					}
				}
				v52 = F_maria_extra(m, v49, l1, int32(0))
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v8
					v58 = v52
					return v58
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
			if v21 == int32(0) {
				v49 = v7
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
				if v25 == int32(0) {
					v49 = v7
				} else {
					v29 = l1 - int32(27)
					if base.Ui32(int32(21)) < base.Ui32(v29) {
						v49 = v7
					} else {
						if int32(1)<<(uint(v29)%32)&int32(2129921) == int32(0) {
							v49 = v7
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v40<<(uint(int32(5))%32))), 7552, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v44
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v49 = v47
						}
					}
				}
			}
			v52 = F_maria_extra(m, v49, l1, int32(0))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v8
				v58 = v52
				return v58
			}
		}
	}
}
func F__ZN8ha_maria5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v2 = int32(0)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1196, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1188, 4))) = v2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1121, 1))) = uint8(v2)
	F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1280))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v17 = F_maria_reset(m, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			return v17
		}
	}
}
func F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v72 int32
	_ = v72
	var v83 int64
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v158 int64
	_ = v158
	var v168 int32
	_ = v168
	var v170 int64
	_ = v170
	var v174 int32
	_ = v174
	var v184 int64
	_ = v184
	var v185 int64
	_ = v185
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int64
	_ = v226
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int64
	_ = v328
	var v334 int64
	_ = v334
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int64
	_ = v395
	var v405 int32
	_ = v405
	var v406 int64
	_ = v406
	var v407 int64
	_ = v407
	var v411 int32
	_ = v411
	var v415 int64
	_ = v415
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v430 int64
	_ = v430
	var v431 int64
	_ = v431
	var v437 int64
	_ = v437
	var v448 int64
	_ = v448
	var v449 int64
	_ = v449
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v605 int64
	_ = v605
	var v608 int64
	_ = v608
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v769 int32
	_ = v769
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v797 int32
	_ = v797
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v811 int32
	_ = v811
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v842 int64
	_ = v842
	var v845 int64
	_ = v845
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v872 int32
	_ = v872
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1011 int32
	_ = v1011
	var v1026 int32
	_ = v1026
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1064 int32
	_ = v1064
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1092 int32
	_ = v1092
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1101 int32
	_ = v1101
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1121 int32
	_ = v1121
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1158 int64
	_ = v1158
	var v1162 int64
	_ = v1162
	var v1166 int64
	_ = v1166
	var v1170 int64
	_ = v1170
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1239 int64
	_ = v1239
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1257 int32
	_ = v1257
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1266 int64
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1308 int32
	_ = v1308
	var v1316 int32
	_ = v1316
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1372 int64
	_ = v1372
	var v1374 int32
	_ = v1374
	var v1375 int64
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1379 int64
	_ = v1379
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1400 int32
	_ = v1400
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v28 = F_alloc_root(m, v26, int32(101632))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v28 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(-4)
L4:
	;
	goto L5
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1188, 4)))
	if v38 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	F__ma_unmap_file(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	v42 = v36
	goto L8
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	base.MemoryFill(m, v28, int32(0), int32(101632))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2864, 8))) = int64(1121501860592640)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2856, 8))) = int64(268427264)
	v52 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 592, 8))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v52
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100863, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100852, 4))) = int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100844, 4))) = int32(335593472)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2872, 4))) = int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2848, 8))) = int64(268434432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 101556, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100836, 4))) = int32(1024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = int64(9223372036854775807)
	v72 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 101628, 4))) = int32(65536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 584, 8))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 101544, 4))) = v72 + int32(108)
	goto L10
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v42 = v41
	goto L8
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = int32(8575454)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = l1
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2808, 8))) = v83 | int64(4299161600)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545748, 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545784, 0, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32) int32)(m, l1, v88)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2848, 8))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 168, 4)))
	if v100 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v127
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1180, 4)))
	v132 = m.G0
	v134 = v132 - int32(192)
	m.G0 = v134
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2808, 8)))
	v138 = v136 & int64(8589934592)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1543, 1))))
	if v140 != 0 {
		goto L26
	} else {
		goto L27
	}
L13:
	;
	v127 = int32(8953159)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 172, 4)))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 184, 1))))
	if v105 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v100)), 0, 1))))
	if v109 == int32(0) {
		v127 = v100
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v113 = v99 + int32(168)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 176, 4)))
	if base.Ui32(v114) <= base.Ui32(v104) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L18
L20:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v127 = v125
	goto L12
L21:
	;
	v118 = F__ZN13Binary_string11realloc_rawEm(m, v113, v104+int32(1))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	v121 = v100
	goto L23
L23:
	;
	v123 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v104)), 0, 1))) = uint8(v123)
	goto L20
L24:
	;
	if v118 != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v121 = v120
	goto L23
L26:
	;
	F__ma_tmp_disable_logging_for_table(m, v130, int32(0))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L1
	} else {
		goto L29
	}
L27:
	;
	v145 = v139
	goto L28
L28:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 336, 4)))
	if v138 == int64(0) {
		goto L37
	} else {
		goto L38
	}
L29:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v145 = v144
	goto L28
L30:
	;
	if v140 != 0 {
		goto L281
	} else {
		goto L282
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 336, 4))) = v1308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 1032, 4))) = int32(1025)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 224, 8))) = int64(0)
	v1316 = int32(0)
	goto L30
L32:
	;
	v1308 = v1236&int32(-8321) | int32(8192)
	goto L31
L33:
	;
	v1316 = int32(1)
	goto L30
L34:
	;
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1196, 4)))
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 144, 4)))
	v1266 = int64(0)
	F_pagecache_unlock_by_link(m, v1262, v1263, int32(6), int32(3), v1266, v1266, int32(0))
	mBase = m.M
	v1270 = F__ma_bitmap_flush(m, v389)
	mBase = m.M
	v1271 = m.ExcPending
	if v1271 != 0 {
		goto L1
	} else {
		goto L279
	}
L35:
	;
	v1248 = v134 + int32(96)
	v1250 = F_longlong10_to_str(m, v431, v1248, int32(-10))
	mBase = m.M
	goto L277
L36:
	;
	v1234 = F__ma_set_uuid(m, v1210)
	mBase = m.M
	v1235 = m.ExcPending
	if v1235 != 0 {
		goto L1
	} else {
		goto L274
	}
L37:
	;
	v151 = int32(8320)
	goto L39
L38:
	;
	v151 = int32(128)
	goto L39
L39:
	;
	if v146&v151 == int32(0) {
		v1210 = v145
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 992, 1))))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1464, 4)))
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 8)))
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2808, 8)))
	if v158&int64(4194304) == int64(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 80, 4))) = v131
	F_printf(m, int32(8951879), v134+int32(80))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L1
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 784, 8)))
	if base.Ui64(v157) <= base.Ui64(v170) {
		v355 = int32(1)
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1196, 4)))
	v382 = int32(0)
	v384 = F_flush_pagecache_blocks_with_filter(m, v378, v145+int32(1388), int32(3), v382, v382)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L1
	} else {
		goto L79
	}
L46:
	;
	if v155 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v174 = int32(2)
	goto L49
L48:
	;
	v174 = int32(1)
	goto L49
L49:
	;
	v184 = base.I64_extend_i32_u(v156)
	v185 = base.I64_div_u_s(v170, v184)
	v193 = v185
	v194 = v170
	goto L50
L50:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1196, 4)))
	v217 = F_pagecache_read(m, v211, v145+int32(1388), v193, int32(3), int32(0), v174, int32(4), v134+int32(176))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L1
	} else {
		goto L52
	}
L51:
	;
	v337 = v134 + int32(144)
	v339 = F_longlong10_to_str(m, v194, v337, int32(-10))
	mBase = m.M
	goto L76
L52:
	;
	if v217 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v221 = int32(0)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1196, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 176, 4)))
	v226 = int64(0)
	F_pagecache_unlock_by_link(m, v222, v223, int32(6), int32(3), v226, v226, v221)
	mBase = m.M
	v231 = v134 + int32(144)
	v233 = F_longlong10_to_str(m, v194, v231, int32(-10))
	mBase = m.M
	goto L56
L54:
	;
	goto L55
L55:
	;
	if base.B2i32(v158&int64(8589934592) == int64(0))&base.B2i32(v155 != int32(0)) != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v234 = m.G1
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(368))), 0, 4)))
	goto L57
L57:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 52, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 48, 4))) = v231
	F__ma_check_print_error(m, v28, int32(8639423), v134+int32(48))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v355 = v221
	goto L45
L59:
	;
	v246 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 3, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = v246
	goto L61
L60:
	;
	goto L61
L61:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1380, 4)))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 992, 1))))
	if v251 == int32(0) {
		v303 = v250
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L51
L63:
	;
	v305 = v217 + v303
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305-int32(2))), 0, 1))))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305-int32(1))), 0, 1))))
	v314 = v308<<(uint(int32(8))%32) | v313
	if base.Ui32(v156) <= base.Ui32(v314) {
		goto L72
	} else {
		goto L73
	}
L64:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v250-int32(4))), 0, 1))))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 892, 4)))
	if base.Ui32(v258) <= base.Ui32(v257) {
		v303 = v250
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v261 = v134 + int32(96)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1120, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 8))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4))) = v262 + v257*int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v130
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 1380, 4)))
	v273 = v217 + v272
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273-int32(2))), 0, 1))))
	v279 = int32(1)
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273-v279)), 0, 1))))
	v282 = v276<<(uint(int32(8))%32) | v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 28, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 24, 4))) = v282
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 1380, 4)))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v285-int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 36, 4))) = v289
	if v289&v279 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v300 = F__ma_compact_keypage(m, v134+int32(96), int64(-1))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L70
	}
L67:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 888, 4)))
	v295 = v294
	goto L69
L68:
	;
	v295 = int32(0)
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 32, 4))) = v295
	goto L66
L70:
	;
	if v300 != 0 {
		goto L62
	} else {
		goto L71
	}
L71:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1380, 4)))
	v303 = v302
	goto L63
L72:
	;
	v323 = int32(1)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1196, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 176, 4)))
	v328 = int64(0)
	F_pagecache_unlock_by_link(m, v324, v325, int32(6), int32(3), v328, v328, v323)
	mBase = m.M
	v334 = v194 + v184
	if base.Ui64(v334) < base.Ui64(v157) {
		v193 = v193 + int64(1)
		v194 = v334
		goto L50
	} else {
		goto L75
	}
L73:
	;
	v316 = v156 - v314
	if v316 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	base.MemoryFill(m, v217+v314, int32(0), v316)
	goto L72
L75:
	;
	v355 = v323
	goto L45
L76:
	;
	v340 = m.G1
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(368))), 0, 4)))
	goto L77
L77:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 68, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 4))) = v337
	F__ma_check_print_error(m, v28, int32(8639423), v134-int32(-64))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L1
	} else {
		goto L78
	}
L78:
	;
	v355 = int32(0)
	goto L45
L79:
	;
	v386 = int32(1)
	if v355 == int32(0) {
		v1316 = v386
		goto L30
	} else {
		goto L80
	}
L80:
	;
	if v384 != 0 {
		v1316 = v386
		goto L30
	} else {
		goto L81
	}
L81:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1480, 4)))
	if v390 != int32(3) {
		v1210 = v389
		goto L36
	} else {
		goto L82
	}
L82:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 992, 1))))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1464, 4)))
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2808, 8)))
	if v395&int64(4194304) == int64(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 4))) = v131
	F_printf(m, int32(8951920), v134+int32(32))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L1
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 64, 8)))
	v407 = base.I64_extend_i32_u(v394)
	if base.Ui64(v407) < base.Ui64(v406) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L85
L87:
	;
	if v393 != 0 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L89
L89:
	;
	v1197 = F__ma_bitmap_flush(m, v389)
	mBase = m.M
	v1198 = m.ExcPending
	if v1198 != 0 {
		goto L1
	} else {
		goto L270
	}
L90:
	;
	v411 = int32(2)
	goto L92
L91:
	;
	v411 = int32(1)
	goto L92
L92:
	;
	v415 = v395 & int64(8589934592)
	v417 = v394 - int32(7)
	v421 = v130 + int32(768)
	v430 = int64(1)
	v431 = v407
	v437 = v406
	goto L93
L93:
	;
	v448 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 2048, 4))))
	v449 = base.I64_rem_u_s(v430, v448)
	if v449 != int64(0) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L89
L95:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1196, 4)))
	v458 = F_pagecache_read(m, v452, v421, v430, int32(1), int32(0), v411, int32(4), v134+int32(144))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L1
	} else {
		goto L98
	}
L96:
	;
	v1166 = v437
	goto L97
L97:
	;
	v1170 = v431 + v407
	if base.Ui64(v1170) < base.Ui64(v1166) {
		v430 = v430 + int64(1)
		v431 = v1170
		v437 = v1166
		goto L93
	} else {
		goto L269
	}
L98:
	;
	if v458 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v463 = v134 + int32(96)
	v465 = F_longlong10_to_str(m, v431, v463, int32(-10))
	mBase = m.M
	goto L102
L100:
	;
	goto L101
L101:
	;
	v476 = int32(7)
	v477 = v458 + v476
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 7, 1))))
	v480 = v478 & v476
	switch v480 {
	case 0:
		goto L108
	case 1, 2:
		goto L106
	case 3:
		goto L107
	default:
		goto L35
	}
L102:
	;
	v466 = m.G1
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+int32(368))), 0, 4)))
	goto L103
L103:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v463
	F__ma_check_print_error(m, v28, int32(8638826), v134)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L1
	} else {
		goto L104
	}
L104:
	;
	goto L34
L105:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1196, 4)))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 144, 4)))
	v1158 = int64(0)
	F_pagecache_unlock_by_link(m, v1154, v1155, int32(6), int32(3), v1158, v1158, int32(1))
	mBase = m.M
	v1162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 64, 8)))
	v1166 = v1162
	goto L97
L106:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 8, 1))))
	if v415 == int64(0) {
		goto L124
	} else {
		goto L125
	}
L107:
	;
	v491 = F__ma_bitmap_get_page_bits(m, v130, v389+int32(1824), v430)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L1
	} else {
		goto L114
	}
L108:
	;
	if v415 == int64(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	if v394 == int32(0) {
		goto L105
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	if v417 == int32(0) {
		goto L105
	} else {
		goto L113
	}
L112:
	;
	base.MemoryFill(m, v458, int32(0), v394)
	goto L105
L113:
	;
	base.MemoryFill(m, v477, int32(0), v417)
	goto L105
L114:
	;
	if v491 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	if v415 == int64(0) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	if v415 != int64(0) {
		goto L105
	} else {
		goto L123
	}
L118:
	;
	if v394 == int32(0) {
		goto L105
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	if v417 == int32(0) {
		goto L105
	} else {
		goto L122
	}
L121:
	;
	base.MemoryFill(m, v458, int32(0), v394)
	goto L105
L122:
	;
	base.MemoryFill(m, v477, int32(0), v417)
	goto L105
L123:
	;
	v507 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 3, 4))) = v507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4))) = v507
	goto L105
L124:
	;
	v514 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 3, 4))) = v514
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4))) = v514
	goto L126
L125:
	;
	goto L126
L126:
	;
	if v511 == int32(0) {
		goto L105
	} else {
		goto L127
	}
L127:
	;
	v520 = int32(1)
	v521 = v511 - v520
	v526 = base.B2i32(v480 == v520)
	if v480 == v520 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v527 = int64(-1)
	goto L130
L129:
	;
	v527 = int64(0)
	goto L130
L130:
	;
	if v480 == int32(1) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 852, 4)))
	v532 = v530
	goto L133
L132:
	;
	v532 = int32(0)
	goto L133
L133:
	;
	v533 = int32(0)
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1464, 4)))
	v550 = v458 + v549
	v552 = v521 << (uint(int32(2)) % 32)
	v554 = int32(8)
	v555 = v550 - v552 - v554
	v557 = v550 - v554
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 8, 1))))
	if v533 < v533-v552 {
		v786 = v557
		v789 = v533
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v1064 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 10, 2))))
	v1069 = int32(1)
	v1070 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 7, 1))))
	if v1070&int32(127) == v1069 {
		goto L250
	} else {
		goto L251
	}
L135:
	;
	v797 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 2))))
	if v558-int32(1) != v521 {
		goto L187
	} else {
		goto L188
	}
L136:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 2128, 4)))
	v565 = v563 + int32(12)
	if v527 != int64(0) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v753 == v754 {
		v786 = v757
		v789 = v760
		goto L135
	} else {
		goto L185
	}
L138:
	;
	v574 = v565
	v575 = v565
	v576 = v565
	v578 = v533
	v579 = v557
	v582 = v533
	goto L141
L139:
	;
	goto L140
L140:
	;
	v680 = v565
	v681 = v565
	v682 = v565
	v684 = v533
	v685 = v557
	v688 = v533
	goto L166
L141:
	;
	v590 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 2))))
	if v590 == int32(0) {
		v662 = v574
		v663 = v575
		v664 = v576
		v666 = v578
		v668 = v582
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v752 = v662
	v753 = v663
	v754 = v664
	v757 = v672
	v760 = v668
	goto L137
L143:
	;
	v672 = v579 - int32(4)
	if base.Ui32(v555) <= base.Ui32(v672) {
		v574 = v662
		v575 = v663
		v576 = v664
		v578 = v666
		v579 = v672
		v582 = v668
		goto L141
	} else {
		goto L165
	}
L144:
	;
	v594 = v579 + int32(2)
	v595 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 2))))
	if v595 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	if v624 != v574 {
		goto L151
	} else {
		goto L152
	}
L146:
	;
	v624 = v590
	v625 = int32(0)
	v627 = v582
	goto L145
L147:
	;
	goto L148
L148:
	;
	v599 = v590 + v458
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 1))))
	if v600&int32(1) == int32(0) {
		v624 = v590
		v625 = v595
		v627 = v582
		goto L145
	} else {
		goto L149
	}
L149:
	;
	v605 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 1, 4))))
	v608 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599+int32(5))), 0, 2))))
	if base.Ui64(v527) <= base.Ui64(v605|v608<<(uint(int64(32))%64)) {
		v624 = v590
		v625 = v595
		v627 = v582
		goto L145
	} else {
		goto L150
	}
L150:
	;
	v613 = int32(6)
	v614 = v590 + v613
	v617 = v600 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458+v614)), 0, 1))) = uint8(v617)
	v620 = v595 - v613
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 2))) = uint16(v620)
	v624 = v614
	v625 = v620
	v627 = v582 + v613
	goto L145
L151:
	;
	v630 = v574 - v576
	if v575 == v576 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v640 = v575
	v641 = v576
	v642 = v578
	goto L153
L153:
	;
	v643 = v624 - v642
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 2))) = uint16(v643)
	v645 = v624 + v625
	if base.Ui32(v532) <= base.Ui32(v625) {
		v662 = v645
		v663 = v640
		v664 = v641
		v666 = v642
		v668 = v627
		goto L143
	} else {
		goto L157
	}
L154:
	;
	v637 = v630 + v575
	v640 = v637
	v641 = v624
	v642 = v624 - v637
	goto L153
L155:
	;
	if v630 == int32(0) {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	base.MemoryCopy(m, v458+v575, v458+v576, v630)
	goto L154
L157:
	;
	if v625 == int32(0) {
		v662 = v645
		v663 = v640
		v664 = v641
		v666 = v642
		v668 = v627
		goto L143
	} else {
		goto L158
	}
L158:
	;
	v649 = v458 + v640
	v650 = v645 - v641
	if v650 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	base.MemoryCopy(m, v649, v458+v641, v650)
	goto L161
L160:
	;
	goto L161
L161:
	;
	v654 = v532 - v625
	if v654 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	base.MemoryFill(m, v650+v649, int32(0), v654)
	goto L164
L163:
	;
	goto L164
L164:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 2))) = uint16(v532)
	v660 = v532 + v640
	v662 = v660
	v663 = v660
	v664 = v660
	v666 = int32(0)
	v668 = v627 - v654
	goto L143
L165:
	;
	goto L142
L166:
	;
	v696 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 2))))
	if v696 == int32(0) {
		v735 = v680
		v736 = v681
		v737 = v682
		v739 = v684
		v741 = v688
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v752 = v735
	v753 = v736
	v754 = v737
	v757 = v744
	v760 = v741
	goto L137
L168:
	;
	v744 = v685 - int32(4)
	if base.Ui32(v555) <= base.Ui32(v744) {
		v680 = v735
		v681 = v736
		v682 = v737
		v684 = v739
		v685 = v744
		v688 = v741
		goto L166
	} else {
		goto L184
	}
L169:
	;
	v700 = v685 + int32(2)
	v701 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 2))))
	if v696 != v680 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v703 = v680 - v682
	if v681 == v682 {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	v713 = v681
	v714 = v682
	v715 = v684
	goto L172
L172:
	;
	v716 = v696 - v715
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 2))) = uint16(v716)
	v718 = v696 + v701
	if base.Ui32(v532) <= base.Ui32(v701) {
		v735 = v718
		v736 = v713
		v737 = v714
		v739 = v715
		v741 = v688
		goto L168
	} else {
		goto L176
	}
L173:
	;
	v710 = v703 + v681
	v713 = v710
	v714 = v696
	v715 = v696 - v710
	goto L172
L174:
	;
	if v703 == int32(0) {
		goto L173
	} else {
		goto L175
	}
L175:
	;
	base.MemoryCopy(m, v458+v681, v458+v682, v703)
	goto L173
L176:
	;
	if v701 == int32(0) {
		v735 = v718
		v736 = v713
		v737 = v714
		v739 = v715
		v741 = v688
		goto L168
	} else {
		goto L177
	}
L177:
	;
	v722 = v458 + v713
	v723 = v718 - v714
	if v723 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	base.MemoryCopy(m, v722, v458+v714, v723)
	goto L180
L179:
	;
	goto L180
L180:
	;
	v727 = v532 - v701
	if v727 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	base.MemoryFill(m, v723+v722, int32(0), v727)
	goto L183
L182:
	;
	goto L183
L183:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 2))) = uint16(v532)
	v733 = v532 + v713
	v735 = v733
	v736 = v733
	v737 = v733
	v739 = int32(0)
	v741 = v688 - v727
	goto L168
L184:
	;
	goto L167
L185:
	;
	v769 = v752 - v754
	if v769 == int32(0) {
		v786 = v757
		v789 = v760
		goto L135
	} else {
		goto L186
	}
L186:
	;
	base.MemoryCopy(m, v458+v753, v458+v754, v769)
	v786 = v757
	v789 = v760
	goto L135
L187:
	;
	v805 = v549 - v558<<(uint(int32(2))%32) - int32(4)
	v806 = v458 + v805
	if base.Ui32(v786) < base.Ui32(v806) {
		v1004 = v806
		v1011 = v805
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L189
L189:
	;
	goto L246
L190:
	;
	v1026 = v1011 - v797
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 2, 2))) = uint16(v1026)
	goto L134
L191:
	;
	if v527 != int64(0) {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	if v982 == v983 {
		goto L238
	} else {
		goto L239
	}
L193:
	;
	v811 = v806
	v818 = v805
	v819 = v805
	v820 = v805
	v826 = int32(0)
	goto L196
L194:
	;
	goto L195
L195:
	;
	v924 = v806
	v929 = int32(0)
	v931 = v805
	v932 = v805
	v933 = v805
	goto L226
L196:
	;
	v833 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 2))))
	if v833 != 0 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	v975 = v921
	v982 = v911
	v983 = v912
	v984 = v913
	goto L192
L198:
	;
	v835 = v811 + int32(2)
	v836 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 2))))
	v837 = v836 + v833
	v838 = v458 + v833
	v839 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 0, 1))))
	if v839&int32(1) != 0 {
		goto L201
	} else {
		goto L202
	}
L199:
	;
	v911 = v818
	v912 = v819
	v913 = v820
	v918 = v826
	goto L200
L200:
	;
	v921 = v811 + int32(4)
	if base.Ui32(v921) <= base.Ui32(v786) {
		v811 = v921
		v818 = v911
		v819 = v912
		v820 = v913
		v826 = v918
		goto L196
	} else {
		goto L225
	}
L201:
	;
	v842 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 1, 4))))
	v845 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+int32(5))), 0, 2))))
	if base.Ui64(v842|v845<<(uint(int64(32))%64)) < base.Ui64(v527) {
		goto L204
	} else {
		goto L205
	}
L202:
	;
	v887 = v833
	v888 = v820
	v891 = v837
	goto L203
L203:
	;
	if v888 != v891 {
		goto L219
	} else {
		goto L220
	}
L204:
	;
	v850 = int32(6)
	v851 = v833 + v850
	v854 = v839 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458+v851)), 0, 1))) = uint8(v854)
	v857 = v836 - v850
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 2))) = uint16(v857)
	v859 = v851
	v860 = v857
	goto L206
L205:
	;
	v859 = v833
	v860 = v836
	goto L206
L206:
	;
	if base.Ui32(v860) < base.Ui32(v532) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v862 = v532 - v860
	if base.Ui32(v820) < base.Ui32(v862+v837) {
		goto L210
	} else {
		goto L211
	}
L208:
	;
	v881 = v859
	v882 = v820
	goto L209
L209:
	;
	v887 = v881
	v888 = v882
	v891 = v881 + v860
	goto L203
L210:
	;
	v866 = v862 + (v837 - v820)
	if v860 != 0 {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	v872 = v859
	goto L212
L212:
	;
	if v862 != 0 {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	v867 = v458 + v859
	base.MemoryCopy(m, v867-v866, v867, v860)
	goto L215
L214:
	;
	goto L215
L215:
	;
	v872 = v859 - v866
	goto L212
L216:
	;
	base.MemoryFill(m, v458+v820-v862, int32(0), v862)
	goto L218
L217:
	;
	goto L218
L218:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 2))) = uint16(v532)
	v881 = v872
	v882 = v820 - v862
	goto L209
L219:
	;
	v894 = v819 - v888
	if v818 == v819 {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	v904 = v818
	v905 = v819
	v907 = v826
	goto L221
L221:
	;
	v908 = v887 + v907
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 2))) = uint16(v908)
	v911 = v904
	v912 = v905
	v913 = v887
	v918 = v907
	goto L200
L222:
	;
	v902 = v818 - v894
	v904 = v902
	v905 = v891
	v907 = v902 - v891
	goto L221
L223:
	;
	if v894 == int32(0) {
		goto L222
	} else {
		goto L224
	}
L224:
	;
	base.MemoryCopy(m, v458+v818-v894, v458+v888, v894)
	goto L222
L225:
	;
	goto L197
L226:
	;
	v946 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 2))))
	if v946 != 0 {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	v975 = v973
	v982 = v968
	v983 = v969
	v984 = v970
	goto L192
L228:
	;
	v949 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924+int32(2))), 0, 2))))
	v950 = v949 + v946
	if v933 != v950 {
		goto L231
	} else {
		goto L232
	}
L229:
	;
	v967 = v929
	v968 = v931
	v969 = v932
	v970 = v933
	goto L230
L230:
	;
	v973 = v924 + int32(4)
	if base.Ui32(v973) <= base.Ui32(v786) {
		v924 = v973
		v929 = v967
		v931 = v968
		v932 = v969
		v933 = v970
		goto L226
	} else {
		goto L237
	}
L231:
	;
	v952 = v932 - v933
	if v931 == v932 {
		goto L234
	} else {
		goto L235
	}
L232:
	;
	v962 = v929
	v963 = v931
	v964 = v932
	goto L233
L233:
	;
	v965 = v962 + v946
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 2))) = uint16(v965)
	v967 = v962
	v968 = v963
	v969 = v964
	v970 = v946
	goto L230
L234:
	;
	v960 = v931 - v952
	v962 = v960 - v950
	v963 = v960
	v964 = v950
	goto L233
L235:
	;
	if v952 == int32(0) {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	base.MemoryCopy(m, v458+v931-v952, v458+v933, v952)
	goto L234
L237:
	;
	goto L227
L238:
	;
	v1004 = v975
	v1011 = v984
	goto L190
L239:
	;
	goto L240
L240:
	;
	v998 = v983 - v984
	if v998 != 0 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	base.MemoryCopy(m, v458+v982-v998, v458+v984, v998)
	goto L243
L242:
	;
	goto L243
L243:
	;
	v1004 = v975
	v1011 = v982 - v998
	goto L190
L244:
	;
	v1038 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 7, 1))))
	v1040 = v1038 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 7, 1))) = uint8(v1040)
	goto L134
L246:
	;
	goto L247
L247:
	;
	v1035 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 10, 2))))
	v1036 = v1035 + v789
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 10, 2))) = uint16(v1036)
	goto L244
L248:
	;
	if v1128 != 0 {
		goto L262
	} else {
		goto L263
	}
L249:
	;
	v1128 = v1121
	goto L248
L250:
	;
	v1075 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 8, 1))))
	if v1075 != int32(255) {
		v1121 = v1069
		goto L249
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 900, 4)))
	v1082 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 8, 1))))
	v1085 = v1081 + v1082 + int32(1)
	if base.Ui32(v1085) < base.Ui32(int32(256)) {
		v1121 = v1069
		goto L249
	} else {
		goto L254
	}
L253:
	;
	v1078 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 9, 1))))
	v1128 = base.B2i32(v1078 != int32(255))
	goto L248
L254:
	;
	v1088 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 9, 1))))
	if v1088 == int32(255) {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v1121 = int32(0)
	goto L249
L256:
	;
	v1092 = v1085 - int32(256)
	if v1092 == int32(0) {
		v1121 = v1069
		goto L249
	} else {
		goto L257
	}
L257:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1464, 4)))
	v1099 = v1092
	v1101 = v1088
	goto L258
L258:
	;
	v1107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458+v1095-v1101<<(uint(int32(2))%32)-int32(5))), 0, 1))))
	if v1107 == int32(255) {
		goto L255
	} else {
		goto L260
	}
L259:
	;
	v1121 = v1069
	goto L249
L260:
	;
	v1111 = v1099 - int32(1)
	if v1111 != 0 {
		v1099 = v1111
		v1101 = v1107
		goto L258
	} else {
		goto L261
	}
L261:
	;
	goto L259
L262:
	;
	v1129 = v1064
	goto L264
L263:
	;
	v1129 = int32(0)
	goto L264
L264:
	;
	v1130 = F__ma_bitmap_set(m, v130, v430, v526, v1129)
	mBase = m.M
	v1131 = m.ExcPending
	if v1131 != 0 {
		goto L1
	} else {
		goto L265
	}
L265:
	;
	if v1130 != 0 {
		goto L34
	} else {
		goto L266
	}
L266:
	;
	v1133 = v521 << (uint(int32(2)) % 32)
	v1134 = v394 - int32(8) - v1133
	v1136 = v458 + v394 - v1133
	v1139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136-int32(6))), 0, 2))))
	v1142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136-int32(8))), 0, 2))))
	v1143 = v1139 + v1142
	if base.Ui32(v1134) <= base.Ui32(v1143) {
		goto L105
	} else {
		goto L267
	}
L267:
	;
	v1145 = v1134 - v1143
	if v1145 == int32(0) {
		goto L105
	} else {
		goto L268
	}
L268:
	;
	base.MemoryFill(m, v458+v1143, int32(0), v1145)
	goto L105
L269:
	;
	goto L94
L270:
	;
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1196, 4)))
	v1203 = int32(0)
	v1205 = F_flush_pagecache_blocks_with_filter(m, v1199, v130+int32(768), int32(3), v1203, v1203)
	mBase = m.M
	v1206 = m.ExcPending
	if v1206 != 0 {
		goto L1
	} else {
		goto L271
	}
L271:
	;
	if v1205 != 0 {
		goto L33
	} else {
		goto L272
	}
L272:
	;
	if v1197 != 0 {
		v1316 = int32(1)
		goto L30
	} else {
		goto L273
	}
L273:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v1210 = v1208
	goto L36
L274:
	;
	if v1234 != 0 {
		v1316 = v1234
		goto L30
	} else {
		goto L275
	}
L275:
	;
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 336, 4)))
	if v138 != int64(0) {
		goto L32
	} else {
		goto L276
	}
L276:
	;
	v1239 = int64(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 352, 8))) = v1239
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 360, 8))) = v1239
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 344, 8))) = v1239
	v1308 = v1236 & int32(-9089)
	goto L31
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 20, 4))) = v480
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4))) = v1248
	F__ma_check_print_error(m, v28, int32(8697126), v134+int32(16))
	mBase = m.M
	v1257 = m.ExcPending
	if v1257 != 0 {
		goto L1
	} else {
		goto L278
	}
L278:
	;
	goto L34
L279:
	;
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1196, 4)))
	v1274 = int32(0)
	v1276 = F_flush_pagecache_blocks_with_filter(m, v1272, v421, int32(3), v1274, v1274)
	mBase = m.M
	v1277 = m.ExcPending
	if v1277 != 0 {
		goto L1
	} else {
		goto L280
	}
L280:
	;
	goto L33
L281:
	;
	v1341 = F__ma_reenable_logging_for_table(m, v130, int32(0))
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L1
	} else {
		goto L284
	}
L282:
	;
	goto L283
L283:
	;
	m.G0 = v134 + int32(192)
	if v43 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	goto L283
L285:
	;
	if v1316 != 0 {
		goto L291
	} else {
		goto L292
	}
L286:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348)), 4, 4)))
	if v43 == v1349 {
		goto L285
	} else {
		goto L287
	}
L287:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348)), 4, 4))) = v43
	v1353 = v43 + int32(40)
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
	if v1354 != 0 {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 12, 4))) = v1348 + int32(8)
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 0, 4)))
	v1360 = v1358
	goto L290
L289:
	;
	v1360 = int32(0)
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348)), 12, 4))) = v1353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348)), 8, 4))) = v1360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 0, 4))) = v1348
	goto L285
L291:
	;
	v1400 = v1316
	goto L293
L292:
	;
	v1369 = int32(19001208)
	v1370 = F___pthread_mutex_lock(m, v1369)
	mBase = m.M
	v1372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001080, 0, 8)))
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000660, 0, 4)))
	v1375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 64, 8)))
	v1377 = F___pthread_mutex_unlock(m, v1369)
	mBase = m.M
	if base.Ui64(v1375) < base.Ui64(v1372) {
		goto L295
	} else {
		goto L296
	}
L293:
	;
	return v1400
L294:
	;
	v1381 = v37 + int32(1672)
	v1382 = F___pthread_mutex_lock(m, v1381)
	mBase = m.M
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 336, 4))) = v1383 | int32(256)
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1389 = F_maria_update_state_info(m, v28, v1387, int32(17))
	mBase = m.M
	v1390 = m.ExcPending
	if v1390 != 0 {
		goto L1
	} else {
		goto L298
	}
L295:
	;
	v1379 = v1375
	goto L297
L296:
	;
	v1379 = v1372
	goto L297
L297:
	;
	goto L294
L298:
	;
	v1392 = int32(1)
	v1394 = F__ma_update_state_lsns_sub(m, v37, int64(0), v1379, v1392, v1392)
	mBase = m.M
	v1395 = m.ExcPending
	if v1395 != 0 {
		goto L1
	} else {
		goto L299
	}
L299:
	;
	v1396 = F___pthread_mutex_unlock(m, v1381)
	mBase = m.M
	v1400 = int32(0)
	goto L293
}
