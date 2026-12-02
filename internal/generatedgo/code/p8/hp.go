package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_hp_find_block(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v12 = v10 - int32(1)
	if v12 <= int32(0) {
		v76 = l1
		v78 = v9
	} else {
		if v12&int32(1) != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v12*int32(12))), 8, 4)))
			v21 = base.I32_div_u_s(l1, v20)
			v24 = int32(2)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v21<<(uint(v24)%32))), 0, 4)))
			v30 = l1 - v21*v20
			v31 = v10 - v24
			v32 = v27
		} else {
			v30 = l1
			v31 = v12
			v32 = v9
		}
		if v10 == int32(2) {
			v76 = v30
			v78 = v32
		} else {
			v44 = v30
			v45 = v31*int32(12) + l0 + int32(8)
			v46 = v32
			v47 = v31 + int32(2)
			for {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v52 = base.I32_div_u_s(v44, v51)
				v54 = v44 - v52*v51
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45-int32(12))), 0, 4)))
				v58 = base.I32_div_u_s(v54, v57)
				v60 = v54 - v58*v57
				v61 = int32(2)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v52<<(uint(v61)%32))), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v58<<(uint(v61)%32))), 0, 4)))
				v72 = v47 - v61
				if v61 < v72 {
					v44 = v60
					v45 = v45 - int32(24)
					v46 = v68
					v47 = v72
					continue
				} else {
					break
				}
				break
			}
			v76 = v60
			v78 = v68
		}
	}
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	return v78 + v83*v76
}
func F_hp_rb_key_length(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	return v3
}
func F_hp_rb_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v15 == int32(0) {
		v303 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v303 - l1
L2:
	;
	if l3 == int32(0) {
		v303 = l1
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v26 = l2
	v27 = l3
	v28 = l1
	v31 = v20
	goto L4
L4:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 21, 1))))
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v303 = v282
	goto L1
L6:
	;
	v293 = v31 + int32(24)
	if base.Ui32(v20+v15*int32(24)) <= base.Ui32(v293) {
		v303 = v282
		goto L1
	} else {
		goto L71
	}
L7:
	;
	v195 = v184 & int32(3)
	if v195 != 0 {
		goto L59
	} else {
		goto L60
	}
L8:
	;
	v178 = v51
	v183 = v59
	v184 = v56
	goto L7
L9:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 1))))
	if v174 == int32(15) {
		goto L56
	} else {
		goto L57
	}
L10:
	;
	v39 = int32(1)
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v41 = v39 - v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v41)
	v44 = v28 + v39
	v46 = v26 + v39
	if v40 == v39 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	v50 = v26
	v51 = v28
	goto L12
L12:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 14, 2))))
	if v53&int32(64) != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v50 = v46
	v51 = v44
	goto L12
L14:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	if v56 == int32(0) {
		v280 = v50
		v282 = v51
		goto L6
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if v53&int32(40) != 0 {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v59 = v50 + v56
	if base.Ui32(v56) < base.Ui32(int32(16)) {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	if base.B2i32(base.Ui32(v51) < base.Ui32(v59))&base.B2i32(base.Ui32(v50) < base.Ui32(v51+v56)) != 0 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v71 = v56 & int32(65520)
	v73 = v51 + v71
	v78 = v51
	v82 = v59 - int32(16)
	v85 = v71
	goto L20
L20:
	;
	v88 = int32(0)
	base.Simd_p_fx196(m, v82, v78, 0x0, 0x0)
	v94 = int32(16)
	v99 = v85 - v94
	if v99 != 0 {
		v78 = v78 + v94
		v82 = v82 - v94
		v85 = v99
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v56 != v71 {
		v178 = v73
		v183 = v59 - v71
		v184 = v56 & int32(15)
		goto L7
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	v280 = v50
	v282 = v73
	goto L6
L24:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	v105 = v50 + int32(2)
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 88, 4)))
	v109 = base.I32_div_u_s(v106, v108)
	if base.Ui32(v106) < base.Ui32(v103) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 88, 4)))
	if base.Ui32(v145) < base.Ui32(int32(2)) {
		v166 = v143
		goto L45
	} else {
		goto L46
	}
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v139)
	if v122 != 0 {
		goto L42
	} else {
		goto L43
	}
L28:
	;
	v111 = v106
	goto L30
L29:
	;
	v111 = v103
	goto L30
L30:
	;
	if base.Ui32(v109) < base.Ui32(v111) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 104, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32) int32)(m, v107, v105, v105+v111, v109)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v120 = v109
	goto L33
