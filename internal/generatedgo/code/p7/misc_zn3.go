package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN31Item_func_regexp_replace_oracle7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb(m, l0, l1, int32(1))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN31Suppress_warnings_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	return base.B2i32(v8 == int32(1))
}
func F__ZN32Create_func_json_object_to_array12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50, v50__h uint64
	_, _ = v50, v50__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v5 + int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(256))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v4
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
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			v22 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v22
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v22)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v21 + int32(88)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v40 = v38 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v40)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v43 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 2))) = uint16(v43)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16731528)
			v50, v50__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(132), v50, v50__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 2))) = uint16(v24)
		} else {
		}
		return v11
	}
}
func F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v153 int64
	_ = v153
	var v161 int64
	_ = v161
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int64
	_ = v250
	var v252 int64
	_ = v252
	var v255 int64
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int64
	_ = v269
	var v271 int64
	_ = v271
	var v274 int64
	_ = v274
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int64
	_ = v290
	var v292 int64
	_ = v292
	var v295 int64
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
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
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int64
	_ = v425
	var v426 int64
	_ = v426
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v446 int32
	_ = v446
	var v476 int32
	_ = v476
	v5 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	if v20&int32(32) == v5 {
		v203 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(16)
	if v203 != 0 {
		goto L33
	} else {
		goto L34
	}
L2:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	if v25&int64(4294967296) != int64(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v183
	F_my_error(m, int32(4123), int32(0), v18)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L24
	} else {
		goto L32
	}
L4:
	;
	v161 = v25
	v171 = int32(0)
	goto L6
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if base.B2i32(v171 == int32(0))&base.B2i32(v161&int64(2147483648) == int64(0)) != 0 {
		v203 = v5
		goto L1
	} else {
		goto L30
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v35 = v33 - v34
	if v25&int64(1) == int64(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v147 = v5
	goto L9
L9:
	;
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	v161 = v153
	v171 = base.B2i32(v147 != int32(0))
	goto L6
L10:
	;
	v42 = v35
	goto L12
L11:
	;
	v42 = v35 - int32(2)
	goto L12
L12:
	;
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v43 = v42
	goto L15
L14:
	;
	v43 = v33
	goto L15
L15:
	;
	v51 = v32
	v53 = v5
	v56 = v5
	v58 = v31
	goto L16
L16:
	;
	v59 = int32(0)
	if base.Ui32(v56) < base.Ui32(v43) {
		v119 = v59
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v131 == int32(2) {
		goto L3
	} else {
		goto L29
	}
L18:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 71, 1))))
	v131 = v53 + base.B2i32(v123&int32(32) == int32(0))&(v119^int32(-1))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v135 != 0 {
		v51 = v135
		v53 = v131
		v56 = v56 + int32(1)
		v58 = v134
		goto L16
	} else {
		goto L28
	}
L19:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 60, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v61) {
		v119 = v59
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v65 == v51 {
		v119 = v59
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v75 = v65
	v77 = v64
	goto L22
L22:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 40, 8)))
	v85 = int64(32)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 8)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v83), base.I32_wrap_i64(int64(base.Ui64(v83)>>(uint(v85)%64))), base.I32_wrap_i64(v88), base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(v85)%64))), int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v119 = v102
	goto L18
L24:
	;
	return int32(0)
L25:
	;
	v102 = base.B2i32(v97 == int32(0))
	if v97 == int32(0) {
		v119 = v102
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	if v106 != v51 {
		v75 = v106
		v77 = v105
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	goto L17
L29:
	;
	v147 = v131
	goto L9
L30:
	;
	v181 = F__ZNK15Vers_parse_info16check_sys_fieldsERK15Lex_ident_tableRK12Lex_ident_dbP10Alter_info(m, l0+int32(216), l2, l3, l1)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L24
	} else {
		goto L31
	}
L31:
	;
	v203 = v181
	goto L1
L32:
	;
	v203 = int32(1)
	goto L1
L33:
	;
	v476 = int32(1)
	goto L35
L34:
	;
	v209 = int32(0)
	v212 = m.G0
	v214 = v212 - int32(128)
	m.G0 = v214
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v216 == v209 {
		v446 = v209
		goto L36
	} else {
		goto L37
	}
L35:
	;
	return v476
L36:
	;
	m.G0 = v214 + int32(128)
	v476 = v446
	goto L35
L37:
	;
	v219 = int32(1)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v220&v219 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v224 = int32(0)
	F_my_error(m, int32(4152), v224, v224)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L24
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v231 = l1 - int32(-64)
	v232 = v209
	v236 = v209
	goto L44
L41:
	;
	v446 = v219
	goto L36
L42:
	;
	v446 = int32(1)
	goto L36
L43:
	;
	if v232 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L44:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	if v246 == int32(0) {
		goto L43
	} else {
		goto L46
	}
L45:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 112, 4))) = v306
	F_my_error(m, int32(1060), int32(0), v214+int32(112))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L24
	} else {
		goto L58
	}
L46:
	;
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 8)))
	v252 = int64(32)
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 40, 8)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v250), base.I32_wrap_i64(int64(base.Ui64(v250)>>(uint(v252)%64))), base.I32_wrap_i64(v255), base.I32_wrap_i64(int64(base.Ui64(v255)>>(uint(v252)%64))), int32(0))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L24
	} else {
		goto L48
	}
L47:
	;
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 8)))
	v292 = int64(32)
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 40, 8)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v290), base.I32_wrap_i64(int64(base.Ui64(v290)>>(uint(v292)%64))), base.I32_wrap_i64(v295), base.I32_wrap_i64(int64(base.Ui64(v295)>>(uint(v292)%64))), int32(0))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L24
	} else {
		goto L56
	}
L48:
	;
	if v264 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v286 = v246
	v288 = v236
	goto L47
L50:
	;
	goto L51
L51:
	;
	v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 8)))
	v271 = int64(32)
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 40, 8)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4)))
	v283 = m.T0[v282].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v269), base.I32_wrap_i64(int64(base.Ui64(v269)>>(uint(v271)%64))), base.I32_wrap_i64(v274), base.I32_wrap_i64(int64(base.Ui64(v274)>>(uint(v271)%64))), int32(0))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L24
	} else {
		goto L52
	}
L52:
	;
	if v283 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v285 = v236
	goto L55
L54:
	;
	v285 = v246
	goto L55
L55:
	;
	v286 = v232
	v288 = v285
	goto L47
L56:
	;
	if v304 != 0 {
		v231 = v245
		v232 = v286
		v236 = v288
		goto L44
	} else {
		goto L57
	}
L57:
	;
	goto L45
L58:
	;
	goto L42
L59:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v316
	F_my_error(m, int32(1054), int32(0), v214)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L24
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 64, 4)))
	v327 = m.T0[v326].(func(*base.Module, int32) int32)(m, v324)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L24
	} else {
		goto L64
	}
L62:
	;
	goto L42
L63:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 96, 4)))
	if v349 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L64:
	;
	if v327 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 64, 4)))
	v335 = m.T0[v334].(func(*base.Module, int32) int32)(m, v332)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L24
	} else {
		goto L66
	}
L66:
	;
	if v335 == int32(1) {
		goto L63
	} else {
		goto L67
	}
L67:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 96, 4))) = v339
	F_my_error(m, int32(1063), int32(0), v214+int32(96))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L24
	} else {
		goto L68
	}
L68:
	;
	v446 = int32(1)
	goto L36
L69:
	;
	if v236 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L70:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 71, 1))))
	if v352&int32(24) == int32(0) {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 84, 4))) = int32(8739119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 80, 4))) = v357
	F_my_error(m, int32(4155), int32(0), v214+int32(80))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L24
	} else {
		goto L74
	}
L73:
	;
	goto L72
L74:
	;
	goto L42
L75:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 20, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4))) = v369
	F_my_error(m, int32(1054), int32(0), v214+int32(16))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L24
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 64, 4)))
	v382 = m.T0[v381].(func(*base.Module, int32) int32)(m, v379)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L24
	} else {
		goto L80
	}
L78:
	;
	goto L42
L79:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 96, 4)))
	if v404 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L80:
	;
	if v382 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 64, 4)))
	v390 = m.T0[v389].(func(*base.Module, int32) int32)(m, v387)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L24
	} else {
		goto L82
	}
L82:
	;
	if v390 == int32(1) {
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 64, 4))) = v394
	F_my_error(m, int32(1063), int32(0), v214-int32(-64))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L24
	} else {
		goto L84
	}
L84:
	;
	v446 = int32(1)
	goto L36
L85:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	if v422 != v423 {
		goto L91
	} else {
		goto L92
	}
L86:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 71, 1))))
	if v407&int32(24) == int32(0) {
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 52, 4))) = int32(8739119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 48, 4))) = v412
	F_my_error(m, int32(4155), int32(0), v214+int32(48))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L24
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	goto L42
L91:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 32, 4))) = v429
	F_my_error(m, int32(4153), int32(0), v214+int32(32))
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L24
	} else {
		goto L94
	}
