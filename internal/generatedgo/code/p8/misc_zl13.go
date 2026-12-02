package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL13optimize_condP4JOINP4ItemP4ListI10TABLE_LISTEbPNS1_11cond_resultEPP10COND_EQUALi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v272 int64
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v287 int64
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	v8 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	if l1 == v8 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v335
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2)
	v21 = int32(0)
	if l3 != 0 {
		v335 = v21
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	goto L9
L5:
	;
	v22 = int32(0)
	v26 = F__ZL17build_equal_itemsP4JOINP4ItemP10COND_EQUALP4ListI10TABLE_LISTEbPS4_b(m, l0, v22, v22, l2, v22, l5, v22)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v335 = v21
	goto L1
L8:
	;
	if v135 != 0 {
		goto L112
	} else {
		goto L113
	}
L9:
	;
	goto L12
L10:
	;
	v295 = F__ZN18Json_writer_objectD2Ev(m, v15)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L6
	} else {
		goto L111
	}
L11:
	;
	v286 = int32(m.ExcTag)
	v287 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v292 = F__ZN18Json_writer_objectD2Ev(m, v13+int32(-16))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L6
	} else {
		goto L110
	}
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10300, 4)))
	if v31 != 0 {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	goto L10
L14:
	;
	v271 = int32(m.ExcTag)
	v272 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v277 = F__ZN18Json_writer_objectD2Ev(m, v13+int32(-32))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L11
	} else {
		goto L109
	}
L15:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10300, 4)))
	if v108 != 0 {
		goto L49
	} else {
		goto L50
	}
L16:
	;
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))) = uint8(v74)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(16257352)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v78
	if v78 == v74 {
		v107 = v61
		goto L15
	} else {
		goto L32
	}
L17:
	;
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))) = uint8(v68)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(16257352)
	v107 = v67
	goto L15
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4)))
	if v62 == int32(0) {
		goto L16
	} else {
		goto L31
	}
L19:
	;
	if v54 == int32(0) {
		v67 = v56
		goto L17
	} else {
		goto L30
	}
L20:
	;
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 1))) = uint8(v42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(16257352)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v46
	if v46 == v42 {
		v59 = v31
		v61 = v8
		goto L18
	} else {
		goto L25
	}
L21:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	if v32 == int32(0) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 1))) = uint8(v35)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(16257352)
	v54 = v31
	v56 = v35
	goto L19
L24:
	;
	goto L23
L25:
	;
	goto L26
L26:
	;
	F__ZN11Json_writer12start_objectEv(m, v46)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10300, 4)))
	v54 = v53
	v56 = v46
	goto L19
L28:
	;
	goto L14
L29:
	;
	goto L27
L30:
	;
	v59 = v54
	v61 = v56
	goto L18
L31:
	;
	v67 = v61
	goto L17
L32:
	;
	goto L33
L33:
	;
	v84 = F__ZN11Json_writer10add_memberEPKc(m, v78, int32(8602380))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L37
L35:
	;
	goto L11
L36:
	;
	goto L34
L37:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	F__ZN11Json_writer12start_objectEv(m, v86)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v89 == int32(0) {
		v107 = v61
		goto L15
	} else {
		goto L41
	}
L39:
	;
	goto L11
L40:
	;
	goto L38
L41:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
	if v97 == l1 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v99 = int32(8775650)
	goto L44
L43:
	;
	v99 = int32(8767042)
	goto L44
L44:
	;
	v100 = F__ZN18Json_writer_object3addEPKcS1_(m, v13+int32(-32), int32(8549531), v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	F__ZN18Json_writer_object3addEPKcP4Item(m, v100, int32(8549149), l1)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L14
	} else {
		goto L46
	}
L46:
	;
	v107 = v61
	goto L15
L47:
	;
	goto L56
L48:
	;
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(16762568)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v123
	if v123 == v119 {
		v135 = v119
		goto L47
	} else {
		goto L53
	}
L49:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 36, 4)))
	if v109 == int32(0) {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v112)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(16762568)
	v135 = v112
	goto L47
L52:
	;
	goto L51