L33:
	;
	if base.Ui32(v120) < base.Ui32(v111) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	return int32(0)
L35:
	;
	v120 = v116
	goto L33
L36:
	;
	v122 = v120
	goto L38
L37:
	;
	v122 = v111
	goto L38
L38:
	;
	if base.Ui32(v122) < base.Ui32(int32(255)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v138 = v51 + int32(1)
	v139 = v122
	goto L27
L40:
	;
	goto L41
L41:
	;
	v127 = int32(8)
	v133 = v122<<(uint(v127)%32) | int32(base.Ui32(v122&int32(65280))>>(uint(v127)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 2))) = uint16(v133)
	v138 = v51 + int32(3)
	v139 = int32(255)
	goto L27
L42:
	;
	base.MemoryCopy(m, v138, v105, v122)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v280 = v105
	v282 = v122 + v138
	goto L6
L45:
	;
	if v166 != 0 {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	v149 = base.I32_div_u_s(v143, v145)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 104, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32, int32, int32, int32) int32)(m, v144, v50, v143+v50, v149)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L34
	} else {
		goto L47
	}
L47:
	;
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	if base.Ui32(v152) < base.Ui32(v154) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v156 = v152
	goto L50
L49:
	;
	v156 = v154
	goto L50
L50:
	;
	if base.Ui32(v154) <= base.Ui32(v152) {
		v166 = v156
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 104, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 52, 4)))
	m.T0[v163].(func(*base.Module, int32, int32, int32, int32))(m, v158, v156+v51, v154-v156, int32(32))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L34
	} else {
		goto L52
	}
L52:
	;
	v166 = v156
	goto L45
L53:
	;
	base.MemoryCopy(m, v51, v50, v166)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	v280 = v50
	v282 = v51 + v170
	goto L6
L56:
	;
	v177 = v26 + int32(3)
	goto L58
L57:
	;
	v177 = v46
	goto L58
L58:
	;
	v280 = v177
	v282 = v44
	goto L6
L59:
	;
	v198 = v178
	v202 = v195
	v203 = v183
	goto L62
L60:
	;
	v220 = v178
	v225 = v183
	v226 = v184
	goto L61
L61:
	;
	if base.Ui32(v184-int32(1)) < base.Ui32(int32(3)) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v212 = int32(1)
	v213 = v203 - v212
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v214)
	v217 = v198 + v212
	v219 = v202 - v212
	if v219 != 0 {
		v198 = v217
		v202 = v219
		v203 = v213
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v220 = v217
	v225 = v213
	v226 = v184 & int32(65532)
	goto L61
L64:
	;
	goto L63
L65:
	;
	v280 = v50
	v282 = v220
	goto L6
L66:
	;
	goto L67
L67:
	;
	v238 = v220
	v242 = v225 - int32(4)
	v244 = v226
	goto L68
L68:
	;
	v252 = int32(3)
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v252)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v254)
	v256 = int32(1)
	v258 = int32(2)
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v258)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v256)), 0, 1))) = uint8(v260)
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v256)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v258)), 0, 1))) = uint8(v266)
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v252)), 0, 1))) = uint8(v270)
	v272 = int32(4)
	v275 = v238 + v272
	v277 = v244 - v272
	if v277 != 0 {
		v238 = v275
		v242 = v242 - v272
		v244 = v277
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v280 = v50
	v282 = v275
	goto L6
L70:
	;
	goto L69
L71:
	;
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	v298 = int32(base.Ui32(v27) >> (uint(int32(1)) % 32))
	if v298 != 0 {
		v26 = v280 + v295
		v27 = v298
		v28 = v282
		v31 = v293
		goto L4
	} else {
		goto L72
	}
L72:
	;
	goto L5
}
func F_hp_rb_write_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v14 = F_hp_rb_make_key(m, l1, v13, l2, l3)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v21 = v19 & v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 448, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v14
		if v21 != 0 {
			v26 = int32(131137)
		} else {
			v26 = int32(4)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v26
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v34 = F_tree_insert(m, l1+int32(112), v31, v14, v9+int32(4))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 == int32(0) {
				v38 = m.G1
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(121)
				v53 = v18
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 96, 8)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 96, 8))) = v45 + base.I64_extend_i32_u(v46-v28)
				v53 = int32(0)
			}
			m.G0 = v9 + int32(16)
			return v53
		}
	}
}
func F_hp_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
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
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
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
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v461 int32
	_ = v461
	v5 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(32)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4)))
	if v22 == v5 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v19 + int32(32)
	return v461
