package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyENS_6ranges4lessEPhEEbT1_S5_T0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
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
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var __phi178 int32
	_ = __phi178
	var v181 int32
	_ = v181
	var __phi181 int32
	_ = __phi181
	var v182 int32
	_ = v182
	var __phi182 int32
	_ = __phi182
	var v183 int32
	_ = v183
	var __phi183 int32
	_ = __phi183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	v3 = int32(0)
	v10 = int32(1)
	switch l1 - l0 {
	case 0, 1:
		v242 = v10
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
	return v242
L2:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if base.Ui32(v154) < base.Ui32(v153) {
		goto L110
	} else {
		goto L111
	}
L3:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if base.Ui32(v89) < base.Ui32(v88) {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if base.Ui32(v49) < base.Ui32(v48) {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v22 = l1 - int32(1)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if base.Ui32(v24) < base.Ui32(v23) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v13 = l1 - int32(1)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(v15) <= base.Ui32(v14) {
		v242 = v10
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v14)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v15)
	return int32(1)
L8:
	;
	v26 = v23
	goto L10
L9:
	;
	v26 = v24
	goto L10
L10:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v26)
	if base.Ui32(v23) < base.Ui32(v24) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v29 = v23
	goto L13
L12:
	;
	v29 = v24
	goto L13
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v29)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(v32) < base.Ui32(v31) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v34 = v31
	goto L16
L15:
	;
	v34 = v32
	goto L16
L16:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v34)
	if base.Ui32(v31) < base.Ui32(v32) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v37 = v31
	goto L19
L18:
	;
	v37 = v32
	goto L19
L19:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if base.Ui32(v38) < base.Ui32(v37) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v40 = v37
	goto L22
L21:
	;
	v40 = v38
	goto L22
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v40)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(v37) < base.Ui32(v38) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v44 = v42
	goto L25
L24:
	;
	v44 = v38
	goto L25
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v44)
	return int32(1)
L26:
	;
	v51 = v48
	goto L28
L27:
	;
	v51 = v49
	goto L28
L28:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v51)
	if base.Ui32(v48) < base.Ui32(v49) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v54 = v48
	goto L31
L30:
	;
	v54 = v49
	goto L31
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v54)
	v57 = l1 - int32(1)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if base.Ui32(v59) < base.Ui32(v58) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v61 = v58
	goto L34
L33:
	;
	v61 = v59
	goto L34
L34:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v61)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(v58) < base.Ui32(v59) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v65 = v58
	goto L37
L36:
	;
	v65 = v59
	goto L37
L37:
	;
	if base.Ui32(v65) < base.Ui32(v63) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v67 = v63
	goto L40
L39:
	;
	v67 = v65
	goto L40
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v67)
	if base.Ui32(v63) < base.Ui32(v65) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v70 = v63
	goto L43
L42:
	;
	v70 = v65
	goto L43
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v70)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if base.Ui32(v73) < base.Ui32(v72) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v75 = v72
	goto L46
L45:
	;
	v75 = v73
	goto L46
L46:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v75)
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if base.Ui32(v72) < base.Ui32(v73) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v79 = v72
	goto L49
L48:
	;
	v79 = v73
	goto L49
L49:
	;
	if base.Ui32(v79) < base.Ui32(v77) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v81 = v77
	goto L52
L51:
	;
	v81 = v79
	goto L52
L52:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v81)
	if base.Ui32(v77) < base.Ui32(v79) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v84 = v77
	goto L55
L54:
	;
	v84 = v79
	goto L55
L55:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v84)
	return int32(1)
L56:
	;
	v91 = v88
	goto L58
L57:
	;
	v91 = v89
	goto L58
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v91)
	if base.Ui32(v88) < base.Ui32(v89) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v94 = v88
	goto L61
L60:
	;
	v94 = v89
	goto L61
L61:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v94)
	v97 = l1 - int32(1)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if base.Ui32(v99) < base.Ui32(v98) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v101 = v98
	goto L64
L63:
	;
	v101 = v99
	goto L64
L64:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v101)
	if base.Ui32(v98) < base.Ui32(v99) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v104 = v98
	goto L67
L66:
	;
	v104 = v99
	goto L67
L67:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v104)
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if base.Ui32(v107) < base.Ui32(v106) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v109 = v106
	goto L70
L69:
	;
	v109 = v107
	goto L70
