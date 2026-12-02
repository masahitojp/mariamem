package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9READ_INFO17read_fixed_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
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
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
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
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v347 int64
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v364 int32
	_ = v364
	var v375 int32
	_ = v375
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = int32(1)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))))
	if v19 != 0 {
		v375 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v375
L2:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101, 1))))
	if v20 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101, 1))) = uint8(v23)
	v25 = F__ZN9READ_INFO20find_start_of_fieldsEv(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v29
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if v32 == int64(0) {
		v352 = int32(0)
		goto L9
	} else {
		goto L10
	}
L6:
	;
	return int32(0)
L7:
	;
	if v25 != 0 {
		v375 = v18
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v364
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v352 + v364
	v375 = v29
	goto L1
L10:
	;
	v36 = l0 + int32(24)
	v38 = l0 + int32(120)
	goto L11
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v52 != v53 {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v352 = v348
	goto L9
L13:
	;
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if base.Ui64(base.I64_extend_i32_u(v348)) < base.Ui64(v347) {
		goto L11
	} else {
		goto L82
	}
L14:
	;
	v313 = base.I32_extend8_s(v312)
	switch v313 - int32(48) {
	case 0:
		goto L77
	default:
		goto L74
	case 30:
		goto L75
	case 42:
		goto L76
	case 50:
		goto L78
	case 62:
		v325 = int32(10)
		goto L73
	case 66:
		goto L79
	case 68:
		goto L80
	}
L15:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v116 != v73 {
		goto L38
	} else {
		goto L39
	}
L16:
	;
	v105 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v105)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))) = uint8(v105)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v109 + v111
	v375 = base.B2i32(v111 == int32(0))
	goto L1
L17:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v73 != v74 {
		goto L15
	} else {
		goto L27
	}
L18:
	;
	if v69 == int32(-2147483648) {
		goto L16
	} else {
		goto L26
	}
L19:
	;
	v56 = v52 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v69 = v58
	goto L18
L20:
	;
	goto L21
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v59 != v60 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v59 + int32(1)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v73 = v65
	goto L17
L23:
	;
	goto L24
L24:
	;
	v66 = F__my_b_get(m, v38)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	v69 = v66
	goto L18
L26:
	;
	v73 = v69
	goto L17
L27:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v76 != v77 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v93 != int32(-2147483648) {
		v312 = v93
		goto L14
	} else {
		goto L36
	}
L29:
	;
	v80 = v76 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v93 = v82
	goto L28
L30:
	;
	goto L31
L31:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v83 != v84 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83 + int32(1)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v312 = v89
	goto L14
L33:
	;
	goto L34
L34:
	;
	v90 = F__my_b_get(m, v38)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v93 = v90
	goto L28
L36:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 13, 1))) = uint8(v96)
	v101 = F__ZN6String6appendEPKcm(m, v36, v16+int32(13), int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	goto L16
L38:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))) = uint8(v73)
	v310 = F__ZN6String6appendEPKcm(m, v36, v16+int32(15), int32(1))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L6
	} else {
		goto L71
	}
L39:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v118) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v188 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v154
	if base.Ui32(v125) < base.Ui32(int32(2)) {
		goto L38
	} else {
		goto L60
	}
L41:
	;
	v185 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v185)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v352 = v187
	goto L9
L42:
	;
	if v125 != v118 {
		goto L40
	} else {
		goto L59
	}
L43:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v125 = int32(1)
	v127 = int32(0)
	goto L46
L44:
	;
	goto L45
L45:
	;
	if v118 == int32(1) {
		goto L41
	} else {
		goto L58
	}
L46:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v137 != v138 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L41
L48:
	;
	v155 = v125 + v121
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v154 != v156 {
		goto L42
	} else {
		goto L56
	}
L49:
	;
	v141 = v137 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v141
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v154 = v143
	goto L48
L50:
	;
	goto L51
L51:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v144 != v145 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v144 + int32(1)
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	v154 = v150
	goto L48
L53:
	;
	goto L54
L54:
	;
	v151 = F__my_b_get(m, v38)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v154 = v151
	goto L48
L56:
	;
	v158 = int32(1)
	v161 = v125 + v158
	if v118 != v161 {
		v125 = v161
		v127 = v127 + v158
		goto L46
	} else {
		goto L57
	}
L57:
	;
	goto L47
L58:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v165 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))) = int32(0)
	goto L38
L59:
	;
	goto L41
L60:
	;
	if (v125-int32(1))&int32(3) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v203 = v125
	v204 = v127 & int32(3)
	goto L64
L62:
	;
	v227 = v125
	v236 = v155
	goto L63
L63:
	;
	if base.Ui32(v125-int32(2)) < base.Ui32(int32(3)) {
		goto L38
	} else {
		goto L67
	}
L64:
	;
	v214 = int32(1)
	v215 = v203 - v214
	v216 = v215 + v121
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v218 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v217
	v224 = v204 - v214
	if v224 != 0 {
		v203 = v215
		v204 = v224
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v227 = v215
	v236 = v216
	goto L63
L66:
	;
	goto L65
L67:
	;
	v245 = v236 - int32(4)
	v246 = v227
	goto L68
L68:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(3))), 0, 1))))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v261 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v260 + v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v259
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(2))), 0, 1))))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v268 + v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v267
	v273 = int32(1)
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v273)), 0, 1))))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v276 + v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))) = v275
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v282 + v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v281
	v290 = v246 - v261
	if base.Ui32(v273) < base.Ui32(v290) {
		v245 = v245 - v261
		v246 = v290
		goto L68
	} else {
		goto L70
	}
L69:
	;
	goto L38
L70:
	;
	goto L69
L71:
	;
	goto L13
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 14, 1))) = uint8(v327)
	v332 = F__ZN6String6appendEPKcm(m, v36, v16+int32(14), int32(1))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L6
	} else {
		goto L81
	}
L73:
	;
	v327 = v325
	goto L72
L74:
	;
	v325 = v313
	goto L73
L75:
	;
	v323 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 110, 1))) = uint8(v323)
	goto L74
L76:
	;
	v327 = int32(26)
	goto L72
L77:
	;
	v327 = int32(0)
	goto L72
L78:
	;
	v327 = int32(8)
	goto L72
L79:
	;
	v327 = int32(13)
	goto L72
L80:
	;
	v327 = int32(9)
	goto L72
L81:
	;
	goto L13
L82:
	;
	goto L12
}
