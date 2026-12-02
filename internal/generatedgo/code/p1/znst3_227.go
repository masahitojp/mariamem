package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyENS_6ranges4lessEPyEEbT1_S5_T0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v89 int64
	_ = v89
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v106 int64
	_ = v106
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v114 int64
	_ = v114
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v147 int64
	_ = v147
	var v149 int64
	_ = v149
	var v151 int64
	_ = v151
	var v154 int64
	_ = v154
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v161 int64
	_ = v161
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v167 int64
	_ = v167
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var __phi185 int32
	_ = __phi185
	var v190 int32
	_ = v190
	var __phi190 int32
	_ = __phi190
	var v191 int32
	_ = v191
	var __phi191 int32
	_ = __phi191
	var v192 int32
	_ = v192
	var __phi192 int32
	_ = __phi192
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v198 int64
	_ = v198
	var v200 int32
	_ = v200
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	v13 = int32(1)
	switch (l1 - l0) >> (uint(int32(3)) % 32) {
	case 0, 1:
		v256 = v13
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
	return v256
L2:
	;
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v159) < base.Ui64(v158) {
		goto L110
	} else {
		goto L111
	}
L3:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v94) < base.Ui64(v93) {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v54) < base.Ui64(v53) {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v27 = l1 - int32(8)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
	if base.Ui64(v29) < base.Ui64(v28) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v18 = l1 - int32(8)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v20) <= base.Ui64(v19) {
		v256 = v13
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v20
	return int32(1)
L8:
	;
	v31 = v28
	goto L10
L9:
	;
	v31 = v29
	goto L10
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v31
	if base.Ui64(v28) < base.Ui64(v29) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v34 = v28
	goto L13
L12:
	;
	v34 = v29
	goto L13
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v34
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v37) < base.Ui64(v36) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v39 = v36
	goto L16
L15:
	;
	v39 = v37
	goto L16
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v39
	if base.Ui64(v36) < base.Ui64(v37) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v42 = v36
	goto L19
L18:
	;
	v42 = v37
	goto L19
L19:
	;
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v43) < base.Ui64(v42) {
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v45
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v42) < base.Ui64(v43) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v49 = v47
	goto L25
L24:
	;
	v49 = v43
	goto L25
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v49
	return int32(1)
L26:
	;
	v56 = v53
	goto L28
L27:
	;
	v56 = v54
	goto L28
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v56
	if base.Ui64(v53) < base.Ui64(v54) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v59 = v53
	goto L31
L30:
	;
	v59 = v54
	goto L31
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v59
	v62 = l1 - int32(8)
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	if base.Ui64(v64) < base.Ui64(v63) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v66 = v63
	goto L34
L33:
	;
	v66 = v64
	goto L34
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8))) = v66
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v63) < base.Ui64(v64) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v70 = v63
	goto L37
L36:
	;
	v70 = v64
	goto L37
L37:
	;
	if base.Ui64(v70) < base.Ui64(v68) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v72 = v68
	goto L40
L39:
	;
	v72 = v70
	goto L40
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v72
	if base.Ui64(v68) < base.Ui64(v70) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v75 = v68
	goto L43
L42:
	;
	v75 = v70
	goto L43
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v75
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	if base.Ui64(v78) < base.Ui64(v77) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v80 = v77
	goto L46
L45:
	;
	v80 = v78
	goto L46
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8))) = v80
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v77) < base.Ui64(v78) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v84 = v77
	goto L49
L48:
	;
	v84 = v78
	goto L49
L49:
	;
	if base.Ui64(v84) < base.Ui64(v82) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v86 = v82
	goto L52
L51:
	;
	v86 = v84
	goto L52
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v86
	if base.Ui64(v82) < base.Ui64(v84) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v89 = v82
	goto L55
L54:
	;
	v89 = v84
	goto L55
L55:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v89
	return int32(1)
L56:
	;
	v96 = v93
	goto L58
L57:
	;
	v96 = v94
	goto L58
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v96
	if base.Ui64(v93) < base.Ui64(v94) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v99 = v93
	goto L61
L60:
	;
	v99 = v94
	goto L61
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v99
	v102 = l1 - int32(8)
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	if base.Ui64(v104) < base.Ui64(v103) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v106 = v103
	goto L64
L63:
	;
	v106 = v104
	goto L64
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v106
	if base.Ui64(v103) < base.Ui64(v104) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v109 = v103
	goto L67
L66:
	;
	v109 = v104
	goto L67
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v109
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v112) < base.Ui64(v111) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v114 = v111
	goto L70
L69:
	;
	v114 = v112
	goto L70
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v114
	if base.Ui64(v111) < base.Ui64(v112) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v117 = v111
	goto L73