L53:
	;
	v130 = F__ZN11Json_writer10add_memberEPKc(m, v123, int32(8469046))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L14
	} else {
		goto L54
	}
L54:
	;
	F__ZN11Json_writer11start_arrayEv(m, v123)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L14
	} else {
		goto L55
	}
L55:
	;
	v135 = v123
	goto L47
L56:
	;
	v136 = int32(0)
	v139 = F__ZL17build_equal_itemsP4JOINP4ItemP10COND_EQUALP4ListI10TABLE_LISTEbPS4_b(m, l0, l1, v136, l2, l3, l5, base.B2i32(l6 != v136))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L13
L58:
	;
	v256 = int32(m.ExcTag)
	v257 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v262 = F__ZN17Json_writer_arrayD2Ev(m, v13+int32(-48))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L14
	} else {
		goto L108
	}
L59:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10300, 4)))
	if v141 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	F__ZL24propagate_cond_constantsP3THDP6I_ListI8COND_CMPEP4ItemS6_(m, v30, int32(0), v139, v139)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L58
	} else {
		goto L74
	}
L61:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 36, 4)))
	if v144 != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v145 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))) = uint8(v145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16257352)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v149
	if v149 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	F__ZN11Json_writer12start_objectEv(m, v149)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L58
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	goto L67
L66:
	;
	goto L65
L67:
	;
	v156 = F__ZN18Json_writer_object3addEPKcS1_(m, v15, int32(8556188), int32(8557105))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v168 = F__ZN18Json_writer_objectD2Ev(m, v15)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L58
	} else {
		goto L73
	}
L69:
	;
	v161 = int32(m.ExcTag)
	v162 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v165 = F__ZN18Json_writer_objectD2Ev(m, v15)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L58
	} else {
		goto L72
	}
L70:
	;
	F__ZN18Json_writer_object3addEPKcP4Item(m, v156, int32(8549205), v139)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	goto L68
L72:
	;
	{
		m.ExcTag = uint32(v161)
		m.ExcVals[0] = uint64(v162)
		m.ExcPending = 1
	}
	goto L58
L73:
	;
	goto L60
L74:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10300, 4)))
	if v174 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 308, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32, int32, int32, int32) int32)(m, v139, v30, l4, int32(1))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L58
	} else {
		goto L90
	}
L76:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 36, 4)))
	if v177 != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v178 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))) = uint8(v178)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16257352)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v182
	if v182 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	F__ZN11Json_writer12start_objectEv(m, v182)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L58
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	goto L82
L81:
	;
	goto L80
L82:
	;
	v189 = F__ZN18Json_writer_object3addEPKcS1_(m, v15, int32(8556188), int32(8557126))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v201 = F__ZN18Json_writer_objectD2Ev(m, v15)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L58
	} else {
		goto L88
	}
L84:
	;
	v194 = int32(m.ExcTag)
	v195 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v198 = F__ZN18Json_writer_objectD2Ev(m, v15)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L58
	} else {
		goto L87
	}
L85:
	;
	F__ZN18Json_writer_object3addEPKcP4Item(m, v189, int32(8549205), v139)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	goto L83
L87:
	;
	{
		m.ExcTag = uint32(v194)
		m.ExcVals[0] = uint64(v195)
		m.ExcPending = 1
	}
	goto L58
L88:
	;
	goto L75
L89:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10300, 4)))
	if v226 == int32(0) {
		goto L8
	} else {
		goto L96
	}
L90:
	;
	if v207 == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 112, 4)))
	v213 = m.T0[v212].(func(*base.Module, int32) int32)(m, v207)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L58
	} else {
		goto L92
	}
L92:
	;
	if v213 != int32(11) {
		goto L89
	} else {
		goto L93
	}
L93:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 872, 4)))
	v219 = m.T0[v218].(func(*base.Module, int32) int32)(m, v207)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L58
	} else {
		goto L94
	}
L94:
	;
	if v219 != int32(12) {
		goto L89
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v207 + int32(152)
	goto L89
L96:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 36, 4)))
	if v229 != 0 {
		goto L8
	} else {
		goto L97
	}
