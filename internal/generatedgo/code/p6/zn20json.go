package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Json_schema_contains14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v13 != v12 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8477439)
		F_my_error(m, int32(4193), int32(0), v10)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v28 = v12
			m.G0 = v10 + int32(16)
			return v28
		}
	} else {
		v26 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, l0+int32(32), l6)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = v26
			m.G0 = v10 + int32(16)
			return v28
		}
	}
}
func F__ZN20Json_schema_contains14set_dependentsEP19Json_schema_keywordS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l1
	return
}
func F__ZN20Json_schema_required8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v353 int64
	_ = v353
	var v355 int32
	_ = v355
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(192)
	m.G0 = v9
	base.MemoryCopy(m, v9+int32(88), l1, int32(104))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v6
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v9 + int32(76)
	if v20 != int32(1) {
		v377 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(192)
	return v377
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4)))
	v27 = int32(1)
	v28 = int32(0)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4)))
	v39 = F_my_hash_init2(m, v28, v9+int32(12), v28, v32, int32(1024), v28, v28, int32(8921), v28, v28)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v39 != 0 {
		v377 = v27
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v45 = F_json_scan_next(m, v9+int32(88))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
	if v333 != int32(18586424) {
		goto L88
	} else {
		goto L89
	}
L7:
	;
	v312 = l0 + int32(32)
	goto L83
L8:
	;
	if v45 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4)))
	if v47 < v26 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L11
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
	if v55 != int32(1) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L7
L13:
	;
	v297 = F_json_scan_next(m, v9+int32(88))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L3
	} else {
		goto L80
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
	goto L15
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
	v68 = F_json_read_keyname_chr(m, v9+int32(88))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L3
	} else {
		goto L17
	}
L16:
	;
	v72 = v65 - v58
	v75 = F___wrap_malloc(m, v72+int32(1))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	if v68 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	if (v75^v58)&int32(3) != 0 {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v72)), 0, 1))) = uint8(v253)
	v257 = F_my_hash_insert(m, v9+int32(12), v75)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L3
	} else {
		goto L69
	}
L21:
	;
	if v243 != 0 {
		goto L66
	} else {
		goto L67
	}
L22:
	;
	v243 = int32(0)
	v245 = v236
	goto L21
L23:
	;
	v217 = v209
	v218 = v210
	v219 = v211
	goto L60
L24:
	;
	if v199 == int32(0) {
		v236 = v200
		goto L22
	} else {
		goto L59
	}
L25:
	;
	v199 = v72
	v200 = v75
	v201 = v58
	goto L24
L26:
	;
	goto L27
L27:
	;
	v85 = int32(0)
	v86 = base.B2i32(v72 != v85)
	if v58&int32(3) == v85 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v163 == int32(0) {
		v236 = v161
		goto L22
	} else {
		goto L50
	}
L29:
	;
	v160 = v72
	v161 = v75
	v162 = v58
	v163 = v86
	goto L28
L30:
	;
	goto L31
L31:
	;
	if v72 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v160 = v72
	v161 = v75
	v162 = v58
	v163 = v86
	goto L28
L33:
	;
	goto L34
L34:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v93)
	if v93 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v243 = v72
	v245 = v75
	goto L21
L36:
	;
	goto L37
L37:
	;
	v97 = int32(1)
	v98 = v75 + v97
	v100 = v72 - v97
	v101 = int32(0)
	v104 = v58 + v97
	if v104&int32(3) == v101 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v160 = v100
	v161 = v98
	v162 = v104
	v163 = base.B2i32(v100 != v101)
	goto L28
L39:
	;
	if v100 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v111)
	if v111 == int32(0) {
		v243 = v100
		v245 = v98
		goto L21
	} else {
		goto L41
	}
L41:
	;
	v115 = int32(2)
	v116 = v75 + v115
	v118 = v72 - v115
	v119 = int32(0)
	v122 = v58 + v115
	if v122&int32(3) == v119 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v160 = v118
	v161 = v116
	v162 = v122
	v163 = base.B2i32(v118 != v119)
	goto L28
L43:
	;
	if v118 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v129)
	if v129 == int32(0) {
		v243 = v118
		v245 = v116
		goto L21
	} else {
		goto L45
	}
