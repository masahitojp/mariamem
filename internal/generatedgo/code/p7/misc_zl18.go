package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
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
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v365 int32
	_ = v365
	v15 = m.G0
	v17 = v15 - int32(112)
	m.G0 = v17
	v20 = l3 + int32(4)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l8 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v17 + int32(112)
	return v365
L4:
	;
	v365 = int32(0)
	goto L3
L5:
	;
	v107 = int32(1)
	v114 = F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej(m, v22, l4, v17+int32(32), v107, v17+int32(108), int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L47
	}
L6:
	;
	if v25 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 29, 1))))
	if v31 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if int32(0) < v40 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v40 = v34
	goto L8
L10:
	;
	goto L11
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int64)(m, v22)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v40 = base.I32_wrap_i64(v37)
	goto L8
L13:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	if v94 != int32(3) {
		goto L43
	} else {
		goto L44
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v40 <= v44 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v48 = v17 + int32(32)
	v50 = F_longlong10_to_str(m, base.I64_extend_i32_s(v40), v48, int32(-10))
	mBase = m.M
	goto L18
L17:
	;
	goto L16
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4)))
	switch v53 - int32(1) {
	case 0, 1:
		v77 = int32(8718414)
		goto L20
	case 2:
		goto L41
	case 3, 4:
		goto L39
	case 5:
		goto L38
	case 6:
		goto L40
	case 7:
		goto L37
	case 8:
		goto L36
	case 9:
		goto L35
	case 10:
		goto L34
	case 11:
		goto L31
	case 12:
		goto L32
	case 13:
		goto L33
	case 14:
		goto L30
	case 15:
		goto L29
	case 16:
		goto L28
	case 17:
		goto L27
	case 18:
		goto L26
	case 19:
		goto L25
	case 20:
		goto L24
	case 21:
		goto L23
	case 22:
		goto L22
	default:
		goto L21
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v48
	F_my_error(m, int32(1054), int32(0), v17+int32(16))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L42
	}
L20:
	;
	v79 = v77
	goto L19
L21:
	;
	v77 = int32(8749509)
	goto L20
L22:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7176, 4)))
	v79 = v75
	goto L19
L23:
	;
	v79 = int32(8794751)
	goto L19
L24:
	;
	v79 = int32(8749295)
	goto L19
L25:
	;
	v79 = int32(8750676)
	goto L19
L26:
	;
	v79 = int32(8775327)
	goto L19
L27:
	;
	v79 = int32(8719622)
	goto L19
L28:
	;
	v79 = int32(8767042)
	goto L19
L29:
	;
	v79 = int32(8719562)
	goto L19
L30:
	;
	v79 = int32(8777234)
	goto L19
L31:
	;
	v79 = int32(8736482)
	goto L19
L32:
	;
	v79 = int32(8774241)
	goto L19
L33:
	;
	v79 = int32(8767672)
	goto L19
L34:
	;
	v79 = int32(8747878)
	goto L19
L35:
	;
	v79 = int32(8729411)
	goto L19
L36:
	;
	v79 = int32(8775650)
	goto L19
L37:
	;
	v79 = int32(8754702)
	goto L19
L38:
	;
	v79 = int32(8757505)
	goto L19
L39:
	;
	v79 = int32(8719631)
	goto L19
L40:
	;
	v79 = int32(8730367)
	goto L19
L41:
	;
	v79 = int32(8780549)
	goto L19
L42:
	;
	v365 = int32(1)
	goto L3
L43:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l0+int32(184), v20, v99, v100)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l1 + v40<<(uint(int32(2))%32) - int32(4)
	v104 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 2))) = uint16(v104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = v40
	goto L4
L46:
	;
	goto L45
L47:
	;
	if v114 == int32(0) {
		v365 = v107
		goto L3
	} else {
		goto L48
	}
L48:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	if v119 != v114 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v282)
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 68, 1))))
	if v284&int32(4) == v282 {
		goto L108
	} else {
		goto L109
	}
L50:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 208, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 128, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4)))
	switch v245 - int32(1) {
	case 0, 1:
		v269 = int32(8718414)
		goto L85
	case 2:
		goto L106
	case 3, 4:
		goto L104
	case 5:
		goto L103
	case 6:
		goto L105
	case 7:
		goto L102
	case 8:
		goto L101
	case 9:
		goto L100
	case 10:
		goto L99
	case 11:
		goto L96
	case 12:
		goto L97
	case 13:
		goto L98
	case 14:
		goto L95
	case 15:
		goto L94
	case 16:
		goto L93
	case 17:
		goto L92
	case 18:
		goto L91
	case 19:
		goto L90
	case 20:
		goto L89
	case 21:
		goto L88
	case 22:
		goto L87
	default:
		goto L86
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = int32(0)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4)))
	if v123 == int32(2) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	if l8 == int32(0) {
		v280 = v22
		goto L49
	} else {
		goto L81
	}
L54:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 1))))
	if v126&int32(4) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v143 = v22
	goto L56
L56:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 112, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int32)(m, v143)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L65
	}
L57:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 44, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32, int32, int32) int32)(m, v22, l0, v131)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L1
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 696, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32, int32) int32)(m, v22, int32(1))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L62
	}
