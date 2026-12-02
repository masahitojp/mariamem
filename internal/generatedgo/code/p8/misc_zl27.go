package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL27buf_LRU_scan_and_free_blockm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v110 int64
	_ = v110
	var v115 int64
	_ = v115
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int64
	_ = v256
	var v258 int32
	_ = v258
	var v260 int64
	_ = v260
	var v265 int64
	_ = v265
	var v269 int32
	_ = v269
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v275 int64
	_ = v275
	v8 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740672, 0, 4)))
	if v146 != 0 {
		goto L39
	} else {
		goto L40
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v16 = base.I32_div_u_s(v14, int32(10))
	if base.Ui32(v10) <= base.Ui32(v16) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617404, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617412, 0, 4)))
	v22 = int32(2)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617408, 0, 4)))
	if base.Ui32((v26+int32(base.Ui32(v28)>>(uint(v22)%32)))*int32(50)) < base.Ui32(v19+int32(base.Ui32(v21)>>(uint(v22)%32))) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l0 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740708, 0, 4)))
	if v38 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v43 = v38
	v45 = int32(1)
	goto L8
L7:
	;
	v99 = int32(0)
	v100 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567288), int32(0), 4)))))
	if v100&int32(8192) == v99 {
		goto L30
	} else {
		goto L31
	}
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 200, 4)))
	v51 = base.AtomicLoad32_16u(m, v43, int32(178))
	if v51&int32(16) != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v97 = int32(0)
	goto L7
L10:
	;
	if v49 != 0 {
		goto L26
	} else {
		goto L27
	}
L11:
	;
	if v51&int32(32) != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v84 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v43, int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L22
	} else {
		goto L24
	}
L14:
	;
	v56 = int32(18739904)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739904, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739904, 0, 4))) = v58 + int32(1)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v64 = base.AtomicRmwAnd32_16u(m, v43, int32(178), int32(-17))
	v67 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, v43, int32(30), v67)
	goto L17
L17:
	;
	F__ZL20buf_LRU_remove_blockP10buf_page_t(m, v43)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	F__Z17buf_LRU_add_blockP10buf_page_tb(m, v43, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	goto L10
L22:
	;
	return int32(0)
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	if v84 == int32(0) {
		goto L10
	} else {
		goto L25
	}
L25:
	;
	v97 = int32(1)
	goto L7
L26:
	;
	if base.Ui32(v45) < base.Ui32(l0) {
		v43 = v49
		v45 = v45 + int32(1)
		goto L8
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L9
L29:
	;
	goto L28
L30:
	;
	if v97 == int32(0) {
		goto L1
	} else {
		goto L37
	}
L31:
	;
	v106 = base.I64_extend_i32_u(v45)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27556072, 0, 8))) = v106
	v108 = int32(27555976)
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555976, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555976, 0, 8))) = v110 + int64(1)
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27556080, 0, 8)))
	if v115 < v106 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27556080, 0, 8))) = v106
	goto L34
L33:
	;
	goto L34
L34:
	;
	v119 = int32(27555880)
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555880, 0, 8)))
	v122 = v121 + v106
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555880, 0, 8))) = v122
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555888, 0, 8)))
	if v122 <= v125 {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555888, 0, 8))) = v122
	if v97 == int32(0) {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	return int32(1)
L37:
	;
	return int32(1)
L38:
	;
	v156 = int32(0)
	if l0 == v156 {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v148 = base.AtomicLoad32_16u(m, v146, int32(178))
	if v148&int32(32) != 0 {
		v155 = v146
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740684, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740672, 0, 4))) = v153
	v155 = v153
	goto L38
L42:
	;
	goto L41
L43:
	;
	v249 = int32(0)
	v250 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567288), int32(0), 4)))))
	if v250&int32(1024) == v249 {
		goto L73
	} else {
		goto L74
	}