L92:
	;
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 8)))
	v426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16, 8)))
	if v425 != v426 {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v446 = int32(0)
	goto L36
L94:
	;
	goto L42
}
func F__ZN35Frame_unbounded_following_set_count14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	v5 = l0 + int32(24)
	v6 = F__ZN17Table_read_cursor5fetchEv(m, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	return
L3:
	;
	if v6 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v10 = int64(0)
	goto L5
L5:
	;
	v13 = v10 + int64(1)
	v14 = F__ZN21Partition_read_cursor4nextEv(m, v5)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = v18
	goto L9
L7:
	;
	if v14 == int32(0) {
		v10 = v13
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 924, 4)))
	m.T0[v26].(func(*base.Module, int32, int64))(m, v22, v13)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v21 = v29
	goto L9
}
func F__ZN35my_var_sp_assoc_array_element_field3setEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(128)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v7 + int32(42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 8))) = int64(343597383680)
	v23 = int32(18763328)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763328, 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 764, 4)))
	m.T0[v32].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v7+int32(12), v23, l1, l0+int32(16), l0+int32(32), v7+int32(20))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		v51 = int32(m.ExcTag)
		v52 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
		if v55 == int32(1) {
			v58 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v58)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
			F_my_free(m, v60)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				m.ExcPending = 0
				m.G0 = v7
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
				{
					m.ExcTag = uint32(v51)
					m.ExcVals[0] = uint64(v52)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v51)
				m.ExcVals[0] = uint64(v52)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		if v36 == int32(0) {
			v75 = int32(1)
			v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
			if v76 == int32(1) {
				v79 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v79)
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				F_my_free(m, v81)
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(128)
					return v75
				}
			} else {
				m.G0 = v7 + int32(128)
				return v75
			}
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
			v40 = F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m, l0, v39)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
				if v55 == int32(1) {
					v58 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v58)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
					F_my_free(m, v60)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						m.ExcPending = 0
						m.G0 = v7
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
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v49 = F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item(m, v40, l1, v42, v7+int32(12), l0+int32(36), v7+int32(124))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
					if v55 == int32(1) {
						v58 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v58)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
						F_my_free(m, v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							m.ExcPending = 0
							m.G0 = v7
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
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v75 = base.B2i32(v49 != int32(0))
					v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
					if v76 == int32(1) {
						v79 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v79)
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
						F_my_free(m, v81)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(128)
							return v75
						}
					} else {
						m.G0 = v7 + int32(128)
						return v75
					}
				}
			}
		}
	}
}
func F__ZN37Item_bool_func_args_geometry_geometryD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16484296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16483396)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v26 == int32(1) {
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v26 == int32(1) {
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v29)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
func F__ZN39Item_datetime_literal_for_invalid_dates8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v5 == int32(-2) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-2)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v10
		base.Simd_p_fx118(m, l0, l2)
	}
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v20)
	return v20
}
func F__ZN3LEX11create_unitEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v5 != 0 {
		v12 = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12 + int32(12)
		v20 = l1
		for {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v12
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 1))))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 1))))
			v24 = v22 | v23
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 1))) = uint8(v24)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if v26 != 0 {
				v20 = v26
				continue
			} else {
				break
			}
			break
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v27 != 0 {
			v28 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1440, 4))) = v28
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			if v32 != 0 {
				v36 = v32
				for {
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 41, 1))))
					if v37&int32(1) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1440, 4))) = v36
					} else {
					}
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					if v41 != 0 {
						v36 = v41
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v47 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v12, v46)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					v54 = v28
				} else {
					v54 = v12
				}
				return v54
			}
		} else {
			v54 = v12
			return v54
		}
	} else {
		v6 = F__ZN3LEX10alloc_unitEv(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 != 0 {
				v12 = v6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12 + int32(12)
				v20 = l1
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v12
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 1))))
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 1))))
					v24 = v22 | v23
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 1))) = uint8(v24)
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					if v26 != 0 {
						v20 = v26
						continue
					} else {
						break
					}
					break
				}
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v27 != 0 {
					v28 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1440, 4))) = v28
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					if v32 != 0 {
						v36 = v32
						for {
							v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 41, 1))))
							if v37&int32(1) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1440, 4))) = v36
							} else {
							}
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							if v41 != 0 {
								v36 = v41
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v47 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v12, v46)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v54 = v28
						} else {
							v54 = v12
						}
						return v54
					}
				} else {
					v54 = v12
					return v54
				}
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZN3LEX12stmt_prepareERK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(96)
	v9 = F__ZN3LEX21stmt_prepare_validateEPKc(m, l0, int32(8757791))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4376, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4368, 8))) = v15
		} else {
		}
		return v9
	}
}
func F__ZN3LEX13stmt_grant_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v113 int32
	_ = v113
	v12 = m.G0
	v14 = v12 - int32(544)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(34)
	v18 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v20 = F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t(m, l2, l1, l3, v19, l5)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v113 = v18
			m.G0 = v14 + int32(544)
			return v113
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v24 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 596, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				if v31 < int32(0) {
					v34 = int32(16)
				} else {
					v34 = int32(28)
				}
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v34)), 0, 4)))
				if v36 != 0 {
					v38 = v36
				} else {
					v38 = int32(8953159)
				}
				v39 = F_strlen(m, v38)
				mBase = m.M
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
				v42 = v14 + int32(20)
				v44 = int32(512)
				base.MemoryFill(m, v42, int32(0), v44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 540, 4))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 536, 4))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 532, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(16060348)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 4)))
				v53 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v42, v44, v38, v39, v40)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v27
					F_my_printf_error(m, int32(1064), v51, int32(0), v14)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						v113 = v18
						m.G0 = v14 + int32(544)
						return v113
					}
				}
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v65 = F_alloc_root(m, v63, int32(64))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v65 != 0 {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v74 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v74
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v74)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(16820524)
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4))) = v81
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4))) = v83
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v81 != 0 {
							v88 = v85
						} else {
							v88 = v65 + int32(16)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4))) = v88
						v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 28, 8))) = v90
						v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 33, 8)))
						v94, v94__h = base.Simd_p_v128_load(m, l2, int32(20))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 60, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(16770976)
						base.Simd_p_v128_store(m, v65, int32(36), v94, v94__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 49, 8))) = v92
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v65
					v113 = base.B2i32(v65 == int32(0))
					m.G0 = v14 + int32(544)
					return v113
				}
			}
		}
	}
}
func F__ZN3LEX14stmt_revoke_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v113 int32
	_ = v113
	v12 = m.G0
	v14 = v12 - int32(544)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(44)
	v18 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v21 = F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t(m, l2, l1, l3, v19, int64(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if v21 != 0 {
			v113 = v18
			m.G0 = v14 + int32(544)
			return v113
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v25 != 0 {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 596, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				if v32 < int32(0) {
					v35 = int32(16)
				} else {
					v35 = int32(28)
				}
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v35)), 0, 4)))
				if v37 != 0 {
					v39 = v37
				} else {
					v39 = int32(8953159)
				}
				v40 = F_strlen(m, v39)
				mBase = m.M
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
				v43 = v14 + int32(20)
				v45 = int32(512)
				base.MemoryFill(m, v43, int32(0), v45)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 540, 4))) = v41
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 536, 4))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 532, 4))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(16060348)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 256, 4)))
				v54 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v43, v45, v39, v40, v41)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v28
					F_my_printf_error(m, int32(1064), v52, int32(0), v14)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v113 = v18
						m.G0 = v14 + int32(544)
						return v113
					}
				}
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v66 = F_alloc_root(m, v64, int32(64))
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v66 != 0 {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v75 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v75
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 1))) = uint8(v75)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v74
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(16820524)
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 24, 4))) = v82
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4))) = v84
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v82 != 0 {
							v89 = v86
						} else {
							v89 = v66 + int32(16)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 20, 4))) = v89
						v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 28, 8))) = v91
						v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 33, 8)))
						v95, v95__h = base.Simd_p_v128_load(m, l2, int32(20))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 60, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(16770976)
						base.Simd_p_v128_store(m, v66, int32(36), v95, v95__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 49, 8))) = v93
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v66
					v113 = base.B2i32(v66 == int32(0))
					m.G0 = v14 + int32(544)
					return v113
				}
			}
		}
	}
}
func F__ZN3LEX15add_key_to_listEP25st_mysql_const_lex_stringN3Key7KeytypeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(84))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16782016)
			if l3 != 0 {
				v26 = int32(2)
			} else {
				v26 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v26
			v29 = int32(0)
			base.Simd_p_fx956(m, v13)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = int32(18586424)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 8))) = int64(0)
			v39, v39__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v13, int32(64), v39, v39__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v13 + int32(44)
			base.Simd_p_fx957(m, v13)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v29
		} else {
		}
		v55 = F_alloc_root(m, v11, int32(16))
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v55 != 0 {
				v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v64 = int32(256)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 2))) = uint16(v64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v63
			} else {
			}
			v71 = F_alloc_root(m, v11, int32(8))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v71 == int32(0) {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(18586424)
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v71
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v90
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v92 + int32(1)
				}
				v97 = F_alloc_root(m, v11, int32(8))
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v97 == int32(0) {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = int32(0)
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v13
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(18586424)
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v97
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4))) = v116
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4216, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4216, 4))) = v118 + int32(1)
						return
					}
				}
			}
		}
	}
}
func F__ZN3LEX15is_in_sf_or_trgEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v2 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 76, 4)))
		return base.B2i32(v7 == int32(18561428)) | (base.B2i32(v7 == int32(18561408)) | base.B2i32(v7 == int32(18561420)))
	}
}
func F__ZN3LEX19part_values_currentEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2536, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 252, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(3) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4280, 4)))
		if v15&int32(24594) != 0 {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4392, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v29
			F_my_error(m, int32(4128), int32(0), v8)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v42 = int32(1)
				m.G0 = v8 + int32(16)
				return v42
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
			if v18 == int32(4) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = int32(1)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2536, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 224, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = v11
				v42 = int32(0)
				m.G0 = v8 + int32(16)
				return v42
			} else {
				F__Z15part_type_errorP3THDP14partition_infoPKcS2_(m, l1, int32(0), int32(8777533), v10)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v42 = int32(1)
					m.G0 = v8 + int32(16)
					return v42
				}
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
		if v18 == int32(4) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = int32(1)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2536, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 224, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = v11
			v42 = int32(0)
			m.G0 = v8 + int32(16)
			return v42
		} else {
			F__Z15part_type_errorP3THDP14partition_infoPKcS2_(m, l1, int32(0), int32(8777533), v10)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v42 = int32(1)
				m.G0 = v8 + int32(16)
				return v42
			}
		}
	}
}
func F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v13 == int32(0) {
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633760, 0, 4)))
		if l2 != v17 {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v20 | int32(64)
		}
	}
	if l4 == int32(0) {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
		v46 = F_alloc_root(m, v44, int32(32))
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v54 = int32(1)
			if v46 == int32(0) {
				v91 = v54
				m.G0 = v11 + int32(16)
				return v91
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v58 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v46, v57, l1, l2, l3, l4)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return int32(0)
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
					v63 = F_alloc_root(m, v61, int32(8))
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v11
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
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(0)
							v91 = v54
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(18586424)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v63
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4))) = v82
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4))) = v84 + int32(1)
							v91 = int32(0)
						}
						m.G0 = v11 + int32(16)
						return v91
					}
				}
			}
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l4)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v29 != 0 {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
				v46 = F_alloc_root(m, v44, int32(32))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v54 = int32(1)
					if v46 == int32(0) {
						v91 = v54
						m.G0 = v11 + int32(16)
						return v91
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v58 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v46, v57, l1, l2, l3, l4)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
							v63 = F_alloc_root(m, v61, int32(8))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v11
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
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(0)
									v91 = v54
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(18586424)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v63
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4))) = v82
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4))) = v84 + int32(1)
									v91 = int32(0)
								}
								m.G0 = v11 + int32(16)
								return v91
							}
						}
					}
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 120, 4)))
				if v33 == int32(0) {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
					v46 = F_alloc_root(m, v44, int32(32))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v54 = int32(1)
						if v46 == int32(0) {
							v91 = v54
							m.G0 = v11 + int32(16)
							return v91
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
							v58 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v46, v57, l1, l2, l3, l4)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
								v63 = F_alloc_root(m, v61, int32(8))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									m.ExcPending = 0
									m.G0 = v11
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
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(0)
										v91 = v54
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(18586424)
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v63
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4))) = v82
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4))) = v84 + int32(1)
										v91 = int32(0)
									}
									m.G0 = v11 + int32(16)
									return v91
								}
							}
						}
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v36
					F_my_error(m, int32(1232), int32(0), v11)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v91 = int32(1)
						m.G0 = v11 + int32(16)
						return v91
					}
				}
			}
		}
	}
}
func F__ZN3LEX19set_trigger_new_rowEPK25st_mysql_const_lex_stringP4ItemRS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v150 int64
	_ = v150
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v185, v185__h uint64
	_, _ = v185, v185__h
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v223 int64
	_ = v223
	var v249 int32
	_ = v249
	var v255 int64
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	v8, v8__h = 0x0, 0x0
	v10 = m.G0
	if l2 != 0 {
		v49 = l2
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
		v54 = F_alloc_root(m, v52, int32(224))
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v54 == int32(0) {
				return int32(1)
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
				v69 = int32(16786520)
				v72 = int32(0)
				v73, v73__h = 0x0, 0x0
				v74 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v74
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10, 1))) = uint8(v72)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 2))) = uint16(v72)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v72
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16260496)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4))) = v74
				base.Simd_p_v128_store(m, v54, int32(32), v73, v73__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 48, 2))) = uint16(v72)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 8))) = int64(-72057594037927932)
				v97 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 76, 1))) = uint8(v97)
				if v83&int32(4096) != 0 {
					v103 = int32(223)
				} else {
					v103 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4))) = v103
				v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 60, 8))) = v106
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 52, 8))) = v106
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4))) = v109
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4))) = v54
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 48, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2320, 4)))
				if v113 == int32(0) {
				} else {
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 560, 4)))
					v117 = int32(1)
					if base.Ui32(v117) < base.Ui32(v116-v117) {
					} else {
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 512, 4))) = v121 + int32(1)
					}
				}
				v125 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 80, 4))) = v125
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16261360)
				v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 2))))
				v131 = v129 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 2))) = uint16(v131)
				v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 84, 8))) = v133
				v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 92, 8))) = v135
				v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 108, 4))) = v68
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 100, 8))) = v137
				v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 112, 8))) = v140
				v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 120, 8))) = v142
				v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 144, 4))) = int32(131071)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 136, 8))) = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 128, 8))) = v144
				v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4))) = v125
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 148, 4))) = int32(16266812)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16265924)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 52, 8))) = v150
				base.Simd_p_v128_store(m, v54, int32(152), v73, v73__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 1))) = uint8(v125)
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 48, 4)))
				v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2320, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = int32(2)
				if v163 == v125 {
				} else {
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 560, 4)))
					if v168 == int32(1) {
					} else {
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 528, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 528, 4))) = v171 + int32(1)
					}
				}
				v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 70, 2))))
				v177 = v175 | int32(4)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 70, 2))) = uint16(v177)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4))) = int32(16302036)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 148, 4))) = int32(16301996)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16301100)
				v185, v185__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v54, int32(180), v185, v185__h)
				v188 = int64(4)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 216, 8))) = v188
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 208, 8))) = v188
				v192 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 200, 1))) = uint8(v192)
				v194 = int32(65535)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 198, 2))) = uint16(v194)
				v196 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 196, 1))) = uint8(v196)
				v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4)))
				v202 = F_alloc_root(m, v200, int32(124))
				mBase = m.M
				v203 = m.ExcPending
				if v203 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v209 = m.ExcPending
					if v209 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v202 != 0 {
						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2352, 4)))
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
						v213 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 32, 4))) = v213
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 28, 4))) = v212
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 24, 4))) = v211
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 20, 4))) = v213
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 2))) = uint16(v213)
						v221 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4))) = v221
						v223 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 8))) = v223
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 52, 1))) = uint8(v221)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 44, 8))) = v223
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 40, 1))) = uint8(v221)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 36, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = int32(17031480)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4057, 1))) = uint8(v221)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 56, 4))) = int32(18521900)
						base.Simd_p_v128_store(m, v202, int32(60), v8, v8__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 76, 2))) = uint16(v213)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 92, 4))) = v213
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 88, 4))) = v202 + int32(84)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 80, 8))) = v223
						v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 104, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 100, 4))) = v54
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = int32(17032500)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 96, 4))) = v249
						v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 108, 8))) = v255
						v257 = m.G1
						v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(372))), 0, 4)))
						v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 20, 4)))
						v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 128, 4)))
						v263 = F_strdup_root(m, v261, v262)
						mBase = m.M
						v264 = m.ExcPending
						if v264 != 0 {
							v265 = int32(m.ExcTag)
							v266 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v269 = F__ZN12sp_lex_instrD2Ev(m, v202)
							mBase = m.M
							v270 = m.ExcPending
							if v270 != 0 {
							} else {
								{
									m.ExcTag = uint32(v265)
									m.ExcVals[0] = uint64(v266)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 132, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 120, 4))) = v272
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 116, 4))) = v263
							v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2504, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2504, 4))) = v276 + int32(1)
							v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = v54
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2512, 4))) = v54 + int32(184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 184, 4))) = int32(0)
							v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v288 = F__ZN7sp_head9add_instrEP8sp_instr(m, v287, v202)
							mBase = m.M
							v289 = m.ExcPending
							if v289 != 0 {
								return int32(0)
							} else {
								v295 = base.B2i32(v288 != int32(0))
								return v295
							}
						}
					} else {
						v295 = v196
						return v295
					}
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
		v14 = F_alloc_root(m, v12, int32(84))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v14 == int32(0) {
				v49 = int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v28 = F__ZN4ItemC2EP3THD(m, v14, v27)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(16281048)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(16280172)
				v33 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))) = uint8(v33)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 4))) = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 52, 4))) = int32(8761110)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 8))) = int64(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(18521900)
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 2))))
				v47 = v45 | v33
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 2))) = uint16(v47)
				v49 = v28
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
			v54 = F_alloc_root(m, v52, int32(224))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v54 == int32(0) {
					return int32(1)
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
					v69 = int32(16786520)
					v72 = int32(0)
					v73, v73__h = 0x0, 0x0
					v74 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v74
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10, 1))) = uint8(v72)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 2))) = uint16(v72)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v72
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16260496)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4))) = v74
					base.Simd_p_v128_store(m, v54, int32(32), v73, v73__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 48, 2))) = uint16(v72)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 8))) = int64(-72057594037927932)
					v97 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 76, 1))) = uint8(v97)
					if v83&int32(4096) != 0 {
						v103 = int32(223)
					} else {
						v103 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4))) = v103
					v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 60, 8))) = v106
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 52, 8))) = v106
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4))) = v109
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4))) = v54
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 48, 4)))
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2320, 4)))
					if v113 == int32(0) {
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 560, 4)))
						v117 = int32(1)
						if base.Ui32(v117) < base.Ui32(v116-v117) {
						} else {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 512, 4))) = v121 + int32(1)
						}
					}
					v125 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 80, 4))) = v125
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16261360)
					v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 2))))
					v131 = v129 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 2))) = uint16(v131)
					v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 84, 8))) = v133
					v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 92, 8))) = v135
					v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 108, 4))) = v68
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 100, 8))) = v137
					v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 112, 8))) = v140
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 120, 8))) = v142
					v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 144, 4))) = int32(131071)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 136, 8))) = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 128, 8))) = v144
					v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4))) = v125
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 148, 4))) = int32(16266812)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16265924)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 52, 8))) = v150
					base.Simd_p_v128_store(m, v54, int32(152), v73, v73__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 1))) = uint8(v125)
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 48, 4)))
					v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2320, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = int32(2)
					if v163 == v125 {
					} else {
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 560, 4)))
						if v168 == int32(1) {
						} else {
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 528, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 528, 4))) = v171 + int32(1)
						}
					}
					v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 70, 2))))
					v177 = v175 | int32(4)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 70, 2))) = uint16(v177)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4))) = int32(16302036)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 148, 4))) = int32(16301996)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16301100)
					v185, v185__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v54, int32(180), v185, v185__h)
					v188 = int64(4)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 216, 8))) = v188
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 208, 8))) = v188
					v192 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 200, 1))) = uint8(v192)
					v194 = int32(65535)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 198, 2))) = uint16(v194)
					v196 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 196, 1))) = uint8(v196)
					v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4)))
					v202 = F_alloc_root(m, v200, int32(124))
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v209 = m.ExcPending
						if v209 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v202 != 0 {
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2352, 4)))
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
							v213 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 32, 4))) = v213
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 28, 4))) = v212
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 24, 4))) = v211
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 20, 4))) = v213
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 2))) = uint16(v213)
							v221 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4))) = v221
							v223 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 8))) = v223
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 52, 1))) = uint8(v221)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 44, 8))) = v223
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 40, 1))) = uint8(v221)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 36, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = int32(17031480)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4057, 1))) = uint8(v221)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 56, 4))) = int32(18521900)
							base.Simd_p_v128_store(m, v202, int32(60), v8, v8__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 76, 2))) = uint16(v213)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 92, 4))) = v213
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 88, 4))) = v202 + int32(84)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 80, 8))) = v223
							v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 104, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 100, 4))) = v54
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = int32(17032500)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 96, 4))) = v249
							v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 108, 8))) = v255
							v257 = m.G1
							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(372))), 0, 4)))
							v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 20, 4)))
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 128, 4)))
							v263 = F_strdup_root(m, v261, v262)
							mBase = m.M
							v264 = m.ExcPending
							if v264 != 0 {
								v265 = int32(m.ExcTag)
								v266 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v269 = F__ZN12sp_lex_instrD2Ev(m, v202)
								mBase = m.M
								v270 = m.ExcPending
								if v270 != 0 {
								} else {
									{
										m.ExcTag = uint32(v265)
										m.ExcVals[0] = uint64(v266)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 132, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 120, 4))) = v272
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 116, 4))) = v263
								v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
								v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2504, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2504, 4))) = v276 + int32(1)
								v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = v54
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2512, 4))) = v54 + int32(184)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 184, 4))) = int32(0)
								v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
								v288 = F__ZN7sp_head9add_instrEP8sp_instr(m, v287, v202)
								mBase = m.M
								v289 = m.ExcPending
								if v289 != 0 {
									return int32(0)
								} else {
									v295 = base.B2i32(v288 != int32(0))
									return v295
								}
							}
						} else {
							v295 = v196
							return v295
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v5 = F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(0) {
			return int32(1)
		} else {
			v13 = F__ZN3LEX20call_statement_startEP3THDP7sp_name(m, l0, l1, v5)
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				return v13
			}
		}
	}
}
func F__ZN3LEX21parse_optimizer_hintsERK14Lex_comment_st(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int64
	_ = v276
	var v296 int32
	_ = v296
	var v405 int32
	_ = v405
	var v407 int64
	_ = v407
	var v409 int32
	_ = v409
	var v411 int64
	_ = v411
	var v413 int64
	_ = v413
	var v416, v416__h uint64
	_, _ = v416, v416__h
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int64
	_ = v432
	var v434 int32
	_ = v434
	var v436 int64
	_ = v436
	var v438 int32
	_ = v438
	var v440 int64
	_ = v440
	var v442 int32
	_ = v442
	var v443, v443__h uint64
	_, _ = v443, v443__h
	var v446 int64
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int64
	_ = v472
	var v474 int32
	_ = v474
	var v475, v475__h uint64
	_, _ = v475, v475__h
	var v478 int32
	_ = v478
	var v479, v479__h uint64
	_, _ = v479, v479__h
	var v482 int32
	_ = v482
	var v483, v483__h uint64
	_, _ = v483, v483__h
	var v486 int32
	_ = v486
	var v487, v487__h uint64
	_, _ = v487, v487__h
	var v490 int32
	_ = v490
	var v491, v491__h uint64
	_, _ = v491, v491__h
	var v494 int32
	_ = v494
	var v495, v495__h uint64
	_, _ = v495, v495__h
	var v498 int64
	_ = v498
	var v500 int32
	_ = v500
	var v502 int64
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507, v507__h uint64
	_, _ = v507, v507__h
	var v510 int64
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int64
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v546 int64
	_ = v546
	var v548 int32
	_ = v548
	var v550 int64
	_ = v550
	var v552 int64
	_ = v552
	var v554 int32
	_ = v554
	var v555, v555__h uint64
	_, _ = v555, v555__h
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v569 int64
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v819 int32
	_ = v819
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int64
	_ = v836
	var v837 int32
	_ = v837
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v846 int64
	_ = v846
	var v856 int32
	_ = v856
	var v863 int32
	_ = v863
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v930 int32
	_ = v930
	var v937 int32
	_ = v937
	var v943, v943__h uint64
	_, _ = v943, v943__h
	var v945 int32
	_ = v945
	var v950, v950__h uint64
	_, _ = v950, v950__h
	var v959, v959__h uint64
	_, _ = v959, v959__h
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v966, v966__h uint64
	_, _ = v966, v966__h
	var v971 int32
	_ = v971
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v998 int32
	_ = v998
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1027 int32
	_ = v1027
	var v1038 int32
	_ = v1038
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1066 int64
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1079 int32
	_ = v1079
	v4 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(80)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v22 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(80)
	return
L2:
	;
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v25)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v30 = v22 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2420, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v30 + v35 - int32(5)
	v41 = v20 + int32(44)
	F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m, v41, v20+int32(32))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return
