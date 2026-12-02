package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z16append_unescapedP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))) = uint8(v12)
	v14 = int32(1)
	v17 = F__ZN6String6appendEPKcm(m, l0, v10+v14, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = l1 + int32(1)
	v24 = l2
	goto L6
L4:
	;
	goto L5
L5:
	;
	v141 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v141)
	v146 = F__ZN6String6appendEPKcm(m, l0, v10+int32(15), int32(1))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L35
	}
L6:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(1))), 0, 1))))
	switch v31 {
	case 0:
		goto L16
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41:
		goto L10
	case 10:
		goto L15
	case 13:
		goto L14
	case 39:
		goto L13
	case 42:
		goto L12
	default:
		goto L11
	}
L7:
	;
	goto L5
L8:
	;
	v130 = int32(1)
	v133 = v24 - v130
	if v133 != 0 {
		v23 = v23 + v130
		v24 = v133
		goto L6
	} else {
		goto L34
	}
L9:
	;
	v116 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v116)
	v121 = F__ZN6String6appendEPKcm(m, l0, v10+int32(8), int32(1))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L32
	}
L10:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v31)
	v114 = F__ZN6String6appendEPKcm(m, l0, v10+int32(14), int32(1))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L31
	}
L11:
	;
	if v31 == int32(92) {
		goto L9
	} else {
		goto L30
	}
L12:
	;
	if l3 == int32(0) {
		goto L10
	} else {
		goto L25
	}
L13:
	;
	v74 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 1))) = uint8(v74)
	v79 = F__ZN6String6appendEPKcm(m, l0, v10+int32(10), int32(1))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L23
	}
L14:
	;
	v60 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))) = uint8(v60)
	v65 = F__ZN6String6appendEPKcm(m, l0, v10+int32(6), int32(1))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L21
	}
L15:
	;
	v46 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v46)
	v51 = F__ZN6String6appendEPKcm(m, l0, v10+int32(4), int32(1))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L19
	}
L16:
	;
	v32 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))) = uint8(v32)
	v37 = F__ZN6String6appendEPKcm(m, l0, v10+int32(2), int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v39 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))) = uint8(v39)
	v44 = F__ZN6String6appendEPKcm(m, l0, v10+int32(3), int32(1))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	goto L8
L19:
	;
	v53 = int32(110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 1))) = uint8(v53)
	v58 = F__ZN6String6appendEPKcm(m, l0, v10+int32(5), int32(1))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L8
L21:
	;
	v67 = int32(114)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 7, 1))) = uint8(v67)
	v72 = F__ZN6String6appendEPKcm(m, l0, v10+int32(7), int32(1))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L8
L23:
	;
	v81 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))) = uint8(v81)
	v86 = F__ZN6String6appendEPKcm(m, l0, v10+int32(11), int32(1))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	goto L8
L25:
	;
	if base.Ui32(l1+l2) <= base.Ui32(v23) {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v91 != int32(47) {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	v94 = int32(42)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v94)
	v99 = F__ZN6String6appendEPKcm(m, l0, v10+int32(12), int32(1))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v101 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 13, 1))) = uint8(v101)
	v106 = F__ZN6String6appendEPKcm(m, l0, v10+int32(13), int32(1))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	goto L8
L30:
	;
	goto L10
L31:
	;
	goto L8
L32:
	;
	v123 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 9, 1))) = uint8(v123)
	v128 = F__ZN6String6appendEPKcm(m, l0, v10+int32(9), int32(1))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	goto L8
L34:
	;
	goto L7
L35:
	;
	m.G0 = v10 + int32(16)
	return
}
func F__Z16check_definitionP12st_mi_keydefP12st_columndefjjS0_S2_jjbP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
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
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v198 int32
	_ = v198
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v351 int32
	_ = v351
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v435 int32
	_ = v435
	v11 = int32(0)
	if l9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 712, 1))))
	v22 = base.B2i32(base.Ui32(v18) < base.Ui32(int32(10)))
	goto L3
L2:
	;
	v22 = int32(0)
	goto L3
L3:
	;
	if l8 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v435
L5:
	;
	if l2 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	v23 = int32(1)
	if l2 != l6 {
		v435 = v23
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v26 = int32(1)
	if base.Ui32(l6) < base.Ui32(l2) {
		v435 = v26
		goto L4
	} else {
		goto L11
	}
L9:
	;
	if l3 == l7 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v435 = v23
	goto L4
L11:
	;
	if l3 != l7 {
		v435 = v26
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	if l3 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L14:
	;
	if v22 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v46 = v11
	goto L18
L16:
	;
	goto L17
L17:
	;
	v212 = v11
	goto L50
L18:
	;
	v51 = v46 * int32(68)
	v52 = l4 + v51
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 1))))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v55 = l0 + v51
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 1))))
	switch v57 - int32(2) {
	case 0:
		goto L23
	default:
		goto L21
	case 2:
		goto L22
	}
L19:
	;
	goto L13
L20:
	;
	v198 = v46 + int32(1)
	if v198 != l2 {
		v46 = v198
		goto L18
	} else {
		goto L49
	}
L21:
	;
	v68 = int32(1)
	if v57 != v53&int32(255) {
		v435 = v68
		goto L4
	} else {
		goto L26
	}
L22:
	;
	if v53&int32(255) == int32(4) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	if v53&int32(255) == int32(2) {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	goto L21
L26:
	;
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 2))))
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 2))))
	if v72 != v73 {
		v435 = v68
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v72 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	v78 = v72 * int32(24)
	v87 = v54
	v93 = v56
	v94 = int32(0)
	goto L29
L29:
	;
	v96 = v78 + v93
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-int32(4))), 0, 1))))
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-int32(10))), 0, 2))))
	if v102&int32(32) == int32(0) {
		v134 = v99
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L20
L31:
	;
	v135 = int32(6)
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-v135)), 0, 2))))
	v138 = v87 + v78
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138-v135)), 0, 2))))
	if v137 != v141 {
		v435 = v68
		goto L4
	} else {
		goto L42
	}
L32:
	;
	v107 = v87 + v78
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107-int32(10))), 0, 1))))
	if v110&int32(32) == int32(0) {
		v134 = v99
		goto L31
	} else {
		goto L33
	}
L33:
	;
	switch v99 - int32(17) {
	case 0:
		goto L35
	case 1:
		goto L34
	default:
		v134 = v99
		goto L31
	}
L34:
	;
	v125 = int32(16)
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107-int32(4))), 0, 1))))
	if v129 == v125 {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v117 = int32(15)
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107-int32(4))), 0, 1))))
	if v121 == v117 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v124 = v117
	goto L38
L37:
	;
	v124 = int32(17)
	goto L38
L38:
	;
	v134 = v124
	goto L31
L39:
	;
	v132 = v125
	goto L41
L40:
	;
	v132 = int32(18)
	goto L41
L41:
	;
	v134 = v132
	goto L31
L42:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138-int32(4))), 0, 1))))
	if v134 != v145 {
		v435 = v68
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v147 = int32(3)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-v147)), 0, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138-v147)), 0, 1))))
	if v149 != v152 {
		v435 = v68
		goto L4
	} else {
		goto L44
	}
L44:
	;
	v154 = int32(8)
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-v154)), 0, 2))))
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138-v154)), 0, 2))))
	if v156 != v159 {
		v435 = v68
		goto L4
	} else {
		goto L45
	}
L45:
	;
	v161 = int32(20)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-v161)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138-v161)), 0, 4)))
	if v163 != v166 {
		v435 = v68
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138-int32(10))), 0, 2))))
	if (v170^v102)&int32(128) != 0 {
		v435 = v68
		goto L4
	} else {
		goto L47
	}
L47:
	;
	v174 = int32(24)
	v179 = v94 + v174
	if v78 != v179 {
		v87 = v87 - v174
		v93 = v93 - v174
		v94 = v179
		goto L29
	} else {
		goto L48
	}
L48:
	;
	goto L30
L49:
	;
	goto L19
