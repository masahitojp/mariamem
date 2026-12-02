package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hash_insert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v188 int32
	_ = v188
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v226 int64
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	v3 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32, int32) int32)(m, v40, v39, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L7
	}
L2:
	;
	v29 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l1, v23+int32(8), int32(1))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = v34
	v39 = l1 + v36
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v38 = v33
	v39 = v29
	goto L1
L7:
	;
	v44 = int32(1)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v45&v44 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	m.G0 = v23 + int32(16)
	return v315
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v51 = F_my_hash_first_from_hash_value(m, l0, v42, v39, v48, v23+int32(12))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v55 = F_alloc_dynamic(m, l0+int32(20))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	if v51 != 0 {
		v315 = v44
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	if v55 == int32(0) {
		v315 = v44
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v62 = int32(base.Ui32(v60) >> (uint(int32(1)) % 32))
	if v62 == int32(0) {
		v188 = v55
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v205 = int32(1)
	v207 = (v204 - v205) & v42
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v207) < base.Ui32(v213+v205) {
		goto L57
	} else {
		goto L58
	}
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v67 = v66 - v62
	v70 = int32(0)
	v72 = v55
	v73 = v67
	v76 = v3
	v77 = v3
	v81 = v3
	v82 = v3
	v83 = v3
	v84 = v3
	goto L18
L18:
	;
	v90 = v59 + v73*int32(12)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v70 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v157&int32(3) == int32(1) {
		goto L52
	} else {
		goto L53
	}
L20:
	;
	if v91&v62 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v93 = int32(1)
	v95 = (v92 - v93) & v91
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v95) < base.Ui32(v101) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v103 = v95
	goto L24
L23:
	;
	v103 = (int32(base.Ui32(v92)>>(uint(v93)%32)) - v93) & v91
	goto L24
L24:
	;
	if v103 == v67 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v188 = v72
	goto L16
L26:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v165 != int32(-1) {
		v70 = v157
		v72 = v158
		v73 = v165
		v76 = v159
		v77 = v160
		v81 = v161
		v82 = v162
		v83 = v163
		v84 = v164
		goto L18
	} else {
		goto L51
	}
L27:
	;
	if v70&int32(1) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	if v70&int32(4) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L30:
	;
	v115 = v70 & int32(4)
	if v115 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	if v70&int32(2) != 0 {
		goto L42
	} else {
		goto L43
	}
L33:
	;
	v116 = v72
	goto L35
L34:
	;
	v116 = v90
	goto L35
L35:
	;
	if v115 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v117 = v90
	goto L38
L37:
	;
	v117 = v72
	goto L38
L38:
	;
	if v115 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v120 = int32(5)
	goto L41
L40:
	;
	v120 = int32(3)
	goto L41
L41:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v157 = v120
	v158 = v117
	v159 = v116
	v160 = v77
	v161 = v121
	v162 = v91
	v163 = v83
	v164 = v84
	goto L26
L42:
	;
	v132 = v70
	v133 = v91
	goto L44
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v73
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v132 = v70&int32(4) | int32(3)
	v133 = v131
	goto L44
L44:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v157 = v132
	v158 = v72
	v159 = v90
	v160 = v77
	v161 = v134
	v162 = v133
	v163 = v83
	v164 = v84
	goto L26
L45:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v157 = v70&int32(1) | int32(4)
	v158 = v90
	v159 = v76
	v160 = v72
	v161 = v81
	v162 = v82
	v163 = v143
	v164 = v91
	goto L26
L46:
	;
	goto L47
L47:
	;
	if v70&int32(8) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v154 = v70
	v155 = v91
	goto L50
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v73
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v154 = v70&int32(1) | int32(12)
	v155 = v153
	goto L50
L50:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v157 = v154
	v158 = v72
	v159 = v76
	v160 = v90
	v161 = v81
	v162 = v82
	v163 = v156
	v164 = v155
	goto L26
L51:
	;
	goto L19
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(-1)
	goto L54
L53:
	;
	goto L54
L54:
	;
	if v157&int32(12) != int32(4) {
		v188 = v158
		goto L16
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = int32(-1)
	v188 = v158
	goto L16
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4))) = l1
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v305 = v303 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v305
	v307 = int32(0)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v305 != v308 {
		v315 = v307
		goto L8
	} else {
		goto L72
	}
