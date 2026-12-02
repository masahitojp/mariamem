package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	v12 = l2 * int32(68)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 420, 4)))
	v15 = v12 + v14
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 2))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	F_ft_parse_init(m, l0, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 420, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v12)), 40, 4)))
	v29 = int32(0)
	v30 = v17
	v34 = int32(0)
	v36 = v16
	goto L6
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v122 = v36 - int32(1)
	if v122 != 0 {
		v29 = v117
		v30 = v118
		v34 = v119
		v36 = v122
		goto L6
	} else {
		goto L36
	}
L9:
	;
	v39 = v30 - int32(24)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(3))), 0, 1))))
	if v42 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v103 = v29
	v105 = v34
	v107 = int32(0)
	goto L11
L11:
	;
	if v103 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(20))), 0, 4)))
	v57 = l3 + v56
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(10))), 0, 2))))
	if v60&int32(8) != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(16))), 0, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v47)), 0, 1))))
	if v49&v42 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v117 = int32(0)
	v118 = v39
	v119 = v34
	goto L8
L15:
	;
	v103 = v99
	v105 = v101
	v107 = v39
	goto L11
L16:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(2))), 0, 1))))
	if v65 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if v60&int32(32) != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v99 = v57 + v65
	v101 = v68
	goto L15
L20:
	;
	goto L21
L21:
	;
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v99 = v57 + v65
	v101 = v70
	goto L15
L22:
	;
	v75 = v30 - int32(2)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	switch v76 - int32(1) {
	case 0:
		goto L30
	case 1:
		goto L29
	case 2:
		goto L28
	case 3:
		goto L27
	default:
		v90 = int32(0)
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(8))), 0, 2))))
	v99 = v57
	v101 = v98
	goto L15
L25:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v93)), 0, 4)))
	v99 = v95
	v101 = v92
	goto L15
L26:
	;
	v92 = v90
	goto L25
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v90 = v89
	goto L26
L28:
	;
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(2))), 0, 1))))
	v92 = v82 | v85<<(uint(int32(16))%32)
	goto L25
L29:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v92 = v81
	goto L25
L30:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v92 = v80
	goto L25
L31:
	;
	v117 = int32(0)
	v118 = v107
	v119 = v105
	goto L8
L32:
	;
	goto L33
L33:
	;
	v111 = F_ft_parse(m, l0, v103, v105, v26, l4, l5)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if v111 == int32(0) {
		v117 = v103
		v118 = v107
		v119 = v105
		goto L8
	} else {
		goto L35
	}
L35:
	;
	return int32(1)
L36:
	;
	goto L7
}
func F__mi_read_rnd_pack_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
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
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	v12 = m.G0
	v14 = v12 - int32(80)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
	if base.Ui64(v17) <= base.Ui64(l2) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v14 + int32(80)
	return v291
L2:
	;
	v277 = m.G1
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(368))), 0, 4)))
	goto L58
L3:
	;
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v25&int32(2) != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(137)
	goto L2
L7:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v150&int32(2) != 0 {
		goto L40
	} else {
		goto L41
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 440, 4)))
	v36 = F__mi_read_cache(m, l0+int32(376), v14+int32(8), l2, v33, base.B2i32(l3 != int32(0)))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v142 = F__mi_pack_get_block_info(m, l0, l0+int32(68), v14+int32(8), l0+int32(180), v141, l2)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L11
	} else {
		goto L37
	}
L11:
	;
	return int32(0)
L12:
	;
	if v36 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 444, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 1))))
	if base.Ui32(v42) <= base.Ui32(int32(253)) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v78
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 312, 4)))
	if v82 != 0 {
		goto L24
	} else {
		goto L25
	}
L15:
	;
	v47 = int32(1)
	v78 = v42
	v79 = v14 + int32(8) | v47
	v80 = v47
	goto L14
L16:
	;
	goto L17
L17:
	;
	if v42 == int32(254) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v54 = int32(3)
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9, 2))))
	v78 = v56
	v79 = v14 + int32(8) | v54
	v80 = v54
	goto L14
L19:
	;
	goto L20
