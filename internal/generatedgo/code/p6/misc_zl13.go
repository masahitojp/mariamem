package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL13cmp_timestampPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v7 = int32(1)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v9 == v7 {
		return int32(0) - (v8 ^ int32(1))
	} else {
		if v8&int32(1) != 0 {
			v30 = v7
			return v30
		} else {
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			if v19 < v20 {
				return int32(-1)
			} else {
				if v20 < v19 {
					v30 = v7
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if base.Ui32(v26) < base.Ui32(v27) {
						v30 = int32(-1)
					} else {
						v30 = base.B2i32(base.Ui32(v27) < base.Ui32(v26))
					}
				}
				return v30
			}
		}
	}
}
func F__ZL13find_bookmarkPKcS0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l2&int32(256) != 0 {
		v14 = F_strlen(m, l1)
		mBase = m.M
		if l0 != 0 {
			v15 = F_strlen(m, l0)
			mBase = m.M
			v16 = v15 + v14
			v21 = v10 - (v16+int32(18))&int32(-16)
			m.G0 = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8714431)
			v29 = v21 + int32(1)
			v32 = m.G0
			v34 = v32 - int32(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v10
			if l0 != 0 {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
				v37 = v29
				v38 = l0
				v39 = v36
				for {
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v42)
					if v42 != 0 {
						v44 = int32(1)
						v37 = v37 + v44
						v38 = v38 + v44
						continue
					} else {
					}
					v49 = v39 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v49
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
					if v51 != 0 {
						v38 = v51
						v39 = v49
						continue
					} else {
						break
					}
					break
				}
				v52 = v37
			} else {
				v52 = v29
			}
			v57 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v57)
			v64 = v29
			for {
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
				if v68 != int32(45) {
				} else {
					v73 = int32(95)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v73)
					v64 = v64 + int32(1)
					continue
				}
				if v68 != 0 {
					v64 = v64 + int32(1)
					continue
				} else {
					break
				}
				break
			}
			v93 = v16 + int32(2)
			v96 = v21
		} else {
			v81 = v10 - (v14+int32(17))&int32(-16)
			m.G0 = v81
			v84 = v14 + int32(1)
			if v84 == int32(0) {
				v93 = v84
				v96 = v81
			} else {
				base.MemoryCopy(m, v81+int32(1), l1, v84)
				v93 = v84
				v96 = v81
			}
		}
		v103 = int32(base.Ui32(l2)>>(uint(int32(8))%32))&int32(128) | l2&int32(127)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
		v106 = F_my_hash_search(m, int32(27478320), v96, v93)
		mBase = m.M
		v109 = m.ExcPending
		if v109 != 0 {
			return int32(0)
		} else {
			v114 = v106
			m.G0 = v10 + int32(16)
			return v114
		}
	} else {
		v114 = int32(0)
		m.G0 = v10 + int32(16)
		return v114
	}
}
func F__ZL13fix_server_idP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l2 == int32(2) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403408, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4))) = v7
	} else {
	}
	return int32(0)
}
func F__ZL13rr_from_cacheP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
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
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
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
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v14 == v15 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v280
L2:
	;
	goto L5
L3:
	;
	v232 = v14
	goto L4
L4:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v243)), 0, 1))))
	if v245 != 0 {
		goto L63
	} else {
		goto L64
	}
L5:
	;
	v29 = int32(-1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 4)))
	if v35 == int32(2) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v232 = v223
	goto L4
L7:
	;
	v38 = int32(40)
	goto L9
L8:
	;
	v38 = int32(16)
	goto L9
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v38)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	v45 = v31 - (v32 + base.I64_extend_i32_s(v40-v41))
	v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	if base.Ui64(v45) < base.Ui64(v46) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v48 = v45
	goto L12
L11:
	;
	v48 = v46
	goto L12