L57:
	;
	v217 = v207
	goto L59
L58:
	;
	v217 = (int32(base.Ui32(v204)>>(uint(v205)%32)) - v205) & v42
	goto L59
L59:
	;
	v220 = v59 + v217*int32(12)
	if v188 == v220 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = int32(-1)
	goto L56
L61:
	;
	goto L62
L62:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4))) = v224
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8))) = v226
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(4))), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v232 = int32(1)
	v234 = v230 & (v231 - v232)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v234) < base.Ui32(v240+v232) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v244 = v234
	goto L65
L64:
	;
	v244 = (int32(base.Ui32(v231)>>(uint(v232)%32)) - v232) & v230
	goto L65
L65:
	;
	if v244 == v217 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v248 = base.I32_div_s(v188-v59, int32(12))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = v248
	goto L56
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = int32(-1)
	v255 = v244
	goto L69
L69:
	;
	v274 = v59 + v255*int32(12)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	if v275 != v217 {
		v255 = v275
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v279 = base.I32_div_s(v188-v59, int32(12))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = v279
	goto L56
L71:
	;
	goto L70
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v305 << (uint(int32(1)) % 32)
	v315 = v307
	goto L8
}
func F_my_hash_iterate(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = int32(8)
	v12 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v11)), 0, 4)))
	v16 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v15, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	if v16 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v23 = v12 - int32(1)
	if v23 != 0 {
		v11 = v11 + int32(12)
		v12 = v23
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L5
L11:
	;
	goto L10
}
func F_my_hash_sort_ucs2_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v93 int32
	_ = v93
	if base.Ui32(l3) < base.Ui32(int32(2)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v10 = l2 + l3
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v16 = l2
	goto L3
L3:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(1))), 0, 1))))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25<<(uint(int32(2))%32))), 0, 4)))
	if v29 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L1
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v40 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	v39 = v25<<(uint(int32(8))%32) | v23
	goto L5
L7:
	;
	goto L8
L8:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v23<<(uint(int32(1))%32))), 0, 2))))
	v39 = v38
	goto L5
L9:
	;
	v93 = v16 + int32(2)
	if base.Ui32(v10) <= base.Ui32(v93) {
		goto L1
	} else {
		goto L18
	}
L10:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v75 + int32(3)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v75+v79&int32(63))*v73 + v79<<(uint(int32(8))%32) ^ v79
	goto L9
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43 + int32(3)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v54 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v43+v47&int32(63))*(v39&int32(255)) + v47<<(uint(v54)%32) ^ v47
	v73 = int32(base.Ui32(v39) >> (uint(v54) % 32))
	goto L10
L12:
	;
	goto L13
L13:
	;
	m.T0[v40].(func(*base.Module, int32, int32))(m, l0, v39&int32(255))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return
L15:
	;
	v66 = int32(base.Ui32(v39) >> (uint(int32(8)) % 32))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v67 == int32(0) {
		v73 = v66
		goto L10
	} else {
		goto L16
	}
L16:
	;
	m.T0[v67].(func(*base.Module, int32, int32))(m, l0, v66)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	if base.Ui32(v16+int32(4)) <= base.Ui32(v10) {
		v16 = v93
		goto L3
	} else {
		goto L19
	}
L19:
	;
	goto L4
}
func F_my_hash_sort_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	v8 = l2 + l3
	if base.Ui32(l3) < base.Ui32(int32(21)) {
		v62 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v62) <= base.Ui32(l2) {
		v83 = v62
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v12 = v8 & int32(-4)
	if base.Ui32(v12) <= base.Ui32(l2) {
		v62 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v8) <= base.Ui32(v12) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v38 = (l2 + int32(3)) & int32(-4)
	if base.Ui32(v12) <= base.Ui32(v38) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v31 = v8
	goto L4
L6:
	;
	goto L7
L7:
	;
	v19 = v8
	goto L8
L8:
	;
	v23 = v19 - int32(1)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v24 != int32(32) {
		v62 = v19
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v31 = v23
	goto L4
L10:
	;
	if base.Ui32(v12) < base.Ui32(v23) {
		v19 = v23
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v62 = v31
	goto L1
L13:
	;
	goto L14
L14:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(1))), 0, 1))))
	if v42 != int32(32) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v62 = v31
	goto L1
