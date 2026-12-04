package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7sp_head21check_unresolved_gotoEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2396, 4)))
	if v9 == v2 {
		v40 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v40
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2388, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v13 == int32(0) {
		v40 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = v13
	v18 = v2
	v19 = v12
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v20 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v40 = v35
	goto L1
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8748065)
	F_my_error(m, int32(1308), int32(0), v7)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v35 = v18
	goto L8
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v37 != 0 {
		v16 = v37
		v18 = v35
		v19 = v36
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	v35 = int32(1)
	goto L8
L11:
	;
	goto L5
}
func F__ZN7sp_head8optimizeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	v2 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v2
	v18 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v12 + v18
	v21 = m.G0
	v23 = v21 - v18
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v23
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v32 = l0 + int32(2348)
	v34 = v23 + int32(12)
	v35 = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if base.Ui32(v37) <= base.Ui32(v35) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v56 = v2
	goto L3
L3:
	;
	goto L11
L4:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v56 = v55
	goto L3
L5:
	;
	goto L4
L6:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	if v39 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	if v44 == int32(0) {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	base.MemoryFill(m, v34, int32(0), v39)
	goto L4
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	base.MemoryCopy(m, v34, v47+v35*v44, v44)
	goto L5
L11:
	;
	v57 = m.G1
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(372))), 0, 4)))
	goto L14
L12:
	;
	if v62 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v62 = F_thd_alloc(m, v60, int32(8))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	return
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	if v84 != 0 {
		goto L25
	} else {
		goto L26
	}
L19:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v84 = v72
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v56
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v74
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v23 == v76 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v62
	goto L24
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v62
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v82 = v80 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v82
	v84 = v82
	goto L18
L25:
	;
	v86 = l0 + int32(2348)
	v91 = v84
	goto L28
L26:
	;
	goto L27
L27:
	;
	v168 = int32(16)
	m.G0 = v23 + v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(18586424)
	v173 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v12 + v168
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if v178 == v173 {
		v283 = v2
		goto L51
	} else {
		goto L52
	}
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v96 == int32(18586424) {
		v154 = v91
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	if v154 != 0 {
		v91 = v154
		goto L28
	} else {
		goto L50
	}
L31:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v101 = v91 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v99
	if v101 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v23
	goto L34
L33:
	;
	goto L34
L34:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v107 == int32(0) {
		v154 = v101
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v112 = v107
	goto L36
L36:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4)))
	if v119 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v154 = v149
	goto L30
L38:
	;
	goto L37
L39:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 36, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32, int32, int32) int32)(m, v112, l0, v23)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L16
	} else {
		goto L40
	}
L40:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if base.Ui32(v124) <= base.Ui32(v122) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v127 = v23 + int32(12)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if base.Ui32(v129) <= base.Ui32(v122) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v147 != 0 {
		v112 = v147
		goto L36
	} else {
		goto L49
	}
L43:
	;
	goto L42
L44:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	if v131 == int32(0) {
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	if v136 == int32(0) {
		goto L43
	} else {
		goto L48
	}
L47:
	;
	base.MemoryFill(m, v127, int32(0), v131)
	goto L42
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	base.MemoryCopy(m, v127, v139+v122*v136, v136)
	goto L43
L49:
	;
	goto L38
L50:
	;
	goto L29
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4))) = v283
	m.G0 = v12 + int32(32)
	return
L52:
	;
	v182 = l0 + int32(2348)
	v188 = v2
	v190 = v2
	goto L53
L53:
	;
	v193 = v12 + int32(28)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	if base.Ui32(v195) <= base.Ui32(v190) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v283 = v270
	goto L51
L55:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v213
	if v213 == int32(0) {
		v283 = v188
		goto L51
	} else {
		goto L62
	}
L56:
	;
	goto L55
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4)))
	if v197 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4)))
	if v202 == int32(0) {
		goto L56
	} else {
		goto L61
	}
L60:
	;
	base.MemoryFill(m, v193, int32(0), v197)
	goto L55
L61:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	base.MemoryCopy(m, v193, v205+v190*v202, v202)
	goto L56
L62:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 20, 4)))
	if v217 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v275 = v190 + int32(1)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if base.Ui32(v275) < base.Ui32(v276) {
		v188 = v270
		v190 = v275
		goto L53
	} else {
		goto L76
	}
L64:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	m.T0[v221].(func(*base.Module, int32))(m, v213)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L16
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v188 == v190 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v270 = v188
	goto L63
L68:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 44, 4)))
	m.T0[v260].(func(*base.Module, int32, int32, int32))(m, v256, v188, v12+int32(16))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L16
	} else {
		goto L75
	}
L69:
	;
	F_set_dynamic(m, v182, v12+int32(12), v188)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L16
	} else {
		goto L70
	}
L70:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v231 = v229
	goto L71
L71:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	if v239 == int32(0) {
		goto L68
	} else {
		goto L73
	}
