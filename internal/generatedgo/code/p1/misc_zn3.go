package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN30Json_schema_dependent_required14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v281 int32
	_ = v281
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v17 = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v18 == v17 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v281
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	v22 = F_json_scan_next(m, l3)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(8680110)
	F_my_error(m, int32(4193), int32(0), v15+int32(32))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L6
	} else {
		goto L77
	}
L5:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v281 = base.B2i32(v262 != int32(0))
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v22 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L9
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	if v38 < v21 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L5
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	if v40 != int32(1) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v246 = F_json_scan_next(m, l3)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L6
	} else {
		goto L75
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L14
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v57 = F_json_read_keyname_chr(m, l3)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L6
	} else {
		goto L16
	}
L15:
	;
	v61 = F_json_read_value(m, l3)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L6
	} else {
		goto L18
	}
L16:
	;
	if v57 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	if v61 != 0 {
		v281 = v17
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v63 == int32(2) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v74 != 0 {
		goto L32
	} else {
		goto L33
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v68 = F_alloc_root(m, v66, int32(16))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L6
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(8680110)
	F_my_error(m, int32(4193), int32(0), v15+int32(16))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L6
	} else {
		goto L31
	}
L24:
	;
	if v68 == int32(0) {
		v281 = v17
		goto L1
	} else {
		goto L25
	}
L25:
	;
	goto L26
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v74 = F_alloc_root(m, v72, int32(24))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L6
	} else {
		goto L30
	}
L29:
	;
	goto L20
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	v281 = v17
	goto L1
L32:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v91 = v56 - v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v90
	v95 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v91
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 2))) = uint16(v95)
	goto L34
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v68 + int32(4)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	v111 = F_json_scan_next(m, l3)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L6
	} else {
		goto L36
	}
L35:
	;
	goto L67
L36:
	;
	if v111 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	goto L38
L38:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	if v125 < v110 {
		goto L35
	} else {
		goto L40
	}
L39:
	;
	goto L35
L40:
	;
	v127 = F_json_read_value(m, l3)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L6
	} else {
		goto L42
	}
L41:
	;
	goto L48
L42:
	;
	if v127 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v131 == int32(3) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8680110)
	F_my_error(m, int32(4193), int32(0), v15)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L6
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	v281 = v17
	goto L1
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v142 = F_alloc_root(m, v140, int32(24))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v142 != 0 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L6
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
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v150
	v156 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))) = v152
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 2))) = uint16(v156)
	goto L55
L54:
	;
	goto L55
L55:
	;
	goto L56
L56:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v166 = F_alloc_root(m, v164, int32(8))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v166 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L6
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	v191 = F_json_scan_next(m, l3)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L6
	} else {
		goto L65
	}
L62:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(0)
	goto L61
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = int32(18586424)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v166
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v185
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v187 + int32(1)
	goto L61
L65:
	;
	if v191 == int32(0) {
		goto L38
	} else {
		goto L66
	}
L66:
	;
	goto L39
L67:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v209 = F_alloc_root(m, v207, int32(8))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v209 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L6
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
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = int32(0)
	goto L12
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(18586424)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = v209
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v228
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v230 + int32(1)
	goto L12
L75:
	;
	if v246 == int32(0) {
		goto L9
	} else {
		goto L76
	}
L76:
	;
	goto L10
L77:
	;
	v281 = v17
	goto L1
}
func F__ZN30Json_schema_pattern_properties14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v237 int32
	_ = v237
	v10, v10__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v18 != v17 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v237
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8493672)
	F_my_error(m, int32(4193), int32(0), v15)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	goto L7
L5:
	;
	return int32(0)
L6:
	;
	v237 = v17
	goto L1
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v31 = F_alloc_root(m, v29, int32(84))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v42 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v31, l1, int32(8953159), int32(0), v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v31
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	v47 = F_json_scan_next(m, l3)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	if v47 != 0 {
		v237 = int32(0)
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L18
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	if v45 <= v61 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v237 = int32(0)
	goto L1
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	if v63 != int32(1) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v212 = F_json_scan_next(m, l3)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L62
	}
L24:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L25
L25:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v80 = F_json_read_keyname_chr(m, l3)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L27
	}
L26:
	;
	v84 = int32(1)
	v85 = F_json_read_value(m, l3)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L29
	}
L27:
	;
	if v80 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	if v85 != 0 {
		v237 = v84
		goto L1
	} else {
		goto L30
	}
L30:
	;
	goto L31
L31:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v89 = F_alloc_root(m, v87, int32(132))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v89 == int32(0) {
		goto L23
	} else {
		goto L36
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L5
	} else {
		goto L35
	}
L34:
	;
	goto L32
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v99 = int32(0)
	base.MemoryFill(m, v89, v99, int32(132))
	v102 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = int32(18486656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4))) = v99
	v108 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 1))) = uint8(v108)
	v110, v110__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v89, int32(24), v110, v110__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 2))) = uint16(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 4))) = v102
	base.Simd_p_v128_store(m, v89, int32(56), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 72, 2))) = uint16(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 76, 4))) = v102
	base.Simd_p_v128_store(m, v89, int32(80), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 96, 2))) = uint16(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 100, 4))) = v102
	base.Simd_p_v128_store(m, v89, int32(104), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 120, 2))) = uint16(v99)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 13, 1))))
	if v137&int32(16) != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v141 = F__ZN3THD19make_string_literalEPKcm17enum_repertoire_t(m, l1, v66, v79-v66, v140)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L41
	}
L38:
	;
	v140 = int32(223)
	goto L40
L39:
	;
	v140 = int32(255)
	goto L40
L40:
	;
	goto L37
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 124, 4))) = v141
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti(m, v89, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4))) = v147 & int32(-9)
	goto L43
L43:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v153 = F_alloc_root(m, v151, int32(12))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v153 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L5
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	goto L54
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 4))) = int32(0)
	goto L48
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 4))) = v153
	v171 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, v153, l6)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L5
	} else {
		goto L52
	}
L52:
	;
	if v171 != 0 {
		v237 = v84
		goto L1
	} else {
		goto L53
	}
L53:
	;
	goto L48
L54:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v175 = F_alloc_root(m, v173, int32(8))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v175 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L5
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(0)
	goto L23
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(18586424)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v175
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v196 + int32(1)
	goto L23
L62:
	;
	if v212 == int32(0) {
		goto L18
	} else {
		goto L63
	}
L63:
	;
	goto L22
}
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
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
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	v13 = l2
	v14 = l3
	goto L1
L1:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v13)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	return int32(1)
L3:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 108, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32) int32)(m, v13)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L7
	} else {
		goto L36
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v121
	return int32(0)
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v44 == int32(0) {
		goto L3
	} else {
		goto L18
	}
L6:
	;
	if v36 == int32(0) {
		goto L5
	} else {
		goto L15
	}
L7:
	;
	return int32(0)
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v23 == v29 {
		v36 = v23
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if v23 == int32(18770180) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v36 = v29
	goto L6
L12:
	;
	goto L13
L13:
	;
	if v29 != int32(18770180) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v36 = v23
	goto L6
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v36, v13, v14)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	if v41 != 0 {
		v121 = v41
		goto L4
	} else {
		goto L17
	}
L17:
	;
	goto L5
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v48&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v106*int32(12))), 8, 4)))
	if v114 == int32(0) {
		goto L3
	} else {
		goto L35
	}
L20:
	;
	v58 = v47
	v59 = int32(0)
	goto L23
L21:
	;
	goto L22
L22:
	;
	v80 = v47
	v81 = int32(0)
	goto L30
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v13 == v64 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L3
L25:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(4))), 0, 4)))
	if v68 == v14 {
		v106 = v59
		goto L19
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v73 = v59 + int32(1)
	if v44 != v73 {
		v58 = v58 + int32(12)
		v59 = v73
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	goto L24
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(4))), 0, 4)))
	if base.B2i32(v13 == v86)&base.B2i32(v90 == v14) != 0 {
		v106 = v81
		goto L19
	} else {
		goto L32
	}
L31:
	;
	goto L3
L32:
	;
	if base.B2i32(v14 == v86)&base.B2i32(v13 == v90) != 0 {
		v106 = v81
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v99 = v81 + int32(1)
	if v99 != v44 {
		v80 = v80 + int32(12)
		v81 = v99
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	v121 = v114
	goto L4
L36:
	;
	if v142 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v144 = v142
	goto L39
L38:
	;
	v144 = v13
	goto L39
L39:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 108, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L7
	} else {
		goto L40
	}
L40:
	;
	if v147 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v149 = v147
	goto L43
L42:
	;
	v149 = v14
	goto L43
L43:
	;
	if v142|v147 != 0 {
		v13 = v144
		v14 = v149
		goto L1
	} else {
		goto L44
	}
L44:
	;
	goto L2
}
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v127
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
	v127 = int32(0)
	goto L1
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751408, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4)))
	if v37 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L4:
	;
	if v26 == int32(0) {
		goto L3
	} else {
		goto L13
	}
L5:
	;
	return int32(0)
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v13 == v19 {
		v26 = v13
		goto L4
	} else {
		goto L8
	}
L8:
	;
	if v13 == int32(18770180) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v26 = v19
	goto L4
L10:
	;
	goto L11
L11:
	;
	if v19 != int32(18770180) {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v26 = v13
	goto L4
L13:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, v26, v29, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	if v32 != 0 {
		v114 = v32
		goto L2
	} else {
		goto L15
	}
L15:
	;
	goto L3
L16:
	;
	return int32(1)
L17:
	;
	goto L18
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 1))))
	if v44&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v100*int32(12))), 8, 4)))
	if v109 != 0 {
		v114 = v109
		goto L2
	} else {
		goto L35
	}
L20:
	;
	v52 = v43
	v53 = int32(0)
	goto L23
L21:
	;
	goto L22
L22:
	;
	v74 = v43
	v75 = int32(0)
	goto L30
L23:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v42 == v59 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v127 = v67
	goto L1
L25:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(4))), 0, 4)))
	if v63 == l1 {
		v100 = v53
		goto L19
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v67 = int32(1)
	v69 = v53 + v67
	if v37 != v69 {
		v52 = v52 + int32(12)
		v53 = v69
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	goto L24
L30:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4)))
	if base.B2i32(v42 == v81)&base.B2i32(v85 == l1) != 0 {
		v100 = v75
		goto L19
	} else {
		goto L32
	}
L31:
	;
	v127 = v93
	goto L1
L32:
	;
	if base.B2i32(l1 == v81)&base.B2i32(v85 == v42) != 0 {
		v100 = v75
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v93 = int32(1)
	v95 = v75 + v93
	if v37 != v95 {
		v74 = v74 + int32(12)
		v75 = v95
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	return int32(1)
}
func F__ZN30Type_handler_hybrid_field_typeC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18769848)
	return l0
}
func F__ZN32Create_func_json_array_intersect12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v85 int32
	_ = v85
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	if l3 != 0 {
		v8 = l2
	} else {
		v8 = int32(0)
	}
	if v8 == int32(0) {
		v12 = int32(0)
		F_my_error(m, int32(1582), v12, v12)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v18 + int32(1)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v24 = F_alloc_root(m, v22, int32(824))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v24 != 0 {
					v32 = F__ZN4ItemC2EP3THD(m, v24, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4))) = int32(2)
					v35 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4))) = v35
					v37 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 1))) = uint8(v37)
					v39 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 8))) = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = l2
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 8))) = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4))) = v32 + int32(88)
					v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 2))))
					v52 = v50 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 2))) = uint16(v52)
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
					v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
					v56 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 2))) = uint16(v56)
					v58 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 4))) = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16743828)
					v62, v62__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v32, int32(132), v62, v62__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 2))) = uint16(v35)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4))) = v58
					base.Simd_p_v128_store(m, v32, int32(156), v5, v5__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 172, 2))) = uint16(v35)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 176, 4))) = v58
					base.Simd_p_v128_store(m, v32, int32(180), v5, v5__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 196, 2))) = uint16(v35)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 368, 2))) = uint16(v35)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 201, 2))) = uint16(v35)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 200, 1))) = uint8(v35)
					v85 = v55 | v54
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 70, 2))) = uint16(v85)
				} else {
				}
				return v24
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v18 + int32(1)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v24 = F_alloc_root(m, v22, int32(824))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v24 != 0 {
				v32 = F__ZN4ItemC2EP3THD(m, v24, l1)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4))) = int32(2)
				v35 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4))) = v35
				v37 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 1))) = uint8(v37)
				v39 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 8))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 8))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4))) = v32 + int32(88)
				v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 2))))
				v52 = v50 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 2))) = uint16(v52)
				v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				v56 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 2))) = uint16(v56)
				v58 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 4))) = v58
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16743828)
				v62, v62__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v32, int32(132), v62, v62__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 2))) = uint16(v35)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4))) = v58
				base.Simd_p_v128_store(m, v32, int32(156), v5, v5__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 172, 2))) = uint16(v35)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 176, 4))) = v58
				base.Simd_p_v128_store(m, v32, int32(180), v5, v5__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 196, 2))) = uint16(v35)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 368, 2))) = uint16(v35)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 201, 2))) = uint16(v35)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 200, 1))) = uint8(v35)
				v85 = v55 | v54
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 70, 2))) = uint16(v85)
			} else {
			}
			return v24
		}
	}
}
func F__ZN33Item_func_json_object_filter_keys7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
	if v2 == int32(1) {
		F_my_hash_free(m, l0+int32(180))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 177, 1))))
			if v9 == int32(1) {
				F_free_root(m, l0+int32(244), int32(0))
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return
				} else {
					v17 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v17)
					v19 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v19)
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					if v21 != 0 {
						v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v22
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
					v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v28 = v26 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v28)
					v30 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v30)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
					return
				}
			} else {
				v17 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v17)
				v19 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v19)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				if v21 != 0 {
					v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v22
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v28 = v26 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v28)
				v30 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v30)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
				return
			}
		}
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 177, 1))))
		if v9 == int32(1) {
			F_free_root(m, l0+int32(244), int32(0))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				v17 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v17)
				v19 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v19)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				if v21 != 0 {
					v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v22
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v28 = v26 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v28)
				v30 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v30)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
				return
			}
		} else {
			v17 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v17)
			v19 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v19)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			if v21 != 0 {
				v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v22
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v28 = v26 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v28)
			v30 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v30)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
			return
		}
	}
}
func F__ZN33Item_func_json_object_filter_keysD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16744768)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN38Sql_cmd_alter_table_truncate_partition7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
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
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int64
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int64
	_ = v206
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v532 int32
	_ = v532
	var v553 int32
	_ = v553
	var v566 int32
	_ = v566
	var v576 int32
	_ = v576
	var v589 int32
	_ = v589
	var v592 int64
	_ = v592
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v626 int64
	_ = v626
	var v631 int64
	_ = v631
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	v3 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(32)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v22 + int32(8)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4280, 4))) = v36 | int32(2112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 756, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4))) = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = int32(16771120)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v56 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, l1, v46+int32(3528), v22+int32(24), v22+int32(20), v3, v22+int32(28))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(32)
	return v646
L2:
	;
	return int32(0)
L3:
	;
	if v56 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v60 = int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 3528, 1))))
	if v62&int32(64) == int32(0) {
		v646 = v60
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 148, 4)))
	if v170 != 0 {
		goto L45
	} else {
		goto L46
	}
L7:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	if v68 != int32(1146) {
		v646 = v60
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 556, 4)))
	if v71 == int32(5) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v74 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 544, 8))) = v74
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 8))) = v74
	v78 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 17, 2))) = uint16(v78)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 564, 1))))
	if v80 == v78 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v97 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10464, 1))) = uint8(v97)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v99 == int32(2) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	goto L11
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 536, 8))) = int64(0)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 688, 4)))
	v88 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 80, 4))) = v88
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 1))) = uint8(v88)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 560, 4)))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 564, 1))))
	if v94 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v95 = v92
	goto L18
L17:
	;
	v95 = v88
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 556, 4))) = v95
	goto L12
L19:
	;
	F__ZN3THD12reset_killedEv(m, l1)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L2
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v104 = m.G1
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(368))), 0, 4)))
	goto L23