L70:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v109)
	if base.Ui32(v106) < base.Ui32(v107) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v112 = v106
	goto L73
L72:
	;
	v112 = v107
	goto L73
L73:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if base.Ui32(v113) < base.Ui32(v112) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v115 = v112
	goto L76
L75:
	;
	v115 = v113
	goto L76
L76:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v115)
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if base.Ui32(v112) < base.Ui32(v113) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v119 = v117
	goto L79
L78:
	;
	v119 = v113
	goto L79
L79:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v119)
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if base.Ui32(v122) < base.Ui32(v121) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v124 = v121
	goto L82
L81:
	;
	v124 = v122
	goto L82
L82:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v124)
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(v127) < base.Ui32(v126) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v129 = v126
	goto L85
L84:
	;
	v129 = v127
	goto L85
L85:
	;
	if base.Ui32(v121) < base.Ui32(v122) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v131 = v121
	goto L88
L87:
	;
	v131 = v122
	goto L88
L88:
	;
	if base.Ui32(v131) < base.Ui32(v129) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v133 = v129
	goto L91
L90:
	;
	v133 = v131
	goto L91
L91:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v133)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if base.Ui32(v126) < base.Ui32(v127) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v137 = v126
	goto L94
L93:
	;
	v137 = v127
	goto L94
L94:
	;
	if base.Ui32(v137) < base.Ui32(v135) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v139 = v127
	goto L97
L96:
	;
	v139 = v135
	goto L97
L97:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v139)
	if base.Ui32(v129) < base.Ui32(v131) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v142 = v129
	goto L100
L99:
	;
	v142 = v131
	goto L100
L100:
	;
	if base.Ui32(v135) < base.Ui32(v137) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v144 = v137
	goto L103
L102:
	;
	v144 = v135
	goto L103
L103:
	;
	if base.Ui32(v144) < base.Ui32(v142) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v146 = v142
	goto L106
L105:
	;
	v146 = v144
	goto L106
L106:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v146)
	if base.Ui32(v142) < base.Ui32(v144) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v149 = v131
	goto L109
L108:
	;
	v149 = v144
	goto L109
L109:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v149)
	return int32(1)
L110:
	;
	v156 = v153
	goto L112
L111:
	;
	v156 = v154
	goto L112
L112:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(v157) < base.Ui32(v156) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v159 = v156
	goto L115
L114:
	;
	v159 = v157
	goto L115
L115:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v159)
	if base.Ui32(v153) < base.Ui32(v154) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v162 = v153
	goto L118
L117:
	;
	v162 = v154
	goto L118
L118:
	;
	v163 = base.B2i32(base.Ui32(v157) < base.Ui32(v162))
	if base.Ui32(v157) < base.Ui32(v162) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v164 = v157
	goto L121
L120:
	;
	v164 = v162
	goto L121
L121:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v164)
	if base.Ui32(v156) < base.Ui32(v157) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v167 = v156
	goto L124
L123:
	;
	v167 = v157
	goto L124
L124:
	;
	if base.Ui32(v157) < base.Ui32(v162) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v168 = v162
	goto L127
L126:
	;
	v168 = v167
	goto L127
L127:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v168)
	v171 = l0 + int32(3)
	if v171 == l1 {
		v242 = v10
		goto L1
	} else {
		goto L128
	}
L128:
	;
	__phi178 = l0 + int32(2)
	__phi181 = v171
	__phi182 = v3
	__phi183 = v3
	v178 = __phi178
	v181 = __phi181
	v182 = __phi182
	v183 = __phi183
	goto L129
L129:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	if base.Ui32(v185) <= base.Ui32(v184) {
		v231 = v183
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v242 = v232
	goto L1
L131:
	;
	v232 = int32(1)
	v236 = v181 + v232
	if l1 != v236 {
		__phi178 = v181
		__phi181 = v236
		__phi182 = v182 + v232
		__phi183 = v231
		v178 = __phi178
		v181 = __phi181
		v182 = __phi182
		v183 = __phi183
		goto L129
	} else {
		goto L139
	}
L132:
	;
	v189 = v185
	v190 = v182
	goto L134
L133:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v184)
	v216 = v183 + int32(1)
	if v216 != int32(8) {
		v231 = v216
		goto L131
	} else {
		goto L138
	}
L134:
	;
	v196 = l0 + v190
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(3))), 0, 1))) = uint8(v189)
	if v190 == int32(-2) {
		v213 = l0
		goto L133
	} else {
		goto L136
	}
