package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyENS_6ranges4lessEPdEEbT1_S5_T0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 float64
	_ = v19
	var v20 float64
	_ = v20
	var v29 int32
	_ = v29
	var v30 float64
	_ = v30
	var v31 float64
	_ = v31
	var v32 int32
	_ = v32
	var v33 float64
	_ = v33
	var v35 float64
	_ = v35
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v39 int32
	_ = v39
	var v40 float64
	_ = v40
	var v42 float64
	_ = v42
	var v43 float64
	_ = v43
	var v44 int32
	_ = v44
	var v45 float64
	_ = v45
	var v47 float64
	_ = v47
	var v48 float64
	_ = v48
	var v52 float64
	_ = v52
	var v53 float64
	_ = v53
	var v54 int32
	_ = v54
	var v55 float64
	_ = v55
	var v57 float64
	_ = v57
	var v60 int32
	_ = v60
	var v61 float64
	_ = v61
	var v62 float64
	_ = v62
	var v63 int32
	_ = v63
	var v64 float64
	_ = v64
	var v66 float64
	_ = v66
	var v67 float64
	_ = v67
	var v68 int32
	_ = v68
	var v69 float64
	_ = v69
	var v71 float64
	_ = v71
	var v73 float64
	_ = v73
	var v74 float64
	_ = v74
	var v75 int32
	_ = v75
	var v76 float64
	_ = v76
	var v78 float64
	_ = v78
	var v79 float64
	_ = v79
	var v80 int32
	_ = v80
	var v81 float64
	_ = v81
	var v83 float64
	_ = v83
	var v87 float64
	_ = v87
	var v88 float64
	_ = v88
	var v89 int32
	_ = v89
	var v90 float64
	_ = v90
	var v92 float64
	_ = v92
	var v95 int32
	_ = v95
	var v96 float64
	_ = v96
	var v97 float64
	_ = v97
	var v98 int32
	_ = v98
	var v99 float64
	_ = v99
	var v101 float64
	_ = v101
	var v103 float64
	_ = v103
	var v104 float64
	_ = v104
	var v105 int32
	_ = v105
	var v106 float64
	_ = v106
	var v108 float64
	_ = v108
	var v109 float64
	_ = v109
	var v110 int32
	_ = v110
	var v111 float64
	_ = v111
	var v113 float64
	_ = v113
	var v114 float64
	_ = v114
	var v116 float64
	_ = v116
	var v117 float64
	_ = v117
	var v118 int32
	_ = v118
	var v119 float64
	_ = v119
	var v121 float64
	_ = v121
	var v122 float64
	_ = v122
	var v123 float64
	_ = v123
	var v124 int32
	_ = v124
	var v125 float64
	_ = v125
	var v126 int32
	_ = v126
	var v127 float64
	_ = v127
	var v129 float64
	_ = v129
	var v130 float64
	_ = v130
	var v131 int32
	_ = v131
	var v132 float64
	_ = v132
	var v134 float64
	_ = v134
	var v135 float64
	_ = v135
	var v136 int32
	_ = v136
	var v137 float64
	_ = v137
	var v139 float64
	_ = v139
	var v143 float64
	_ = v143
	var v144 float64
	_ = v144
	var v145 float64
	_ = v145
	var v146 int32
	_ = v146
	var v147 float64
	_ = v147
	var v148 int32
	_ = v148
	var v149 float64
	_ = v149
	var v151 float64
	_ = v151
	var v152 float64
	_ = v152
	var v153 int32
	_ = v153
	var v154 float64
	_ = v154
	var v156 float64
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var __phi168 int32
	_ = __phi168
	var v171 int32
	_ = v171
	var __phi171 int32
	_ = __phi171
	var v173 int32
	_ = v173
	var __phi173 int32
	_ = __phi173
	var v175 int32
	_ = v175
	var __phi175 int32
	_ = __phi175
	var v176 float64
	_ = v176
	var v177 float64
	_ = v177
	var v184 float64
	_ = v184
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 float64
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	v13 = int32(1)
	switch (l1 - l0) >> (uint(int32(3)) % 32) {
	case 0, 1:
		v241 = v13
		goto L1
	case 2:
		goto L6
	case 3:
		goto L5
	case 4:
		goto L4
	case 5:
		goto L3
	default:
		goto L2
	}
L1:
	;
	return v241
L2:
	;
	v143 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v144 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v146 = base.F64_gt(v144, v145)
	if v146 != 0 {
		goto L110
	} else {
		goto L111
	}
