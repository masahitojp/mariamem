package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_uf_constant_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v5 = l3 - l2
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		base.MemoryCopy(m, l2, v7, v5)
	} else {
	}
	return
}
func F_uf_endspace_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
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
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v315 int32
	_ = v315
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v13) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v63 = v62 + l2
	if base.Ui32(l3) < base.Ui32(v63) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v15 = v12 - v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17<<(uint(int32(2))%32))), 15994240, 4)))
	v62 = v20 & int32(base.Ui32(v11)>>(uint(v15)%32))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32))), 15994240, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v27) <= base.Ui32(v26) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v47
	v50 = v13 - v12
	v51 = int32(32) - v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v51
	v62 = v11&v25<<(uint(v50)%32) | int32(base.Ui32(v47)>>(uint(v51)%32))
	goto L1
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v47 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v26 + int32(4)
	v41 = int32(8)
	v47 = int32(base.Ui32((v32^base.I32_rotr(v32, int32(16)))&int32(-16711936))>>(uint(v41)%32)) ^ base.I32_rotr(v32, v41)
	goto L5
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	return
L10:
	;
	goto L11
L11:
	;
	v68 = int32(0) - v62
	if l3 != v63 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v80 = int32(-1)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v89 = l2
	v91 = v86
	goto L16
L13:
	;
	goto L14
L14:
	;
	if v62 != 0 {
		goto L46
	} else {
		goto L47
	}
L15:
	;
	goto L14
L16:
	;
	if base.Ui32(v82) <= base.Ui32(v91) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v305
	goto L15
L18:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v134 = v129 - v82
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(base.Ui32(v131)>>(uint(v134)%32))&(v80<<(uint(v82)%32)^v80)<<(uint(int32(1))%32))), 0, 2))))
	v141 = base.I32_extend16_s(v140)
	if v141 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v129 = v91
	v131 = v101
	goto L18
L20:
	;
	goto L21
L21:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v103+int32(1)) < base.Ui32(v102) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L15
L23:
	;
	goto L24
L24:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v102 + int32(3)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v116 = int32(24)
	v124 = v110 | v115<<(uint(v116)%32) | v111<<(uint(int32(8))%32) | v109<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v124
	v129 = v91 + v116
	v131 = v124
	goto L18
L25:
	;
	v315 = v89 + int32(1)
	if v315 != l3+v68 {
		v89 = v315
		v91 = v305
		goto L16
	} else {
		goto L45
	}
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v141)
	v305 = v129 - int32(base.Ui32(v140)>>(uint(int32(8))%32))&int32(31)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v153 = v133 + v140<<(uint(int32(1))%32)
	v160 = v131
	v161 = v134
	goto L30
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v296)
	v305 = v299
	goto L25
L30:
	;
	if base.Ui32(int32(7)) < base.Ui32(v161) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v296 = v290
	v299 = v196
	goto L29
L32:
	;
	v190 = v160
	v192 = v161
	goto L34
L33:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 2, 1))))
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v168 + int32(3)
	v175 = int32(24)
	v183 = v170 | v160<<(uint(v175)%32) | v171<<(uint(int32(8))%32) | v169<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v183
	v190 = v183
	v192 = v161 | v175
	goto L34
L34:
	;
	v196 = v192 - int32(8)
	v197 = int32(base.Ui32(v190) >> (uint(v196) % 32))
	v202 = v153 + int32(base.Ui32(v197)>>(uint(int32(6))%32))&int32(2)
	v203 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))))
	if v203 < int32(0) {
		v296 = v203
		v299 = v192 - int32(1)
		goto L29
	} else {
		goto L35
	}
L35:
	;
	v206 = int32(2)
	v215 = v202 + v203<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(int32(5))%32))&v206
	v216 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))))
	if v216 < int32(0) {
		v296 = v216
		v299 = v192 - v206
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v228 = v215 + v216<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(int32(4))%32))&int32(2)
	v229 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 2))))
	if v229 < int32(0) {
		v296 = v229
		v299 = v192 - int32(3)
		goto L29
	} else {
		goto L37
	}
L37:
	;
	v241 = v228 + v229<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(int32(3))%32))&int32(2)
	v242 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 2))))
	if v242 < int32(0) {
		v296 = v242
		v299 = v192 - int32(4)
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v250 = int32(2)
	v254 = v241 + v242<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(v250)%32))&v250
	v255 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 2))))
	if v255 < int32(0) {
		v296 = v255
		v299 = v192 - int32(5)
		goto L29
	} else {
		goto L39
	}