L22:
	;
	goto L21
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = int32(0)
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v110 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v113 = int32(1)
	v116 = F__Z28write_bin_log_with_if_existsP3THDbbbb(m, l1, v113, v113, int32(0))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v121 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	if v116 != 0 {
		v646 = v60
		goto L1
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v129 = int64(0)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 556, 4)))
	switch v133 - int32(3) {
	case 0:
		goto L36
	default:
		goto L35
	case 2, 3:
		goto L33
	}
L30:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 564, 1))))
	if v124 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v646 = int32(0)
	goto L1
L32:
	;
	v646 = int32(0)
	goto L1
L33:
	;
	goto L32
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 544, 8))) = v129
	goto L42
L35:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 688, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 552, 4))) = v145
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 536, 8))) = v129
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 564, 1))))
	if v150 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 688, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 60, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 536, 8))) = v138 + v129
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 552, 4))) = v137 + v141
	goto L34
L37:
	;
	v151 = int32(3)
	goto L39
L38:
	;
	v151 = int32(1)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 556, 4))) = v151
	if v150 == int32(0) {
		goto L34
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 560, 4))) = int32(3)
	goto L34
L42:
	;
	goto L43
L43:
	;
	v163 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(18))), 0, 1))) = uint8(v163)
	goto L33
L44:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 332, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32) int32)(m, v180, int32(8743260))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L2
	} else {
		goto L50
	}
L45:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 244, 4)))
	if v171 == int32(0) {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v175 = int32(0)
	F_my_error(m, int32(1505), v175, v175)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L2
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v646 = int32(1)
	goto L1
L50:
	;
	if v184 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v186 = int32(1)
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v187 == v186 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 148, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 727, 1))))
	if v250 != 0 {
		v259 = int32(1)
		goto L74
	} else {
		goto L75
	}
L54:
	;
	v190 = int32(1)
	v193 = F__Z28write_bin_log_with_if_existsP3THDbbbb(m, l1, v190, v190, int32(0))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L2
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v198 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	if v193 != 0 {
		v646 = v186
		goto L1
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v206 = int64(0)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 556, 4)))
	switch v210 - int32(3) {
	case 0:
		goto L66
	default:
		goto L65
	case 2, 3:
		goto L63
	}
L60:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 564, 1))))
	if v201 == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v646 = int32(0)
	goto L1
L62:
	;
	v646 = int32(0)
	goto L1
L63:
	;
	goto L62
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 544, 8))) = v206
	goto L72
L65:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 688, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 552, 4))) = v222
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 536, 8))) = v206
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 564, 1))))
	if v227 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 688, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 60, 4)))
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 536, 8))) = v215 + v206
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 552, 4))) = v214 + v218
	goto L64
L67:
	;
	v228 = int32(3)
	goto L69
L68:
	;
	v228 = int32(1)
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 556, 4))) = v228
	if v227 == int32(0) {
		goto L64
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 560, 4))) = int32(3)
	goto L64
L72:
	;
	goto L73
L73:
	;
	v240 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(18))), 0, 1))) = uint8(v240)
	goto L63
L74:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397900, 0, 4)))
	if v259 != v261 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v251 = int32(0)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 432, 4)))
	if v252 == v251 {
		v259 = v251
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(36))), 0, 4)))
	v259 = v257
	goto L74
L77:
	;
	v264 = int32(0)
	F_my_error(m, int32(1505), v264, v264)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L2
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 812, 4)))
	v272 = m.T0[v271].(func(*base.Module, int32) int32)(m, v269)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L2
	} else {
		goto L81
	}
L80:
	;
	v646 = int32(1)
	goto L1
L81:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4300, 4)))
	if v275 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v284 = v275
	v285 = v25 + int32(4292)
	goto L85
L83:
	;
	goto L84
L84:
	;
	v370 = int32(1)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 148, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 660, 4)))
	v376 = F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m, v373, v22+int32(8))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L2
	} else {
		goto L105
	}
L85:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	goto L87
L86:
	;
	goto L84
L87:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v301 = F_alloc_root(m, v299, int32(24))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v301 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L2
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L92:
	;
	v646 = int32(1)
	goto L1
L93:
	;
	goto L94
L94:
	;
	v312 = F_strlen(m, v298)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 8, 4))) = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4))) = v298
	v317 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 20, 2))) = uint16(v317)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4))) = v320
	goto L95
L95:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v324 = F_alloc_root(m, v322, int32(8))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	if v324 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L2
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L100:
	;
	v350 = v284 - int32(1)
	if v350 != 0 {
		v284 = v350
		v285 = v297
		goto L85
	} else {
		goto L104
	}
L101:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(0)
	goto L100
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4))) = v301
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4))) = int32(18586424)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = v324
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v343
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v345 + int32(1)
	goto L100
L104:
	;
	goto L86
L105:
	;
	if v376 != 0 {
		v646 = v370
		goto L1
	} else {
		goto L106
	}
L106:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v381 = F__Z11lock_tablesP3THDP10TABLE_LISTjj(m, l1, v378, v379, int32(0))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L2
	} else {
		goto L107
	}
L107:
	;
	if v381 != 0 {
		v646 = v370
		goto L1
	} else {
		goto L108
	}
L108:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 148, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 664, 4)))
	v390 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l1+int32(296), v387, int32(9), base.F64_convert_i32_u(v24))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L2
	} else {
		goto L109
	}
L109:
	;
	if v390 != 0 {
		v646 = v370
		goto L1
	} else {
		goto L110
	}
L110:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 148, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 232, 4)))
	F__ZN11TDC_element5flushEP3THDb(m, v395, l1, int32(1))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L2
	} else {
		goto L111
	}
L111:
	;
	v399 = int32(0)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 148, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1316, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 332, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 328, 4)))
	v407 = v22 + int32(28)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v399)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1316, 4)))
	v415 = F__Z14set_part_stateP10Alter_infoP14partition_info15partition_state(m, v25+int32(4168), v413, int32(9))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L2
	} else {
		goto L113
	}
L112:
	;
	if v576 != 0 {
		goto L142
	} else {
		goto L143
	}
L113:
	;
	if v415 != 0 {
		v576 = int32(160)
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1501, 1))))
	if v417 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1576, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 40, 8))) = int64(0)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1576, 4)))
	v430 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4, 1))) = uint8(v430)
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1500, 1))))
	if v432 != int32(1) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 552, 4)))
	if v419 != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1576, 4)))
	v423 = F___pthread_mutex_lock(m, v420+int32(8))
	mBase = m.M
	v424 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1500, 1))) = uint8(v424)
	goto L115
L118:
	;
	v446 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v446)
	if base.Ui32(v404) <= base.Ui32(v446) {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1501, 1))))
	if v435&int32(1) != 0 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v438 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1500, 1))) = uint8(v438)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1576, 4)))
	v443 = F___pthread_mutex_unlock(m, v440+int32(8))
	mBase = m.M
	goto L118
L121:
	;
	v451 = v446
	goto L123
L122:
	;
	v451 = v404
	goto L123
L123:
	;
	v463 = v399
	v465 = v3
	v466 = v403 + int32(16)
	goto L124
L124:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 84, 4)))
	if v476 == int32(9) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v576 = v553
	goto L112
L126:
	;
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1470, 1))))
	if v479 == int32(1) {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	v553 = int32(0)
	goto L128
L128:
	;
	if v553 != 0 {
		v576 = v553
		goto L112
	} else {
		goto L139
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 84, 4))) = int32(0)
	v553 = v532
	goto L128
L130:
	;
	v490 = v451
	v491 = v463
	v494 = v475 + int32(4)
	goto L133
L131:
	;
	goto L132
L132:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1296, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517+v465<<(uint(int32(2))%32))), 0, 4)))
	v522 = F__ZN7handler11ha_truncateEv(m, v521)
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L2
	} else {
		goto L138
	}
L133:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 4, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1296, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+v491)), 0, 4)))
	v508 = F__ZN7handler11ha_truncateEv(m, v507)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L2
	} else {
		goto L135
	}
L134:
	;
	v532 = v510
	goto L129
L135:
	;
	if v508 != 0 {
		v532 = v508
		goto L129
	} else {
		goto L136
	}
L136:
	;
	v510 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 84, 4))) = v510
	v516 = v490 - int32(1)
	if v516 != 0 {
		v490 = v516
		v491 = v491 + int32(4)
		v494 = v503
		goto L133
	} else {
		goto L137
	}
L137:
	;
	goto L134
L138:
	;
	v532 = v522
	goto L129
L139:
	;
	v566 = v465 + int32(1)
	if base.Ui32(v566) < base.Ui32(v405) {
		v463 = v463 + v404<<(uint(int32(2))%32)
		v465 = v566
		v466 = v474
		goto L124
	} else {
		goto L140
	}
L140:
	;
	goto L125
L141:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v620 != 0 {
		goto L155
	} else {
		goto L156
	}
L142:
	;
	F__ZN12ha_partition11print_errorEim(m, v402, v576, int32(0))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L2
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v592 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	if v274&int32(32768) != 0 {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	if v576 == int32(131) {
		v617 = v370
		goto L141
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v592 | int64(268435456)
	goto L149
L148:
	;
	goto L149
L149:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v598, int32(0))
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L2
	} else {
		goto L150
	}
L150:
	;
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 1))))
	if v602 == int32(1) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v605 = int32(0)
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v610 = F__Z13write_bin_logP3THDbPKcmb(m, l1, base.B2i32(v576 == v605), v607, v608, v605)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		goto L2
	} else {
		goto L154
	}
L152:
	;
	v613 = v576
	goto L153
L153:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v592
	v617 = base.B2i32(v613 != int32(0))
	goto L141
L154:
	;
	v613 = v610 | v576
	goto L153
L155:
	;
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v387, int32(8))
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L2
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	if v617 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	goto L157
L159:
	;
	v626 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = v626
	v631 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8)))
	goto L164
L160:
	;
	goto L161
L161:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v642, int32(0))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L2
	} else {
		goto L171
	}
L162:
	;
	goto L161
L164:
	;
	goto L165
L165:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8))) = v631 + v626
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v639 != 0 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	goto L162
L167:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 564, 1))))
	if v640 != 0 {
		goto L166
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v638, v626, v626, int32(0))
	mBase = m.M
	goto L166
L170:
	;
	goto L169
L171:
	;
	v646 = v617
	goto L1
}
func F__ZN3LEX13sp_param_initEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v10 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v8, l1, int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v14
			v16 = int32(0)
			F_my_error(m, int32(1330), v16, v6)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v30 = v16
				m.G0 = v6 + int32(16)
				return v30
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v23 = F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string(m, v21, v22, l1)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4))) = v23 + int32(24)
				v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8))) = v28
				v30 = v23
				m.G0 = v6 + int32(16)
				return v30
			}
		}
	}
}
func F__ZN3LEX14add_alter_viewEP3THDt14enum_view_suidP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	v3 = l2
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v12 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8722184)
		F_my_error(m, int32(1314), int32(0), v10)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v64 = int32(1)
			m.G0 = v10 + int32(16)
			return v64
		}
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v24 = F_alloc_root(m, v22, int32(20))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v24 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2348, 4))) = int32(0)
				v64 = int32(1)
				m.G0 = v10 + int32(16)
				return v64
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = l3
				v38 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 14, 1))) = uint8(v38)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 2))) = uint16(v3)
				v41 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v41
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(99)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2348, 4))) = v24
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				v56 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v49, l1, l4, v38, v41, int32(-1), int32(9), v38, v38)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					if v56 == int32(0) {
						v64 = v41
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 656, 4))) = int32(2)
						v64 = int32(0)
					}
					m.G0 = v10 + int32(16)
					return v64
				}
			}
		}
	}
}
func F__ZN3LEX15init_last_fieldEP17Column_definitionPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4))) = l1
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v5
	return
}
func F__ZN3LEX16parsed_TVC_startEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2700, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 484, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2692, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 476, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2696, 4)))
	if v8 != 0 {
		v15 = v12
	} else {
		v15 = v7 + int32(476)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 480, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2652, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 488, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2696, 4))) = l0 + int32(2692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2692, 4))) = int32(18586424)
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2700, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2652, 4))) = v25
	v29 = int32(1)
	v30 = F__ZN3LEX12alloc_selectEb(m, l0)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		if v30 == int32(0) {
			v89 = v29
			return v89
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
			if base.Ui32(int32(64)) <= base.Ui32(v36) {
				v40 = int32(0)
				F_my_error(m, int32(1473), v40, v40)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
				v49 = F_alloc_root(m, v47, int32(8))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v49 == int32(0) {
						v89 = v29
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v30 + int32(44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v59
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
						if v64 == l0+int32(2792) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v49
						} else {
						}
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
						v70 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v69 + v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v30
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v75 + v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69<<(uint(int32(2))%32))), 2804, 4))) = v30
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 496, 4))) = v83 & int32(-33)
						v89 = int32(0)
					}
					return v89
				}
			}
		}
	}
}
func F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v15 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v11+int32(24), l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = int64(0)
		} else {
		}
		v23 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v11+int32(16), l3)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v117 = v5
				m.G0 = v11 + int32(32)
				return v117
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
				if v25 == int32(0) {
					v117 = v5
					m.G0 = v11 + int32(32)
					return v117
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
					if v28 == int32(0) {
						v117 = v5
						m.G0 = v11 + int32(32)
						return v117
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
						if v31 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							if v43 == int32(0) {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
								v111 = int32(0)
								F_my_error(m, int32(1327), v111, v11)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									return int32(0)
								} else {
									v117 = v111
									m.G0 = v11 + int32(32)
									return v117
								}
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
								if v46 == int32(0) {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
									v111 = int32(0)
									F_my_error(m, int32(1327), v111, v11)
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
										return int32(0)
									} else {
										v117 = v111
										m.G0 = v11 + int32(32)
										return v117
									}
								} else {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2328, 4)))
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 228, 4)))
									if v50 == int32(0) {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
										v111 = int32(0)
										F_my_error(m, int32(1327), v111, v11)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											return int32(0)
										} else {
											v117 = v111
											m.G0 = v11 + int32(32)
											return v117
										}
									} else {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 224, 4)))
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
										if v54 == int32(0) {
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
											v111 = int32(0)
											F_my_error(m, int32(1327), v111, v11)
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												return int32(0)
											} else {
												v117 = v111
												m.G0 = v11 + int32(32)
												return v117
											}
										} else {
											v60 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v54, v11+int32(24), int32(1))
											mBase = m.M
											v61 = m.ExcPending
											if v61 != 0 {
												return int32(0)
											} else {
												if v60 == int32(0) {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
													v111 = int32(0)
													F_my_error(m, int32(1327), v111, v11)
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														return int32(0)
													} else {
														v117 = v111
														m.G0 = v11 + int32(32)
														return v117
													}
												} else {
													v66 = v60
													v67 = int32(18561508)
													v68 = int32(0)
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
													v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))))
													v85 = F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_(m, l0, l1, v67, v11+int32(24), v11+int32(16), v66, v73-base.B2i32(v74 != v68), v78+v79+base.B2i32(v81 != v68))
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
														return int32(0)
													} else {
														if v85 == int32(0) {
															v117 = v68
															m.G0 = v11 + int32(32)
															return v117
														} else {
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
															v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 92, 4)))
															v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v85)
															mBase = m.M
															v92 = m.ExcPending
															if v92 != 0 {
																return int32(0)
															} else {
																v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
																v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 4)))
																v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
																mBase = m.M
																v96 = m.ExcPending
																if v96 != 0 {
																	return int32(0)
																} else {
																	if v95 == int32(0) {
																		v99 = int32(0)
																		F_my_error(m, int32(1691), v99, v99)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v117 = v99
																			m.G0 = v11 + int32(32)
																			return v117
																		}
																	} else {
																		v105 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 108, 1))) = uint8(v105)
																		v117 = v85
																		m.G0 = v11 + int32(32)
																		return v117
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
						} else {
							v37 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v31, v11+int32(24), int32(0))
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								if v37 == int32(0) {
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
									if v43 == int32(0) {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
										v111 = int32(0)
										F_my_error(m, int32(1327), v111, v11)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											return int32(0)
										} else {
											v117 = v111
											m.G0 = v11 + int32(32)
											return v117
										}
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
										if v46 == int32(0) {
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
											v111 = int32(0)
											F_my_error(m, int32(1327), v111, v11)
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												return int32(0)
											} else {
												v117 = v111
												m.G0 = v11 + int32(32)
												return v117
											}
										} else {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2328, 4)))
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 228, 4)))
											if v50 == int32(0) {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
												v111 = int32(0)
												F_my_error(m, int32(1327), v111, v11)
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
													return int32(0)
												} else {
													v117 = v111
													m.G0 = v11 + int32(32)
													return v117
												}
											} else {
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 224, 4)))
												v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
												if v54 == int32(0) {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
													v111 = int32(0)
													F_my_error(m, int32(1327), v111, v11)
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														return int32(0)
													} else {
														v117 = v111
														m.G0 = v11 + int32(32)
														return v117
													}
												} else {
													v60 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v54, v11+int32(24), int32(1))
													mBase = m.M
													v61 = m.ExcPending
													if v61 != 0 {
														return int32(0)
													} else {
														if v60 == int32(0) {
															v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v109
															v111 = int32(0)
															F_my_error(m, int32(1327), v111, v11)
															mBase = m.M
															v115 = m.ExcPending
															if v115 != 0 {
																return int32(0)
															} else {
																v117 = v111
																m.G0 = v11 + int32(32)
																return v117
															}
														} else {
															v66 = v60
															v67 = int32(18561508)
															v68 = int32(0)
															v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
															v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))))
															v85 = F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_(m, l0, l1, v67, v11+int32(24), v11+int32(16), v66, v73-base.B2i32(v74 != v68), v78+v79+base.B2i32(v81 != v68))
															mBase = m.M
															v86 = m.ExcPending
															if v86 != 0 {
																return int32(0)
															} else {
																if v85 == int32(0) {
																	v117 = v68
																	m.G0 = v11 + int32(32)
																	return v117
																} else {
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 92, 4)))
																	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v85)
																	mBase = m.M
																	v92 = m.ExcPending
																	if v92 != 0 {
																		return int32(0)
																	} else {
																		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
																		v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 4)))
																		v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
																		mBase = m.M
																		v96 = m.ExcPending
																		if v96 != 0 {
																			return int32(0)
																		} else {
																			if v95 == int32(0) {
																				v99 = int32(0)
																				F_my_error(m, int32(1691), v99, v99)
																				mBase = m.M
																				v104 = m.ExcPending
																				if v104 != 0 {
																					return int32(0)
																				} else {
																					v117 = v99
																					m.G0 = v11 + int32(32)
																					return v117
																				}
																			} else {
																				v105 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 108, 1))) = uint8(v105)
																				v117 = v85
																				m.G0 = v11 + int32(32)
																				return v117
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
								} else {
									v66 = v37
									v67 = int32(18561504)
									v68 = int32(0)
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
									v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))))
									v85 = F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_(m, l0, l1, v67, v11+int32(24), v11+int32(16), v66, v73-base.B2i32(v74 != v68), v78+v79+base.B2i32(v81 != v68))
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return int32(0)
									} else {
										if v85 == int32(0) {
											v117 = v68
											m.G0 = v11 + int32(32)
											return v117
										} else {
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 92, 4)))
											v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v85)
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
												return int32(0)
											} else {
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
												v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 4)))
												v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
												mBase = m.M
												v96 = m.ExcPending
												if v96 != 0 {
													return int32(0)
												} else {
													if v95 == int32(0) {
														v99 = int32(0)
														F_my_error(m, int32(1691), v99, v99)
														mBase = m.M
														v104 = m.ExcPending
														if v104 != 0 {
															return int32(0)
														} else {
															v117 = v99
															m.G0 = v11 + int32(32)
															return v117
														}
													} else {
														v105 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 108, 1))) = uint8(v105)
														v117 = v85
														m.G0 = v11 + int32(32)
														return v117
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
}
func F__ZN3LEX17set_user_variableEP3THDPK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int64
	_ = v32
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(256))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 == int32(0) {
			return int32(1)
		} else {
			v25 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			v26 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 1))) = uint8(v26)
			v32 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 104, 8))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4))) = l3
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 120, 8))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4))) = v25 + int32(88)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 2))))
			v44 = v42 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 2))) = uint16(v44)
			v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 70, 2))) = uint16(v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(128))), 0, 4))) = int32(18769848)
			v55 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 140, 4))) = v55
			v57 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 8))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(16417492)
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 160, 4))) = int32(18521900)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 8))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(16418416)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 144, 8))) = v61
			v69, v69__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v25, int32(164), v69, v69__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 180, 2))) = uint16(v55)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 200, 4))) = v25 + int32(204)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 192, 4))) = int32(9)
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v81 = F_alloc_root(m, v79, int32(8))
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v81 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v25
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16765680)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v95 = F_alloc_root(m, v93, int32(8))
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v95 == int32(0) {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(0)
							return int32(1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(18586424)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v95
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4))) = v116
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4))) = v118 + int32(1)
							v124 = int32(0)
							return v124
						}
					}
				} else {
					v124 = int32(1)
					return v124
				}
			}
		}
	}
}
func F__ZN3LEX18parsed_create_viewEP18st_select_lex_uniti(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int64
	_ = v8
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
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
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v131 int64
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v214 int64
	_ = v214
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	v3 = l2
	v8 = int64(0)
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v15)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v18
	v21 = l0 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v21
	v24 = l0 + int32(120)
	v28 = v18
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v24
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 1))))
	v40 = v38 | v39
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v40)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v42 != 0 {
		v28 = v42
		goto L1
	} else {
		goto L3
	}