L20:
	;
	if v41&int32(255) == int32(1) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v64 = int32(4)
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9, 2))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
	v78 = v66 | v67<<(uint(int32(16))%32)
	v79 = v14 + int32(8) | v64
	v80 = v64
	goto L14
L22:
	;
	goto L23
L23:
	;
	v74 = int32(5)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9, 4)))
	v78 = v76
	v79 = v14 + int32(8) | v74
	v80 = v74
	goto L14
L24:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8)|v80)), 0, 1))))
	if base.Ui32(v89) <= base.Ui32(int32(253)) {
		v110 = v89
		v111 = int32(1)
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v131 = v80
	goto L26
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 8))) = l2 + base.I64_extend_i32_u(v131)
	goto L7
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v110
	v114 = F_mi_alloc_rec_buff(m, l0, v110+v78, l0+int32(180))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L11
	} else {
		goto L35
	}
L28:
	;
	if v89 == int32(254) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 2))))
	v110 = v94
	v111 = int32(3)
	goto L27
L30:
	;
	goto L31
L31:
	;
	if v41&int32(255) == int32(1) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 2))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(3))), 0, 1))))
	v110 = v100 | v103<<(uint(int32(16))%32)
	v111 = int32(4)
	goto L27
L33:
	;
	goto L34
L34:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 4)))
	v110 = v108
	v111 = int32(5)
	goto L27
L35:
	;
	if v114 == int32(0) {
		goto L2
	} else {
		goto L36
	}
L36:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v118
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v122 = v120 + v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v122 + v118
	v131 = v111 + v80
	goto L26
L37:
	;
	if v142 != 0 {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	goto L7
L39:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v172
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = l2
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v175 + base.I64_extend_i32_u(v172)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v179 | int32(130)
	v183 = int32(0)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v184)), 0, 1))) = uint8(v183)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v183
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v195 = v192 + v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v195
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 288, 4)))
	if v199 != 0 {
		goto L48
	} else {
		goto L49
	}
L40:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 8)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v160 = F__mi_read_cache(m, l0+int32(376), v155, v156, v157, base.B2i32(l3 != int32(0)))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L11
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v169 = F_my_read(m, v162, v163+v164, v166-v163, int32(4))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L11
	} else {
		goto L45
	}
L43:
	;
	if v160 != 0 {
		goto L2
	} else {
		goto L44
	}
L44:
	;
	goto L39
L45:
	;
	if v169 != 0 {
		goto L2
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v259 & int32(-3)
	v264 = m.G1
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
	goto L57
L48:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 432, 4)))
	v207 = l1
	v209 = v202
	goto L51
L49:
	;
	v238 = v192
	v240 = v183
	v241 = v195
	goto L50
L50:
	;
	if v238-v240 == v241 {
		v291 = v183
		goto L1
	} else {
		goto L56
	}
L51:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(4))), 0, 2))))
	v220 = v207 + v219
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(16))), 0, 4)))
	m.T0[v223].(func(*base.Module, int32, int32, int32, int32))(m, v209, l0+int32(68), v207, v220)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L11
	} else {
		goto L53
	}
L52:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v229 != 0 {
		goto L47
	} else {
		goto L55
	}
L53:
	;
	v227 = v209 + int32(36)
	if base.Ui32(v227) < base.Ui32(v202+v199*int32(36)) {
		v207 = v220
		v209 = v227
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v238 = v234
	v240 = int32(base.Ui32(v230) >> (uint(int32(3)) % 32))
	v241 = v233
	goto L50
L56:
	;
	goto L47
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4))) = int32(127)
	v291 = int32(127)
	goto L1
L58:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v291 = v281
	goto L1
}
func F__mi_report_crashed(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	v7 = m.G0
	v9 = v7 - int32(1088)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = F___pthread_mutex_lock(m, v11+int32(764))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 452, 4)))
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10312, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = v16
	F__Z15sql_print_errorPKcz(m, int32(8695840), v9+int32(48))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8695880), v9+int32(32))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return
L6:
	;
	goto L1
L7:
	;
	goto L1
L8:
	;
	v36 = v34
	goto L11