L16:
	;
	goto L17
L17:
	;
	v48 = v31
	goto L18
L18:
	;
	if base.Ui32(v48) <= base.Ui32(v38) {
		v62 = v48
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v62 = v48
	goto L1
L20:
	;
	v54 = v48 - int32(4)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v55 == int32(538976288) {
		v48 = v54
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	F_my_hash_sort_utf8mb3_nopad(m, l0, l1, l2, v83-l2)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v70 = v62
	goto L24
L24:
	;
	v74 = v70 - int32(1)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v75 != int32(32) {
		v83 = v70
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v83 = v74
	goto L22
L26:
	;
	if base.Ui32(l2) < base.Ui32(v74) {
		v70 = v74
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	return
L29:
	;
	return
}
func F_my_hash_sort_utf8mb4_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v204 int32
	_ = v204
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v445 int32
	_ = v445
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v480 int32
	_ = v480
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = l2 + l3
	if base.Ui32(l3) < base.Ui32(int32(21)) {
		v79 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v79) <= base.Ui32(l2) {
		v106 = v79
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v19 = v15 & int32(-4)
	if base.Ui32(v19) <= base.Ui32(l2) {
		v79 = v15
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v15) <= base.Ui32(v19) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v51 = (l2 + int32(3)) & int32(-4)
	if base.Ui32(v19) <= base.Ui32(v51) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v41 = v15
	goto L4
L6:
	;
	goto L7
L7:
	;
	v27 = v15
	goto L8
L8:
	;
	v33 = v27 - int32(1)
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v34 != int32(32) {
		v79 = v27
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v41 = v33
	goto L4
L10:
	;
	if base.Ui32(v19) < base.Ui32(v33) {
		v27 = v33
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v79 = v41
	goto L1
L13:
	;
	goto L14
L14:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(1))), 0, 1))))
	if v55 != int32(32) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v79 = v41
	goto L1
L16:
	;
	goto L17
L17:
	;
	v61 = v41
	goto L18
L18:
	;
	if base.Ui32(v61) <= base.Ui32(v51) {
		v79 = v61
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v79 = v61
	goto L1
L20:
	;
	v70 = v61 - int32(4)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v71 == int32(538976288) {
		v61 = v70
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(68))), 0, 4)))
	v116 = int32(0)
	if base.Ui32(v106) <= base.Ui32(l2) {
		goto L29
	} else {
		goto L30
	}
L23:
	;
	v90 = v79
	goto L24
L24:
	;
	v96 = v90 - int32(1)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v97 != int32(32) {
		v106 = v90
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v106 = v96
	goto L22
L26:
	;
	if base.Ui32(l2) < base.Ui32(v96) {
		v90 = v96
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	if int32(0) < v239 {
		goto L61
	} else {
		goto L62
	}
L29:
	;
	v239 = int32(-101)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v124 = v122 & int32(255)
	if int32(0) <= v122 {
		v224 = v124
		v226 = int32(1)
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v239 = v231
	goto L28
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(12))), 0, 4))) = v224
	v231 = v226
	goto L32
L34:
	;
	if base.Ui32(v122) < base.Ui32(int32(-62)) {
		v231 = v116
		goto L32
	} else {
		goto L35
	}
L35:
	;
	if base.Ui32(v122) <= base.Ui32(int32(-33)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if base.Ui32(v106) < base.Ui32(l2+int32(2)) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v122) <= base.Ui32(int32(-17)) {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v239 = int32(-102)
	goto L28
L40:
	;
	goto L41
L41:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v140 = (v136 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v140) {
		v231 = v116
		goto L32
	} else {
		goto L42
	}
L42:
	;
	v224 = v124<<(uint(int32(6))%32)&int32(1984) | v140
	v226 = int32(2)
	goto L33
L43:
	;
	if base.Ui32(v106) < base.Ui32(l2+int32(3)) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v122) {
		v231 = v116
		goto L32
	} else {
		goto L52
	}