L2:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1640, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8))) = v44 | v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4))) = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1560, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1416, 4))) = v52
	if v52 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L2
L4:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	if v55 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v24
	goto L7
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v56
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v63 = int32(1)
	v65 = F__ZN18st_select_lex_unit14set_nest_levelEi(m, v24, int32(0))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4))) = v58
	goto L13
L12:
	;
	goto L13
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 8))) = int64(0)
	goto L10
L14:
	;
	return v226
L15:
	;
	return int32(0)
L16:
	;
	if v65 != 0 {
		v226 = v63
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v69 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v73 = v69
	goto L21
L19:
	;
	goto L20
L20:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	if v97 != 0 {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v82 = F__ZN13st_select_lex16check_parametersEPS_(m, v73, v69)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	if v82 != 0 {
		v226 = v63
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v84 != 0 {
		v73 = v84
		goto L21
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	v98 = F__ZN13st_select_lex16check_parametersEPS_(m, v97, v69)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L15
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v100 = F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m, l0)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L15
	} else {
		goto L31
	}
L29:
	;
	if v98 != 0 {
		v226 = v63
		goto L14
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	if v100 != 0 {
		v226 = v63
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 328, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 324, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 320, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 320, 4))) = v108 + v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 20, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2348, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 10560, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4)))
	v120 = v119 - v117
	v121 = F_memdup_root(m, v115, v117, v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L15
	} else {
		goto L33
	}
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2348, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v120
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2348, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v121
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2348, 4)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
	v129 = base.I32_wrap_i64(v128)
	v131 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
	if v131 == int64(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v214 | base.I64_extend_i32_u(v208)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2348, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 14, 1))) = uint8(v3)
	v222 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4128, 1))) = uint8(v222)
	v226 = int32(0)
	goto L14
L35:
	;
	v208 = v129
	v214 = v8
	goto L34
L36:
	;
	goto L37
L37:
	;
	v135 = base.I32_wrap_i64(v131)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2484, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
	v142 = v140 + int32(1)
	v146 = v129
	v147 = int32(0) - v135
	goto L40
L38:
	;
	v208 = v146
	v214 = base.I64_extend_i32_u(v201) << (uint(int64(32)) % 64)
	goto L34
L39:
	;
	v201 = v169 - v147
	goto L38
L40:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v155)), 0, 1))))
	if v157&int32(8) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v208 = v129 + v135
	v214 = v8
	goto L34
L42:
	;
	v162 = int32(1)
	v169 = int32(0)
	goto L45
L43:
	;
	goto L44
L44:
	;
	v194 = int32(1)
	v197 = v147 + v194
	if v197 != 0 {
		v146 = v146 + v194
		v147 = v197
		goto L40
	} else {
		goto L49
	}
L45:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+(v129+v135-v162))), 0, 1))))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v181)), 0, 1))))
	if v183&int32(8) == int32(0) {
		goto L39
	} else {
		goto L47
	}
L46:
	;
	v201 = int32(0)
	goto L38
L47:
	;
	if base.B2i32(v169 == v147+v162) == int32(0) {
		v169 = v169 - int32(1)
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	goto L41
}
func F__ZN3LEX19create_item_functorEP3THDRK13Lex_ident_sysP4ListI4ItemES4_RK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v14 != 0 {
		v17 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v14, l2, int32(0))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v34 = v17
				v35 = int32(18561504)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v35
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v37
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 536, 4)))
				v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v39, l1, l2, v12+int32(8), l3, l4, l5)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					m.G0 = v12 + int32(16)
					return v44
				}
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2328, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v31 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v29, l2, int32(1))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v33 = int32(18561508)
					} else {
						v33 = int32(0)
					}
					v34 = v31
					v35 = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v35
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v37
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 536, 4)))
					v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v39, l1, l2, v12+int32(8), l3, l4, l5)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(16)
						return v44
					}
				}
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2328, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		v31 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v29, l2, int32(1))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v31 != 0 {
				v33 = int32(18561508)
			} else {
				v33 = int32(0)
			}
			v34 = v31
			v35 = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v37
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 536, 4)))
			v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v39, l1, l2, v12+int32(8), l3, l4, l5)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				m.G0 = v12 + int32(16)
				return v44
			}
		}
	}
}
func F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_RK11Lex_trim_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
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
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	v12 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(56), l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8))) = int64(0)
		} else {
		}
		v18 = int32(0)
		v21 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(48), l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v65 = v18
				m.G0 = v8 + int32(576)
				return v65
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
				if v23 == int32(0) {
					v65 = v18
					m.G0 = v8 + int32(576)
					return v65
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
					if v26 == int32(0) {
						v65 = v18
						m.G0 = v8 + int32(576)
						return v65
					} else {
						v31 = F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m, v8+int32(56))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v31 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(46)
								v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8)))
								v38 = int64(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = base.I64_rotl(v37, v38)
								v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 8))) = base.I64_rotl(v41, v38)
								v51 = F_my_snprintf(m, v8-int32(-64), int32(512), int32(8505069), v8+int32(16))
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 - int32(-64)
									v56 = int32(0)
									F_my_error(m, int32(1128), v56, v8)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v65 = v56
										m.G0 = v8 + int32(576)
										return v65
									}
								}
							} else {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
								v63 = m.T0[v62].(func(*base.Module, int32, int32, int32) int32)(m, v31, l0, l3)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v65 = v63
									m.G0 = v8 + int32(576)
									return v65
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX20parsed_insert_selectEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int64
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v207 int32
	_ = v207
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
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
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
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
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
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v358 int32
	_ = v358
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(5) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v19 = int32(6)
	goto L4
L3:
	;
	if v12 != int32(40) {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v19
	goto L1
L5:
	;
	v19 = int32(41)
	goto L4
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v34
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v36)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = l0 + int32(132)
	v44 = l0 + int32(120)
	v48 = v38
	goto L12
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v28
	goto L11
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4))) = int32(0)
	goto L8
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v44
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 1))))
	v58 = v56 | v57
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v58)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v60 != 0 {
		v48 = v60
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 8)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1640, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 8))) = v62 | v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1432, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4))) = v66
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1440, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1560, 4))) = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1416, 4))) = v70
	if v70 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L13
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	if v73 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v44
	goto L18
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v74
	if v74 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1932, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v82
	if v82 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4))) = v76
	goto L24
L23:
	;
	goto L24
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 8))) = int64(0)
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4))) = v81
	goto L27
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 324, 4))) = v81
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 4))) = v88 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 240, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = v81
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4))) = v94
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1684, 8))) = v96
	base.Simd_p_fx313(m, l1, l0)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2656, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v107 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v113 = v107
	v114 = v106
	goto L31
L29:
	;
	goto L30
L30:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	if v143 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v120 = int64(4294967768)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v120
	v127 = m.T0[v123].(func(*base.Module, int32, int32, int32, int32) int32)(m, v113, v23, l1+int32(44), int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	return int32(0)
L34:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4)))
	if v132 != 0 {
		v113 = v132
		v114 = v131
		goto L31
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
	if v176 != 0 {
		goto L46
	} else {
		goto L47
	}
L37:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v146 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.B2i32(v147 != int32(41))&base.B2i32(v147 != int32(6)) != 0 {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2700, 4))) = v153
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2692, 4))) = v155
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
	if v153 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v160 = v157
	goto L42
L41:
	;
	v160 = l0 + int32(2692)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2696, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 40, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v163
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v169 == int32(6) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v172 = int32(5)
	goto L45
L44:
	;
	v172 = int32(40)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v172
	goto L36
L46:
	;
	v180 = v176
	goto L49
L47:
	;
	goto L48
L48:
	;
	m.G0 = v23 + int32(16)
	v207 = int32(1)
	v211 = F__ZN18st_select_lex_unit14set_nest_levelEi(m, l0+int32(120), int32(0))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L33
	} else {
		goto L56
	}
L49:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 588, 4)))
	if v187 != int32(1) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L48
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 588, 4))) = v187 - int32(1)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4)))
	if v193 != 0 {
		v180 = v193
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L50
L55:
	;
	return v358
L56:
	;
	if v211 != 0 {
		v358 = v207
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v213 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v216 = v213
	goto L61
L59:
	;
	goto L60
L60:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	if v237 != 0 {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v224 = F__ZN13st_select_lex16check_parametersEPS_(m, v216, v213)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L33
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	if v224 != 0 {
		v358 = v207
		goto L55
	} else {
		goto L64
	}
L64:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	if v226 != 0 {
		v216 = v226
		goto L61
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	v238 = F__ZN13st_select_lex16check_parametersEPS_(m, v237, v213)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L33
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v240 = F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m, l0)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L33
	} else {
		goto L71
	}
L69:
	;
	if v238 != 0 {
		v358 = v207
		goto L55
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	if v240 != 0 {
		v358 = v207
		goto L55
	} else {
		goto L72
	}
L72:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v242 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v280 = l0 + int32(2792)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	if v281 == int32(18586424) {
		goto L82
	} else {
		goto L83
	}
L74:
	;
	v276 = int32(0)
	goto L73
L75:
	;
	goto L76
L76:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v242<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
	if v251 == int32(0) {
		v272 = v242
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v274 = v272 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v274
	v276 = v274
	goto L73
L78:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 640, 4)))
	if v254 == int32(0) {
		v272 = v242
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v257 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 640, 4))) = v257
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 2516, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 900, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v260, int32(1), int32(4225), v265)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L33
	} else {
		goto L80
	}
L80:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v268 == int32(0) {
		v276 = v257
		goto L73
	} else {
		goto L81
	}
L81:
	;
	v272 = v268
	goto L77
L82:
	;
	if v276 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
	v288 = v286 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v288
	if v288 != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v280
	goto L82
L85:
	;
	goto L91
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = l0 + int32(1608)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v297 & int32(-16777217)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v276<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v306
	if base.Ui32(v276) < base.Ui32(int32(64)) {
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v310 = int32(0)
	F_my_error(m, int32(1473), v310, v310)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L33
	} else {
		goto L90
	}
L90:
	;
	v358 = v310
	goto L55
L91:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 20, 4)))
	v319 = F_alloc_root(m, v317, int32(8))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v327 = int32(0)
	if v319 == v327 {
		v358 = v327
		goto L55
	} else {
		goto L96
	}
L93:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L33
	} else {
		goto L95
	}
L94:
	;
	goto L92
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L96:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4))) = l1 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = v330
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
	if v280 == v335 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v319
	goto L99
L98:
	;
	goto L99