L72:
	;
	v117 = v112
	goto L73
L73:
	;
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if base.Ui64(v118) < base.Ui64(v117) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v120 = v117
	goto L76
L75:
	;
	v120 = v118
	goto L76
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v120
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v117) < base.Ui64(v118) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v124 = v122
	goto L79
L78:
	;
	v124 = v118
	goto L79
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v124
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	if base.Ui64(v127) < base.Ui64(v126) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v129 = v126
	goto L82
L81:
	;
	v129 = v127
	goto L82
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v129
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v132) < base.Ui64(v131) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v134 = v131
	goto L85
L84:
	;
	v134 = v132
	goto L85
L85:
	;
	if base.Ui64(v126) < base.Ui64(v127) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v136 = v126
	goto L88
L87:
	;
	v136 = v127
	goto L88
L88:
	;
	if base.Ui64(v136) < base.Ui64(v134) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v138 = v134
	goto L91
L90:
	;
	v138 = v136
	goto L91
L91:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v138
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v131) < base.Ui64(v132) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v142 = v131
	goto L94
L93:
	;
	v142 = v132
	goto L94
L94:
	;
	if base.Ui64(v142) < base.Ui64(v140) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v144 = v132
	goto L97
L96:
	;
	v144 = v140
	goto L97
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v144
	if base.Ui64(v134) < base.Ui64(v136) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v147 = v134
	goto L100
L99:
	;
	v147 = v136
	goto L100
L100:
	;
	if base.Ui64(v140) < base.Ui64(v142) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v149 = v142
	goto L103
L102:
	;
	v149 = v140
	goto L103
L103:
	;
	if base.Ui64(v149) < base.Ui64(v147) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v151 = v147
	goto L106
L105:
	;
	v151 = v149
	goto L106
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v151
	if base.Ui64(v147) < base.Ui64(v149) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v154 = v136
	goto L109
L108:
	;
	v154 = v149
	goto L109
L109:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v154
	return int32(1)
L110:
	;
	v161 = v158
	goto L112
L111:
	;
	v161 = v159
	goto L112
L112:
	;
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v162) < base.Ui64(v161) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v164 = v161
	goto L115
L114:
	;
	v164 = v162
	goto L115
L115:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v164
	if base.Ui64(v158) < base.Ui64(v159) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v167 = v158
	goto L118
L117:
	;
	v167 = v159
	goto L118
L118:
	;
	v168 = base.B2i32(base.Ui64(v162) < base.Ui64(v167))
	if base.Ui64(v162) < base.Ui64(v167) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v169 = v162
	goto L121
L120:
	;
	v169 = v167
	goto L121
L121:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v169
	if base.Ui64(v161) < base.Ui64(v162) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v172 = v161
	goto L124
L123:
	;
	v172 = v162
	goto L124
L124:
	;
	if base.Ui64(v162) < base.Ui64(v167) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v173 = v167
	goto L127
L126:
	;
	v173 = v172
	goto L127
L127:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v173
	v176 = l0 + int32(24)
	if v176 == l1 {
		v256 = v13
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v178 = int32(16)
	__phi185 = l0 + v178
	__phi190 = v176
	__phi191 = v178
	__phi192 = int32(0)
	v185 = __phi185
	v190 = __phi190
	v191 = __phi191
	v192 = __phi192
	goto L129
L129:
	;
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 8)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
	if base.Ui64(v194) <= base.Ui64(v193) {
		v245 = v192
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v256 = int32(1)
	goto L1
L131:
	;
	v246 = int32(8)
	v249 = v190 + v246
	if l1 != v249 {
		__phi185 = v190
		__phi190 = v249
		__phi191 = v191 + v246
		__phi192 = v245
		v185 = __phi185
		v190 = __phi190
		v191 = __phi191
		v192 = __phi192
		goto L129
	} else {
		goto L139
	}
L132:
	;
	v198 = v194
	v200 = v191
	goto L134
L133:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8))) = v193
	v227 = v192 + int32(1)
	if v227 != int32(8) {
		v245 = v227
		goto L131
	} else {
		goto L138
	}
L134:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v200+int32(8))), 0, 8))) = v198
	if v200 == int32(0) {
		v224 = l0
		goto L133
	} else {
		goto L136
	}
L135:
	;
	v224 = v216 + int32(8)
	goto L133
L136:
	;
	v215 = v200 - int32(8)
	v216 = v215 + l0
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
	if base.Ui64(v193) < base.Ui64(v217) {
		v198 = v217
		v200 = v215
		goto L134
	} else {
		goto L137
	}
L137:
	;
	goto L135
L138:
	;
	return base.B2i32(v190+int32(8) == l1)
L139:
	;
	goto L130
}