L60:
	;
	if v134 != 0 {
		v365 = v107
		goto L3
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	if v139 != 0 {
		v365 = v107
		goto L3
	} else {
		goto L63
	}
L63:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v143 = v142
	goto L56
L64:
	;
	v201 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v201)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l1 + v203<<(uint(int32(2))%32)
	goto L4
L65:
	;
	v150 = int32(0)
	if base.B2i32(v146 != int32(12))&base.B2i32(l6&base.B2i32(v146 == v150) == v150) != 0 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v156 = int32(0)
	v163 = F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb(m, l0, v143, l2, v156, v156, v17+int32(28), int32(2), v156, v156)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L1
	} else {
		goto L67
	}
L67:
	;
	if v163 == int32(0) {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559788, 0, 4)))
	if v163 == v168 {
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559792, 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 112, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	if v171 != v163 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if v175 != 0 {
		goto L50
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	if v175 != int32(12) {
		goto L50
	} else {
		goto L77
	}
L74:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 152, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 144, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32) int32)(m, v179, v163)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L75
	}
L75:
	;
	if v182 != 0 {
		goto L64
	} else {
		goto L76
	}
L76:
	;
	goto L50
L77:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 112, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32) int32)(m, v186)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L1
	} else {
		goto L78
	}
L78:
	;
	if v189 != int32(12) {
		goto L50
	} else {
		goto L79
	}
L79:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 152, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 152, 4)))
	if v194 != v196 {
		goto L50
	} else {
		goto L80
	}
L80:
	;
	goto L64
L81:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v219 = F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej(m, v22, l5, v17+int32(32), int32(1), v17+int32(108), v216-v217)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	if v219 == v222 {
		v280 = v22
		goto L49
	} else {
		goto L83
	}
L83:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v225 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v225)
	v227 = int32(2)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l1 + v224<<(uint(v227)%32) + (v230^int32(-1))<<(uint(v227)%32)
	v365 = int32(0)
	goto L3
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v242
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1052), v241, v17)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L1
	} else {
		goto L107
	}
L85:
	;
	v271 = v269
	goto L84
L86:
	;
	v269 = int32(8749509)
	goto L85
L87:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7176, 4)))
	v271 = v267
	goto L84
L88:
	;
	v271 = int32(8794751)
	goto L84
L89:
	;
	v271 = int32(8749295)
	goto L84
L90:
	;
	v271 = int32(8750676)
	goto L84
L91:
	;
	v271 = int32(8775327)
	goto L84
L92:
	;
	v271 = int32(8719622)
	goto L84
L93:
	;
	v271 = int32(8767042)
	goto L84
L94:
	;
	v271 = int32(8719562)
	goto L84
L95:
	;
	v271 = int32(8777234)
	goto L84
L96:
	;
	v271 = int32(8736482)
	goto L84
L97:
	;
	v271 = int32(8774241)
	goto L84
L98:
	;
	v271 = int32(8767672)
	goto L84
L99:
	;
	v271 = int32(8747878)
	goto L84
L100:
	;
	v271 = int32(8729411)
	goto L84
L101:
	;
	v271 = int32(8775650)
	goto L84
L102:
	;
	v271 = int32(8754702)
	goto L84
L103:
	;
	v271 = int32(8757505)
	goto L84
L104:
	;
	v271 = int32(8719631)
	goto L84
L105:
	;
	v271 = int32(8730367)
	goto L84
L106:
	;
	v271 = int32(8780549)
	goto L84
L107:
	;
	v280 = v143
	goto L49
L108:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 44, 4)))
	v293 = m.T0[v292].(func(*base.Module, int32, int32, int32) int32)(m, v280, l0, v290)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L1
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v296 = int32(1)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 696, 4)))
	v300 = m.T0[v299].(func(*base.Module, int32, int32) int32)(m, v280, v296)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L113
	}
L111:
	;
	if v293 != 0 {
		v365 = int32(1)
		goto L3
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	if v300 != 0 {
		v365 = v296
		goto L3
	} else {
		goto L114
	}
L114:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 556, 4)))
	if v303 == int32(5) {
		v365 = v296
		goto L3
	} else {
		goto L115
	}
L115:
	;
	v306 = int32(0)
	if l7 == v306 {
		v365 = v306
		goto L3
	} else {
		goto L116
	}
L116:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	goto L117
L117:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v314 = F_alloc_root(m, v312, int32(8))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v314 != 0 {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L1
	} else {
		goto L121
	}
L120:
	;
	goto L118