L6:
	;
	v46 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 2))) = uint16(v46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v32
	v50 = m.G0
	v52 = v50 - int32(560)
	m.G0 = v52
	v55 = v20 + int32(4)
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v55
	v66 = v20 + int32(32)
	v67 = F__ZN16Parser_templates3OR7I21Optimizer_hint_parserNS1_16Index_level_hintENS1_16Table_level_hintENS1_12Qb_name_hintENS1_23Max_execution_time_hintENS1_13Semijoin_hintENS1_13Subquery_hintENS1_15Join_order_hintEEC2EPS1_(m, v52+int32(8), v66)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 456, 4))) = int32(16820648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 368, 4))) = int32(16820628)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 272, 4))) = int32(16820608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 220, 4))) = int32(16820588)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(16820568)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	if v80 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 1))) = uint8(v819)
	m.G0 = v52 + int32(560)
	v824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 1))))
	if v824 != 0 {
		goto L156
	} else {
		goto L157
	}
L9:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 32, 1))))
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 33, 1))))
	v819 = (v797 | v798) & int32(1)
	goto L8
L10:
	;
	if v224 == int32(0) {
		goto L9
	} else {
		goto L60
	}
L11:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 88, 4)))
	if v99 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
	if v83 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 36, 4)))
	if v86 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 48, 4)))
	if v89 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 1))))
	if v92&int32(1) != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
	if v95 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v224 = int32(1)
	goto L10
L18:
	;
	v224 = v221
	goto L10
L19:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 180, 4)))
	if v122 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
	if v102 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v105 = int32(1)
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 140, 1))))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 112, 4)))
	v108 = int32(0)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 124, 4)))
	if (v106|(base.B2i32(v107 == v108)|base.B2i32(v110 == v108)))&v105 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 156, 1))))
	if v117&int32(1) != 0 {
		goto L19
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 168, 4)))
	if v120 != 0 {
		v221 = v105
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	goto L19
L27:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 232, 4)))
	if v135 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 192, 4)))
	if v125 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 204, 4)))
	if v128 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 216, 4)))
	if v131 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v224 = int32(1)
	goto L10
L32:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 284, 4)))
	if v148 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 244, 4)))
	if v138 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 256, 4)))
	if v141 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 268, 4)))
	if v144 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v224 = int32(1)
	goto L10
L37:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 380, 4)))
	if v171 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 296, 4)))
	if v151 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v154 = int32(1)
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 336, 1))))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 308, 4)))
	v157 = int32(0)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 320, 4)))
	if (v155|(base.B2i32(v156 == v157)|base.B2i32(v159 == v157)))&v154 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 352, 1))))
	if v166&int32(1) != 0 {
		goto L37
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 364, 4)))
	if v169 != 0 {
		v221 = v154
		goto L18
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	goto L37
L45:
	;
	v197 = int32(0)
	v199 = v67 + int32(460)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
	if v200 == v197 {
		v219 = v197
		goto L53
	} else {
		goto L54
	}
L46:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 392, 4)))
	if v174 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 404, 4)))
	v178 = int32(0)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 416, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 428, 4)))
	if base.B2i32(v177 != v178)&base.B2i32(v180 != v178)&base.B2i32(v184 != v178) == v178 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 440, 4)))
	if v190 == int32(0) {
		goto L45
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 452, 4)))
	if v193 == int32(0) {
		goto L45
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	v224 = int32(1)
	goto L10
L53:
	;
	v221 = v219
	goto L18
L54:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4)))
	if v203 == int32(0) {
		v219 = v197
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 32, 4)))
	v207 = int32(0)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 44, 4)))
	if base.B2i32(v206 == v207)|base.B2i32(v209 == v207) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 60, 1))))
	if v213&int32(1) != 0 {
		v219 = v197
		goto L53
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 72, 4)))
	v219 = base.B2i32(v216 != int32(0))
	goto L53
L59:
	;
	goto L58
L60:
	;
	goto L61
L61:
	;
	v244 = m.G0
	goto L64
L62:
	;
	v777 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 33, 1))) = uint8(v777)
	v819 = v777
	goto L8
L63:
	;
	if v616 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L64:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 24, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 20, 4)))
	v248 = F_alloc_root(m, v246, int32(552))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v248 == int32(0) {
		v616 = int32(1)
		goto L63
	} else {
		goto L69
	}
L66:
	;
	m.ExcPending = 0
	m.G0 = v244
	F__ZSt9terminatev(m)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L5
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	v259 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 60, 4))) = v259
	v261, v261__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v248, int32(4), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(20), v261, v261__h)
	v268 = int32(36)
	base.Simd_p_v128_store(m, v248, v268, v261, v261__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 136, 4))) = v259
	v272 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 64, 1))) = uint8(v272)
	v274 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 52, 4))) = v274
	v276 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 68, 8))) = v276
	base.Simd_p_v128_store(m, v248, int32(76), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(92), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(108), v261, v261__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 124, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 128, 4))) = v274
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 140, 1))) = uint8(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 152, 4))) = v259
	v296 = v248 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 56, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 132, 4))) = v248 + int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 156, 1))) = uint8(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 148, 4))) = v248 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 144, 4))) = v274
	base.Simd_p_v128_store(m, v248, int32(224), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(240), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(256), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(160), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(176), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(192), v261, v261__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 216, 4))) = v259
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 208, 8))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 332, 4))) = v259
	base.Simd_p_v128_store(m, v248, int32(276), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(292), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(308), v261, v261__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 348, 4))) = v259
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 336, 1))) = uint8(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 328, 4))) = v248 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 324, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 364, 4))) = v259
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 356, 8))) = v276
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 352, 1))) = uint8(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 344, 4))) = v248 + int32(340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 340, 4))) = v274
	base.MemoryFill(m, v248+int32(372), v259, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 516, 4))) = v259
	base.Simd_p_v128_store(m, v248, int32(460), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(476), v261, v261__h)
	base.Simd_p_v128_store(m, v248, int32(492), v261, v261__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 548, 4))) = v259
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 532, 8))) = int64(94489280512)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 524, 8))) = v276
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 520, 1))) = uint8(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 512, 4))) = v248 + int32(508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 508, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 544, 4))) = v248 + int32(540)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 540, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 456, 4))) = int32(16820648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 368, 4))) = int32(16820628)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 272, 4))) = int32(16820608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 220, 4))) = int32(16820588)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = int32(16820568)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 12, 4))) = v405
	v407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 8))) = v407
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 24, 4))) = v409
	v411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 8))) = v411
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 28, 8))) = v413
	base.Simd_p_fx958(m, v67, v248)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 60, 4))) = v419
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 52, 4))) = v421
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 56, 4)))
	if v419 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v426 = v423
	goto L72
L71:
	;
	v426 = v296
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 56, 4))) = v426
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 64, 1))) = uint8(v428)
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 76, 4))) = v430
	v432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 68, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 68, 8))) = v432
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 88, 4))) = v434
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 80, 8))) = v436
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 100, 4))) = v438
	v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 92, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 92, 8))) = v440
	v442 = int32(112)
	base.Simd_p_fx959(m, v67, v248)
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 104, 8))) = v446
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 136, 4))) = v448
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 128, 4))) = v450
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 132, 4)))
	if v448 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v455 = v452
	goto L75
L74:
	;
	v455 = v248 + int32(128)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 132, 4))) = v455
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 140, 1))) = uint8(v457)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 152, 4))) = v459
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 144, 4))) = v461
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 148, 4)))
	if v459 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v466 = v463
	goto L78
L77:
	;
	v466 = v248 + int32(144)
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 148, 4))) = v466
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 156, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 156, 1))) = uint8(v468)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4))) = v470
	v472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 160, 8))) = v472
	v474 = int32(204)
	v478 = int32(188)
	v482 = int32(172)
	v486 = int32(224)
	v490 = int32(240)
	v494 = int32(256)
	base.Simd_p_fx960(m, v67, v248)
	v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 276, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 276, 8))) = v498
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 284, 4))) = v500
	v502 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 288, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 288, 8))) = v502
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 296, 4))) = v504
	v506 = int32(300)
	base.Simd_p_fx961(m, v67, v248)
	v510 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 316, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 316, 8))) = v510
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 332, 4))) = v512
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 324, 4))) = v514
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 328, 4)))
	if v512 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v519 = v516
	goto L81
L80:
	;
	v519 = v248 + int32(324)
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 328, 4))) = v519
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 336, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 336, 1))) = uint8(v521)
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 348, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 348, 4))) = v523
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 340, 4))) = v525
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 344, 4)))
	if v523 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v530 = v527
	goto L84
L83:
	;
	v530 = v248 + int32(340)
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 344, 4))) = v530
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 352, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 352, 1))) = uint8(v532)
	v534 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 356, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 356, 8))) = v534
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 364, 4))) = v536
	v538 = int32(372)
	base.MemoryCopy(m, v248+v538, v67+v538, int32(84))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 468, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 468, 4))) = v544
	v546 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 460, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 460, 8))) = v546
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 480, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 480, 4))) = v548
	v550 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 472, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 472, 8))) = v550
	v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 484, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 484, 8))) = v552
	v554 = int32(492)
	base.Simd_p_fx962(m, v67, v248)
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 516, 4))) = v558
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 508, 4))) = v560
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 512, 4)))
	if v558 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v565 = v562
	goto L87
L86:
	;
	v565 = v248 + int32(508)
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 512, 4))) = v565
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 520, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 520, 1))) = uint8(v567)
	v569 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 524, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 524, 8))) = v569
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 532, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 532, 4))) = v571
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 536, 4))) = v573
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 548, 4))) = v575
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 540, 4))) = v577
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 544, 4)))
	if v575 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v582 = v579
	goto L90
L89:
	;
	v582 = v248 + int32(540)
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 544, 4))) = v582
	goto L91
L91:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 24, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 20, 4)))
	v587 = F_alloc_root(m, v585, int32(8))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v587 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	m.ExcPending = 0
	m.G0 = v244
	F__ZSt9terminatev(m)
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L5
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
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4))) = int32(0)
	v616 = int32(1)
	goto L63
L97:
	;
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 4, 4))) = v248
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4))) = int32(18586424)
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))) = v587
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v607
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v609 + int32(1)
	v616 = int32(0)
	goto L63
L99:
	;
	v619 = F__ZN16Parser_templates3OR7I21Optimizer_hint_parserNS1_16Index_level_hintENS1_16Table_level_hintENS1_12Qb_name_hintENS1_23Max_execution_time_hintENS1_13Semijoin_hintENS1_13Subquery_hintENS1_15Join_order_hintEEC2EPS1_(m, v67, v66)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L5
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	goto L62
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 456, 4))) = int32(16820648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 368, 4))) = int32(16820628)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 272, 4))) = int32(16820608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 220, 4))) = int32(16820588)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 0, 4))) = int32(16820568)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 12, 4)))
	if v632 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v776 != 0 {
		goto L61
	} else {
		goto L153
	}
L104:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 88, 4)))
	if v651 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L105:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 24, 4)))
	if v635 == int32(0) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 36, 4)))
	if v638 == int32(0) {
		goto L104
	} else {
		goto L107
	}
L107:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 48, 4)))
	if v641 == int32(0) {
		goto L104
	} else {
		goto L108
	}
L108:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 64, 1))))
	if v644&int32(1) != 0 {
		goto L104
	} else {
		goto L109
	}
L109:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 76, 4)))
	if v647 == int32(0) {
		goto L104
	} else {
		goto L110
	}
L110:
	;
	v776 = int32(1)
	goto L103
L111:
	;
	v776 = v773
	goto L103
L112:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 180, 4)))
	if v674 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L113:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 100, 4)))
	if v654 == int32(0) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v657 = int32(1)
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 140, 1))))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 112, 4)))
	v660 = int32(0)
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 124, 4)))
	if (v658|(base.B2i32(v659 == v660)|base.B2i32(v662 == v660)))&v657 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 156, 1))))
	if v669&int32(1) != 0 {
		goto L112
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 168, 4)))
	if v672 != 0 {
		v773 = v657
		goto L111
	} else {
		goto L119
	}
L118:
	;
	goto L117
L119:
	;
	goto L112
L120:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 232, 4)))
	if v687 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L121:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 192, 4)))
	if v677 == int32(0) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 204, 4)))
	if v680 == int32(0) {
		goto L120
	} else {
		goto L123
	}
L123:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 216, 4)))
	if v683 == int32(0) {
		goto L120
	} else {
		goto L124
	}
L124:
	;
	v776 = int32(1)
	goto L103
L125:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 284, 4)))
	if v700 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 244, 4)))
	if v690 == int32(0) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 256, 4)))
	if v693 == int32(0) {
		goto L125
	} else {
		goto L128
	}
L128:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 268, 4)))
	if v696 == int32(0) {
		goto L125
	} else {
		goto L129
	}
L129:
	;
	v776 = int32(1)
	goto L103
L130:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 380, 4)))
	if v723 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L131:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 296, 4)))
	if v703 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v706 = int32(1)
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 336, 1))))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 308, 4)))
	v709 = int32(0)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 320, 4)))
	if (v707|(base.B2i32(v708 == v709)|base.B2i32(v711 == v709)))&v706 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 352, 1))))
	if v718&int32(1) != 0 {
		goto L130
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 364, 4)))
	if v721 != 0 {
		v773 = v706
		goto L111
	} else {
		goto L137
	}
L136:
	;
	goto L135
L137:
	;
	goto L130
L138:
	;
	v749 = int32(0)
	v751 = v619 + int32(460)
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 8, 4)))
	if v752 == v749 {
		v771 = v749
		goto L146
	} else {
		goto L147
	}