L50:
	;
	v217 = v212 * int32(68)
	v218 = l4 + v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 32, 4)))
	v220 = l0 + v217
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 32, 4)))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 1))))
	switch v222 - int32(2) {
	case 0:
		goto L54
	default:
		goto L53
	case 2:
		goto L55
	}
L51:
	;
	goto L13
L52:
	;
	v351 = v212 + int32(1)
	if v351 != l2 {
		v212 = v351
		goto L50
	} else {
		goto L79
	}
L53:
	;
	v231 = int32(1)
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 2))))
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 2))))
	if v232 != v233 {
		v435 = v231
		goto L4
	} else {
		goto L58
	}
L54:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 1))))
	if v228 == int32(2) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 1))))
	if v225 == int32(4) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	goto L53
L57:
	;
	goto L53
L58:
	;
	if v232 == int32(0) {
		goto L52
	} else {
		goto L59
	}
L59:
	;
	v238 = v232 * int32(24)
	v247 = v219
	v253 = v221
	v254 = int32(0)
	goto L60
L60:
	;
	v256 = v238 + v253
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256-int32(4))), 0, 1))))
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256-int32(10))), 0, 2))))
	if v262&int32(32) == int32(0) {
		v294 = v259
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L52
L62:
	;
	v295 = v247 + v238
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-int32(4))), 0, 1))))
	if v294 != v298 {
		v435 = v231
		goto L4
	} else {
		goto L73
	}
L63:
	;
	v267 = v247 + v238
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267-int32(10))), 0, 1))))
	if v270&int32(32) == int32(0) {
		v294 = v259
		goto L62
	} else {
		goto L64
	}
L64:
	;
	switch v259 - int32(17) {
	case 0:
		goto L65
	case 1:
		goto L66
	default:
		v294 = v259
		goto L62
	}
L65:
	;
	v285 = int32(15)
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267-int32(4))), 0, 1))))
	if v289 == v285 {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	v277 = int32(16)
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267-int32(4))), 0, 1))))
	if v281 == v277 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v284 = v277
	goto L69
L68:
	;
	v284 = int32(18)
	goto L69
L69:
	;
	v294 = v284
	goto L62
L70:
	;
	v292 = v285
	goto L72
L71:
	;
	v292 = int32(17)
	goto L72
L72:
	;
	v294 = v292
	goto L62
L73:
	;
	v300 = int32(3)
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256-v300)), 0, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-v300)), 0, 1))))
	if v302 != v305 {
		v435 = v231
		goto L4
	} else {
		goto L74
	}
L74:
	;
	v307 = int32(8)
	v309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256-v307)), 0, 2))))
	v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-v307)), 0, 2))))
	if v309 != v312 {
		v435 = v231
		goto L4
	} else {
		goto L75
	}
L75:
	;
	v314 = int32(20)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256-v314)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-v314)), 0, 4)))
	if v316 != v319 {
		v435 = v231
		goto L4
	} else {
		goto L76
	}
L76:
	;
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-int32(10))), 0, 2))))
	if (v323^v262)&int32(128) != 0 {
		v435 = v231
		goto L4
	} else {
		goto L77
	}
L77:
	;
	v327 = int32(24)
	v332 = v254 + v327
	if v238 != v332 {
		v247 = v247 - v327
		v253 = v253 - v327
		v254 = v332
		goto L60
	} else {
		goto L78
	}
L78:
	;
	goto L61
L79:
	;
	goto L51
L80:
	;
	return int32(0)
L81:
	;
	goto L82
L82:
	;
	v374 = l1
	v376 = l3
	v378 = l5
	goto L83
L83:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	if v389 == v390 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	return int32(0)
L85:
	;
	v406 = int32(1)
	v409 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+int32(4))), 0, 2))))
	if v403&int32(65535) != v409 {
		v435 = v406
		goto L4
	} else {
		goto L92
	}
L86:
	;
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+int32(4))), 0, 2))))
	v403 = v394
	goto L85
L87:
	;
	goto L88
L88:
	;
	v395 = int32(1)
	if v389 != int32(3) {
		v435 = v395
		goto L4
	} else {
		goto L89
	}
L89:
	;
	if v390 != 0 {
		v435 = v395
		goto L4
	} else {
		goto L90
	}
L90:
	;
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+int32(4))), 0, 2))))
	if v400 != int32(1) {
		v435 = v395
		goto L4
	} else {
		goto L91
	}
L91:
	;
	v403 = v395
	goto L85
L92:
	;
	v411 = int32(12)
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+v411)), 0, 1))))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+v411)), 0, 1))))
	if v413 != v416 {
		v435 = v406
		goto L4
	} else {
		goto L93
	}
L93:
	;
	v418 = int32(36)
	v423 = v376 - int32(1)
	if v423 != 0 {
		v374 = v374 + v418
		v376 = v423
		v378 = v378 + v418
		goto L83
	} else {
		goto L94
	}
L94:
	;
	goto L84
}
func F__Z16first_linear_tabP4JOIN20enum_with_bush_roots22enum_with_const_tables(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 == v4 {
		v30 = v4
		return v30
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if l2 == int32(1) {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			v19 = v6 + v15*int32(824)
		} else {
			v19 = v6
		}
		if base.Ui32(v6+v9*int32(824)) <= base.Ui32(v19) {
			v30 = v4
			return v30
		} else {
			if l1 != int32(1) {
				return v19
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4)))
				if v24 == int32(0) {
					v30 = v19
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v30 = v27
				}
				return v30
			}
		}
	}
}
func F__Z16get_frame_cursorP3THDP11Window_specb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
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
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v182, v182__h uint64
	_, _ = v182, v182__h
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v339 int32
	_ = v339
	var v345, v345__h uint64
	_, _ = v345, v345__h
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int64
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v481 int64
	_ = v481
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v523 int64
	_ = v523
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v572 int64
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v651 int64
	_ = v651
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v693 int64
	_ = v693
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v742 int64
	_ = v742
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v791 int64
	_ = v791
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v870 int32
	_ = v870
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v884 int32
	_ = v884
	v3 = l2
	v4 = int32(0)
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v12 == v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if v22 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L2:
	;
	goto L236
L3:
	;
	if v3 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	if v3 != 0 {
		goto L20
	} else {
		goto L21
	}
L6:
	;
	goto L7
L7:
	;
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
	goto L10
L9:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v22 = F_thd_alloc(m, v20, int32(32))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	goto L1
L12:
	;
	return int32(0)
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	return v856
L15:
	;
	if v44 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L235
	}
L16:
	;
	goto L227
L17:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v356 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L18:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v52 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L19:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v38 != 0 {
		goto L17
	} else {
		goto L23
	}
L20:
	;
	v34 = int32(4)
	goto L22
L21:
	;
	v34 = int32(8)
	goto L22
L22:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	switch v37 {
	case 0, 2:
		goto L19
	case 1:
		goto L18
	default:
		v856 = v4
		goto L14
	}
L23:
	;
	if v37 != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	goto L25
L25:
	;
	v39 = m.G1
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
	goto L28
L27:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L12
	} else {
		goto L30
	}
L28:
	;
	v44 = F_thd_alloc(m, v42, int32(32))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	goto L15
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	if v62 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L117
	}
L32:
	;
	goto L110
L33:
	;
	if v3 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if v3 != 0 {
		goto L44
	} else {
		goto L45
	}
L36:
	;
	goto L37
L37:
	;
	v57 = m.G1
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(372))), 0, 4)))
	goto L40
L39:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L12
	} else {
		goto L42
	}
L40:
	;
	v62 = F_thd_alloc(m, v60, int32(96))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	goto L31
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	if v75 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L61
	}
L44:
	;
	goto L47
L45:
	;
	goto L46
L46:
	;
	goto L53
L47:
	;
	v70 = m.G1
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(372))), 0, 4)))
	goto L50
L49:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L12
	} else {
		goto L52
	}
L50:
	;
	v75 = F_thd_alloc(m, v73, int32(120))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	goto L43
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	v83 = m.G1
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(372))), 0, 4)))
	goto L56
L54:
	;
	if v88 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L59
	}