L135:
	;
	v213 = l0 + v203 + int32(3)
	goto L133
L136:
	;
	v202 = int32(1)
	v203 = v190 - v202
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v202)), 0, 1))))
	if base.Ui32(v184) < base.Ui32(v206) {
		v189 = v206
		v190 = v203
		goto L134
	} else {
		goto L137
	}
L137:
	;
	goto L135
L138:
	;
	return base.B2i32(v181+int32(1) == l1)
L139:
	;
	goto L130
}
func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyENS_6ranges4lessEPjEEbT1_S5_T0_(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch (l1 - l0) >> (uint(int32(2)) % 32) {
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
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v156) < base.Ui32(v155) {
		goto L110
	} else {
		goto L111
	}
L3:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v91) < base.Ui32(v90) {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v51) < base.Ui32(v50) {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v24 = l1 - int32(4)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if base.Ui32(v26) < base.Ui32(v25) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v15 = l1 - int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v17) <= base.Ui32(v16) {
		v243 = v10
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v17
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v28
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v36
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
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v46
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v56
	v59 = l1 - int32(4)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v83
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v86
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v93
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v96
	v99 = l1 - int32(4)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v103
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v111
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
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v126
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v135
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v141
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v148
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v151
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
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v161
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v166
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v170
	v173 = l0 + int32(12)
	if v173 == l1 {
		v243 = v10
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v175 = int32(8)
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
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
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
	v234 = int32(4)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = v187
	v218 = v186 + int32(1)
	if v218 != int32(8) {
		v233 = v218
		goto L131
	} else {
		goto L138
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v193+int32(4))), 0, 4))) = v192
	if v193 == int32(0) {
		v215 = l0
		goto L133
	} else {
		goto L136
	}
L135:
	;
	v215 = v207 + int32(4)
	goto L133
L136:
	;
	v206 = v193 - int32(4)
	v207 = v206 + l0
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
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
	return base.B2i32(v184+int32(4) == l1)
L139:
	;
	goto L130
}
func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZL19log_sort_flush_listvE3_x24_0PP10buf_page_tEEbT1_S7_T0_(m *base.Module, l0 int32, l1 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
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
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v115 int64
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v131 int64
	_ = v131
	var v133 int64
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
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
	var v153 int64
	_ = v153
	var v155 int64
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v209 int64
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int64
	_ = v259
	var v261 int64
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v273 int64
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v306 int64
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int64
	_ = v321
	var v323 int64
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int64
	_ = v327
	var v329 int64
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v340 int64
	_ = v340
	var v342 int64
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v358 int64
	_ = v358
	var v360 int64
	_ = v360
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	var __phi375 int32
	_ = __phi375
	var v379 int32
	_ = v379
	var __phi379 int32
	_ = __phi379
	var v382 int32
	_ = v382
	var __phi382 int32
	_ = __phi382
	var v383 int32
	_ = v383
	var __phi383 int32
	_ = __phi383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int64
	_ = v388
	var v390 int64
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int64
	_ = v414
	var v416 int64
	_ = v416
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v463 int32
	_ = v463
	v3 = int32(0)
	v15 = int32(1)
	switch (l1 - l0) >> (uint(int32(2)) % 32) {
	case 0, 1:
		v463 = v15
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
	return v463
L2:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v320 = int32(16)
	v321 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v319, int32(16), 8)))))
	v323 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v318, int32(16), 8)))))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v327 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v325, int32(16), 8)))))
	v329 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v324, int32(16), 8)))))
	if base.Ui64(v321) <= base.Ui64(v323) {
		goto L51
	} else {
		goto L52
	}
L3:
	;
	v173 = int32(4)
	v174 = l0 + v173
	v176 = l0 + int32(8)
	v178 = l0 + int32(12)
	v180 = l1 - v173
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v188 = int32(16)
	v189 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v187, int32(16), 8)))))
	v191 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v186, int32(16), 8)))))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v195 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v193, int32(16), 8)))))
	v197 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v192, int32(16), 8)))))
	if base.Ui64(v189) <= base.Ui64(v191) {
		goto L32
	} else {
		goto L33
	}