L9:
	;
	v62 = v33
	goto L10
L10:
	;
	v65 = F___pthread_mutex_unlock(m, v62+int32(764))
	mBase = m.M
	m.G0 = v9 + int32(1088)
	return
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v41 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v62 = v55
	goto L10
L13:
	;
	v46 = F_thd_get_error_context_description(m, v41, v9-int32(-64), int32(1024), int32(0))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	v49 = int32(8645099)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v49
	F__Z15sql_print_errorPKcz(m, int32(8519065), v9)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L17
	}
L16:
	;
	v49 = v46
	goto L15
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v54 != 0 {
		v36 = v54
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L12
}
func F__mi_seq_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	v10 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(1232)
	m.G0 = v16
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v25 = v18 + (l2 + v19<<(uint(int32(8))%32)&int32(32512))
	if v19 < v10 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 300, 4)))
	v30 = v29
	goto L3
L2:
	;
	v30 = v10
	goto L3
L3:
	;
	v33 = l2 + v30 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v33
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v35)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1228, 4))) = v33
	if base.Ui32(v25) <= base.Ui32(v33) {
		v96 = v19
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v16 + int32(1232)
	return v112
L5:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1228, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))) = uint8(base.B2i32(v99 == v25))
	v112 = v96
	goto L4
L6:
	;
	goto L7
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v30, v16+int32(1228), v16)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v76 != 0 {
		v96 = v76
		goto L5
	} else {
		goto L26
	}
L9:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v76 = F_ha_key_cmp(m, v73, v16, l3, l4, l5, v16+int32(1220))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L10
	} else {
		goto L18
	}
L10:
	;
	return int32(0)
L11:
	;
	if v55 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1228, 4)))
	if base.Ui32(v59) <= base.Ui32(v25) {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 464, 4)))
	F_mi_report_error(m, int32(126), v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v66 = m.G1
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(368))), 0, 4)))
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(126)
	v112 = int32(2147483647)
	goto L4
L18:
	;
	if v76 < int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v55 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	goto L8