L55:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L12
	} else {
		goto L58
	}
L56:
	;
	v88 = F_thd_alloc(m, v86, int32(128))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	goto L54
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v100 = F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_(m, v88, l0, v98, v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L12
	} else {
		goto L60
	}
L60:
	;
	v856 = v100
	goto L14
L61:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v106 = m.G0
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 1))) = uint8(v107)
	v109 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(17023976)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v75 + int32(4)
	v123 = v75 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4))) = v123
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v125 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v127 = v125
	goto L65
L63:
	;
	goto L64
L64:
	;
	v182, v182__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v75, int32(40), v182, v182__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 8))) = int64(0)
	base.Simd_p_v128_store(m, v75, int32(72), v182, v182__h)
	base.Simd_p_v128_store(m, v75, int32(56), v182, v182__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 96, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 40, 4))) = int32(17023340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 4))) = v75 + int32(96)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	if v202 != 0 {
		goto L79
	} else {
		goto L80
	}
L65:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v139 = F__Z15new_Cached_itemP3THDP4Itemb(m, l0, v137, int32(1))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L12
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	goto L68
L68:
	;
	v141 = m.G1
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(372))), 0, 4)))
	goto L71
L69:
	;
	if v146 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L70:
	;
	m.ExcPending = 0
	m.G0 = v106
	F__ZSt9terminatev(m)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L12
	} else {
		goto L73
	}
L71:
	;
	v146 = F_thd_alloc(m, v144, int32(8))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	goto L69
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v171 != 0 {
		v127 = v171
		goto L65
	} else {
		goto L78
	}
L75:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(0)
	goto L74
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(18584248)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v146
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4))) = v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4))) = v167 + int32(1)
	goto L74
L78:
	;
	goto L66
L79:
	;
	v206 = v202
	goto L82
L80:
	;
	goto L81
L81:
	;
	v303 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 1))) = uint8(v303)
	return v75
L82:
	;
	goto L84
L83:
	;
	goto L81
L84:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v218 = F__Z15new_Cached_itemP3THDP4Itemb(m, l0, v216, int32(1))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L99
L86:
	;
	v220 = int32(m.ExcTag)
	v221 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v106
	v224 = F__ZN16Rowid_seq_cursorD2Ev(m, v75+int32(40))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L12
	} else {
		goto L88
	}
L87:
	;
	goto L85
L88:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	if v226 != int32(18584248) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v232 = v226
	goto L92
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4))) = int32(0)
	{
		m.ExcTag = uint32(v220)
		m.ExcVals[0] = uint64(v221)
		m.ExcPending = 1
	}
	goto L12
L92:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v239 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L91
L94:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
	m.T0[v242].(func(*base.Module, int32))(m, v239)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L12
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	if v240 != int32(18584248) {
		v232 = v240
		goto L92
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	goto L93
L99:
	;
	v262 = m.G1
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(372))), 0, 4)))
	goto L102
L100:
	;
	if v267 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L101:
	;
	m.ExcPending = 0
	m.G0 = v106
	F__ZSt9terminatev(m)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L12
	} else {
		goto L104
	}
L102:
	;
	v267 = F_thd_alloc(m, v265, int32(8))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	goto L100
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	if v292 != 0 {
		v206 = v292
		goto L82
	} else {
		goto L109
	}
L106:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4))) = int32(0)
	goto L105
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4))) = int32(18584248)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = v267
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 4))) = v286
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4))) = v288 + int32(1)
	goto L105
L109:
	;
	goto L83
L110:
	;
	v306 = m.G1
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+int32(372))), 0, 4)))
	goto L113
L111:
	;
	if v311 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L116
	}
L112:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L12
	} else {
		goto L115
	}
L113:
	;
	v311 = F_thd_alloc(m, v309, int32(32))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	goto L111
L115:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L116:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 1))) = uint8(v321)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4))) = v321
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = int32(17023888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 8, 4))) = v311 + int32(4)
	return v311
L117:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 8))) = int64(0)
	v339 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 2))) = uint16(v339)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4))) = int32(0)
	v345, v345__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v62, int32(24), v345, v345__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 40, 4))) = int32(17023340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(17023800)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4))) = v62 + int32(4)
	return v62
L118:
	;
	if v368 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L226
	}
L119:
	;
	goto L218
L120:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 132, 4)))
	v361 = m.T0[v360].(func(*base.Module, int32) int64)(m, v38)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L12
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v376 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L123:
	;
	if v37 != 0 {
		goto L119
	} else {
		goto L124
	}
L124:
	;
	goto L125
L125:
	;
	v363 = m.G1
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(372))), 0, 4)))
	goto L128
L127:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L12
	} else {
		goto L130
	}
L128:
	;
	v368 = F_thd_alloc(m, v366, int32(96))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	goto L118
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v380 = v379
	goto L133
L132:
	;
	v380 = v376
	goto L133
L133:
	;
	if v3 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	if v386 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L184
	}
L135:
	;
	goto L138
L136:
	;
	goto L137
L137:
	;
	goto L144
L138:
	;
	v381 = m.G1
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(372))), 0, 4)))
	goto L141
L140:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L12
	} else {
		goto L143
	}
L141:
	;
	v386 = F_thd_alloc(m, v384, int32(128))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	goto L134
L143:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L144:
	;
	v394 = m.G1
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+int32(372))), 0, 4)))
	goto L147
L145:
	;
	if v399 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L150
	}
L146:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L12
	} else {
		goto L149
	}
L147:
	;
	v399 = F_thd_alloc(m, v397, int32(128))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	goto L145
L149:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L150:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v410 = int32(0)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v413 = m.G0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 16, 1))) = uint8(v410)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 12, 4))) = v410
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = int32(17023720)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 8, 4))) = v399 + int32(4)
	v427 = F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE(m, v399+int32(24), l0, v409)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L12
	} else {
		goto L151
	}
L151:
	;
	v429 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 124, 1))) = uint8(v429)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 116, 1))) = uint8(base.B2i32(v37 == v410))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 112, 4))) = v429
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 108, 4))) = v412
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	v438 = int32(1)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 24, 4)))
	if v440 == v438 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v443 = v438
	goto L154
L153:
	;
	v443 = int32(-1)
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 120, 4))) = v443
	goto L155
L155:
	;
	v446 = F__Z15new_Cached_itemP3THDP4Itemb(m, l0, v437, int32(0))
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	return v399
L157:
	;
	v571 = int32(m.ExcTag)
	v572 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v413
	v575 = F__ZN21Partition_read_cursorD2Ev(m, v427)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L12
	} else {
		goto L183
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 104, 4))) = v446
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 116, 1))))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 120, 4)))
	if v450 != base.B2i32(v451 == int32(-1)) {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	v562 = v399 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = v559
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 44, 4)))
	v566 = m.T0[v565].(func(*base.Module, int32, int32, int32) int32)(m, v559, l0, v562)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L157
	} else {
		goto L182
	}
L160:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 108, 4)))
	v516 = F__ZN4ItemC2EP3THD(m, v456, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 80, 4))) = int32(0)
	v521 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 112, 1))) = uint8(v521)
	v523 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 104, 8))) = v523
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 92, 4))) = v515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 88, 4))) = v437
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 120, 8))) = v523
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 84, 4))) = v516 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4))) = int32(16360184)
	v534 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 68, 2))))
	v536 = v534 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 68, 2))) = uint16(v536)
	v538 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 70, 2))))
	v539 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 70, 2))))
	v540 = v538 | v539
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 70, 2))) = uint16(v540)
	goto L178
L161:
	;
	goto L164
L162:
	;
	goto L163
L163:
	;
	goto L169
L164:
	;
	v456 = F_alloc_root(m, v449, int32(144))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	m.ExcPending = 0
	m.G0 = v413
	F__ZSt9terminatev(m)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L157
	} else {
		goto L168
	}
L167:
	;
	goto L160