L3:
	;
	v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v88 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v89 = base.F64_lt(v88, v87)
	if v89 != 0 {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v54 = base.F64_lt(v53, v52)
	if v54 != 0 {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v29 = l1 - int32(8)
	v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v32 = base.F64_lt(v31, v30)
	if v32 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v18 = l1 - int32(8)
	v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	v20 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.F64_lt(v19, v20) == int32(0) {
		v241 = v13
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v19
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v20
	return int32(1)
L8:
	;
	v33 = v30
	goto L10
L9:
	;
	v33 = v31
	goto L10
L10:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v33
	if v32 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v35 = v31
	goto L13
L12:
	;
	v35 = v30
	goto L13
L13:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v35
	v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	v39 = base.F64_lt(v38, v37)
	if v39 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v40 = v37
	goto L16
L15:
	;
	v40 = v38
	goto L16
L16:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v40
	v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if v39 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v43 = v38
	goto L19
L18:
	;
	v43 = v37
	goto L19
L19:
	;
	v44 = base.F64_lt(v43, v42)
	if v44 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v45 = v42
	goto L22
L21:
	;
	v45 = v43
	goto L22
L22:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v45
	v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v44 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v48 = v47
	goto L25
L24:
	;
	v48 = v42
	goto L25
L25:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v48
	return int32(1)
L26:
	;
	v55 = v52
	goto L28
L27:
	;
	v55 = v53
	goto L28
L28:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v55
	if v54 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v57 = v53
	goto L31
L30:
	;
	v57 = v52
	goto L31
L31:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v57
	v60 = l1 - int32(8)
	v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
	v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v63 = base.F64_lt(v62, v61)
	if v63 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v64 = v61
	goto L34
L33:
	;
	v64 = v62
	goto L34
L34:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v64
	if v63 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v66 = v62
	goto L37
L36:
	;
	v66 = v61
	goto L37
L37:
	;
	v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v68 = base.F64_lt(v67, v66)
	if v68 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v69 = v66
	goto L40
L39:
	;
	v69 = v67
	goto L40
L40:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v69
	if v68 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v71 = v67
	goto L43
L42:
	;
	v71 = v66
	goto L43
L43:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v71
	v73 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
	v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v75 = base.F64_lt(v74, v73)
	if v75 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v76 = v73
	goto L46
L45:
	;
	v76 = v74
	goto L46
L46:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v76
	if v75 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v78 = v74
	goto L49
L48:
	;
	v78 = v73
	goto L49
L49:
	;
	v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v80 = base.F64_lt(v79, v78)
	if v80 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v81 = v78
	goto L52
L51:
	;
	v81 = v79
	goto L52
L52:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v81
	if v80 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v83 = v79
	goto L55
L54:
	;
	v83 = v78
	goto L55
L55:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v83
	return int32(1)
L56:
	;
	v90 = v87
	goto L58
L57:
	;
	v90 = v88
	goto L58
L58:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v90
	if v89 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v92 = v88
	goto L61
L60:
	;
	v92 = v87
	goto L61
L61:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v92
	v95 = l1 - int32(8)
	v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
	v97 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v98 = base.F64_lt(v97, v96)
	if v98 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v99 = v96
	goto L64
L63:
	;
	v99 = v97
	goto L64
L64:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = v99
	if v98 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v101 = v97
	goto L67
L66:
	;
	v101 = v96
	goto L67
L67:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v101
	v103 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v104 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
	v105 = base.F64_lt(v104, v103)
	if v105 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v106 = v103
	goto L70
L69:
	;
	v106 = v104
	goto L70
L70:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = v106
	v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if v105 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v109 = v104
	goto L73
L72:
	;
	v109 = v103
	goto L73
L73:
	;
	v110 = base.F64_lt(v109, v108)
	if v110 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v111 = v108
	goto L76
L75:
	;
	v111 = v109
	goto L76
L76:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v111
	v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if v110 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v114 = v113
	goto L79
L78:
	;
	v114 = v108
	goto L79
L79:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v114
	v116 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
	v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v118 = base.F64_lt(v117, v116)
	if v118 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v119 = v116
	goto L82
L81:
	;
	v119 = v117
	goto L82
L82:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = v119
	if v118 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v121 = v117
	goto L85
L84:
	;
	v121 = v116
	goto L85
L85:
	;
	v122 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v123 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v124 = base.F64_gt(v122, v123)
	if v124 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v125 = v122
	goto L88
L87:
	;
	v125 = v123
	goto L88
L88:
	;
	v126 = base.F64_gt(v121, v125)
	if v126 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v127 = v121
	goto L91
L90:
	;
	v127 = v125
	goto L91
L91:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v127
	v129 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if v124 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v130 = v123
	goto L94
L93:
	;
	v130 = v122
	goto L94
L94:
	;
	v131 = base.F64_lt(v130, v129)
	if v131 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v132 = v122
	goto L97
L96:
	;
	v132 = v129
	goto L97
L97:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v132
	if v131 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v134 = v129
	goto L100
L99:
	;
	v134 = v130
	goto L100
L100:
	;
	if v126 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v135 = v125
	goto L103
L102:
	;
	v135 = v121
	goto L103
L103:
	;
	v136 = base.F64_gt(v134, v135)
	if v136 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v137 = v134
	goto L106
L105:
	;
	v137 = v135
	goto L106
L106:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v137
	if v136 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v139 = v121
	goto L109
L108:
	;
	v139 = v134
	goto L109
L109:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v139
	return int32(1)
L110:
	;
	v147 = v144
	goto L112
L111:
	;
	v147 = v145
	goto L112
L112:
	;
	v148 = base.F64_gt(v143, v147)
	if v148 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v149 = v143
	goto L115
L114:
	;
	v149 = v147
	goto L115
L115:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v149
	if v146 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v151 = v145
	goto L118
L117:
	;
	v151 = v144
	goto L118
L118:
	;
	if v148 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v152 = v147
	goto L121
L120:
	;
	v152 = v143
	goto L121
L121:
	;
	v153 = base.F64_gt(v151, v152)
	if v153 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v154 = v151
	goto L124
L123:
	;
	v154 = v152
	goto L124
L124:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v154
	if v153 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v156 = v143
	goto L127
L126:
	;
	v156 = v151
	goto L127
L127:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v156
	v159 = l0 + int32(24)
	if v159 == l1 {
		v241 = v13
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v161 = int32(16)
	__phi168 = l0 + v161
	__phi171 = v159
	__phi173 = v161
	__phi175 = int32(0)
	v168 = __phi168
	v171 = __phi171
	v173 = __phi173
	v175 = __phi175
	goto L129
L129:
	;
	v176 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8)))
	v177 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
	if base.F64_lt(v176, v177) == int32(0) {
		v230 = v175
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v241 = int32(1)
	goto L1
L131:
	;
	v231 = int32(8)
	v234 = v171 + v231
	if l1 != v234 {
		__phi168 = v171
		__phi171 = v234
		__phi173 = v173 + v231
		__phi175 = v230
		v168 = __phi168
		v171 = __phi171
		v173 = __phi173
		v175 = __phi175
		goto L129
	} else {
		goto L139
	}
L132:
	;
	v184 = v177
	v185 = v173
	goto L134
L133:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 8))) = v176
	v212 = v175 + int32(1)
	if v212 != int32(8) {
		v230 = v212
		goto L131
	} else {
		goto L138
	}