L22:
	;
	base.MemoryCopy(m, l7, v16, v55)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v81
	if base.Ui32(v81) < base.Ui32(v25) {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	v96 = v76
	goto L5
L26:
	;
	if v55 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	base.MemoryCopy(m, l7, v16, v55)
	goto L29
L28:
	;
	goto L29
L29:
	;
	v96 = int32(0)
	goto L5
}
func F__mi_store_static_key(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		base.MemoryCopy(m, l1, v5, v4)
	} else {
	}
	return
}
func F__mi_update_blob_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 272, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 312, 4)))
	if v12 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v19 = v15
		v22 = v4
		v23 = v12 * int32(12)
		for {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v26 = l2 + v25
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(4))), 0, 4)))
			switch v30 - int32(1) {
			case 0:
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
				v43 = v33
			case 1:
				v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
				v43 = v34
			case 2:
				v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(2))), 0, 1))))
				v43 = v35 | v38<<(uint(int32(16))%32)
			case 3:
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v43 = v42
			default:
				v43 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(8))), 0, 4))) = v43
			v47 = int32(12)
			v49 = v43 + v22
			v51 = v23 - v47
			if v51 != 0 {
				v19 = v19 + v47
				v22 = v49
				v23 = v51
				continue
			} else {
				break
			}
			break
		}
		v58 = v49
	} else {
		v58 = v4
	}
	v65 = F_my_malloc(m, v58+v11+int32(92), int32(0))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		return int32(0)
	} else {
		if v65 == int32(0) {
			v71 = m.G1
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(128)
			return int32(-1)
		} else {
			v80 = v65 + int32(24)
			v81 = F__mi_rec_pack(m, l0, v80, l2)
			mBase = m.M
			v82 = F_update_dynamic_record_1(m, l0, l1, v80, v81)
			mBase = m.M
			v83 = m.ExcPending
			if v83 != 0 {
				return int32(0)
			} else {
				F_my_free(m, v65)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					return int32(0)
				} else {
					return v82
				}
			}
		}
	}
}
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 8)))
	if base.Ui64(l2) < base.Ui64(v9) {
		v24 = m.G1
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(28)
		return int32(-1)
	} else {
		if l2&int64(1023) != int64(0) {
			v24 = m.G1
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(28)
			return int32(-1)
		} else {
			v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
			v17 = l2 + base.I64_extend_i32_u(v15)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8)))
			if base.Ui64(v17) <= base.Ui64(v19) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 472, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
				if base.Ui32(v15) < base.Ui32(int32(8193)) {
					v50 = v15
				} else {
					if v17 == v19 {
						v50 = v15
					} else {
						v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
						v50 = (v39 | v40<<(uint(int32(8))%32)&int32(32512) + int32(4095)) & int32(61440)
					}
				}
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
				if v51 == int32(2) {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 643, 1))))
					v58 = base.B2i32(v54 != int32(0))
				} else {
					v58 = int32(1)
				}
				v59 = F_key_cache_write(m, v32, v33, v8+int32(480), l2, l3, v50, v15, v58)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return int32(0)
				} else {
					return v59
				}
			} else {
				v24 = m.G1
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(28)
				return int32(-1)
			}
		}
	}
}
func F_mi_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(100808)
	v10, v10__h = base.Simd_p_v128_load64_zero(m, l0, v9)
	__sv1, __sv1__h = base.Simd_p_v128_or(v10, v10__h, 0x100000004, 0x0)
	base.Simd_p_v128_store64_lane(m, l0, v9, v4, __sv1, __sv1__h)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2812, 1))))
	if v16&int32(32) == v4 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
		F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m, l0, int32(15999952), l1, l2)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			m.G0 = v7 + int32(16)
			return
		}
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F_mi_keyseg_write(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v10)
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1, 1))) = uint8(v12)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v14)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 22, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3, 1))) = uint8(v16)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 23, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 5, 1))) = uint8(v18)
	v20 = int32(8)
	v21 = int32(base.Ui32(v12) >> (uint(v20) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v21)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v28 = v23<<(uint(v20)%32) | int32(base.Ui32(v23)>>(uint(v20)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 2))) = uint16(v28)
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 2))))
	v35 = v30<<(uint(v20)%32) | int32(base.Ui32(v30)>>(uint(v20)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 2))) = uint16(v35)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 4))) = int32(base.Ui32((v37^base.I32_rotr(v37, int32(16)))&int32(-16711936))>>(uint(v20)%32)) ^ base.I32_rotr(v37, v20)
	if v14 != 0 {
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v51 = v49
	} else {
		v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))))
		v51 = v50
	}
	v57 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 4))) = int32(base.Ui32((base.I32_rotr(v51, int32(16))^v51)&int32(-16711936))>>(uint(v57)%32)) ^ base.I32_rotr(v51, v57)
	v65 = F_my_write(m, l0, v8, int32(18), int32(4))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(32)
		return base.B2i32(v65 != int32(0))
	}
}
func F_mi_lock_database(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v318 int64
	_ = v318
	var v319 int64
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561, v561__h uint64
	_, _ = v561, v561__h
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594, v594__h uint64
	_, _ = v594, v594__h
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 562, 1))))
	if v9&int32(1) != 0 {
		v681 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v681
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v12 == l1 {
		v681 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l1 == int32(-1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	v17 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4))) = v16 + v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 620, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 620, 4))) = v20 + v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = int32(-1)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 452, 4)))
	v29 = l0 + int32(148)
	if v27 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))))
	if v47 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 452, 4))) = v29
	return int32(0)
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v31 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v27
	goto L7
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v29
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v35 = v33
	goto L13
L12:
	;
	v35 = int32(0)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v27
	goto L7
L14:
	;
	v52 = F___pthread_mutex_lock(m, v8+int32(764))
	mBase = m.M
	goto L16
L15:
	;
	goto L16
L16:
	;
	v53 = int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	if v54 < int32(0) {
		v660 = v3
		v661 = v53
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))))
	if v664 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L18:
	;
	switch l1 {
	case 0:
		goto L20
	case 1:
		goto L19
	case 2:
		goto L21
	default:
		v660 = v3
		v661 = v53
		goto L17
	}