L139:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 392, 4)))
	if v726 == int32(0) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 404, 4)))
	v730 = int32(0)
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 416, 4)))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 428, 4)))
	if base.B2i32(v729 != v730)&base.B2i32(v732 != v730)&base.B2i32(v736 != v730) == v730 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 440, 4)))
	if v742 == int32(0) {
		goto L138
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 452, 4)))
	if v745 == int32(0) {
		goto L138
	} else {
		goto L145
	}
L144:
	;
	goto L143
L145:
	;
	v776 = int32(1)
	goto L103
L146:
	;
	v773 = v771
	goto L111
L147:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 20, 4)))
	if v755 == int32(0) {
		v771 = v749
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 32, 4)))
	v759 = int32(0)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 44, 4)))
	if base.B2i32(v758 == v759)|base.B2i32(v761 == v759) != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 60, 1))))
	if v765&int32(1) != 0 {
		v771 = v749
		goto L146
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 72, 4)))
	v771 = base.B2i32(v768 != int32(0))
	goto L146
L152:
	;
	goto L151
L153:
	;
	goto L9
L154:
	;
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 65, 1))))
	if v872 != 0 {
		goto L164
	} else {
		goto L165
	}
L155:
	;
	v856 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4))) = v856
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v856
	v863 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 1))) = uint8(v863)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(18586424)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 1))) = uint8(v863)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v55
	v870 = v856
	goto L154
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 8))) = int64(0)
	v870 = v4
	goto L154
L157:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	if v825 == int32(0) {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
	if v828 != int32(2) {
		goto L155
	} else {
		goto L159
	}
L159:
	;
	v831 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 1))))
	if v831 != 0 {
		goto L155
	} else {
		goto L160
	}
L160:
	;
	v832 = int32(1)
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 65, 1))))
	if v833&v832 != 0 {
		goto L155
	} else {
		goto L161
	}
L161:
	;
	v836 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 8)))
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
	F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m, v20+int32(68), v20+int32(32))
	mBase = m.M
	v843 = m.ExcPending
	if v843 != 0 {
		goto L5
	} else {
		goto L162
	}
L162:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v844
	v846 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v846
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 8))) = v836
	v870 = v832
	goto L154
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1072
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v1079)
	goto L1
L164:
	;
	v1072 = int32(0)
	v1079 = int32(1)
	goto L163
L165:
	;
	goto L166
L166:
	;
	v875 = int32(0)
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2420, 4)))
	v877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 1))))
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	if (v877^int32(-1))&base.B2i32(v880 != v875)&v870 == v875 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v888 = m.G0
	v890 = v888 - int32(544)
	m.G0 = v890
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 2516, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 12, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 872, 4)))
	v896 = v20 + int32(32)
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 12, 4)))
	v898 = F_strlen(m, v897)
	mBase = m.M
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 2484, 4)))
	v901 = v890 + int32(20)
	v903 = int32(512)
	base.MemoryFill(m, v901, int32(0), v903)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 540, 4))) = v899
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 536, 4))) = v898
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 532, 4))) = v897
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 16, 4))) = int32(16060348)
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 4)))
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 256, 4)))
	v913 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v901, v903, v897, v898, v899)
	mBase = m.M
	v914 = m.ExcPending
	if v914 != 0 {
		goto L5
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	goto L187
L170:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 28, 4)))
	if base.Ui32(v915) < base.Ui32(v916) {
		v1027 = v4
		goto L171
	} else {
		goto L172
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 4, 4))) = v901
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 8, 4))) = v887 + v1027
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v876, int32(1), int32(1064), v911, v890)
	mBase = m.M
	v1038 = m.ExcPending
	if v1038 != 0 {
		goto L5
	} else {
		goto L186
	}
L172:
	;
	v918 = int32(1)
	v919 = v915 - v918
	v921 = v916 - v918
	if base.Ui32(v919) < base.Ui32(v921) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v923 = v919
	goto L175
L174:
	;
	v923 = v921
	goto L175
L175:
	;
	v924 = v915 - v923
	if base.Ui32(int32(4)) <= base.Ui32(v924) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v930 = v924 & int32(-4)
	v937 = v930
	v943, v943__h = 0x0, 0x0
	v945 = v915 - int32(3)
	goto L179
L177:
	;
	v981 = v915
	v986 = v4
	goto L178
L178:
	;
	v998 = v981
	v1003 = v986
	goto L183
L179:
	;
	v959, v959__h = base.Simd_p_fx963(m, v945, v943, v943__h, 0xa0a0a0a0a0a0a0a, 0xa0a0a0a0a0a0a0a, 0x100000001, 0x100000001)
	v960 = int32(4)
	v963 = v937 - v960
	if v963 != 0 {
		v937 = v963
		v943, v943__h = v959, v959__h
		v945 = v945 - v960
		goto L179
	} else {
		goto L181
	}
L180:
	;
	v966, v966__h = base.Simd_p_fx96(m, v959, v959__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v966, v966__h)
	v971 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v930 == v924 {
		v1027 = v971
		goto L171
	} else {
		goto L182
	}
L181:
	;
	goto L180
L182:
	;
	v981 = v915 - v930
	v986 = v971
	goto L178
L183:
	;
	v1007 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 1))))
	v1010 = v1003 + base.B2i32(v1007 == int32(10))
	v1012 = v998 - int32(1)
	if base.Ui32(v916) <= base.Ui32(v1012) {
		v998 = v1012
		v1003 = v1010
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v1027 = v1010
	goto L171
L185:
	;
	goto L184
L186:
	;
	m.G0 = v890 + int32(544)
	v1072 = int32(0)
	v1079 = v875
	goto L163
L187:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 20, 4)))
	v1045 = F_alloc_root(m, v1043, int32(28))
	mBase = m.M
	v1046 = m.ExcPending
	if v1046 != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	if v1045 == int32(0) {
		v1072 = v1045
		v1079 = v875
		goto L163
	} else {
		goto L192
	}
L189:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v1052 = m.ExcPending
	if v1052 != 0 {
		goto L5
	} else {
		goto L191
	}
L190:
	;
	goto L188
L191:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L192:
	;
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 4))) = v1056
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 8, 4))) = v1055
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v1055 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v1060 = v1059
	goto L195
L194:
	;
	v1060 = v1045
	goto L195
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 4, 4))) = v1060
	v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 12, 1))) = uint8(v1062)
	v1065 = v20 + int32(20)
	v1066 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 16, 8))) = v1066
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 24, 4))) = v1068
	v1072 = v1045
	v1079 = v875
	goto L163
}
func F__ZN3LEX22add_column_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v104 int64
	_ = v104
	var v106 int64
	_ = v106
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int64
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int64
	_ = v204
	var v213 int32
	_ = v213
	v10 = m.G0
	v12 = v10 - int32(544)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4)))
	if v15 == int32(0) {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 71, 1))))
		if v18&int32(24) == int32(0) {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
			v68 = F_alloc_root(m, v66, int32(84))
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v68 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3568, 4))) = int32(0)
					v213 = int32(1)
					m.G0 = v12 + int32(544)
					return v213
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(16782016)
					v85 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v85
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 52, 4))) = v85
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4))) = int32(18586424)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4))) = v68 + int32(44)
					base.Simd_p_fx150(m, v68)
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 56, 8))) = v104
					v106 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 69, 8))) = v106
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 4))) = v85
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 76, 8))) = v106
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v85
					v114 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 68, 1))) = uint8(v114)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3568, 4))) = v68
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4)))
					v121 = F_alloc_root(m, v119, int32(16))
					mBase = m.M
					v122 = m.ExcPending
					if v122 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v121 == int32(0) {
							v213 = v114
							m.G0 = v12 + int32(544)
							return v213
						} else {
							v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							v132 = int32(256)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 12, 2))) = uint16(v132)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8))) = v131
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3568, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4)))
							v141 = F_alloc_root(m, v139, int32(8))
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v141 == int32(0) {
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 48, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v121
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = int32(18586424)
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 48, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v141
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 48, 4)))
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 48, 4))) = v160
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 52, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 52, 4))) = v162 + int32(1)
								}
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2628, 4)))
								if v166 != int32(18586424) {
									v199 = F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options(m, l0, l2, l2, l3, int32(0))
									mBase = m.M
									v200 = m.ExcPending
									if v200 != 0 {
										return int32(0)
									} else {
										if v199 != 0 {
											v213 = v114
										} else {
											v201 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4516, 4))) = v201
											v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = v204 | int64(2097152)
											v213 = v201
										}
										m.G0 = v12 + int32(544)
										return v213
									}
								} else {
									v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 20, 4)))
									v172 = F_alloc_root(m, v170, int32(8))
									mBase = m.M
									v173 = m.ExcPending
									if v173 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v179 = m.ExcPending
										if v179 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v172 == int32(0) {
											v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2632, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4))) = v121
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(18586424)
											v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2632, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v172
											v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2632, 4)))
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2632, 4))) = v191
											v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2636, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2636, 4))) = v193 + int32(1)
										}
										v199 = F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options(m, l0, l2, l2, l3, int32(0))
										mBase = m.M
										v200 = m.ExcPending
										if v200 != 0 {
											return int32(0)
										} else {
											if v199 != 0 {
												v213 = v114
											} else {
												v201 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4516, 4))) = v201
												v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = v204 | int64(2097152)
												v213 = v201
											}
											m.G0 = v12 + int32(544)
											return v213
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2516, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 596, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10560, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			if v30 < int32(0) {
				v33 = int32(16)
			} else {
				v33 = int32(28)
			}
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v33)), 0, 4)))
			if v35 != 0 {
				v37 = v35
			} else {
				v37 = int32(8953159)
			}
			v38 = F_strlen(m, v37)
			mBase = m.M
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2484, 4)))
			v41 = v12 + int32(20)
			v43 = int32(512)
			base.MemoryFill(m, v41, int32(0), v43)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16060348)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 256, 4)))
			v52 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v41, v43, v37, v38, v39)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v41
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v26
				F_my_printf_error(m, int32(1064), v50, int32(0), v12)
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					return int32(0)
				} else {
					v213 = int32(1)
					m.G0 = v12 + int32(544)
					return v213
				}
			}
		}
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2516, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 596, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10560, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		if v30 < int32(0) {
			v33 = int32(16)
		} else {
			v33 = int32(28)
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v33)), 0, 4)))
		if v35 != 0 {
			v37 = v35
		} else {
			v37 = int32(8953159)
		}
		v38 = F_strlen(m, v37)
		mBase = m.M
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2484, 4)))
		v41 = v12 + int32(20)
		v43 = int32(512)
		base.MemoryFill(m, v41, int32(0), v43)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v39
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v38
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16060348)
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 256, 4)))
		v52 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v41, v43, v37, v38, v39)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return int32(0)
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v26
			F_my_printf_error(m, int32(1064), v50, int32(0), v12)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				v213 = int32(1)
				m.G0 = v12 + int32(544)
				return v213
			}
		}
	}
}
func F__ZN3LEX24sp_push_loop_empty_labelEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68, v68__h uint64
	_, _ = v68, v68__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v4 == int32(0) {
		v7 = int32(0)
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4440, 4)))
		v14 = F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root(m, v7, int32(18561404), v7, v10, l1+int32(2648), v13)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
				v68, v68__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(4448), v68, v68__h)
				return int32(1)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2320, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v14 + int32(36)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
				v29 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 1))) = uint8(v29)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2324, 4))) = l1
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2328, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4))) = v32
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4448, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v14
				v37, v37__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(4456), v37, v37__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 4))) = int32(1)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
				if v46 < int32(0) {
					v49 = int32(52)
				} else {
					v49 = int32(56)
				}
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v49)), 0, 4)))
				F__ZN7sp_head14set_body_startEP3THDPKc(m, v42, l1, v51)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v55 = v54
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2352, 4)))
					v62 = F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m, v56, l1, int32(16786528), v58, int32(2), v56+int32(200))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		}
	} else {
		v55 = v4
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2352, 4)))
		v62 = F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m, v56, l1, int32(16786528), v58, int32(2), v56+int32(200))
		mBase = m.M
		v63 = m.ExcPending
		if v63 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZN3LEX25stmt_alter_function_startEP7sp_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v32 int32
	_ = v32
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v9 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8752381)
		F_my_error(m, int32(1357), int32(0), v7)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v32 = int32(1)
			m.G0 = v7 + int32(16)
			return v32
		}
	} else {
		v21 = F__ZN3LEX16main_select_pushEb(m, l0, int32(0))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v32 = int32(1)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
				v25, v25__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(4448), v25, v25__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(91)
				v32 = int32(0)
			}
			m.G0 = v7 + int32(16)
			return v32
		}
	}
}
func F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	v8 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l3
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(8))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v8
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
		if v12 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16765772)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v28 = F_alloc_root(m, v26, int32(8))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v8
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
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(0)
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(18586424)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v28
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4))) = v49
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4)))
					v52 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4))) = v51 + v52
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4056, 1))) = uint8(v52)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					if v57 != 0 {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4))) = v58 | int32(64)
					} else {
					}
					v63 = F__Z26sp_create_assignment_instrP3THDbb(m, l1, l4, int32(1))
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v67 = v63
						return v67
					}
				}
			}
		} else {
			v67 = int32(1)
			return v67
		}
	}
}
func F__ZN3LEX29make_item_func_or_method_callEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v16 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v12+int32(8), l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
	goto L5
L4:
	;
	goto L5
L5:
	;
	v22 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v12, l3)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	m.G0 = v12 + int32(16)
	return v164
L7:
	;
	if v22 != 0 {
		v164 = v7
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v24 == int32(0) {
		v164 = v7
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v27 == int32(0) {
		v164 = v7
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v30 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v86 = int32(0)
	v87 = m.G0
	v89 = v87 - int32(32)
	m.G0 = v89
	if l4 == v86 {
		goto L29
	} else {
		goto L30
	}
L12:
	;
	v36 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v30, v12+int32(8), int32(0))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v36 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v40 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v62 = v36
	goto L16
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 240, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L23
	}
L17:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	if v43 == int32(0) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2328, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 228, 4)))
	if v47 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 224, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v51 == int32(0) {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v57 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v51, v12+int32(8), int32(1))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v57 == int32(0) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v62 = v57
	goto L16
L23:
	;
	if v66 == int32(0) {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v70 = int32(0)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 4)))
	v75 = F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st(m, v71, l1, v70, v12+int32(8), v12, l4, l5)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if v75 == int32(0) {
		v164 = v70
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v75, l1, v79, v80, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v164 = v75
	goto L6
L28:
	;
	m.G0 = v89 + int32(32)
	v164 = v156
	goto L6
L29:
	;
	v118 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v89+int32(8), l2)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L41
	}
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v93 != int32(1) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v97 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v103 = F___dynamic_cast(m, v97, int32(16265756), int32(16321140), int32(0))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v103 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v107 = F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_(m, l0, l1, l2, l3)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	if v107 == int32(0) {
		v156 = v86
		goto L28
	} else {
		goto L36
	}
L36:
	;
	v112 = F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item(m, l0, l1, v107)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	if v112 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v114 = int32(0)
	goto L40
L39:
	;
	v114 = v107
	goto L40
L40:
	;
	v156 = v114
	goto L28
L41:
	;
	if v118 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8))) = int64(0)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v122 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v89, l3)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	if v122 != 0 {
		v156 = v86
		goto L28
	} else {
		goto L46
	}
L46:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	if v124 == int32(0) {
		v156 = v86
		goto L28
	} else {
		goto L47
	}
L47:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v127 == int32(0) {
		v156 = v86
		goto L28
	} else {
		goto L48
	}
L48:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v89+int32(24), l1+int32(12), v89+int32(8), base.B2i32(v137 == int32(1)))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4)))
	if v142 == int32(0) {
		v156 = v86
		goto L28
	} else {
		goto L50
	}
L50:
	;
	v145 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v89)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	if v145 != 0 {
		v156 = v86
		goto L28
	} else {
		goto L52
	}