L97:
	;
	v230 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))) = uint8(v230)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16257352)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v234
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v234
	if v234 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	F__ZN11Json_writer12start_objectEv(m, v234)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L58
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	goto L102
L101:
	;
	goto L100
L102:
	;
	v241 = F__ZN18Json_writer_object3addEPKcS1_(m, v15, int32(8556188), int32(8577833))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L57
L104:
	;
	v246 = int32(m.ExcTag)
	v247 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v250 = F__ZN18Json_writer_objectD2Ev(m, v15)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L58
	} else {
		goto L107
	}
L105:
	;
	F__ZN18Json_writer_object3addEPKcP4Item(m, v241, int32(8549205), v207)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	goto L103
L107:
	;
	{
		m.ExcTag = uint32(v246)
		m.ExcVals[0] = uint64(v247)
		m.ExcPending = 1
	}
	goto L58
L108:
	;
	{
		m.ExcTag = uint32(v256)
		m.ExcVals[0] = uint64(v257)
		m.ExcPending = 1
	}
	goto L14
L109:
	;
	{
		m.ExcTag = uint32(v271)
		m.ExcVals[0] = uint64(v272)
		m.ExcPending = 1
	}
	goto L11
L110:
	;
	{
		m.ExcTag = uint32(v286)
		m.ExcVals[0] = uint64(v287)
		m.ExcPending = 1
	}
	goto L6
L111:
	;
	goto L8
L112:
	;
	goto L115
L113:
	;
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(16257352)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v308 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	F__ZN11Json_writer9end_arrayEv(m, v135)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L114
L117:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L6
	} else {
		goto L119
	}
L118:
	;
	goto L116
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(16257352)
	if v107 == int32(0) {
		v335 = v207
		goto L1
	} else {
		goto L128
	}
L121:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))))
	if v311&int32(1) != 0 {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	goto L123
L123:
	;
	F__ZN11Json_writer10end_objectEv(m, v308)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L120
L125:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L6
	} else {
		goto L127
	}
L126:
	;
	goto L124
L127:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L128:
	;
	goto L129
L129:
	;
	F__ZN11Json_writer10end_objectEv(m, v107)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v335 = v207
	goto L1
L131:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L6
	} else {
		goto L133
	}
L132:
	;
	goto L130
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	if l0 != l1 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v4 != l1 {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
			F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v6, l1)
			mBase = m.M
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
			F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v8, l1)
			mBase = m.M
			F___wrap_free(m, v4)
			mBase = m.M
		} else {
		}
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v11 != l1 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
			F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v13, l1)
			mBase = m.M
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
			F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v15, l1)
			mBase = m.M
			F___wrap_free(m, v11)
			mBase = m.M
		} else {
		}
		if l0 == int32(0) {
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v21 == int32(0) {
			} else {
				v25 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v28 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v25))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
	} else {
	}
	return
}
func F__ZL13set_one_valueP25st_ha_create_table_optionP3THDPKN19engine_option_value5ValueEPvbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int64
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v230 int64
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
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
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int64
	_ = v405
	var v409 int32
	_ = v409
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v433 int32
	_ = v433
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v454 int64
	_ = v454
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v527 int32
	_ = v527
	v7 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(176)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v20 {
	case 0:
		goto L10
	case 1:
		goto L9
	case 2:
		goto L8
	case 3:
		goto L7
	default:
		goto L6
	}
L1:
	;
	m.G0 = v18 + int32(176)
	return v527
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 1))) = uint8(base.B2i32(base.Ui32(int32(3)) < base.Ui32(v423)))
	v527 = int32(0)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v266
	v527 = int32(0)
	goto L1
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v124
	v527 = int32(0)
	goto L1
L5:
	;
	v527 = int32(1)
	goto L1
L6:
	;
	v496 = int32(0)
	F_my_error(m, int32(1105), v496, v496)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L14
	} else {
		goto L112
	}
