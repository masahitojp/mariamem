package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z11alloc_queryP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if l2 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v82 = F_alloc_root(m, v8, v77+v78+int32(75))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v74 = l1
	v77 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v23 = l1
	v24 = int32(0) - l2
	goto L6
L5:
	;
	v38 = int32(1)
	v47 = int32(0)
	goto L11
L6:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(1)+v26)), 0, 1))))
	if v28&int32(8) == int32(0) {
		goto L5
	} else {
		goto L8
	}
L7:
	;
	v74 = l1 + l2
	v77 = int32(0)
	goto L1
L8:
	;
	v33 = int32(1)
	v36 = v24 + v33
	if v36 != 0 {
		v23 = v23 + v33
		v24 = v36
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v74 = v23
	v77 = v47 - v24
	goto L1
L11:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+l2-v38+v47)), 0, 1))))
	if v52 != int32(59) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v74 = v23
	v77 = int32(0)
	goto L1
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v52)), 1, 1))))
	if v58&int32(8) == int32(0) {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if base.B2i32(v47 == v24+v38) == int32(0) {
		v47 = v47 - int32(1)
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	goto L12
L18:
	;
	return int32(0)
L19:
	;
	if v82 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v77 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	return base.B2i32(v82 == int32(0))
L23:
	;
	base.MemoryCopy(m, v82, v74, v77)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v87 = v77 + v82
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v88)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 1, 2))) = uint16(v90)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v94 = l0 + int32(5216)
	v95 = F___pthread_mutex_lock(m, v94)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v82
	v99 = F___pthread_mutex_unlock(m, v94)
	mBase = m.M
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2164, 4)))
	F__ZN13Binary_string6shrinkEm(m, l0+int32(1732), v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2164, 4)))
	F__ZN13Binary_string6shrinkEm(m, l0+int32(1756), v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	goto L22
}
func F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	v22 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	if int32(0) <= v22 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = int32(-6)
	goto L3
L2:
	;
	v25 = int32(-5)
	goto L3
L3:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v25)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25)), 0, 1))))
	if v29&int32(16) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l6 != 0 {
		goto L68
	} else {
		goto L69
	}
L5:
	;
	v34 = int32(1)
	v234 = int32(base.Ui32(v27)>>(uint(int32(4))%32))&v34 - v34
	v238 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	if v27&int32(16) != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v234 = int32(1)
	v238 = int32(0)
	goto L4
L9:
	;
	goto L10
L10:
	;
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v43) < base.Ui32(v44) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v46 = v43
	goto L13
L12:
	;
	v46 = v44
	goto L13
L13:
	;
	v47 = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v48&int32(64) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v61 = v59 & int32(1023)
	if base.Ui32(v61) < base.Ui32(v46) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(28))), 0, 4)))
	v59 = int32(base.Ui32(v53) >> (uint(int32(10)) % 32))
	goto L14
L16:
	;
	goto L17
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(32))), 0, 4)))
	v59 = v58
	goto L14
L18:
	;
	v63 = v61
	goto L20
L19:
	;
	v63 = v46
	goto L20
L20:
	;
	if v63 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v234 = int32(0)
	v238 = v47
	goto L4
L22:
	;
	goto L23
L23:
	;
	v68 = l2 + int32(6)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v48&int32(4096) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v76 = v71 | int32(2048)
	goto L26
L25:
	;
	v76 = v71
	goto L26