L19:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v588 != 0 {
		goto L190
	} else {
		goto L191
	}
L20:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v521 == int32(1) {
		goto L169
	} else {
		goto L170
	}
L21:
	;
	F_ftparser_call_deinitializer(m, l0)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v61 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 620, 4)))
	v185 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 620, 4))) = v184 - v185
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v188 != v185 {
		v212 = v3
		goto L54
	} else {
		goto L55
	}
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4)))
	v66 = v64 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4))) = v66
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))) = uint8(v68)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v70 + int32(24)
	v181 = v66
	goto L24
L26:
	;
	goto L27
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	v76 = v74 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4))) = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v79 == l0+int32(8) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v181 = v76
	goto L24
L29:
	;
	v85 = F___pthread_mutex_lock(m, v78+int32(660))
	mBase = m.M
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v79 == v86 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v147 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))) = uint8(v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v78 + int32(24)
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v152&int32(16) != 0 {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 8))) = v89
	base.Simd_p_fx92(m, v86, v88)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 544, 4)))
	m.T0[v105].(func(*base.Module, int32))(m, v103)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L22
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))) = uint8(v109)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v111 + int32(24)
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v115&int32(16) != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	v120 = F_end_io_cache(m, l0+int32(376))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L22
	} else {
		goto L39
	}
L37:
	;
	v143 = v111
	goto L38
L38:
	;
	v146 = F___pthread_mutex_unlock(m, v143+int32(660))
	mBase = m.M
	goto L28
L39:
	;
	if v120 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 464, 4)))
	F_mi_report_error(m, int32(126), v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L22
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v137 & int32(-17)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v143 = v141
	goto L38
L43:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 200, 1))))
	v130 = v128 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 200, 1))) = uint8(v130)
	F__mi_report_crashed(m, l0, int32(8706860), int32(354))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L22
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v157 = F_end_io_cache(m, l0+int32(376))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L22
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	goto L28
L48:
	;
	if v157 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 464, 4)))
	F_mi_report_error(m, int32(126), v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L22
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v174 & int32(-17)
	goto L47
L52:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 200, 1))))
	v167 = v165 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 200, 1))) = uint8(v167)
	F__mi_report_crashed(m, l0, int32(8706860), int32(354))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L22
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v213&int32(18) == int32(0) {
		v234 = v212
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	if v191 != 0 {
		v212 = v3
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 643, 1))))
	if v192 != 0 {
		v212 = v3
		goto L54
	} else {
		goto L57
	}
L57:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 472, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v198 = F_flush_key_blocks(m, v193, v194, v8+int32(480), int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L22
	} else {
		goto L58
	}
L58:
	;
	if v198 == int32(0) {
		v212 = v3
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v202 = m.G1
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(368))), 0, 4)))
	goto L60
L60:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 464, 4)))
	F_mi_report_error(m, int32(126), v209)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L22
	} else {
		goto L61
	}
L61:
	;
	v212 = v206
	goto L54
L62:
	;
	if v181 != 0 {
		v494 = v234
		v497 = v234
		goto L68
	} else {
		goto L69
	}
L63:
	;
	v220 = F_end_io_cache(m, l0+int32(376))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L22
	} else {
		goto L64
	}
L64:
	;
	if v220 == int32(0) {
		v234 = v212
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v224 = m.G1
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(368))), 0, 4)))
	goto L66
L66:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 464, 4)))
	F_mi_report_error(m, int32(126), v231)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L22
	} else {
		goto L67
	}
L67:
	;
	v234 = v228
	goto L62
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = int32(2)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v500 & int32(-19)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 452, 4)))
	v507 = l0 + int32(148)
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 4, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	if v512 != 0 {
		goto L163
	} else {
		goto L164
	}
L69:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 639, 1))))
	if v235 == int32(0) {
		v483 = v234
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v486 == int32(-1) {
		v494 = v483
		v497 = v483
		goto L68
	} else {
		goto L157
	}
L71:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	if v238 != 0 {
		v483 = v234
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 64, 8)))
	v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 796, 4))))
	if v240 == v241 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v418
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v421
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v421
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	v425 = int32(1)
	v426 = v424 + v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = v426
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v432 = F_mi_state_info_write(m, v430, v8, v425)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L22
	} else {
		goto L132
	}