L39:
	;
	v260 = int32(1)
	v267 = v254 + v255<<(uint(v260)%32) + int32(base.Ui32(v197)>>(uint(v260)%32))&int32(2)
	v268 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 2))))
	if v268 < int32(0) {
		v296 = v268
		v299 = v192 - int32(6)
		goto L29
	} else {
		goto L40
	}
L40:
	;
	v278 = v267 + v268<<(uint(int32(1))%32) + v197&int32(2)
	v279 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 2))))
	if v279 < int32(0) {
		v296 = v279
		v299 = v192 - int32(7)
		goto L29
	} else {
		goto L41
	}
L41:
	;
	v282 = int32(1)
	v289 = v278 + v279<<(uint(v282)%32) + v197<<(uint(v282)%32)&int32(2)
	v290 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 2))))
	if int32(0) <= v290 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v153 = v289 + v290<<(uint(int32(1))%32)
	v160 = v190
	v161 = v196
	goto L30
L43:
	;
	goto L44
L44:
	;
	goto L31
L45:
	;
	goto L17
L46:
	;
	base.MemoryFill(m, l3+v68, int32(32), v62)
	goto L48
L47:
	;
	goto L48
L48:
	;
	return
}
func F_uf_intervall_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v16 = v14
	v21 = v12
	for {
		if v21 != 0 {
			v27 = int32(1)
			v28 = v21 - v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if int32(base.Ui32(v30)>>(uint(v28)%32))&v27 != 0 {
				v65 = v28
				v72 = v16 + int32(2)
				v74 = v65
			} else {
				v72 = v16
				v74 = v28
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v35) <= base.Ui32(v34) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
				v72 = v16
				v74 = int32(31)
			} else {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 3, 1))))
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 1))))
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))))
				v46 = int32(31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v34 + int32(4)
				v53 = v42 << (uint(int32(24)) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v53 | (v43 | v44<<(uint(int32(8))%32) | v45<<(uint(int32(16))%32))
				if int32(0) <= v53 {
					v72 = v16
					v74 = v46
				} else {
					v65 = v46
					v72 = v16 + int32(2)
					v74 = v65
				}
			}
		}
		v79 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))))
		v81 = v79 & int32(65535)
		if int32(0) <= v79 {
			v16 = v72 + v81<<(uint(int32(1))%32)
			v21 = v74
			continue
		} else {
			break
		}
		break
	}
	v87 = l3 - l2
	if v87 != 0 {
		base.MemoryCopy(m, l2, v15+v81&int32(32767)*v87, v87)
	} else {
	}
	return
}
func F_uf_space_normal_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v269 int32
	_ = v269
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v311 int32
	_ = v311
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v328 = int32(-1)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v337 = l2
	v339 = v334
	goto L46
L2:
	;
	v311 = l3 - l2
	if v311 != 0 {
		goto L42
	} else {
		goto L43
	}
L3:
	;
	v11 = int32(1)
	v12 = v10 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v14)>>(uint(v12)%32))&v11 != 0 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v34 = int32(-1)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v43 = l2
	v45 = v40
	goto L11
L8:
	;
	goto L9
L9:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v18 + int32(4)
	v295 = v285 << (uint(int32(24)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v295 | (v286 | v287<<(uint(int32(8))%32) | v288<<(uint(int32(16))%32))
	if int32(0) <= v295 {
		goto L1
	} else {
		goto L41
	}
L10:
	;
	return
L11:
	;
	if base.Ui32(v36) <= base.Ui32(v45) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v259
	goto L10
L13:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v88 = v83 - v36
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(base.Ui32(v85)>>(uint(v88)%32))&(v34<<(uint(v36)%32)^v34)<<(uint(int32(1))%32))), 0, 2))))
	v95 = base.I32_extend16_s(v94)
	if v95 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v83 = v45
	v85 = v55
	goto L13
L15:
	;
	goto L16
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v57+int32(1)) < base.Ui32(v56) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L10
L18:
	;
	goto L19
L19:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v56 + int32(3)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v70 = int32(24)
	v78 = v64 | v69<<(uint(v70)%32) | v65<<(uint(int32(8))%32) | v63<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
	v83 = v45 + v70
	v85 = v78
	goto L13
L20:
	;
	v269 = v43 + int32(1)
	if v269 != l3 {
		v43 = v269
		v45 = v259
		goto L11
	} else {
		goto L40
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v95)
	v259 = v83 - int32(base.Ui32(v94)>>(uint(int32(8))%32))&int32(31)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v107 = v87 + v94<<(uint(int32(1))%32)
	v114 = v85
	v115 = v88
	goto L25
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v250)
	v259 = v253
	goto L20