L134:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v185+int32(8))), 0, 8))) = v184
	if v185 == int32(0) {
		v209 = l0
		goto L133
	} else {
		goto L136
	}
L135:
	;
	v209 = v201 + int32(8)
	goto L133
L136:
	;
	v200 = v185 - int32(8)
	v201 = v200 + l0
	v202 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8)))
	if base.F64_lt(v176, v202) != 0 {
		v184 = v202
		v185 = v200
		goto L134
	} else {
		goto L137
	}
L137:
	;
	goto L135
L138:
	;
	return base.B2i32(v171+int32(8) == l1)
L139:
	;
	goto L130
}
func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyENS_6ranges4lessEPtEEbT1_S5_T0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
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
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var __phi181 int32
	_ = __phi181
	var v184 int32
	_ = v184
	var __phi184 int32
	_ = __phi184
	var v185 int32
	_ = v185
	var __phi185 int32
	_ = __phi185
	var v186 int32
	_ = v186
	var __phi186 int32
	_ = __phi186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	v10 = int32(1)
	switch (l1 - l0) >> (uint(v10) % 32) {
	case 0, 1:
		v243 = v10
		goto L1
	case 2:
		goto L6
	case 3:
		goto L5
	case 4:
		goto L4
	case 5:
		goto L3
	default:
		goto L2
	}
L1:
	;
	return v243
