package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_alloc_dynamic(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v22 int32
	_ = v22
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
	var v38 int32
	_ = v38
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
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v8 != v9 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v68 = v8
		v69 = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v68 + int32(1)
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		return v69 + v77*v68
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v13&int32(256) != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v22 = F_my_malloc(m, v16*(v17+v8), v13|int32(16))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v22 == int32(0) {
					return int32(0)
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v28 == int32(0) {
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v32 = v31 * v28
						if v32 == int32(0) {
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							base.MemoryCopy(m, v22, v35, v32)
						}
					}
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v38 & int32(-257)
					v58 = v22
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v58
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v63 + v64
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v68 = v67
					v69 = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v68 + int32(1)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					return v69 + v77*v68
				}
			}
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v49 = F_my_realloc(m, v42, v43*(v44+v8), v13|int32(80))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v49 != 0 {
					v58 = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v58
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v63 + v64
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v68 = v67
					v69 = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v68 + int32(1)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					return v69 + v77*v68
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F_dynamic_column_exists_internal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 8))) = int64(0)
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(56), v19, v19__h)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v22 == v4 {
		v83 = v4
		m.G0 = v15 + int32(80)
		return v83
	} else {
		v25 = int32(-1)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
		if base.Ui32(int32(7)) < base.Ui32(v27) {
			v83 = v25
			m.G0 = v15 + int32(80)
			return v83
		} else {
			v31 = base.B2i32(base.Ui32(int32(3)) < base.Ui32(v27))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v31
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31*int32(48))), 16213472, 4)))
			if base.Ui32(v22) < base.Ui32(v35) {
				v83 = v25
				m.G0 = v15 + int32(80)
				return v83
			} else {
				v39 = v27&int32(3) + v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v39 + int32(1)
				v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v43
				if base.Ui32(int32(4)) <= base.Ui32(v27) {
					v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 2))))
					v49 = v48
				} else {
					v49 = int32(0)
				}
				v50 = v26 + v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v50
				v53 = v39 + int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v53
				v55 = v53 * v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v55
				v57 = v55 + v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v57
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v49
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v49 + v57
				v63 = v55 + v35 + v49
				if base.Ui32(v22) < base.Ui32(v63) {
					v83 = v25
					m.G0 = v15 + int32(80)
					return v83
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v22 + v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v22 - v63
					if v43 == int32(0) {
						v83 = int32(0)
						m.G0 = v15 + int32(80)
						return v83
					} else {
						v74 = F_find_column(m, v15+int32(12), l1, l2)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							if v74 != 0 {
								v83 = v25
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
								v83 = base.B2i32(v78 != int32(0))
							}
							m.G0 = v15 + int32(80)
							return v83
						}
					}
				}
			}
		}
	}
}
func F_get_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v5) <= base.Ui32(l2) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v7 == int32(0) {
			return
		} else {
			base.MemoryFill(m, l1, int32(0), v7)
			return
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v12 == int32(0) {
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			base.MemoryCopy(m, l1, v15+l2*v12, v12)
		}
		return
	}
}
func F_update_dynamic_record_2(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v161 int64
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v171 int64
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v235 int64
	_ = v235
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v243 int32
	_ = v243
	var v244 int64
	_ = v244
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v257 int64
	_ = v257
	var v259 int32
	_ = v259
	var v265 int64
	_ = v265
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int64
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int64
	_ = v283
	var v285 int32
	_ = v285
	var v308 int32
	_ = v308
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(176)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4))) = v5
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 792, 8)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 8)))
	v25 = v22 - v24
	if base.Ui64(base.I64_extend_i32_u(l3)) <= base.Ui64(v25) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(176)
	return v308
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = l3
	v51 = l1
	v53 = l3
	goto L8
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(l3) <= base.Ui32(v28) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	if base.Ui64(base.I64_extend_i32_u(l3-v28+int32(20))) <= base.Ui64(v34+v25+v36*int64(-20)) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(135)
	v308 = int32(1)
	goto L1
L7:
	;
	v308 = int32(1)
	goto L1
L8:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 200, 8)))
	if v61 != v51 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v308 = int32(0)
	goto L1
L10:
	;
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	v272 = F__ma_write_part_record(m, l0, v257, v259, v265, v13+int32(164), v13+int32(160), v13+int32(156))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L14
	} else {
		goto L54
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = int64(-1)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v68 = F__ma_get_block_info(m, l0, v13+int32(80), v67, v51)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v253 = F__ma_find_writepos(m, l0, v53, v13+int32(168), v13+int32(152))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L14
	} else {
		goto L52
	}
L14:
	;
	return int32(0)
L15:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v68) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 8)))
	v81 = v77 + base.I32_wrap_i64(v78-v51)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v81
	if base.Ui32(v53) <= base.Ui32(v81) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v257 = v51
	v259 = v81
	goto L10
L21:
	;
	goto L22
L22:
	;
	v85 = v78 + base.I64_extend_i32_u(v77)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 8)))
	if v85 != v87 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if base.Ui32(int32(16777191)) < base.Ui32(v81) {
		goto L35
	} else {
		goto L36
	}
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 792, 8)))
	v91 = int32(16777212)
	v100 = (v53+base.B2i32(base.Ui32(int32(65519)) < base.Ui32(v53))-v81+int32(6))&int32(-4) + v81
	if base.Ui32(v91) <= base.Ui32(v100) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v103 = v91
	goto L27
