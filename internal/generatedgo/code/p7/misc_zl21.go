package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL21do_cut_string_complexPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 444, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v18 = v16 + v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4)))
		v21 = base.I32_div_u_s(v19, v20)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4)))
		v26 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v14, v16, v18, v21, v9+int32(4))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v16
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			v31 = v30 - v16
			if base.Ui32(v29) < base.Ui32(v31) {
				v33 = v29
			} else {
				v33 = v31
			}
			if v33 != 0 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v34, v35, v33)
			} else {
			}
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			if v37 == int32(0) {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 84, 4)))
				v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32) int32)(m, v14, v40+v33, v18, int32(2))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					if base.Ui32(v47-v33) <= base.Ui32(v45) {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if base.Ui32(v33) < base.Ui32(v55) {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
							m.T0[v62].(func(*base.Module, int32, int32, int32, int32))(m, v14, v57+v33, v55-v33, int32(32))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v50, int32(1265), int32(0))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if base.Ui32(v33) < base.Ui32(v55) {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
								m.T0[v62].(func(*base.Module, int32, int32, int32, int32))(m, v14, v57+v33, v55-v33, int32(32))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return
								} else {
									m.G0 = v9 + int32(16)
									return
								}
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						}
					}
				}
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v50, int32(1265), int32(0))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					if base.Ui32(v33) < base.Ui32(v55) {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
						m.T0[v62].(func(*base.Module, int32, int32, int32, int32))(m, v14, v57+v33, v55-v33, int32(32))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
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
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	v5 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v15 = v12 + l1*int32(120)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	if v16 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 17, 1))))
	if v138&int32(128) == int32(0) {
		v150 = v136
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4)))
	if l3 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = v19
	v25 = v16
	goto L6
L4:
	;
	goto L5
L5:
	;
	if v16 != int32(1) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	F__ZN5Field26register_field_in_read_mapEv(m, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	v37 = v25 - int32(1)
	if v37 != 0 {
		v24 = v24 + int32(28)
		v25 = v37
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L1
L11:
	;
	v52 = v5
	v53 = v19 + int32(50)
	goto L14
L12:
	;
	v102 = v5
	goto L13
L13:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v102*int32(28))), 22, 2))))
	v113 = v111 - int32(1)
	v118 = v107 + int32(base.Ui32(v113)>>(uint(int32(3))%32))&int32(536870904)
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = v119 | int64(1)<<(uint(base.I64_extend_i32_u(v113))%64)
	goto L1
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53-int32(28))), 0, 2))))
	v61 = int32(1)
	v62 = v60 - v61
	v63 = int32(3)
	v65 = int32(536870904)
	v67 = v57 + int32(base.Ui32(v62)>>(uint(v63)%32))&v65
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	v69 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8))) = v68 | v69<<(uint(base.I64_extend_i32_u(v62))%64)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))))
	v77 = v75 - v61
	v82 = v74 + int32(base.Ui32(v77)>>(uint(v63)%32))&v65
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8))) = v83 | v69<<(uint(base.I64_extend_i32_u(v77))%64)
	v92 = v52 + int32(2)
	if v16&int32(-2) != v92 {
		v52 = v92
		v53 = v53 + int32(56)
		goto L14
	} else {
		goto L16
	}
L15:
	;
	if v16&int32(1) == int32(0) {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v102 = v92
	goto L13
L18:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 776, 4)))
	if v152 == int32(2) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 684, 4)))
	if v143 == int32(64) {
		v150 = v136
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if l1 == v143 {
		v150 = v136
		goto L18
	} else {
		goto L21
	}
L21:
	;
	F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m, l0, v143, l2, l3)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v150 = v149
	goto L18
L23:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 780, 2))))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v156<<(uint(int32(2))%32))), 0, 4)))
	F__ZN5Field26register_field_in_read_mapEv(m, v160)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L8
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	return
L26:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 782, 2))))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v165<<(uint(int32(2))%32))), 0, 4)))
	F__ZN5Field26register_field_in_read_mapEv(m, v169)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	goto L25
}
func F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int64
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v322 int64
	_ = v322
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v20 = v18 << (uint(int64(32)) % 64)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	v400 = F__ZNK11fil_space_t13set_corruptedEv(m, l0)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L25
	} else {
		goto L104
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(37)
	goto L1
L3:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 50, 4)))
	v112 = int32(8)
	if base.Ui32(int32(base.Ui32((v106^base.I32_rotr(v106, int32(16)))&int32(-16711936))>>(uint(v112)%32))^base.I32_rotr(v106, v112)) <= base.Ui32(l1) {
		goto L1
	} else {
		goto L29
	}
L4:
	;
	if v59 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	goto L4
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v26 = v25
	v30 = v24
	goto L9
L7:
	;
	goto L8
L8:
	;
	v59 = int32(0)
	goto L5
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 4)))
	v35 = v33 & int32(-17)
	if base.B2i32(v35 != int32(2))&base.B2i32(int32(4) != v35) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	if v43 == v20 {
		v59 = v42
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v49 = v30 - int32(1)
	if v49 != 0 {
		v26 = v26 + int32(8)
		v30 = v49
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L10
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v63&int32(16) != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 168, 4)))
	v103 = v59
	v104 = v101
	goto L3