L2:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if base.Ui32(v156) < base.Ui32(v155) {
		goto L110
	} else {
		goto L111
	}
L3:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if base.Ui32(v91) < base.Ui32(v90) {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if base.Ui32(v51) < base.Ui32(v50) {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v24 = l1 - int32(2)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	if base.Ui32(v26) < base.Ui32(v25) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v15 = l1 - int32(2)
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v17) <= base.Ui32(v16) {
		v243 = v10
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v17)
	return int32(1)
L8:
	;
	v28 = v25
	goto L10
L9:
	;
	v28 = v26
	goto L10
L10:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v28)
	if base.Ui32(v25) < base.Ui32(v26) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v31 = v25
	goto L13
L12:
	;
	v31 = v26
	goto L13
L13:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v31)
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v34) < base.Ui32(v33) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v36 = v33
	goto L16
L15:
	;
	v36 = v34
	goto L16
L16:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v36)
	if base.Ui32(v33) < base.Ui32(v34) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v39 = v33
	goto L19
L18:
	;
	v39 = v34
	goto L19
L19:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if base.Ui32(v40) < base.Ui32(v39) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v42 = v39
	goto L22
L21:
	;
	v42 = v40
	goto L22
L22:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v42)
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v39) < base.Ui32(v40) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v46 = v44
	goto L25
L24:
	;
	v46 = v40
	goto L25
L25:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v46)
	return int32(1)
L26:
	;
	v53 = v50
	goto L28
L27:
	;
	v53 = v51
	goto L28
L28:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v53)
	if base.Ui32(v50) < base.Ui32(v51) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v56 = v50
	goto L31
L30:
	;
	v56 = v51
	goto L31
L31:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v56)
	v59 = l1 - int32(2)
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	if base.Ui32(v61) < base.Ui32(v60) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v63 = v60
	goto L34
L33:
	;
	v63 = v61
	goto L34
L34:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v63)
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v60) < base.Ui32(v61) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v67 = v60
	goto L37
L36:
	;
	v67 = v61
	goto L37
L37:
	;
	if base.Ui32(v67) < base.Ui32(v65) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v69 = v65
	goto L40
L39:
	;
	v69 = v67
	goto L40
L40:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v69)
	if base.Ui32(v65) < base.Ui32(v67) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v72 = v65
	goto L43
L42:
	;
	v72 = v67
	goto L43
L43:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v72)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	if base.Ui32(v75) < base.Ui32(v74) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v77 = v74
	goto L46
L45:
	;
	v77 = v75
	goto L46
L46:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v77)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if base.Ui32(v74) < base.Ui32(v75) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v81 = v74
	goto L49
L48:
	;
	v81 = v75
	goto L49
L49:
	;
	if base.Ui32(v81) < base.Ui32(v79) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v83 = v79
	goto L52
L51:
	;
	v83 = v81
	goto L52
L52:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v83)
	if base.Ui32(v79) < base.Ui32(v81) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v86 = v79
	goto L55
L54:
	;
	v86 = v81
	goto L55
L55:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v86)
	return int32(1)
L56:
	;
	v93 = v90
	goto L58
L57:
	;
	v93 = v91
	goto L58
L58:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v93)
	if base.Ui32(v90) < base.Ui32(v91) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v96 = v90
	goto L61
L60:
	;
	v96 = v91
	goto L61
L61:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v96)
	v99 = l1 - int32(2)
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))))
	if base.Ui32(v101) < base.Ui32(v100) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v103 = v100
	goto L64
L63:
	;
	v103 = v101
	goto L64
L64:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))) = uint16(v103)
	if base.Ui32(v100) < base.Ui32(v101) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v106 = v100
	goto L67
L66:
	;
	v106 = v101
	goto L67
L67:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))) = uint16(v106)
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))))
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if base.Ui32(v109) < base.Ui32(v108) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v111 = v108
	goto L70
L69:
	;
	v111 = v109
	goto L70
L70:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))) = uint16(v111)
	if base.Ui32(v108) < base.Ui32(v109) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v114 = v108
	goto L73
L72:
	;
	v114 = v109
	goto L73
L73:
	;
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	if base.Ui32(v115) < base.Ui32(v114) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v117 = v114
	goto L76
L75:
	;
	v117 = v115
	goto L76
L76:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))) = uint16(v117)
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if base.Ui32(v114) < base.Ui32(v115) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v121 = v119
	goto L79
L78:
	;
	v121 = v115
	goto L79