L44:
	;
	v244 = v156
	v245 = int32(0)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v160 = int32(0)
	if v155 == v160 {
		v244 = v156
		v245 = v160
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v165 = v155
	v169 = int32(1)
	goto L48
L48:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740672, 0, 4))) = v172
	v175 = base.AtomicLoad32_16u(m, v165, int32(178))
	v177 = v175 & int32(32)
	if v175&int32(16) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v244 = int32(0)
	v245 = v169
	goto L43
L50:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740672, 0, 4)))
	if v235 != 0 {
		goto L69
	} else {
		goto L70
	}
L51:
	;
	if v177 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	if v177 != 0 {
		goto L60
	} else {
		goto L61
	}
L54:
	;
	v195 = base.AtomicLoad32_16u(m, v165, int32(30))
	v197 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v165, int32(1))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L22
	} else {
		goto L57
	}
L55:
	;
	v185 = base.AtomicLoad32_16u(m, v165, int32(30))
	if v185 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v188 = int32(18739908)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739908, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739908, 0, 4))) = v190 + int32(1)
	goto L54
L57:
	;
	if v197 == int32(0) {
		goto L50
	} else {
		goto L58
	}
L58:
	;
	v201 = int32(1)
	if v195 != 0 {
		v244 = v201
		v245 = v169
		goto L43
	} else {
		goto L59
	}
L59:
	;
	v202 = int32(18739900)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739900, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739900, 0, 4))) = v204 + int32(1)
	v244 = v201
	v245 = v169
	goto L43
L60:
	;
	v208 = int32(18739904)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739904, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739904, 0, 4))) = v210 + int32(1)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v216 = base.AtomicRmwAnd32_16u(m, v165, int32(178), int32(-17))
	v219 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, v165, int32(30), v219)
	goto L63
L63:
	;
	F__ZL20buf_LRU_remove_blockP10buf_page_t(m, v165)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L50
L65:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L22
	} else {
		goto L68
	}
L66:
	;
	F__Z17buf_LRU_add_blockP10buf_page_tb(m, v165, int32(0))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	goto L64
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	if base.Ui32(v169) < base.Ui32(l0) {
		v165 = v235
		v169 = v169 + int32(1)
		goto L48
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	goto L49
L72:
	;
	goto L71
L73:
	;
	return v244
L74:
	;
	v256 = base.I64_extend_i32_u(v245)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555784, 0, 8))) = v256
	v258 = int32(27555688)
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555688, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555688, 0, 8))) = v260 + int64(1)
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555792, 0, 8)))
	if v265 < v256 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555792, 0, 8))) = v256
	goto L77
L76:
	;
	goto L77
L77:
	;
	v269 = int32(27555592)
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555592, 0, 8)))
	v272 = v271 + v256
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555592, 0, 8))) = v272
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555600, 0, 8)))
	if v272 <= v275 {
		goto L73
	} else {
		goto L78
	}
L78:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555600, 0, 8))) = v272
	goto L73
}
func F__ZL27do_varstring2_no_truncationPK10Copy_field(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v5)
	if v5 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v8 = int32(2)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		base.MemoryCopy(m, v7+v8, v10+v8, v5)
	} else {
	}
	return
}
func F__ZL27find_schema_table_in_pluginP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v5 = int32(0)
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v10 = int64(32)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v8), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(v10)%64))), base.I32_wrap_i64(v14), base.I32_wrap_i64(int64(base.Ui64(v14)>>(uint(v10)%64))), v5)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if v23 != 0 {
			v31 = v5
			return v31
		} else {
			v27 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, l1)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v13
				v31 = int32(1)
				return v31
			}
		}
	}
}
func F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v75 int32
	_ = v75
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v90 int32
	_ = v90
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v180 int32
	_ = v180
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v294 int32
	_ = v294
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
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
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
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
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int64
	_ = v473
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int64
	_ = v480
	var v481 int64
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v502 int32
	_ = v502
	var v505 int64
	_ = v505
	var v506 int64
	_ = v506
	var v508 int64
	_ = v508
	var v511 int64
	_ = v511
	var v514 int64
	_ = v514
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v520 int64
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v564 int32
	_ = v564
	v2 = l1
	v4 = int32(0)
	v13, v13__h = 0x0, 0x0
	v22 = m.G0
	v24 = v22 - int32(48)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 644, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8))) = int64(0)
	base.Simd_p_v128_store(m, l2, int32(32), v13, v13__h)
	base.Simd_p_v128_store(m, l2, int32(16), v13, v13__h)
	base.Simd_p_v128_store(m, l2, v4, v13, v13__h)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 648, 4)))
	if base.Ui32(v39) <= base.Ui32(v27) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v24 + int32(48)
	return v564