L19:
	;
	goto L21
L20:
	;
	goto L22
L21:
	;
	v79 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v20, int32(4), int32(0), int32(16), l3, l4)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	return int32(0)
L26:
	;
	if v79 == int32(0) {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 168, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 38, 4)))
	v93 = int32(8)
	if v85 == int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32))^base.I32_rotr(v87, v93) {
		v103 = v79
		v104 = v86
		goto L3
	} else {
		goto L28
	}
L28:
	;
	goto L2
L29:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 46, 4)))
	v124 = int32(8)
	if base.Ui32(int32(base.Ui32((v118^base.I32_rotr(v118, int32(16)))&int32(-16711936))>>(uint(v124)%32))^base.I32_rotr(v118, v124)) <= base.Ui32(l1) {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v130&int32(16) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v139 = int32(base.Ui32(v130)>>(uint(int32(1))%32)) & int32(7)
	if v139 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v144 = int32(0)
	goto L33
L33:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v144 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v142 = int32(512) << (uint(v139) % 32)
	goto L36
L35:
	;
	v142 = int32(0)
	goto L36
L36:
	;
	v144 = v142
	goto L33
L37:
	;
	v148 = v144
	goto L39
L38:
	;
	v148 = v147
	goto L39
L39:
	;
	v150 = l1 & (int32(0) - v148)
	if v150 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v152 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v159 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v150)|v152<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l3, l4)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L25
	} else {
		goto L43
	}
L41:
	;
	v167 = v103
	v168 = v104
	v169 = v148
	goto L42
L42:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v183 = base.B2i32(base.Ui32(v173) < base.Ui32(int32(14)))
	if base.Ui32(v173) < base.Ui32(int32(14)) {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	if v159 == int32(0) {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 168, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v144 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v166 = v144
	goto L47
L46:
	;
	v166 = v165
	goto L47
L47:
	;
	v167 = v159
	v168 = v163
	v169 = v166
	goto L42
L48:
	;
	v184 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v173)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
	goto L50
L49:
	;
	v184 = int32(40)
	goto L50
L50:
	;
	if base.Ui32(v173) < base.Ui32(int32(14)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v191 = int32(20) - v173
	goto L53
L52:
	;
	v191 = int32(6)
	goto L53
L53:
	;
	v194 = v168 + v184*int32(base.Ui32((v169-int32(1))&l1)>>(uint(v191)%32))
	v196 = v194 + int32(150)
	if v196 == int32(0) {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	if v167 == v103 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(170))), 0, 4)))
	if v211 == int32(16777216) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
	if v200&int32(16) != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 2))))
	if v203 == int32(2304) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v167, int32(9), l3)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L25
	} else {
		goto L59
	}
L59:
	;
	goto L55
L60:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v367 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, v103, int32(62), v352, (v353-v351+int32(8))&int32(65535), v366, l3)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L25
	} else {
		goto L100
	}
L61:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 168, 4)))
	v351 = v214
	v352 = v167
	v353 = v196
	goto L60
L62:
	;
	goto L63
L63:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 168, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 66, 4)))
	v222 = int32(8)
	v226 = int32(base.Ui32((v216^base.I32_rotr(v216, int32(16)))&int32(-16711936))>>(uint(v222)%32)) ^ base.I32_rotr(v216, v222)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(v227) <= base.Ui32(v226) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v279 = v275 & int32(65535)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v282 = v280 & int32(16)
	if v282 != 0 {
		goto L78
	} else {
		goto L79
	}
L65:
	;
	if v216 != int32(-1) {
		goto L2
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 70, 2))))
	v266 = int32(8)
	v270 = v265<<(uint(v266)%32) | int32(base.Ui32(v265)>>(uint(v266)%32))
	if base.Ui32(v270&int32(65535)) < base.Ui32(int32(150)) {
		goto L2
	} else {
		goto L76
	}
L68:
	;
	v232 = F__ZL18fsp_fill_free_listbP11fil_space_tP11buf_block_tP5mtr_t(m, int32(0), l0, v103, l3)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L25
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v232
	if v232 != 0 {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 168, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 66, 4)))
	if v236 == int32(-1) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(14)
	return int32(0)
L72:
	;
	goto L73
L73:
	;
	v248 = int32(8)
	v252 = int32(base.Ui32((v236^base.I32_rotr(v236, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v236, v248)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(v253) <= base.Ui32(v252) {
		goto L2
	} else {
		goto L74
	}
L74:
	;
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 70, 2))))
	v256 = int32(8)
	v260 = v255<<(uint(v256)%32) | int32(base.Ui32(v255)>>(uint(v256)%32))
	if base.Ui32(v260&int32(65535)) < base.Ui32(int32(150)) {
		goto L2
	} else {
		goto L75
	}