L121:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L122:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = v322
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if l5 == v325 {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	goto L124
L124:
	;
	v336 = l1 + v311<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v310
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 112, 4)))
	v340 = m.T0[v339].(func(*base.Module, int32) int32)(m, v310)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L1
	} else {
		goto L128
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v314
	goto L127
L126:
	;
	goto L127
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v314
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v329 + int32(1)
	goto L124
L128:
	;
	if v340 == int32(2) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v344 != int32(18584248) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v336
	v365 = v306
	goto L3
L132:
	;
	v350 = v344 + int32(4)
	goto L134
L133:
	;
	v350 = int32(0)
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 124, 4))) = v350
	goto L131
}
func F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v181 int64
	_ = v181
	var v186 int32
	_ = v186
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v251 int64
	_ = v251
	var v254 int64
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v293 int32
	_ = v293
	var v297 int64
	_ = v297
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v325 int32
	_ = v325
	var v330 int64
	_ = v330
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v417 int64
	_ = v417
	var v423 int32
	_ = v423
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v24 = v22 << (uint(int64(32)) % 64)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v454
L2:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v113 != int32(-764815867) {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	if v63 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	goto L3
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v30 = v29
	v34 = v28
	goto L8
L6:
	;
	goto L7
L7:
	;
	v63 = int32(0)
	goto L4
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(4))), 0, 4)))
	v39 = v37 & int32(-17)
	if base.B2i32(v39 != int32(2))&base.B2i32(int32(4) != v39) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	if v47 == v24 {
		v63 = v46
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v53 = v34 - int32(1)
	if v53 != 0 {
		v30 = v30 + int32(8)
		v34 = v53
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	goto L9
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v67&int32(16) != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	v111 = v63
	goto L2
L18:
	;
	goto L20
L19:
	;
	goto L21
L20:
	;
	v85 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v24, int32(4), int32(0), int32(16), l3, v20+int32(12))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	return int32(0)
L25:
	;
	if v85 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v454 = v91
	goto L1
L27:
	;
	goto L28
L28:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 168, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 38, 4)))
	v100 = int32(8)
	if v92 == int32(base.Ui32((v94^base.I32_rotr(v94, int32(16)))&int32(-16711936))>>(uint(v100)%32))^base.I32_rotr(v94, v100) {
		v111 = v85
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v454 = int32(37)
	goto L1
L30:
	;
	v116 = F__ZNK11fil_space_t13set_corruptedEv(m, l0)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L24
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v120&int32(16) != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v454 = int32(37)
	goto L1
L34:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v154 = int32(base.Ui32(int32(524288))>>(uint(v149)%32))<<(uint(int32(2))%32) - int32(-64)
	if base.Ui32(int32(14)) <= base.Ui32(v149) {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v127 = v120&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v127) {
		v145 = int32(-60)
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v137 = int32(base.Ui32(v120)>>(uint(int32(1))%32)) & int32(7)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v137 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(int32(1))%32))), 16873244, 2))))
	v145 = v132
	goto L34
L39:
	;
	v141 = int32(512) << (uint(v137) % 32)
	goto L41
L40:
	;
	v141 = v140
	goto L41
L41:
	;
	v145 = v141 - int32(60)
	goto L34
L42:
	;
	v157 = int32(192)
	goto L44
L43:
	;
	v157 = v154
	goto L44
L44:
	;
	v158 = base.I32_div_u_s(v145, v157)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(v157) <= base.Ui32(v145) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if base.Ui32(int32(14)) <= base.Ui32(v236) {
		goto L57
	} else {
		goto L58
	}
L46:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v168 = v161 + int32(50)
	v169 = int32(0)
	goto L49
L47:
	;
	goto L48
L48:
	;
	v207 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, v111, int32(118), l2, int32(38), v159, l3)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L24
	} else {
		goto L53
	}
L49:
	;
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
	if v181 == int64(0) {
		v232 = v154
		v236 = v149
		v238 = v161
		goto L45
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	v186 = v169 + int32(1)
	if base.Ui32(v186) < base.Ui32(v158) {
		v168 = v168 + v157
		v169 = v186
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v207
	if v207 != 0 {
		v454 = v207
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v212 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, v111, int32(134), l2, int32(38), v159, l3)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L24
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v212
	if v212 != 0 {
		v454 = v212
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v232 = int32(base.Ui32(int32(524288))>>(uint(v217)%32))<<(uint(int32(2))%32) - int32(-64)
	v236 = v217
	v238 = v223
	goto L45
L57:
	;
	v244 = int32(192)
	goto L59
L58:
	;
	v244 = v232
	goto L59
L59:
	;
	if v244 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	base.MemoryFill(m, l1, int32(0), v244)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v251) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v325&int32(1) == int32(0) {
		goto L81
	} else {
		goto L82
	}
L64:
	;
	v254 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(16), 8))), uint64(v254))
	goto L63
L65:
	;
	goto L66
L66:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v259 = v257 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v259)
	if v257&int32(3) == int32(1) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	goto L63
L68:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v265 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v273 = v270
	v274 = v265 << (uint(int32(3)) % 32)
	goto L70
L70:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	if v277 != l2 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L67
L72:
	;
	v309 = int32(8)
	v312 = v274 - v309
	if v312 != 0 {
		v273 = v273 + v309
		v274 = v312
		goto L70
	} else {
		goto L80
	}
L73:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(4))), 0, 4)))
	if v281&int32(6) == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	if v281&int32(16) != 0 {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(4))), 0, 4))) = v281 | int32(16)
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v293&int32(8) != 0 {
		goto L67
	} else {
		goto L76
	}
L76:
	;
	v297 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(16), 8)))))
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v297) < base.Ui64(int64(2)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v305 = int32(8)
	goto L79
L78:
	;
	v305 = int32(0)
	goto L79
L79:
	;
	v306 = v298&int32(247) | v305
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v306)
	goto L63
L80:
	;
	goto L71
L81:
	;
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.Ui32(v244) < base.Ui32(int32(16512)) {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v386) {
		goto L96
	} else {
		goto L97
	}
L84:
	;
	v336 = int32(3)
	goto L86