L45:
	;
	v133 = int32(3)
	v134 = v75 + v133
	v136 = v72 - v133
	v137 = int32(0)
	v140 = v58 + v133
	if v140&v133 == v137 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v160 = v136
	v161 = v134
	v162 = v140
	v163 = base.B2i32(v136 != v137)
	goto L28
L47:
	;
	if v136 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v147)
	if v147 == int32(0) {
		v243 = v136
		v245 = v134
		goto L21
	} else {
		goto L49
	}
L49:
	;
	v151 = int32(4)
	v156 = v72 - v151
	v160 = v156
	v161 = v75 + v151
	v162 = v58 + v151
	v163 = base.B2i32(v156 != int32(0))
	goto L28
L50:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	if v167 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v243 = v160
	v245 = v161
	goto L21
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(v160) < base.Ui32(int32(4)) {
		v199 = v160
		v200 = v161
		v201 = v162
		goto L24
	} else {
		goto L54
	}
L54:
	;
	v174 = v160
	v175 = v161
	v176 = v162
	goto L55
L55:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v184 = int32(-2139062144)
	if (int32(16843008)-v181|v181)&v184 != v184 {
		v209 = v174
		v210 = v175
		v211 = v176
		goto L23
	} else {
		goto L57
	}
L56:
	;
	v199 = v194
	v200 = v190
	v201 = v192
	goto L24
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v181
	v189 = int32(4)
	v190 = v175 + v189
	v192 = v176 + v189
	v194 = v174 - v189
	if base.Ui32(int32(3)) < base.Ui32(v194) {
		v174 = v194
		v175 = v190
		v176 = v192
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v209 = v199
	v210 = v200
	v211 = v201
	goto L23
L60:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))) = uint8(v223)
	if v223 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v236 = v228
	goto L22
L62:
	;
	v243 = v217
	v245 = v218
	goto L21
L63:
	;
	goto L64
L64:
	;
	v227 = int32(1)
	v228 = v218 + v227
	v232 = v217 - v227
	if v232 != 0 {
		v217 = v232
		v218 = v228
		v219 = v219 + v227
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	base.MemoryFill(m, v245, int32(0), v243)
	goto L68
L67:
	;
	goto L68
L68:
	;
	goto L20
L69:
	;
	if v257 != 0 {
		v331 = v27
		goto L6
	} else {
		goto L70
	}
L70:
	;
	goto L71
L71:
	;
	v259 = m.G1
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
	goto L74
L72:
	;
	if v264 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L3
	} else {
		goto L76
	}
L74:
	;
	v264 = F_thd_alloc(m, v262, int32(8))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	goto L72
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L77:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = int32(0)
	goto L13
L78:
	;
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = int32(18586424)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = v264
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v285 + int32(1)
	goto L13
L80:
	;
	if v297 != 0 {
		goto L7
	} else {
		goto L81
	}
L81:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4)))
	if v26 <= v299 {
		goto L11
	} else {
		goto L82
	}
L82:
	;
	goto L12
L83:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	v317 = int32(0)
	v318 = base.B2i32(v316 != v317)
	if v316 == v317 {
		v331 = v318
		goto L6
	} else {
		goto L85
	}
L84:
	;
	v331 = v318
	goto L6
L85:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 4)))
	v325 = F_my_hash_search(m, v9+int32(12), v323, v324)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L3
	} else {
		goto L86
	}
L86:
	;
	if v325 != 0 {
		v312 = v315
		goto L83
	} else {
		goto L87
	}
L87:
	;
	goto L84
L88:
	;
	v337 = v333
	goto L91
L89:
	;
	goto L90
L90:
	;
	F_my_hash_free(m, v9+int32(12))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L3
	} else {
		goto L100
	}
L91:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
	if v342 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v9 + int32(76)
	goto L90
L93:
	;
	if v342 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	goto L95
L95:
	;
	goto L92
L96:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	v337 = v355
	goto L91
L97:
	;
	F_dlfree(m, v342)
	mBase = m.M
	goto L96
L98:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v346 == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v350 = F_malloc_usable_size(m, v342)
	mBase = m.M
	v353 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v350))
	goto L97
L100:
	;
	v377 = v331
	goto L1
}
