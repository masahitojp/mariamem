package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FreeX509Name(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	v4, v4__h = 0x0, 0x0
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	if v12 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	F_wolfSSL_Free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L6
L10:
	;
	return
L11:
	;
	goto L9
L12:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v16 = l0 + int32(596)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	if v17 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L14
L16:
	;
	F_wolfSSL_ASN1_STRING_free(m, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v20
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, v20, v22, v22__h)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v25 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L10
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v29 = l0 + int32(616)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
	if v30 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L22
L24:
	;
	F_wolfSSL_ASN1_STRING_free(m, v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L10
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v33
	base.Simd_p_v128_store(m, v29, v33, v4, v4__h)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	if v37 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L26
L28:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L10
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v41 = l0 + int32(636)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	if v42 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	F_wolfSSL_ASN1_STRING_free(m, v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v45
	base.Simd_p_v128_store(m, v41, v45, v4, v4__h)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	if v49 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L10
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v53 = l0 + int32(656)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	if v54 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L38
L40:
	;
	F_wolfSSL_ASN1_STRING_free(m, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))) = v57
	base.Simd_p_v128_store(m, v53, v57, v4, v4__h)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 676, 4)))
	if v61 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L42
L44:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L10
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v65 = l0 + int32(676)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v66 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L46
L48:
	;
	F_wolfSSL_ASN1_STRING_free(m, v66)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L10
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v69 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4))) = v69
	base.Simd_p_v128_store(m, v65, v69, v4, v4__h)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	if v73 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L50
L52:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L10
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v77 = l0 + int32(696)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 700, 4)))
	if v78 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L54
L56:
	;
	F_wolfSSL_ASN1_STRING_free(m, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L10
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v81 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4))) = v81
	base.Simd_p_v128_store(m, v77, v81, v4, v4__h)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 716, 4)))
	if v85 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L58
L60:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L10
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v89 = l0 + int32(716)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	if v90 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L62
L64:
	;
	F_wolfSSL_ASN1_STRING_free(m, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L10
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v93 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = v93
	base.Simd_p_v128_store(m, v89, v93, v4, v4__h)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	if v97 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L66
L68:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L10
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v101 = l0 + int32(736)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	if v102 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L70
L72:
	;
	F_wolfSSL_ASN1_STRING_free(m, v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L10
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v105
	base.Simd_p_v128_store(m, v101, v105, v4, v4__h)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	if v109 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L74
L76:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v109)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L10
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v113 = l0 + int32(756)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	if v114 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L78
L80:
	;
	F_wolfSSL_ASN1_STRING_free(m, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L10
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v117 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4))) = v117
	base.Simd_p_v128_store(m, v113, v117, v4, v4__h)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	if v121 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L82
L84:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L10
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v125 = l0 + int32(776)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
	if v126 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L86
L88:
	;
	F_wolfSSL_ASN1_STRING_free(m, v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L10
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v129
	base.Simd_p_v128_store(m, v125, v129, v4, v4__h)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 4)))
	if v133 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L90
L92:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L10
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v137 = l0 + int32(796)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	if v138 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	goto L94
L96:
	;
	F_wolfSSL_ASN1_STRING_free(m, v138)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L10
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v141 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 16, 4))) = v141
	base.Simd_p_v128_store(m, v137, v141, v4, v4__h)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
	if v145 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L98
L100:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L10
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v149 = l0 + int32(816)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	if v150 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L102
L104:
	;
	F_wolfSSL_ASN1_STRING_free(m, v150)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L10
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v153 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 16, 4))) = v153
	base.Simd_p_v128_store(m, v149, v153, v4, v4__h)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 4)))
	if v157 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L106
L108:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L10
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v161 = l0 + int32(836)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 4)))
	if v162 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L110
L112:
	;
	F_wolfSSL_ASN1_STRING_free(m, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L10
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v165 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4))) = v165
	base.Simd_p_v128_store(m, v161, v165, v4, v4__h)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 856, 4)))
	if v169 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L114
L116:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v169)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L10
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v173 = l0 + int32(856)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 860, 4)))
	if v174 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	goto L118
L120:
	;
	F_wolfSSL_ASN1_STRING_free(m, v174)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L10
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v177 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 16, 4))) = v177
	base.Simd_p_v128_store(m, v173, v177, v4, v4__h)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 876, 4)))
	if v181 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L122
L124:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v181)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L10
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v185 = l0 + int32(876)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
	if v186 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L126
L128:
	;
	F_wolfSSL_ASN1_STRING_free(m, v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L10
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v189 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4))) = v189
	base.Simd_p_v128_store(m, v185, v189, v4, v4__h)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	if v193 != 0 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L130
L132:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L10
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v197 = l0 + int32(896)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	if v198 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L134
L136:
	;
	F_wolfSSL_ASN1_STRING_free(m, v198)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L10
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v201 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = v201
	base.Simd_p_v128_store(m, v197, v201, v4, v4__h)
	goto L3
L139:
	;
	goto L138
}
func F_InitX509Name(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 != 0 {
		v6 = int32(0)
		base.MemoryFill(m, l0+int32(8), v6, int32(1280))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v6
	} else {
	}
	return
}