L168:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L169:
	;
	v465 = F_alloc_root(m, v449, int32(144))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 108, 4)))
	v474 = F__ZN4ItemC2EP3THD(m, v465, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 80, 4))) = int32(0)
	v479 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 112, 1))) = uint8(v479)
	v481 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 104, 8))) = v481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 92, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 88, 4))) = v437
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 120, 8))) = v481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 84, 4))) = v474 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4))) = int32(16360184)
	v492 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 68, 2))))
	v494 = v492 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 68, 2))) = uint16(v494)
	v496 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 70, 2))))
	v497 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 70, 2))))
	v498 = v496 | v497
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 70, 2))) = uint16(v498)
	goto L174
L171:
	;
	m.ExcPending = 0
	m.G0 = v413
	F__ZSt9terminatev(m)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L157
	} else {
		goto L173
	}
L172:
	;
	goto L170
L173:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(128))), 0, 4))) = int32(18767672)
	goto L177
L175:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4))) = int32(16368764)
	v559 = v474
	goto L159
L177:
	;
	goto L175
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(128))), 0, 4))) = int32(18767672)
	goto L181
L179:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 132, 8))) = int64(0)
	v555 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 140, 1))) = uint8(v555)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4))) = int32(16369720)
	v559 = v516
	goto L159
L181:
	;
	goto L179
L182:
	;
	goto L156
L183:
	;
	{
		m.ExcTag = uint32(v571)
		m.ExcVals[0] = uint64(v572)
		m.ExcPending = 1
	}
	goto L12
L184:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v582 = int32(0)
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v585 = m.G0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 16, 1))) = uint8(v582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 12, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = int32(17023644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 4))) = v386 + int32(4)
	v599 = F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE(m, v386+int32(24), l0, v581)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L12
	} else {
		goto L185
	}
L185:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 116, 1))) = uint8(base.B2i32(v37 == v582))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 112, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 108, 4))) = v584
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	v608 = int32(1)
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 24, 4)))
	if v610 == v608 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v613 = v608
	goto L188
L187:
	;
	v613 = int32(-1)
	goto L188
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 120, 4))) = v613
	goto L189
L189:
	;
	v616 = F__Z15new_Cached_itemP3THDP4Itemb(m, l0, v607, int32(0))
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	return v386
L191:
	;
	v741 = int32(m.ExcTag)
	v742 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v585
	v745 = F__ZN21Partition_read_cursorD2Ev(m, v599)
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L12
	} else {
		goto L217
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 104, 4))) = v616
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 116, 1))))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 120, 4)))
	if v620 != base.B2i32(v621 == int32(-1)) {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	v732 = v386 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 4))) = v729
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 44, 4)))
	v736 = m.T0[v735].(func(*base.Module, int32, int32, int32) int32)(m, v729, l0, v732)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L191
	} else {
		goto L216
	}
L194:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 108, 4)))
	v686 = F__ZN4ItemC2EP3THD(m, v626, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 80, 4))) = int32(0)
	v691 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 112, 1))) = uint8(v691)
	v693 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 104, 8))) = v693
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 92, 4))) = v685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 88, 4))) = v607
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 120, 8))) = v693
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 84, 4))) = v686 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4))) = int32(16360184)
	v704 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 68, 2))))
	v706 = v704 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 68, 2))) = uint16(v706)
	v708 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 70, 2))))
	v709 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 70, 2))))
	v710 = v708 | v709
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 70, 2))) = uint16(v710)
	goto L212
L195:
	;
	goto L198
L196:
	;
	goto L197
L197:
	;
	goto L203
L198:
	;
	v626 = F_alloc_root(m, v619, int32(144))
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	m.ExcPending = 0
	m.G0 = v585
	F__ZSt9terminatev(m)
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L191
	} else {
		goto L202
	}
L201:
	;
	goto L194
L202:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L203:
	;
	v635 = F_alloc_root(m, v619, int32(144))
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 108, 4)))
	v644 = F__ZN4ItemC2EP3THD(m, v635, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 80, 4))) = int32(0)
	v649 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 112, 1))) = uint8(v649)
	v651 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 104, 8))) = v651
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 92, 4))) = v643
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 88, 4))) = v607
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 120, 8))) = v651
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 84, 4))) = v644 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 4))) = int32(16360184)
	v662 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 68, 2))))
	v664 = v662 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 68, 2))) = uint16(v664)
	v666 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 70, 2))))
	v667 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 70, 2))))
	v668 = v666 | v667
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 70, 2))) = uint16(v668)
	goto L208
L205:
	;
	m.ExcPending = 0
	m.G0 = v585
	F__ZSt9terminatev(m)
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		goto L191
	} else {
		goto L207
	}
L206:
	;
	goto L204
L207:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644+int32(128))), 0, 4))) = int32(18767672)
	goto L211
L209:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 4))) = int32(16368764)
	v729 = v644
	goto L193
L211:
	;
	goto L209
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686+int32(128))), 0, 4))) = int32(18767672)
	goto L215
L213:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 132, 8))) = int64(0)
	v725 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 140, 1))) = uint8(v725)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4))) = int32(16369720)
	v729 = v686
	goto L193
L215:
	;
	goto L213
L216:
	;
	goto L190
L217:
	;
	{
		m.ExcTag = uint32(v741)
		m.ExcVals[0] = uint64(v742)
		m.ExcPending = 1
	}
	goto L12
L218:
	;
	v749 = m.G1
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749+int32(372))), 0, 4)))
	goto L221
L219:
	;
	if v754 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L224
	}
L220:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v761 = m.ExcPending
	if v761 != 0 {
		goto L12
	} else {
		goto L223
	}
L221:
	;
	v754 = F_thd_alloc(m, v752, int32(120))
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L220
	} else {
		goto L222
	}
L222:
	;
	goto L219
L223:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L224:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v765 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 16, 1))) = uint8(v765)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 8, 4))) = v754 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 12, 4))) = v765
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 24, 8))) = v361
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 17, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4))) = int32(17023560)
	v780 = F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE(m, v754+int32(32), l0, v764)
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L12
	} else {
		goto L225
	}
L225:
	;
	return v754
L226:
	;
	v785 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 16, 1))) = uint8(v785)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 12, 4))) = v785
	v791 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 48, 8))) = v791
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 32, 8))) = v791
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 24, 8))) = v361
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 17, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4))) = int32(17023476)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 40, 4))) = int32(17023340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 8, 4))) = v368 + int32(4)
	return v368
L227:
	;
	v805 = m.G1
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805+int32(372))), 0, 4)))
	goto L230
L228:
	;
	if v810 == int32(0) {
		v856 = v4
		goto L14
	} else {
		goto L233
	}
L229:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L12
	} else {
		goto L232
	}
L230:
	;
	v810 = F_thd_alloc(m, v808, int32(104))
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L229
	} else {
		goto L231
	}
L231:
	;
	goto L228
L232:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L233:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v821 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 16, 1))) = uint8(v821)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 8, 4))) = v810 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 12, 4))) = v821
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 0, 4))) = int32(17023392)
	v834 = F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE(m, v810+int32(24), l0, v820)
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L12
	} else {
		goto L234
	}
L234:
	;
	return v810
L235:
	;
	v839 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v839)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v839
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(17023012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v44 + int32(4)
	return v44
L236:
	;
	v858 = m.G1
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858+int32(372))), 0, 4)))
	goto L239
L237:
	;
	if v863 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L238:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v870 = m.ExcPending
	if v870 != 0 {
		goto L12
	} else {
		goto L241
	}