L4:
	;
	v90 = l1 - int32(4)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v93 = int32(16)
	v94 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(16), 8)))))
	v96 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v91, int32(16), 8)))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v100 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v98, int32(16), 8)))))
	v102 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v97, int32(16), 8)))))
	if base.Ui64(v94) <= base.Ui64(v96) {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v36 = int32(16)
	v37 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v35, int32(16), 8)))))
	v39 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v34, int32(16), 8)))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = l1 - int32(4)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v45 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v43, int32(16), 8)))))
	v47 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v40, int32(16), 8)))))
	if base.Ui64(v37) <= base.Ui64(v39) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = l1 - int32(4)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = int32(16)
	v24 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v22, int32(16), 8)))))
	v26 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v19, int32(16), 8)))))
	if base.Ui64(v24) <= base.Ui64(v26) {
		v463 = v15
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v28
	return int32(1)
L8:
	;
	if base.Ui64(v45) <= base.Ui64(v47) {
		v463 = v15
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui64(v47) < base.Ui64(v45) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v50
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v56 = int32(16)
	v57 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v55, int32(16), 8)))))
	v59 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(16), 8)))))
	if base.Ui64(v57) <= base.Ui64(v59) {
		v463 = v15
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_rotl(v61, int64(32))
	return int32(1)
L13:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v67
	return int32(1)
L14:
	;
	goto L15
L15:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v74
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v78 = int32(16)
	v79 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v77, int32(16), 8)))))
	v81 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v67, int32(16), 8)))))
	if base.Ui64(v79) <= base.Ui64(v81) {
		v463 = v15
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v83
	return int32(1)
L17:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v141 = int32(16)
	v142 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v140, int32(16), 8)))))
	v144 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v139, int32(16), 8)))))
	if base.Ui64(v142) <= base.Ui64(v144) {
		v463 = v15
		goto L1
	} else {
		goto L27
	}
L18:
	;
	if base.Ui64(v100) <= base.Ui64(v102) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui64(v102) < base.Ui64(v100) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v105
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = int32(16)
	v111 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v105, int32(16), 8)))))
	v113 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(16), 8)))))
	if base.Ui64(v111) <= base.Ui64(v113) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_rotl(v115, int64(32))
	goto L17
L23:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v121
	goto L17
L24:
	;
	goto L25
L25:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v124
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v128 = int32(16)
	v129 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v127, int32(16), 8)))))
	v131 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v119, int32(16), 8)))))
	if base.Ui64(v129) <= base.Ui64(v131) {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = base.I64_rotl(v133, int64(32))
	goto L17
L27:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v146
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v152 = int32(16)
	v153 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v151, int32(16), 8)))))
	v155 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v150, int32(16), 8)))))
	if base.Ui64(v153) <= base.Ui64(v155) {
		v463 = v15
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v157
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v162 = int32(16)
	v163 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v157, int32(16), 8)))))
	v165 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v161, int32(16), 8)))))
	if base.Ui64(v163) <= base.Ui64(v165) {
		v463 = v15
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_rotl(v167, int64(32))
	return int32(1)
L30:
	;
	return int32(1)
L31:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v236 = int32(16)
	v237 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v235, int32(16), 8)))))
	v239 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v234, int32(16), 8)))))
	if base.Ui64(v237) <= base.Ui64(v239) {
		goto L41
	} else {
		goto L42
	}
L32:
	;
	if base.Ui64(v195) <= base.Ui64(v197) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui64(v197) < base.Ui64(v195) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v200
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v206 = int32(16)
	v207 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v205, int32(16), 8)))))
	v209 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v204, int32(16), 8)))))
	if base.Ui64(v207) <= base.Ui64(v209) {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v211
	goto L31
L37:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v215
	goto L31
L38:
	;
	goto L39
L39:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v215
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v224 = int32(16)
	v225 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v223, int32(16), 8)))))
	v227 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v215, int32(16), 8)))))
	if base.Ui64(v225) <= base.Ui64(v227) {
		goto L31
	} else {
		goto L40
	}
L40:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v229
	goto L31
L41:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v270 = int32(16)
	v271 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v269, int32(16), 8)))))
	v273 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v268, int32(16), 8)))))
	if base.Ui64(v271) <= base.Ui64(v273) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v241
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v247 = int32(16)
	v248 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v246, int32(16), 8)))))
	v250 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v245, int32(16), 8)))))
	if base.Ui64(v248) <= base.Ui64(v250) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v252
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v258 = int32(16)
	v259 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v257, int32(16), 8)))))
	v261 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v256, int32(16), 8)))))
	if base.Ui64(v259) <= base.Ui64(v261) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v263
	goto L41