L99:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	v339 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v338 + v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v319
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = l1
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v344 + v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v338<<(uint(int32(2))%32))), 2804, 4))) = l1
	return int32(0)
}
func F__ZN3LEX21init_spvar_definitionEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	v4 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v16 = F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb(m, l2, v4, int32(64), v14, int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v20
			F_my_error(m, int32(1059), int32(0), v9)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v84 = v4
				m.G0 = v9 + int32(16)
				return v84
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v28 = F_alloc_root(m, v26, int32(136))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v28 == int32(0) {
					v84 = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(18769668)
					v41, v41__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v28, int32(8), v41, v41__h)
					v44 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v44
					v46 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 8))) = v46
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 34, 1))) = uint8(v44)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 2))) = uint16(v44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(18521900)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 8))) = v46
					base.Simd_p_v128_store(m, v28, int32(44), v6, v6__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 1))) = uint8(v44)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 8))) = v46
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 1))) = uint8(v44)
					base.Simd_p_v128_store(m, v28, int32(96), v6, v6__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4))) = int32(18586424)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 8))) = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v28 + int32(76)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 1))) = uint8(v44)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 8))) = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4))) = v28
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v82
					v84 = v28
				}
				m.G0 = v9 + int32(16)
				return v84
			}
		}
	}
}
func F__ZN3LEX21sp_continue_statementEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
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
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v13 = v9
	goto L3
L1:
	;
	m.G0 = v7 + int32(16)
	return v52
L2:
	;
	if v24 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v20 = v13 + int32(200)
	goto L6
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	if v28 == int32(0) {
		goto L5
	} else {
		goto L12
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	if v25 != int32(2) {
		v20 = v23
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L5
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 252, 4)))
	if v31 == int32(0) {
		v13 = v28
		goto L3
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8772771)
	F_my_error(m, int32(1308), int32(0), v7)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v50 = F__ZN3LEX16sp_continue_loopEP3THDP8sp_label(m, l0, l1, v24)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L17
	} else {
		goto L19
	}
L17:
	;
	return int32(0)
L18:
	;
	v52 = int32(1)
	goto L1
L19:
	;
	v52 = v50
	goto L1
}
func F__ZN3LEX21stmt_prepare_validateEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v10 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v52
L2:
	;
	v24 = int32(1)
	v28 = F__ZN18st_select_lex_unit14set_nest_levelEi(m, l0+int32(120), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L9
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v13 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l1
	F_my_error(m, int32(1970), int32(0), v8)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v52 = int32(1)
	goto L1
L9:
	;
	if v28 != 0 {
		v52 = v24
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v30 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v32 = v30
	goto L14
L12:
	;
	goto L13
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	if v44 != 0 {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v36 = F__ZN13st_select_lex16check_parametersEPS_(m, v32, v30)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	if v36 != 0 {
		v52 = v24
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v38 != 0 {
		v32 = v38
		goto L14
	} else {
		goto L18
	}
L18:
	;
	goto L15
L19:
	;
	v45 = F__ZN13st_select_lex16check_parametersEPS_(m, v44, v30)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v47 = F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m, l0)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L24
	}
L22:
	;
	if v45 != 0 {
		v52 = v24
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v52 = v47
	goto L1
}
func F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v204 int64
	_ = v204
	var v206 int64
	_ = v206
	var v208 int64
	_ = v208
	var v214 int64
	_ = v214
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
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
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v456 int32
	_ = v456
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = F__ZN3LEX12alloc_selectEb(m, l0)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 == int32(0) {
			v456 = int32(0)
			m.G0 = v13 + int32(32)
			return v456
		} else {
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4))) = int32(4229)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 1))) = uint8(v21)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 8))) = int64(0)
			v29 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 629, 1))) = uint8(v29)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 496, 4))) = v31 & int32(-65)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35
			if v35 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = l1
			} else {
			}
			v41 = v15 + int32(44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v15 + int32(12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v15
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 1))))
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
			v47 = v45 | v46
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 1))) = uint8(v47)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v49 != 0 {
				v54 = v49
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4))) = v41
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					if v61 != 0 {
						v54 = v61
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
			if base.Ui32(int32(64)) <= base.Ui32(v72) {
				v75 = int32(0)
				F_my_error(m, int32(1473), v75, v75)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					v456 = v75
					m.G0 = v13 + int32(32)
					return v456
				}
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
				v84 = F_alloc_root(m, v82, int32(8))
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					m.ExcPending = 0
					m.G0 = v13
					F__ZSt9terminatev(m)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v84 == int32(0) {
						v456 = int32(0)
						m.G0 = v13 + int32(32)
						return v456
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = v94
						v98 = l0 + int32(2792)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
						if v98 == v99 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v84
						} else {
						}
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
						v103 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v102 + v103
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v15
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v108 + v103
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102<<(uint(int32(2))%32))), 2804, 4))) = v15
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4)))
						v119 = F_alloc_root(m, v117, int32(176))
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							m.ExcPending = 0
							m.G0 = v13
							F__ZSt9terminatev(m)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v128 = l0 + int32(2800)
							if v119 == int32(0) {
								v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
								if v409 == int32(0) {
									v416 = int32(0)
								} else {
									v414 = v409 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
									v416 = v414
								}
								v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
								if v417 == int32(18586424) {
								} else {
									v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
									v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v424 = v422 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
									if v424 != 0 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
									}
								}
								if v416 == int32(0) {
									v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
									v440 = l0 + int32(1608)
								} else {
									v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
									v440 = v439
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
								v456 = int32(0)
								m.G0 = v13 + int32(32)
								return v456
							} else {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v132 = int32(16786520)
								v134 = int32(16786536)
								v136 = int32(0)
								v137, v137__h = 0x0, 0x0
								v138 = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4))) = v138
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 10, 1))) = uint8(v136)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 2))) = uint16(v136)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4))) = v136
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(16260496)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4))) = int32(6)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 28, 4))) = v138
								base.Simd_p_v128_store(m, v119, int32(32), v137, v137__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 48, 2))) = uint16(v136)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 68, 8))) = int64(-72057594037927932)
								v161 = int32(61)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 76, 1))) = uint8(v161)
								if v147&int32(4096) != 0 {
									v167 = int32(223)
								} else {
									v167 = int32(255)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 4))) = v167
								v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 60, 8))) = v170
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 8))) = v170
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4))) = v173
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 4))) = v119
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 48, 4)))
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 2320, 4)))
								if v177 == int32(0) {
								} else {
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 560, 4)))
									v181 = int32(1)
									if base.Ui32(v181) < base.Ui32(v180-v181) {
									} else {
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 512, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 512, 4))) = v185 + int32(1)
									}
								}
								v189 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 80, 4))) = v189
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(16261360)
								v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 68, 2))))
								v195 = v193 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 68, 2))) = uint16(v195)
								v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 84, 8))) = v197
								v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 92, 8))) = v199
								v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 108, 4))) = v41
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 100, 8))) = v201
								v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 112, 8))) = v204
								v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 120, 8))) = v206
								v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 144, 4))) = int32(131071)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 136, 8))) = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 128, 8))) = v208
								v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 172, 4))) = v189
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 148, 4))) = int32(16266812)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(16265924)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 8))) = v214
								base.Simd_p_v128_store(m, v119, int32(152), v137, v137__h)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 168, 1))) = uint8(v189)
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 48, 4)))
								v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 2320, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4))) = int32(2)
								if v227 == v189 {
								} else {
									v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 560, 4)))
									if v232 == int32(1) {
									} else {
										v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 528, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 528, 4))) = v235 + int32(1)
									}
								}
								v239 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 70, 2))))
								v241 = v239 | int32(4)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 70, 2))) = uint16(v241)
								v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 20, 4)))
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 48, 4)))
								v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 2320, 4)))
								v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 560, 4)))
								if v247 == int32(12) {
									v251 = F_alloc_root(m, v244, int32(8))
									mBase = m.M
									v252 = m.ExcPending
									if v252 != 0 {
										m.ExcPending = 0
										m.G0 = v13
										F__ZSt9terminatev(m)
										mBase = m.M
										v258 = m.ExcPending
										if v258 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v251 == int32(0) {
											v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1972, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(0)
											v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
											if v409 == int32(0) {
												v416 = int32(0)
											} else {
												v414 = v409 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
												v416 = v414
											}
											v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
											if v417 == int32(18586424) {
											} else {
												v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
												v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v424 = v422 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
												if v424 != 0 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
												}
											}
											if v416 == int32(0) {
												v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
												v440 = l0 + int32(1608)
											} else {
												v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
												v440 = v439
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
											v456 = int32(0)
											m.G0 = v13 + int32(32)
											return v456
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4))) = v119
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = int32(18586424)
											v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1972, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v251
											v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1972, 4)))
											v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1972, 4))) = v296
											v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1976, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1976, 4))) = v298 + int32(1)
											v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4))) = v304 + int32(1)
											v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 24, 4))) = int32(5)
											v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 20, 4)))
											v314 = F_alloc_root(m, v312, int32(20))
											mBase = m.M
											v315 = m.ExcPending
											if v315 != 0 {
												m.ExcPending = 0
												m.G0 = v13
												F__ZSt9terminatev(m)
												mBase = m.M
												v321 = m.ExcPending
												if v321 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v314 == int32(0) {
													v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
													if v409 == int32(0) {
														v416 = int32(0)
													} else {
														v414 = v409 - int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
														v416 = v414
													}
													v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
													if v417 == int32(18586424) {
													} else {
														v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
														v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v424 = v422 - int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
														if v424 != 0 {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
														}
													}
													if v416 == int32(0) {
														v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
														v440 = l0 + int32(1608)
													} else {
														v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
														v440 = v439
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
													v456 = int32(0)
													m.G0 = v13 + int32(32)
													return v456
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4))) = int32(18561992)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4))) = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = int32(27473544)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 16, 4))) = l1
													v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
													v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v334
													v340 = F_my_snprintf(m, v13+int32(19), int32(13), int32(8428874), v13)
													mBase = m.M
													v341 = m.ExcPending
													if v341 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v340
														v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 20, 4)))
														v346 = F_strmake_root(m, v343, v13+int32(19), v340)
														mBase = m.M
														v347 = m.ExcPending
														if v347 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v346
															if v346 == int32(0) {
																v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
																if v409 == int32(0) {
																	v416 = int32(0)
																} else {
																	v414 = v409 - int32(1)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
																	v416 = v414
																}
																v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																if v417 == int32(18586424) {
																} else {
																	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
																	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																	v424 = v422 - int32(1)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
																	if v424 != 0 {
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
																	}
																}
																if v416 == int32(0) {
																	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
																	v440 = l0 + int32(1608)
																} else {
																	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
																	v440 = v439
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
																v456 = int32(0)
																m.G0 = v13 + int32(32)
																return v456
															} else {
																v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
																v354 = int32(0)
																v355 = int32(3)
																v359 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v15, v351, v314, v13+int32(8), v354, v355, v355, v354, v354)
																mBase = m.M
																v360 = m.ExcPending
																if v360 != 0 {
																	return int32(0)
																} else {
																	if v359 == int32(0) {
																		v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
																		if v409 == int32(0) {
																			v416 = int32(0)
																		} else {
																			v414 = v409 - int32(1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
																			v416 = v414
																		}
																		v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																		if v417 == int32(18586424) {
																		} else {
																			v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
																			v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																			v424 = v422 - int32(1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
																			if v424 != 0 {
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
																			}
																		}
																		if v416 == int32(0) {
																			v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
																			v440 = l0 + int32(1608)
																		} else {
																			v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
																			v440 = v439
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
																		v456 = int32(0)
																		m.G0 = v13 + int32(32)
																		return v456
																	} else {
																		v363 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 1))) = uint8(v363)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v359
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v359
																		F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST(m, v15, v359)
																		mBase = m.M
																		v369 = m.ExcPending
																		if v369 != 0 {
																			return int32(0)
																		} else {
																			v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
																			if v370 != 0 {
																				v372 = v370 - int32(1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v372
																				v374 = v372
																			} else {
																				v374 = v363
																			}
																			v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																			if v375 == int32(18586424) {
																			} else {
																				v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v378
																				v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																				v382 = v380 - int32(1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v382
																				if v382 != 0 {
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
																				}
																			}
																			if v374 == int32(0) {
																				v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v388 & int32(-16777217)
																				v398 = l0 + int32(1608)
																			} else {
																				v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v374<<(uint(int32(2))%32))), 0, 4)))
																				v398 = v397
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v398
																			v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))))
																			v402 = v400 | int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))) = uint8(v402)
																			v456 = v15
																			m.G0 = v13 + int32(32)
																			return v456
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
								} else {
									v260 = F_alloc_root(m, v244, int32(8))
									mBase = m.M
									v261 = m.ExcPending
									if v261 != 0 {
										m.ExcPending = 0
										m.G0 = v13
										F__ZSt9terminatev(m)
										mBase = m.M
										v267 = m.ExcPending
										if v267 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v260 == int32(0) {
											v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 364, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = int32(0)
											v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
											if v409 == int32(0) {
												v416 = int32(0)
											} else {
												v414 = v409 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
												v416 = v414
											}
											v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
											if v417 == int32(18586424) {
											} else {
												v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
												v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v424 = v422 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
												if v424 != 0 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
												}
											}
											if v416 == int32(0) {
												v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
												v440 = l0 + int32(1608)
											} else {
												v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
												v440 = v439
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
											v456 = int32(0)
											m.G0 = v13 + int32(32)
											return v456
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v119
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = int32(18586424)
											v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 364, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))) = v260
											v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 364, 4)))
											v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 364, 4))) = v279
											v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 368, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 368, 4))) = v281 + int32(1)
											v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4))) = v304 + int32(1)
											v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 24, 4))) = int32(5)
											v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 20, 4)))
											v314 = F_alloc_root(m, v312, int32(20))
											mBase = m.M
											v315 = m.ExcPending
											if v315 != 0 {
												m.ExcPending = 0
												m.G0 = v13
												F__ZSt9terminatev(m)
												mBase = m.M
												v321 = m.ExcPending
												if v321 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v314 == int32(0) {
													v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
													if v409 == int32(0) {
														v416 = int32(0)
													} else {
														v414 = v409 - int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
														v416 = v414
													}
													v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
													if v417 == int32(18586424) {
													} else {
														v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
														v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v424 = v422 - int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
														if v424 != 0 {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
														}
													}
													if v416 == int32(0) {
														v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
														v440 = l0 + int32(1608)
													} else {
														v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
														v440 = v439
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
													v456 = int32(0)
													m.G0 = v13 + int32(32)
													return v456
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4))) = int32(18561992)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4))) = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = int32(27473544)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 16, 4))) = l1
													v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
													v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v334
													v340 = F_my_snprintf(m, v13+int32(19), int32(13), int32(8428874), v13)
													mBase = m.M
													v341 = m.ExcPending
													if v341 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v340
														v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 20, 4)))
														v346 = F_strmake_root(m, v343, v13+int32(19), v340)
														mBase = m.M
														v347 = m.ExcPending
														if v347 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v346
															if v346 == int32(0) {
																v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
																if v409 == int32(0) {
																	v416 = int32(0)
																} else {
																	v414 = v409 - int32(1)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
																	v416 = v414
																}
																v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																if v417 == int32(18586424) {
																} else {
																	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
																	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																	v424 = v422 - int32(1)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
																	if v424 != 0 {
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
																	}
																}
																if v416 == int32(0) {
																	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
																	v440 = l0 + int32(1608)
																} else {
																	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
																	v440 = v439
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
																v456 = int32(0)
																m.G0 = v13 + int32(32)
																return v456
															} else {
																v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
																v354 = int32(0)
																v355 = int32(3)
																v359 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v15, v351, v314, v13+int32(8), v354, v355, v355, v354, v354)
																mBase = m.M
																v360 = m.ExcPending
																if v360 != 0 {
																	return int32(0)
																} else {
																	if v359 == int32(0) {
																		v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
																		if v409 == int32(0) {
																			v416 = int32(0)
																		} else {
																			v414 = v409 - int32(1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v414
																			v416 = v414
																		}
																		v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																		if v417 == int32(18586424) {
																		} else {
																			v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v420
																			v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																			v424 = v422 - int32(1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v424
																			if v424 != 0 {
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
																			}
																		}
																		if v416 == int32(0) {
																			v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v430 & int32(-16777217)
																			v440 = l0 + int32(1608)
																		} else {
																			v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v416<<(uint(int32(2))%32))), 0, 4)))
																			v440 = v439
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v440
																		v456 = int32(0)
																		m.G0 = v13 + int32(32)
																		return v456
																	} else {
																		v363 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 1))) = uint8(v363)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v359
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v359
																		F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST(m, v15, v359)
																		mBase = m.M
																		v369 = m.ExcPending
																		if v369 != 0 {
																			return int32(0)
																		} else {
																			v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
																			if v370 != 0 {
																				v372 = v370 - int32(1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v372
																				v374 = v372
																			} else {
																				v374 = v363
																			}
																			v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																			if v375 == int32(18586424) {
																			} else {
																				v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v378
																				v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																				v382 = v380 - int32(1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v382
																				if v382 != 0 {
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v98
																				}
																			}
																			if v374 == int32(0) {
																				v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v388 & int32(-16777217)
																				v398 = l0 + int32(1608)
																			} else {
																				v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v374<<(uint(int32(2))%32))), 0, 4)))
																				v398 = v397
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v398
																			v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))))
																			v402 = v400 | int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))) = uint8(v402)
																			v456 = v15
																			m.G0 = v13 + int32(32)
																			return v456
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
					}
				}
			}
		}
	}
}
func F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int64
	_ = v147
	var v149 int64
	_ = v149
	var v151 int64
	_ = v151
	var v154 int64
	_ = v154
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181, v181__h uint64
	_, _ = v181, v181__h
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v214 int64
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int64
	_ = v241
	var v243 int64
	_ = v243
	var v245 int64
	_ = v245
	var v248 int64
	_ = v248
	var v250 int64
	_ = v250
	var v252 int64
	_ = v252
	var v258 int64
	_ = v258
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v12 == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
		switch v18 - int32(1) {
		case 0, 1:
			v42 = int32(8718569)
			v44 = v42
		case 2:
			v44 = int32(8781017)
		case 3, 4:
			v44 = int32(8719786)
		case 5:
			v44 = int32(8757800)
		case 6:
			v44 = int32(8730592)
		case 7:
			v44 = int32(8754997)
		case 8:
			v44 = int32(8775945)
		case 9:
			v44 = int32(8729636)
		case 10:
			v44 = int32(8748103)
		case 11:
			v44 = int32(8736707)
		case 12:
			v44 = int32(8774536)
		case 13:
			v44 = int32(8767967)
		case 14:
			v44 = int32(8777529)
		case 15:
			v44 = int32(8719717)
		case 16:
			v44 = int32(8767337)
		case 17:
			v44 = int32(8719777)
		case 18:
			v44 = int32(8775622)
		case 19:
			v44 = int32(8750901)
		case 20:
			v44 = int32(8749520)
		case 21:
			v44 = int32(8795219)
		case 22:
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7176, 4)))
			v44 = v40
		default:
			v42 = int32(8749734)
			v44 = v42
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v44
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v15
		v47 = int32(0)
		F_my_error(m, int32(1054), v47, v10)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			v287 = v47
			m.G0 = v10 + int32(16)
			return v287
		}
	} else {
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 560, 4)))
		if v55 == int32(1) {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 584, 4)))
			if v58 == int32(0) {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v73 = F_alloc_root(m, v71, int32(160))
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v73 == int32(0) {
						v287 = int32(0)
					} else {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
						v87 = int32(0)
						v88 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4))) = v88
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10, 1))) = uint8(v87)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 2))) = uint16(v87)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4))) = v87
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(16260496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4))) = v88
						v104, v104__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v73, int32(32), v104, v104__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 48, 2))) = uint16(v87)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 8))) = int64(-72057594037927932)
						v111 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 76, 1))) = uint8(v111)
						if v97&int32(4096) != 0 {
							v117 = int32(223)
						} else {
							v117 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 20, 4))) = v117
						v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 60, 8))) = v120
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 52, 8))) = v120
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 4))) = v123
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v73
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 2320, 4)))
						if v127 == int32(0) {
						} else {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 560, 4)))
							v131 = int32(1)
							if base.Ui32(v131) < base.Ui32(v130-v131) {
							} else {
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 512, 4))) = v135 + int32(1)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 80, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(16261360)
						v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 2))))
						v145 = v143 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 2))) = uint16(v145)
						v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 84, 8))) = v147
						v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 8))) = v149
						v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 108, 4))) = v85
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 100, 8))) = v151
						v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 112, 8))) = v154
						v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 120, 8))) = v156
						v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 144, 4))) = int32(131071)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 136, 8))) = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 128, 8))) = v158
						v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 52, 8))) = v164
						v166 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 156, 1))) = uint8(v166)
						v168 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 152, 4))) = v168
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 148, 1))) = uint8(v168)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(16272464)
						v287 = v73
					}
					m.G0 = v10 + int32(16)
					return v287
				}
			} else {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v63 = F_alloc_root(m, v61, int32(176))
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v63 == int32(0) {
						v287 = int32(0)
					} else {
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
						v180 = int32(0)
						v181, v181__h = 0x0, 0x0
						v182 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4))) = v182
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 10, 1))) = uint8(v180)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 2))) = uint16(v180)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v180
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(16260496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 4))) = v182
						base.Simd_p_v128_store(m, v63, int32(32), v181, v181__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 48, 2))) = uint16(v180)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 8))) = int64(-72057594037927932)
						v205 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 1))) = uint8(v205)
						if v191&int32(4096) != 0 {
							v211 = int32(223)
						} else {
							v211 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4))) = v211
						v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 60, 8))) = v214
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 8))) = v214
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 4))) = v217
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v63
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2320, 4)))
						if v221 == int32(0) {
						} else {
							v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 560, 4)))
							v225 = int32(1)
							if base.Ui32(v225) < base.Ui32(v224-v225) {
							} else {
								v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 512, 4))) = v229 + int32(1)
							}
						}
						v233 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4))) = v233
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(16261360)
						v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 2))))
						v239 = v237 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 2))) = uint16(v239)
						v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 8))) = v241
						v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 92, 8))) = v243
						v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 108, 4))) = v178
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 100, 8))) = v245
						v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 112, 8))) = v248
						v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 120, 8))) = v250
						v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 4))) = int32(131071)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 136, 8))) = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 128, 8))) = v252
						v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 172, 4))) = v233
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 148, 4))) = int32(16266812)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(16265924)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 8))) = v258
						base.Simd_p_v128_store(m, v63, int32(152), v181, v181__h)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 168, 1))) = uint8(v233)
						v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 2320, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = int32(2)
						if v271 == v233 {
						} else {
							v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 560, 4)))
							if v276 == int32(1) {
							} else {
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 528, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 528, 4))) = v279 + int32(1)
							}
						}
						v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 70, 2))))
						v285 = v283 | int32(4)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 70, 2))) = uint16(v285)
						v287 = v63
					}
					m.G0 = v10 + int32(16)
					return v287
				}
			}
		} else {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v63 = F_alloc_root(m, v61, int32(176))
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v63 == int32(0) {
					v287 = int32(0)
				} else {
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
					v180 = int32(0)
					v181, v181__h = 0x0, 0x0
					v182 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4))) = v182
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 10, 1))) = uint8(v180)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 2))) = uint16(v180)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v180
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(16260496)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 4))) = v182
					base.Simd_p_v128_store(m, v63, int32(32), v181, v181__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 48, 2))) = uint16(v180)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 8))) = int64(-72057594037927932)
					v205 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 1))) = uint8(v205)
					if v191&int32(4096) != 0 {
						v211 = int32(223)
					} else {
						v211 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4))) = v211
					v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 60, 8))) = v214
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 8))) = v214
					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 4))) = v217
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v63
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2320, 4)))
					if v221 == int32(0) {
					} else {
						v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 560, 4)))
						v225 = int32(1)
						if base.Ui32(v225) < base.Ui32(v224-v225) {
						} else {
							v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 512, 4))) = v229 + int32(1)
						}
					}
					v233 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4))) = v233
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(16261360)
					v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 2))))
					v239 = v237 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 2))) = uint16(v239)
					v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 8))) = v241
					v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 92, 8))) = v243
					v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 108, 4))) = v178
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 100, 8))) = v245
					v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 112, 8))) = v248
					v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 120, 8))) = v250
					v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 4))) = int32(131071)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 136, 8))) = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 128, 8))) = v252
					v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 172, 4))) = v233
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 148, 4))) = int32(16266812)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(16265924)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 8))) = v258
					base.Simd_p_v128_store(m, v63, int32(152), v181, v181__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 168, 1))) = uint8(v233)
					v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 2320, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = int32(2)
					if v271 == v233 {
					} else {
						v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 560, 4)))
						if v276 == int32(1) {
						} else {
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 528, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 528, 4))) = v279 + int32(1)
						}
					}
					v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 70, 2))))
					v285 = v283 | int32(4)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 70, 2))) = uint16(v285)
					v287 = v63
				}
				m.G0 = v10 + int32(16)
				return v287
			}
		}
	}
}
func F__ZN3LEX23fix_first_select_numberEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v5 == int32(0) {
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 588, 4)))
		if v8 == int32(1) {
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
			if v11 != 0 {
				v12 = v11
				for {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 588, 4)))
					if base.Ui32(v16) < base.Ui32(v8) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 588, 4))) = v16 + int32(1)
					} else {
					}
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
					if v21 != 0 {
						v12 = v21
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 588, 4))) = int32(1)
		}
	}
	return
}
func F__ZN3LEX23show_routine_code_startEP3THD16enum_sql_commandP7sp_name(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	v2 = m.G0
	v4 = v2 - int32(16)
	m.G0 = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = int32(8595319)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(8784202)
	F_my_error(m, int32(1289), int32(0), v4)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v4 + int32(16)
		return int32(1)
	}
}
func F__ZN3LEX23sp_open_cursor_for_stmtEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP22List_sp_assignment_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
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
	var v149 int32
	_ = v149
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v189 int64
	_ = v189
	var v204, v204__h uint64
	_, _ = v204, v204__h
	var v216 int32
	_ = v216
	var v218 int64
	_ = v218
	var v220 int32
	_ = v220
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4376, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 - int32(-64)
	return v365