L52:
	;
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 8))) = v147
	v153 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l1, v89+int32(24), v89+int32(16), l4)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v156 = v153
	goto L28
}
func F__ZN3LEX29sf_return_fill_definition_rowEP19Row_definition_list(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v70 int32
	_ = v70
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 220, 4))) = l1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4)))
	v18 = v15 + int32(88)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 324, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v16, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v70
L2:
	;
	return int32(0)
L3:
	;
	if v21 != 0 {
		v70 = v14
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v26 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v18, v13, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v26 != 0 {
		v70 = v14
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4))) = v28 | int32(32768)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v37 = v32
	v38 = v33
	goto L10
L8:
	;
	goto L9
L9:
	;
	v70 = int32(0)
	goto L1
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 324, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v43, v38)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L2
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	if v46 != 0 {
		v70 = v14
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v49 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v38, v34, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	if v49 != 0 {
		v70 = v14
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v51 | int32(32768)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v56 != 0 {
		v37 = v55
		v38 = v56
		goto L10
	} else {
		goto L16
	}
L16:
	;
	goto L11
}
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v118 int64
	_ = v118
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7192, 8)))
	if v10&int64(16) != int64(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
		v17 = v8
	} else {
		v17 = l2
	}
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v22 = F_alloc_root(m, v20, int32(176))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		m.ExcPending = 0
		m.G0 = v8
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
		if v22 == int32(0) {
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
			v37 = v8 + int32(8)
			v38 = int32(16786536)
			v40 = int32(0)
			v41, v41__h = 0x0, 0x0
			v42 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v42
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v40)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 2))) = uint16(v40)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v40
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16260496)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v42
			base.Simd_p_v128_store(m, v22, int32(32), v41, v41__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 2))) = uint16(v40)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 8))) = int64(-72057594037927932)
			v65 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))) = uint8(v65)
			if v51&int32(4096) != 0 {
				v71 = int32(223)
			} else {
				v71 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v71
			v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 8))) = v74
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 8))) = v74
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v77
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v22
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2320, 4)))
			if v81 == int32(0) {
			} else {
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 560, 4)))
				v85 = int32(1)
				if base.Ui32(v85) < base.Ui32(v84-v85) {
				} else {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 512, 4))) = v89 + int32(1)
				}
			}
			v93 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = v93
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16261360)
			v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))))
			v99 = v97 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))) = uint16(v99)
			v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 8))) = v101
			v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 8))) = v103
			v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4))) = v35
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 8))) = v105
			v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 8))) = v108
			v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 8))) = v110
			v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4))) = int32(131071)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 136, 8))) = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 8))) = v112
			v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4))) = v93
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4))) = int32(16266812)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16265924)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 8))) = v118
			base.Simd_p_v128_store(m, v22, int32(152), v41, v41__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 1))) = uint8(v93)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 2320, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = int32(2)
			if v131 == v93 {
			} else {
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 560, 4)))
				if v136 == int32(1) {
				} else {
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 528, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 528, 4))) = v139 + int32(1)
				}
			}
			v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))))
			v145 = v143 | int32(4)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))) = uint16(v145)
			v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
			v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 560, 4)))
			if v148 == int32(12) {
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2200, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2200, 4))) = v152 + int32(1)
			} else {
				v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 592, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 592, 4))) = v156 + int32(1)
			}
		}
		m.G0 = v8 + int32(16)
		return v22
	}
}
func F__ZN3LEX36prepare_unreferenced_in_with_clausesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2332, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v17 = v8
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v21 = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v22 == v21 {
		v105 = v21
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v105
L6:
	;
	if v105 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L7:
	;
	v27 = v22
	goto L9
L8:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4162, 1))) = uint8(v59)
	v105 = int32(1)
	goto L6
L9:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 1))))
	if v32 == int32(1) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v105 = int32(0)
	goto L6
L11:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v93 != 0 {
		v27 = v93
		goto L9
	} else {
		goto L34
	}
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 124, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	if v40 != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
	if v35 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 1))))
	if v38 != 0 {
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	goto L12
L18:
	;
	v42 = v40
	goto L21
L19:
	;
	goto L20
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4162, 1))))
	v61 = v59 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4162, 1))) = uint8(v61)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 124, 4)))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1472, 1))))
	if v64&int32(1) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = int32(0)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v50 != 0 {
		v42 = v50
		goto L21
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	goto L22
L24:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1412, 4)))
	v72 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, v63, v69, int32(0), int64(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4162, 1))) = uint8(v59)
	goto L11
L27:
	;
	return int32(0)
L28:
	;
	if v72 != 0 {
		goto L8
	} else {
		goto L29
	}
L29:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 124, 4)))
	v77 = F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit(m, v27, v20, v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	if v77 != 0 {
		goto L8
	} else {
		goto L31
	}
L31:
	;
	v82 = F__Z21check_duplicate_namesP3THDR4ListI4ItemEb(m, v20, v40+int32(360), int32(1))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	if v82 != 0 {
		goto L8
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	goto L10
L35:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v108 != 0 {
		v17 = v108
		goto L4
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	goto L5
L38:
	;
	goto L37
}
func F__ZN3LEX41sp_variable_declarations_rowtype_finalizeEP3THDiP22Qualified_column_identP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		if v13 != 0 {
			v33 = F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_(m, l0, l1, l2, l3+int32(8), l3+int32(20), l4, l5)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v35 = v33
				m.G0 = v10 + int32(16)
				return v35
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
			v20 = F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m, v14, l3+int32(20), v10+int32(12), int32(0))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v20 == int32(0) {
					v33 = F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_(m, l0, l1, l2, l3+int32(8), l3+int32(20), l4, l5)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v35 = v33
						m.G0 = v10 + int32(16)
						return v35
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v27 = F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string(m, l0, l1, l2, v26, l4, l5)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v35 = v27
						m.G0 = v10 + int32(16)
						return v35
					}
				}
			}
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
		v20 = F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m, v14, l3+int32(20), v10+int32(12), int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				v33 = F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_(m, l0, l1, l2, l3+int32(8), l3+int32(20), l4, l5)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v35 = v33
					m.G0 = v10 + int32(16)
					return v35
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				v27 = F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string(m, l0, l1, l2, v26, l4, l5)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v35 = v27
					m.G0 = v10 + int32(16)
					return v35
				}
			}
		}
	}
}
func F__ZN3LEX7add_keyEN3Key7KeytypeEPK25st_mysql_const_lex_string10ha_key_alg14DDL_options_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62 int64
	_ = v62
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	v8 = m.G0
	if l4&int32(2) == int32(0) {
		v22 = m.G1
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
		v27 = F_thd_alloc(m, v25, int32(84))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v27 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3568, 4))) = int32(0)
				return int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16782016)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = l4
				v45 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4))) = v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 4))) = int32(18586424)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4))) = v27 + int32(44)
				v54, v54__h, v59, v59__h = base.Simd_p_fx985(m, v45, v27)
				v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8))) = v62
				v64, v64__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v27, int32(64), v64, v64__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3568, 4))) = v27
				v71 = m.G1
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(372))), 0, 4)))
				v76 = F_thd_alloc(m, v74, int32(8))
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v76 == int32(0) {
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
						v87 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v87
						return v87
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(18586424)
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v76
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4))) = v97
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4216, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4216, 4))) = v99 + int32(1)
						return int32(0)
					}
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v13 == int32(3) {
			v22 = m.G1
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
			v27 = F_thd_alloc(m, v25, int32(84))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v27 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3568, 4))) = int32(0)
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16782016)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = l4
					v45 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 4))) = int32(18586424)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4))) = v27 + int32(44)
					v54, v54__h, v59, v59__h = base.Simd_p_fx985(m, v45, v27)
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8))) = v62
					v64, v64__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v27, int32(64), v64, v64__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3568, 4))) = v27
					v71 = m.G1
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(372))), 0, 4)))
					v76 = F_thd_alloc(m, v74, int32(8))
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v76 == int32(0) {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
							v87 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v87
							return v87
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(18586424)
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v76
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4))) = v97
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4216, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4216, 4))) = v99 + int32(1)
							return int32(0)
						}
					}
				}
			}
		} else {
			F__ZN3LEX11parse_errorEj(m, l0)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		}
	}
}
func F__ZN3LEX8sp_closeEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v164 int32
	_ = v164
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v16 = F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m, v12, l2, v10+int32(28), int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v22 = F_alloc_root(m, v20, int32(40))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v22 == int32(0) {
					v164 = int32(1)
					m.G0 = v10 + int32(32)
					return v164
				} else {
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 2352, 4)))
					v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
					v133 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = v133
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v132
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v131
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v133
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 2))) = uint16(v133)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = int32(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 8))) = int64(0)
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v145
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(17034184)
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v150 = F__ZN7sp_head9add_instrEP8sp_instr(m, v149, v22)
					mBase = m.M
					v151 = m.ExcPending
					if v151 != 0 {
						return int32(0)
					} else {
						v164 = base.B2i32(v150 != int32(0))
						m.G0 = v10 + int32(32)
						return v164
					}
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
			if v30 == int32(0) {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				if v40 == int32(0) {
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
					F_my_error(m, int32(1324), int32(0), v10)
					mBase = m.M
					v127 = m.ExcPending
					if v127 != 0 {
						return int32(0)
					} else {
						v164 = int32(1)
						m.G0 = v10 + int32(32)
						return v164
					}
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
					if v43 == int32(0) {
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
						F_my_error(m, int32(1324), int32(0), v10)
						mBase = m.M
						v127 = m.ExcPending
						if v127 != 0 {
							return int32(0)
						} else {
							v164 = int32(1)
							m.G0 = v10 + int32(32)
							return v164
						}
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2328, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 228, 4)))
						if v47 == int32(0) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
							F_my_error(m, int32(1324), int32(0), v10)
							mBase = m.M
							v127 = m.ExcPending
							if v127 != 0 {
								return int32(0)
							} else {
								v164 = int32(1)
								m.G0 = v10 + int32(32)
								return v164
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 224, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							if v51 == int32(0) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
								F_my_error(m, int32(1324), int32(0), v10)
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return int32(0)
								} else {
									v164 = int32(1)
									m.G0 = v10 + int32(32)
									return v164
								}
							} else {
								v55 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v51, l2, int32(1))
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									if v55 == int32(0) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
										F_my_error(m, int32(1324), int32(0), v10)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											return int32(0)
										} else {
											v164 = int32(1)
											m.G0 = v10 + int32(32)
											return v164
										}
									} else {
										v60 = v55
										v61 = int32(18561508)
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
										v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v64, v65, int32(8519893), int32(13))
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											if v71 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(8774826)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v64
												F_my_error(m, int32(4079), int32(0), v10+int32(16))
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													return int32(0)
												} else {
													v164 = int32(1)
													m.G0 = v10 + int32(32)
													return v164
												}
											} else {
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
												v84 = F_alloc_root(m, v82, int32(48))
												mBase = m.M
												v85 = m.ExcPending
												if v85 != 0 {
													m.ExcPending = 0
													m.G0 = v10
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
														v164 = int32(1)
														m.G0 = v10 + int32(32)
														return v164
													} else {
														v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
														v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 2352, 4)))
														v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 44, 4))) = int32(18561512)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4))) = v97
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4))) = v61
														v102 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 32, 4))) = v102
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4))) = v96
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 4))) = v95
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4))) = v102
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 2))) = uint16(v102)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = int32(1)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 8))) = int64(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(17034656)
														v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
														v117 = F__ZN7sp_head9add_instrEP8sp_instr(m, v116, v84)
														mBase = m.M
														v118 = m.ExcPending
														if v118 != 0 {
															return int32(0)
														} else {
															v164 = base.B2i32(v117 != int32(0))
															m.G0 = v10 + int32(32)
															return v164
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
				v34 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v30, l2, int32(0))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					if v34 == int32(0) {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						if v40 == int32(0) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
							F_my_error(m, int32(1324), int32(0), v10)
							mBase = m.M
							v127 = m.ExcPending
							if v127 != 0 {
								return int32(0)
							} else {
								v164 = int32(1)
								m.G0 = v10 + int32(32)
								return v164
							}
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
							if v43 == int32(0) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
								F_my_error(m, int32(1324), int32(0), v10)
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return int32(0)
								} else {
									v164 = int32(1)
									m.G0 = v10 + int32(32)
									return v164
								}
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2328, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 228, 4)))
								if v47 == int32(0) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
									F_my_error(m, int32(1324), int32(0), v10)
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										return int32(0)
									} else {
										v164 = int32(1)
										m.G0 = v10 + int32(32)
										return v164
									}
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 224, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
									if v51 == int32(0) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
										F_my_error(m, int32(1324), int32(0), v10)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											return int32(0)
										} else {
											v164 = int32(1)
											m.G0 = v10 + int32(32)
											return v164
										}
									} else {
										v55 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v51, l2, int32(1))
										mBase = m.M
										v56 = m.ExcPending
										if v56 != 0 {
											return int32(0)
										} else {
											if v55 == int32(0) {
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v122
												F_my_error(m, int32(1324), int32(0), v10)
												mBase = m.M
												v127 = m.ExcPending
												if v127 != 0 {
													return int32(0)
												} else {
													v164 = int32(1)
													m.G0 = v10 + int32(32)
													return v164
												}
											} else {
												v60 = v55
												v61 = int32(18561508)
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
												v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v64, v65, int32(8519893), int32(13))
												mBase = m.M
												v72 = m.ExcPending
												if v72 != 0 {
													return int32(0)
												} else {
													if v71 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(8774826)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v64
														F_my_error(m, int32(4079), int32(0), v10+int32(16))
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
															return int32(0)
														} else {
															v164 = int32(1)
															m.G0 = v10 + int32(32)
															return v164
														}
													} else {
														v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
														v84 = F_alloc_root(m, v82, int32(48))
														mBase = m.M
														v85 = m.ExcPending
														if v85 != 0 {
															m.ExcPending = 0
															m.G0 = v10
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
																v164 = int32(1)
																m.G0 = v10 + int32(32)
																return v164
															} else {
																v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
																v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 2352, 4)))
																v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 44, 4))) = int32(18561512)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4))) = v97
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4))) = v61
																v102 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 32, 4))) = v102
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4))) = v96
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 4))) = v95
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4))) = v102
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 2))) = uint16(v102)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = int32(1)
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 8))) = int64(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(17034656)
																v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
																v117 = F__ZN7sp_head9add_instrEP8sp_instr(m, v116, v84)
																mBase = m.M
																v118 = m.ExcPending
																if v118 != 0 {
																	return int32(0)
																} else {
																	v164 = base.B2i32(v117 != int32(0))
																	m.G0 = v10 + int32(32)
																	return v164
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
						v60 = v34
						v61 = int32(18561504)
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
						v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v64, v65, int32(8519893), int32(13))
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							if v71 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(8774826)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v64
								F_my_error(m, int32(4079), int32(0), v10+int32(16))
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									v164 = int32(1)
									m.G0 = v10 + int32(32)
									return v164
								}
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v84 = F_alloc_root(m, v82, int32(48))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									m.ExcPending = 0
									m.G0 = v10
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
										v164 = int32(1)
										m.G0 = v10 + int32(32)
										return v164
									} else {
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 2352, 4)))
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 44, 4))) = int32(18561512)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4))) = v97
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4))) = v61
										v102 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 32, 4))) = v102
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4))) = v96
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 4))) = v95
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4))) = v102
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 2))) = uint16(v102)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = int32(1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(17034656)
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v117 = F__ZN7sp_head9add_instrEP8sp_instr(m, v116, v84)
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											return int32(0)
										} else {
											v164 = base.B2i32(v117 != int32(0))
											m.G0 = v10 + int32(32)
											return v164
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
func F__ZN3THD11clear_errorEb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 556, 4)))
	if v4 == int32(5) {
		v7 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 544, 8))) = v7
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 8))) = v7
		v11 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 17, 2))) = uint16(v11)
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 564, 1))))
		if v13 == v11 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 552, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 536, 8))) = int64(0)
		} else {
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 688, 4)))
		v21 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v21
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 1))) = uint8(v21)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 560, 4)))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 564, 1))))
		if v27 != 0 {
			v28 = v25
		} else {
			v28 = v21
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 556, 4))) = v28
	} else {
	}
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v30)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v32 == int32(2) {
		F__ZN3THD12reset_killedEv(m, l0)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			v37 = m.G1
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(0)
			return
		}
	} else {
		v37 = m.G1
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(0)
		return
	}
}
func F__ZN3THD11parse_errorEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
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
	var v66 int32
	_ = v66
	v9 = m.G0
	v11 = v9 - int32(544)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v14 = int32(1000)
	v17 = base.I32_div_u_s(l1-v14, v14)
	v18 = int32(2)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v17<<(uint(v18)%32))), 0, 4)))
	v23 = base.I32_rem_u_s(l1, v14)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v23<<(uint(v18)%32))), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4)))
	if l2 == int32(0) {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		if v33 < int32(0) {
			v36 = int32(16)
		} else {
			v36 = int32(28)
		}
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v36)), 0, 4)))
		if v38 != 0 {
			v40 = v38
		} else {
			v40 = int32(8953159)
		}
		v41 = v40
	} else {
		v41 = l2
	}
	v42 = F_strlen(m, v41)
	mBase = m.M
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v45 = v11 + int32(20)
	v47 = int32(512)
	base.MemoryFill(m, v45, int32(0), v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16060348)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 256, 4)))
	v57 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v45, v47, v41, v42, v43)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		return
	} else {
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v59
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v45
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v27
		F_my_printf_error(m, int32(1064), v55, int32(0), v11)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return
		} else {
			m.G0 = v11 + int32(544)
			return
		}
	}
}
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	v10 = m.G0
	v12 = v10 - int32(224)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9616, 4)))
	if v15 == int32(2) {
		v214 = int32(-1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(224)
	return v214
L2:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v24 = l4 | base.I32_wrap_i64(int64(base.Ui64(v18&int64(33554432))>>(uint(int64(25))%64)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v81&int32(4) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v27 == int32(1) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v31 = F_thd_get_ha_data(m, l0, int32(27471048))
	mBase = m.M
	goto L6
L6:
	;
	if v31 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v34 = int32(1)
	if v24 != 0 {
		v61 = v34
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v64 != 0 {
		goto L20
	} else {
		goto L21
	}
L9:
	;
	v64 = v61
	goto L8
L10:
	;
	v38 = F_thd_get_ha_data(m, l0, int32(27471048))
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
	if v39 == int32(2) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v64 = int32(0)
	goto L8
L12:
	;
	goto L13
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2455, 1))))
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v64 = int32(0)
	goto L8
L15:
	;
	goto L16
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 496, 4)))
	if v45 != 0 {
		v61 = v34
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 528, 4))))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 272, 8)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 312, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 304, 4)))
	if v47 == v48+base.I64_extend_i32_s(v49-v50) {
		v61 = int32(0)
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 500, 1))))
	v61 = base.B2i32(v55&int32(10) != int32(0))
	goto L9