L7:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v404 = l3 + v403
	v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 1))) = uint8(base.B2i32(v405 != int64(0)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v409 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L8:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v106 = l3 + v105
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = uint32(v107)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v109 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L9:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v92 = l3 + v91
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v93 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v22 = l3 + v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v23 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v26
	v527 = int32(0)
	goto L1
L12:
	;
	goto L13
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 8))) = int64(8589934600)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 108, 8))) = int64(1)
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 160, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4))) = v36
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4))) = v41
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 8))) = v43
	v46, v46__h = base.Simd_p_v128_load(m, l0, int32(24))
	base.Simd_p_v128_store(m, v18, int32(144), v46, v46__h)
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4))) = uint32(v49)
	v53 = F_strtoull(m, v23, v36, int32(10))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v53
	v62 = F_getopt_ull_limit_value(m, v53, v18+int32(104), v18+int32(103))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v62
	if v53 == v62 {
		v527 = v36
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if l4 != 0 {
		v527 = v36
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 1))))
	if v68&int32(16) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v66
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1912), v82, v18+int32(32))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L14
	} else {
		goto L23
	}
L20:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v71 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v66
	F_my_error(m, int32(1912), int32(0), v18+int32(48))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	goto L5
L23:
	;
	v527 = v36
	goto L1
L24:
	;
	v96 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v96
	v527 = v96
	goto L1
L25:
	;
	goto L26
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v100 = F_strmake_root(m, l5, v93, v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L14
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v100
	v527 = base.B2i32(v100 == int32(0))
	goto L1
L28:
	;
	v527 = int32(0)
	goto L1
L29:
	;
	goto L30
L30:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v114 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v122 = v113
	v124 = v7
	goto L34
L32:
	;
	goto L33
L33:
	;
	v197 = int32(8818518)
	v199 = int32(0)
	goto L45
L34:
	;
	v134 = int32(0)
	goto L36
L35:
	;
	goto L33
L36:
	;
	v146 = v134 + v122
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v147 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v155), base.I32_wrap_i64(int64(base.Ui64(v155)>>(uint(int64(32))%64))), v122, v134, int32(0))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L14
	} else {
		goto L41
	}
L38:
	;
	goto L37
L39:
	;
	if v147 == int32(44) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v134 = v134 + int32(1)
	goto L36
L41:
	;
	if v164 == int32(0) {
		goto L4
	} else {
		goto L42
	}
L42:
	;
	v168 = int32(1)
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v172 != 0 {
		v122 = v146 + v168
		v124 = v124 + v168
		goto L34
	} else {
		goto L43
	}
L43:
	;
	goto L35
L44:
	;
	v377 = int32(0)
	if l4 != 0 {
		v527 = v377
		goto L1
	} else {
		goto L87
	}
L45:
	;
	v209 = int32(0)
	goto L47
L46:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	if v246 == int32(0) {
		goto L44
	} else {
		goto L57
	}
L47:
	;
	v221 = v209 + v197
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
	if v222 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	v239 = m.T0[v238].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v230), base.I32_wrap_i64(int64(base.Ui64(v230)>>(uint(int64(32))%64))), v197, v209, int32(0))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L14
	} else {
		goto L52
	}
L49:
	;
	goto L48
L50:
	;
	if v222 == int32(44) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v209 = v209 + int32(1)
	goto L47
L52:
	;
	if v239 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v241 = int32(1)
	if v222 != 0 {
		v197 = v221 + v241
		v199 = v199 + v241
		goto L45
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L46
L56:
	;
	goto L44
L57:
	;
	v249 = int32(3)
	v254 = base.B2i32(base.Ui32(v249) < base.Ui32(v199))<<(uint(v249)%32) + int32(16943984)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	v262 = v246
	v265 = v245
	v266 = int32(0)
	goto L58
L58:
	;
	v278 = int32(0)
	v280 = v262
	goto L60
L59:
	;
	goto L44
L60:
	;
	v291 = v280 & int32(255)
	if v291 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v278 == v255 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L61
L63:
	;
	if v291 == int32(44) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+(v265+int32(1)))), 0, 1))))
	v278 = v278 + int32(1)
	v280 = v297
	goto L60
L65:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	if v255 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	goto L67
L67:
	;
	v356 = int32(1)
	v360 = v278 + v265 + v356
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	if v361 != 0 {
		v262 = v361
		v265 = v360
		v266 = v266 + v356
		goto L58
	} else {
		goto L86
	}