L2:
	;
	v538 = m.G1
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538+int32(368))), 0, 4)))
	goto L93
L3:
	;
	if v27 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = int32(8739310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(8717883)
	F_my_error(m, int32(1478), int32(0), v24)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L20
	} else {
		goto L92
	}
L6:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v27) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v180 = v4
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(32))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v27 * int32(464)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v24 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v24 + int32(40)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748312, 0, 4)))
	v217 = F_my_multi_malloc(m, int32(65552), v24+int32(16))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L20
	} else {
		goto L21
	}
L9:
	;
	v180 = v158 * int32(24)
	goto L8
L10:
	;
	v47 = v27 & int32(-4)
	v51 = v41 + int32(376)
	v52 = v47
	v60, v60__h = v13, v13__h
	goto L13
L11:
	;
	v104 = v4
	v106 = v4
	goto L12
L12:
	;
	v130 = v106*int32(120) + v41 + int32(16)
	v131 = v104
	v135 = v27 - v106
	goto L17
L13:
	;
	v75 = int32(0)
	v86, v86__h = base.Simd_p_fx176(m, v51-int32(360), v51-int32(240), v51-int32(120), v51, v60, v60__h)
	v90 = v52 - int32(4)
	if v90 != 0 {
		v51 = v51 + int32(480)
		v52 = v90
		v60, v60__h = v86, v86__h
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v93, v93__h = base.Simd_p_fx96(m, v86, v86__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v93, v93__h)
	v98 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v47 == v27 {
		v158 = v98
		goto L9
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v104 = v98
	v106 = v47
	goto L12
L17:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v149 = v148 + v131
	v153 = v135 - int32(1)
	if v153 != 0 {
		v130 = v130 + int32(120)
		v131 = v149
		v135 = v153
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v158 = v149
	goto L9
L19:
	;
	goto L18
L20:
	;
	return int32(0)
L21:
	;
	if v217 == int32(0) {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	if v27 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v236 = v4
	v237 = v4
	v242 = v4
	v243 = v4
	goto L26
L24:
	;
	v444 = v4
	v449 = v4
	v450 = v4
	goto L25
L25:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v451 != 0 {
		goto L66
	} else {
		goto L67
	}
L26:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v247 = v244 + v236*int32(120)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 72, 4)))
	v250 = v236 * int32(464)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+v251)), 4, 4))) = v253
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v250)), 0, 4))) = v257 & int32(2049)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v250)), 16, 4))) = v263
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 64, 4)))
	switch v265 {
	case 0, 3:
		goto L30
	case 1:
		goto L29
	default:
		v280 = v237
		goto L28
	}
L27:
	;
	v444 = v280
	v449 = v427
	v450 = v428
	goto L25
L28:
	;
	v282 = v236 + int32(1)
	if v253 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	v274 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+v250)), 12, 1))) = uint8(v274)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4)))
	v280 = v237 + v276 + int32(16)
	goto L28
L30:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	v268 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v250)), 12, 1))) = uint8(v268)
	v280 = v237 + int32(12)
	goto L28
L31:
	;
	v294 = v248
	v305 = v242
	v306 = v243
	goto L34