L239:
	;
	v863 = F_thd_alloc(m, v861, int32(128))
	mBase = m.M
	v864 = m.ExcPending
	if v864 != 0 {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	goto L237
L241:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L242:
	;
	return int32(0)
L243:
	;
	goto L244
L244:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v877 = F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_(m, v863, l0, v875, v876)
	mBase = m.M
	v878 = m.ExcPending
	if v878 != 0 {
		goto L12
	} else {
		goto L245
	}
L245:
	;
	return v877
L246:
	;
	return int32(0)
L247:
	;
	goto L248
L248:
	;
	v884 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 1))) = uint8(v884)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v884
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(17023012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v22 + int32(4)
	return v22
}
func F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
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
	var v45 int64
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	v7 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))) = uint8(v7)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4)))
	v24 = l0 + l1<<(uint(int32(2))%32)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v25*int32(120))), 64, 4)))
	v31 = F__Znwm(m, int32(208))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return int32(0)
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v29 == int32(2) {
			v42 = F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m, v31, v35, v20, v25, base.B2i32(l5 != int32(0)), l5, v16+int32(15))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				v44 = int32(m.ExcTag)
				v45 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v16
				if v31 == int32(0) {
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v51 == int32(0) {
					} else {
						v55 = F_malloc_usable_size(m, v31)
						mBase = m.M
						v58 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v55))
					}
				}
				F_dlfree(m, v31)
				mBase = m.M
				{
					m.ExcTag = uint32(v44)
					m.ExcVals[0] = uint64(v45)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16761560)
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))))
				if v88 == int32(0) {
					v93 = l0 + l1<<(uint(int32(2))%32)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 336, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
					v96 = int32(0)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
					v99 = F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j(m, l0, v31, v94, l2, v95, v96, v97, v96)
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return int32(0)
					} else {
						if v99 == int32(0) {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 112, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 4))) = l4
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4))) = l3
							if l5 != 0 {
								v115 = l5
							} else {
								v115 = v31 + int32(172)
							}
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(336))), 0, 4)))
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(-64))), 0, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4)))
							v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1867, 1))))
							if v128&int32(8) != 0 {
								v131 = int32(24)
							} else {
								v131 = int32(16)
							}
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v121*int32(120)+v131)), 0, 4)))
							v136 = F_memdup_root(m, v115, v118, v133*int32(20))
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 160, 4))) = v136
								v141 = v31
								m.G0 = v16 + int32(16)
								return v141
							}
						} else {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
							m.T0[v105].(func(*base.Module, int32))(m, v31)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								v141 = int32(0)
								m.G0 = v16 + int32(16)
								return v141
							}
						}
					}
				} else {
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
					m.T0[v105].(func(*base.Module, int32))(m, v31)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						return int32(0)
					} else {
						v141 = int32(0)
						m.G0 = v16 + int32(16)
						return v141
					}
				}
			}
		} else {
			v61 = int32(0)
			v66 = F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m, v31, v35, v20, v25, base.B2i32(l5 != v61), v61, v16+int32(15))
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				v68 = int32(m.ExcTag)
				v69 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v16
				if v31 == int32(0) {
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v75 == int32(0) {
					} else {
						v79 = F_malloc_usable_size(m, v31)
						mBase = m.M
						v82 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v79))
					}
				}
				F_dlfree(m, v31)
				mBase = m.M
				{
					m.ExcTag = uint32(v68)
					m.ExcVals[0] = uint64(v69)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))))
				if v88 == int32(0) {
					v93 = l0 + l1<<(uint(int32(2))%32)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 336, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
					v96 = int32(0)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
					v99 = F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j(m, l0, v31, v94, l2, v95, v96, v97, v96)
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return int32(0)
					} else {
						if v99 == int32(0) {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 112, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 4))) = l4
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4))) = l3
							if l5 != 0 {
								v115 = l5
							} else {
								v115 = v31 + int32(172)
							}
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(336))), 0, 4)))
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(-64))), 0, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4)))
							v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1867, 1))))
							if v128&int32(8) != 0 {
								v131 = int32(24)
							} else {
								v131 = int32(16)
							}
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v121*int32(120)+v131)), 0, 4)))
							v136 = F_memdup_root(m, v115, v118, v133*int32(20))
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 160, 4))) = v136
								v141 = v31
								m.G0 = v16 + int32(16)
								return v141
							}
						} else {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
							m.T0[v105].(func(*base.Module, int32))(m, v31)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								v141 = int32(0)
								m.G0 = v16 + int32(16)
								return v141
							}
						}
					}
				} else {
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
					m.T0[v105].(func(*base.Module, int32))(m, v31)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						return int32(0)
					} else {
						v141 = int32(0)
						m.G0 = v16 + int32(16)
						return v141
					}
				}
			}
		}
	}
}
func F__Z16hint_table_statePK3THDPK10TABLE_LIST14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	if v7 == int32(0) {
		v40 = l2
	} else {
		v11 = l1 * int32(12)
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27750185, 1))))
		if v12 != 0 {
			v40 = l2
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
			if v13 != 0 {
				v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
				v15 = base.I64_extend_i32_u(l1)
				if base.I32_wrap_i64(int64(base.Ui64(v14)>>(uint(v15)%64)))&int32(1) != 0 {
					v34 = v13
					v35 = v15
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8)))
					v40 = base.I32_wrap_i64(int64(base.Ui64(v36) >> (uint(v35) % 64)))
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(27750176))), 8, 1))))
					if v23 != int32(1) {
						v40 = l2
					} else {
						v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8)))
						v27 = base.I64_extend_i32_u(l1)
						if base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(v27)%64)))&int32(1) == int32(0) {
							v40 = l2
						} else {
							v34 = v7
							v35 = v27
							v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8)))
							v40 = base.I32_wrap_i64(int64(base.Ui64(v36) >> (uint(v35) % 64)))
						}
					}
				}
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(27750176))), 8, 1))))
				if v23 != int32(1) {
					v40 = l2
				} else {
					v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8)))
					v27 = base.I64_extend_i32_u(l1)
					if base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(v27)%64)))&int32(1) == int32(0) {
						v40 = l2
					} else {
						v34 = v7
						v35 = v27
						v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8)))
						v40 = base.I32_wrap_i64(int64(base.Ui64(v36) >> (uint(v35) % 64)))
					}
				}
			}
		}
	}
	return v40 & int32(1)
}
func F__Z16ibb_get_filenamePcy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = l1
	v11 = F_snprintf(m, l0, int32(512), int32(8708573), v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		m.G0 = v6 + int32(16)
		return
	}
}
func F__Z16is_compound_hint14opt_hints_enum(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0-int32(16)) < base.Ui32(int32(5)))
}
func F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v249 int64
	_ = v249
	var v251 int64
	_ = v251
	var v254 int64
	_ = v254
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v269 int64
	_ = v269
	var v271 int64
	_ = v271
	var v274 int64
	_ = v274
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l0 != v11 {
		v15 = v11
		for {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
			if v22 != l0 {
				v15 = v22
				continue
			} else {
				break
			}
			break
		}
		v28 = v22
		v35 = v15 + int32(16)
	} else {
		v28 = v11
		v35 = l1
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = int32(0)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = v40 + int32(88)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v49&int32(15) == int32(0) {
		v55 = int32(10)
		v57 = base.AtomicRmwCmpxchg32(m, v42, int32(4), int32(0), v55)
		v190 = v57 & v55
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
		v63 = v61 & int32(1073741823)
		v64 = m.G1
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(4))), 0, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4)))
		if v63 != v68 {
			v93 = int32(56)
			if v63 == int32(1073741822) {
				v177 = v93
				v183 = v177
			} else {
				if v63 == int32(0) {
					if v61 == int32(0) {
						if v60&int32(128) != 0 {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
							if v105 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4))) = int32(-12)
							} else {
							}
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v40 + int32(104)
							if v110 != 0 {
								v116 = v68 | int32(-2147483648)
							} else {
								v116 = v68
							}
							v118 = v116
						} else {
							v118 = v68
						}
						v123 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v61, v118|v61&int32(1073741824))
						if v61 != v123 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
							v127 = int32(12)
							if v60&v127 == v127 {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
								if v131 != 0 {
									v177 = v93
									v183 = v177
								} else {
									v183 = int32(10)
								}
							} else {
								v183 = int32(10)
							}
						} else {
							if v60&int32(8) == int32(0) {
								v150 = v61
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
								v156 = v67 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
								v159 = v40 + int32(104)
								if v153 != v156 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
								v165 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
								if v150 == v165 {
									v177 = v165
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
									v177 = int32(62)
								}
								v183 = v177
							} else {
								v137 = v61
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
								if v140 == int32(0) {
									v150 = v137
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
									v156 = v67 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
									v159 = v40 + int32(104)
									if v153 != v156 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
									v165 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
									if v150 == v165 {
										v177 = v165
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
										v177 = int32(62)
									}
									v183 = v177
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
									if v60&int32(4) != 0 {
										v149 = int32(56)
									} else {
										v149 = int32(10)
									}
									v183 = v149
								}
							}
						}
					} else {
						if v60&int32(4) != 0 {
							if v60&int32(128) != 0 {
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
								if v105 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4))) = int32(-12)
								} else {
								}
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v40 + int32(104)
								if v110 != 0 {
									v116 = v68 | int32(-2147483648)
								} else {
									v116 = v68
								}
								v118 = v116
							} else {
								v118 = v68
							}
							v123 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v61, v118|v61&int32(1073741824))
							if v61 != v123 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
								v127 = int32(12)
								if v60&v127 == v127 {
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
									if v131 != 0 {
										v177 = v93
										v183 = v177
									} else {
										v183 = int32(10)
									}
								} else {
									v183 = int32(10)
								}
							} else {
								if v60&int32(8) == int32(0) {
									v150 = v61
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
									v156 = v67 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
									v159 = v40 + int32(104)
									if v153 != v156 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
									v165 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
									if v150 == v165 {
										v177 = v165
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
										v177 = int32(62)
									}
									v183 = v177
								} else {
									v137 = v61
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
									if v140 == int32(0) {
										v150 = v137
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
										v156 = v67 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
										v159 = v40 + int32(104)
										if v153 != v156 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
										v165 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
										if v150 == v165 {
											v177 = v165
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
											v177 = int32(62)
										}
										v183 = v177
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
										if v60&int32(4) != 0 {
											v149 = int32(56)
										} else {
											v149 = int32(10)
										}
										v183 = v149
									}
								}
							}
						} else {
							v183 = int32(10)
						}
					}
				} else {
					v183 = int32(10)
				}
			}
		} else {
			if v60&int32(8) == int32(0) {
				if v60&int32(3) != int32(1) {
					v93 = int32(56)
					if v63 == int32(1073741822) {
						v177 = v93
						v183 = v177
					} else {
						if v63 == int32(0) {
							if v61 == int32(0) {
								if v60&int32(128) != 0 {
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
									if v105 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4))) = int32(-12)
									} else {
									}
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v40 + int32(104)
									if v110 != 0 {
										v116 = v68 | int32(-2147483648)
									} else {
										v116 = v68
									}
									v118 = v116
								} else {
									v118 = v68
								}
								v123 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v61, v118|v61&int32(1073741824))
								if v61 != v123 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
									v127 = int32(12)
									if v60&v127 == v127 {
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
										if v131 != 0 {
											v177 = v93
											v183 = v177
										} else {
											v183 = int32(10)
										}
									} else {
										v183 = int32(10)
									}
								} else {
									if v60&int32(8) == int32(0) {
										v150 = v61
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
										v156 = v67 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
										v159 = v40 + int32(104)
										if v153 != v156 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
										v165 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
										if v150 == v165 {
											v177 = v165
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
											v177 = int32(62)
										}
										v183 = v177
									} else {
										v137 = v61
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
										if v140 == int32(0) {
											v150 = v137
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
											v156 = v67 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
											v159 = v40 + int32(104)
											if v153 != v156 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
											v165 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
											if v150 == v165 {
												v177 = v165
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
												v177 = int32(62)
											}
											v183 = v177
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
											if v60&int32(4) != 0 {
												v149 = int32(56)
											} else {
												v149 = int32(10)
											}
											v183 = v149
										}
									}
								}
							} else {
								if v60&int32(4) != 0 {
									if v60&int32(128) != 0 {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
										if v105 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4))) = int32(-12)
										} else {
										}
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v40 + int32(104)
										if v110 != 0 {
											v116 = v68 | int32(-2147483648)
										} else {
											v116 = v68
										}
										v118 = v116
									} else {
										v118 = v68
									}
									v123 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v61, v118|v61&int32(1073741824))
									if v61 != v123 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
										v127 = int32(12)
										if v60&v127 == v127 {
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
											if v131 != 0 {
												v177 = v93
												v183 = v177
											} else {
												v183 = int32(10)
											}
										} else {
											v183 = int32(10)
										}
									} else {
										if v60&int32(8) == int32(0) {
											v150 = v61
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
											v156 = v67 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
											v159 = v40 + int32(104)
											if v153 != v156 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
											v165 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
											if v150 == v165 {
												v177 = v165
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
												v177 = int32(62)
											}
											v183 = v177
										} else {
											v137 = v61
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
											if v140 == int32(0) {
												v150 = v137
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
												v156 = v67 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
												v159 = v40 + int32(104)
												if v153 != v156 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
												v165 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
												if v150 == v165 {
													v177 = v165
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
													v177 = int32(62)
												}
												v183 = v177
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
												if v60&int32(4) != 0 {
													v149 = int32(56)
												} else {
													v149 = int32(10)
												}
												v183 = v149
											}
										}
									}
								} else {
									v183 = int32(10)
								}
							}
						} else {
							v183 = int32(10)
						}
					}
				} else {
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
					if base.Ui32(int32(2147483646)) < base.Ui32(v86) {
						v177 = int32(6)
						v183 = v177
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v86 + int32(1)
						v183 = int32(0)
					}
				}
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
				if int32(0) <= v74 {
					if v60&int32(3) != int32(1) {
						v93 = int32(56)
						if v63 == int32(1073741822) {
							v177 = v93
							v183 = v177
						} else {
							if v63 == int32(0) {
								if v61 == int32(0) {
									if v60&int32(128) != 0 {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
										if v105 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4))) = int32(-12)
										} else {
										}
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v40 + int32(104)
										if v110 != 0 {
											v116 = v68 | int32(-2147483648)
										} else {
											v116 = v68
										}
										v118 = v116
									} else {
										v118 = v68
									}
									v123 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v61, v118|v61&int32(1073741824))
									if v61 != v123 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
										v127 = int32(12)
										if v60&v127 == v127 {
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
											if v131 != 0 {
												v177 = v93
												v183 = v177
											} else {
												v183 = int32(10)
											}
										} else {
											v183 = int32(10)
										}
									} else {
										if v60&int32(8) == int32(0) {
											v150 = v61
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
											v156 = v67 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
											v159 = v40 + int32(104)
											if v153 != v156 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
											v165 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
											if v150 == v165 {
												v177 = v165
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
												v177 = int32(62)
											}
											v183 = v177
										} else {
											v137 = v61
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
											if v140 == int32(0) {
												v150 = v137
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
												v156 = v67 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
												v159 = v40 + int32(104)
												if v153 != v156 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
												v165 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
												if v150 == v165 {
													v177 = v165
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
													v177 = int32(62)
												}
												v183 = v177
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
												if v60&int32(4) != 0 {
													v149 = int32(56)
												} else {
													v149 = int32(10)
												}
												v183 = v149
											}
										}
									}
								} else {
									if v60&int32(4) != 0 {
										if v60&int32(128) != 0 {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
											if v105 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4))) = int32(-12)
											} else {
											}
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v40 + int32(104)
											if v110 != 0 {
												v116 = v68 | int32(-2147483648)
											} else {
												v116 = v68
											}
											v118 = v116
										} else {
											v118 = v68
										}
										v123 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v61, v118|v61&int32(1073741824))
										if v61 != v123 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
											v127 = int32(12)
											if v60&v127 == v127 {
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
												if v131 != 0 {
													v177 = v93
													v183 = v177
												} else {
													v183 = int32(10)
												}
											} else {
												v183 = int32(10)
											}
										} else {
											if v60&int32(8) == int32(0) {
												v150 = v61
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
												v156 = v67 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
												v159 = v40 + int32(104)
												if v153 != v156 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
												v165 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
												if v150 == v165 {
													v177 = v165
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
													v177 = int32(62)
												}
												v183 = v177
											} else {
												v137 = v61
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
												if v140 == int32(0) {
													v150 = v137
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
													v156 = v67 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
													v159 = v40 + int32(104)
													if v153 != v156 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
													v165 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
													if v150 == v165 {
														v177 = v165
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
														v177 = int32(62)
													}
													v183 = v177
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
													if v60&int32(4) != 0 {
														v149 = int32(56)
													} else {
														v149 = int32(10)
													}
													v183 = v149
												}
											}
										}
									} else {
										v183 = int32(10)
									}
								}
							} else {
								v183 = int32(10)
							}
						}
					} else {
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v86) {
							v177 = int32(6)
							v183 = v177
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v86 + int32(1)
							v183 = int32(0)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
					v137 = v61 & int32(1073741824)
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
					if v140 == int32(0) {
						v150 = v137
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v153
						v156 = v67 + int32(72)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v156
						v159 = v40 + int32(104)
						if v153 != v156 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 4))) = v159
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4))) = v159
						v165 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = v165
						if v150 == v165 {
							v177 = v165
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
							v177 = int32(62)
						}
						v183 = v177
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(0)
						if v60&int32(4) != 0 {
							v149 = int32(56)
						} else {
							v149 = int32(10)
						}
						v183 = v149
					}
				}
			}
		}
		v190 = v183
	}
	if v190 != 0 {
		F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v42)
		mBase = m.M
		v195 = m.ExcPending
		if v195 != 0 {
			return
		} else {
			v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 4)))
			v200 = base.AtomicRmwSub32(m, v197, int32(348), int32(1))
			v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1284, 4)))
			if v201 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
				mBase = m.M
				v208 = m.ExcPending
				if v208 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v214 = m.ExcPending
					if v214 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v216 = v40 + int32(1284)
				v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1296, 4)))
				v218 = l0 + v217
				v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
				if v219 != 0 {
					v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v217)), 0, 4))) = v221
					v225 = v221
				} else {
					v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1292, 4))) = v223
					v225 = v223
				}
				if v225 != 0 {
					v227 = v225 + v217
				} else {
					v227 = v216
				}
				v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4))) = v228
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8))) = int64(0)
				v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = v232 - int32(1)
				v236 = F___pthread_mutex_unlock(m, v42)
				mBase = m.M
				v241 = int32(0)
				v242 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567280), int32(0), 4)))))
				if v242&int32(1024) == v241 {
				} else {
					v247 = int32(27549448)
					v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549448, 0, 8)))
					v251 = v249 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549448, 0, 8))) = v251
					v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549456, 0, 8)))
					if v249 < v254 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549456, 0, 8))) = v251
					}
				}
				v261 = int32(0)
				v262 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567280), int32(0), 4)))))
				if v262&int32(2048) == v261 {
				} else {
					v267 = int32(27549544)
					v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549544, 0, 8)))
					v271 = v269 - int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549544, 0, 8))) = v271
					v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549560, 0, 8)))
					if v274 < v269 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549560, 0, 8))) = v271
					}
				}
				return
			}
		}
	} else {
		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 4)))
		v200 = base.AtomicRmwSub32(m, v197, int32(348), int32(1))
		v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1284, 4)))
		if v201 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
			mBase = m.M
			v208 = m.ExcPending
			if v208 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v214 = m.ExcPending
				if v214 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v216 = v40 + int32(1284)
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1296, 4)))
			v218 = l0 + v217
			v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
			if v219 != 0 {
				v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v217)), 0, 4))) = v221
				v225 = v221
			} else {
				v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1292, 4))) = v223
				v225 = v223
			}
			if v225 != 0 {
				v227 = v225 + v217
			} else {
				v227 = v216
			}
			v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4))) = v228
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8))) = int64(0)
			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = v232 - int32(1)
			v236 = F___pthread_mutex_unlock(m, v42)
			mBase = m.M
			v241 = int32(0)
			v242 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567280), int32(0), 4)))))
			if v242&int32(1024) == v241 {
			} else {
				v247 = int32(27549448)
				v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549448, 0, 8)))
				v251 = v249 + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549448, 0, 8))) = v251
				v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549456, 0, 8)))
				if v249 < v254 {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549456, 0, 8))) = v251
				}
			}
			v261 = int32(0)
			v262 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567280), int32(0), 4)))))
			if v262&int32(2048) == v261 {
			} else {
				v267 = int32(27549544)
				v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549544, 0, 8)))
				v271 = v269 - int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549544, 0, 8))) = v271
				v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549560, 0, 8)))
				if v274 < v269 {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549560, 0, 8))) = v271
				}
			}
			return
		}
	}
}
func F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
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
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var __phi264 int32
	_ = __phi264
	var v271 int32
	_ = v271
	var __phi271 int32
	_ = __phi271
	var v272 int32
	_ = v272
	var __phi272 int32
	_ = __phi272
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	v18 = int32(2)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v31 = (v19+v20)<<(uint(int32(3))%32) + (v24+v25)<<(uint(v18)%32) + int32(20)
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v479
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = v47
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v52 = v50 + v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v57 = v48 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v57
	v61 = v57 + v52<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v54 + v55
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v67 = v65 << (uint(int32(2)) % 32)
	if v67 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v33 = F_alloc_root(m, v32, v31)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v39 = int32(0)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412532, 0, 4)))
	v43 = F_my_malloc(m, v31, int32(16))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	if v33 != 0 {
		v47 = v18
		v48 = v33
		goto L2
	} else {
		goto L8
	}
