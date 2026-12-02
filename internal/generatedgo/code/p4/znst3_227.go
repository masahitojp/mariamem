package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyENS_6ranges4lessEPfEEbT1_S5_T0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 float32
	_ = v19
	var v20 float32
	_ = v20
	var v29 int32
	_ = v29
	var v30 float32
	_ = v30
	var v31 float32
	_ = v31
	var v32 int32
	_ = v32
	var v33 float32
	_ = v33
	var v35 float32
	_ = v35
	var v37 float32
	_ = v37
	var v38 float32
	_ = v38
	var v39 int32
	_ = v39
	var v40 float32
	_ = v40
	var v42 float32
	_ = v42
	var v43 float32
	_ = v43
	var v44 int32
	_ = v44
	var v45 float32
	_ = v45
	var v47 float32
	_ = v47
	var v48 float32
	_ = v48
	var v52 float32
	_ = v52
	var v53 float32
	_ = v53
	var v54 int32
	_ = v54
	var v55 float32
	_ = v55
	var v57 float32
	_ = v57
	var v60 int32
	_ = v60
	var v61 float32
	_ = v61
	var v62 float32
	_ = v62
	var v63 int32
	_ = v63
	var v64 float32
	_ = v64
	var v66 float32
	_ = v66
	var v67 float32
	_ = v67
	var v68 int32
	_ = v68
	var v69 float32
	_ = v69
	var v71 float32
	_ = v71
	var v73 float32
	_ = v73
	var v74 float32
	_ = v74
	var v75 int32
	_ = v75
	var v76 float32
	_ = v76
	var v78 float32
	_ = v78
	var v79 float32
	_ = v79
	var v80 int32
	_ = v80
	var v81 float32
	_ = v81
	var v83 float32
	_ = v83
	var v87 float32
	_ = v87
	var v88 float32
	_ = v88
	var v89 int32
	_ = v89
	var v90 float32
	_ = v90
	var v92 float32
	_ = v92
	var v95 int32
	_ = v95
	var v96 float32
	_ = v96
	var v97 float32
	_ = v97
	var v98 int32
	_ = v98
	var v99 float32
	_ = v99
	var v101 float32
	_ = v101
	var v103 float32
	_ = v103
	var v104 float32
	_ = v104
	var v105 int32
	_ = v105
	var v106 float32
	_ = v106
	var v108 float32
	_ = v108
	var v109 float32
	_ = v109
	var v110 int32
	_ = v110
	var v111 float32
	_ = v111
	var v113 float32
	_ = v113
	var v114 float32
	_ = v114
	var v116 float32
	_ = v116
	var v117 float32
	_ = v117
	var v118 int32
	_ = v118
	var v119 float32
	_ = v119
	var v121 float32
	_ = v121
	var v122 float32
	_ = v122
	var v123 float32
	_ = v123
	var v124 int32
	_ = v124
	var v125 float32
	_ = v125
	var v126 int32
	_ = v126
	var v127 float32
	_ = v127
	var v129 float32
	_ = v129
	var v130 float32
	_ = v130
	var v131 int32
	_ = v131
	var v132 float32
	_ = v132
	var v134 float32
	_ = v134
	var v135 float32
	_ = v135
	var v136 int32
	_ = v136
	var v137 float32
	_ = v137
	var v139 float32
	_ = v139
	var v143 float32
	_ = v143
	var v144 float32
	_ = v144
	var v145 float32
	_ = v145
	var v146 int32
	_ = v146
	var v147 float32
	_ = v147
	var v148 int32
	_ = v148
	var v149 float32
	_ = v149
	var v151 float32
	_ = v151
	var v152 float32
	_ = v152
	var v153 int32
	_ = v153
	var v154 float32
	_ = v154
	var v156 float32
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
	var v176 float32
	_ = v176
	var v177 float32
	_ = v177
	var v184 float32
	_ = v184
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 float32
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
	switch (l1 - l0) >> (uint(int32(2)) % 32) {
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
	v143 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v144 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v145 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v146 = base.F32_gt(v144, v145)
	if v146 != 0 {
		goto L110
	} else {
		goto L111
	}
L3:
	;
	v87 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v88 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v89 = base.F32_lt(v88, v87)
	if v89 != 0 {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	v52 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v53 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v54 = base.F32_lt(v53, v52)
	if v54 != 0 {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v29 = l1 - int32(4)
	v30 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = base.F32_lt(v31, v30)
	if v32 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v18 = l1 - int32(4)
	v19 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.F32_lt(v19, v20) == int32(0) {
		v241 = v13
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v20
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v33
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35
	v37 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v39 = base.F32_lt(v38, v37)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v40
	v42 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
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
	v44 = base.F32_lt(v43, v42)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v45
	v47 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v48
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v57
	v60 = l1 - int32(4)
	v61 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v62 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v63 = base.F32_lt(v62, v61)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v64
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
	v67 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v68 = base.F32_lt(v67, v66)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
	v73 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v74 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v75 = base.F32_lt(v74, v73)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v76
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
	v79 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v80 = base.F32_lt(v79, v78)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v83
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v90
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v92
	v95 = l1 - int32(4)
	v96 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v98 = base.F32_lt(v97, v96)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v99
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v101
	v103 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v104 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v105 = base.F32_lt(v104, v103)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v106
	v108 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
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
	v110 = base.F32_lt(v109, v108)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v111
	v113 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v114
	v116 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v117 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v118 = base.F32_lt(v117, v116)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v119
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
	v122 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v123 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v124 = base.F32_gt(v122, v123)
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
	v126 = base.F32_gt(v121, v125)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v127
	v129 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
	v131 = base.F32_lt(v130, v129)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v132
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
	v136 = base.F32_gt(v134, v135)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v137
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v139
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
	v148 = base.F32_gt(v143, v147)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v149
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
	v153 = base.F32_gt(v151, v152)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v154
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
	v159 = l0 + int32(12)
	if v159 == l1 {
		v241 = v13
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v161 = int32(8)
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
	v176 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v177 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if base.F32_lt(v176, v177) == int32(0) {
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
	v231 = int32(4)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = v176
	v212 = v175 + int32(1)
	if v212 != int32(8) {
		v230 = v212
		goto L131
	} else {
		goto L138
	}
L134:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v185+int32(4))), 0, 4))) = v184
	if v185 == int32(0) {
		v209 = l0
		goto L133
	} else {
		goto L136
	}
L135:
	;
	v209 = v201 + int32(4)
	goto L133
L136:
	;
	v200 = v185 - int32(4)
	v201 = v200 + l0
	v202 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if base.F32_lt(v176, v202) != 0 {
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
	return base.B2i32(v171+int32(4) == l1)
L139:
	;
	goto L130
}
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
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
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v101 int32
	_ = v101
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l0 != l1 {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		if v16 != int32(45) {
			v24 = l0
			v25 = m.G1
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v27 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v27
			v31 = base.AtomicLoad32_8u(m, int32(27462348), v27)
			if v31&int32(1) != 0 {
				v62 = F_strtoull(m, v24, v13+int32(12), l3)
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					return int32(0)
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					if v64 != 0 {
						v67 = v64
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
						v67 = int32(0)
					}
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
					if l1 != v68 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
						v101 = int32(0)
					} else {
						if base.B2i32(v67 != int32(68))&base.B2i32(base.Ui64(v62) <= base.Ui64(int64(65535))) == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							v101 = int32(65535)
						} else {
							v83 = base.I32_wrap_i64(v62)
							if v16 == int32(45) {
								v87 = int32(0) - v83
							} else {
								v87 = v83
							}
							v101 = v87
						}
					}
					m.G0 = v13 + int32(16)
					return v101 & int32(65535)
				}
			} else {
				v35 = F___cxa_guard_acquire(m, int32(27462348))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v35 == int32(0) {
						v62 = F_strtoull(m, v24, v13+int32(12), l3)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
							if v64 != 0 {
								v67 = v64
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
								v67 = int32(0)
							}
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
							if l1 != v68 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v101 = int32(0)
							} else {
								if base.B2i32(v67 != int32(68))&base.B2i32(base.Ui64(v62) <= base.Ui64(int64(65535))) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v101 = int32(65535)
								} else {
									v83 = base.I32_wrap_i64(v62)
									if v16 == int32(45) {
										v87 = int32(0) - v83
									} else {
										v87 = v83
									}
									v101 = v87
								}
							}
							m.G0 = v13 + int32(16)
							return v101 & int32(65535)
						}
					} else {
						v42 = F___newlocale(m, int32(8796173))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							v44 = int32(m.ExcTag)
							v45 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							F___cxa_guard_abort(m, int32(27462348))
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
							} else {
								{
									m.ExcTag = uint32(v44)
									m.ExcVals[0] = uint64(v45)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v42
							F___cxa_guard_release(m, int32(27462348))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v62 = F_strtoull(m, v24, v13+int32(12), l3)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
									if v64 != 0 {
										v67 = v64
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
										v67 = int32(0)
									}
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
									if l1 != v68 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v101 = int32(0)
									} else {
										if base.B2i32(v67 != int32(68))&base.B2i32(base.Ui64(v62) <= base.Ui64(int64(65535))) == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v101 = int32(65535)
										} else {
											v83 = base.I32_wrap_i64(v62)
											if v16 == int32(45) {
												v87 = int32(0) - v83
											} else {
												v87 = v83
											}
											v101 = v87
										}
									}
									m.G0 = v13 + int32(16)
									return v101 & int32(65535)
								}
							}
						}
					}
				}
			}
		} else {
			v20 = l0 + int32(1)
			if v20 != l1 {
				v24 = v20
				v25 = m.G1
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v27 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v27
				v31 = base.AtomicLoad32_8u(m, int32(27462348), v27)
				if v31&int32(1) != 0 {
					v62 = F_strtoull(m, v24, v13+int32(12), l3)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						if v64 != 0 {
							v67 = v64
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
							v67 = int32(0)
						}
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
						if l1 != v68 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							v101 = int32(0)
						} else {
							if base.B2i32(v67 != int32(68))&base.B2i32(base.Ui64(v62) <= base.Ui64(int64(65535))) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v101 = int32(65535)
							} else {
								v83 = base.I32_wrap_i64(v62)
								if v16 == int32(45) {
									v87 = int32(0) - v83
								} else {
									v87 = v83
								}
								v101 = v87
							}
						}
						m.G0 = v13 + int32(16)
						return v101 & int32(65535)
					}
				} else {
					v35 = F___cxa_guard_acquire(m, int32(27462348))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v35 == int32(0) {
							v62 = F_strtoull(m, v24, v13+int32(12), l3)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return int32(0)
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
								if v64 != 0 {
									v67 = v64
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
									v67 = int32(0)
								}
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
								if l1 != v68 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v101 = int32(0)
								} else {
									if base.B2i32(v67 != int32(68))&base.B2i32(base.Ui64(v62) <= base.Ui64(int64(65535))) == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v101 = int32(65535)
									} else {
										v83 = base.I32_wrap_i64(v62)
										if v16 == int32(45) {
											v87 = int32(0) - v83
										} else {
											v87 = v83
										}
										v101 = v87
									}
								}
								m.G0 = v13 + int32(16)
								return v101 & int32(65535)
							}
						} else {
							v42 = F___newlocale(m, int32(8796173))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								v44 = int32(m.ExcTag)
								v45 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								F___cxa_guard_abort(m, int32(27462348))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
								} else {
									{
										m.ExcTag = uint32(v44)
										m.ExcVals[0] = uint64(v45)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v42
								F___cxa_guard_release(m, int32(27462348))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v62 = F_strtoull(m, v24, v13+int32(12), l3)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
										if v64 != 0 {
											v67 = v64
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
											v67 = int32(0)
										}
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
										if l1 != v68 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v101 = int32(0)
										} else {
											if base.B2i32(v67 != int32(68))&base.B2i32(base.Ui64(v62) <= base.Ui64(int64(65535))) == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
												v101 = int32(65535)
											} else {
												v83 = base.I32_wrap_i64(v62)
												if v16 == int32(45) {
													v87 = int32(0) - v83
												} else {
													v87 = v83
												}
												v101 = v87
											}
										}
										m.G0 = v13 + int32(16)
										return v101 & int32(65535)
									}
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
				v101 = int32(0)
				m.G0 = v13 + int32(16)
				return v101 & int32(65535)
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
		v101 = int32(0)
		m.G0 = v13 + int32(16)
		return v101 & int32(65535)
	}
}
