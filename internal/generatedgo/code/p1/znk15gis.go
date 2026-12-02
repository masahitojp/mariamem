package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Gis_line_string12is_clockwiseEPi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v44 float64
	_ = v44
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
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
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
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
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 float64
	_ = v210
	var v211 float64
	_ = v211
	var v213 float64
	_ = v213
	var v214 float64
	_ = v214
	var v223 int32
	_ = v223
	var v224 float64
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v273 int32
	_ = v273
	var v283 int32
	_ = v283
	v3 = int32(0)
	v13, v13__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(80)
	m.G0 = v16
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, l0, v16+int32(76))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(80)
	return v283
L2:
	;
	return int32(0)
L3:
	;
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v283 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v29 = v16 + int32(8)
	v31 = v16 + int32(32)
	v37 = int32(2)
	v44 = float64(0)
	goto L11
L8:
	;
	v273 = v3
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v273
	v283 = v3
	goto L1
L10:
	;
	v273 = base.F64_lt(v224, float64(0))
	goto L9
L11:
	;
	v46, v46__h = 0x0, 0x0
	v47 = int32(0)
	base.Simd_p_v128_store(m, v31, v47, v46, v46__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))) = uint16(v47)
	v51 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v51
	base.Simd_p_v128_store(m, v29, v47, v13, v13__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 2))) = uint16(v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v51
	goto L14
L12:
	;
	v283 = int32(1)
	goto L1
L13:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 1))))
	if v225 == int32(1) {
		goto L56
	} else {
		goto L57
	}
L14:
	;
	v60 = F__ZN13Binary_string11realloc_rawEm(m, v31, int32(10))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v156 == int32(0) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L53
	}
L16:
	;
	v163 = int32(m.ExcTag)
	v164 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 1))))
	if v167 == int32(1) {
		goto L37
	} else {
		goto L38
	}
L17:
	;
	v62 = int32(0)
	if v60 != 0 {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 9, 1))) = uint8(v64)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v69 = F__ZN13Binary_string11realloc_rawEm(m, v29, v66+int32(10))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	if v69 != 0 {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v66+int32(9))), 0, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v78)), 0, 4))) = v75
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	v83 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v82 + v83
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v87)), 0, 4))) = v75
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v91 + v83
	v96 = v37 - int32(1)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 104, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32, int32, int32) int32)(m, l0, v96, v16+int32(28))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	if v101 != 0 {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
	if v96 == v104 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v106 = int32(1)
	goto L25
L24:
	;
	v106 = v37
	goto L25
L25:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 104, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, l0, v106, v16+int32(4))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L16
	} else {
		goto L26
	}
L26:
	;
	if v111 != 0 {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if base.Ui32(v113) < base.Ui32(int32(9)) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 5, 4)))
	if base.Ui32(v117-int32(8)) < base.Ui32(int32(-7)) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L29
	}
L29:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117<<(uint(int32(2))%32))), 18559024, 4)))
	if v124 == int32(0) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L30
	}
L30:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32) int32)(m, v16-int32(-64))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L16
	} else {
		goto L31
	}
L31:
	;
	if v130 == int32(0) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L32
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4))) = v116 + v113
	v136 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v116 + v136
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if base.Ui32(v139) < base.Ui32(v136) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 5, 4)))
	if base.Ui32(v143-int32(8)) < base.Ui32(int32(-7)) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L34
	}
L34:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143<<(uint(int32(2))%32))), 18559024, 4)))
	if v150 == int32(0) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L35
	}
L35:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 20, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32) int32)(m, v16+int32(52))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L16
	} else {
		goto L36
	}
L36:
	;
	goto L15
L37:
	;
	v170 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 1))) = uint8(v170)
	goto L40
L38:
	;
	goto L39
L39:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 1))))
	if v181 == int32(1) {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	F_my_free(m, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L2
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 1))) = uint8(v184)
	goto L48
L46:
	;
	goto L47
L47:
	;
	{
		m.ExcTag = uint32(v163)
		m.ExcVals[0] = uint64(v164)
		m.ExcPending = 1
	}
	goto L2
L48:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	F_my_free(m, v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L2
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = v142 + v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4))) = v142 + int32(9)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	if base.Ui32(v203) < base.Ui32(v204+int32(16)) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(v139) < base.Ui32(int32(25)) {
		v223 = v62
		v224 = v44
		goto L13
	} else {
		goto L55
	}
L55:
	;
	v210 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8)))
	v211 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 17, 8)))
	v213 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 9, 8)))
	v214 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 8)))
	v223 = int32(1)
	v224 = base.F64_add(v44, base.F64_sub(base.F64_mul(v210, v211), base.F64_mul(v213, v214)))
	goto L13
L56:
	;
	v228 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 1))) = uint8(v228)
	goto L59
L57:
	;
	goto L58
L58:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 1))))
	if v239 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L59:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	F_my_free(m, v230)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L58
L61:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L2
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v242 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 1))) = uint8(v242)
	goto L67
L65:
	;
	goto L66
L66:
	;
	if v223 != 0 {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	F_my_free(m, v244)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L66
L69:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L2
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
	if base.Ui32(v253) < base.Ui32(v37) {
		goto L10
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	goto L12
L75:
	;
	v37 = v37 + int32(1)
	v44 = v224
	goto L11
}