L68:
	;
	if v353 == int32(0) {
		goto L3
	} else {
		goto L85
	}
L69:
	;
	v353 = int32(0)
	goto L68
L70:
	;
	goto L71
L71:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	if v307 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v344 = F_tolower(m, v342)
	mBase = m.M
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v346 = F_tolower(m, v345)
	mBase = m.M
	v353 = v344 - v346
	goto L68
L73:
	;
	v308 = int32(1)
	v312 = v301 + v308
	v313 = v265
	v314 = v255 - v308
	v315 = v307
	goto L76
L74:
	;
	v334 = v265
	goto L75
L75:
	;
	v340 = v334
	v342 = int32(0)
	goto L72
L76:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	if v317 == int32(0) {
		v340 = v313
		v342 = v315
		goto L72
	} else {
		goto L78
	}
L77:
	;
	v334 = v329
	goto L75
L78:
	;
	if v314 == int32(0) {
		v340 = v313
		v342 = v315
		goto L72
	} else {
		goto L79
	}
L79:
	;
	if v315 != v317 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v323 = F_tolower(m, v315)
	mBase = m.M
	v324 = F_tolower(m, v317)
	mBase = m.M
	if v323 != v324 {
		v340 = v313
		v342 = v315
		goto L72
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v326 = int32(1)
	v329 = v313 + v326
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
	if v330 != 0 {
		v312 = v312 + v326
		v313 = v329
		v314 = v314 - v326
		v315 = v330
		goto L76
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	goto L77
L85:
	;
	goto L67
L86:
	;
	goto L59
L87:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 1))))
	if v380&int32(16) != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 3648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = v378
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1912), v394, v18-int32(-64))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L14
	} else {
		goto L92
	}
L89:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v383 != 0 {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v378
	F_my_error(m, int32(1912), int32(0), v18+int32(80))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L14
	} else {
		goto L91
	}
L91:
	;
	goto L5
L92:
	;
	v527 = v377
	goto L1
L93:
	;
	v527 = int32(0)
	goto L1
L94:
	;
	goto L95
L95:
	;
	v421 = int32(8818518)
	v423 = v7
	goto L96
L96:
	;
	v433 = int32(0)
	goto L98
L97:
	;
	v471 = int32(0)
	if l4 != 0 {
		v527 = v471
		goto L1
	} else {
		goto L106
	}
L98:
	;
	v445 = v433 + v421
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	if v446 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4)))
	v463 = m.T0[v462].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v454), base.I32_wrap_i64(int64(base.Ui64(v454)>>(uint(int64(32))%64))), v421, v433, int32(0))
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L14
	} else {
		goto L103
	}
L100:
	;
	goto L99
L101:
	;
	if v446 == int32(44) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v433 = v433 + int32(1)
	goto L98
L103:
	;
	if v463 == int32(0) {
		goto L2
	} else {
		goto L104
	}
L104:
	;
	v467 = int32(1)
	if v446 != 0 {
		v421 = v445 + v467
		v423 = v423 + v467
		goto L96
	} else {
		goto L105
	}
L105:
	;
	goto L97
L106:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 1))))
	if v474&int32(16) != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 3648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v472
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1912), v488, v18)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L14
	} else {
		goto L111
	}
L108:
	;
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v477 != 0 {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v472
	F_my_error(m, int32(1912), int32(0), v18+int32(16))
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L14
	} else {
		goto L110
	}
L110:
	;
	goto L5
L111:
	;
	v527 = v471
	goto L1
L112:
	;
	goto L5
}
func F__ZL13trx_start_lowP5trx_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v188 int64
	_ = v188
	var v189 int64
	_ = v189
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v7 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 4)))
	if v48 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	v45 = v43
	v47 = l1
	goto L1
L3:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1906, 1))))
	if v8&int32(24) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))) = uint8(v39)
	v41 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 2))) = uint16(v41)
	v43 = v3
	goto L2
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v17 = base.B2i32(v14 == int32(0))
	goto L8