L85:
	;
	v336 = int32(4)
	goto L86
L86:
	;
	v338 = base.B2i32(base.Ui32(v244) < base.Ui32(int32(128)))
	if base.Ui32(v244) < base.Ui32(int32(128)) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v339 = int32(2)
	goto L89
L88:
	;
	v339 = v336
	goto L89
L89:
	;
	v340 = l1 - v238
	v341 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v330, l2, v339, v340)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L24
	} else {
		goto L90
	}
L90:
	;
	if base.Ui32(v244) < base.Ui32(int32(128)) {
		v366 = v341
		v367 = v232
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v368 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 1, 1))) = uint8(v368)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))) = uint8(v367)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 516, 4))) = v366 - v371 - int32(6)
	v376 = v244 + v340
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v376)
	goto L83
L92:
	;
	if base.Ui32(v244) <= base.Ui32(int32(16511)) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v345 = int32(128)
	v346 = v244 - v345
	v350 = int32(base.Ui32(v346)>>(uint(int32(8))%32)) | v345
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))) = uint8(v350)
	v366 = v341 + int32(1)
	v367 = v346
	goto L91
L94:
	;
	goto L95
L95:
	;
	v355 = v244 - int32(16512)
	v357 = int32(base.Ui32(v355) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 1, 1))) = uint8(v357)
	v362 = int32(base.Ui32(v355)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))) = uint8(v362)
	v366 = v341 + int32(2)
	v367 = v355
	goto L91
L96:
	;
	v394 = int32(192)
	goto L98
L97:
	;
	v394 = int32(base.Ui32(int32(524288))>>(uint(v386)%32))<<(uint(int32(2))%32) - int32(-64)
	goto L98
L98:
	;
	v395 = base.I32_div_u_s(v145, v394)
	if base.Ui32(v394) <= base.Ui32(v145) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v404 = v397 + int32(50)
	v405 = int32(0)
	goto L102
L100:
	;
	goto L101
L101:
	;
	v444 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, v111, int32(134), l2, int32(38), v159, l3)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L24
	} else {
		goto L108
	}
L102:
	;
	v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
	if v417 != int64(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L101
L104:
	;
	v454 = int32(0)
	goto L1
L105:
	;
	goto L106
L106:
	;
	v423 = v405 + int32(1)
	if base.Ui32(v423) < base.Ui32(v395) {
		v404 = v404 + v394
		v405 = v423
		goto L102
	} else {
		goto L107
	}
L107:
	;
	goto L103
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v444
	if v444 != 0 {
		v454 = v444
		goto L1
	} else {
		goto L109
	}
L109:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v448 = F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t(m, l0, v447, l3)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L24
	} else {
		goto L110
	}
L110:
	;
	v454 = v448
	goto L1
}
func F__ZL18join_ft_read_firstP13st_join_table(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 404, 4)))
	if v7 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
		v12 = F__ZN7handler13ha_index_initEjb(m, v6, v10, int32(1))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v60 = F__Z12report_errorP5TABLEi(m, v5, v12)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
				v17 = v16
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 264, 4)))
				v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 284, 4)))
					v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, v22, v23)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v26 == int32(0) {
							v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 367, 1))))
							if v32 != 0 {
								v33 = int32(456)
							} else {
								v33 = int32(448)
							}
							v34 = v22 + v33
							v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v35 + int64(1)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
							if v40 == int32(0) {
								v49 = v39
								v50 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 472, 4))) = v50
								return v50
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
								if v23 != v43 {
									v49 = v39
									v50 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 472, 4))) = v50
									return v50
								} else {
									v46 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v39, v22, int32(0))
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
										v49 = v48
										v50 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 472, 4))) = v50
										return v50
									}
								}
							}
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 472, 4))) = int32(2)
							v57 = F__Z12report_errorP5TABLEi(m, v5, v26)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								return v57
							}
						}
					}
				}
			}
		}
	} else {
		v17 = v6
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 264, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 284, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, v22, v23)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 == int32(0) {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 367, 1))))
					if v32 != 0 {
						v33 = int32(456)
					} else {
						v33 = int32(448)
					}
					v34 = v22 + v33
					v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v35 + int64(1)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
					if v40 == int32(0) {
						v49 = v39
						v50 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 472, 4))) = v50
						return v50
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
						if v23 != v43 {
							v49 = v39
							v50 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 472, 4))) = v50
							return v50
						} else {
							v46 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v39, v22, int32(0))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
								v49 = v48
								v50 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 472, 4))) = v50
								return v50
							}
						}
					}
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 472, 4))) = int32(2)
					v57 = F__Z12report_errorP5TABLEi(m, v5, v26)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						return v57
					}
				}
			}
		}
	}
}
func F__ZL18join_read_last_keyP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 404, 4)))
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v173
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 368, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10364, 4))) = int32(0)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 1))))
	v21 = F__ZN7handler13ha_index_initEjb(m, v17, v19, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v21 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v27 = F__Z12report_errorP5TABLEi(m, v16, v21)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v173 = int32(1)
	goto L1
L8:
	;
	v173 = int32(-1)
	goto L1
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10364, 4))) = v33
	v173 = int32(-1)
	goto L1