L32:
	;
	v427 = v242
	v428 = v243
	goto L33
L33:
	;
	if v282 != v27 {
		v236 = v282
		v237 = v280
		v242 = v427
		v243 = v428
		goto L26
	} else {
		goto L65
	}
L34:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 64, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 216, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32) int32)(m, v308)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L20
	} else {
		goto L36
	}
L35:
	;
	v427 = v385
	v428 = v386
	goto L33
L36:
	;
	if v307 != int32(1) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if base.Ui32(int32(5)) <= base.Ui32((v311-int32(15))&int32(255)) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v328 = v311
	goto L39
L39:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 20, 1))) = uint8(v328)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4))) = v333
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(12))), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 16, 2))) = uint16(v337)
	v341 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(24))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 14, 2))) = uint16(v341)
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 97, 1))))
	if v343&int32(9) != 0 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v322 = int32(2)
	goto L42
L41:
	;
	v322 = v311
	goto L42
L42:
	;
	if v311&int32(255) == int32(1) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v327 = v311
	goto L45
L44:
	;
	v327 = v322
	goto L45
L45:
	;
	v328 = v327
	goto L39
L46:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4)))
	if v355 != 0 {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4))) = int32(18519724)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 456, 4)))
	v350 = m.T0[v349].(func(*base.Module, int32) int32)(m, v308)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L20
	} else {
		goto L50
	}
L50:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v350
	goto L46
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v367
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 97, 1))))
	if v369&int32(2) == int32(0) {
		v384 = v366
		v385 = v305
		v386 = v306
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 102, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 21, 1))) = uint8(v357)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v366 = v356
	v367 = v359 - v360
	goto L51
L53:
	;
	goto L54
L54:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	v363 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 21, 1))) = uint8(v363)
	v366 = v362
	v367 = v363
	goto L51
L55:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 20, 1))))
	if v387 == int32(19) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v374 == int32(0) {
		v384 = v366
		v385 = v305
		v386 = v306
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 688, 4)))
	if v236 != v377 {
		v384 = v366
		v385 = v305
		v386 = v306
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 216, 4)))
	v381 = m.T0[v380].(func(*base.Module, int32) int32)(m, v308)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L20
	} else {
		goto L59
	}
L59:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	v384 = v383
	v385 = v381
	v386 = v282
	goto L55
L60:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 12, 2))) = uint16(v400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = v384 + int32(24)
	v406 = v294 + int32(28)
	if v406 != v248+v253*int32(28) {
		v294 = v406
		v305 = v385
		v306 = v386
		goto L34
	} else {
		goto L64
	}
L61:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 144, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 23, 1))) = uint8(v390)
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 22, 1))) = uint8(v392)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 136, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v400 = v394 - v395
	goto L60
L62:
	;
	goto L63
L63:
	;
	v397 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 22, 2))) = uint16(v397)
	v400 = v397
	goto L60
L64:
	;
	goto L35
L65:
	;
	goto L27
L66:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 688, 4)))
	v456 = v452 + v453*int32(464)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = v457 | int32(16)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 692, 4)))
	v465 = base.B2i32(v461 == int32(0))
	goto L68
L67:
	;
	v465 = v4
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v450
	v469 = m.G1
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469+int32(372))), 0, 4)))
	goto L69
L69:
	;
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 1816, 8)))
	if base.Ui64(int64(513)) <= base.Ui64(v473) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v476 = m.G1
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(372))), 0, 4)))
	goto L73
L71:
	;
	v481 = int64(512)
	goto L72
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 49, 1))) = uint8(v2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 1))) = uint8(v465)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8))) = v481
	v486 = base.I32_wrap_i64(v481)
	v487 = int32(4)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4)))
	if base.Ui32(v488) <= base.Ui32(v487) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 1816, 8)))
	v481 = v480
	goto L72
L74:
	;
	v491 = v487
	goto L76