L26:
	;
	v80 = l3 + int32(6)
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))))
	v84 = v82 & int32(49152)
	if v84 == int32(32768) {
		v92 = int32(-1)
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(10))), 0, 1))))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))))
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))))
	v97 = v95 & int32(49152)
	if v97 != int32(32768) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	if v84 == int32(49152) {
		v92 = int32(-2)
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v92 = v82 & int32(16383)
	goto L27
L30:
	;
	v117 = F__Z8cmp_datammbPKhmS0_m(m, v94, v76, base.B2i32(v93<<(uint(int32(16))%32)&int32(4194304) != int32(0)), l0, v92, l1, v110)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	if v97 == int32(49152) {
		v110 = int32(-2)
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v105 = int32(-1)
	if l5 == int32(0) {
		v110 = v105
		goto L30
	} else {
		goto L35
	}
L34:
	;
	v110 = v95 & int32(16383)
	goto L30
L35:
	;
	if v92 == int32(-1) {
		v234 = v105
		v238 = v47
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v110 = v105
	goto L30
L37:
	;
	return int32(0)
L38:
	;
	if v117 != 0 {
		v234 = v117
		v238 = v47
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v121 = int32(1)
	if v63 == v121 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v234 = int32(0)
	v238 = v121
	goto L4
L41:
	;
	goto L42
L42:
	;
	v128 = v68
	v133 = v121
	v134 = v80
	v136 = int32(20)
	goto L43
L43:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v146 = v145 + v136
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(8))), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 25, 1))))
	if v152&int32(16) != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v234 = int32(0)
	v238 = v63
	goto L4
L45:
	;
	v155 = int32(0)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v155-v158)&l1)), 64, 2))))
	if v161 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v166 = v151
	v167 = v150
	goto L47
L47:
	;
	v168 = int32(2)
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 2))))
	v172 = v170 & int32(16383)
	v173 = int32(-1)
	v176 = v128 + v168
	v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 2))))
	v179 = v177 & int32(49152)
	if v179 == int32(32768) {
		v188 = v173
		goto L54
	} else {
		goto L55
	}
L48:
	;
	v162 = v155
	goto L50
L49:
	;
	v162 = v150
	goto L50
L50:
	;
	if v161 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v164 = int32(7)
	goto L53
L52:
	;
	v164 = v151
	goto L53
L53:
	;
	v166 = v164
	v167 = v162
	goto L47
L54:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v168)), 0, 1))))
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 2))))
	v192 = v190 & int32(16383)
	v194 = v134 + int32(2)
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 2))))
	v197 = v195 & int32(49152)
	if v197 != int32(32768) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	if v179 == int32(49152) {
		v188 = int32(-2)
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v188 = v177&int32(16383) - v172
	goto L54
L57:
	;
	v223 = F__Z8cmp_datammbPKhmS0_m(m, v166, v167, base.B2i32(v189<<(uint(int32(16))%32)&int32(4194304) != int32(0)), l0+v172, v188, l1+v192, v214)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L37
	} else {
		goto L65
	}
L58:
	;
	if v197 == int32(49152) {
		v214 = int32(-2)
		goto L57
	} else {
		goto L61
	}
L59:
	;
	v206 = v173
	goto L60
L60:
	;
	if l5 == int32(0) {
		v214 = v206
		goto L57
	} else {
		goto L62
	}
L61:
	;
	v206 = v195&int32(16383) - v192
	goto L60
L62:
	;
	if v188 != int32(-1) {
		v214 = v206
		goto L57
	} else {
		goto L63
	}
L63:
	;
	if v206 != int32(-1) {
		v214 = v206
		goto L57
	} else {
		goto L64
	}
L64:
	;
	v234 = int32(-1)
	v238 = v133
	goto L4
L65:
	;
	if v223 != 0 {
		v234 = v223
		v238 = v133
		goto L4
	} else {
		goto L66
	}
L66:
	;
	v228 = v133 + int32(1)
	if v63 != v228 {
		v128 = v176
		v133 = v228
		v134 = v194
		v136 = v136 + int32(12)
		goto L43
	} else {
		goto L67
	}
L67:
	;
	goto L44
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v238
	goto L70
L69:
	;
	goto L70
L70:
	;
	return v234
}
func F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v108 int32
	_ = v108
	var v112 int64
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(240)
	m.G0 = v11
	v15 = F_my_open(m, l1, int32(67108864), v5)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if int32(0) <= v15 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if l2 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v197 = v5
	goto L5
L5:
	;
	m.G0 = v11 + int32(240)
	return v197
L6:
	;
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v21)
	goto L8
L7:
	;
	goto L8
L8:
	;
	if l3 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v28 = int32(1)
	v33 = F_my_read(m, v15, v11+int32(144), int32(82), int32(4))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L13
	}