L2:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	m.T0[v334].(func(*base.Module, int32))(m, l3)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L6
	} else {
		goto L65
	}
L3:
	;
	v20 = F__ZN3LEX21stmt_prepare_validateEPKc(m, l3, int32(8742419))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v24 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	return int32(0)
L7:
	;
	if v20 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v314
	F_my_error(m, int32(1327), int32(0), v16)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L6
	} else {
		goto L64
	}
L10:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	if v56 != 0 {
		goto L21
	} else {
		goto L22
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v34 == int32(0) {
		goto L9
	} else {
		goto L15
	}
L12:
	;
	v28 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v24, l2, int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v28 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v54 = v28
	v55 = int32(18561504)
	goto L10
L15:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
	if v37 == int32(0) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2328, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 228, 4)))
	if v41 == int32(0) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 224, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v45 == int32(0) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v49 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v45, l2, int32(1))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v49 == int32(0) {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	v54 = v49
	v55 = int32(18561508)
	goto L10
L21:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v72, v73, int32(8519893), int32(13))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L25
	}
L22:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2328, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 64, 4)))
	if base.Ui32(v60) <= base.Ui32(v57) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = int32(8530075)
	F_my_error(m, int32(1235), int32(0), v14+int32(-48))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	goto L2
L25:
	;
	if v79 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = int32(8756596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v72
	F_my_error(m, int32(4079), int32(0), v14+int32(-32))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L6
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4376, 4)))
	if v90 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L2
L30:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 80, 4))) = v92 | int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(97)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = int32(18561512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v55
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v104
	v108 = v14 + int32(-12)
	v109 = m.G0
	v111 = v109 - int32(16)
	m.G0 = v111
	if l4 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	m.G0 = v111 + int32(16)
	if v307 == int32(0) {
		v365 = int32(0)
		goto L1
	} else {
		goto L63
	}
L34:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v114 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v164 = int32(0)
	goto L36
L36:
	;
	goto L45
L37:
	;
	v121 = v114
	v123 = int32(-1)
	v126 = v113
	goto L40
L38:
	;
	goto L39
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v164 = v149
	goto L36
L40:
	;
	v129 = int32(1)
	v131 = v123 + v129
	v132 = F__ZN7sp_head26add_set_cursor_placeholderEP3THDP11sp_pcontextRK15sp_rcontext_refjP17sp_assignment_lex(m, v100, l1, v99, v108, v131, v121)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L6
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	if v132 != 0 {
		v307 = v129
		goto L33
	} else {
		goto L43
	}
L43:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v135 != 0 {
		v121 = v135
		v123 = v131
		v126 = v134
		goto L40
	} else {
		goto L44
	}
L44:
	;
	goto L41
L45:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v167 = F_alloc_root(m, v165, int32(128))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v167 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	m.ExcPending = 0
	m.G0 = v111
	F__ZSt9terminatev(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L6
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v307 = int32(1)
	goto L33
L51:
	;
	goto L52
L52:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2352, 4)))
	v179 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 32, 4))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 28, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 24, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 20, 4))) = v179
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 2))) = uint16(v179)
	v187 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 4))) = v187
	v189 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 8))) = v189
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 52, 1))) = uint8(v187)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 44, 8))) = v189
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 40, 1))) = uint8(v187)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(17031480)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4057, 1))) = uint8(v187)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 56, 4))) = int32(18521900)
	v204, v204__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v167, int32(60), v204, v204__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 76, 2))) = uint16(v179)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 92, 4))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 88, 4))) = v167 + int32(84)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 80, 8))) = v189
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 96, 4))) = v216
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 100, 8))) = v218
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 108, 4))) = v220
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 116, 1))) = uint8(v179)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 112, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(17034512)
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4828, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 120, 8))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2324, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v230
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4))) = v100 + int32(36)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2324, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 10560, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 32, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = v167
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 76, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4)))
	v246 = m.T0[v245].(func(*base.Module, int32) int32)(m, v243)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L6
	} else {
		goto L54
	}
L53:
	;
	v291 = F_insert_dynamic(m, v100+int32(2348), v111+int32(12))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L6
	} else {
		goto L62
	}
L54:
	;
	if v246 != int32(5) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2504, 4)))
	if v250 == int32(0) {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 52, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32) int32)(m, v167)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L6
	} else {
		goto L57
	}
L57:
	;
	if v255 == int32(0) {
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2504, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v259
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v261
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2512, 4)))
	if v259 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v266 = v263
	goto L61
L60:
	;
	v266 = v255 + int32(4)
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 4))) = v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2512, 4))) = v100 + int32(2508)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2504, 8))) = int64(0)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2488, 4))) = v274 + int32(1)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))) = v255
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2496, 4))) = v273 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 188, 4))) = int32(0)
	goto L53
L62:
	;
	v307 = base.B2i32(v291 != int32(0))
	goto L33
L63:
	;
	goto L2
L64:
	;
	goto L2
L65:
	;
	v337 = int32(1)
	if l4 == int32(0) {
		v365 = v337
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v344 = v340
	goto L67
L67:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	if v354 == int32(0) {
		v365 = v337
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4057, 1))))
	if v357 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 4, 4)))
	m.T0[v361].(func(*base.Module, int32))(m, v354)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L6
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v344 = v364
	goto L67
L73:
	;
	goto L72
}
func F__ZN3LEX23stmt_deallocate_prepareERK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(98)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4376, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4368, 8))) = v6
	return
}
func F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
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
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v174 int32
	_ = v174
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v9 == int32(0) {
		v19 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v20 == int32(0) {
		v28 = l2
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v13 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v13 != 0 {
		v19 = v13
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(0)
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v19
	if l4 == int32(0) {
		v42 = int32(2048)
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v24 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v24 != 0 {
		v28 = v24
		goto L6
	} else {
		goto L9
	}
L9:
	;
	return int32(0)
L10:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 41, 1))))
	v47 = v44&int32(254) | l4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 41, 1))) = uint8(v47)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 496, 4))) = v49&int32(-2049) | v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100, 4))) = v19
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v56 != 0 {
		v61 = v56
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v35 = int32(0)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v36 == v35 {
		v42 = v35
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1440, 4)))
	if v39 == v28 {
		v42 = v35
		goto L10
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1440, 4))) = v28
	v42 = v35
	goto L10
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v61 + int32(12)
	v68 = v19
	goto L18