L46:
	;
	v239 = int32(-103)
	goto L28
L47:
	;
	goto L48
L48:
	;
	v155 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if int32(-65) < v155 {
		v231 = v116
		goto L32
	} else {
		goto L49
	}
L49:
	;
	v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if int32(-65) < v158 {
		v231 = v116
		goto L32
	} else {
		goto L50
	}
L50:
	;
	if base.B2i32(v122 == int32(-32))&base.B2i32(base.Ui32(v155) < base.Ui32(int32(-96))) != 0 {
		v231 = v116
		goto L32
	} else {
		goto L51
	}
L51:
	;
	v166 = int32(63)
	v224 = v158&v166 | (v124<<(uint(int32(12))%32)&int32(61440) | v155&v166<<(uint(int32(6))%32))
	v226 = int32(3)
	goto L33
L52:
	;
	if base.Ui32(v106) < base.Ui32(l2+int32(4)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v239 = int32(-104)
	goto L28
L54:
	;
	goto L55
L55:
	;
	v185 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if int32(-65) < v185 {
		v231 = v116
		goto L32
	} else {
		goto L56
	}
L56:
	;
	v188 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if int32(-65) < v188 {
		v231 = v116
		goto L32
	} else {
		goto L57
	}
L57:
	;
	v191 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if int32(-65) < v191 {
		v231 = v116
		goto L32
	} else {
		goto L58
	}
L58:
	;
	if base.B2i32(v122 == int32(-16))&base.B2i32(base.Ui32(v185) < base.Ui32(int32(-112))) != 0 {
		v231 = v116
		goto L32
	} else {
		goto L59
	}
L59:
	;
	if base.B2i32(v122 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v185)) != 0 {
		v231 = v116
		goto L32
	} else {
		goto L60
	}
L60:
	;
	v204 = int32(63)
	v224 = v191&v204 | (v124<<(uint(int32(18))%32)&int32(1835008) | v185&v204<<(uint(int32(12))%32) | v188&v204<<(uint(int32(6))%32))
	v226 = int32(4)
	goto L33
L61:
	;
	v243 = v239
	v244 = l2
	goto L64
L62:
	;
	goto L63
L63:
	;
	m.G0 = v13 + int32(16)
	return
L64:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	if base.Ui32(v253) < base.Ui32(v252) {
		v271 = v252
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L63
L66:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v273 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(base.Ui32(v252)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v261 == int32(0) {
		v271 = v252
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v252&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v269
	v271 = v269
	goto L66
L69:
	;
	if base.Ui32(v271) < base.Ui32(int32(65536)) {
		goto L79
	} else {
		goto L80
	}
L70:
	;
	m.T0[v298].(func(*base.Module, int32, int32))(m, l0, v297&int32(255))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L75
	} else {
		goto L78
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v304 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v301&int32(63)+v304)*(v302&int32(255)) + v301<<(uint(int32(8))%32) ^ v301
	goto L69
L72:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v284 = int32(8)
	v301 = (v276+v277&int32(63))*(v271&int32(255)) + v277<<(uint(v284)%32) ^ v277
	v302 = int32(base.Ui32(v271) >> (uint(v284) % 32))
	v304 = v276 + int32(3)
	goto L71
L73:
	;
	goto L74
L74:
	;
	m.T0[v273].(func(*base.Module, int32, int32))(m, l0, v271&int32(255))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	return
L76:
	;
	v297 = int32(base.Ui32(v271) >> (uint(int32(8)) % 32))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v298 != 0 {
		goto L70
	} else {
		goto L77
	}
L77:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v301 = v299
	v302 = v297
	v304 = v300
	goto L71
L78:
	;
	goto L69
L79:
	;
	v356 = v243 + v244
	v357 = int32(0)
	if base.Ui32(v106) <= base.Ui32(v356) {
		goto L86
	} else {
		goto L87
	}
L80:
	;
	v329 = int32(base.Ui32(v271) >> (uint(int32(16)) % 32))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v330 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	m.T0[v330].(func(*base.Module, int32, int32))(m, l0, v329&int32(255))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L75
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v335 + int32(3)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v335+v339&int32(63))*(v329&int32(255)) + v339<<(uint(int32(8))%32) ^ v339
	goto L79
L84:
	;
	goto L79
L85:
	;
	if int32(0) < v480 {
		v243 = v480
		v244 = v356
		goto L64
	} else {
		goto L118
	}
L86:
	;
	v480 = int32(-101)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v363 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	v365 = v363 & int32(255)
	if int32(0) <= v363 {
		v465 = v365
		v467 = int32(1)
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v480 = v472
	goto L85
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(12))), 0, 4))) = v465
	v472 = v467
	goto L89