L12:
	;
	v192 = F_my_close(m, v15, int32(16))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L1
	} else {
		goto L66
	}
L13:
	;
	if v33 != 0 {
		v189 = v28
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 144, 8)))
	v38 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 2))))
	if v35^int64(4992616483072792916)|(v38^int64(2647)) == int64(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v189 = int32(3)
	goto L12
L16:
	;
	goto L17
L17:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 144, 1))))
	if v45 != int32(254) {
		v189 = v28
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 145, 1))))
	if v48 != int32(1) {
		v189 = v28
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 146, 1))))
	if base.Ui32(int32(5)) < base.Ui32((v51-int32(6))&int32(255)) {
		v189 = v28
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 183, 1))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 147, 1))))
	if l3 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v58&int32(48) == int32(32) {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 208, 1))))
	if v66 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 209, 1))))
	if v67 != int32(16) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v74 = F_memdup_root(m, v70, v11+int32(210), int32(16))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v74
	if v74 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(16)
	goto L21
L27:
	;
	v84 = int32(2)
	goto L29
L28:
	;
	v84 = int32(1)
	goto L29
L29:
	;
	if l0 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v108 = F_fstat(m, v15, v11)
	mBase = m.M
	if v108 != 0 {
		v189 = v84
		goto L12
	} else {
		goto L41
	}
L31:
	;
	if l2 == int32(0) {
		v189 = v84
		goto L12
	} else {
		goto L40
	}
L32:
	;
	if base.Ui32(int32(44)) < base.Ui32(v63) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v89 = F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type(m, l0, v63)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if l2 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if l2 == int32(0) {
		v189 = v84
		goto L12
	} else {
		goto L38
	}
L36:
	;
	if v89 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(int32(2))%32))), 27458080, 4)))
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v99
	v189 = v84
	goto L12
L38:
	;
	if v89 == int32(0) {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	v189 = v84
	goto L12
L40:
	;
	goto L30
L41:
	;
	v112 = F_my_seek(m, v15, int64(0), int32(0), int32(16))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	if v112 != int64(0) {
		v189 = v84
		goto L12
	} else {
		goto L43
	}
L43:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	v120 = F_my_malloc(m, v116+int32(1), int32(16))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L1
	} else {
		goto L45
	}
L44:
	;
	F_my_free(m, v120)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L1
	} else {
		goto L65
	}
L45:
	;
	if v120 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v125 = F_my_read(m, v15, v120, v116, int32(4))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	if v125 != 0 {
		goto L44
	} else {
		goto L48
	}
L48:
	;
	v128 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v120)), 0, 1))) = uint8(v128)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v130 != 0 {
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 55, 4)))
	if v131 == int32(0) {
		goto L44
	} else {
		goto L50
	}
L50:
	;
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 2))))
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 6, 2))))
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 14, 2))))
	if v136 == int32(65535) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 47, 4)))
	v140 = v139
	goto L53
L52:
	;
	v140 = v136
	goto L53
L53:
	;
	v143 = v134 + (v135 + (v140 + v120))
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))))
	if base.Ui32(v131) <= base.Ui32(v144+int32(4)) {
		goto L44
	} else {
		goto L54
	}
L54:
	;
	v148 = v143 + v144
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2, 2))))
	if base.Ui32(int32(64)) < base.Ui32(v149) {
		goto L44
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v149
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v149 != 0 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L44
L57:
	;
	goto L56
L58:
	;
	v157 = v153
	v158 = v148 + int32(4)
	v159 = v149
	goto L61
L59:
	;
	v171 = v153
	goto L60
L60:
	;
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v175)
	goto L57
L61:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v161)
	if v161 == int32(0) {
		goto L57
	} else {
		goto L63
	}
L62:
	;
	v171 = v166
	goto L60
L63:
	;
	v165 = int32(1)
	v166 = v157 + v165
	v170 = v159 - v165
	if v170 != 0 {
		v157 = v166
		v158 = v158 + v165
		v159 = v170
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v189 = v84
	goto L12
L66:
	;
	v197 = v189
	goto L5
}
func F__Z11fill_statusP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	v10 = m.G0
	v12 = v10 - int32(1168)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2384, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v18 = v16
	goto L3