L74:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 800, 4)))
	if base.Ui32(v243) < base.Ui32(int32(1001)) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 644, 1))))
	if v246 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v248 = v239 + int32(804)
	v251 = F___pthread_rwlock_trywrlock(m, v248)
	mBase = m.M
	if v251 != int32(10) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v319 = v240
	goto L78
L78:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 468, 4)))
	if v321 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L79:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 64, 8)))
	v319 = v318
	goto L78
L80:
	;
	goto L79
L81:
	;
	v256 = int32(-100)
	goto L82
L82:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v258 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v271 = F___pthread_rwlock_trywrlock(m, v248)
	mBase = m.M
	if v271 != int32(10) {
		goto L80
	} else {
		goto L90
	}
L84:
	;
	goto L83
L85:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	if v261 != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v262 = base.AtomicFence(m)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v263 == int32(0) {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	if v266 != 0 {
		goto L84
	} else {
		goto L88
	}
L88:
	;
	v267 = base.AtomicFence(m)
	v269 = v256 + int32(2)
	if v269 != 0 {
		v256 = v269
		goto L82
	} else {
		goto L89
	}
L89:
	;
	goto L84
L90:
	;
	goto L91
L91:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v277 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	goto L80
L93:
	;
	v311 = F___pthread_rwlock_trywrlock(m, v248)
	mBase = m.M
	if v311 == int32(10) {
		goto L91
	} else {
		goto L103
	}
L94:
	;
	goto L95
L95:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	v287 = base.AtomicRmwCmpxchg32(m, v248, int32(4), v283, v283+int32(1))
	if v283 != v287 {
		goto L95
	} else {
		goto L97
	}
L96:
	;
	v290 = v277 | int32(-2147483648)
	v292 = base.AtomicRmwCmpxchg32(m, v248, int32(0), v277, v290)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v294 = F___timedwait(m, v248, v290)
	mBase = m.M
	goto L98
L97:
	;
	goto L96
L98:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	v302 = base.AtomicRmwCmpxchg32(m, v248, int32(4), v298, v298-int32(1))
	if v298 != v302 {
		goto L98
	} else {
		goto L100
	}
L99:
	;
	if v294 == int32(0) {
		goto L93
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	if v294 != int32(27) {
		goto L80
	} else {
		goto L102
	}
L102:
	;
	goto L93
L103:
	;
	goto L92
L104:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v375 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 800, 4))) = v375
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 644, 1))))
	if v378 == v375 {
		goto L73
	} else {
		goto L118
	}
L105:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 796, 4)))
	v325 = F___wrap_munmap(m, v321, v324)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L22
	} else {
		goto L106
	}
L106:
	;
	if v325 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 532, 4))) = int32(808)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 536, 4))) = int32(809)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v336 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 468, 4))) = v336
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 796, 4))) = v336
	goto L109
L108:
	;
	goto L109
L109:
	;
	if base.Ui64(v319-int64(4294967296)) < base.Ui64(int64(-4294967295)) {
		goto L104
	} else {
		goto L110
	}
L110:
	;
	v345 = base.I32_wrap_i64(v319)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 600, 4)))
	if v349 == int32(67108864) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v352 = int32(1)
	goto L113
L112:
	;
	v352 = int32(3)
	goto L113
L113:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v355 = F___wrap_mmap(m, v345, v352, int32(16385), v354)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L22
	} else {
		goto L114
	}
L114:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 468, 4))) = v355
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 468, 4)))
	if v360 == int32(-1) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 468, 4))) = int32(0)
	goto L104
L116:
	;
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 796, 4))) = v345
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 532, 4))) = int32(806)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 536, 4))) = int32(807)
	goto L104
L118:
	;
	v382 = v377 + int32(804)
	goto L120
L119:
	;
	goto L73
L120:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	v394 = int32(1)
	v398 = v393 & int32(2147483647)
	if v398 != v394 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v405 != 0 {
		goto L129
	} else {
		goto L130
	}
