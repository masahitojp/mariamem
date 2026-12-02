package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_GENERAL_NAME_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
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
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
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
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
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
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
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
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	v2 = int32(0)
	if l0 == v2 {
		v194 = v2
		goto L5
	} else {
		goto L6
	}
L1:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v8)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L7
	} else {
		goto L76
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
	goto L1
L3:
	;
	F_wolfSSL_Free(m, v206)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L7
	} else {
		goto L75
	}
L4:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 76, 4)))
	if v200 == int32(0) {
		v206 = v198
		goto L3
	} else {
		goto L73
	}
L5:
	;
	return v194
L6:
	;
	v8 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v8 == int32(0) {
		v194 = v2
		goto L5
	} else {
		goto L9
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
	v17 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v17 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
	F_wolfSSL_GENERAL_NAME_type_free(m, v8)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v29 = int32(0)
	base.MemoryFill(m, v17, v29, int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v17
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4)))
	if v35 <= v29 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	F_wolfSSL_Free(m, v8)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	return int32(0)
L16:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L7
	} else {
		goto L21
	}
L17:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 1))))
	if v38&int32(1) == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 4)))
	if v43 == int32(0) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	F_wolfSSL_Free(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v53 {
	case 0:
		goto L24
	case 1:
		goto L26
	case 2:
		goto L28
	default:
		goto L1
	case 6:
		goto L25
	case 7:
		goto L27
	}
L22:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v192
	v194 = v8
	goto L5
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v187
	goto L22
L24:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v134 != int32(12) {
		goto L1
	} else {
		goto L57
	}
L25:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v113 == int32(0) {
		goto L2
	} else {
		goto L50
	}
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v94 == int32(0) {
		goto L2
	} else {
		goto L43
	}
L27:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v75 == int32(0) {
		goto L2
	} else {
		goto L36
	}
L28:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v54 == int32(0) {
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v58 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	if v58 == int32(0) {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	base.MemoryFill(m, v58, int32(0), int32(88))
	v65 = F_wolfSSL_ASN1_STRING_copy(m, v58, v54)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L7
	} else {
		goto L32
	}
L32:
	;
	if v65 != 0 {
		v187 = v58
		goto L23
	} else {
		goto L33
	}
L33:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
	if v67 <= int32(0) {
		v206 = v58
		goto L3
	} else {
		goto L34
	}
L34:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 84, 1))))
	if v70&int32(1) == int32(0) {
		v206 = v58
		goto L3
	} else {
		goto L35
	}
L35:
	;
	v198 = v58
	goto L4
L36:
	;
	v79 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L37
	}
L37:
	;
	if v79 == int32(0) {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	base.MemoryFill(m, v79, int32(0), int32(88))
	v86 = F_wolfSSL_ASN1_STRING_copy(m, v79, v75)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L7
	} else {
		goto L39
	}
L39:
	;
	if v86 != 0 {
		v187 = v79
		goto L23
	} else {
		goto L40
	}
L40:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 64, 4)))
	if v88 <= int32(0) {
		v206 = v79
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 84, 1))))
	if v91&int32(1) != 0 {
		v198 = v79
		goto L4
	} else {
		goto L42
	}
L42:
	;
	v206 = v79
	goto L3
L43:
	;
	v98 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	if v98 == int32(0) {
		goto L2
	} else {
		goto L45
	}
L45:
	;
	base.MemoryFill(m, v98, int32(0), int32(88))
	v105 = F_wolfSSL_ASN1_STRING_copy(m, v98, v94)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L7
	} else {
		goto L46
	}
L46:
	;
	if v105 != 0 {
		v187 = v98
		goto L23
	} else {
		goto L47
	}
L47:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 64, 4)))
	if v107 <= int32(0) {
		v206 = v98
		goto L3
	} else {
		goto L48
	}
L48:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 84, 1))))
	if v110&int32(1) != 0 {
		v198 = v98
		goto L4
	} else {
		goto L49
	}
L49:
	;
	v206 = v98
	goto L3
L50:
	;
	v117 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	if v117 == int32(0) {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	base.MemoryFill(m, v117, int32(0), int32(88))
	v124 = F_wolfSSL_ASN1_STRING_copy(m, v117, v113)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	if v124 != 0 {
		v187 = v117
		goto L23
	} else {
		goto L54
	}
L54:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 64, 4)))
	if v126 <= int32(0) {
		v206 = v117
		goto L3
	} else {
		goto L55
	}
L55:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 84, 1))))
	if v129&int32(1) != 0 {
		v198 = v117
		goto L4
	} else {
		goto L56
	}
L56:
	;
	v206 = v117
	goto L3
L57:
	;
	v138 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L7
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v138
	if v138 == int32(0) {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v145 = F_wolfSSL_ASN1_OBJECT_dup(m, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L7
	} else {
		goto L60
	}
L60:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v145
	v150 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v150
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	if v155 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	v163 = F_wolfSSL_ASN1_STRING_dup(m, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L7
	} else {
		goto L65
	}
L63:
	;
	v169 = v154
	goto L64
L64:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v170 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4))) = v163
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v169 = v168
	goto L64
L66:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v170)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L7
	} else {
		goto L70
	}
L67:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
	if v173 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
	if v176 != 0 {
		goto L22
	} else {
		goto L69
	}
L69:
	;
	goto L66
L70:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	F_wolfSSL_ASN1_TYPE_free(m, v181)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L7
	} else {
		goto L71
	}
L71:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v184 == int32(0) {
		goto L2
	} else {
		goto L72
	}
L72:
	;
	v206 = v184
	goto L3
L73:
	;
	F_wolfSSL_Free(m, v200)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L7
	} else {
		goto L74
	}
L74:
	;
	v206 = v198
	goto L3
L75:
	;
	goto L2
L76:
	;
	F_wolfSSL_Free(m, v8)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L7
	} else {
		goto L77
	}
L77:
	;
	return int32(0)
}