L25:
	;
	if base.Ui32(int32(7)) < base.Ui32(v115) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v250 = v244
	v253 = v150
	goto L24
L27:
	;
	v144 = v114
	v146 = v115
	goto L29
L28:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v122 + int32(3)
	v129 = int32(24)
	v137 = v124 | v114<<(uint(v129)%32) | v125<<(uint(int32(8))%32) | v123<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v137
	v144 = v137
	v146 = v115 | v129
	goto L29
L29:
	;
	v150 = v146 - int32(8)
	v151 = int32(base.Ui32(v144) >> (uint(v150) % 32))
	v156 = v107 + int32(base.Ui32(v151)>>(uint(int32(6))%32))&int32(2)
	v157 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 2))))
	if v157 < int32(0) {
		v250 = v157
		v253 = v146 - int32(1)
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v160 = int32(2)
	v169 = v156 + v157<<(uint(int32(1))%32) + int32(base.Ui32(v151)>>(uint(int32(5))%32))&v160
	v170 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 2))))
	if v170 < int32(0) {
		v250 = v170
		v253 = v146 - v160
		goto L24
	} else {
		goto L31
	}
L31:
	;
	v182 = v169 + v170<<(uint(int32(1))%32) + int32(base.Ui32(v151)>>(uint(int32(4))%32))&int32(2)
	v183 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 2))))
	if v183 < int32(0) {
		v250 = v183
		v253 = v146 - int32(3)
		goto L24
	} else {
		goto L32
	}
L32:
	;
	v195 = v182 + v183<<(uint(int32(1))%32) + int32(base.Ui32(v151)>>(uint(int32(3))%32))&int32(2)
	v196 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))))
	if v196 < int32(0) {
		v250 = v196
		v253 = v146 - int32(4)
		goto L24
	} else {
		goto L33
	}
L33:
	;
	v204 = int32(2)
	v208 = v195 + v196<<(uint(int32(1))%32) + int32(base.Ui32(v151)>>(uint(v204)%32))&v204
	v209 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 2))))
	if v209 < int32(0) {
		v250 = v209
		v253 = v146 - int32(5)
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v214 = int32(1)
	v221 = v208 + v209<<(uint(v214)%32) + int32(base.Ui32(v151)>>(uint(v214)%32))&int32(2)
	v222 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 2))))
	if v222 < int32(0) {
		v250 = v222
		v253 = v146 - int32(6)
		goto L24
	} else {
		goto L35
	}
L35:
	;
	v232 = v221 + v222<<(uint(int32(1))%32) + v151&int32(2)
	v233 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	if v233 < int32(0) {
		v250 = v233
		v253 = v146 - int32(7)
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v236 = int32(1)
	v243 = v232 + v233<<(uint(v236)%32) + v151<<(uint(v236)%32)&int32(2)
	v244 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 2))))
	if int32(0) <= v244 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v107 = v243 + v244<<(uint(int32(1))%32)
	v114 = v144
	v115 = v150
	goto L25
L38:
	;
	goto L39
L39:
	;
	goto L26
L40:
	;
	goto L12
L41:
	;
	goto L2
L42:
	;
	base.MemoryFill(m, l2, int32(32), v311)
	goto L44
L43:
	;
	goto L44
L44:
	;
	return
L45:
	;
	return
L46:
	;
	if base.Ui32(v330) <= base.Ui32(v339) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v553
	goto L45
L48:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	v382 = v377 - v330
	v388 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(base.Ui32(v379)>>(uint(v382)%32))&(v328<<(uint(v330)%32)^v328)<<(uint(int32(1))%32))), 0, 2))))
	v389 = base.I32_extend16_s(v388)
	if v389 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L49:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v377 = v339
	v379 = v349
	goto L48
L50:
	;
	goto L51
L51:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v351+int32(1)) < base.Ui32(v350) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L45
L53:
	;
	goto L54
L54:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 2, 1))))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v350 + int32(3)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v364 = int32(24)
	v372 = v358 | v363<<(uint(v364)%32) | v359<<(uint(int32(8))%32) | v357<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v372
	v377 = v339 + v364
	v379 = v372
	goto L48
L55:
	;
	v563 = v337 + int32(1)
	if v563 != l3 {
		v337 = v563
		v339 = v553
		goto L46
	} else {
		goto L75
	}
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v389)
	v553 = v377 - int32(base.Ui32(v388)>>(uint(int32(8))%32))&int32(31)
	goto L55