L122:
	;
	v401 = v393 - v394
	goto L124
L123:
	;
	v401 = int32(0)
	goto L124
L124:
	;
	if v398 != int32(2147483647) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v405 = v401
	goto L127
L126:
	;
	v405 = int32(0)
	goto L127
L127:
	;
	v407 = base.AtomicRmwCmpxchg32(m, v382, int32(0), v393, v405)
	if v407 != v393 {
		goto L120
	} else {
		goto L128
	}
L128:
	;
	goto L121
L129:
	;
	goto L119
L130:
	;
	v409 = int32(0)
	if base.B2i32(v392 == v409)&base.B2i32(v409 <= v393) != 0 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	F___wasilibc_futex_wake_wasix(m, v382, v398)
	mBase = m.M
	goto L129
L132:
	;
	if v432 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v434 = m.G1
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+int32(368))), 0, 4)))
	goto L136
L134:
	;
	v439 = v234
	goto L135
L135:
	;
	v440 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 639, 1))) = uint8(v440)
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997464, 0, 1))))
	if v443 != 0 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v439 = v438
	goto L135
L137:
	;
	if v473 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L138:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 468, 4)))
	if v444 != 0 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	goto L140
L140:
	;
	v470 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 641, 1))) = uint8(v470)
	v473 = v439
	goto L137
L141:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 796, 4)))
	v447 = F_my_msync(m, v445, v444, v446)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L22
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v451 = F_my_sync(m, v449, int32(0))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L22
	} else {
		goto L145
	}
L144:
	;
	goto L143
L145:
	;
	if v451 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v453 = m.G1
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+int32(368))), 0, 4)))
	goto L149
L147:
	;
	v458 = v439
	goto L148
L148:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v461 = F_my_sync(m, v459, int32(0))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L22
	} else {
		goto L150
	}
L149:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	v458 = v457
	goto L148
L150:
	;
	if v461 == int32(0) {
		v473 = v458
		goto L137
	} else {
		goto L151
	}
L151:
	;
	v465 = m.G1
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465+int32(368))), 0, 4)))
	goto L152
L152:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v473 = v469
	goto L137
L153:
	;
	v483 = int32(0)
	goto L70
L154:
	;
	goto L155
L155:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 464, 4)))
	F_mi_report_error(m, int32(126), v479)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L22
	} else {
		goto L156
	}
L156:
	;
	v483 = v473
	goto L70
L157:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4)))
	if v489 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v494 = v483
	v497 = v483
	goto L68
L159:
	;
	goto L160
L160:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	if v491 != 0 {
		v494 = v483
		v497 = v483
		goto L68
	} else {
		goto L161
	}
L161:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v494 = v483
	v497 = v483
	goto L68
L162:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 452, 4))) = v514
	v660 = v494
	v661 = base.B2i32(v497 == int32(0))
	goto L17
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 4, 4))) = v511
	v514 = v505
	goto L165
L164:
	;
	v514 = v511
	goto L165
L165:
	;
	if v511 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))) = v515
	goto L168
L167:
	;
	goto L168
L168:
	;
	goto L162
L169:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	if v524 == int32(1) {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	goto L171
L171:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4)))
	if v539 != 0 {
		goto L175
	} else {
		goto L176
	}
L172:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	v528 = v527
	goto L174
L173:
	;
	v528 = v524
	goto L174
L174:
	;
	v529 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4))) = v528 - v529
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4))) = v532 + v529
	v536 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v536
	v660 = v536
	v661 = v53
	goto L17
L175:
	;
	v558 = F__mi_test_if_changed(m, l0)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L22
	} else {
		goto L182
	}
L176:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	if v540 != 0 {
		goto L175
	} else {
		goto L177
	}
L177:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v543 = F_mi_state_info_read_dsk(m, v542, v8)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L22
	} else {
		goto L178
	}
L178:
	;
	if v543 == int32(0) {
		goto L175
	} else {
		goto L179
	}
L179:
	;
	v547 = m.G1
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+int32(368))), 0, 4)))
	goto L180