L8:
	;
	return int32(0)
L9:
	;
	if v43 == int32(0) {
		v479 = v39
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v47 = v39
	v48 = v43
	goto L2
L11:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryCopy(m, v57, v68, v67)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v72 = v70 << (uint(int32(2)) % 32)
	if v72 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	base.MemoryCopy(m, v57+v73<<(uint(int32(2))%32), v77, v72)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v81 = v79 << (uint(int32(2)) % 32)
	if v81 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryCopy(m, v61, v82, v81)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v86 = v84 << (uint(int32(2)) % 32)
	if v86 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v87+v88<<(uint(int32(2))%32), v92, v86)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v97 = int32(2)
	v99 = v95 + v96<<(uint(v97)%32)
	v106 = v99
	goto L26
L24:
	;
	goto L25
L25:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v152 = v150 << (uint(int32(2)) % 32)
	if v152 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 448, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 448, 4))) = v121 + v122
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 452, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 452, 4))) = v126 + v127
	v131 = v106 + int32(4)
	if base.Ui32(v131) < base.Ui32(v99+v94<<(uint(v97)%32)) {
		v106 = v131
		goto L26
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	goto L27
L29:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	base.MemoryCopy(m, v153+v152, v153, v152)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v159 = int32(2)
	v160 = v158 << (uint(v159) % 32)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v165 = v161 + v162<<(uint(v159)%32)
	v166 = v160 + v165
	if v158 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v169 = v165
	goto L35
L33:
	;
	goto L34
L34:
	;
	v210 = v157 << (uint(int32(2)) % 32)
	v211 = v166 + v210
	if v157 != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 40, 4))) = v185 & int32(-2)
	v190 = v169 + int32(4)
	if base.Ui32(v190) < base.Ui32(v166) {
		v169 = v190
		goto L35
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	goto L36
L38:
	;
	v217 = v166
	goto L41
L39:
	;
	goto L40
L40:
	;
	v254 = v157 + v158
	if base.Ui32(int32(2)) <= base.Ui32(v254) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 4))) = v230 | int32(1)
	v235 = v217 + int32(4)
	if base.Ui32(v235) < base.Ui32(v211) {
		v217 = v235
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	goto L42
L44:
	;
	__phi264 = v165 + int32(4)
	__phi271 = v165
	__phi272 = int32(0)
	v264 = __phi264
	v271 = __phi271
	v272 = __phi272
	goto L47
L45:
	;
	goto L46
L46:
	;
	if v160|v210 != 0 {
		goto L76
	} else {
		goto L77
	}
L47:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 12, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 4)))
	if v280 != v282 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L46