L75:
	;
	v491 = v488
	goto L76
L76:
	;
	v494 = v444 + v491&int32(-4)
	if base.Ui32(v494+int32(516)) <= base.Ui32(v486) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v502 = base.I32_div_u_s(v486-int32(512), v494+int32(4))
	v505 = base.I64_extend_i32_u(v502)
	goto L79
L78:
	;
	v505 = int64(0)
	goto L79
L79:
	;
	v506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 8)))
	if base.Ui64(v506) < base.Ui64(v505) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v508 = v506
	goto L82
L81:
	;
	v508 = v505
	goto L82
L82:
	;
	if v506 == int64(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v511 = v505
	goto L85
L84:
	;
	v511 = v508
	goto L85
L85:
	;
	if base.Ui64(int64(4294967295)) <= base.Ui64(v511) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v514 = int64(4294967295)
	goto L88
L87:
	;
	v514 = v511
	goto L88
L88:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = uint32(v514)
	v516 = int64(4294967295)
	v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 400, 8)))
	if base.Ui64(v516) <= base.Ui64(v517) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v520 = v516
	goto L91
L90:
	;
	v520 = v517
	goto L91
L91:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = uint32(v520)
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v524
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v526
	v564 = int32(0)
	goto L1
L92:
	;
	v564 = int32(138)
	goto L1
L93:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4)))
	v564 = v542
	goto L1
}
func F__ZL27innobase_update_foreign_tryP23ha_innobase_inplace_ctxP5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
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
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v138 int32
	_ = v138
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v433 int32
	_ = v433
	v4 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(32)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4)))
	v28 = v21 + int32(184)
	if v26 == v28 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v158 = int32(1)
	goto L3
L2:
	;
	v35 = v26
	v36 = v4
	goto L4
L3:
	;
	m.G0 = v24 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v158
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v163 != 0 {
		goto L40
	} else {
		goto L41
	}
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v50 = F___strchrnul(m, v48, int32(-1))
	mBase = m.M
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v52 == int32(255) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v158 = v138 + int32(1)
	goto L3
L6:
	;
	v77 = F_strtoul(m, v72, v24+int32(12), int32(10))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	if v56 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v56 = v50
	goto L10
L9:
	;
	v56 = int32(0)
	goto L10
L10:
	;
	goto L7
L11:
	;
	v59 = int32(47)
	v60 = F___strchrnul(m, v48, v59)
	mBase = m.M
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v62 == v59 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v69 = v56
	goto L13
L13:
	;
	v72 = v69 + int32(1)
	goto L6
L14:
	;
	if v66 == int32(0) {
		v72 = v48
		goto L6
	} else {
		goto L18
	}
L15:
	;
	v66 = v60
	goto L17
L16:
	;
	v66 = int32(0)
	goto L17
L17:
	;
	goto L14
L18:
	;
	v69 = v66
	goto L13
L19:
	;
	return int32(0)
L20:
	;
	if base.Ui32(v36) < base.Ui32(v77) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v82 = v77
	goto L23
L22:
	;
	v82 = v36
	goto L23
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v85 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v84 != 0 {
		goto L34
	} else {
		goto L35
	}
L25:
	;
	v89 = v85
	goto L28
L26:
	;
	goto L27
L27:
	;
	v107 = v35
	goto L31
