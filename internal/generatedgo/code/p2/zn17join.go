package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17JOIN_CACHE_HASHED10get_recordEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v2 + v3
	v6 = F__ZN10JOIN_CACHE10get_recordEv(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN17JOIN_CACHE_HASHED4initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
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
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v222 int32
	_ = v222
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v237 int32
	_ = v237
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v243, v243__h uint64
	_, _ = v243, v243__h
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v3
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v22
	v24 = F__ZN10JOIN_CACHE4initEb(m, l0, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v284
L2:
	;
	return int32(0)
L3:
	;
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 368, 4)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1968, 8)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1912, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v30
	F_my_printf_error(m, int32(1037), int32(8909697), int32(0), v15)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if l1 != 0 {
		v284 = v3
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v284 = int32(1)
	goto L1
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 368, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v44 = F_alloc_root(m, v42, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v44
	if v44 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v284 = int32(1)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v50 + v51
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v50 + v54
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 572, 4)))
	if v58 == int32(64) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 564, 4)))
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = int32(14978)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = int32(14979)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v69
	if v69 == v70 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	v67 = v61
	goto L13
L15:
	;
	goto L16
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 112, 4)))
	v67 = v63 + v58*int32(120)
	goto L13
L17:
	;
	F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv(m, l0)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L2
	} else {
		goto L26
	}
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
	v87 = v81
	goto L19
L19:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 516, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, v97)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L2
	} else {
		goto L21
	}
L20:
	;
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = int32(14980)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = int32(14981)
	goto L17
L21:
	;
	if v100 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v103 = v87 + int32(28)
	if base.Ui32(v103) < base.Ui32(v81+v69*int32(28)) {
		v87 = v103
		goto L19
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L20
L25:
	;
	goto L17
L26:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v130 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	v132 = v131
	goto L29
L28:
	;
	v132 = v3
	goto L29
L29:
	;
	v133 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v127 + v128 + v132
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v138 != int32(1) {
		v284 = v133
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v141 == int32(0) {
		v284 = v133
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v145 = l0 + int32(200)
	v146 = int32(0)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v148 = int32(28)
	v150 = v147 + v141*v148
	v152 = v147 + v148
	if base.Ui32(v152) < base.Ui32(v150) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v262 = v250
	v263 = v251
	goto L50
L33:
	;
	v154 = v150
	goto L35
L34:
	;
	v154 = v152
	goto L35
L35:
	;
	v155 = int32(28)
	v156 = v154 - v155
	v157 = base.B2i32(v147 != v156)
	v161 = base.I32_div_u_s(v156-(v147+v157), v155)
	v162 = v161 + v157
	if base.Ui32(v162) < base.Ui32(v155) {
		v250 = v146
		v251 = v147
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v166 = v147 + int32(28)
	if base.Ui32(v166) < base.Ui32(v150) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v168 = v150
	goto L39
L38:
	;
	v168 = v166
	goto L39
L39:
	;
	v169 = int32(28)
	v170 = v168 - v169
	v171 = base.B2i32(v147 != v170)
	v175 = base.I32_div_u_s(v170-(v147+v171), v169)
	if base.Ui32(v145) < base.Ui32(v147+(v175+v171)*v169+int32(8)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if base.Ui32(v147+int32(4)) < base.Ui32(l0+int32(204)) {
		v250 = v146
		v251 = v147
		goto L32
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v191 = v162 + int32(1)
	v193 = v191 & int32(3)
	if v193 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L42
L44:
	;
	v195 = v193
	goto L46
L45:
	;
	v195 = int32(4)
	goto L46
L46:
	;
	v204 = v147 + int32(88)
	v205 = v161 ^ int32(-1) + v195 - v157
	v208, v208__h = 0x0, 0x0
	goto L47
L47:
	;
	v222 = int32(0)
	v233, v233__h = base.Simd_p_fx475(m, v204-int32(84), v204-int32(56), v204-int32(28), v204, v208, v208__h)
	v237 = v205 + int32(4)
	if v237 != 0 {
		v204 = v204 + int32(112)
		v205 = v237
		v208, v208__h = v233, v233__h
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v243, v243__h = base.Simd_p_fx476(m, v233, v233__h)
	v244 = int32(0)
	base.Simd_p_v128_store32_lane(m, v145, v244, v244, v243, v243__h)
	v250 = base.Simd_p_i32x4_extract_lane(v243, v243__h, v244)
	v251 = v147 + (v191-v195)*int32(28)
	goto L32
L49:
	;
	goto L48
L50:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+int32(4))), 0, 4)))
	v276 = v262 + v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v276
	v279 = v263 + int32(28)
	if base.Ui32(v279) < base.Ui32(v150) {
		v262 = v276
		v263 = v279
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v284 = int32(0)
	goto L1
L52:
	;
	goto L51
}