L79:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v121)
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))))
	if base.Ui32(v124) < base.Ui32(v123) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v126 = v123
	goto L82
L81:
	;
	v126 = v124
	goto L82
L82:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))) = uint16(v126)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v129) < base.Ui32(v128) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v131 = v128
	goto L85
L84:
	;
	v131 = v129
	goto L85
L85:
	;
	if base.Ui32(v123) < base.Ui32(v124) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v133 = v123
	goto L88
L87:
	;
	v133 = v124
	goto L88
L88:
	;
	if base.Ui32(v133) < base.Ui32(v131) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v135 = v131
	goto L91
L90:
	;
	v135 = v133
	goto L91
L91:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))) = uint16(v135)
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if base.Ui32(v128) < base.Ui32(v129) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v139 = v128
	goto L94
L93:
	;
	v139 = v129
	goto L94
L94:
	;
	if base.Ui32(v139) < base.Ui32(v137) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v141 = v129
	goto L97
L96:
	;
	v141 = v137
	goto L97
L97:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v141)
	if base.Ui32(v131) < base.Ui32(v133) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v144 = v131
	goto L100
L99:
	;
	v144 = v133
	goto L100
L100:
	;
	if base.Ui32(v137) < base.Ui32(v139) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v146 = v139
	goto L103
L102:
	;
	v146 = v137
	goto L103
L103:
	;
	if base.Ui32(v146) < base.Ui32(v144) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v148 = v144
	goto L106
L105:
	;
	v148 = v146
	goto L106
L106:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v148)
	if base.Ui32(v144) < base.Ui32(v146) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v151 = v133
	goto L109
L108:
	;
	v151 = v146
	goto L109
L109:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v151)
	return int32(1)
L110:
	;
	v158 = v155
	goto L112
L111:
	;
	v158 = v156
	goto L112
L112:
	;
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v159) < base.Ui32(v158) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v161 = v158
	goto L115
L114:
	;
	v161 = v159
	goto L115
L115:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v161)
	if base.Ui32(v155) < base.Ui32(v156) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v164 = v155
	goto L118
L117:
	;
	v164 = v156
	goto L118
L118:
	;
	v165 = base.B2i32(base.Ui32(v159) < base.Ui32(v164))
	if base.Ui32(v159) < base.Ui32(v164) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v166 = v159
	goto L121
L120:
	;
	v166 = v164
	goto L121
L121:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v166)
	if base.Ui32(v158) < base.Ui32(v159) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v169 = v158
	goto L124
L123:
	;
	v169 = v159
	goto L124
L124:
	;
	if base.Ui32(v159) < base.Ui32(v164) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v170 = v164
	goto L127
L126:
	;
	v170 = v169
	goto L127
L127:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v170)
	v173 = l0 + int32(6)
	if v173 == l1 {
		v243 = v10
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v175 = int32(4)
	__phi181 = l0 + v175
	__phi184 = v173
	__phi185 = v175
	__phi186 = int32(0)
	v181 = __phi181
	v184 = __phi184
	v185 = __phi185
	v186 = __phi186
	goto L129
L129:
	;
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 2))))
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 2))))
	if base.Ui32(v188) <= base.Ui32(v187) {
		v233 = v186
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v243 = int32(1)
	goto L1
L131:
	;
	v234 = int32(2)
	v237 = v184 + v234
	if l1 != v237 {
		__phi181 = v184
		__phi184 = v237
		__phi185 = v185 + v234
		__phi186 = v233
		v181 = __phi181
		v184 = __phi184
		v185 = __phi185
		v186 = __phi186
		goto L129
	} else {
		goto L139
	}
L132:
	;
	v192 = v188
	v193 = v185
	goto L134
L133:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))) = uint16(v187)
	v218 = v186 + int32(1)
	if v218 != int32(8) {
		v233 = v218
		goto L131
	} else {
		goto L138
	}
L134:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v193+int32(2))), 0, 2))) = uint16(v192)
	if v193 == int32(0) {
		v215 = l0
		goto L133
	} else {
		goto L136
	}
L135:
	;
	v215 = v207 + int32(2)
	goto L133
L136:
	;
	v206 = v193 - int32(2)
	v207 = v206 + l0
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 2))))
	if base.Ui32(v187) < base.Ui32(v208) {
		v192 = v208
		v193 = v206
		goto L134
	} else {
		goto L137
	}
L137:
	;
	goto L135
L138:
	;
	return base.B2i32(v184+int32(2) == l1)
L139:
	;
	goto L130
}