L28:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v102 != 0 {
		v89 = v102
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v126 = v89
	goto L24
L31:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v107 != v120 {
		v107 = v119
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v126 = v119
	goto L24
L33:
	;
	goto L32
L34:
	;
	v138 = v36
	goto L36
L35:
	;
	v138 = v82
	goto L36
L36:
	;
	if v126 != v28 {
		v35 = v126
		v36 = v138
		goto L4
	} else {
		goto L37
	}
L37:
	;
	goto L5
L38:
	;
	m.G0 = v19 + int32(32)
	return v433
L39:
	;
	v433 = int32(1)
	goto L38
L40:
	;
	v173 = v4
	v175 = v4
	goto L43
L41:
	;
	goto L42
L42:
	;
	v350 = int32(0)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v351 == v350 {
		v433 = v350
		goto L38
	} else {
		goto L84
	}
L43:
	;
	v181 = v19 + int32(28)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v175)), 0, 4)))
	v187 = m.G0
	v189 = v187 - int32(32)
	m.G0 = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	if v191 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 20, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 16, 4))) = v183
	v197 = int32(0)
	v202 = F_snprintf(m, v197, v197, int32(8423966), v189+int32(16))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L19
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	m.G0 = v189 + int32(32)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 44, 4)))
	if v265 != 0 {
		goto L60
	} else {
		goto L61
	}
L48:
	;
	v205 = v202 + int32(1)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(24))), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(36))), 0, 4)))
	v217 = v202&int32(-8) + int32(8)
	v218 = v213 + v217
	if base.Ui32(v210) < base.Ui32(v218) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4))) = v245
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = v247 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v183
	v254 = F_snprintf(m, v245, v205, int32(8423966), v189)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L19
	} else {
		goto L59
	}
L50:
	;
	goto L53
L51:
	;
	v235 = v207
	v236 = v213
	v237 = v218
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(36))), 0, 4))) = v237
	v245 = v235 + v236
	goto L49
L53:
	;
	v220 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v206, v205)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v228 = int32(0)
	if v220 == v228 {
		v245 = v228
		goto L49
	} else {
		goto L58
	}
L55:
	;
	m.ExcPending = 0
	m.G0 = v189
	F__ZSt9terminatev(m)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L19
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(36))), 0, 4)))
	v235 = v220
	v236 = v233
	v237 = v233 + v217
	goto L52
L59:
	;
	goto L47
L60:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 12, 4)))
	v318 = F__Z37dict_create_add_foreign_to_dictionaryPKcPK14dict_foreign_tP5trx_t(m, v317, v186, l1)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L19
	} else {
		goto L78
	}
L61:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 24, 4)))
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 2))))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 48, 4)))
	v273 = int32(10)
	v277 = int32(0)
	v280 = F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_(m, v266, v267, v268, v269&int32(1023), v272, int32(base.Ui32(v269)>>(uint(v273)%32))&v273, v277, v277, v277)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L19
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 44, 4))) = v280
	if v280 != 0 {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	v285 = F___strchrnul(m, v283, int32(-1))
	mBase = m.M
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	if v287 == int32(255) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = l2
	F_my_error(m, int32(1825), int32(0), v19)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L19
	} else {
		goto L77
	}
L65:
	;
	if v291 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v291 = v285
	goto L68
L67:
	;
	v291 = int32(0)
	goto L68
L68:
	;
	goto L65
L69:
	;
	v294 = int32(47)
	v295 = F___strchrnul(m, v283, v294)
	mBase = m.M
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
	if v297 == v294 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v304 = v291
	goto L71
L71:
	;
	v307 = v304 + int32(1)
	goto L64
L72:
	;
	if v301 == int32(0) {
		v307 = v283
		goto L64
	} else {
		goto L76
	}
L73:
	;
	v301 = v295
	goto L75
L74:
	;
	v301 = int32(0)
	goto L75
L75:
	;
	goto L72
L76:
	;
	v304 = v301
	goto L71
L77:
	;
	goto L39
L78:
	;
	if v318 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v320
	F_my_error(m, int32(1823), int32(0), v19+int32(16))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L19
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v331 = v173 + int32(1)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v331) < base.Ui32(v332) {
		v173 = v331
		v175 = v175 + int32(4)
		goto L43
	} else {
		goto L83
	}
L82:
	;
	goto L39
L83:
	;
	goto L44
L84:
	;
	v354 = int32(0)
	v359 = v354
	v367 = v354
	goto L86