L12:
	;
	if v48 == int64(0) {
		v280 = v29
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	v54 = base.I32_wrap_i64(v48)
	if base.Ui32(v53+v54) <= base.Ui32(v52) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v66 = base.I32_div_u_s(v54, v65)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if base.Ui32(v54) < base.Ui32(v65) {
		goto L25
	} else {
		goto L26
	}
L15:
	;
	if v54 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v61 = F__my_b_read(m, v30, v51, v54)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	base.MemoryCopy(m, v51, v53, v54)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v58 + v54
	goto L14
L21:
	;
	return int32(0)
L22:
	;
	if v61 != 0 {
		v280 = v29
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L14
L24:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v226 = v225 * v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v223 + v226
	if v226 == int32(0) {
		goto L5
	} else {
		goto L61
	}
L25:
	;
	F_my_qsort(m, v67, v66, int32(11), int32(9904))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L21
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v66) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L24
L29:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	F_my_qsort(m, v158, v66, int32(11), int32(9904))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L21
	} else {
		goto L49
	}
L30:
	;
	v77 = int32(1)
	if base.Ui32(v66) <= base.Ui32(v77) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v130 = v67
	v131 = int32(0)
	v132 = v73
	v133 = v65
	goto L32
L32:
	;
	if v133 != 0 {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v80 = v77
	goto L35
L34:
	;
	v80 = v66
	goto L35
L35:
	;
	v87 = v67
	v88 = int32(0)
	v89 = v73
	v90 = v65
	goto L36
L36:
	;
	if v90 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v80&int32(1) == int32(0) {
		goto L29
	} else {
		goto L45
	}
L38:
	;
	base.MemoryCopy(m, v87, v89, v90)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v102 = int32(base.Ui32(v88) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(10))), 0, 1))) = uint8(v102)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(8))), 0, 2))) = uint16(v88)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v108 = v89 + v107
	if v107 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	base.MemoryCopy(m, v87+int32(11), v108, v107)
	goto L43
L42:
	;
	goto L43
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(21))), 0, 1))) = uint8(v102)
	v118 = v88 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(19))), 0, 2))) = uint16(v118)
	v121 = v87 + int32(22)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v123 = v108 + v122
	v125 = v88 + int32(2)
	if v80&int32(-2) != v125 {
		v87 = v121
		v88 = v125
		v89 = v123
		v90 = v122
		goto L36
	} else {
		goto L44
	}
L44:
	;
	goto L37
L45:
	;
	v130 = v121
	v131 = v125
	v132 = v123
	v133 = v122
	goto L32
L46:
	;
	base.MemoryCopy(m, v130, v132, v133)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v143 = int32(base.Ui32(v131) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 10, 1))) = uint8(v143)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 2))) = uint16(v131)
	goto L29
L49:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v166 = v163
	v168 = int32(0)
	goto L50
L50:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v177 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L24
L52:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	base.MemoryCopy(m, v178, v166, v177)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 2))))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(10))), 0, 1))))
	v193 = v181 + v182*(v185|v188<<(uint(int32(16))%32))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v195 = F__ZN7handler10ha_rnd_posEPhS0_(m, v180, v193, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L21
	} else {
		goto L55
	}
L55:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v198 = v193 + v197
	if v195&int32(65535) != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v209 = v168 + int32(1)
	if base.Ui32(v209) < base.Ui32(v66) {
		v166 = v166 + int32(11)
		v168 = v209
		goto L50
	} else {
		goto L60
	}
L57:
	;
	v201 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v201)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 2))) = uint16(v195)
	goto L56
L58:
	;
	goto L59
L59:
	;
	v204 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v204)
	goto L56
L60:
	;
	goto L51
L61:
	;
	goto L6
L62:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v273 + v274
	v280 = v272
	goto L1
L63:
	;
	v246 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v247 != int32(1) {
		v272 = v246
		goto L62
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 428, 4)))
	if v257 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 40, 4)))
	m.T0[v253].(func(*base.Module, int32, int32, int32))(m, v250, v246, int32(0))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L21
	} else {
		goto L67
	}
L67:
	;
	v272 = v246
	goto L62
L68:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 36, 4)))
	base.MemoryCopy(m, v259, v232, v257)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
	if v261 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v272 = int32(0)
	goto L62
L72:
	;
	goto L73
L73:
	;
	v265 = int32(0)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v268 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v13, v266, v265)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L21
	} else {
		goto L74
	}
L74:
	;
	v272 = v265
	goto L62
}