L2:
	;
	v18 = int32(0)
	goto L3
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v19 == int32(16) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v49 = F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST(m, l0, l2, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v22 = int32(2)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4096, 4)))
	if v25 == v22 {
		v47 = v22
		v48 = v12 + int32(8)
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v39 = base.B2i32(base.Ui32(int32(18623456)) <= base.Ui32(v31)) & base.B2i32(base.Ui32(v31) <= base.Ui32(int32(18625700))) & base.B2i32(v31 == int32(18624160))
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5104, 4)))
	v47 = v25
	v48 = v28
	goto L4
L9:
	;
	v40 = int32(2)
	goto L11
L10:
	;
	v40 = int32(1)
	goto L11
L11:
	;
	if v39 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v45 = v12 + int32(8)
	goto L14
L13:
	;
	v45 = l0 + int32(2784)
	goto L14
L14:
	;
	v47 = v40
	v48 = v45
	goto L4
L15:
	;
	return int32(0)
L16:
	;
	if v49 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 172, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1144, 8))) = int64(0)
	v59 = int32(27404748)
	v62 = F___pthread_rwlock_tryrdlock(m, v59)
	mBase = m.M
	if v62 != int32(10) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L19
L21:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477344, 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v136 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v18, v131, v47, v48, int32(16784352), v133, base.B2i32(v19 != int32(16)), v49)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L15
	} else {
		goto L46
	}
L22:
	;
	goto L21
L23:
	;
	v67 = int32(-100)
	goto L24
L24:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 0, 4)))
	if v69 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v82 = F___pthread_rwlock_tryrdlock(m, v59)
	mBase = m.M
	if v82 != int32(10) {
		goto L22
	} else {
		goto L32
	}
L26:
	;
	goto L25
L27:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 4, 4)))
	if v72 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v73 = base.AtomicFence(m)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 0, 4)))
	if v74 == int32(0) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 4, 4)))
	if v77 != 0 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v78 = base.AtomicFence(m)
	v80 = v67 + int32(2)
	if v80 != 0 {
		v67 = v80
		goto L24
	} else {
		goto L31
	}
L31:
	;
	goto L26
L32:
	;
	goto L33
L33:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 0, 4)))
	v89 = int32(2147483647)
	if v88&v89 != v89 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L22
L35:
	;
	v124 = F___pthread_rwlock_tryrdlock(m, v59)
	mBase = m.M
	if v124 == int32(10) {
		goto L33
	} else {
		goto L45
	}
L36:
	;
	goto L37
L37:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 4, 4)))
	v100 = base.AtomicRmwCmpxchg32(m, v59, int32(4), v96, v96+int32(1))
	if v96 != v100 {
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v102 = int32(-1)
	v104 = base.AtomicRmwCmpxchg32(m, v59, int32(0), v88, v102)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 8, 4)))
	v107 = F___timedwait(m, v59, v102)
	mBase = m.M
	goto L40
L39:
	;
	goto L38
L40:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 4, 4)))
	v115 = base.AtomicRmwCmpxchg32(m, v59, int32(4), v111, v111-int32(1))
	if v111 != v115 {
		goto L40
	} else {
		goto L42
	}
L41:
	;
	if v107 == int32(0) {
		goto L35
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	if v107 != int32(27) {
		goto L22
	} else {
		goto L44
	}
L44:
	;
	goto L35
L45:
	;
	goto L34
L46:
	;
	v138 = int32(27404748)
	goto L48
L47:
	;
	m.G0 = v12 + int32(1168)
	return v136
L48:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 4, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404748, 0, 4)))
	v150 = int32(1)
	v154 = v149 & int32(2147483647)
	if v154 != v150 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v161 != 0 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	v157 = v149 - v150
	goto L52
L51:
	;
	v157 = int32(0)
	goto L52
L52:
	;
	if v154 != int32(2147483647) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v161 = v157
	goto L55
L54:
	;
	v161 = int32(0)
	goto L55
