package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN22Json_schema_properties14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v328 int32
	_ = v328
	var v338 int32
	_ = v338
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
	return v338
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8493647)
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
	v29 = int32(0)
	v31 = l0 + int32(32)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v40 = F_my_hash_init2(m, v29, v31, v29, v33, int32(1024), v29, v29, int32(9188), v29, v29)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v338 = v17
	goto L1
L7:
	;
	if v40 != 0 {
		v338 = v17
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v42 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	v45 = F_json_scan_next(m, l3)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v338 = base.B2i32(v328 != int32(0))
	goto L1
L10:
	;
	if v45 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	goto L12
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	if v59 < v44 {
		goto L9
	} else {
		goto L14
	}
L13:
	;
	goto L9
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	if v61 != int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v312 = F_json_scan_next(m, l3)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L5
	} else {
		goto L88
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L17
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v78 = F_json_read_keyname_chr(m, l3)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L19
	}
L18:
	;
	v82 = F_json_read_value(m, l3)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L5
	} else {
		goto L21
	}
L19:
	;
	if v78 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	if v82 != 0 {
		v338 = v17
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v86 = F_alloc_root(m, v84, int32(8))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if v86 == int32(0) {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v91 = v77 - v64
	v94 = F_alloc_root(m, v90, v91+int32(1))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v94
	goto L26
L26:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v99 = F_alloc_root(m, v97, int32(12))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v99 != 0 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L5
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v99
	goto L33
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v99
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v113 == int32(0) {
		goto L15
	} else {
		goto L34
	}
L34:
	;
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v91)), 0, 1))) = uint8(v117)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if (v119^v64)&int32(3) != 0 {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v296 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, v295, l6)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L5
	} else {
		goto L84
	}
L36:
	;
	if v286 != 0 {
		goto L81
	} else {
		goto L82
	}
L37:
	;
	v286 = int32(0)
	v288 = v279
	goto L36
L38:
	;
	v260 = v252
	v261 = v253
	v262 = v254
	goto L75
L39:
	;
	if v242 == int32(0) {
		v279 = v243
		goto L37
	} else {
		goto L74
	}
L40:
	;
	v242 = v91
	v243 = v119
	v244 = v64
	goto L39
L41:
	;
	goto L42
L42:
	;
	v128 = int32(0)
	v129 = base.B2i32(v91 != v128)
	if v64&int32(3) == v128 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v206 == int32(0) {
		v279 = v204
		goto L37
	} else {
		goto L65
	}
L44:
	;
	v203 = v91
	v204 = v119
	v205 = v64
	v206 = v129
	goto L43
L45:
	;
	goto L46
L46:
	;
	if v91 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v203 = v91
	v204 = v119
	v205 = v64
	v206 = v129
	goto L43
L48:
	;
	goto L49
L49:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v136)
	if v136 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v286 = v91
	v288 = v119
	goto L36
L51:
	;
	goto L52
L52:
	;
	v140 = int32(1)
	v141 = v119 + v140
	v143 = v91 - v140
	v144 = int32(0)
	v147 = v64 + v140
	if v147&int32(3) == v144 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v203 = v143
	v204 = v141
	v205 = v147
	v206 = base.B2i32(v143 != v144)
	goto L43
L54:
	;
	if v143 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v154)
	if v154 == int32(0) {
		v286 = v143
		v288 = v141
		goto L36
	} else {
		goto L56
	}
L56:
	;
	v158 = int32(2)
	v159 = v119 + v158
	v161 = v91 - v158
	v162 = int32(0)
	v165 = v64 + v158
	if v165&int32(3) == v162 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v203 = v161
	v204 = v159
	v205 = v165
	v206 = base.B2i32(v161 != v162)
	goto L43
L58:
	;
	if v161 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))) = uint8(v172)
	if v172 == int32(0) {
		v286 = v161
		v288 = v159
		goto L36
	} else {
		goto L60
	}
L60:
	;
	v176 = int32(3)
	v177 = v119 + v176
	v179 = v91 - v176
	v180 = int32(0)
	v183 = v64 + v176
	if v183&v176 == v180 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v203 = v179
	v204 = v177
	v205 = v183
	v206 = base.B2i32(v179 != v180)
	goto L43
L62:
	;
	if v179 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v190)
	if v190 == int32(0) {
		v286 = v179
		v288 = v177
		goto L36
	} else {
		goto L64
	}
L64:
	;
	v194 = int32(4)
	v199 = v91 - v194
	v203 = v199
	v204 = v119 + v194
	v205 = v64 + v194
	v206 = base.B2i32(v199 != int32(0))
	goto L43
L65:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v210 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v286 = v203
	v288 = v204
	goto L36
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(v203) < base.Ui32(int32(4)) {
		v242 = v203
		v243 = v204
		v244 = v205
		goto L39
	} else {
		goto L69
	}
L69:
	;
	v217 = v203
	v218 = v204
	v219 = v205
	goto L70
L70:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v227 = int32(-2139062144)
	if (int32(16843008)-v224|v224)&v227 != v227 {
		v252 = v217
		v253 = v218
		v254 = v219
		goto L38
	} else {
		goto L72
	}
L71:
	;
	v242 = v237
	v243 = v233
	v244 = v235
	goto L39
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v224
	v232 = int32(4)
	v233 = v218 + v232
	v235 = v219 + v232
	v237 = v217 - v232
	if base.Ui32(int32(3)) < base.Ui32(v237) {
		v217 = v237
		v218 = v233
		v219 = v235
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v252 = v242
	v253 = v243
	v254 = v244
	goto L38
L75:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))) = uint8(v266)
	if v266 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v279 = v271
	goto L37
L77:
	;
	v286 = v260
	v288 = v261
	goto L36
L78:
	;
	goto L79
L79:
	;
	v270 = int32(1)
	v271 = v261 + v270
	v275 = v260 - v270
	if v275 != 0 {
		v260 = v275
		v261 = v271
		v262 = v262 + v270
		goto L75
	} else {
		goto L80
	}
L80:
	;
	goto L76
L81:
	;
	base.MemoryFill(m, v288, int32(0), v286)
	goto L83
L82:
	;
	goto L83
L83:
	;
	goto L35
L84:
	;
	if v296 != 0 {
		v338 = v17
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v298 = F_my_hash_insert(m, v31, v86)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L5
	} else {
		goto L86
	}
L86:
	;
	if v298 != 0 {
		v338 = v17
		goto L1
	} else {
		goto L87
	}
L87:
	;
	goto L15
L88:
	;
	if v312 == int32(0) {
		goto L12
	} else {
		goto L89
	}
L89:
	;
	goto L13
}
func F__ZN22Json_table_nested_path16init_json_engineEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v2 = m.G1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(372))), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
	v7 = int32(0)
	F_mem_root_dynamic_array_init(m, v6, v7, l0+int32(164), int32(4), v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
		v19 = int32(0)
		F_mem_root_dynamic_array_init(m, v18, v19, l0+int32(232), int32(20), v19)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v26 = m.G1
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
			v31 = int32(0)
			F_mem_root_dynamic_array_init(m, v30, v31, l0+int32(28), int32(20), v31)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return
			} else {
				return
			}
		}
	}
}