L49:
	;
	v375 = int32(4)
	v378 = v264 + v375
	if base.Ui32(v378) < base.Ui32(v165+v254<<(uint(int32(2))%32)) {
		__phi264 = v378
		__phi271 = v264
		__phi272 = v272 + v375
		v264 = __phi264
		v271 = __phi271
		v272 = __phi272
		goto L47
	} else {
		goto L75
	}
L50:
	;
	v295 = v264 - int32(4)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4, 4))) = v296
	if v165 == v295 {
		v342 = v165
		goto L60
	} else {
		goto L61
	}
L51:
	;
	if base.Ui32(v280) < base.Ui32(v282) {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 32, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 32, 4)))
	if v285 == v286 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L49
L55:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 40, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 40, 4)))
	if base.Ui32(v288) < base.Ui32(v289) {
		goto L50
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if v285 <= v286 {
		goto L49
	} else {
		goto L59
	}
L58:
	;
	goto L49
L59:
	;
	goto L50
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v279
	goto L49
L61:
	;
	v303 = v295
	v304 = v272
	goto L62
L62:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 12, 4)))
	v317 = v165 + v304
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317-int32(4))), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 12, 4)))
	if v316 != v321 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v342 = v165
	goto L60
L64:
	;
	v333 = int32(4)
	v334 = v304 - v333
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+v165)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v336
	if v334 != 0 {
		v303 = v303 - v333
		v304 = v334
		goto L62
	} else {
		goto L74
	}
