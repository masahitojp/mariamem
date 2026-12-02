package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12multi_delete19rowid_table_deletesEP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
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
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int64
	_ = v255
	var v257 int32
	_ = v257
	var v258 int64
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 572, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v26<<(uint(int32(2))%32))), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 340, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, v31, int32(3))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 640, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v37, int32(0))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 352, 4))) = v43
	if v41 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v47 = v43
	goto L7
L6:
	;
	v47 = int32(2)
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 404, 4))) = v47
	if v41 != 0 {
		v279 = v41
		v282 = l1
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 404, 4)))
	if v305 == int32(2) {
		goto L100
	} else {
		goto L101
	}
L9:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 40, 4)))
	m.T0[v290].(func(*base.Module, int32, int32, int32))(m, v287, v279, int32(4096))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L1
	} else {
		goto L99
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 340, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v49, int32(4))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 640, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32) int32)(m, v55, int32(1))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v61 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 4))) = v61
	if v59 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v65 = v61
	goto L15
L14:
	;
	v65 = int32(2)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4))) = v65
	if v59 != 0 {
		v279 = v59
		v282 = v30
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v67 = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 10404, 4)))
	if v70 == v67 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v74 = v14 + int32(12)
	goto L21
L18:
	;
	v232 = v67
	v235 = v67
	goto L19
L19:
	;
	if v20 != 0 {
		v253 = v232
		goto L86
	} else {
		goto L87
	}
L20:
	;
	v232 = v225
	v235 = v227
	goto L19
L21:
	;
	goto L26
L22:
	;
	v225 = v203
	v227 = v205
	goto L20
L23:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L1
	} else {
		goto L85
	}
L24:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v207 == int32(0) {
		v225 = v203
		v227 = v205
		goto L20
	} else {
		goto L83
	}
L25:
	;
	v203 = int32(1)
	v205 = l1
	goto L24
L26:
	;
	goto L28
L27:
	;
	v225 = v188
	v227 = v67
	goto L20
L28:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
	v88 = F__ZN7handler11ha_rnd_nextEPh(m, v86, v87)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v88 != 0 {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	goto L23
L31:
	;
	goto L29
L32:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v190 != 0 {
		goto L78
	} else {
		goto L79
	}
L33:
	;
	if v158 != 0 {
		goto L25
	} else {
		goto L77
	}
L34:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v182 != 0 {
		goto L73
	} else {
		goto L74
	}
L35:
	;
	v279 = v88
	v282 = v30
	goto L9
L36:
	;
	if v88 != int32(137) {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v93, v93__h = 0x0, 0x0
	v94 = int32(0)
	base.Simd_p_v128_store(m, v74, v94, v93, v93__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 2))) = uint16(v94)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(18519724)
	goto L40
L39:
	;
	v225 = int32(0)
	v227 = v67
	goto L20
L40:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 116, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v103 = v14 + int32(8)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 132, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32, int32, int32) int32)(m, v101, v103, v103)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v163 = int32(m.ExcTag)
	v164 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v167 == int32(1) {
		goto L62
	} else {
		goto L63
	}
L43:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v113 = F__ZN7handler10ha_rnd_posEPhS0_(m, v110, v111, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if v113 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	switch v113 - int32(120) {
	case 0, 17:
		v188 = v113
		goto L32
	default:
		goto L34
	}
L46:
	;
	goto L47
L47:
	;
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 7, 1))) = uint8(v117)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v119 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v122 = int32(0)
	v127 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v119, v120, int32(2), v122, v122, v14+int32(7), v122)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L42
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 776, 4)))
	v136 = F__ZN5TABLE10delete_rowILb0EEEib(m, l1, base.B2i32(v133 == int32(1)))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L42
	} else {
		goto L54
	}
L51:
	;
	if v127 != 0 {
		goto L25
	} else {
		goto L52
	}
L52:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 7, 1))))
	if v130 != 0 {
		v188 = int32(0)
		goto L32
	} else {
		goto L53
	}
L53:
	;
	goto L50
L54:
	;
	if v136 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	if l2 != 0 {
		v188 = v136
		goto L32
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v144 + int64(1)
	v148 = int32(0)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v149 == v148 {
		v188 = v148
		goto L32
	} else {
		goto L60
	}
L58:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 40, 4)))
	m.T0[v141].(func(*base.Module, int32, int32, int32))(m, v138, v136, int32(0))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L42
	} else {
		goto L59
	}
L59:
	;
	v203 = v136
	v205 = v67
	goto L24
L60:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v155 = int32(0)
	v158 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v149, v152, int32(2), int32(1), v155, v155, v155)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L42
	} else {
		goto L61
	}
L61:
	;
	goto L33
L62:
	;
	v170 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v170)
	goto L65
L63:
	;
	goto L64
L64:
	;
	goto L70
L65:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L64
L67:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L23
	} else {
		goto L69
	}
L68:
	;
	goto L66
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	{
		m.ExcTag = uint32(v163)
		m.ExcVals[0] = uint64(v164)
		m.ExcPending = 1
	}
	goto L72
L72:
	;
	goto L23
L73:
	;
	v183 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v183)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v185)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L23
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v279 = v113
	v282 = l1
	goto L9
L76:
	;
	goto L75
L77:
	;
	v188 = v148
	goto L32
L78:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v191)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L23
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 10404, 4)))
	if v197 == int32(0) {
		goto L26
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	goto L27
L83:
	;
	v210 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v210)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v212)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L23
	} else {
		goto L84
	}
L84:
	;
	goto L22
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	if v16 == v255 {
		goto L92
	} else {
		goto L93
	}
L87:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 140, 4)))
	v243 = m.T0[v242].(func(*base.Module, int32) int32)(m, v240)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L1
	} else {
		goto L88
	}
L88:
	;
	if v243 == int32(0) {
		v253 = v232
		goto L86
	} else {
		goto L89
	}
L89:
	;
	if v232 != 0 {
		v253 = v232
		goto L86
	} else {
		goto L90
	}
L90:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 40, 4)))
	m.T0[v250].(func(*base.Module, int32, int32, int32))(m, v247, v243, int32(0))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L1
	} else {
		goto L91
	}
L91:
	;
	v253 = v243
	goto L86
L92:
	;
	if v235 == int32(0) {
		v296 = v253
		goto L8
	} else {
		goto L98
	}
L93:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 8)))
	if v258&int64(281474976710657) == int64(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 112, 4)))
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 10, 1))))
	if v264&int32(1) == int32(0) {
		goto L92
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 9936, 4)))
	v271 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 28, 1))) = uint8(v271)
	goto L92
L97:
	;
	goto L96
L98:
	;
	v279 = v253
	v282 = v235
	goto L9
L99:
	;
	v296 = v279
	goto L8
L100:
	;
	v308 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 352, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 404, 4))) = v308
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 644, 4)))
	v314 = m.T0[v313].(func(*base.Module, int32) int32)(m, v304)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L1
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 404, 4)))
	if v317 == int32(2) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L102
L104:
	;
	v320 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 352, 4))) = v320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 404, 4))) = v320
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 644, 4)))
	v326 = m.T0[v325].(func(*base.Module, int32) int32)(m, v316)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L1
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	m.G0 = v14 + int32(32)
	return v296
L107:
	;
	goto L106
}
func F__ZN12multi_deleteD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN12multi_deleteD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN12multi_update18update_used_tablesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = v4
	goto L1
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v7 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 300, 4)))
	m.T0[v9].(func(*base.Module, int32))(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	return
L7:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v5 = v12
	goto L1
}