L26:
	;
	v103 = v100
	goto L27
L27:
	;
	v105 = base.I64_extend_i32_u(v103 - v81)
	if base.Ui64(v90-v105) <= base.Ui64(v85) {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
	if v85 == v108 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v85 + v105
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 8)))
	v113 = v112
	goto L31
L30:
	;
	v113 = v85
	goto L31
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 8))) = v113 + v105
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v116 | int32(2304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v103
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1488, 1))))
	if v122 == int32(0) {
		v257 = v51
		v259 = v103
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 40, 8)))
	v133 = F__ma_update_tmp_file_size(m, v121+int32(1496), (v128+int64(8191))&int64(-8192))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L14
	} else {
		goto L33
	}
L33:
	;
	if v133 != 0 {
		goto L7
	} else {
		goto L34
	}
L34:
	;
	v257 = v51
	v259 = v103
	goto L10
L35:
	;
	v257 = v51
	v259 = v81
	goto L10
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = int32(0)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v144 = F__ma_get_block_info(m, l0, v13+int32(8), v143, v85)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L14
	} else {
		goto L38
	}
L38:
	;
	if v144&int32(4) == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v257 = v51
	v259 = v81
	goto L10
L40:
	;
	goto L41
L41:
	;
	v152 = F_unlink_deleted_block_2(m, l0, v13+int32(8))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L14
	} else {
		goto L42
	}
L42:
	;
	if v152 != 0 {
		goto L7
	} else {
		goto L43
	}
L43:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	v155 = v154 + v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v155
	if base.Ui32(v155) < base.Ui32(int32(16777213)) {
		v257 = v51
		v259 = v155
		goto L10
	} else {
		goto L44
	}
L44:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 200, 8)))
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 8)))
	v163 = int32(20)
	v165 = v155 - int32(16777212)
	if base.Ui32(v165) <= base.Ui32(v163) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v168 = v163
	goto L47
L46:
	;
	v168 = v165
	goto L47
L47:
	;
	v169 = base.I64_extend_i32_u(v168)
	v171 = v161 + (base.I64_extend_i32_u(v154) - v169)
	v172 = F_update_backward_delete_link_2(m, l0, v160, v171)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L14
	} else {
		goto L48
	}
L48:
	;
	if v172 != 0 {
		goto L7
	} else {
		goto L49
	}
L49:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))) = uint8(v174)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 8))) = int64(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v168)
	v179 = int32(8)
	v180 = int32(base.Ui32(v168) >> (uint(v179) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10, 1))) = uint8(v180)
	v182 = int32(16)
	v183 = int32(base.Ui32(v168) >> (uint(v182) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 9, 1))) = uint8(v183)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 200, 8)))
	v206 = base.I32_wrap_i64(v186)
	v209 = int32(4)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v186) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v186)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v186)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v186)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v209, int32(base.Ui32(v206)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v206)>>(uint(v182)%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v206)>>(uint(v179)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v206)
	base.Simd_p_v128_store64_lane(m, v13, int32(12), v174, __sv1, __sv1__h)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1320, 4)))
	v229 = m.T0[v228].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v13+v179, int32(20), v171, v209)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L14
	} else {
		goto L50
	}
L50:
	;
	if v229 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 200, 8))) = v171
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 192, 8)))
	v235 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 192, 8))) = v234 + v235
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 8))) = v239 + v235
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 8))) = v244 + v169
	v247 = v155 - v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v247
	v257 = v51
	v259 = v247
	goto L10
L52:
	;
	if v253 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8)))
	v257 = v256
	v259 = v255
	goto L10
L54:
	;
	if v272 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8))) = v274
	if v274 != int64(-1) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L9
L57:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
	if v278 != 0 {
		v51 = v274
		v53 = v278
		goto L8
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8))) = v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
	if v285 != 0 {
		v51 = v283
		v53 = v285
		goto L8
	} else {
		goto L63
	}
L60:
	;
	v280 = F_delete_dynamic_record_2(m, l0, v274, int32(1))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L14
	} else {
		goto L61
	}
L61:
	;
	if v280 != 0 {
		goto L7
	} else {
		goto L62
	}
L62:
	;
	goto L56
L63:
	;
	goto L56
}
func F_write_dynamic_record_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 792, 8)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
	v19 = v16 - v18
	v22 = base.I64_extend_i32_u(l2 + int32(20))
	if base.Ui64(v22) <= base.Ui64(v19) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(32)
	return v71
L2:
	;
	v40 = l2
	goto L6
L3:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	if base.Ui64(v22) <= base.Ui64(v24+v19+v26*int64(-20)) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v31 = m.G1
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(368))), 0, 4)))
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(135)
	v71 = int32(1)
	goto L1
L6:
	;
	v44 = int32(1)
	v49 = F__ma_find_writepos(m, l0, v40, v9+int32(8), v9+int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v71 = int32(0)
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v49 != 0 {
		v71 = v44
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))))
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v59 = int64(-1)
	goto L13
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 200, 8)))
	v59 = v58
	goto L13
L13:
	;
	v66 = F__ma_write_part_record(m, l0, v54, v55, v59, v9+int32(28), v9+int32(24), v9+int32(20))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	if v66 != 0 {
		v71 = v44
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	if v68 != 0 {
		v40 = v68
		goto L6
	} else {
		goto L16
	}
L16:
	;
	goto L7
}