L65:
	;
	if base.Ui32(v316) < base.Ui32(v321) {
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 32, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 32, 4)))
	if v324 == v325 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v342 = v303
	goto L60
L69:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 40, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 40, 4)))
	if base.Ui32(v327) < base.Ui32(v328) {
		goto L64
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	if v324 <= v325 {
		v342 = v317
		goto L60
	} else {
		goto L73
	}
L72:
	;
	v342 = v303
	goto L60
L73:
	;
	goto L64
L74:
	;
	goto L63
L75:
	;
	goto L48
L76:
	;
	v402 = v165
	v403 = int32(0)
	goto L79
L77:
	;
	goto L78
L78:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v462&int32(2) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L79:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 32, 4)))
	if v417 == int32(0) {
		v439 = v403
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	v443 = v402 + int32(4)
	if base.Ui32(v443) < base.Ui32(v211) {
		v402 = v443
		v403 = v439
		goto L79
	} else {
		goto L89
	}
L82:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 12, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 104, 4)))
	if v421 == int32(0) {
		v439 = v403
		goto L81
	} else {
		goto L83
	}
L83:
	;
	if v403 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 20, 4)))
	m.T0[v421].(func(*base.Module, int32, int32))(m, v434, int32(0))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L6
	} else {
		goto L88
	}
L85:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 12, 4)))
	if v420 != v427 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 20, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 20, 4)))
	m.T0[v421].(func(*base.Module, int32, int32))(m, v429, v430)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L6
	} else {
		goto L87
	}
L87:
	;
	v439 = v403
	goto L81
L88:
	;
	v439 = v402
	goto L81
L89:
	;
	goto L80
L90:
	;
	F_my_free(m, l0)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L6
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v469&int32(2) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L92
L94:
	;
	F_my_free(m, l1)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L6
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v479 = v48
	goto L1
L97:
	;
	goto L96
}
func F__Z16os_file_get_sizei(m *base.Module, l0 int32) int64 {
	var v7 int64
	_ = v7
	v7 = F___lseek(m, l0, int64(0), int32(2))
	return v7
}
func F__Z16os_file_truncatePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = l0
	v10 = F___wrap_ftruncate(m, l1, l2)
	mBase = m.M
	if v10 != int32(-1) {
		m.G0 = v7 + int32(160)
		return
	} else {
		v14 = int32(0)
		v16 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, l0, int32(8623547), v14, v14)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v16 == int32(0) {
				m.G0 = v7 + int32(160)
				return
			} else {
				v21 = v7 + int32(12)
				base.MemoryFill(m, v21, int32(0), int32(140))
				v27 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v21)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8910137)
					v33 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v27, v7+int32(156))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						v46 = int32(m.ExcTag)
						v47 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v50 = F__ZN2ib4warnD2Ev(m, v27)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
						} else {
							{
								m.ExcTag = uint32(v46)
								m.ExcVals[0] = uint64(v47)
								m.ExcPending = 1
							}
						}
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v37 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v33, v7+int32(152))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							v46 = int32(m.ExcTag)
							v47 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v50 = F__ZN2ib4warnD2Ev(m, v27)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
							} else {
								{
									m.ExcTag = uint32(v46)
									m.ExcVals[0] = uint64(v47)
									m.ExcPending = 1
								}
							}
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8911146)
							v43 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v37, v7+int32(156))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								v46 = int32(m.ExcTag)
								v47 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v50 = F__ZN2ib4warnD2Ev(m, v27)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
								} else {
									{
										m.ExcTag = uint32(v46)
										m.ExcVals[0] = uint64(v47)
										m.ExcPending = 1
									}
								}
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v61 = F__ZN2ib4warnD2Ev(m, v27)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return
								} else {
									m.G0 = v7 + int32(160)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z16pars_select_listPvP10sym_node_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584724, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 52, 4)))
	v7 = F__Z15sel_node_createP16mem_block_info_t(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = l0
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v14 = l1
	goto L6
L4:
	;
	goto L5
L5:
	;
	return v7
L6:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4)))
	if v21 != 0 {
		v14 = v21
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
}
func F__Z16tc_release_tableP5TABLE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
	v12 = F___pthread_mutex_lock(m, v7+v8<<(uint(int32(6))%32))
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
	if v13 != 0 {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 527, 1))))
		if v14&int32(1) == int32(0) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 232, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 392, 1))))
			if v25 != 0 {
				v33 = v22
				v38 = v33 + v8<<(uint(int32(6))%32)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v39 - int32(1)
				v43 = F___pthread_mutex_unlock(m, v38)
				mBase = m.M
				F__ZL15tc_remove_tableP5TABLE(m, l0)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return
				} else {
					return
				}
			} else {
				v28 = v22 + v8<<(uint(int32(6))%32)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749724, 0, 4)))
				if base.Ui32(v29) <= base.Ui32(v31) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 232, 4)))
					v51 = v48 + v8*int32(68)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 568, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52
					v55 = v51 + int32(568)
					if v52 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = l0 + int32(8)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v55
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v62
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v61
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = l0 + int32(24)
					v69 = F___pthread_mutex_unlock(m, v28)
					mBase = m.M
					return
				} else {
					v33 = v22
					v38 = v33 + v8<<(uint(int32(6))%32)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v39 - int32(1)
					v43 = F___pthread_mutex_unlock(m, v38)
					mBase = m.M
					F__ZL15tc_remove_tableP5TABLE(m, l0)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
			v33 = v20
			v38 = v33 + v8<<(uint(int32(6))%32)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v39 - int32(1)
			v43 = F___pthread_mutex_unlock(m, v38)
			mBase = m.M
			F__ZL15tc_remove_tableP5TABLE(m, l0)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
		v33 = v20
		v38 = v33 + v8<<(uint(int32(6))%32)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v39 - int32(1)
		v43 = F___pthread_mutex_unlock(m, v38)
		mBase = m.M
		F__ZL15tc_remove_tableP5TABLE(m, l0)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return
		} else {
			return
		}
	}
}
func F__Z16xid_cache_insertP5xid_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = int32(2)
	v11 = F_lf_pinbox_get_pins(m, int32(27750008))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		if v11 != 0 {
			v16 = F_lf_hash_insert(m, int32(27749988), v11, v5+int32(4))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				switch v16 {
				case 0:
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
					v21 = base.AtomicRmwAdd32(m, v18, int32(0), int32(536870912))
				default:
				}
				F_lf_pinbox_put_pins(m, v11)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					m.G0 = v5 + int32(16)
					return
				}
			}
		} else {
			m.G0 = v5 + int32(16)
			return
		}
	}
}