L10:
	;
	v40 = v36
	v41 = int32(1)
	v48 = v37
	goto L13
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10364, 4))) = v33
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	if v90 != 0 {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	v53 = v41
	goto L15
L14:
	;
	goto L12
L15:
	;
	v63 = v53 << (uint(int32(1)) % 32)
	if v53&v50 != 0 {
		v53 = v63
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v65 = F__ZN9store_key4copyEP3THD(m, v48, v32)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	if v65&int32(1) != 0 {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	if v69&v53 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 1))))
	if v72 != 0 {
		goto L9
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v75 != 0 {
		v40 = v40 + int32(4)
		v41 = v63
		v48 = v75
		goto L13
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	goto L14
L25:
	;
	v92 = int32(1)
	v103 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v90-v92))%64))^int32(-1))<<(uint(v92)%32) | v92
	goto L27
L26:
	;
	v103 = int32(0)
	goto L27
L27:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32, int32) int32)(m, v88, v89, v103)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	if v106 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v108 = F__Z12report_errorP5TABLEi(m, v16, v106)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L4
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v112
	v114 = int32(0)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	if v116 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L8
L33:
	;
	v118 = int32(1)
	v129 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v116-v118))%64))^int32(-1))<<(uint(v118)%32) | v118
	goto L35
L34:
	;
	v129 = v114
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v129
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 260, 4)))
	m.T0[v136].(func(*base.Module, int32, int32, int32))(m, v133, v14, int32(1))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	if v142 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v144 = int32(1)
	v155 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v142-v144))%64))^int32(-1))<<(uint(v144)%32) | v144
	goto L39
L38:
	;
	v155 = v114
	goto L39
L39:
	;
	v157 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v139, v140, v141, v155, int32(6))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	if v157 == int32(0) {
		v173 = v157
		goto L1
	} else {
		goto L41
	}
L41:
	;
	switch v157 - int32(120) {
	case 0, 17:
		goto L8
	default:
		goto L42
	}
L42:
	;
	v163 = F__Z12report_errorP5TABLEi(m, v16, v157)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v173 = v163
	goto L1
}
func F__ZL18log_resize_acquirev(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v211 int64
	_ = v211
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v320 int32
	_ = v320
	var v337 int32
	_ = v337
	v4 = m.G0
	goto L1
L1:
	;
	goto L4
L2:
	;
	return
L3:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L128
	} else {
		goto L129
	}
L4:
	;
	goto L6
L5:
	;
	goto L52
L6:
	;
	v8 = int32(27744040)
	v11 = F___pthread_rwlock_trywrlock(m, v8)
	mBase = m.M
	if v11 != int32(10) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v81 = int32(0)
	v82 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v85 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	goto L34
L9:
	;
	goto L7
L10:
	;
	goto L9
L11:
	;
	v16 = int32(-100)
	goto L12
L12:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v18 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v31 = F___pthread_rwlock_trywrlock(m, v8)
	mBase = m.M
	if v31 != int32(10) {
		goto L10
	} else {
		goto L20
	}
L14:
	;
	goto L13
L15:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v21 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v22 = base.AtomicFence(m)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v23 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v26 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v27 = base.AtomicFence(m)
	v29 = v16 + int32(2)
	if v29 != 0 {
		v16 = v29
		goto L12
	} else {
		goto L19
	}
L19:
	;
	goto L14
L20:
	;
	goto L21
L21:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v37 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L10
L23:
	;
	v71 = F___pthread_rwlock_trywrlock(m, v8)
	mBase = m.M
	if v71 == int32(10) {
		goto L21
	} else {
		goto L33
	}
L24:
	;
	goto L25
L25:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v47 = base.AtomicRmwCmpxchg32(m, v8, int32(4), v43, v43+int32(1))
	if v43 != v47 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v50 = v37 | int32(-2147483648)
	v52 = base.AtomicRmwCmpxchg32(m, v8, int32(0), v37, v50)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v54 = F___timedwait(m, v8, v50)
	mBase = m.M
	goto L28
L27:
	;
	goto L26
L28:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v62 = base.AtomicRmwCmpxchg32(m, v8, int32(4), v58, v58-int32(1))
	if v58 != v62 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	if v54 == int32(0) {
		goto L23
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	if v54 != int32(27) {
		goto L10
	} else {
		goto L32
	}
L32:
	;
	goto L23
L33:
	;
	goto L22
L34:
	;
	v86 = int32(27744040)
	goto L38
L35:
	;
	v129 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743872), v82+v85&int64(8589934591)+int64(1), int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L3
	} else {
		goto L50
	}
L37:
	;
	goto L35
L38:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v98 = int32(1)
	v102 = v97 & int32(2147483647)
	if v102 != v98 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v109 != 0 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v105 = v97 - v98
	goto L42
L41:
	;
	v105 = int32(0)
	goto L42
L42:
	;
	if v102 != int32(2147483647) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v109 = v105
	goto L45
L44:
	;
	v109 = int32(0)
	goto L45
L45:
	;
	v111 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v97, v109)
	if v111 != v97 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	goto L37
L48:
	;
	v113 = int32(0)
	if base.B2i32(v96 == v113)&base.B2i32(v113 <= v97) != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v86, v102)
	mBase = m.M
	goto L47
L50:
	;
	if v129 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	goto L5
L52:
	;
	goto L54
