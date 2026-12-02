package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v3 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v2 | v3
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v6&v3 != 0 {
		F___cxa_rethrow(m)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
func F__ZNSt3__28ios_base4initEPv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int64
	_ = v8
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v3
	v8 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(25769807874)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = base.B2i32(l1 == v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(56))), 0, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(-64))), 0, 8))) = v8
	v33 = F__ZNSt3__26localeC2Ev(m, l0+int32(28))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return
	} else {
		return
	}
}
func F__ZNSt3__28ios_base7copyfmtERKS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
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
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int64
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int64
	_ = v311
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int64
	_ = v323
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int64
	_ = v335
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v347 int64
	_ = v347
	v3 = int32(0)
	v10 = m.G0
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v98
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v100
	v102 = int32(28)
	v106 = F__ZNSt3__26localeaSERKS0_(m, l0+v102, l1+v102)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L46
	} else {
		goto L47
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v11) <= base.Ui32(v12) {
		v29 = v3
		v30 = v3
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v56 = int32(m.ExcTag)
	v57 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	if v52 != 0 {
		goto L25
	} else {
		goto L26
	}
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(v31) <= base.Ui32(v32) {
		v41 = v3
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v15 = v11 << (uint(int32(2)) % 32)
	v16 = F___wrap_malloc(m, v15)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		v52 = v3
		v53 = v3
		v54 = v3
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v16 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		v52 = v3
		v53 = v3
		v54 = int32(0)
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v23 = F___wrap_malloc(m, v15)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v52 = v3
		v53 = v3
		v54 = v16
		goto L5
	} else {
		goto L13
	}
L12:
	;
	goto L1
L13:
	;
	if v23 != 0 {
		v29 = v23
		v30 = v16
		goto L6
	} else {
		goto L14
	}
L14:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v52 = v3
		v53 = int32(0)
		v54 = v16
		goto L5
	} else {
		goto L15
	}
L15:
	;
	goto L1
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if base.Ui32(v42) <= base.Ui32(v43) {
		v97 = v3
		goto L2
	} else {
		goto L21
	}
L17:
	;
	v36 = F___wrap_malloc(m, v31<<(uint(int32(2))%32))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		v52 = v3
		v53 = v29
		v54 = v30
		goto L5
	} else {
		goto L18
	}
L18:
	;
	if v36 != 0 {
		v41 = v36
		goto L16
	} else {
		goto L19
	}
L19:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		v52 = int32(0)
		v53 = v29
		v54 = v30
		goto L5
	} else {
		goto L20
	}
L20:
	;
	goto L1
L21:
	;
	v47 = F___wrap_malloc(m, v42<<(uint(int32(2))%32))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		v52 = v41
		v53 = v29
		v54 = v30
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v47 != 0 {
		v97 = v47
		goto L2
	} else {
		goto L23
	}
L23:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		v52 = v41
		v53 = v29
		v54 = v30
		goto L5
	} else {
		goto L24
	}
L24:
	;
	goto L1
L25:
	;
	if v52 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L27
L27:
	;
	if v53 != 0 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	goto L27
L29:
	;
	F_dlfree(m, v52)
	mBase = m.M
	goto L28
L30:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v63 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v67 = F_malloc_usable_size(m, v52)
	mBase = m.M
	v70 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v67))
	goto L29
L32:
	;
	if v53 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L34
L34:
	;
	if v54 != 0 {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	goto L34
L36:
	;
	F_dlfree(m, v53)
	mBase = m.M
	goto L35
L37:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v75 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v79 = F_malloc_usable_size(m, v53)
	mBase = m.M
	v82 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v79))
	goto L36
L39:
	;
	if v54 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L41
L41:
	;
	{
		m.ExcTag = uint32(v56)
		m.ExcVals[0] = uint64(v57)
		m.ExcPending = 1
	}
	goto L46
L42:
	;
	goto L41
L43:
	;
	F_dlfree(m, v54)
	mBase = m.M
	goto L42
L44:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v87 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v91 = F_malloc_usable_size(m, v54)
	mBase = m.M
	v94 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v91))
	goto L43
L46:
	;
	return
L47:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if base.Ui32(v108) < base.Ui32(v109) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v111 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v143 = v29
	v144 = v30
	goto L50