L15:
	;
	v57 = F__ZN3LEX10alloc_unitEv(m, l0)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v57 != 0 {
		v61 = v57
		goto L14
	} else {
		goto L17
	}
L17:
	;
	return int32(0)
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v61
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 1))))
	v76 = v74 | v75
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 1))) = uint8(v76)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v78 != 0 {
		v68 = v78
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v79 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L19
L21:
	;
	return v174
L22:
	;
	v80 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4))) = v80
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v84 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1376, 4))) = v19
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 41, 1))))
	v118 = v115&int32(254) | l4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 41, 1))) = uint8(v118)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v120) {
		goto L37
	} else {
		goto L38
	}
L25:
	;
	v87 = v84
	goto L28
L26:
	;
	goto L27
L27:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v105 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v61, v104)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L3
	} else {
		goto L34
	}
L28:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 41, 1))))
	if v92&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4))) = v87
	goto L32
L31:
	;
	goto L32
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	if v96 != 0 {
		v87 = v96
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	if v105 != 0 {
		v174 = v80
		goto L21
	} else {
		goto L35
	}
L35:
	;
	goto L24
L36:
	;
	v174 = v61
	goto L21
L37:
	;
	v124 = int32(0)
	F_my_error(m, int32(1473), v124, v124)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L3
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1432, 4)))
	goto L41
L40:
	;
	goto L36
L41:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 20, 4)))
	v132 = F_alloc_root(m, v130, int32(8))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v132 == int32(0) {
		goto L36
	} else {
		goto L46
	}
L43:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L3
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = v128 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v142
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
	if v147 == l0+int32(2792) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v132
	goto L49
L48:
	;
	goto L49
L49:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	v153 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v152 + v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v128
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v158 + v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v152<<(uint(int32(2))%32))), 2804, 4))) = v128
	goto L36
}
func F__ZN3LEX24sp_param_fill_definitionEP11sp_variableRK17Lex_field_type_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v18 int64
	_ = v18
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
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	v7 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v11 = F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t(m, v8, v9, l2, v7)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v35 = v7
			return v35
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = v18
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 324, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v20, v17)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v23 != 0 {
					v35 = v7
					return v35
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
					v26 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v17, v15, v25)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v26 != 0 {
							v35 = v7
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v28 | int32(32768)
							v35 = int32(0)
						}
						return v35
					}
				}
			}
		}
	}
}
func F__ZN3LEX26sp_body_finalize_procedureEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v5 = int32(1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v7 = F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v46 = v5
			return v46
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v12 = F__ZN7sp_head21check_unresolved_gotoEv(m, v11)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v12 != 0 {
					v46 = v5
					return v46
				} else {
					v14 = int32(0)
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					if v19 < v14 {
						v22 = int32(52)
					} else {
						v22 = int32(56)
					}
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v22)), 0, 4)))
					F__ZN7sp_head12set_stmt_endEP3THDPKc(m, v15, l1, v24)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 464, 1))))
						if v29 == int32(1) {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
							if l1 != 0 {
								v36 = l1 + int32(12)
							} else {
								v36 = int32(0)
							}
							F__ZN11Query_arena15set_query_arenaEPS_(m, v27, v36)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v32
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2320, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v41
							v43 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 464, 1))) = uint8(v43)
						} else {
						}
						v46 = v14
						return v46
					}
				}
			}
		}
	}
}
func F__ZN3LEX26sp_for_loop_cursor_iterateEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(56))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v12 == int32(0) {
			return int32(1)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2352, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
			v30 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 1))) = uint8(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v30
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 2))) = uint16(v30)
			v40 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v40
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v12 + int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(17034280)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v56 = F__ZN7sp_head9add_instrEP8sp_instr(m, v55, v12)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				return int32(0)
			} else {
				if v56 != 0 {
					v113 = v40
					return v113
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v62 = F_alloc_root(m, v60, int32(16))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v62 == int32(0) {
							v113 = v40
							return v113
						} else {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(18561504)
							v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8))) = v76
							v78 = m.G1
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(372))), 0, 4)))
							v83 = F_thd_alloc(m, v81, int32(8))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v83 == int32(0) {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(0)
									return int32(1)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4))) = v62
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(18586424)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v83
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v104
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v106 + int32(1)
									v113 = int32(0)
									return v113
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX28sp_create_set_password_instrEP3THDP9USER_AUTHb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786688, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v15 == v5 {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v35 = F_alloc_root(m, v33, int32(20))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			if v35 == int32(0) {
				v48 = v5
			} else {
				v39 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v39
				v41, v41__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v35, v39, v41, v41__h)
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18561528, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8))) = v45
				v48 = v35
			}
			m.G0 = v10 + int32(16)
			if v48 == int32(0) {
				return int32(1)
			} else {
				v56 = F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb(m, l0, l1, v48, l2, l3)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					return v56
				}
			}
		}
	} else {
		v21 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v15, v10+int32(8), int32(0))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 == int32(0) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v35 = F_alloc_root(m, v33, int32(20))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 == int32(0) {
						v48 = v5
					} else {
						v39 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v39
						v41, v41__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v35, v39, v41, v41__h)
						v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18561528, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8))) = v45
						v48 = v35
					}
					m.G0 = v10 + int32(16)
					if v48 == int32(0) {
						return int32(1)
					} else {
						v56 = F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb(m, l0, l1, v48, l2, l3)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							return v56
						}
					}
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v27
				F_my_error(m, int32(1453), int32(0), v10)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v48 = v5
					m.G0 = v10 + int32(16)
					if v48 == int32(0) {
						return int32(1)
					} else {
						v56 = F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb(m, l0, l1, v48, l2, l3)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							return v56
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4396, 4)))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 3108, 4))) = int32(0)
	return
L2:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 464, 1))))
	if v10 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4440, 4)))
	if v99 == int32(0) {
		goto L1
	} else {
		goto L38
	}
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4396, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
	if v29 != 0 {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if l0 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v17 = l0 + int32(12)
	goto L11
L10:
	;
	v17 = int32(0)
	goto L11
L11:
	;
	F__ZN11Query_arena15set_query_arenaEPS_(m, v8, v17)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v13
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v22
	v24 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 464, 1))) = uint8(v24)
	goto L8
L12:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 464, 1))))
	if v31 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2336, 4)))
	if v54 == int32(18586424) {
		goto L24
	} else {
		goto L25
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2544, 4)))
	F__ZN7sp_head7destroyEPS_(m, v29)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if l0 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v38 = l0 + int32(12)
	goto L21
L20:
	;
	v38 = int32(0)
	goto L21
L21:
	;
	F__ZN11Query_arena15set_query_arenaEPS_(m, v29, v38)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v34
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v43
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 464, 1))) = uint8(v45)
	goto L18
L22:
	;
	return
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4396, 4))) = int32(0)
	goto L1
L24:
	;
	goto L1
L25:
	;
	v58 = v28 + int32(2336)
	v60 = v54
	goto L26
L26:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2336, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2344, 4)))
	v69 = v67 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2344, 4))) = v69
	if v69 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L24
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2340, 4))) = v58
	goto L30
L29:
	;
	goto L30
L30:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v74 == int32(0) {
		goto L24
	} else {
		goto L31
	}
L31:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2420, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4396, 4))) = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 4)))
	F__Z7lex_endP3LEX(m, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L22
	} else {
		goto L32
	}
L32:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 4)))
	if v84 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	m.T0[v86].(func(*base.Module, int32))(m, v84)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L22
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 4))) = v74
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v90 != int32(18586424) {
		v60 = v90
		goto L26
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	goto L27
L38:
	;
	F_free_root(m, v99, int32(0))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L22
	} else {
		goto L39
	}
L39:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4440, 4))) = int32(0)
	goto L1
}
func F__ZN3LEX29sp_variable_declarations_initEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int64
	_ = v23
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 60, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 64, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v7<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	F__ZN7sp_head9reset_lexEP3THD(m, v14, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = l2
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3104, 4))) = v13 + int32(24)
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8))) = v23
		return
	}
}
func F__ZN3LEX31stmt_uninstall_plugin_by_sonameERK14DDL_options_stRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = l0 + int32(3168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = int64(0)
	v15 = F_my_hrtime(m)
	mBase = m.M
	v17 = base.I64_div_u_s(v15, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = v19 | v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v21
	v23 = int32(18)
	v24 = v21 & v23
	if v24 == v23 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(8732235)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8785130)
		F_my_error(m, int32(1221), int32(0), v7)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v24 == int32(18))
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2396, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(112)
		v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 8))) = v41
		m.G0 = v7 + int32(16)
		return base.B2i32(v24 == int32(18))
	}
}
func F__ZN3LEX33sp_param_set_default_and_finalizeEP11sp_variableP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v78 int32
	_ = v78
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	if l2 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v14 != 0 {
			v16 = int32(0)
			F_my_error(m, int32(4032), v16, v16)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v171 = int32(1)
				m.G0 = v12 + int32(48)
				return v171
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l2
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
			v26 = F_alloc_root(m, v24, int32(120))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v26 == int32(0) {
					v171 = int32(1)
					m.G0 = v12 + int32(48)
					return v171
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2352, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
					v40 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v40
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 2))) = uint16(v40)
					v48 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v48
					v51 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 8))) = v51
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 1))) = uint8(v48)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 8))) = v51
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 1))) = uint8(v48)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(17031480)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4057, 1))) = uint8(v48)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = int32(18521900)
					v66, v66__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v26, int32(60), v66, v66__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 2))) = uint16(v40)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4))) = v26 + int32(84)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 8))) = v51
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 4))) = v36
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 4))) = int32(18561504)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v78
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(17031684)
					v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(17031960)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 8))) = v86
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v91 = F__ZN7sp_head9add_instrEP8sp_instr(m, v90, v26)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						if v91 != 0 {
							v171 = v48
							m.G0 = v12 + int32(48)
							return v171
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
							v142 = v93
							v146 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 52, 4))) = v146
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2336, 4)))
							if v150 == int32(18586424) {
								v171 = v146
								m.G0 = v12 + int32(48)
								return v171
							} else {
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2336, 4))) = v154
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2344, 4)))
								v158 = v156 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2344, 4))) = v158
								if v158 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2340, 4))) = v149 + int32(2336)
								} else {
								}
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
								if v165 == int32(0) {
									v171 = v146
									m.G0 = v12 + int32(48)
									return v171
								} else {
									v168 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, v153, v165)
									mBase = m.M
									v169 = m.ExcPending
									if v169 != 0 {
										return int32(0)
									} else {
										v171 = v168
										m.G0 = v12 + int32(48)
										return v171
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 64, 4)))
		if base.Ui32(v95) < base.Ui32(int32(2)) {
			v142 = v94
			v146 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 52, 4))) = v146
			v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2336, 4)))
			if v150 == int32(18586424) {
				v171 = v146
				m.G0 = v12 + int32(48)
				return v171
			} else {
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2336, 4))) = v154
				v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2344, 4)))
				v158 = v156 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2344, 4))) = v158
				if v158 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2340, 4))) = v149 + int32(2336)
				} else {
				}
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
				if v165 == int32(0) {
					v171 = v146
					m.G0 = v12 + int32(48)
					return v171
				} else {
					v168 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, v153, v165)
					mBase = m.M
					v169 = m.ExcPending
					if v169 != 0 {
						return int32(0)
					} else {
						v171 = v168
						m.G0 = v12 + int32(48)
						return v171
					}
				}
			}
		} else {
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 60, 4)))
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v95<<(uint(int32(2))%32)-int32(8))), 0, 4)))
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4)))
			if v105 == int32(0) {
				v142 = v94
				v146 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 52, 4))) = v146
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2336, 4)))
				if v150 == int32(18586424) {
					v171 = v146
					m.G0 = v12 + int32(48)
					return v171
				} else {
					v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2336, 4))) = v154
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2344, 4)))
					v158 = v156 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2344, 4))) = v158
					if v158 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2340, 4))) = v149 + int32(2336)
					} else {
					}
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
					if v165 == int32(0) {
						v171 = v146
						m.G0 = v12 + int32(48)
						return v171
					} else {
						v168 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, v153, v165)
						mBase = m.M
						v169 = m.ExcPending
						if v169 != 0 {
							return int32(0)
						} else {
							v171 = v168
							m.G0 = v12 + int32(48)
							return v171
						}
					}
				}
			} else {
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v108 == int32(0) {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v111
					F_my_error(m, int32(1230), int32(0), v12)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						return int32(0)
					} else {
						v171 = int32(1)
						m.G0 = v12 + int32(48)
						return v171
					}
				} else {
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1881, 1))))
					if v118&int32(2) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(8801000)
						F_my_error(m, int32(1235), int32(0), v12+int32(32))
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							v171 = int32(1)
							m.G0 = v12 + int32(48)
							return v171
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(8801054)
						F_my_error(m, int32(1235), int32(0), v12+int32(16))
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							v171 = int32(1)
							m.G0 = v12 + int32(48)
							return v171
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX37sp_for_loop_implicit_cursor_statementEP3THDP22Lex_for_loop_bounds_stP13sp_lex_cursor(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v68 int32
	_ = v68
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v183 int64
	_ = v183
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786680, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v15
	v17 = int32(1)
	v22 = F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb(m, l0, l1, v12+int32(8), l3, int32(0), v17)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 != 0 {
			v246 = v17
			m.G0 = v12 + int32(16)
			return v246
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v28 = F_alloc_root(m, v26, int32(4824))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v28 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
					v246 = v17
					m.G0 = v12 + int32(16)
					return v246
				} else {
					v40 = F__ZN3LEXC2Ev(m, v28)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v42 = int32(18586424)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4804, 4))) = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4792, 4))) = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4800, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16770108)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4796, 4))) = v40 + int32(4792)
						F__ZN3LEX5startEP3THD(m, v40, l1)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							v55 = int32(m.ExcTag)
							v56 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v59 = F__ZN3LEXD2Ev(m, v40)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
							} else {
								{
									m.ExcTag = uint32(v55)
									m.ExcVals[0] = uint64(v56)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4396, 4))) = v62
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4444, 4))) = v64
							v66 = int32(4492)
							v67, v67__h = base.Simd_p_v128_load_rng(m, l0, v66, int32(4476), int32(32))
							v68 = int32(4476)
							v69, v69__h = base.Simd_p_v128_load_nc(m, l0, v68)
							v70 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4057, 1))) = uint8(v70)
							v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4816, 8))) = v73
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4808, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16818460)
							base.Simd_p_v128_store(m, v40, v68, v69, v69__h)
							base.Simd_p_v128_store(m, v40, v66, v67, v67__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v40
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v85 = F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local(m, v84, l1, v40)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return int32(0)
							} else {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v89 = F_alloc_root(m, v87, int32(176))
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v89 == int32(0) {
										v246 = v17
										m.G0 = v12 + int32(16)
										return v246
									} else {
										v99 = int32(0)
										v100 = int32(16786520)
										v103 = v12 + int32(8)
										v106, v106__h = 0x0, 0x0
										v107 = int32(18521900)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4))) = v107
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 10, 1))) = uint8(v99)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 2))) = uint16(v99)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v99
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(16260496)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = int32(6)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 28, 4))) = v107
										base.Simd_p_v128_store(m, v89, int32(32), v106, v106__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 48, 2))) = uint16(v99)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 8))) = int64(-72057594037927932)
										v130 = int32(61)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 76, 1))) = uint8(v130)
										if v116&int32(4096) != 0 {
											v136 = int32(223)
										} else {
											v136 = int32(255)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))) = v136
										v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 60, 8))) = v139
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 8))) = v139
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v89
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 2320, 4)))
										if v146 == int32(0) {
										} else {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 560, 4)))
											v150 = int32(1)
											if base.Ui32(v150) < base.Ui32(v149-v150) {
											} else {
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 512, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 512, 4))) = v154 + int32(1)
											}
										}
										v158 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 80, 4))) = v158
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(16261360)
										v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 2))))
										v164 = v162 & int32(65531)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 2))) = uint16(v164)
										v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 84, 8))) = v166
										v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 92, 8))) = v168
										v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 108, 4))) = v99
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 100, 8))) = v170
										v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 112, 8))) = v173
										v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 120, 8))) = v175
										v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 144, 4))) = int32(131071)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 136, 8))) = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 8))) = v177
										v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 172, 4))) = v158
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 148, 4))) = int32(16266812)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(16265924)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 8))) = v183
										base.Simd_p_v128_store(m, v89, int32(152), v106, v106__h)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 168, 1))) = uint8(v158)
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2320, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = int32(2)
										if v196 == v158 {
										} else {
											v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 560, 4)))
											if v201 == int32(1) {
											} else {
												v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 528, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 528, 4))) = v204 + int32(1)
											}
										}
										v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 70, 2))))
										v210 = v208 | int32(4)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 70, 2))) = uint16(v210)
										v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4812, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4808, 4))) = v89
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4396, 4)))
										v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2336, 4)))
										if v218 == int32(18586424) {
											v239 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v239
											v241 = int32(257)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v241)
											v246 = v239
											m.G0 = v12 + int32(16)
											return v246
										} else {
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2336, 4))) = v221
											v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2344, 4)))
											v225 = v223 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2344, 4))) = v225
											if v225 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2340, 4))) = v217 + int32(2336)
											} else {
											}
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
											if v232 == int32(0) {
												v239 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v239
												v241 = int32(257)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v241)
												v246 = v239
												m.G0 = v12 + int32(16)
												return v246
											} else {
												v235 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v232)
												mBase = m.M
												v236 = m.ExcPending
												if v236 != 0 {
													return int32(0)
												} else {
													if v235 != 0 {
														v246 = v17
													} else {
														v239 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v239
														v241 = int32(257)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v241)
														v246 = v239
													}
													m.G0 = v12 + int32(16)
													return v246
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
func F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v116 int32
	_ = v116
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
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
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v211 int64
	_ = v211
	var v236 int32
	_ = v236
	var v243 int64
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int64
	_ = v323
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v366 int32
	_ = v366
	var v375 int32
	_ = v375
	v18, v18__h = 0x0, 0x0
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	goto L2
L1:
	;
	m.G0 = v23 + int32(16)
	return v375