L7:
	;
	v17 = v3
	goto L8
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1593, 1))) = uint8(v17)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 1))))
	if v19 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 1))) = uint8(v28)
	if v17 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10360, 1))))
	if v23 != 0 {
		v28 = int32(1)
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	v28 = base.B2i32(v25 != int32(0))
	goto L9
L13:
	;
	goto L12
L14:
	;
	v32 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))) = uint8(v32)
	v43 = v28
	goto L2
L15:
	;
	goto L16
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))))
	if v34 != 0 {
		v45 = v28
		v47 = l1
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v35 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 1))) = uint8(v35)
	v45 = v35
	v47 = int32(0)
	goto L1
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733002), int32(8701352), int32(1241))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L32
	} else {
		goto L66
	}
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892435), int32(8701352), int32(1196))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L32
	} else {
		goto L65
	}
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	if v51 != v52 {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892465), int32(8701352), int32(1195))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L32
	} else {
		goto L64
	}
L23:
	;
	v54 = int32(2)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v54))
	if v45 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v144 = m.G0
	v146 = v144 - int32(16)
	m.G0 = v146
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 8))) = int64(0)
	v151 = int64(1000000000)
	v154 = F___wasi_clock_time_get(m, int32(0), v151, v146+int32(8))
	mBase = m.M
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 8)))
	v157 = base.I64_div_u_s(v155, v151)
	goto L56
L25:
	;
	if v47 == int32(0) {
		goto L24
	} else {
		goto L52
	}
L26:
	;
	if l1 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v63 != 0 {
		goto L24
	} else {
		goto L31
	}
L28:
	;
	if v7 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 1))))
	if v59 != int32(1) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	F__ZN9trx_sys_t11register_rwEP5trx_t(m, l0)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return
L33:
	;
	v69 = base.AtomicRmwAdd32(m, int32(0), int32(27744420), int32(1))
	v77 = v69 & int32(127)
	goto L34
L34:
	;
	v81 = (v77 + int32(1)) & int32(127)
	v83 = v77 << (uint(int32(7)) % 32)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18637568))), 16832, 4)))
	if v86 == int32(0) {
		v77 = v81
		goto L34
	} else {
		goto L36
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4))) = v90
	goto L24
L36:
	;
	v90 = v83 + int32(18654400)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	if v92 != v86 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v112 = int32(0)
	goto L45
L38:
	;
	v95 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v90, int32(56), 4)))))
	if v95&int32(1) != 0 {
		v77 = v81
		goto L34
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81<<(uint(int32(7))%32)+int32(18637568))), 16832, 4)))
	if v102 == int32(0) {
		goto L37
	} else {
		goto L42
	}
L41:
	;
	goto L37
L42:
	;
	if v86 == v102 {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619032, 0, 4)))
	if v107 != 0 {
		v77 = v81
		goto L34
	} else {
		goto L44
	}
L44:
	;
	goto L37
L45:
	;
	v119 = base.AtomicRmwCmpxchg32(m, v90, int32(56), v112, v112+int32(2))
	v120 = base.B2i32(v119 == v112)
	if v120 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v120 == int32(0) {
		v77 = v81
		goto L34
	} else {
		goto L51
	}
L47:
	;
	if v119&int32(1) == int32(0) {
		v112 = v119
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	goto L49
L51:
	;
	goto L35
L52:
	;
	F__ZN9trx_sys_t11register_rwEP5trx_t(m, l0)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L32
	} else {
		goto L53
	}
L53:
	;
	goto L24
L54:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 8))) = v157
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v163 != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	m.G0 = v146 + int32(16)
	goto L54
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1448, 8))) = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
	if v191 != 0 {
		goto L18
	} else {
		goto L63
	}
L59:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 7420, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 7416, 4)))
	v189 = base.I64_extend_i32_u(v164 + v165*int32(1000000))
	goto L58
L60:
	;
	goto L61
L61:
	;
	v173 = m.G0
	v174 = int32(16)
	v175 = v173 - v174
	m.G0 = v175
	v178 = F___clock_gettime(m, int32(1), v175)
	mBase = m.M
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
	v180 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4))))
	m.G0 = v175 + v174
	goto L62
L62:
	;
	v188 = base.I64_div_u_s(v180+v179*int64(1000000000), int64(1000))
	v189 = v188
	goto L58
L63:
	;
	return
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