L50:
	;
	v145 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v145
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v148 != 0 {
		goto L59
	} else {
		goto L60
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v30
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v125 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	F_dlfree(m, v111)
	mBase = m.M
	goto L51
L53:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v115 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v119 = F_malloc_usable_size(m, v111)
	mBase = m.M
	v122 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v119))
	goto L52
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v29
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v139
	v141 = int32(0)
	v143 = v141
	v144 = v141
	goto L50
L56:
	;
	F_dlfree(m, v125)
	mBase = m.M
	goto L55
L57:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v129 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v133 = F_malloc_usable_size(m, v125)
	mBase = m.M
	v136 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v133))
	goto L56
L59:
	;
	v152 = v145
	v153 = int32(1)
	goto L62
L60:
	;
	goto L61
L61:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if base.Ui32(v187) < base.Ui32(v188) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v152)), 0, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v153
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v152)), 0, 4))) = v170
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if base.Ui32(v153) < base.Ui32(v174) {
		v152 = v152 + int32(4)
		v153 = v153 + int32(1)
		goto L62
	} else {
		goto L64
	}
L63:
	;
	goto L61
L64:
	;
	goto L63
L65:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v190 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v207 = v41
	goto L67
L67:
	;
	v208 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v208
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v211 != 0 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v41
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v204
	v207 = int32(0)
	goto L67
L69:
	;
	F_dlfree(m, v190)
	mBase = m.M
	goto L68
L70:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v194 == int32(0) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v198 = F_malloc_usable_size(m, v190)
	mBase = m.M
	v201 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v198))
	goto L69
L72:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v216 = v208
	goto L75
L73:
	;
	goto L74
L74:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if base.Ui32(v244) < base.Ui32(v245) {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	v224 = v216 << (uint(int32(2)) % 32)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v213)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v224)), 0, 4))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v231 = v229 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if base.Ui32(v231) < base.Ui32(v233) {
		v216 = v231
		goto L75
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	goto L76
L78:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v247 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v264 = v97
	goto L80
L80:
	;
	v265 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v265
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v268 != 0 {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v97
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v261
	v264 = int32(0)
	goto L80
L82:
	;
	F_dlfree(m, v247)
	mBase = m.M
	goto L81
L83:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v251 == int32(0) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v255 = F_malloc_usable_size(m, v247)
	mBase = m.M
	v258 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v255))
	goto L82
L85:
	;
	v272 = v265
	v273 = int32(1)
	goto L88
L86:
	;
	goto L87
L87:
	;
	if v264 != 0 {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v273
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+v272)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v272)), 0, 4))) = v284
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if base.Ui32(v273) < base.Ui32(v288) {
		v272 = v272 + int32(4)
		v273 = v273 + int32(1)
		goto L88
	} else {
		goto L90
	}
L89:
	;
	goto L87
L90:
	;
	goto L89
L91:
	;
	if v264 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	goto L93
L93:
	;
	if v207 != 0 {
		goto L98
	} else {
		goto L99
	}
L94:
	;
	goto L93
L95:
	;
	F_dlfree(m, v264)
	mBase = m.M
	goto L94
L96:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v304 == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v308 = F_malloc_usable_size(m, v264)
	mBase = m.M
	v311 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v308))
	goto L95
L98:
	;
	if v207 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	goto L100
L100:
	;
	if v143 != 0 {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	goto L100
L102:
	;
	F_dlfree(m, v207)
	mBase = m.M
	goto L101
L103:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v316 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v320 = F_malloc_usable_size(m, v207)
	mBase = m.M
	v323 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v320))
	goto L102
L105:
	;
	if v143 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	if v144 != 0 {
		goto L112
	} else {
		goto L113
	}
L108:
	;
	goto L107
L109:
	;
	F_dlfree(m, v143)
	mBase = m.M
	goto L108
L110:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v328 == int32(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v332 = F_malloc_usable_size(m, v143)
	mBase = m.M
	v335 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v332))
	goto L109
L112:
	;
	if v144 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	goto L114
L114:
	;
	return
L115:
	;
	goto L114
L116:
	;
	F_dlfree(m, v144)
	mBase = m.M
	goto L115
L117:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v340 == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v344 = F_malloc_usable_size(m, v144)
	mBase = m.M
	v347 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v344))
	goto L116
}