L55:
	;
	v163 = base.AtomicRmwCmpxchg32(m, v138, int32(0), v149, v161)
	if v163 != v149 {
		goto L48
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	goto L47
L58:
	;
	v165 = int32(0)
	if base.B2i32(v148 == v165)&base.B2i32(v165 <= v149) != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	F___wasilibc_futex_wake_wasix(m, v138, v154)
	mBase = m.M
	goto L57
}
func F__Z11key_restorePhPKhP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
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
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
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
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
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
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v227 int32
	_ = v227
	if l3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v17 = v16
	goto L3
L2:
	;
	v17 = l3
	goto L3
L3:
	;
	if int32(0) < v17 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v22 = l1
	v23 = v20
	v24 = v17
	goto L7
L5:
	;
	goto L6
L6:
	;
	return
L7:
	;
	v35 = v23 + int32(27)
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v36 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	goto L6
L9:
	;
	v227 = v214 - v215
	if int32(0) < v227 {
		v22 = v215 + v216
		v23 = v23 + int32(28)
		v24 = v227
		goto L7
	} else {
		goto L48
	}
L10:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4)))
	v200 = l0 + v199
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	v202 = v201 | v36
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v202)
	v204 = int32(1)
	v205 = v24 - v204
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(16))), 0, 4)))
	v210 = v208 - v204
	if base.Ui32(v205) < base.Ui32(v210) {
		goto L45
	} else {
		goto L46
	}
L11:
	;
	v56 = int32(0)
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(26))), 0, 1))))
	if v59 != int32(19) {
		v115 = v56
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v54 = v24
	v55 = v22
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = v22 + int32(1)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v41 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4)))
	v45 = l0 + v44
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v49 = v46 & (v36 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v49)
	v54 = v24 - int32(1)
	v55 = v40
	goto L11
L16:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(24))), 0, 2))))
	if v122&int32(32) != 0 {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 144, 4)))
	if v63 == int32(0) {
		v115 = v56
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 156, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v62)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return
L20:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4)))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v80 = l0 + v75 + base.B2i32(v77 == int32(128))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	v82 = int32(-1)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 144, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 140, 1))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v55+(v71^v82))), 0, 1))))
	v98 = v81&((v82<<(uint(v83)%32)^v82)<<(uint(v87)%32)^v82) | v96<<(uint(v87)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v98)
	v100 = int32(1)
	v101 = v87 + v83
	if base.Ui32(v101) < base.Ui32(int32(9)) {
		v115 = v100
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 1))))
	v106 = int32(8)
	v113 = v104&(int32(-1)<<(uint(v101-v106)%32)) | int32(base.Ui32(v96)>>(uint(v106-v87)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 1))) = uint8(v113)
	v115 = v100
	goto L16
L22:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4)))
	v130 = v126 + (l0 - v128)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 148, 4)))
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))))
	switch v131 - int32(1) {
	case 0:
		goto L31
	case 1:
		goto L30
	case 2:
		goto L29
	case 3:
		goto L28
	default:
		goto L26
	case 7:
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	if v122&int32(8) != 0 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 148, 4)))
	v146 = int32(2)
	v147 = v55 + v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v144)), 0, 4))) = v147
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4)))
	v214 = v54 - v146
	v215 = v153
	v216 = v147
	goto L9
L26:
	;
	goto L25
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = base.I64_extend_i32_u(v132)
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v132
	goto L25
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))) = uint16(v132)
	v139 = int32(base.Ui32(v132) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 2, 1))) = uint8(v139)
	goto L25
L30:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))) = uint16(v132)
	goto L25
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v132)
	goto L25
L32:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 36, 4)))
	v159 = l0 - v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 384, 4)))
	m.T0[v161].(func(*base.Module, int32, int32))(m, v156, v159)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L19
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4)))
	if base.Ui32(v54) < base.Ui32(v185) {
		goto L41
	} else {
		goto L42
	}
L35:
	;
	v165 = v54 - int32(2)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4)))
	if base.Ui32(v165) < base.Ui32(v168) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v170 = v165
	goto L38
L37:
	;
	v170 = v168
	goto L38
L38:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 400, 4)))
	m.T0[v172].(func(*base.Module, int32, int32, int32))(m, v156, v55, v170)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L19
	} else {
		goto L39
	}