L2:
	;
	v426 = m.G1
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426+int32(368))), 0, 4)))
	goto L90
L3:
	;
	v415 = l3
	v421 = v5
	goto L2
L4:
	;
	goto L5
L5:
	;
	v26 = int32(0)
	base.Simd_p_fx328(m, v19)
	goto L6
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v45 = v36
	v49 = l2
	goto L10
L8:
	;
	goto L9
L9:
	;
	v248 = l1 + int32(20)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v251 = int32(1)
	v253 = v249 & (v250 - v251)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4)))
	if base.Ui32(v253) < base.Ui32(v259) {
		goto L53
	} else {
		goto L54
	}
L10:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 2))))
	v57 = v49 + v56
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 21, 1))))
	if v58 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L9
L12:
	;
	v229 = v45 + int32(24)
	if base.Ui32(v229) < base.Ui32(v36+v35*int32(24)) {
		v45 = v229
		v49 = v221
		goto L10
	} else {
		goto L52
	}
L13:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 1))))
	switch v82 - int32(1) {
	case 0:
		goto L24
	default:
		goto L25
	case 14:
		goto L23
	}
L14:
	;
	v80 = v49
	v81 = v57
	goto L13
L15:
	;
	goto L16
L16:
	;
	v62 = v57 + int32(1)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v63 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v65 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v64<<(uint(v65)%32) | v65 ^ v64
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 1))))
	if v73 == int32(15) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v80 = v49 + int32(1)
	v81 = v62
	goto L13
L20:
	;
	v76 = v57 + int32(3)
	goto L22
L21:
	;
	v76 = v62
	goto L22
L22:
	;
	v221 = v76
	goto L12
L23:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v188) {
		goto L44
	} else {
		goto L45
	}
L24:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v167) {
		goto L35
	} else {
		goto L36
	}
L25:
	;
	if base.Ui32(v81) <= base.Ui32(v80) {
		v221 = v81
		goto L12
	} else {
		goto L26
	}
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if (v81-v80)&int32(1) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v81-int32(1) == v80 {
		v221 = v81
		goto L12
	} else {
		goto L31
	}
L28:
	;
	v108 = v87
	v110 = v86
	v111 = v80
	goto L27
L29:
	;
	goto L30
L30:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	v95 = v86 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v95
	v104 = v93*(v87&int32(63)+v86) + v87<<(uint(int32(8))%32) ^ v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v104
	v108 = v104
	v110 = v95
	v111 = v80 + int32(1)
	goto L27
L31:
	;
	v121 = v110 + int32(3)
	v123 = v108
	v124 = v111
	goto L32
L32:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v121
	v135 = int32(63)
	v138 = int32(3)
	v141 = int32(8)
	v144 = v133*(v121+v123&v135-v138) + v123<<(uint(v141)%32) ^ v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v144
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(1))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v121 + v138
	v159 = v148*(v121+v144&v135) + v144<<(uint(v141)%32) ^ v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v159
	v164 = v124 + int32(2)
	if v164 != v81 {
		v121 = v121 + int32(6)
		v123 = v159
		v124 = v164
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v221 = v81
	goto L12
L34:
	;
	goto L33
L35:
	;
	v171 = base.I32_div_u_s(v56, v167)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 104, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32, int32, int32, int32) int32)(m, v166, v80, v56+v80, v171)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v180 = v56
	goto L37
L37:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 108, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 36, 4)))
	m.T0[v183].(func(*base.Module, int32, int32, int32, int32))(m, v19, v166, v80, v180)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L38
	} else {
		goto L43
	}
L38:
	;
	return int32(0)
L39:
	;
	if base.Ui32(v174) < base.Ui32(v56) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v179 = v174
	goto L42
L41:
	;
	v179 = v56
	goto L42
L42:
	;
	v180 = v179
	goto L37
L43:
	;
	v221 = v81
	goto L12
L44:
	;
	v192 = v80 + int32(2)
	v194 = base.I32_div_u_s(v56, v188)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 104, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32, int32, int32, int32) int32)(m, v187, v192, v186+v192, v194)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L38
	} else {
		goto L47
	}
L45:
	;
	v201 = v186
	goto L46
L46:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 108, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 36, 4)))
	m.T0[v207].(func(*base.Module, int32, int32, int32, int32))(m, v19, v187, v80+int32(2), v201)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L38
	} else {
		goto L51
	}