L73:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 8, 4)))
	m.T0[v243].(func(*base.Module, int32, int32, int32))(m, v239, v190, v188)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L16
	} else {
		goto L74
	}
L74:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v231 = v246
	goto L71
L75:
	;
	v270 = v188 + int32(1)
	goto L63
L76:
	;
	goto L54
}
func F__ZN7sp_head9add_instrEP27sp_instr_cursor_copy_struct(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v3
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = l0 + int32(36)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10560, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		if v25 != int32(5) {
			v72 = F_insert_dynamic(m, l0+int32(2348), v7+int32(12))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(16)
				return v72
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
			if v31 == int32(0) {
				v72 = F_insert_dynamic(m, l0+int32(2348), v7+int32(12))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v72
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v36 == int32(0) {
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v40
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2508, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v42
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4)))
						if v40 != 0 {
							v47 = v44
						} else {
							v47 = v36 + int32(4)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v47
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = l0 + int32(2508)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 8))) = int64(0)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4))) = v55 + int32(1)
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v54 + int32(188)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 188, 4))) = int32(0)
					}
					v72 = F_insert_dynamic(m, l0+int32(2348), v7+int32(12))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						m.G0 = v7 + int32(16)
						return v72
					}
				}
			}
		}
	}
}
func F__ZN7sp_headD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16769920)
	v14 = l0 + int32(2348)
	goto L2
L1:
	;
	goto L69
L2:
	;
	v16 = int32(0)
	goto L6
L3:
	;
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L67
	} else {
		goto L68
	}
L5:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	if v70 != 0 {
		goto L31
	} else {
		goto L32
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if base.Ui32(v16) < base.Ui32(v21) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v56 = v48
	goto L27
L8:
	;
	goto L7
L9:
	;
	goto L23
L10:
	;
	v24 = v9 + int32(8)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if base.Ui32(v26) <= base.Ui32(v16) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	goto L12
L12:
	;
	F_delete_dynamic(m, v14)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L21
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v44 != 0 {
		goto L9
	} else {
		goto L20
	}
L14:
	;
	goto L13
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v28 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v33 == int32(0) {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	base.MemoryFill(m, v24, int32(0), v28)
	goto L13
L19:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	base.MemoryCopy(m, v24, v36+v16*v33, v33)
	goto L14
L20:
	;
	goto L12
L21:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2332, 4)))
	if v48 != 0 {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	goto L5
L23:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
	m.T0[v50].(func(*base.Module, int32))(m, v44)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v16 = v16 + int32(1)
	goto L6
L25:
	;
	goto L4
L26:
	;
	goto L24
L27:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 40, 4)))
	F__ZN11sp_pcontextD2Ev(m, v56)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L4
	} else {
		goto L29
	}
L28:
	;
	goto L5
L29:
	;
	if v61 != 0 {
		v56 = v61
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	F__ZN11sp_pcontextD2Ev(m, v70)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	F__ZN11Query_arena10free_itemsEv(m, l0)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v76 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v78 = v76
	v79 = v75
	goto L39
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4))) = l0 + int32(584)
	v97 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4))) = int32(0)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4)))
	if v101 == v97 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	F_free_root(m, v78, int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v87 != 0 {
		v78 = v87
		v79 = v86
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	F_my_hash_free(m, l0+int32(2416))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L4
	} else {
		goto L60
	}
L44:
	;
	v105 = l0 + int32(2336)
	v107 = v101
	goto L45
L45:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4)))
	v116 = v114 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4))) = v116
	if v116 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L43
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4))) = v105
	goto L49
L48:
	;
	goto L49
L49:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v121 == int32(0) {
		goto L43
	} else {
		goto L50
	}
L50:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 2420, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4396, 4))) = int32(0)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 4)))
	F__Z7lex_endP3LEX(m, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 4)))
	if v131 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	goto L55
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 4))) = v121
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v137 != int32(18586424) {
		v107 = v137
		goto L45
	} else {
		goto L59
	}
L55:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	m.T0[v133].(func(*base.Module, int32))(m, v131)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	goto L4
L58:
	;
	goto L56
L59:
	;
	goto L46
L60:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	if v150 == int32(0) {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2324, 4))) = int32(0)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v155
	base.Simd_p_fx141(m, v150, v9)
	goto L62
L62:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
	m.T0[v166].(func(*base.Module, int32))(m, v150)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	F_free_root(m, v9+int32(8), int32(0))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L4
	} else {
		goto L66
	}
L64:
	;
	goto L4
L65:
	;
	goto L63
L66:
	;
	goto L3
L67:
	;
	return int32(0)
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	F_my_hash_free(m, l0+int32(508))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L74
L71:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L67
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	F__ZN8Sql_path4freeEv(m, l0+int32(252))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	m.G0 = v9 + int32(48)
	return l0
L76:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L67
	} else {
		goto L78
	}
L77:
	;
	goto L75
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