L57:
	;
	goto L58
L58:
	;
	v401 = v381 + v388<<(uint(int32(1))%32)
	v408 = v379
	v409 = v382
	goto L60
L59:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v544)
	v553 = v547
	goto L55
L60:
	;
	if base.Ui32(int32(7)) < base.Ui32(v409) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v544 = v538
	v547 = v444
	goto L59
L62:
	;
	v438 = v408
	v440 = v409
	goto L64
L63:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 2, 1))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v416 + int32(3)
	v423 = int32(24)
	v431 = v418 | v408<<(uint(v423)%32) | v419<<(uint(int32(8))%32) | v417<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v431
	v438 = v431
	v440 = v409 | v423
	goto L64
L64:
	;
	v444 = v440 - int32(8)
	v445 = int32(base.Ui32(v438) >> (uint(v444) % 32))
	v450 = v401 + int32(base.Ui32(v445)>>(uint(int32(6))%32))&int32(2)
	v451 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 2))))
	if v451 < int32(0) {
		v544 = v451
		v547 = v440 - int32(1)
		goto L59
	} else {
		goto L65
	}
L65:
	;
	v454 = int32(2)
	v463 = v450 + v451<<(uint(int32(1))%32) + int32(base.Ui32(v445)>>(uint(int32(5))%32))&v454
	v464 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 2))))
	if v464 < int32(0) {
		v544 = v464
		v547 = v440 - v454
		goto L59
	} else {
		goto L66
	}
L66:
	;
	v476 = v463 + v464<<(uint(int32(1))%32) + int32(base.Ui32(v445)>>(uint(int32(4))%32))&int32(2)
	v477 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 2))))
	if v477 < int32(0) {
		v544 = v477
		v547 = v440 - int32(3)
		goto L59
	} else {
		goto L67
	}
L67:
	;
	v489 = v476 + v477<<(uint(int32(1))%32) + int32(base.Ui32(v445)>>(uint(int32(3))%32))&int32(2)
	v490 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 2))))
	if v490 < int32(0) {
		v544 = v490
		v547 = v440 - int32(4)
		goto L59
	} else {
		goto L68
	}
L68:
	;
	v498 = int32(2)
	v502 = v489 + v490<<(uint(int32(1))%32) + int32(base.Ui32(v445)>>(uint(v498)%32))&v498
	v503 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 2))))
	if v503 < int32(0) {
		v544 = v503
		v547 = v440 - int32(5)
		goto L59
	} else {
		goto L69
	}
L69:
	;
	v508 = int32(1)
	v515 = v502 + v503<<(uint(v508)%32) + int32(base.Ui32(v445)>>(uint(v508)%32))&int32(2)
	v516 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 2))))
	if v516 < int32(0) {
		v544 = v516
		v547 = v440 - int32(6)
		goto L59
	} else {
		goto L70
	}
L70:
	;
	v526 = v515 + v516<<(uint(int32(1))%32) + v445&int32(2)
	v527 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 2))))
	if v527 < int32(0) {
		v544 = v527
		v547 = v440 - int32(7)
		goto L59
	} else {
		goto L71
	}
L71:
	;
	v530 = int32(1)
	v537 = v526 + v527<<(uint(v530)%32) + v445<<(uint(v530)%32)&int32(2)
	v538 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 2))))
	if int32(0) <= v538 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v401 = v537 + v538<<(uint(int32(1))%32)
	v408 = v438
	v409 = v444
	goto L60
L73:
	;
	goto L74
L74:
	;
	goto L61
L75:
	;
	goto L47
}
func F_uf_varchar2_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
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
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v63) <= base.Ui32(v57) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v55 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v55)
	return
L3:
	;
	v11 = int32(1)
	v12 = v10 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v14)>>(uint(v12)%32))&v11 != 0 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v57 = v12
	v58 = v14
	goto L1
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v57 = int32(31)
	v58 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v31 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v18 + int32(4)
	v38 = v27 << (uint(int32(24)) % 32)
	v45 = v38 | (v28 | v29<<(uint(int32(8))%32) | v30<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v45
	if int32(0) <= v38 {
		v57 = v31
		v58 = v45
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L2
L11:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v112)
	v115 = l2 + int32(2)
	v126 = int32(-1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v135 = v115
	v137 = v132
	goto L20
L12:
	;
	v65 = v57 - v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 15994240, 4)))
	v112 = v70 & int32(base.Ui32(v58)>>(uint(v65)%32))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(int32(2))%32))), 15994240, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v77) <= base.Ui32(v76) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v97
	v100 = v63 - v57
	v101 = int32(32) - v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v101
	v112 = v58&v75<<(uint(v100)%32) | int32(base.Ui32(v97)>>(uint(v101)%32))
	goto L11
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v97 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v76 + int32(4)
	v91 = int32(8)
	v97 = int32(base.Ui32((v82^base.I32_rotr(v82, int32(16)))&int32(-16711936))>>(uint(v91)%32)) ^ base.I32_rotr(v82, v91)
	goto L15