L47:
	;
	if base.Ui32(v197) < base.Ui32(v186) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v200 = v197
	goto L50
L49:
	;
	v200 = v186
	goto L50
L50:
	;
	v201 = v200
	goto L46
L51:
	;
	v221 = v81 + int32(2)
	goto L12
L52:
	;
	goto L11
L53:
	;
	v261 = v253
	goto L55
L54:
	;
	v261 = (int32(base.Ui32(v250)>>(uint(v251)%32)) - v251) & v249
	goto L55
L55:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 64, 4)))
	v271 = v269 - int32(1)
	if v271 <= int32(0) {
		v335 = v261
		v337 = v268
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v347 = int32(1)
	v349 = v345 & (v346 - v347)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4)))
	if base.Ui32(v349) < base.Ui32(v355) {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 68, 4)))
	v344 = v337 + v342*v335
	goto L56
L58:
	;
	if v271&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v271*int32(12))), 8, 4)))
	v280 = base.I32_div_u_s(v261, v279)
	v283 = int32(2)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v280<<(uint(v283)%32))), 0, 4)))
	v289 = v261 - v280*v279
	v290 = v269 - v283
	v291 = v286
	goto L61
L60:
	;
	v289 = v261
	v290 = v271
	v291 = v268
	goto L61
L61:
	;
	if v269 == int32(2) {
		v335 = v289
		v337 = v291
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v303 = v289
	v304 = v290*int32(12) + v248 + int32(8)
	v305 = v291
	v306 = v290 + int32(2)
	goto L63
L63:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v311 = base.I32_div_u_s(v303, v310)
	v313 = v303 - v311*v310
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304-int32(12))), 0, 4)))
	v317 = base.I32_div_u_s(v313, v316)
	v319 = v313 - v317*v316
	v320 = int32(2)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+v311<<(uint(v320)%32))), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323+v317<<(uint(v320)%32))), 0, 4)))
	v331 = v306 - v320
	if v320 < v331 {
		v303 = v319
		v304 = v304 - int32(24)
		v305 = v327
		v306 = v331
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v335 = v319
	v337 = v327
	goto L57
L65:
	;
	goto L64
L66:
	;
	v357 = v349
	goto L68
L67:
	;
	v357 = (int32(base.Ui32(v346)>>(uint(v347)%32)) - v347) & v345
	goto L68
L68:
	;
	if v261 != v357 {
		v415 = l3
		v421 = v5
		goto L2
	} else {
		goto L69
	}
L69:
	;
	v363 = v344
	v364 = l3
	v370 = v5
	goto L70
L70:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	v376 = F_hp_key_cmp(m, l1, v375, l2)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L38
	} else {
		goto L73
	}
L71:
	;
	v415 = v407
	v421 = v408
	goto L2
L72:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	if v409 != 0 {
		v363 = v409
		v364 = v407
		v370 = v408
		goto L70
	} else {
		goto L89
	}
L73:
	;
	if v376 != 0 {
		v407 = v364
		v408 = v370
		goto L72
	} else {
		goto L74
	}
L74:
	;
	switch v364 {
	case 0:
		goto L78
	case 1:
		goto L75
	case 2:
		goto L77
	case 3:
		goto L76
	default:
		v407 = v364
		v408 = v370
		goto L72
	}
L75:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v407 = base.B2i32(v404 != v405)
	v408 = v370
	goto L72
L76:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	if v399 != v400 {
		goto L86
	} else {
		goto L87
	}
L77:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v381 != v382 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v363
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v379
	v461 = v379
	goto L1
L79:
	;
	v407 = int32(2)
	v408 = v363
	goto L72
L80:
	;
	goto L81
L81:
	;
	v385 = m.G1
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(368))), 0, 4)))
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = int32(120)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v370
	if v370 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v394 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v394
	v461 = v394
	goto L1
L84:
	;
	goto L85
L85:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v397
	v461 = v397
	goto L1
L86:
	;
	v407 = int32(3)
	v408 = v370
	goto L72
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v363
	v461 = v399
	goto L1
L89:
	;
	goto L71
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = int32(120)
	if v415 != int32(2) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	if l3 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L92:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v434 != 0 {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v421
	if v421 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v438 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v438
	v461 = v438
	goto L1
L95:
	;
	goto L96
L96:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v441
	v461 = v441
	goto L1
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	v461 = int32(0)
	goto L1
L98:
	;
	if v415 == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v447 = m.G1
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447+int32(368))), 0, 4)))
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = int32(123)
	goto L97
}