L45:
	;
	goto L30
L46:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = v275
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v281 = int32(16)
	v282 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v280, int32(16), 8)))))
	v284 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v279, int32(16), 8)))))
	if base.Ui64(v282) <= base.Ui64(v284) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v286
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v292 = int32(16)
	v293 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v291, int32(16), 8)))))
	v295 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v290, int32(16), 8)))))
	if base.Ui64(v293) <= base.Ui64(v295) {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v297
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v303 = int32(16)
	v304 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v302, int32(16), 8)))))
	v306 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v301, int32(16), 8)))))
	if base.Ui64(v304) <= base.Ui64(v306) {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v308
	goto L45
L50:
	;
	v367 = l0 + int32(12)
	if v367 == l1 {
		v463 = v15
		goto L1
	} else {
		goto L60
	}
L51:
	;
	if base.Ui64(v327) <= base.Ui64(v329) {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui64(v329) < base.Ui64(v327) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v333
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v332
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v337 = int32(16)
	v338 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v332, int32(16), 8)))))
	v340 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v336, int32(16), 8)))))
	if base.Ui64(v338) <= base.Ui64(v340) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_rotl(v342, int64(32))
	goto L50
L56:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v348
	goto L50
L57:
	;
	goto L58
L58:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v351
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v355 = int32(16)
	v356 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v354, int32(16), 8)))))
	v358 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v346, int32(16), 8)))))
	if base.Ui64(v356) <= base.Ui64(v358) {
		goto L50
	} else {
		goto L59
	}
L59:
	;
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = base.I64_rotl(v360, int64(32))
	goto L50
L60:
	;
	__phi375 = l0 + int32(8)
	__phi379 = v367
	__phi382 = v3
	__phi383 = v3
	v375 = __phi375
	v379 = __phi379
	v382 = __phi382
	v383 = __phi383
	goto L61
L61:
	;
	__spinGuard++
	if __spinGuard&4095 == 0 {
		base.SpinRelax()
	}
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	v387 = int32(16)
	v388 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v386, int32(16), 8)))))
	v390 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v385, int32(16), 8)))))
	if base.Ui64(v388) <= base.Ui64(v390) {
		v451 = v383
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v463 = int32(1)
	goto L1
L63:
	;
	v453 = int32(4)
	v456 = v379 + v453
	if l1 != v456 {
		__phi375 = v379
		__phi379 = v456
		__phi382 = v382 + v453
		__phi383 = v451
		v375 = __phi375
		v379 = __phi379
		v382 = __phi382
		v383 = __phi383
		goto L61
	} else {
		goto L72
	}
L64:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4))) = v393
	v399 = v382
	goto L67
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = v392
	v432 = v383 + int32(1)
	if v432 != int32(8) {
		v451 = v432
		goto L63
	} else {
		goto L71
	}
L66:
	;
	v429 = v409 + int32(8)
	goto L65
L67:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v409 = l0 + v399
	v411 = v409 + int32(4)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v413 = int32(16)
	v414 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v392, int32(16), 8)))))
	v416 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v412, int32(16), 8)))))
	if base.Ui64(v414) <= base.Ui64(v416) {
		goto L66
	} else {
		goto L69
	}
L68:
	;
	v429 = l0
	goto L65