L85:
	;
	F__Z15my_error_innodb7dberr_tPKcm(m, v384, l2, int32(0))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L19
	} else {
		goto L93
	}
L86:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v359)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4)))
	v376 = F__Z16pars_info_createv(m)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L19
	} else {
		goto L88
	}
L87:
	;
	v433 = int32(0)
	goto L38
L88:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v376, int32(8668052), v375)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L19
	} else {
		goto L89
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8412572)
	v384 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v376, int32(16872208), l1)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L19
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8951523)
	if v384 != 0 {
		goto L85
	} else {
		goto L91
	}
L91:
	;
	v391 = v367 + int32(1)
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.Ui32(v391) < base.Ui32(v392) {
		v359 = v359 + int32(4)
		v367 = v391
		goto L86
	} else {
		goto L92
	}
L92:
	;
	goto L87
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4))) = int32(0)
	goto L39
}
func F__ZL27join_tab_cmp_embedded_firstPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 668, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 668, 4)))
	if l0 == v10 {
		if l0 == v8 {
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 248, 8)))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 248, 8)))
			if base.Ui64(v19) < base.Ui64(v18) {
				return int32(1)
			} else {
				if base.Ui64(v18) < base.Ui64(v19) {
					return int32(-1)
				} else {
					if base.Ui32(v9) < base.Ui32(v7) {
						v30 = int32(-1)
					} else {
						v30 = int32(0)
					}
					if base.Ui32(v7) < base.Ui32(v9) {
						v32 = int32(1)
					} else {
						v32 = v30
					}
					return v32
				}
			}
		} else {
			return int32(-1)
		}
	} else {
		if l0 != v8 {
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 248, 8)))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 248, 8)))
			if base.Ui64(v19) < base.Ui64(v18) {
				return int32(1)
			} else {
				if base.Ui64(v18) < base.Ui64(v19) {
					return int32(-1)
				} else {
					if base.Ui32(v9) < base.Ui32(v7) {
						v30 = int32(-1)
					} else {
						v30 = int32(0)
					}
					if base.Ui32(v7) < base.Ui32(v9) {
						v32 = int32(1)
					} else {
						v32 = v30
					}
					return v32
				}
			}
		} else {
			return int32(1)
		}
	}
}
func F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int64
	_ = v65
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int64
	_ = v188
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v230 int32
	_ = v230
	var v234 int64
	_ = v234
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int64
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int64
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v302 int32
	_ = v302
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v9&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8873735), int32(8703457), int32(431))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L13
	} else {
		goto L78
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8798054), int32(8703457), int32(429))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L13
	} else {
		goto L77
	}
L3:
	;
	return
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(42))), 0, 2))))
	v16 = int32(8)
	v24 = (v15<<(uint(v16)%32)|int32(base.Ui32(v15)>>(uint(v16)%32)))&int32(32767) - int32(2)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 2))))
	if v28 != 0 {
		v36 = v24 * int32(6)
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v38 = base.AtomicLoad32_16u(m, l0, int32(178))
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))))
	if base.Ui32(v39) <= base.Ui32(int32(94)) {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v31&int32(64) != 0 {
		v36 = v24 * int32(15)
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v36 = v24 << (uint(int32(1)) % 32)
	goto L5
L8:
	;
	v46 = v36 + int32(base.Ui32(v38)>>(uint(int32(6))%32))*int32(20)
	v50 = base.AtomicLoad32_16u(m, l0, int32(178))
	v52 = v50 & int32(7)
	if v52 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v55 = int32(512) << (uint(v52) % 32)
	goto L11
L10:
	;
	v55 = int32(0)
	goto L11
L11:
	;
	if base.Ui32(v55) < base.Ui32(v46+v39) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	F__ZN5mtr_t4initEP11buf_block_t(m, l2, l0)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v65) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v139&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L16:
	;
	v68 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v68))
	goto L15
L17:
	;
	goto L18