L39:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 384, 4)))
	m.T0[v178].(func(*base.Module, int32, int32))(m, v156, int32(0)-v159)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L19
	} else {
		goto L40
	}
L40:
	;
	v214 = v165
	v215 = v170
	v216 = v55 + int32(2)
	goto L9
L41:
	;
	v187 = v54
	goto L43
L42:
	;
	v187 = v185
	goto L43
L43:
	;
	v188 = v187 - v115
	if v188 == int32(0) {
		v214 = v54
		v215 = v187
		v216 = v55
		goto L9
	} else {
		goto L44
	}
L44:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(4))), 0, 4)))
	base.MemoryCopy(m, l0+v193, v115+v55, v188)
	v214 = v54
	v215 = v187
	v216 = v55
	goto L9
L45:
	;
	v212 = v205
	goto L47
L46:
	;
	v212 = v210
	goto L47
L47:
	;
	v214 = v205
	v215 = v212
	v216 = v40
	goto L9
L48:
	;
	goto L8
}
func F__Z11log_get_lsnv(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	goto L1
L1:
	;
	v5 = int32(27744040)
	v8 = F___pthread_rwlock_trywrlock(m, v5)
	mBase = m.M
	if v8 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v78 = int32(0)
	v79 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v82 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	goto L29
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v13 = int32(-100)
	goto L7
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v15 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v28 = F___pthread_rwlock_trywrlock(m, v5)
	mBase = m.M
	if v28 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v18 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v19 = base.AtomicFence(m)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v20 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v23 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v24 = base.AtomicFence(m)
	v26 = v13 + int32(2)
	if v26 != 0 {
		v13 = v26
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v34 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v68 = F___pthread_rwlock_trywrlock(m, v5)
	mBase = m.M
	if v68 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v44 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v40, v40+int32(1))
	if v40 != v44 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v47 = v34 | int32(-2147483648)
	v49 = base.AtomicRmwCmpxchg32(m, v5, int32(0), v34, v47)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v51 = F___timedwait(m, v5, v47)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v59 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v55, v55-int32(1))
	if v55 != v59 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v51 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v51 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v83 = int32(27744040)
	goto L33
L30:
	;
	return v82&int64(8589934591) + v79
L32:
	;
	goto L30
L33:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v95 = int32(1)
	v99 = v94 & int32(2147483647)
	if v99 != v95 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v106 != 0 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v102 = v94 - v95
	goto L37
L36:
	;
	v102 = int32(0)
	goto L37
L37:
	;
	if v99 != int32(2147483647) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v106 = v102
	goto L40
L39:
	;
	v106 = int32(0)
	goto L40
L40:
	;
	v108 = base.AtomicRmwCmpxchg32(m, v83, int32(0), v94, v106)
	if v108 != v94 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	goto L32
L43:
	;
	v110 = int32(0)
	if base.B2i32(v93 == v110)&base.B2i32(v110 <= v94) != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v83, v99)
	mBase = m.M
	goto L42
}
func F__Z11trans_beginP3THDj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int64
	_ = v122
	var v126 int32
	_ = v126
	var v129 int64
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v277 int32
	_ = v277
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(0)
	F_my_error(m, int32(1422), v10, v10)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	return int32(1)
L6:
	;
	F__ZNK9XID_STATE14er_xaer_rmfailEv(m, v18+int32(40))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v28 = F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD(m, l0+int32(10564), l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	return int32(1)
L10:
	;
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(1)
L12:
	;
	goto L13
L13:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if v33&int64(3670016) == int64(0) {
		v61 = int32(1)
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v62 & int64(-9437185)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v67 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4))) = v67
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 1))) = uint8(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 1))) = uint8(v67)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10466, 2))) = uint16(v67)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v76 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 248, 8))) = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v78 | int32(4)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 256, 4))) = v82
	if v61 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v33 & int64(-2097153)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v41 & int32(-8194)
	v46 = F__Z15ha_commit_transP3THDb(m, l0, int32(1))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v48 = int32(0)
	v49 = base.B2i32(v46 == v48)
	if v41&int32(8193) == v48 {
		v61 = v49
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4))) = v54
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2444, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(base.B2i32(v56 != int32(0)))
	v61 = v49
	goto L14