L19:
	;
	return
L20:
	;
	if base.Ui32(v128) <= base.Ui32(v137) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v351
	goto L19
L22:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v180 = v175 - v128
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(base.Ui32(v177)>>(uint(v180)%32))&(v126<<(uint(v128)%32)^v126)<<(uint(int32(1))%32))), 0, 2))))
	v187 = base.I32_extend16_s(v186)
	if v187 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v175 = v137
	v177 = v147
	goto L22
L24:
	;
	goto L25
L25:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v149+int32(1)) < base.Ui32(v148) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L19
L27:
	;
	goto L28
L28:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v148 + int32(3)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v162 = int32(24)
	v170 = v156 | v161<<(uint(v162)%32) | v157<<(uint(int32(8))%32) | v155<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
	v175 = v137 + v162
	v177 = v170
	goto L22
L29:
	;
	v361 = v135 + int32(1)
	if v361 != v115+v112 {
		v135 = v361
		v137 = v351
		goto L20
	} else {
		goto L49
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v187)
	v351 = v175 - int32(base.Ui32(v186)>>(uint(int32(8))%32))&int32(31)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v199 = v179 + v186<<(uint(int32(1))%32)
	v206 = v177
	v207 = v180
	goto L34
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v342)
	v351 = v345
	goto L29
L34:
	;
	if base.Ui32(int32(7)) < base.Ui32(v207) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v342 = v336
	v345 = v242
	goto L33
L36:
	;
	v236 = v206
	v238 = v207
	goto L38
L37:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 2, 1))))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v214 + int32(3)
	v221 = int32(24)
	v229 = v216 | v206<<(uint(v221)%32) | v217<<(uint(int32(8))%32) | v215<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v229
	v236 = v229
	v238 = v207 | v221
	goto L38
L38:
	;
	v242 = v238 - int32(8)
	v243 = int32(base.Ui32(v236) >> (uint(v242) % 32))
	v248 = v199 + int32(base.Ui32(v243)>>(uint(int32(6))%32))&int32(2)
	v249 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 2))))
	if v249 < int32(0) {
		v342 = v249
		v345 = v238 - int32(1)
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v252 = int32(2)
	v261 = v248 + v249<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(5))%32))&v252
	v262 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 2))))
	if v262 < int32(0) {
		v342 = v262
		v345 = v238 - v252
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v274 = v261 + v262<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(4))%32))&int32(2)
	v275 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 2))))
	if v275 < int32(0) {
		v342 = v275
		v345 = v238 - int32(3)
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v287 = v274 + v275<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(3))%32))&int32(2)
	v288 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 2))))
	if v288 < int32(0) {
		v342 = v288
		v345 = v238 - int32(4)
		goto L33
	} else {
		goto L42
	}
L42:
	;
	v296 = int32(2)
	v300 = v287 + v288<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(v296)%32))&v296
	v301 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 2))))
	if v301 < int32(0) {
		v342 = v301
		v345 = v238 - int32(5)
		goto L33
	} else {
		goto L43
	}
L43:
	;
	v306 = int32(1)
	v313 = v300 + v301<<(uint(v306)%32) + int32(base.Ui32(v243)>>(uint(v306)%32))&int32(2)
	v314 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 2))))
	if v314 < int32(0) {
		v342 = v314
		v345 = v238 - int32(6)
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v324 = v313 + v314<<(uint(int32(1))%32) + v243&int32(2)
	v325 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 2))))
	if v325 < int32(0) {
		v342 = v325
		v345 = v238 - int32(7)
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v328 = int32(1)
	v335 = v324 + v325<<(uint(v328)%32) + v243<<(uint(v328)%32)&int32(2)
	v336 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if int32(0) <= v336 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v199 = v335 + v336<<(uint(int32(1))%32)
	v206 = v236
	v207 = v242
	goto L34
L47:
	;
	goto L48
L48:
	;
	goto L35
L49:
	;
	goto L21
}