L91:
	;
	if base.Ui32(v363) < base.Ui32(int32(-62)) {
		v472 = v357
		goto L89
	} else {
		goto L92
	}
L92:
	;
	if base.Ui32(v363) <= base.Ui32(int32(-33)) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	if base.Ui32(v106) < base.Ui32(v356+int32(2)) {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(v363) <= base.Ui32(int32(-17)) {
		goto L100
	} else {
		goto L101
	}
L96:
	;
	v480 = int32(-102)
	goto L85
L97:
	;
	goto L98
L98:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 1, 1))))
	v381 = (v377 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v381) {
		v472 = v357
		goto L89
	} else {
		goto L99
	}
L99:
	;
	v465 = v365<<(uint(int32(6))%32)&int32(1984) | v381
	v467 = int32(2)
	goto L90
L100:
	;
	if base.Ui32(v106) < base.Ui32(v356+int32(3)) {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v363) {
		v472 = v357
		goto L89
	} else {
		goto L109
	}
L103:
	;
	v480 = int32(-103)
	goto L85
L104:
	;
	goto L105
L105:
	;
	v396 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 1, 1))))
	if int32(-65) < v396 {
		v472 = v357
		goto L89
	} else {
		goto L106
	}
L106:
	;
	v399 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 2, 1))))
	if int32(-65) < v399 {
		v472 = v357
		goto L89
	} else {
		goto L107
	}
L107:
	;
	if base.B2i32(v363 == int32(-32))&base.B2i32(base.Ui32(v396) < base.Ui32(int32(-96))) != 0 {
		v472 = v357
		goto L89
	} else {
		goto L108
	}
L108:
	;
	v407 = int32(63)
	v465 = v399&v407 | (v365<<(uint(int32(12))%32)&int32(61440) | v396&v407<<(uint(int32(6))%32))
	v467 = int32(3)
	goto L90
L109:
	;
	if base.Ui32(v106) < base.Ui32(v356+int32(4)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v480 = int32(-104)
	goto L85
L111:
	;
	goto L112
L112:
	;
	v426 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 1, 1))))
	if int32(-65) < v426 {
		v472 = v357
		goto L89
	} else {
		goto L113
	}
L113:
	;
	v429 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 2, 1))))
	if int32(-65) < v429 {
		v472 = v357
		goto L89
	} else {
		goto L114
	}
L114:
	;
	v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 3, 1))))
	if int32(-65) < v432 {
		v472 = v357
		goto L89
	} else {
		goto L115
	}
L115:
	;
	if base.B2i32(v363 == int32(-16))&base.B2i32(base.Ui32(v426) < base.Ui32(int32(-112))) != 0 {
		v472 = v357
		goto L89
	} else {
		goto L116
	}
L116:
	;
	if base.B2i32(v363 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v426)) != 0 {
		v472 = v357
		goto L89
	} else {
		goto L117
	}
L117:
	;
	v445 = int32(63)
	v465 = v432&v445 | (v365<<(uint(int32(18))%32)&int32(1835008) | v426&v445<<(uint(int32(12))%32) | v429&v445<<(uint(int32(6))%32))
	v467 = int32(4)
	goto L90
L118:
	;
	goto L65
}