L75:
	;
	v275 = v260
	v277 = v252
	goto L64
L76:
	;
	v275 = v270
	v277 = v226
	goto L64
L77:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v308) {
		goto L85
	} else {
		goto L86
	}
L78:
	;
	v287 = v280&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v287) {
		v303 = int32(0)
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v297 = int32(base.Ui32(v280)>>(uint(int32(1))%32)) & int32(7)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v297 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287<<(uint(int32(2))%32))), 16873256, 4)))
	v303 = v292
	goto L77
L82:
	;
	v301 = int32(512) << (uint(v297) % 32)
	goto L84
L83:
	;
	v301 = v300
	goto L84
L84:
	;
	v303 = v301
	goto L77
L85:
	;
	v318 = int32(48)
	goto L87
L86:
	;
	v318 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v308)%32))+int32(6))>>(uint(int32(3))%32)) + int32(32)
	goto L87
L87:
	;
	if base.Ui32(v303-v318) <= base.Ui32(v279) {
		goto L2
	} else {
		goto L88
	}
L88:
	;
	v322 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	if v282 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	goto L91
L90:
	;
	goto L92
L91:
	;
	v339 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v277)|v322<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l3, l4)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L25
	} else {
		goto L95
	}
L92:
	;
	goto L94
L94:
	;
	goto L91
L95:
	;
	if v339 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v343 = F__ZNK11fil_space_t13set_corruptedEv(m, l0)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L25
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 168, 4)))
	v351 = v347
	v352 = v339
	v353 = v347 + v279 - int32(8)
	goto L60
L99:
	;
	return int32(0)
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v367
	if v367 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	return int32(0)
L102:
	;
	goto L103
L103:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v372 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v352
	return v353
L104:
	;
	return int32(0)
}
func F__ZL21mysql_ha_hash_get_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4 + int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	return v8
}
func F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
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
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	v7 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v15&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L6
	} else {
		goto L47
	}
L2:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v103 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L3:
	;
	v19 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, v13, l1, int32(0))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	v102 = v19
	goto L2
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v33 = v24 + int32(16)
	v35 = v7
	v36 = v23
	goto L11
L9:
	;
	v77 = v7
	goto L10
L10:
	;
	v102 = v77 + v23<<(uint(base.B2i32(l4 != int32(0))|base.B2i32(base.Ui32(int32(127)) < base.Ui32(v77)))%32) + int32(6)
	goto L2
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(8))), 0, 4)))
	if v41 != int32(-1) {
		v62 = v41
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v77 = v66
	goto L10
L13:
	;
	v66 = v62 + v35
	v68 = v36 - int32(1)
	if v68 != 0 {
		v33 = v33 + int32(20)
		v35 = v66
		v36 = v68
		goto L11
	} else {
		goto L20
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v46 = v44 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v46) {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v50 = int32(1) << (uint(v46) % 32)
	if v50&int32(10060) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v62 = int32(base.Ui32(v44)>>(uint(int32(8))%32)) & int32(65535)
	goto L13
L17:
	;
	goto L18
L18:
	;
	if v50&int32(22578) == int32(0) {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v62 = int32(0)
	goto L13
L20:
	;
	goto L12
L21:
	;
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v112 = v102 + v107<<(uint(int32(1))%32) + int32(12)
	if v112 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v127 = v103
	goto L23
L23:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(24))), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4)))
	v138 = (v102 + int32(7)) & int32(-8)
	v139 = v134 + v138
	if base.Ui32(v131) < base.Ui32(v139) {
		goto L32
	} else {
		goto L33
	}
L24:
	;
	v114 = v112
	goto L26
L25:
	;
	v114 = int32(64)
	goto L26
L26:
	;
	v116 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v114, int32(0))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	if v116 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v116
	goto L30
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v116
	v127 = v116
	goto L23
L31:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v162 = F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm(m, v160, v161, l1, l4)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L6
	} else {
		goto L37
	}
L32:
	;
	v142 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v127, v102)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L6
	} else {
		goto L35
	}
L33:
	;
	v150 = v128
	v151 = v134
	v152 = v139
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(36))), 0, 4))) = v152
	v160 = v150 + v151
	goto L31
L35:
	;
	if v142 == int32(0) {
		v160 = int32(0)
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(36))), 0, 4)))
	v150 = v142
	v151 = v148
	v152 = v148 + v138
	goto L34
L37:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 168, 4)))
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 2))))
	if v169 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v175 = int32(0)
	goto L40
L39:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 32, 4)))
	v175 = int32(base.Ui32(v170)>>(uint(int32(20))%32)) & int32(1023)
	goto L40
L40:
	;
	v177 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v162, v165, v166, v175, int32(-1), l3)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v177
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4)))
	if v181 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v182 = F__Z23page_cur_insert_rec_zipP10page_cur_tPKhPtP5mtr_t(m, l0, v162, v177, l5)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L6
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v185 = F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m, l0, v162, v177, l5)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L6
	} else {
		goto L46
	}
L45:
	;
	return v182
L46:
	;
	return v185
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