L19:
	;
	v69 = F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data(m, l0, v34, v24, v31+v67)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v67 = int32(272)
	goto L22
L21:
	;
	v67 = int32(8)
	goto L22
L22:
	;
	goto L19
L23:
	;
	return int32(0)
L24:
	;
	if v69 == int32(0) {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v75 = m.G1
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(368))), 0, 4)))
	goto L26
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v214 = v79
	goto L1
L27:
	;
	switch l1 {
	case 0:
		goto L33
	case 1:
		goto L32
	default:
		v214 = int32(0)
		goto L1
	}
L28:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	if v86 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))))
	if v87 != 0 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	F__ZN3THD21issue_unsafe_warningsEv(m, l0)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397804, 0, 1))))
	if v97 != int32(1) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
	if v92 == int32(2) {
		v214 = int32(-1)
		goto L1
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v207 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7190, 1))) = uint8(v207)
	v209 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9624, 1))) = uint8(v209)
	v214 = v206
	goto L1
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(16754380)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 216, 4)))
	if v165 != 0 {
		goto L73
	} else {
		goto L74
	}
L37:
	;
	goto L49
L38:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397808, 0, 4)))
	if base.Ui32(l3) < base.Ui32(v101) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	goto L40
L40:
	;
	goto L43
L42:
	;
	v114 = int32(m.ExcTag)
	v115 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v118 = F__ZN26Query_compressed_log_eventD2Ev(m, v112)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L23
	} else {
		goto L48
	}
L43:
	;
	v104 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v12, l0, l2, l3, v24, int32(0), l5, l6)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v110 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v104)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		v112 = v104
		goto L42
	} else {
		goto L47
	}
L45:
	;
	v112 = v24
	goto L42
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 216, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(16754380)
	goto L44
L47:
	;
	goto L36
L48:
	;
	{
		m.ExcTag = uint32(v114)
		m.ExcVals[0] = uint64(v115)
		m.ExcPending = 1
	}
	goto L23
L49:
	;
	goto L52
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16754308)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 72, 4)))
	if v136 != 0 {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	v127 = int32(m.ExcTag)
	v128 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v131 = F__ZN15Query_log_eventD2Ev(m, v126)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L23
	} else {
		goto L57
	}
L52:
	;
	v122 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v12, l0, l2, l3, v24, int32(0), l5, l6)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v124 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v122)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		v126 = v122
		goto L51
	} else {
		goto L56
	}
L54:
	;
	v126 = v24
	goto L51
L55:
	;
	goto L53
L56:
	;
	goto L50
L57:
	;
	{
		m.ExcTag = uint32(v127)
		m.ExcVals[0] = uint64(v128)
		m.ExcPending = 1
	}
	goto L23
L58:
	;
	goto L61
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16752116)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 4)))
	if v147 == int32(0) {
		v206 = v124
		goto L35
	} else {
		goto L66
	}
L61:
	;
	F_my_free(m, v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L60
L63:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L23
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 42, 1))))
	if v150&int32(1) == int32(0) {
		v206 = v124
		goto L35
	} else {
		goto L67
	}
L67:
	;
	goto L68
L68:
	;
	F_my_free(m, v147)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L23
	} else {
		goto L72
	}
L71:
	;
	v206 = v124
	goto L35
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	goto L76
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(16754308)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 72, 4)))
	if v176 != 0 {
		goto L81
	} else {
		goto L82
	}
L76:
	;
	F_my_free(m, v165)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L75
L78:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L23
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	goto L84
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(16752116)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4)))
	if v187 == int32(0) {
		v206 = v110
		goto L35
	} else {
		goto L89
	}
L84:
	;
	F_my_free(m, v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L83
L86:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L23
	} else {
		goto L88
	}
L87:
	;
	goto L85
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 42, 1))))
	if v190&int32(1) == int32(0) {
		v206 = v110
		goto L35
	} else {
		goto L90
	}
L90:
	;
	goto L91
L91:
	;
	F_my_free(m, v187)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v206 = v110
	goto L35
L93:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L23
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
}
func F__ZN3THD23binlog_write_table_mapsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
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
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	F__ZN3THD27binlog_start_trans_and_stmtEv(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v18
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = int32(4)
	goto L5
L4:
	;
	v24 = int32(0)
	goto L5
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8)+v24)), 0, 4))) = v26
	v31 = v12 + int32(12)
	if v18 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	m.G0 = v12 + int32(16)
	return v275
L7:
	;
	v271 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9624, 1))) = uint8(v271)
	v275 = int32(0)
	goto L6
L8:
	;
	v32 = v12 + int32(16)
	goto L10
L9:
	;
	v32 = v31
	goto L10
L10:
	;
	if v18 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v35 = v31
	goto L13
L12:
	;
	v35 = v12 + int32(8)
	goto L13
L13:
	;
	if v26 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v36 = v32
	goto L16
L15:
	;
	v36 = v35
	goto L16
L16:
	;
	if base.Ui32(v12+int32(8)) < base.Ui32(v36) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v49 = v12 + int32(8)
	v50 = int32(1)
	goto L20
L18:
	;
	goto L19
L19:
	;
	v258 = int32(1)
	v260 = F__ZN3THD26binlog_write_annotated_rowEb(m, l0, v258)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L1
	} else {
		goto L75
	}
L20:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	if v53 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v183 = int32(1)
	if v178&v183 != 0 {
		goto L53
	} else {
		goto L54
	}
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v58 = v56
	v61 = v53 << (uint(int32(2)) % 32)
	v64 = v50
	goto L25
L23:
	;
	v178 = v50
	goto L24
L24:
	;
	v181 = v49 + int32(4)
	if base.Ui32(v181) < base.Ui32(v36) {
		v49 = v181
		v50 = v178
		goto L20
	} else {
		goto L52
	}
L25:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 492, 4)))
	if v67 != int32(1) {
		v166 = v64
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v178 = v166
	goto L24
L27:
	;
	v167 = int32(4)
	v170 = v61 - v167
	if v170 != 0 {
		v58 = v58 + v167
		v61 = v170
		v64 = v166
		goto L25
	} else {
		goto L51
	}
L28:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	v71 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 529, 1))) = uint8(v71)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1208, 1))))
	if v73 == v71 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 376, 8)))
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	if v76 == v77 {
		v166 = v64
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1210, 1))))
	v166 = v64 & v163
	goto L27
L32:
	;
	v79 = int32(0)
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 370, 1))))
	if v83 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	if v158 == int32(0) {
		v166 = v64
		goto L27
	} else {
		goto L50
	}
L34:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1208, 1))))
	goto L33
L35:
	;
	v124 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1208, 2))) = uint16(v124)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 32, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130<<(uint(int32(2))%32)+int32(27475920))), 2, 1))))
	if v135&int32(72) != 0 {
		v152 = int32(1)
		goto L47
	} else {
		goto L48
	}
L36:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 371, 1))))
	if v86 != 0 {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v87 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 370, 1))) = uint8(v87)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 732, 1))))
	if v91 != v87 {
		v115 = v79
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L34
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 371, 1))) = uint8(v115)
	if v115 == int32(0) {
		goto L34
	} else {
		goto L46
	}
L41:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 776, 4)))
	if v94 == int32(2) {
		v115 = v79
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 32, 4)))
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1904, 8)))
	if v98&int64(4398046511104) != int64(0) {
		v115 = v79
		goto L40
	} else {
		goto L43
	}
L43:
	;
	if v98&int64(262144) == int64(0) {
		v115 = v79
		goto L40
	} else {
		goto L44
	}
L44:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 9620, 4)))
	if v107 != int32(2) {
		v115 = v79
		goto L40
	} else {
		goto L45
	}
L45:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	v115 = base.B2i32(v111 != int32(1))
	goto L40
L46:
	;
	goto L35
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1210, 1))) = uint8(v152)
	goto L34
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16, 8)))
	if v140&int64(281474976710657) != int64(0) {
		v152 = int32(0)
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 112, 4)))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 10, 1))))
	v152 = base.B2i32(v146&int32(1) == int32(0))
	goto L47
L50:
	;
	v161 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 529, 1))) = uint8(v161)
	goto L31
L51:
	;
	goto L26
L52:
	;
	goto L21
L53:
	;
	v192 = v183
	goto L55
L54:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	v192 = int32(base.Ui32(v187&int32(2)) >> (uint(int32(1)) % 32))
	goto L55
L55:
	;
	v193 = F__ZN3THD26binlog_write_annotated_rowEb(m, l0, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	if v193 != 0 {
		v275 = v183
		goto L6
	} else {
		goto L57
	}
L57:
	;
	v202 = v12 + int32(8)
	goto L58
L58:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4)))
	if v207 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L7
L60:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v212 = v210
	v215 = v207 << (uint(int32(2)) % 32)
	goto L63
L61:
	;
	goto L62
L62:
	;
	v256 = v202 + int32(4)
	if base.Ui32(v256) < base.Ui32(v36) {
		v202 = v256
		goto L58
	} else {
		goto L74
	}
L63:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 492, 4)))
	if v221 != int32(1) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L62
L65:
	;
	v242 = int32(4)
	v245 = v215 - v242
	if v245 != 0 {
		v212 = v212 + v242
		v215 = v245
		goto L63
	} else {
		goto L73
	}
L66:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1208, 1))))
	if v225 != int32(1) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v228 = F__ZN13MYSQL_BIN_LOG15write_table_mapEP3THDP5TABLE(m, l0, v220)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L1
	} else {
		goto L68
	}
L68:
	;
	if v228 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v275 = int32(1)
	goto L6
L70:
	;
	goto L71
L71:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 529, 1))))
	if v231 != int32(1) {
		goto L65
	} else {
		goto L72
	}
L72:
	;
	v234 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 529, 1))) = uint8(v234)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 1209, 1))) = uint8(v234)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 1208, 1))) = uint8(v234)
	goto L65
L73:
	;
	goto L64
L74:
	;
	goto L59
L75:
	;
	if v260 != 0 {
		v275 = v258
		goto L6
	} else {
		goto L76
	}
L76:
	;
	goto L7
}
func F__ZN3THD26get_binlog_flags_for_alterEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v4 != int32(1) {
		v7 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1233, 1))))
			v12 = v11
			return v12
		}
	} else {
		v12 = int32(0)
		return v12
	}
}
func F__ZN3THD29set_binlog_start_alter_seq_noEy(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v3 != int32(1) {
		v6 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1240, 8))) = int64(0)
			return
		}
	} else {
		return
	}
}
func F__ZN3THD29set_status_no_good_index_usedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v2 | int32(16)
	return
}
func F__ZN3THD30log_events_and_free_tmp_sharesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var __phi80 int32
	_ = __phi80
	var v82 int32
	_ = v82
	var __phi82 int32
	_ = __phi82
	var v84 int32
	_ = v84
	var __phi84 int32
	_ = __phi84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v167 int64
	_ = v167
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int64
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int64
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int64
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int64
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int64
	_ = v429
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v539 int32
	_ = v539
	var v540 int64
	_ = v540
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v560 int64
	_ = v560
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v659 int32
	_ = v659
	var v672 int32
	_ = v672
	var v673 int64
	_ = v673
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	v2 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(1632)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 584, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 8))) = int64(2199023256064)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 2))) = uint16(v2)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 568, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4))) = v15 + int32(592)
	goto L1
L1:
	;
	v33 = F__ZN13Binary_string4copyEPKcm(m, v15+int32(572), int32(17026832), int32(31))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v672 = int32(m.ExcTag)
	v673 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 1))))
	if v676 == int32(1) {
		goto L187
	} else {
		goto L188
	}
L4:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 == int32(0) {
		v188 = int32(1)
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	if v190 != 0 {
		goto L40
	} else {
		goto L41
	}
L6:
	;
	v43 = v37
	v44 = v2
	v45 = v37
	v46 = v2
	goto L8
L7:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if v167&int64(2048) != int64(0) {
		v188 = int32(1)
		goto L5
	} else {
		goto L39
	}
L8:
	;
	v54 = v43
	v56 = v44
	goto L10
L9:
	;
	v149 = int32(1)
	if v46&v149 == int32(0) {
		v188 = v149
		goto L5
	} else {
		goto L38
	}
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 848, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 552, 4)))
	v66 = int32(1)
	if base.Ui32(v65-v66) <= base.Ui32(v66) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	if v56 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v64 != 0 {
		v54 = v64
		v56 = v56 + int32(1)
		goto L10
	} else {
		goto L37
	}
L15:
	;
	v143 = int32(1)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v64 != 0 {
		v43 = v64
		v44 = v56 + v143
		v45 = v146
		v46 = v143
		goto L8
	} else {
		goto L36
	}
L16:
	;
	v73 = v54 + int32(848)
	__phi80 = v45
	__phi82 = int32(0)
	__phi84 = v56
	v80 = __phi80
	v82 = __phi82
	v84 = __phi84
	goto L17
L17:
	;
	if v80 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 852, 4)))
	if v64 != 0 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 848, 4)))
	v89 = v88
	goto L21
L20:
	;
	v89 = int32(0)
	goto L21
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 552, 4)))
	v91 = int32(1)
	if base.Ui32(v91) < base.Ui32(v90-v91) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	goto L18