L53:
	;
	goto L100
L54:
	;
	v134 = int32(27744040)
	v137 = F___pthread_rwlock_trywrlock(m, v134)
	mBase = m.M
	if v137 != int32(10) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v207 = int32(0)
	v208 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v211 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	goto L82
L57:
	;
	goto L55
L58:
	;
	goto L57
L59:
	;
	v142 = int32(-100)
	goto L60
L60:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v144 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v157 = F___pthread_rwlock_trywrlock(m, v134)
	mBase = m.M
	if v157 != int32(10) {
		goto L58
	} else {
		goto L68
	}
L62:
	;
	goto L61
L63:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v147 != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v148 = base.AtomicFence(m)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v149 == int32(0) {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v152 != 0 {
		goto L62
	} else {
		goto L66
	}
L66:
	;
	v153 = base.AtomicFence(m)
	v155 = v142 + int32(2)
	if v155 != 0 {
		v142 = v155
		goto L60
	} else {
		goto L67
	}
L67:
	;
	goto L62
L68:
	;
	goto L69
L69:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v163 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L58
L71:
	;
	v197 = F___pthread_rwlock_trywrlock(m, v134)
	mBase = m.M
	if v197 == int32(10) {
		goto L69
	} else {
		goto L81
	}
L72:
	;
	goto L73
L73:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v173 = base.AtomicRmwCmpxchg32(m, v134, int32(4), v169, v169+int32(1))
	if v169 != v173 {
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v176 = v163 | int32(-2147483648)
	v178 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v163, v176)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v180 = F___timedwait(m, v134, v176)
	mBase = m.M
	goto L76
L75:
	;
	goto L74
L76:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v188 = base.AtomicRmwCmpxchg32(m, v134, int32(4), v184, v184-int32(1))
	if v184 != v188 {
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v180 == int32(0) {
		goto L71
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	if v180 != int32(27) {
		goto L58
	} else {
		goto L80
	}
L80:
	;
	goto L71
L81:
	;
	goto L70
L82:
	;
	v212 = int32(27744040)
	goto L86
L83:
	;
	v255 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743936), v208+v211&int64(8589934591)+int64(1), int32(0))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L3
	} else {
		goto L98
	}
L85:
	;
	goto L83
L86:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v224 = int32(1)
	v228 = v223 & int32(2147483647)
	if v228 != v224 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v235 != 0 {
		goto L95
	} else {
		goto L96
	}
L88:
	;
	v231 = v223 - v224
	goto L90
L89:
	;
	v231 = int32(0)
	goto L90
L90:
	;
	if v228 != int32(2147483647) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v235 = v231
	goto L93
L92:
	;
	v235 = int32(0)
	goto L93
L93:
	;
	v237 = base.AtomicRmwCmpxchg32(m, v212, int32(0), v223, v235)
	if v237 != v223 {
		goto L86
	} else {
		goto L94
	}
L94:
	;
	goto L87
L95:
	;
	goto L85
L96:
	;
	v239 = int32(0)
	if base.B2i32(v222 == v239)&base.B2i32(v239 <= v223) != 0 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	F___wasilibc_futex_wake_wasix(m, v212, v228)
	mBase = m.M
	goto L95
L98:
	;
	if v255 != 0 {
		goto L52
	} else {
		goto L99
	}
L99:
	;
	goto L53