L69:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(8))), 0, 4))) = v420
	v423 = v399 - int32(4)
	if v423 != int32(-8) {
		v399 = v423
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	return base.B2i32(v379+int32(4) == l1)
L72:
	;
	goto L62
}
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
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
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v81 int64
	_ = v81
	var v95 int64
	_ = v95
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
			v31 = base.AtomicLoad32_8u(m, int32(27464524), v27)
			if v31&int32(1) != 0 {
				v62 = F_strtoull(m, v24, v13+int32(12), l3)
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					return int64(0)
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					if v64 != 0 {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
						if v68 != l1 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							v95 = int64(0)
						} else {
							if v64 != int32(68) {
								if v16 == int32(45) {
									v81 = int64(0) - v62
								} else {
									v81 = v62
								}
								v95 = v81
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v95 = int64(-1)
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
						if v66 == l1 {
							if v16 == int32(45) {
								v81 = int64(0) - v62
							} else {
								v81 = v62
							}
							v95 = v81
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							v95 = int64(0)
						}
					}
					m.G0 = v13 + int32(16)
					return v95
				}
			} else {
				v35 = F___cxa_guard_acquire(m, int32(27464524))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int64(0)
				} else {
					if v35 == int32(0) {
						v62 = F_strtoull(m, v24, v13+int32(12), l3)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int64(0)
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
							if v64 != 0 {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
								if v68 != l1 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v95 = int64(0)
								} else {
									if v64 != int32(68) {
										if v16 == int32(45) {
											v81 = int64(0) - v62
										} else {
											v81 = v62
										}
										v95 = v81
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v95 = int64(-1)
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
								if v66 == l1 {
									if v16 == int32(45) {
										v81 = int64(0) - v62
									} else {
										v81 = v62
									}
									v95 = v81
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v95 = int64(0)
								}
							}
							m.G0 = v13 + int32(16)
							return v95
						}
					} else {
						v42 = F___newlocale(m, int32(8796641))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							v44 = int32(m.ExcTag)
							v45 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							F___cxa_guard_abort(m, int32(27464524))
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
							return int64(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v42
							F___cxa_guard_release(m, int32(27464524))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int64(0)
							} else {
								v62 = F_strtoull(m, v24, v13+int32(12), l3)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int64(0)
								} else {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
									if v64 != 0 {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
										if v68 != l1 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v95 = int64(0)
										} else {
											if v64 != int32(68) {
												if v16 == int32(45) {
													v81 = int64(0) - v62
												} else {
													v81 = v62
												}
												v95 = v81
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
												v95 = int64(-1)
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
										if v66 == l1 {
											if v16 == int32(45) {
												v81 = int64(0) - v62
											} else {
												v81 = v62
											}
											v95 = v81
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v95 = int64(0)
										}
									}
									m.G0 = v13 + int32(16)
									return v95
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
				v31 = base.AtomicLoad32_8u(m, int32(27464524), v27)
				if v31&int32(1) != 0 {
					v62 = F_strtoull(m, v24, v13+int32(12), l3)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int64(0)
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						if v64 != 0 {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
							if v68 != l1 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v95 = int64(0)
							} else {
								if v64 != int32(68) {
									if v16 == int32(45) {
										v81 = int64(0) - v62
									} else {
										v81 = v62
									}
									v95 = v81
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v95 = int64(-1)
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
							if v66 == l1 {
								if v16 == int32(45) {
									v81 = int64(0) - v62
								} else {
									v81 = v62
								}
								v95 = v81
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v95 = int64(0)
							}
						}
						m.G0 = v13 + int32(16)
						return v95
					}
				} else {
					v35 = F___cxa_guard_acquire(m, int32(27464524))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int64(0)
					} else {
						if v35 == int32(0) {
							v62 = F_strtoull(m, v24, v13+int32(12), l3)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return int64(0)
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
								if v64 != 0 {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
									if v68 != l1 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v95 = int64(0)
									} else {
										if v64 != int32(68) {
											if v16 == int32(45) {
												v81 = int64(0) - v62
											} else {
												v81 = v62
											}
											v95 = v81
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v95 = int64(-1)
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
									if v66 == l1 {
										if v16 == int32(45) {
											v81 = int64(0) - v62
										} else {
											v81 = v62
										}
										v95 = v81
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v95 = int64(0)
									}
								}
								m.G0 = v13 + int32(16)
								return v95
							}
						} else {
							v42 = F___newlocale(m, int32(8796641))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								v44 = int32(m.ExcTag)
								v45 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								F___cxa_guard_abort(m, int32(27464524))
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
								return int64(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v42
								F___cxa_guard_release(m, int32(27464524))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int64(0)
								} else {
									v62 = F_strtoull(m, v24, v13+int32(12), l3)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int64(0)
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
										if v64 != 0 {
											v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
											if v68 != l1 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
												v95 = int64(0)
											} else {
												if v64 != int32(68) {
													if v16 == int32(45) {
														v81 = int64(0) - v62
													} else {
														v81 = v62
													}
													v95 = v81
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
													v95 = int64(-1)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
											if v66 == l1 {
												if v16 == int32(45) {
													v81 = int64(0) - v62
												} else {
													v81 = v62
												}
												v95 = v81
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
												v95 = int64(0)
											}
										}
										m.G0 = v13 + int32(16)
										return v95
									}
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
				v95 = int64(0)
				m.G0 = v13 + int32(16)
				return v95
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
		v95 = int64(0)
		m.G0 = v13 + int32(16)
		return v95
	}
}