L23:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 336, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 340, 4)))
	v98 = int32(4)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v96-v98)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 336, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 340, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v102-v98)), 0, 4)))
	if base.Ui32(v106) < base.Ui32(v100) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v109 = v84 - int32(1)
	if v109 == int32(0) {
		goto L15
	} else {
		goto L25
	}
L25:
	;
	__phi80 = v89
	__phi82 = v80
	__phi84 = v109
	v80 = __phi80
	v82 = __phi82
	v84 = __phi84
	goto L17
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 852, 4))) = v112
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v64
	if v82 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 848, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 852, 4))) = v82 + int32(848)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 848, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 848, 4))) = v54
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 848, 4)))
	if v121 == int32(0) {
		goto L15
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v126
	if v126 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 852, 4))) = v73
	goto L15
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 852, 4))) = v73
	goto L35
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 852, 4))) = v125
	goto L15
L36:
	;
	goto L7
L37:
	;
	goto L11
L38:
	;
	goto L7
L39:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v167 | int64(2048)
	v188 = int32(0)
	goto L5
L40:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 852, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 848, 4)))
	if v192 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	goto L46
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 852, 4))) = v191
	goto L45
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v192
	goto L42
L46:
	;
	v202 = v190
	v206 = int32(0)
	goto L49
L48:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L3
	} else {
		goto L186
	}
L49:
	;
	if v202 != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8))) = v217
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v629&int32(-9) | v218&int32(8)
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))))
	if v634 != int32(1) {
		v202 = v250
		v206 = v627
		goto L49
	} else {
		goto L184
	}
L52:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v594 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 17, 1))) = uint8(v594)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4))) = int32(16754308)
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1176, 4)))
	if v598 != 0 {
		goto L169
	} else {
		goto L170
	}
L53:
	;
	goto L161
L54:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 552, 4)))
	v213 = int32(1)
	if base.Ui32(v213) < base.Ui32(v212-v213) {
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if v188 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L57:
	;
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v220
	v222 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v222
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8))) = int64(2199023256064)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 2))) = uint16(v222)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 340, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v15 + int32(48)
	v236 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v229-int32(4))), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8))) = v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v220
	goto L58
L58:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 344, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 348, 4)))
	v241 = F__ZN13Binary_string4copyEPKcm(m, v15+int32(28), v239, v240)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v539 = int32(m.ExcTag)
	v540 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))))
	if v543 == int32(1) {
		goto L139
	} else {
		goto L140
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 4))) = int32(31)
	v250 = v202
	v253 = int32(0)
	goto L62
L62:
	;
	if v250 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v253&int32(1) == int32(0) {
		v627 = v206
		goto L51
	} else {
		goto L114
	}
L64:
	;
	goto L63
L65:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 552, 4)))
	v263 = int32(1)
	if base.Ui32(v263) < base.Ui32(v262-v263) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 336, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 340, 4)))
	v273 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v269-int32(4))), 0, 4))))
	if v267 != v273 {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 348, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if v275 != v276 {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 344, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v280 = int32(0)
	if v275 == v280 {
		v304 = v280
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v304 != 0 {
		goto L64
	} else {
		goto L78
	}
L70:
	;
	goto L69
L71:
	;
	v285 = v278
	v286 = v279
	v287 = v275
	goto L72
L72:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	if v291 == v292 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v304 = v291 - v292
	goto L70
L74:
	;
	v294 = int32(1)
	v299 = v287 - v294
	if v299 != 0 {
		v285 = v285 + v294
		v286 = v286 + v294
		v287 = v299
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	v304 = v280
	goto L70
L78:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 636, 4)))
	if v307 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 352, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(356))), 0, 4)))
	v314 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v15+int32(568), v310, v313)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L60
	} else {
		goto L82
	}
L80:
	;
	v326 = v253
	goto L81
L81:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 727, 1))))
	if v328 != 0 {
		v337 = int32(1)
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v316 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1104, 1))) = uint8(v316)
	v323 = F__ZN6String6appendEPKcm(m, v15+int32(568), v15+int32(1104), int32(1))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L60
	} else {
		goto L83
	}
L83:
	;
	v326 = int32(1)
	goto L81
L84:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 360, 4)))
	v339 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(27401568)
	v344 = v15 + int32(1104)
	v346 = int32(16)
	v349 = m.G0
	v351 = v349 - v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 12, 4))) = v15 + v346
	if v338 == v339 {
		v381 = v344
		goto L88
	} else {
		goto L89
	}
L85:
	;
	v329 = int32(0)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 432, 4)))
	if v330 == v329 {
		v337 = v329
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+int32(36))), 0, 4)))
	v337 = v335
	goto L84
L87:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 116, 4)))
	v389 = m.T0[v388].(func(*base.Module, int32, int32) int32)(m, v337, v338)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L60
	} else {
		goto L101
	}
L88:
	;
	v386 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v386)
	goto L87
L89:
	;
	v355 = v15 + int32(1616)
	v356 = v344
	v358 = v338
	goto L90
L90:
	;
	if v356 == v355 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v381 = v362
	goto L88
L92:
	;
	v381 = v355
	goto L88
L93:
	;
	goto L94
L94:
	;
	v362 = v356
	v364 = v358
	goto L96
L95:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 12, 4))) = v376 + int32(4)
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	if v380 != 0 {
		v356 = v362
		v358 = v380
		goto L90
	} else {
		goto L100
	}
L96:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))) = uint8(v367)
	if v367 == int32(0) {
		goto L95
	} else {
		goto L98
	}
L97:
	;
	v381 = v355
	goto L88
L98:
	;
	v371 = int32(1)
	v374 = v362 + v371
	if v374 != v355 {
		v362 = v374
		v364 = v364 + v371
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	goto L91
L101:
	;
	if int32(0) < v389 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v393 = m.G1
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(368))), 0, 4)))
	goto L105
L103:
	;
	goto L104
L104:
	;
	v406 = F_my_delete(m, v15+int32(1104), int32(48))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L60
	} else {
		goto L107
	}
L105:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v338
	F__Z17sql_print_warningPKcz(m, int32(8697539), v15)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L60
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v250)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L60
	} else {
		goto L108
	}
L108:
	;
	F_my_free(m, v250)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L60
	} else {
		goto L109
	}
L109:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v413 == int32(0) {
		v250 = v413
		v253 = v326
		goto L62
	} else {
		goto L110
	}
L110:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 852, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 848, 4)))
	if v417 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 852, 4))) = v416
	goto L113
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4))) = v417
	v250 = v413
	v253 = v326
	goto L62
L114:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 556, 4)))
	if v426 == int32(5) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v429 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 544, 8))) = v429
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 8))) = v429
	v433 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 17, 2))) = uint16(v433)
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 564, 1))))
	if v435 == v433 {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	goto L117
L117:
	;
	v452 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v452)
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v454 == int32(2) {
		goto L125
	} else {
		goto L126
	}
L118:
	;
	goto L117
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 536, 8))) = int64(0)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 688, 4)))
	v443 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 80, 4))) = v443
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 16, 1))) = uint8(v443)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 560, 4)))
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 564, 1))))
	if v449 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v450 = v447
	goto L124
L123:
	;
	v450 = v443
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 556, 4))) = v450
	goto L118
L125:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L60
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v459 = m.G1
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459+int32(368))), 0, 4)))
	goto L129
L128:
	;
	goto L127
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = int32(0)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4))) = v467
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v469 | int32(8)
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 4))) = v473 - int32(1)
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18631156, 0, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18631160, 0, 4)))
	v483 = F__ZN6String6appendEPKcm(m, v15+int32(568), v480, v482)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L60
	} else {
		goto L130
	}
L130:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 4)))
	v489 = int32(0)
	v493 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v15+int32(1104), l0, v487, v488, v489, int32(1), v489, v489)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L60
	} else {
		goto L131
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4))) = v465
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1188, 4))) = v496
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1196, 4))) = v498
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v501 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 17, 1))) = uint8(v501)
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 32, 4))) = v504 | int32(4)
	goto L132
L132:
	;
	v508 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v493)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v520 = int32(m.ExcTag)
	v521 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v524 = F__ZN15Query_log_eventD2Ev(m, v493)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L60
	} else {
		goto L138
	}
L135:
	;
	v510 = v508 | v206
	if v510&int32(1) == int32(0) {
		goto L52
	} else {
		goto L136
	}
L136:
	;
	F__Z15sql_print_errorPKcz(m, int32(8596925), int32(0))
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L134
	} else {
		goto L137
	}
L137:
	;
	goto L52
L138:
	;
	{
		m.ExcTag = uint32(v520)
		m.ExcVals[0] = uint64(v521)
		m.ExcPending = 1
	}
	goto L60
L139:
	;
	v546 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))) = uint8(v546)
	goto L142
L140:
	;
	goto L141
L141:
	;
	goto L147
L142:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	F_my_free(m, v548)
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	goto L141
L144:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L48
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	{
		m.ExcTag = uint32(v539)
		m.ExcVals[0] = uint64(v540)
		m.ExcPending = 1
	}
	goto L149
L149:
	;
	goto L3
L150:
	;
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v560 & int64(-2049)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 1))))
	if v564 == int32(1) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v567 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 1))) = uint8(v567)
	goto L156
L154:
	;
	goto L155
L155:
	;
	m.G0 = v15 + int32(1632)
	return
L156:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	F_my_free(m, v569)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	goto L155
L158:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L48
	} else {
		goto L160
	}
L159:
	;
	goto L157
L160:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L161:
	;
	v582 = F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb(m, v202, int32(1))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v584 = int32(0)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	if v586 == v584 {
		v202 = v584
		goto L49
	} else {
		goto L165
	}
L163:
	;
	goto L3
L164:
	;
	goto L162
L165:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 852, 4)))
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 848, 4)))
	if v590 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 852, 4))) = v589
	goto L168
L167:
	;
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4))) = v590
	v202 = v586
	goto L49
L169:
	;
	goto L172
L170:
	;
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4))) = int32(16752116)
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1120, 4)))
	if v609 == int32(0) {
		v627 = v510
		goto L51
	} else {
		goto L177
	}
L172:
	;
	F_my_free(m, v598)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	goto L171
L174:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L48
	} else {
		goto L176
	}
L175:
	;
	goto L173
L176:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L177:
	;
	v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1146, 1))))
	if v612&int32(1) == int32(0) {
		v627 = v510
		goto L51
	} else {
		goto L178
	}
L178:
	;
	goto L179
L179:
	;
	F_my_free(m, v609)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v627 = v510
	goto L51
L181:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L48
	} else {
		goto L183
	}
L182:
	;
	goto L180
L183:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L184:
	;
	v637 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))) = uint8(v637)
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	F_my_free(m, v639)
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L48
	} else {
		goto L185
	}
L185:
	;
	v202 = v250
	v206 = v627
	goto L49
L186:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L187:
	;
	v679 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 1))) = uint8(v679)
	goto L190
L188:
	;
	goto L189
L189:
	;
	{
		m.ExcTag = uint32(v672)
		m.ExcVals[0] = uint64(v673)
		m.ExcPending = 1
	}
	goto L194
L190:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	F_my_free(m, v681)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	goto L189
L192:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	goto L191
L194:
	;
	return
L195:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), l1+int32(40))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 8))) = v9
		base.Simd_p_fx955(m, l1, l0)
		return
	}
}
func F__ZN3fmt3v1212format_errorD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8963420)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = base.AtomicRmwAdd32(m, v5-int32(4), v2, int32(-1))
	if v10-int32(1) < v2 {
		F___wrap_free(m, v5-int32(12))
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v21 == int32(0) {
		} else {
			v25 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v28 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v25))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v274 int32
	_ = v274
	var v289 int32
	_ = v289
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v12 = v10 - int32(1)
	if base.Ui32(v12) <= base.Ui32(v10) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = v12
	goto L3
L2:
	;
	v15 = int32(0)
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = int32(7)
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v16)>>(uint(int32(3))%32))&v19)), 16601043, 1))))
	v22 = int32(base.Ui32(v15) >> (uint(v21) % 32))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = v23 + int32(1) + int32(base.Ui32(v16)>>(uint(int32(15))%32))&v19*v15
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v32) < base.Ui32(v31) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v34].(func(*base.Module, int32, int32))(m, l0, v31)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	goto L6
L9:
	;
	v37 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v22, l1)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v39 = l0
	goto L11
L11:
	;
	v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v41 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v39 = v37
	goto L11
L13:
	;
	if v22 != v15 {
		goto L93
	} else {
		goto L94
	}
L14:
	;
	v44 = m.G0
	v46 = v44 - int32(16)
	m.G0 = v46
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 15, 1))) = uint8(v40)
	v49 = int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v52 = v50 + v49
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if base.Ui32(v53) < base.Ui32(v52) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v362 = v360 + int32(1)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if base.Ui32(v363) < base.Ui32(v362) {
		goto L89
	} else {
		goto L90
	}
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	m.T0[v55].(func(*base.Module, int32, int32))(m, v39, v52)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L20
	}
L18:
	;
	v61 = v50
	v62 = v52
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v66 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v61)), 0, 1))) = uint8(v66)
	if base.Ui32(v40) < base.Ui32(int32(32)) {
		v299 = v49
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v61 = v58
	v62 = v58 + int32(1)
	goto L19
L21:
	;
	v303 = int32(0)
	if base.B2i32(base.B2i32(v40 != int32(34))&v299 == v303)&base.B2i32(v40 != int32(39)) == v303 {
		goto L77
	} else {
		goto L78
	}
L22:
	;
	if v40 == int32(34) {
		v299 = v49
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v40 == int32(92) {
		v299 = v49
		goto L21
	} else {
		goto L24
	}
L24:
	;
	if v40 == int32(127) {
		v299 = v49
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v76 = int32(0)
	if base.Ui32(v40) <= base.Ui32(int32(65535)) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v299 = v289&int32(1) ^ int32(1)
	goto L21
L27:
	;
	goto L26
L28:
	;
	v85 = int32(base.Ui32(v40) >> (uint(int32(8)) % 32))
	v89 = v76
	v92 = v76
	goto L31
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v40) <= base.Ui32(int32(131071)) {
		goto L52
	} else {
		goto L53
	}
L31:
	;
	v96 = v92 << (uint(int32(1)) % 32)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16599648, 1))))
	if base.Ui32(v97) <= base.Ui32(v85) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v137 = v40
	v138 = int32(1)
	v139 = int32(0)
	goto L45
L33:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16599649, 1))))
	v100 = v89 + v99
	if v85 != v97 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	v125 = v92 + int32(1)
	if v125 != int32(41) {
		v89 = v100
		v92 = v125
		goto L31
	} else {
		goto L44
	}
L37:
	;
	v103 = v89
	goto L38
L38:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(16599744))), 0, 1))))
	if v40&int32(255) != v111 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v289 = int32(0)
	goto L27
L40:
	;
	v114 = v103 + int32(1)
	if base.Ui32(v114) < base.Ui32(v100) {
		v103 = v114
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L36
L44:
	;
	goto L35
L45:
	;
	v144 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16600304, 1))))
	v146 = v144 & int32(255)
	if int32(0) <= v144 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v289 = v163
	goto L27
L47:
	;
	v157 = v146
	v158 = v139
	goto L49
L48:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16600305, 1))))
	v157 = v149 | v146<<(uint(int32(8))%32)&int32(32512)
	v158 = v139 + int32(1)
	goto L49
L49:
	;
	v159 = v137 - v157
	if v159 < int32(0) {
		v289 = v138
		goto L27
	} else {
		goto L50
	}
L50:
	;
	v162 = int32(1)
	v163 = v138 ^ v162
	v165 = v158 + v162
	if base.Ui32(v165) < base.Ui32(int32(309)) {
		v137 = v159
		v138 = v163
		v139 = v165
		goto L45
	} else {
		goto L51
	}
L51:
	;
	goto L46
L52:
	;
	v171 = v40 & int32(65535)
	v173 = int32(base.Ui32(v171) >> (uint(int32(8)) % 32))
	v177 = int32(0)
	v178 = v76
	goto L55