L2:
	;
	goto L5
L3:
	;
	v375 = int32(1)
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L85
	} else {
		goto L86
	}
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v27 = v25
	goto L9
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4836, 4)))
	if v45 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	goto L6
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4)))
	if base.Ui32(l3) < base.Ui32(v30) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v43 = int32(0)
	goto L8
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	if v40 != 0 {
		v27 = v40
		goto L9
	} else {
		goto L14
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 148, 4)))
	if base.Ui32(v32+v30) <= base.Ui32(l3) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 144, 4)))
	v43 = v35 + (l3-v30)<<(uint(int32(4))%32)
	goto L8
L14:
	;
	goto L10
L15:
	;
	if l2 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = int32(8801194)
	if v323&int64(512) == int64(0) {
		goto L78
	} else {
		goto L79
	}
L18:
	;
	goto L62
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 60, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 64, 4)))
	v53 = int32(2)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52<<(uint(v53)%32)-l2<<(uint(v53)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 152, 4))) = l3
	v61 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 148, 1))) = uint8(v61)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v69 = F_alloc_root(m, v67, int32(124))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v69 == int32(0) {
		v375 = v61
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2352, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v78
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 2))) = uint16(v78)
	v86 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v86
	v89 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 8))) = v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 1))) = uint8(v86)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 44, 8))) = v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 1))) = uint8(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17031480)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4057, 1))) = uint8(v86)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4))) = int32(18521900)
	v104, v104__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v69, int32(60), v104, v104__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 76, 2))) = uint16(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 92, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 4))) = v69 + int32(84)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 8))) = v89
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4396, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 108, 1))) = uint8(v86)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 100, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17034052)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 96, 4))) = v116
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4828, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 120, 4))) = l4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 8))) = v124
	goto L22
L22:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v128 = F__ZN7sp_head9add_instrEP27sp_instr_cursor_copy_struct(m, v127, v69)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v128 != 0 {
		v375 = v86
		goto L1
	} else {
		goto L26
	}
L24:
	;
	goto L4
L25:
	;
	goto L23
L26:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 64, 8))) = v131
	goto L27
L27:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4)))
	v135 = v59 + int32(24)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 324, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32, int32) int32)(m, v133, v135)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v138 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L4
L30:
	;
	goto L28
L31:
	;
	if l2 == int32(1) {
		goto L18
	} else {
		goto L38
	}
L32:
	;
	goto L33
L33:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	v141 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v135, l1, v140)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v141 != 0 {
		goto L31
	} else {
		goto L37
	}
L35:
	;
	goto L4
L36:
	;
	goto L34
L37:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 52, 4))) = v143 | int32(32768)
	goto L31
L38:
	;
	v164 = int32(1)
	goto L39
L39:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 60, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 64, 4)))
	v176 = int32(2)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v175<<(uint(v176)%32)+(v164-l2)<<(uint(v176)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 152, 4))) = l3
	v185 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 148, 1))) = uint8(v185)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 24, 4))) = v65
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v190 = F_alloc_root(m, v188, int32(124))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L4
	} else {
		goto L41
	}
L40:
	;
	goto L18
L41:
	;
	if v190 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v375 = int32(1)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2352, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v200 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 32, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 28, 4))) = v199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 24, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 20, 4))) = v200
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 2))) = uint16(v200)
	v208 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v208
	v211 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 8))) = v211
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 52, 1))) = uint8(v208)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 44, 8))) = v211
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 40, 1))) = uint8(v200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 36, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(17031480)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4057, 1))) = uint8(v208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 56, 4))) = int32(18521900)
	base.Simd_p_v128_store(m, v190, int32(60), v18, v18__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 76, 2))) = uint16(v200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 92, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 88, 4))) = v190 + int32(84)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 80, 8))) = v211
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4396, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 108, 1))) = uint8(v208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 104, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 100, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(17034052)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v236
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4828, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 120, 4))) = v200
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 112, 8))) = v243
	goto L45
L45:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v248 = F__ZN7sp_head9add_instrEP27sp_instr_cursor_copy_struct(m, v247, v190)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v248 != 0 {
		v375 = v208
		goto L1
	} else {
		goto L49
	}
L47:
	;
	goto L4
L48:
	;
	goto L46
L49:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 64, 8))) = v251
	goto L50
L50:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 24, 4)))
	v255 = v183 + int32(24)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 324, 4)))
	v258 = m.T0[v257].(func(*base.Module, int32, int32) int32)(m, v253, v255)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v258 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L4
L53:
	;
	goto L51
L54:
	;
	v269 = v164 + int32(1)
	if v269 != l2 {
		v164 = v269
		goto L39
	} else {
		goto L61
	}
L55:
	;
	goto L56
L56:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	v261 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v255, l1, v260)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v261 != 0 {
		goto L54
	} else {
		goto L60
	}
L58:
	;
	goto L4
L59:
	;
	goto L57
L60:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 52, 4))) = v263 | int32(32768)
	goto L54
L61:
	;
	goto L40
L62:
	;
	v291 = F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m, l0, l1, l2, l4, l5)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v291 != 0 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L4
L65:
	;
	goto L63
L66:
	;
	v375 = int32(1)
	goto L1
L67:
	;
	goto L68
L68:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 80, 4))) = v295 | int32(8192)
	v299 = int32(0)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 52, 4))) = v299
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 2336, 4)))
	if v304 == int32(18586424) {
		v375 = v299
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 2336, 4))) = v307
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 2344, 4)))
	v311 = v309 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 2344, 4))) = v311
	if v311 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 2340, 4))) = v303 + int32(2336)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
	if v318 == int32(0) {
		v375 = v299
		goto L1
	} else {
		goto L73
	}
L73:
	;
	goto L74
L74:
	;
	v321 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v318)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v375 = v321
	goto L1
L76:
	;
	goto L4
L77:
	;
	goto L75
L78:
	;
	v332 = int32(8768927)
	goto L80
L79:
	;
	v332 = int32(8776545)
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v332
	goto L81
L81:
	;
	F_my_error(m, int32(1221), int32(0), v23)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L3
L83:
	;
	goto L4
L84:
	;
	goto L82
L85:
	;
	return int32(0)
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN3LEX9set_namesEPKcPK15charset_info_stRK25Lex_extended_collation_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403540, 0, 4)))
	if l2 != 0 {
		v14 = l2
	} else {
		v14 = v13
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v14
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v16)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	switch v19 {
	case 0:
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v39
		v45 = F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation(m, v10+int32(4), v10+int32(12))
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			if v45 != 0 {
				v104 = v16
				m.G0 = v10 + int32(16)
				return v104
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v49 = F__Z24sp_create_assignment_lexP3THDPKc(m, v48, l1)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					if v49 != 0 {
						v104 = v16
						m.G0 = v10 + int32(16)
						return v104
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
						v55 = F_alloc_root(m, v53, int32(16))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v55 == int32(0) {
								v104 = v16
								m.G0 = v10 + int32(16)
								return v104
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(16766048)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 48, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4)))
								v74 = F_alloc_root(m, v72, int32(8))
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v74 == int32(0) {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(0)
										v104 = v16
										m.G0 = v10 + int32(16)
										return v104
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v55
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(18586424)
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v74
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4))) = v93
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2712, 4)))
										v96 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2712, 4))) = v95 + v96
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
										v101 = F__Z26sp_create_assignment_instrP3THDbb(m, v99, l4, v96)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											v104 = v101
											m.G0 = v10 + int32(16)
											return v104
										}
									}
								}
							}
						}
					}
				}
			}
		}
	case 1:
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v21
		if v20 != 0 {
			v28 = v20 + int32(180)
		} else {
			v28 = int32(0)
		}
		v33 = F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, v10+int32(4), v28, v20+int32(2576), v10+int32(12))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			if v33 == int32(0) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v49 = F__Z24sp_create_assignment_lexP3THDPKc(m, v48, l1)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					if v49 != 0 {
						v104 = v16
						m.G0 = v10 + int32(16)
						return v104
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
						v55 = F_alloc_root(m, v53, int32(16))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v55 == int32(0) {
								v104 = v16
								m.G0 = v10 + int32(16)
								return v104
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(16766048)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 48, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4)))
								v74 = F_alloc_root(m, v72, int32(8))
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v74 == int32(0) {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(0)
										v104 = v16
										m.G0 = v10 + int32(16)
										return v104
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v55
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(18586424)
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v74
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4))) = v93
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2712, 4)))
										v96 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2712, 4))) = v95 + v96
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
										v101 = F__Z26sp_create_assignment_instrP3THDbb(m, v99, l4, v96)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											v104 = v101
											m.G0 = v10 + int32(16)
											return v104
										}
									}
								}
							}
						}
					}
				}
			} else {
				v104 = v16
				m.G0 = v10 + int32(16)
				return v104
			}
		}
	default:
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v49 = F__Z24sp_create_assignment_lexP3THDPKc(m, v48, l1)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return int32(0)
		} else {
			if v49 != 0 {
				v104 = v16
				m.G0 = v10 + int32(16)
				return v104
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
				v55 = F_alloc_root(m, v53, int32(16))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v55 == int32(0) {
						v104 = v16
						m.G0 = v10 + int32(16)
						return v104
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(16766048)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 48, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4)))
						v74 = F_alloc_root(m, v72, int32(8))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v74 == int32(0) {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(0)
								v104 = v16
								m.G0 = v10 + int32(16)
								return v104
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v55
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(18586424)
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v74
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2708, 4))) = v93
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2712, 4)))
								v96 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2712, 4))) = v95 + v96
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v101 = F__Z26sp_create_assignment_instrP3THDbb(m, v99, l4, v96)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									v104 = v101
									m.G0 = v10 + int32(16)
									return v104
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3THD17add_changed_tableEP5TABLE(m *base.Module, l0 int32, l1 int32) {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 336, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 340, 4)))
	F__ZN3THD17add_changed_tableEPKcm(m, l0, v4, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN3THD19make_string_literalERK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	if v5 == int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v11 = F_my_string_repertoire(m, v8, v9, v10)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = v11
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v18 = F__ZN3THD19make_string_literalEPKcm17enum_repertoire_t(m, l0, v16, v17, v15)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				return v18
			}
		}
	} else {
		v15 = int32(255)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v18 = F__ZN3THD19make_string_literalEPKcm17enum_repertoire_t(m, l0, v16, v17, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
func F__ZN3THD19signal_wakeup_readyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	v4 = l0 + int32(16276)
	v5 = F___pthread_mutex_lock(m, v4)
	mBase = m.M
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16275, 1))) = uint8(v6)
	v8 = F___pthread_mutex_unlock(m, v4)
	mBase = m.M
	v10 = l0 + int32(16304)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v12 == int32(0) {
		v16 = F___private_cond_signal(m, v10, int32(1))
		mBase = m.M
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
		if v17 != 0 {
			v19 = l0 + int32(16312)
			for {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v26 = base.AtomicRmwCmpxchg32(m, v19, int32(0), v22, v22+int32(1))
				if v22 != v26 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v19, int32(1))
			mBase = m.M
		} else {
		}
	}
	return
}
func F__ZN3THD20make_text_string_sysEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10456, 1))))
	if v14 == int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v21 = F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_(m, l0, v9+int32(8), v13, v19, v20, v11)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v25
			v36 = v21
			m.G0 = v9 + int32(16)
			return v36
		}
	} else {
		if v11 == int32(18521900) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v31 = F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm(m, l0, l1, v13, v29, v30)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v36 = v31
				m.G0 = v9 + int32(16)
				return v36
			}
		} else {
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v33
			v36 = int32(0)
			m.G0 = v9 + int32(16)
			return v36
		}
	}
}
func F__ZN3THD26binlog_write_annotated_rowEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int64
	_ = v41
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(128)
	m.G0 = v12
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2454, 1))))
	if v14 == v3 {
		v176 = v3
		m.G0 = v12 + int32(128)
		return v176
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		if v17 == int32(0) {
			v176 = v3
			m.G0 = v12 + int32(128)
			return v176
		} else {
			v21 = v12 + int32(48)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = l0
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v23
			v29 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16752116)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v37
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 8))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16752952)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 2))) = uint16(v23)
			v52 = base.I32_wrap_i64(int64(base.Ui64(v41)>>(uint(int64(22))%64))) & int32(32768)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 2))) = uint16(v52)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 4))) = v54
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4))) = v56
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v60<<(uint(int32(5))%32))), 7552, 4)))
			if l1 != 0 {
				v67 = int32(272)
			} else {
				v67 = int32(8)
			}
			v68 = v64 + v67
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
			if v71 == int32(3) {
				v74 = int32(27470768)
			} else {
				v74 = v68 + int32(232)
			}
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
			v76, v76__h = 0x0, 0x0
			v77 = int32(4)
			base.Simd_p_v128_store(m, v12, v77, v76, v76__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v68
			if v75 != int32(255) {
				v87 = v77
			} else {
				v87 = int32(0)
			}
			if v75 != 0 {
				v89 = v87
			} else {
				v89 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(9369)
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
			v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, v21, v12)
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				v113 = int32(m.ExcTag)
				v114 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v117 = F__ZN23Annotate_rows_log_eventD2Ev(m, v21)
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
				} else {
					{
						m.ExcTag = uint32(v113)
						m.ExcVals[0] = uint64(v114)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 20, 4)))
				v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v21)
				mBase = m.M
				v100 = m.ExcPending
				if v100 != 0 {
					v113 = int32(m.ExcTag)
					v114 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v117 = F__ZN23Annotate_rows_log_eventD2Ev(m, v21)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
					} else {
						{
							m.ExcTag = uint32(v113)
							m.ExcVals[0] = uint64(v114)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
					if v101 != 0 {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 228, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 228, 4))) = v102 | v99
					} else {
					}
					if v95 == int32(0) {
						v171 = F__ZN23Annotate_rows_log_eventD2Ev(m, v21)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return int32(0)
						} else {
							v176 = v95
							m.G0 = v12 + int32(128)
							return v176
						}
					} else {
						F__ZN9Event_log15set_write_errorEP3THDb(m, int32(27466696), l0, l1)
						mBase = m.M
						v109 = m.ExcPending
						if v109 != 0 {
							v113 = int32(m.ExcTag)
							v114 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v117 = F__ZN23Annotate_rows_log_eventD2Ev(m, v21)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
							} else {
								{
									m.ExcTag = uint32(v113)
									m.ExcVals[0] = uint64(v114)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 556, 4)))
							if v123 != int32(5) {
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 224, 4)))
								if v142 == int32(0) {
									v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 256, 4))))
									v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 4)))
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
									if v145 == v146+base.I64_extend_i32_s(v147-v148) {
									} else {
										v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 228, 1))))
										if v153&int32(10) == int32(0) {
										} else {
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 136, 4)))
											if v158 == int32(0) {
											} else {
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
												if v163&int32(32) == int32(0) {
												} else {
													v168 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
												}
											}
										}
									}
								} else {
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 136, 4)))
									if v158 == int32(0) {
									} else {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
										if v163&int32(32) == int32(0) {
										} else {
											v168 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
										}
									}
								}
							} else {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
								if v126 <= int32(1196) {
									if base.Ui32(v126-int32(41)) < base.Ui32(int32(2)) {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
										if v163&int32(32) == int32(0) {
										} else {
											v168 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
										}
									} else {
										if v126 != int32(1026) {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 224, 4)))
											if v142 == int32(0) {
												v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 256, 4))))
												v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 4)))
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
												if v145 == v146+base.I64_extend_i32_s(v147-v148) {
												} else {
													v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 228, 1))))
													if v153&int32(10) == int32(0) {
													} else {
														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 136, 4)))
														if v158 == int32(0) {
														} else {
															v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
															v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
															if v163&int32(32) == int32(0) {
															} else {
																v168 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
															}
														}
													}
												}
											} else {
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 136, 4)))
												if v158 == int32(0) {
												} else {
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
													if v163&int32(32) == int32(0) {
													} else {
														v168 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
													}
												}
											}
										} else {
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
											if v163&int32(32) == int32(0) {
											} else {
												v168 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
											}
										}
									}
								} else {
									if v126 == int32(1197) {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
										if v163&int32(32) == int32(0) {
										} else {
											v168 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
										}
									} else {
										if v126 == int32(1598) {
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
											if v163&int32(32) == int32(0) {
											} else {
												v168 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
											}
										} else {
											if v126 == int32(1705) {
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
												if v163&int32(32) == int32(0) {
												} else {
													v168 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
												}
											} else {
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 224, 4)))
												if v142 == int32(0) {
													v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 256, 4))))
													v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 4)))
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
													if v145 == v146+base.I64_extend_i32_s(v147-v148) {
													} else {
														v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 228, 1))))
														if v153&int32(10) == int32(0) {
														} else {
															v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 136, 4)))
															if v158 == int32(0) {
															} else {
																v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
																if v163&int32(32) == int32(0) {
																} else {
																	v168 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
																}
															}
														}
													}
												} else {
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 136, 4)))
													if v158 == int32(0) {
													} else {
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))))
														if v163&int32(32) == int32(0) {
														} else {
															v168 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 237, 1))) = uint8(v168)
														}
													}
												}
											}
										}
									}
								}
							}
							v171 = F__ZN23Annotate_rows_log_eventD2Ev(m, v21)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								return int32(0)
							} else {
								v176 = v95
								m.G0 = v12 + int32(128)
								return v176
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3THD9exit_condEPK19PSI_stage_info_nonePKcS4_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4)))
	v8 = F___pthread_mutex_unlock(m, v7)
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v12 = F___pthread_mutex_lock(m, v9+int32(56))
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4))) = v14
	if l1 != 0 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v19
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v21
	} else {
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v26 = F___pthread_mutex_unlock(m, v23+int32(56))
	mBase = m.M
	return
}
func F__ZN3fmt3v126detail16dynamic_arg_list10typed_nodeI6StringED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16601056)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16601180)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			if v24 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				m.T0[v28].(func(*base.Module, int32))(m, v24)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16601180)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
		if v24 != 0 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			m.T0[v28].(func(*base.Module, int32))(m, v24)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v325 int32
	_ = v325
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	v6 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	if int32(2) <= l1-l0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v507
L2:
	;
	v49 = l4 - int32(1)
	v51 = l0
	v56 = int32(0)
	v58 = v35
	goto L10