L18:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v84&int32(1) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v277 = int32(1)
	goto L20
L20:
	;
	return v277
L21:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l0+int32(296))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if l1&int32(2) != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L23
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v143
	if l1&int32(1) == int32(0) {
		goto L41
	} else {
		goto L42
	}
L26:
	;
	v143 = v139 | int32(8193)
	goto L25
L27:
	;
	v95 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(v95)
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v97 | int64(1048576)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	v139 = v101
	goto L26
L28:
	;
	goto L29
L29:
	;
	if l1&int32(4) != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v105 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v129 | int64(1048576)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
	if v134 == int32(1) {
		v139 = v133
		goto L26
	} else {
		goto L40
	}
L33:
	;
	v120 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(v120)
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v122 | int64(1048576)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	v143 = v126 | int32(1)
	goto L25
L34:
	;
	if v105 != int32(3) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1696, 8)))
	if v111&int64(8589934592) != int64(0) {
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	F__Z23mariadb_error_read_onlyv(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	return int32(1)
L40:
	;
	v143 = v133 | int32(1)
	goto L25
L41:
	;
	return int32(0)
L42:
	;
	goto L43
L43:
	;
	v151 = m.G0
	v153 = v151 - int32(272)
	m.G0 = v153
	v156 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v160 = int32(-256)
	v163 = int32(0)
	v164 = int32(1)
	goto L46
L44:
	;
	m.G0 = v153 + int32(272)
	v277 = base.B2i32(v260 != int32(0))
	goto L20
L45:
	;
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v153+int32(16), v248)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L4
	} else {
		goto L69
	}
L46:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(27458336))), 0, 4)))
	if v168 == int32(0) {
		v229 = v163
		v230 = v164
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v233 = int32(0)
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v153+int32(16), v229)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L4
	} else {
		goto L66
	}
L48:
	;
	v232 = v160 + int32(4)
	if v232 != 0 {
		v160 = v232
		v163 = v229
		v164 = v230
		goto L46
	} else {
		goto L65
	}
L49:
	;
	v171 = int32(16)
	v180 = m.G0
	v182 = v180 - v171
	m.G0 = v182
	v185 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 32, 4))) = v186 + int32(1)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 4)))
	if v190&int32(8) != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v171+v163<<(uint(int32(2))%32))), 0, 4))) = v203
	if v203 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(15))), 0, 1))) = uint8(v204)
	v207 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	m.G0 = v182 + int32(16)
	goto L50
L52:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
	if v193 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v203 = int32(0)
	v204 = base.B2i32(v190 == int32(8))
	goto L51
L55:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4))) = v194 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4))) = v168
	goto L57
L56:
	;
	goto L57
L57:
	;
	v203 = v168
	v204 = int32(0)
	goto L51
L58:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 15, 1))))
	if v214 == int32(0) {
		v229 = v163
		v230 = v164
		goto L48
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v218 = v163 + int32(1)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(36))), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 64, 4)))
	if v222 == int32(0) {
		v229 = v218
		v230 = v164
		goto L48
	} else {
		goto L62
	}
L61:
	;
	v248 = v163
	goto L45
L62:
	;
	v226 = m.T0[v222].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	if v226 != 0 {
		v248 = v218
		goto L45
	} else {
		goto L64
	}
L64:
	;
	v229 = v218
	v230 = int32(0)
	goto L48
L65:
	;
	goto L47
L66:
	;
	v239 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	if v230 == int32(0) {
		v260 = v233
		goto L44
	} else {
		goto L67
	}
L67:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1105), int32(8634263))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L4
	} else {
		goto L68
	}
L68:
	;
	v260 = v233
	goto L44
L69:
	;
	v255 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	v256 = int32(1)
	v258 = F__Z17ha_rollback_transP3THDb(m, l0, v256)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L4
	} else {
		goto L70
	}
L70:
	;
	v260 = v256
	goto L44
}
func F__Z11ull_get_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 44, 4)))
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
	return v5 + int32(8)
}