L53:
	;
	goto L54
L54:
	;
	v274 = int32(1114112)
	__sv1, __sv1__h = base.Simd_p_fx123(m, v40, 0xfffd48cbfffd5922, 0xfffd141ffffd315e, 0xb00000022, 0xc1f0000000e)
	v289 = (base.Simd_p_v128_any_true(__sv1, __sv1__h) ^ int32(-1)) & base.B2i32(base.Ui32(v40-int32(196608)) < base.Ui32(int32(-1506))) & (base.B2i32(base.Ui32(v40-int32(917760)) < base.Ui32(int32(-716213))) & base.B2i32(base.Ui32(v40-v274) < base.Ui32(int32(-196112)))) & base.B2i32(v40&int32(-2) != int32(178206)) & base.B2i32(base.Ui32(v40) < base.Ui32(v274))
	goto L27
L55:
	;
	v185 = v177 << (uint(int32(1)) % 32)
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16600048, 1))))
	if base.Ui32(v186) <= base.Ui32(v173) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v227 = int32(1)
	v228 = int32(0)
	v231 = v171
	goto L69
L57:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16600049, 1))))
	v189 = v178 + v188
	if v173 != v186 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v214 = v177 + int32(1)
	if v214 != int32(38) {
		v177 = v214
		v178 = v189
		goto L55
	} else {
		goto L68
	}
L61:
	;
	v192 = v178
	goto L62
L62:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(16600128))), 0, 1))))
	if v40&int32(255) != v200 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v289 = int32(0)
	goto L27
L64:
	;
	v203 = v192 + int32(1)
	if base.Ui32(v203) < base.Ui32(v189) {
		v192 = v203
		goto L62
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	goto L63
L67:
	;
	goto L60
L68:
	;
	goto L59
L69:
	;
	v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16600624, 1))))
	v235 = v233 & int32(255)
	if int32(0) <= v233 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v289 = v252
	goto L27
L71:
	;
	v246 = v235
	v247 = v228
	goto L73
L72:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16600625, 1))))
	v246 = v238 | v235<<(uint(int32(8))%32)&int32(32512)
	v247 = v228 + int32(1)
	goto L73
L73:
	;
	v248 = v231 - v246
	if v248 < int32(0) {
		v289 = v227
		goto L27
	} else {
		goto L74
	}
L74:
	;
	v251 = int32(1)
	v252 = v227 ^ v251
	v254 = v247 + v251
	if base.Ui32(v254) < base.Ui32(int32(419)) {
		v227 = v252
		v228 = v254
		v231 = v248
		goto L69
	} else {
		goto L75
	}
L75:
	;
	goto L70
L76:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4)))
	v341 = v339 + int32(1)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	if base.Ui32(v342) < base.Ui32(v341) {
		goto L85
	} else {
		goto L86
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v46 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v46 + int32(15)
	v317 = F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE(m, v39, v46)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L7
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v321 = v319 + int32(1)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if base.Ui32(v322) < base.Ui32(v321) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v336 = v317
	goto L76
L81:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	m.T0[v324].(func(*base.Module, int32, int32))(m, v39, v321)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L7
	} else {
		goto L84
	}
L82:
	;
	v330 = v319
	v331 = v321
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v331
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+v330)), 0, 1))) = uint8(v40)
	v336 = v39
	goto L76
L84:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v330 = v327
	v331 = v327 + int32(1)
	goto L83
L85:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	m.T0[v344].(func(*base.Module, int32, int32))(m, v336, v341)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L7
	} else {
		goto L88
	}
L86:
	;
	v350 = v339
	v351 = v341
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4))) = v351
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v355 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v350)), 0, 1))) = uint8(v355)
	m.G0 = v46 + int32(16)
	v377 = v336
	goto L13
L88:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4)))
	v350 = v347
	v351 = v347 + int32(1)
	goto L87
L89:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	m.T0[v365].(func(*base.Module, int32, int32))(m, v39, v362)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L7
	} else {
		goto L92
	}
L90:
	;
	v371 = v360
	v372 = v362
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v372
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+v371)), 0, 1))) = uint8(v40)
	v377 = v39
	goto L13
L92:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v371 = v368
	v372 = v368 + int32(1)
	goto L91
L93:
	;
	v385 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v377, v15-v22, l1)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L7
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	return
L96:
	;
	goto L95
}
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEERZNS1_11write_bytesIcLS3_2ES5_EET1_S7_NS0_17basic_string_viewIcEERKNS0_12format_specsEEUlS5_E_EES7_S7_SC_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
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
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v225 int32
	_ = v225
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v16 = v15 - l3
	if base.Ui32(v16) <= base.Ui32(v15) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = v16
	goto L3
L2:
	;
	v19 = int32(0)
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = int32(7)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v20)>>(uint(int32(3))%32))&v23)), 16602230, 1))))
	v26 = int32(base.Ui32(v19) >> (uint(v25) % 32))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = v27 + l2 + int32(base.Ui32(v20)>>(uint(int32(15))%32))&v23*v19
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v35) < base.Ui32(v34) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v37].(func(*base.Module, int32, int32))(m, l0, v34)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	goto L6
L9:
	;
	v40 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v26, l1)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v42 = l0
	goto L11
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v43 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v42 = v40
	goto L11
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v45 = v44 + v43
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v51 = v46
	v54 = v44
	goto L16
L14:
	;
	goto L15
L15:
	;
	if v26 != v19 {
		goto L47
	} else {
		goto L48
	}
L16:
	;
	v61 = v45 - v54
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	if base.Ui32(v62-v51) < base.Ui32(v61) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
	m.T0[v66].(func(*base.Module, int32, int32))(m, v42, v51+v61)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L7
	} else {
		goto L21
	}
L19:
	;
	v75 = v51
	v76 = v61
	goto L20
L20:
	;
	if v76 != 0 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v71 = v69 - v70
	if base.Ui32(v61) < base.Ui32(v71) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v73 = v61
	goto L24
L23:
	;
	v73 = v71
	goto L24
L24:
	;
	v75 = v70
	v76 = v73
	goto L20
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v78 = v77 + v75
	v79 = int32(0)
	if base.Ui32(v76) < base.Ui32(int32(16)) {
		v122 = v79
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v240 = v75
	goto L27
L27:
	;
	v241 = v240 + v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v241
	v243 = v76 + v54
	if v243 != v45 {
		v51 = v241
		v54 = v243
		goto L16
	} else {
		goto L46
	}
L28:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v240 = v225
	goto L27
L29:
	;
	v128 = v76 & int32(3)
	if v128 != 0 {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v54-(v77+v75)) {
		v122 = v79
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v87 = v76 & int32(-16)
	v90 = v78
	v92 = v54
	v94 = v87
	goto L32
L32:
	;
	v102 = int32(0)
	base.Simd_p_fx0(m, v92, v90)
	v106 = int32(16)
	v111 = v94 - v106
	if v111 != 0 {
		v90 = v90 + v106
		v92 = v92 + v106
		v94 = v111
		goto L32
	} else {
		goto L34
	}
L33:
	;
	if v76 == v87 {
		goto L28
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v122 = v87
	goto L29
L36:
	;
	v131 = v128
	v133 = v122
	goto L39
L37:
	;
	v155 = v122
	goto L38
L38:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v122-v76) {
		goto L28
	} else {
		goto L42
	}
L39:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v54)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v133)), 0, 1))) = uint8(v145)
	v147 = int32(1)
	v148 = v133 + v147
	v150 = v131 - v147
	if v150 != 0 {
		v131 = v150
		v133 = v148
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v155 = v148
	goto L38
L41:
	;
	goto L40
L42:
	;
	v171 = v78
	v179 = v54
	v181 = v76
	goto L43
L43:
	;
	v182 = v171 + v155
	v183 = v155 + v179
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v184)
	v186 = int32(1)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v186)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v186)), 0, 1))) = uint8(v190)
	v192 = int32(2)
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v192)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v192)), 0, 1))) = uint8(v196)
	v198 = int32(3)
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v198)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v198)), 0, 1))) = uint8(v202)
	v204 = int32(4)
	v209 = v181 - v204
	if v155 != v209 {
		v171 = v171 + v204
		v179 = v179 + v204
		v181 = v209
		goto L43
	} else {
		goto L45
	}
L44:
	;
	goto L28
L45:
	;
	goto L44
L46:
	;
	goto L17
L47:
	;
	v261 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v42, v19-v26, l1)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L7
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	return
L50:
	;
	goto L49
}
func F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int64
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int64
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = v12 + l2
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v14) < base.Ui32(v13) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		m.T0[v16].(func(*base.Module, int32, int32))(m, l0, v13)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v22 = v21 + l2
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if base.Ui32(v23) < base.Ui32(v22) {
				if base.Ui32(l1) < base.Ui32(int32(100)) {
					v127 = l1
					v129 = l2
				} else {
					v96 = l1
					v98 = l2
					for {
						v105 = base.I64_extend_i32_u(v96) * int64(5497558139)
						v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v105)>>(uint(int64(31))%64)))&int32(254))), 16601456, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+(v10+int32(4)))), 0, 2))) = uint16(v111)
						v114 = v98 - int32(2)
						if base.Ui32(int32(-939524097)) < base.Ui32(v96) {
							v122 = int32(33554432)
						} else {
							v122 = int32(0)
						}
						v123 = base.I32_wrap_i64(int64(base.Ui64(v105)>>(uint(int64(39))%64))) | v122
						if base.Ui32(int32(99)) < base.Ui32(v123) {
							v96 = v123
							v98 = v114
							continue
						} else {
							break
						}
						break
					}
					v127 = v123
					v129 = v114
				}
				if base.Ui32(int32(10)) <= base.Ui32(v127) {
					v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(int32(1))%32))), 16601714, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v10+int32(4))), 0, 2))) = uint16(v140)
				} else {
					v146 = v127 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v10+int32(5))), 0, 1))) = uint8(v146)
				}
				v149 = v10 + int32(6)
				v153 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v149, v149+l2, l0)
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					return int32(0)
				} else {
					v155 = v153
					m.G0 = v10 + int32(16)
					return v155
				}
			} else {
				v25 = v22
				v26 = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v28 == int32(0) {
					if base.Ui32(l1) < base.Ui32(int32(100)) {
						v127 = l1
						v129 = l2
					} else {
						v96 = l1
						v98 = l2
						for {
							v105 = base.I64_extend_i32_u(v96) * int64(5497558139)
							v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v105)>>(uint(int64(31))%64)))&int32(254))), 16601456, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+(v10+int32(4)))), 0, 2))) = uint16(v111)
							v114 = v98 - int32(2)
							if base.Ui32(int32(-939524097)) < base.Ui32(v96) {
								v122 = int32(33554432)
							} else {
								v122 = int32(0)
							}
							v123 = base.I32_wrap_i64(int64(base.Ui64(v105)>>(uint(int64(39))%64))) | v122
							if base.Ui32(int32(99)) < base.Ui32(v123) {
								v96 = v123
								v98 = v114
								continue
							} else {
								break
							}
							break
						}
						v127 = v123
						v129 = v114
					}
					if base.Ui32(int32(10)) <= base.Ui32(v127) {
						v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(int32(1))%32))), 16601714, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v10+int32(4))), 0, 2))) = uint16(v140)
					} else {
						v146 = v127 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v10+int32(5))), 0, 1))) = uint8(v146)
					}
					v149 = v10 + int32(6)
					v153 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v149, v149+l2, l0)
					mBase = m.M
					v154 = m.ExcPending
					if v154 != 0 {
						return int32(0)
					} else {
						v155 = v153
						m.G0 = v10 + int32(16)
						return v155
					}
				} else {
					v31 = v28 + v26
					if base.Ui32(int32(100)) <= base.Ui32(l1) {
						v37 = l1
						v38 = l2
						for {
							v46 = base.I64_extend_i32_u(v37) * int64(5497558139)
							v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(int64(31))%64)))&int32(254))), 16601456, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+(v31-int32(2)))), 0, 2))) = uint16(v52)
							v55 = v38 - int32(2)
							if base.Ui32(int32(-939524097)) < base.Ui32(v37) {
								v63 = int32(33554432)
							} else {
								v63 = int32(0)
							}
							v64 = base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(int64(39))%64))) | v63
							if base.Ui32(int32(99)) < base.Ui32(v64) {
								v37 = v64
								v38 = v55
								continue
							} else {
								break
							}
							break
						}
						v68 = v64
						v69 = v55
					} else {
						v68 = l1
						v69 = l2
					}
					if base.Ui32(int32(10)) <= base.Ui32(v68) {
						v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68<<(uint(int32(1))%32))), 16601714, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v31-int32(2))), 0, 2))) = uint16(v81)
						v155 = l0
					} else {
						v87 = v68 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v31-int32(1))), 0, 1))) = uint8(v87)
						v155 = l0
					}
					m.G0 = v10 + int32(16)
					return v155
				}
			}
		}
	} else {
		v25 = v13
		v26 = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v28 == int32(0) {
			if base.Ui32(l1) < base.Ui32(int32(100)) {
				v127 = l1
				v129 = l2
			} else {
				v96 = l1
				v98 = l2
				for {
					v105 = base.I64_extend_i32_u(v96) * int64(5497558139)
					v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v105)>>(uint(int64(31))%64)))&int32(254))), 16601456, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+(v10+int32(4)))), 0, 2))) = uint16(v111)
					v114 = v98 - int32(2)
					if base.Ui32(int32(-939524097)) < base.Ui32(v96) {
						v122 = int32(33554432)
					} else {
						v122 = int32(0)
					}
					v123 = base.I32_wrap_i64(int64(base.Ui64(v105)>>(uint(int64(39))%64))) | v122
					if base.Ui32(int32(99)) < base.Ui32(v123) {
						v96 = v123
						v98 = v114
						continue
					} else {
						break
					}
					break
				}
				v127 = v123
				v129 = v114
			}
			if base.Ui32(int32(10)) <= base.Ui32(v127) {
				v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(int32(1))%32))), 16601714, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v10+int32(4))), 0, 2))) = uint16(v140)
			} else {
				v146 = v127 | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v10+int32(5))), 0, 1))) = uint8(v146)
			}
			v149 = v10 + int32(6)
			v153 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v149, v149+l2, l0)
			mBase = m.M
			v154 = m.ExcPending
			if v154 != 0 {
				return int32(0)
			} else {
				v155 = v153
				m.G0 = v10 + int32(16)
				return v155
			}
		} else {
			v31 = v28 + v26
			if base.Ui32(int32(100)) <= base.Ui32(l1) {
				v37 = l1
				v38 = l2
				for {
					v46 = base.I64_extend_i32_u(v37) * int64(5497558139)
					v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(int64(31))%64)))&int32(254))), 16601456, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+(v31-int32(2)))), 0, 2))) = uint16(v52)
					v55 = v38 - int32(2)
					if base.Ui32(int32(-939524097)) < base.Ui32(v37) {
						v63 = int32(33554432)
					} else {
						v63 = int32(0)
					}
					v64 = base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(int64(39))%64))) | v63
					if base.Ui32(int32(99)) < base.Ui32(v64) {
						v37 = v64
						v38 = v55
						continue
					} else {
						break
					}
					break
				}
				v68 = v64
				v69 = v55
			} else {
				v68 = l1
				v69 = l2
			}
			if base.Ui32(int32(10)) <= base.Ui32(v68) {
				v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68<<(uint(int32(1))%32))), 16601714, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v31-int32(2))), 0, 2))) = uint16(v81)
				v155 = l0
			} else {
				v87 = v68 | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v31-int32(1))), 0, 1))) = uint8(v87)
				v155 = l0
			}
			m.G0 = v10 + int32(16)
			return v155
		}
	}
}
func F__ZN3fmt3v126detail4nodeIvED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16601180)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	if v5 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		m.T0[v9].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			if l0 == int32(0) {
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v15 == int32(0) {
				} else {
					v19 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v22 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v19))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	} else {
		if l0 == int32(0) {
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v15 == int32(0) {
			} else {
				v19 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v22 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v19))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