L3:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v35 = v33
	goto L2
L4:
	;
	if v26 == int32(94) {
		v35 = v6
		goto L2
	} else {
		goto L9
	}
L5:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	switch v26 - int32(60) {
	case 0, 2:
		v35 = v6
		goto L2
	case 1:
		goto L3
	default:
		goto L4
	}
L6:
	;
	goto L7
L7:
	;
	if l0 != l1 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v507 = l0
	goto L1
L9:
	;
	goto L3
L10:
	;
	switch v58&int32(255) - int32(32) {
	case 0, 11:
		goto L66
	default:
		goto L40
	case 3:
		goto L64
	case 13:
		goto L65
	case 14:
		goto L61
	case 16:
		goto L63
	case 17, 18, 19, 20, 21, 22, 23, 24, 25, 91:
		goto L62
	case 28, 30, 62:
		goto L67
	case 31:
		goto L42
	case 33:
		goto L47
	case 34:
		goto L55
	case 37:
		goto L53
	case 38:
		goto L51
	case 39:
		goto L49
	case 44:
		goto L60
	case 56:
		goto L58
	case 65:
		goto L46
	case 66:
		goto L54
	case 67:
		goto L45
	case 68:
		goto L59
	case 69:
		goto L52
	case 70:
		goto L50
	case 71:
		goto L48
	case 79:
		goto L56
	case 80:
		goto L43
	case 83:
		goto L44
	case 88:
		goto L57
	case 93:
		v507 = v51
		goto L1
	}
L12:
	;
	if l1 == v504 {
		v507 = v504
		goto L1
	} else {
		goto L146
	}
L13:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v490&int32(-57) | v489
	v495 = int32(1)
	v500 = v495
	v504 = v51 + v495
	goto L12
L14:
	;
	v489 = int32(24)
	goto L13
L15:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L86
	} else {
		goto L145
	}
L16:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8897856))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L86
	} else {
		goto L144
	}
L17:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L86
	} else {
		goto L143
	}
L18:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L86
	} else {
		goto L142
	}
L19:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L86
	} else {
		goto L141
	}
L20:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L86
	} else {
		goto L140
	}
L21:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L86
	} else {
		goto L139
	}
L22:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L86
	} else {
		goto L138
	}
L23:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L86
	} else {
		goto L137
	}
L24:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L86
	} else {
		goto L136
	}
L25:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L86
	} else {
		goto L135
	}
L26:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L86
	} else {
		goto L134
	}
L27:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L86
	} else {
		goto L133
	}
L28:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L86
	} else {
		goto L132
	}
L29:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L86
	} else {
		goto L131
	}
L30:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L86
	} else {
		goto L130
	}
L31:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L86
	} else {
		goto L129
	}
L32:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8561342))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L86
	} else {
		goto L128
	}
L33:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L86
	} else {
		goto L127
	}
L34:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L86
	} else {
		goto L126
	}
L35:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8446920))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L86
	} else {
		goto L125
	}
L36:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L86
	} else {
		goto L124
	}
L37:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L86
	} else {
		goto L123
	}
L38:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L86
	} else {
		goto L122
	}
L39:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8532000))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L86
	} else {
		goto L121
	}
L40:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v345 == int32(125) {
		v507 = v51
		goto L1
	} else {
		goto L107
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v341
	v507 = v51 + int32(1)
	goto L1
L42:
	;
	if int32(base.Ui32(int32(12544))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L18
	} else {
		goto L106
	}
L43:
	;
	if int32(base.Ui32(int32(20480))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L19
	} else {
		goto L105
	}
L44:
	;
	if int32(base.Ui32(int32(12416))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L20
	} else {
		goto L104
	}
L45:
	;
	if l4 == int32(7) {
		goto L22
	} else {
		goto L102
	}
L46:
	;
	if int32(base.Ui32(int32(3584))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L23
	} else {
		goto L101
	}
L47:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v282 | int32(4096)
	goto L46
L48:
	;
	if int32(base.Ui32(int32(3584))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L24
	} else {
		goto L100
	}
L49:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v267 | int32(4096)
	goto L48
L50:
	;
	if int32(base.Ui32(int32(3584))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L25
	} else {
		goto L99
	}
L51:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v252 | int32(4096)
	goto L50
L52:
	;
	if int32(base.Ui32(int32(3584))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L26
	} else {
		goto L98
	}
L53:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v237 | int32(4096)
	goto L52
L54:
	;
	if int32(base.Ui32(int32(510))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L27
	} else {
		goto L97
	}
L55:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v222 | int32(4096)
	goto L54
L56:
	;
	if int32(base.Ui32(int32(510))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L28
	} else {
		goto L96
	}
L57:
	;
	if int32(base.Ui32(int32(510))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L29
	} else {
		goto L95
	}
L58:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v196 | int32(4096)
	goto L57
L59:
	;
	if int32(base.Ui32(int32(510))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L30
	} else {
		goto L94
	}
L60:
	;
	if base.Ui32(int32(10)) < base.Ui32(v49) {
		goto L31
	} else {
		goto L92
	}
L61:
	;
	if base.Ui32(int32(5)) < base.Ui32(v56) {
		goto L33
	} else {
		goto L88
	}
L62:
	;
	v133 = int32(5)
	if base.Ui32(v133) <= base.Ui32(v56) {
		goto L34
	} else {
		goto L85
	}
L63:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v56) {
		goto L36
	} else {
		goto L80
	}
L64:
	;
	if base.Ui32(int32(10)) < base.Ui32(v49) {
		goto L37
	} else {
		goto L78
	}
L65:
	;
	if base.Ui32(int32(1)) < base.Ui32(v56) {
		goto L38
	} else {
		goto L76
	}
L66:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v58&int32(255) == int32(32) {
		goto L73
	} else {
		goto L74
	}
L67:
	;
	if v56 != 0 {
		goto L39
	} else {
		goto L68
	}
L68:
	;
	v75 = v58 & int32(255)
	switch v75 - int32(60) {
	case 0:
		v489 = int32(8)
		goto L13
	case 1:
		goto L69
	case 2:
		goto L71
	default:
		goto L70
	}
L69:
	;
	v489 = int32(0)
	goto L13
L70:
	;
	if v75 == int32(94) {
		goto L14
	} else {
		goto L72
	}
L71:
	;
	v489 = int32(16)
	goto L13
L72:
	;
	goto L69
L73:
	;
	v91 = int32(3072)
	goto L75
L74:
	;
	v91 = int32(2048)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v82&int32(-3073) | v91
	goto L65
L76:
	;
	if int32(base.Ui32(int32(3626))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L38
	} else {
		goto L77
	}
L77:
	;
	v500 = int32(2)
	v504 = v51 + int32(1)
	goto L12
L78:
	;
	v105 = int32(3)
	if base.Ui32(v105) <= base.Ui32(v56) {
		goto L37
	} else {
		goto L79
	}
L79:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v108 | int32(8192)
	v500 = v105
	v504 = v51 + int32(1)
	goto L12
L80:
	;
	if base.Ui32(int32(11)) <= base.Ui32(v49) {
		goto L35
	} else {
		goto L81
	}
L81:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v118&int32(56) == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v123 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v123)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v118&int32(-229433) | int32(32800)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v500 = int32(4)
	v504 = v51 + int32(1)
	goto L12
L85:
	;
	F__ZN3fmt3v126detail18parse_dynamic_specIcEENS1_25parse_dynamic_spec_resultIT_EEPKS4_S7_RiRNS1_7arg_refIS4_EERNS0_13parse_contextIS4_EE(m, v21+int32(8), v51, l1, l2+int32(8), l2+int32(16), l3)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	return int32(0)
L87:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v142&int32(-193) | v145<<(uint(int32(6))%32)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v500 = v133
	v504 = v150
	goto L12
L88:
	;
	if int32(base.Ui32(int32(15872))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L33
	} else {
		goto L89
	}
L89:
	;
	v158 = v51 + int32(1)
	if v158 == l1 {
		goto L32
	} else {
		goto L90
	}
L90:
	;
	F__ZN3fmt3v126detail18parse_dynamic_specIcEENS1_25parse_dynamic_spec_resultIT_EEPKS4_S7_RiRNS1_7arg_refIS4_EERNS0_13parse_contextIS4_EE(m, v21+int32(8), v158, l1, l2+int32(12), l2+int32(24), l3)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164&int32(-769) | v167<<(uint(int32(8))%32)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v500 = int32(6)
	v504 = v173
	goto L12
L92:
	;
	v176 = int32(7)
	if base.Ui32(v176) <= base.Ui32(v56) {
		goto L31
	} else {
		goto L93
	}
L93:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v179 | int32(16384)
	v500 = v176
	v504 = v51 + int32(1)
	goto L12
L94:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v191&int32(-8) | int32(3)
	goto L41
L95:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v206&int32(-8) | int32(4)
	goto L41
L96:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v217&int32(-8) | int32(5)
	goto L41
L97:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v232&int32(-8) | int32(6)
	goto L41
L98:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v247&int32(-8) | int32(1)
	goto L41
L99:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v262&int32(-8) | int32(2)
	goto L41
L100:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v277&int32(-8) | int32(3)
	goto L41
L101:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v292&int32(-8) | int32(4)
	goto L41
L102:
	;
	if int32(base.Ui32(int32(510))>>(uint(l4)%32))&int32(1) == int32(0) {
		goto L21
	} else {
		goto L103
	}
L103:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v305 | int32(7)
	goto L41
L104:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v314&int32(-8) | int32(2)
	goto L41
L105:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v325&int32(-8) | int32(3)
	goto L41
L106:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v341 = v336&int32(-8) | int32(1)
	goto L41
L107:
	;
	v357 = base.I32_wrap_i64(int64(base.Ui64(int64(4203265827220226048))>>(uint(base.I64_extend_i32_u(int32(base.Ui32(v345)>>(uint(int32(2))%32))&int32(62)))%64))) & int32(3)
	v358 = v51 + v357
	v360 = v358 + int32(1)
	if l1-v360 <= int32(0) {
		goto L17
	} else {
		goto L108
	}
L108:
	;
	if v345 == int32(123) {
		goto L16
	} else {
		goto L109
	}
L109:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	switch v367 - int32(60) {
	case 0:
		v374 = int32(8)
		goto L110
	case 1:
		goto L15
	case 2:
		goto L112
	default:
		goto L111
	}
L110:
	;
	if v56 != 0 {
		goto L15
	} else {
		goto L114
	}
L111:
	;
	if v367 != int32(94) {
		goto L15
	} else {
		goto L113
	}
L112:
	;
	v374 = int32(16)
	goto L110
L113:
	;
	v374 = int32(24)
	goto L110
L114:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v382 = v375&int32(-229377) | v357<<(uint(int32(15))%32) + int32(32768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v382
	if v357 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v382&int32(-57) | v374
	v500 = int32(1)
	v504 = v358 + int32(2)
	goto L12
L116:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v387 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 2))) = uint16(v387)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v386)
	goto L115
L117:
	;
	goto L118
L118:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v390)
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))) = uint8(v392)
	if v357 == int32(1) {
		goto L115
	} else {
		goto L119
	}
L119:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v396)
	if v357 == int32(2) {
		goto L115
	} else {
		goto L120
	}
L120:
	;
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 3, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))) = uint8(v400)
	goto L115
L121:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L122:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L123:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L126:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L127:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L129:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L140:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L141:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L142:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L143:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L144:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L145:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L146:
	;
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 1))))
	v51 = v504
	v56 = v500
	v58 = v506
	goto L10
}