L180:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v553 = m.G1
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553+int32(368))), 0, 4)))
	goto L181
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4))) = v551
	v660 = v551
	v661 = v53
	goto L17
L182:
	;
	v560 = int32(616)
	v561, v561__h = base.Simd_p_v128_load64_zero(m, v8, v560)
	v565 = int32(0)
	__sv1, __sv1__h = base.Simd_p_i32x4_add(v561, v561__h, 0x100000001, 0x100000001)
	base.Simd_p_v128_store64_lane(m, v8, v560, v565, __sv1, __sv1__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v565
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 452, 4)))
	v572 = l0 + int32(148)
	if v570 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 452, 4))) = v572
	v660 = v3
	v661 = v53
	goto L17
L184:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
	if v574 != 0 {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 4, 4))) = v570
	goto L183
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 4, 4))) = v572
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
	v578 = v576
	goto L189
L188:
	;
	v578 = int32(0)
	goto L189
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4))) = v572
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 4, 4))) = v570
	goto L183
L190:
	;
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 562, 1))))
	if v602&int32(1) != 0 {
		goto L193
	} else {
		goto L194
	}
L191:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4)))
	if v589 != int32(1) {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v593 = int32(612)
	v594, v594__h = base.Simd_p_v128_load64_zero(m, v8, v593)
	v598 = int32(0)
	__sv2, __sv2__h = base.Simd_p_i32x4_add(v594, v594__h, 0xffffffff00000001, 0x0)
	base.Simd_p_v128_store64_lane(m, v8, v593, v598, __sv2, __sv2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = int32(1)
	v660 = v3
	v661 = v53
	goto L17
L193:
	;
	v625 = F__mi_test_if_changed(m, l0)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L22
	} else {
		goto L201
	}
L194:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	if v605 != 0 {
		goto L193
	} else {
		goto L195
	}
L195:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 616, 4)))
	if v607 != 0 {
		goto L193
	} else {
		goto L196
	}
L196:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v609 = F_mi_state_info_read_dsk(m, v608, v8)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L22
	} else {
		goto L197
	}
L197:
	;
	if v609 == int32(0) {
		goto L193
	} else {
		goto L198
	}
L198:
	;
	v613 = m.G1
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613+int32(368))), 0, 4)))
	goto L199
L199:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v620 = m.G1
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620+int32(368))), 0, 4)))
	goto L200
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4))) = v617
	v660 = v617
	v661 = v53
	goto L17
L201:
	;
	v627 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v627
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v630
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 612, 4))) = v632 + v627
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 620, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 620, 4))) = v636 + v627
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 452, 4)))
	v643 = l0 + int32(148)
	if v641 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 452, 4))) = v643
	v660 = v3
	v661 = v53
	goto L17
L203:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4)))
	if v645 != 0 {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 4, 4))) = v641
	goto L202
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4))) = v643
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4)))
	v649 = v647
	goto L208
L207:
	;
	v649 = int32(0)
	goto L208
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4))) = v643
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 4, 4))) = v641
	goto L202
L209:
	;
	v669 = F___pthread_mutex_unlock(m, v8+int32(764))
	mBase = m.M
	goto L211
L210:
	;
	goto L211
L211:
	;
	if v661 != 0 {
		v681 = v660
		goto L1
	} else {
		goto L212
	}
L212:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 200, 1))))
	v673 = v671 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 200, 1))) = uint8(v673)
	F__mi_report_crashed(m, l0, int32(8706860), int32(268))
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L22
	} else {
		goto L213
	}
L213:
	;
	v681 = v660
	goto L1
}
func F_mi_state_info_read_dsk(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	v12 = v6 - (v7+int32(15))&int32(-16)
	m.G0 = v12
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997466, 0, 1))))
	if v15 == int32(0) {
		v20 = F_my_pread(m, l0, v12, v7, int64(0), int32(4))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				m.G0 = v6
				return int32(1)
			} else {
				v27 = F_mi_state_info_read(m, v12, l1)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v6
					return int32(0)
				}
			}
		}
	} else {
		m.G0 = v6
		return int32(0)
	}
}