L100:
	;
	v257 = int32(27744040)
	v260 = F___pthread_rwlock_trywrlock(m, v257)
	mBase = m.M
	if v260 != int32(10) {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	goto L2
L103:
	;
	goto L101
L104:
	;
	goto L103
L105:
	;
	v265 = int32(-100)
	goto L106
L106:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v267 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v280 = F___pthread_rwlock_trywrlock(m, v257)
	mBase = m.M
	if v280 != int32(10) {
		goto L104
	} else {
		goto L114
	}
L108:
	;
	goto L107
L109:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v270 != 0 {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v271 = base.AtomicFence(m)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v272 == int32(0) {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v275 != 0 {
		goto L108
	} else {
		goto L112
	}
L112:
	;
	v276 = base.AtomicFence(m)
	v278 = v265 + int32(2)
	if v278 != 0 {
		v265 = v278
		goto L106
	} else {
		goto L113
	}
L113:
	;
	goto L108
L114:
	;
	goto L115
L115:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v286 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L104
L117:
	;
	v320 = F___pthread_rwlock_trywrlock(m, v257)
	mBase = m.M
	if v320 == int32(10) {
		goto L115
	} else {
		goto L127
	}
L118:
	;
	goto L119
L119:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v296 = base.AtomicRmwCmpxchg32(m, v257, int32(4), v292, v292+int32(1))
	if v292 != v296 {
		goto L119
	} else {
		goto L121
	}
L120:
	;
	v299 = v286 | int32(-2147483648)
	v301 = base.AtomicRmwCmpxchg32(m, v257, int32(0), v286, v299)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v303 = F___timedwait(m, v257, v299)
	mBase = m.M
	goto L122
L121:
	;
	goto L120
L122:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v311 = base.AtomicRmwCmpxchg32(m, v257, int32(4), v307, v307-int32(1))
	if v307 != v311 {
		goto L122
	} else {
		goto L124
	}
L123:
	;
	if v303 == int32(0) {
		goto L117
	} else {
		goto L125
	}
L124:
	;
	goto L123
L125:
	;
	if v303 != int32(27) {
		goto L104
	} else {
		goto L126
	}
L126:
	;
	goto L117
L127:
	;
	goto L116
L128:
	;
	return
L129:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL18make_default_fieldP3THDP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v133 int32
	_ = v133
	v3 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 332, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v16 = F_alloc_root(m, v15, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				v133 = v3
				return v133
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v22 != 0 {
						base.MemoryCopy(m, v16, l1, v22)
					} else {
					}
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 4)))
					m.T0[v26].(func(*base.Module, int32))(m, v16)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
						if v29 == int32(0) {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 252, 4)))
							if v102 != 0 {
								v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 2))))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v103<<(uint(int32(2))%32))), 0, 4)))
								v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 8)))
								v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 102, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v109)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 8))) = v108
								v133 = v16
								return v133
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 288, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 384, 4)))
								m.T0[v118].(func(*base.Module, int32, int32))(m, v16, v114-v115)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									v133 = v16
									return v133
								}
							}
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
							if v32 == int32(0) {
								v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 1))))
								if v35&int32(16) == int32(0) {
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 252, 4)))
									if v102 != 0 {
										v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 2))))
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v103<<(uint(int32(2))%32))), 0, 4)))
										v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 8)))
										v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 102, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v109)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 8))) = v108
										v133 = v16
										return v133
									} else {
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 288, 4)))
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4)))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 384, 4)))
										m.T0[v118].(func(*base.Module, int32, int32))(m, v16, v114-v115)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											return int32(0)
										} else {
											v133 = v16
											return v133
										}
									}
								} else {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 152, 4)))
									v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v16)
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										return int32(0)
									} else {
										v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v47 = F_alloc_root(m, v44, v42+int32(1))
										mBase = m.M
										v48 = m.ExcPending
										if v48 != 0 {
											return int32(0)
										} else {
											if v47 == int32(0) {
												v133 = v3
												return v133
											} else {
												v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
												v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 144, 4)))
												if v52 != 0 {
													v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
													v54 = m.G0
													v56 = v54 - int32(16)
													m.G0 = v56
													v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 1))))
													if v58&int32(64) != 0 {
														v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
														v62 = int64(4294967948)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = v62
														v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
														v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v62
														v69 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, v56, l0, int32(0))
														mBase = m.M
														v70 = m.ExcPending
														if v70 != 0 {
															return int32(0)
														} else {
															v72 = v69
															m.G0 = v56 + int32(16)
															if v72 != 0 {
																v133 = v3
																return v133
															} else {
																v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
																if int32(2) <= v79 {
																	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
																	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
																	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
																	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 300, 4)))
																	m.T0[v85].(func(*base.Module, int32))(m, v83)
																	mBase = m.M
																	v87 = m.ExcPending
																	if v87 != 0 {
																		return int32(0)
																	} else {
																		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
																		if v91 != 0 {
																			v95 = v47
																		} else {
																			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																			if v93 != 0 {
																				v95 = v47
																			} else {
																				v95 = int32(0)
																			}
																		}
																		v96 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
																		v133 = v16
																		return v133
																	}
																} else {
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
																	if v91 != 0 {
																		v95 = v47
																	} else {
																		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																		if v93 != 0 {
																			v95 = v47
																		} else {
																			v95 = int32(0)
																		}
																	}
																	v96 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
																	v133 = v16
																	return v133
																}
															}
														}
													} else {
														v72 = v3
														m.G0 = v56 + int32(16)
														if v72 != 0 {
															v133 = v3
															return v133
														} else {
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
															if int32(2) <= v79 {
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
																v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 300, 4)))
																m.T0[v85].(func(*base.Module, int32))(m, v83)
																mBase = m.M
																v87 = m.ExcPending
																if v87 != 0 {
																	return int32(0)
																} else {
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
																	if v91 != 0 {
																		v95 = v47
																	} else {
																		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																		if v93 != 0 {
																			v95 = v47
																		} else {
																			v95 = int32(0)
																		}
																	}
																	v96 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
																	v133 = v16
																	return v133
																}
															} else {
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
																if v91 != 0 {
																	v95 = v47
																} else {
																	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																	if v93 != 0 {
																		v95 = v47
																	} else {
																		v95 = int32(0)
																	}
																}
																v96 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
																v133 = v16
																return v133
															}
														}
													}
												} else {
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
													if int32(2) <= v79 {
														v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
														v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
														v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
														v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 300, 4)))
														m.T0[v85].(func(*base.Module, int32))(m, v83)
														mBase = m.M
														v87 = m.ExcPending
														if v87 != 0 {
															return int32(0)
														} else {
															v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
															if v91 != 0 {
																v95 = v47
															} else {
																v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																if v93 != 0 {
																	v95 = v47
																} else {
																	v95 = int32(0)
																}
															}
															v96 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
															v133 = v16
															return v133
														}
													} else {
														v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
														if v91 != 0 {
															v95 = v47
														} else {
															v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
															if v93 != 0 {
																v95 = v47
															} else {
																v95 = int32(0)
															}
														}
														v96 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
														v133 = v16
														return v133
													}
												}
											}
										}
									}
								}
							} else {
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 152, 4)))
								v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v16)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									return int32(0)
								} else {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v47 = F_alloc_root(m, v44, v42+int32(1))
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										return int32(0)
									} else {
										if v47 == int32(0) {
											v133 = v3
											return v133
										} else {
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 144, 4)))
											if v52 != 0 {
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
												v54 = m.G0
												v56 = v54 - int32(16)
												m.G0 = v56
												v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 1))))
												if v58&int32(64) != 0 {
													v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
													v62 = int64(4294967948)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = v62
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
													v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v62
													v69 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, v56, l0, int32(0))
													mBase = m.M
													v70 = m.ExcPending
													if v70 != 0 {
														return int32(0)
													} else {
														v72 = v69
														m.G0 = v56 + int32(16)
														if v72 != 0 {
															v133 = v3
															return v133
														} else {
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
															if int32(2) <= v79 {
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
																v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 300, 4)))
																m.T0[v85].(func(*base.Module, int32))(m, v83)
																mBase = m.M
																v87 = m.ExcPending
																if v87 != 0 {
																	return int32(0)
																} else {
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
																	if v91 != 0 {
																		v95 = v47
																	} else {
																		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																		if v93 != 0 {
																			v95 = v47
																		} else {
																			v95 = int32(0)
																		}
																	}
																	v96 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
																	v133 = v16
																	return v133
																}
															} else {
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
																if v91 != 0 {
																	v95 = v47
																} else {
																	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																	if v93 != 0 {
																		v95 = v47
																	} else {
																		v95 = int32(0)
																	}
																}
																v96 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
																v133 = v16
																return v133
															}
														}
													}
												} else {
													v72 = v3
													m.G0 = v56 + int32(16)
													if v72 != 0 {
														v133 = v3
														return v133
													} else {
														v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
														if int32(2) <= v79 {
															v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
															v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 300, 4)))
															m.T0[v85].(func(*base.Module, int32))(m, v83)
															mBase = m.M
															v87 = m.ExcPending
															if v87 != 0 {
																return int32(0)
															} else {
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
																if v91 != 0 {
																	v95 = v47
																} else {
																	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																	if v93 != 0 {
																		v95 = v47
																	} else {
																		v95 = int32(0)
																	}
																}
																v96 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
																v133 = v16
																return v133
															}
														} else {
															v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
															if v91 != 0 {
																v95 = v47
															} else {
																v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
																v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
																if v93 != 0 {
																	v95 = v47
																} else {
																	v95 = int32(0)
																}
															}
															v96 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
															v133 = v16
															return v133
														}
													}
												}
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
												if int32(2) <= v79 {
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 300, 4)))
													m.T0[v85].(func(*base.Module, int32))(m, v83)
													mBase = m.M
													v87 = m.ExcPending
													if v87 != 0 {
														return int32(0)
													} else {
														v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
														if v91 != 0 {
															v95 = v47
														} else {
															v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
															if v93 != 0 {
																v95 = v47
															} else {
																v95 = int32(0)
															}
														}
														v96 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
														v133 = v16
														return v133
													}
												} else {
													v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
													if v91 != 0 {
														v95 = v47
													} else {
														v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
														v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 484, 4)))
														if v93 != 0 {
															v95 = v47
														} else {
															v95 = int32(0)
														}
													}
													v96 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))) = uint8(v96)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v95
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v47 + int32(1)
													v133 = v16
													return v133
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL18mlog_decode_varintPKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v6 = v4 & int32(255)
	if int32(0) <= v4 {
		v75 = v6
		return v75
	} else {
		if base.Ui32(v4) <= base.Ui32(int32(-65)) {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
			return v11 | v6<<(uint(int32(8))%32)&int32(16128) + int32(128)
		} else {
			if base.Ui32(v4) <= base.Ui32(int32(-33)) {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
				return v22 | v6<<(uint(int32(16))%32)&int32(2031616) | v28<<(uint(int32(8))%32) + int32(16512)
			} else {
				if base.Ui32(v4) <= base.Ui32(int32(-17)) {
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
					return v37 | (v6<<(uint(int32(24))%32)&int32(251658240) | v42<<(uint(int32(16))%32)) | v47<<(uint(int32(8))%32) + int32(2113664)
				} else {
					if v4 != int32(-16) {
						v75 = int32(-1)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 4)))
						v64 = int32(8)
						v68 = int32(base.Ui32((v58^base.I32_rotr(v58, int32(16)))&int32(-16711936))>>(uint(v64)%32)) ^ base.I32_rotr(v58, v64)
						v70 = v68 + int32(270549120)
						if base.Ui32(v70) < base.Ui32(v68) {
							v72 = int32(-1)
						} else {
							v72 = v70
						}
						v75 = v72
					}
					return v75
				}
			}
		}
	}
}
func F__ZL18mysql_ha_hash_freePv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	if l0 != 0 {
		v3 = m.G0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18584248)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l0 + int32(4)
		F__ZN11Query_arena10free_itemsEv(m, l0+int32(528))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F_free_root(m, l0+int32(44), int32(0))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				F_my_free(m, v20)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v23 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
					F_my_free(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if l0 == int32(0) {
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v43 == int32(0) {
							} else {
								v47 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v50 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v47))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						return
					}
				}
			}
		}
	} else {
		return
	}
}