L18:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v73 = v71 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v73)
	if v71&int32(3) == int32(1) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	goto L15
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v79 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v87 = v84
	v88 = v79 << (uint(int32(3)) % 32)
	goto L22
L22:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	if v91 != l0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L19
L24:
	;
	v123 = int32(8)
	v126 = v88 - v123
	if v126 != 0 {
		v87 = v87 + v123
		v88 = v126
		goto L22
	} else {
		goto L32
	}
L25:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(4))), 0, 4)))
	if v95&int32(6) == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	if v95&int32(16) != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(4))), 0, 4))) = v95 | int32(16)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v107&int32(8) != 0 {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v111 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v111) < base.Ui64(int64(2)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v119 = int32(8)
	goto L31
L30:
	;
	v119 = int32(0)
	goto L31
L31:
	;
	v120 = v112&int32(247) | v119
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v120)
	goto L15
L32:
	;
	goto L23
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v59)
	if v46 == int32(0) {
		goto L3
	} else {
		goto L44
	}
L34:
	;
	v142 = int32(8)
	v143 = v60 + v142
	v145 = v59 - v142
	if base.Ui32(v145) <= base.Ui32(int32(490)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v151 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v148, l0, v145, int32(1), int32(8))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L13
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v163 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v160, l0, v145, int32(0), int32(8))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L13
	} else {
		goto L42
	}
L38:
	;
	if v145 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	base.MemoryCopy(m, v151, v143, v145)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 516, 4))) = v145 + v151 - v154 - int32(8)
	goto L33
L42:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 516, 4))) = v163 - v165 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l2+int32(160), v143, v145)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L13
	} else {
		goto L43
	}
L43:
	;
	goto L33
L44:
	;
	v182 = base.AtomicLoad32_16u(m, l0, int32(178))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v188) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v264 = v182 & int32(7)
	if v264 != 0 {
		goto L63
	} else {
		goto L64
	}
L46:
	;
	v191 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v191))
	goto L45
L47:
	;
	goto L48
L48:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v196 = v194 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v196)
	if v194&int32(3) == int32(1) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	goto L45
L50:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v202 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v210 = v207
	v211 = v202 << (uint(int32(3)) % 32)
	goto L52
L52:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	if v214 != l0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L49
L54:
	;
	v246 = int32(8)
	v249 = v211 - v246
	if v249 != 0 {
		v210 = v210 + v246
		v211 = v249
		goto L52
	} else {
		goto L62
	}
L55:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(4))), 0, 4)))
	if v218&int32(6) == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	if v218&int32(16) != 0 {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(4))), 0, 4))) = v218 | int32(16)
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v230&int32(8) != 0 {
		goto L49
	} else {
		goto L58
	}
L58:
	;
	v234 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v234) < base.Ui64(int64(2)) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v242 = int32(8)
	goto L61
L60:
	;
	v242 = int32(0)
	goto L61
L61:
	;
	v243 = v235&int32(247) | v242
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v243)
	goto L45
L62:
	;
	goto L53
L63:
	;
	v267 = int32(512) << (uint(v264) % 32)
	goto L65
L64:
	;
	v267 = int32(0)
	goto L65
L65:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v268&int32(1) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v267)
	goto L3
L67:
	;
	v271 = v267 - v46
	v272 = v183 + v271
	if base.Ui32(v46) <= base.Ui32(int32(490)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v279 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v275, l0, v46, int32(1), v271&int32(65535))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L13
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v292 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v288, l0, v46, int32(0), v271&int32(65535))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L13
	} else {
		goto L75
	}
L71:
	;
	if v46 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	base.MemoryCopy(m, v279, v272, v46)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 516, 4))) = v279 + v46 - v282 - int32(8)
	goto L66
L75:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 516, 4))) = v292 - v294 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l2+int32(160), v272, v46)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L13
	} else {
		goto L76
	}
L76:
	;
	goto L66
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
