package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11ha_innobase10index_prevEPh(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN11ha_innobase13general_fetchEPhjj(m, l0, l1, int32(2), int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN11ha_innobase10start_stmtEP3THD13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v189 int64
	_ = v189
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v268 int64
	_ = v268
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v357 int32
	_ = v357
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int64
	_ = v400
	var v403 int32
	_ = v403
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int64
	_ = v471
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v492 int32
	_ = v492
	var v505 int32
	_ = v505
	v13 = F__ZL16check_trx_existsP3THD(m, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v13 != v18 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v17, v13)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v23 = v17
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = l1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v28 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(112), 4)))))
	switch v28 {
	case 0:
		goto L10
	default:
		v492 = int32(200)
		goto L8
	case 2:
		goto L9
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v23 = v22
	goto L5
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8729389), int32(8706166), int32(16585))
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L1
	} else {
		goto L108
	}
L8:
	;
	return v492
L9:
	;
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1560, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v31
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 1))) = uint8(v31)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v42 & int32(-9)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 188, 1))) = uint8(v31)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 224, 4)))
	if v50 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v29 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1594, 1))) = uint8(v29)
	goto L9
L11:
	;
	v51 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 224, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 228, 4))) = v51
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = v57&int32(-97) | int32(64)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v64 = v63
	goto L13
L12:
	;
	v64 = v49
	goto L13
L13:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 220, 4)))
	if v65 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 220, 4))) = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v69&int32(-97) | int32(64)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1432, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v34-int32(5)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4))) = v283 | int32(1)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4)))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 37, 1))))
	if v289&int32(64) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L18:
	;
	v161 = v76 & int32(96)
	if v161 == int32(64) {
		goto L37
	} else {
		goto L38
	}
L19:
	;
	switch int32(base.Ui32(v76)>>(uint(int32(5))%32)) & int32(3) {
	case 0:
		goto L18
	default:
		goto L20
	case 3:
		goto L17
	}
L20:
	;
	if v76&int32(24) != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 4)))
	v89 = v26 + int32(1756)
	if v87 == v89 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v94 = v87
	goto L23
L23:
	;
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 8)))
	if v103 < int64(0) {
		goto L17
	} else {
		goto L25
	}
L24:
	;
	goto L18
L25:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
	if v106 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v138 != v89 {
		v94 = v138
		goto L23
	} else {
		goto L36
	}
L27:
	;
	v111 = v106
	goto L30
L28:
	;
	goto L29
L29:
	;
	v123 = v94
	goto L33
L30:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	if v119 != 0 {
		v111 = v119
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v138 = v111
	goto L26
L33:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v123 != v133 {
		v123 = v132
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v138 = v132
	goto L26
L35:
	;
	goto L34
L36:
	;
	goto L24
L37:
	;
	v164 = F__ZN5trx_t21bulk_insert_apply_lowEv(m, v26)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L1
	} else {
		goto L40
	}
L38:
	;
	v169 = v161
	v170 = v76
	goto L39
L39:
	;
	if v169 != int32(96) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1432, 1))))
	v169 = v166 & int32(96)
	v170 = v166
	goto L39
L41:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 4)))
	v175 = v26 + int32(1756)
	if v173 != v175 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v259 = v170
	goto L43
L43:
	;
	v266 = v259 & int32(159)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1432, 1))) = uint8(v266)
	v268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1520, 8))) = v268
	goto L17
L44:
	;
	v180 = v173
	goto L47
L45:
	;
	v244 = v170
	v250 = v169
	goto L46
L46:
	;
	if v250 == int32(0) {
		goto L17
	} else {
		goto L60
	}
L47:
	;
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 8))) = v189 & int64(9223372036854775807)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	if v193 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1432, 1))))
	v244 = v235
	v250 = v235 & int32(96)
	goto L46
L49:
	;
	if v225 != v175 {
		v180 = v225
		goto L47
	} else {
		goto L59
	}
L50:
	;
	v198 = v193
	goto L53
L51:
	;
	goto L52
L52:
	;
	v210 = v180
	goto L56
L53:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	if v206 != 0 {
		v198 = v206
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v225 = v198
	goto L49
L56:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v210 != v220 {
		v210 = v219
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v225 = v219
	goto L49
L58:
	;
	goto L57
L59:
	;
	goto L48
L60:
	;
	v259 = v244
	goto L43
L61:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1620, 1))))
	if v320 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L62:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1620, 1))))
	if v294 != int32(1) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 100, 4)))
	if v297 != int32(5) {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	switch v34 - int32(4) {
	case 0, 1, 3, 36:
		goto L65
	default:
		goto L61
	}
L65:
	;
	F__ZN11ha_innobase29init_table_handle_for_HANDLEREv(m, l0)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v305 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 100, 4))) = v305
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 108, 4))) = v305
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v311 = F__Z14row_lock_tableP14row_prebuilt_t(m, v310)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L1
	} else {
		goto L67
	}
L67:
	;
	if v311 == int32(0) {
		goto L61
	} else {
		goto L68
	}
L68:
	;
	v316 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v311, int32(0), l1)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L1
	} else {
		goto L69
	}
L69:
	;
	return v316
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 100, 4))) = v346
	v348 = int32(0)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1764, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))) = uint8(v348)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 8)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	goto L83
L71:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v345 = v323
	v346 = int32(3)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v325 = int32(0)
	if base.B2i32(v34 == v325)&base.B2i32(l2 == int32(3)) == v325 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 108, 4)))
	if v342 == int32(7) {
		goto L7
	} else {
		goto L79
	}
L75:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v340 = v332
	goto L74
L76:
	;
	goto L77
L77:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1432, 1))))
	v336 = int32(3)
	if v335&v336 != v336 {
		v345 = v333
		v346 = int32(5)
		goto L70
	} else {
		goto L78
	}
L78:
	;
	v340 = v333
	goto L74
L79:
	;
	v345 = v340
	v346 = v342
	goto L70
L80:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1433, 1))))
	if v417 != 0 {
		v492 = v348
		goto L8
	} else {
		goto L93
	}
L81:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v377 = l1 + v374<<(uint(int32(5))%32)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(0))), 7560, 4)))
	if v381 != 0 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	v371 = v357 + int32(20)
	goto L81
L86:
	;
	goto L80
L87:
	;
	v383 = v377 + int32(7556)
	v384 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 1))) = uint8(v384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4))) = v352
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = v387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4))) = v383
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 40, 4)))
	v394 = v390 | base.B2i32(v391 == v384)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v394)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 44, 4)))
	if v397 == int32(-1) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 68, 8))) = v400
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 64, 4))) = v403
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 56, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 44, 8))) = int64(85899345921)
	goto L90
L89:
	;
	goto L90
L90:
	;
	if v352 == int32(27471048) {
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10184, 4)))
	if v413 != 0 {
		goto L86
	} else {
		goto L92
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10184, 4))) = int32(0)
	goto L86
L93:
	;
	v418 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1433, 1))) = uint8(v418)
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
	if v420&int32(24) == int32(0) {
		v492 = v348
		goto L8
	} else {
		goto L94
	}
L94:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	goto L97
L95:
	;
	v492 = v348
	goto L8
L96:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v448 = l1 + v445<<(uint(int32(5))%32)
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(12))), 7560, 4)))
	if v452 != 0 {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	v430 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v429 | v430
	v434 = v428 + int32(4)
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10360, 1))))
	if v435 != v430 {
		goto L96
	} else {
		goto L100
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v429 | int32(8193)
	goto L96
L101:
	;
	goto L95
L102:
	;
	v454 = v448 + int32(7568)
	v455 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 8, 1))) = uint8(v455)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4))) = v352
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v458
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 4, 4))) = v454
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 40, 4)))
	v465 = v461 | base.B2i32(v462 == v455)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))) = uint8(v465)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 44, 4)))
	if v468 == int32(-1) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 68, 8))) = v471
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 64, 4))) = v474
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 56, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 44, 8))) = int64(85899345921)
	goto L105
L104:
	;
	goto L105
L105:
	;
	if v352 == int32(27471048) {
		goto L101
	} else {
		goto L106
	}
L106:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10184, 4)))
	if v484 != 0 {
		goto L101
	} else {
		goto L107
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10184, 4))) = int32(0)
	goto L101
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11ha_innobase13general_fetchEPhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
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
	var v123 int32
	_ = v123
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v16 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v14, int32(112), 4)))))
	if v16 == int32(2) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 38, 1))))
		if v24&int32(128) != 0 {
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 49, 1))))
			if v27&int32(8) == int32(0) {
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
				if v107 != 0 {
					v108 = int32(192)
				} else {
					v108 = int32(155)
				}
				v123 = v108
			} else {
				v123 = int32(126)
			}
			m.G0 = v11 + int32(32)
			return v123
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			if v34 != 0 {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
				if v36 != 0 {
					v37 = v34
				} else {
					v37 = int32(0)
				}
				v38 = v37
			} else {
				v38 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = v38
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v42 = F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm(m, l1, int32(0), v41, l3, l2)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				v96 = int32(m.ExcTag)
				v97 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
				{
					m.ExcTag = uint32(v96)
					m.ExcVals[0] = uint64(v97)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				switch v42 - int32(40) {
				case 0:
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
					v59 = int32(2)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 352, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v62
					F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v58, v59, int32(1814), v11)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						v96 = int32(m.ExcTag)
						v97 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
						{
							m.ExcTag = uint32(v96)
							m.ExcVals[0] = uint64(v97)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v114 = l0 + int32(8)
						v115 = v59
						v116 = int32(194)
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
						v123 = v116
						m.G0 = v11 + int32(32)
						return v123
					}
				case 1:
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
					v72 = int32(2)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 352, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v75
					F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v71, v72, int32(1812), v11+int32(16))
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						v96 = int32(m.ExcTag)
						v97 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
						{
							m.ExcTag = uint32(v96)
							m.ExcVals[0] = uint64(v97)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v114 = l0 + int32(8)
						v115 = v72
						v116 = int32(194)
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
						v123 = v116
						m.G0 = v11 + int32(32)
						return v123
					}
				default:
					switch v42 - int32(1500) {
					case 0:
						v111 = int32(137)
						v112 = l0 + int32(8)
						v114 = v112
						v115 = int32(2)
						v116 = v111
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
						v123 = v116
						m.G0 = v11 + int32(32)
						return v123
					case 1:
						v111 = int32(137)
						v112 = l0 + int32(8)
						v114 = v112
						v115 = int32(2)
						v116 = v111
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
						v123 = v116
						m.G0 = v11 + int32(32)
						return v123
					default:
						if v42 != 0 {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
							v92 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v42, v88&int32(16383), v91)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								v96 = int32(m.ExcTag)
								v97 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
								{
									m.ExcTag = uint32(v96)
									m.ExcVals[0] = uint64(v97)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								v111 = v92
								v112 = l0 + int32(8)
								v114 = v112
								v115 = int32(2)
								v116 = v111
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
								v123 = v116
								m.G0 = v11 + int32(32)
								return v123
							}
						} else {
							v50 = int32(0)
							v114 = l0 + int32(8)
							v115 = v50
							v116 = v50
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
							v123 = v116
							m.G0 = v11 + int32(32)
							return v123
						}
					}
				}
			}
		}
	} else {
		if v16 == int32(0) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 38, 1))))
			if v24&int32(128) != 0 {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 49, 1))))
				if v27&int32(8) == int32(0) {
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
					if v107 != 0 {
						v108 = int32(192)
					} else {
						v108 = int32(155)
					}
					v123 = v108
				} else {
					v123 = int32(126)
				}
				m.G0 = v11 + int32(32)
				return v123
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
				if v34 != 0 {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
					if v36 != 0 {
						v37 = v34
					} else {
						v37 = int32(0)
					}
					v38 = v37
				} else {
					v38 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = v38
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v42 = F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm(m, l1, int32(0), v41, l3, l2)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v96 = int32(m.ExcTag)
					v97 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
					{
						m.ExcTag = uint32(v96)
						m.ExcVals[0] = uint64(v97)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					switch v42 - int32(40) {
					case 0:
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
						v59 = int32(2)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 352, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v62
						F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v58, v59, int32(1814), v11)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							v96 = int32(m.ExcTag)
							v97 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
							{
								m.ExcTag = uint32(v96)
								m.ExcVals[0] = uint64(v97)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v114 = l0 + int32(8)
							v115 = v59
							v116 = int32(194)
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
							v123 = v116
							m.G0 = v11 + int32(32)
							return v123
						}
					case 1:
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
						v72 = int32(2)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 352, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v75
						F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v71, v72, int32(1812), v11+int32(16))
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							v96 = int32(m.ExcTag)
							v97 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
							{
								m.ExcTag = uint32(v96)
								m.ExcVals[0] = uint64(v97)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v114 = l0 + int32(8)
							v115 = v72
							v116 = int32(194)
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
							v123 = v116
							m.G0 = v11 + int32(32)
							return v123
						}
					default:
						switch v42 - int32(1500) {
						case 0:
							v111 = int32(137)
							v112 = l0 + int32(8)
							v114 = v112
							v115 = int32(2)
							v116 = v111
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
							v123 = v116
							m.G0 = v11 + int32(32)
							return v123
						case 1:
							v111 = int32(137)
							v112 = l0 + int32(8)
							v114 = v112
							v115 = int32(2)
							v116 = v111
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
							v123 = v116
							m.G0 = v11 + int32(32)
							return v123
						default:
							if v42 != 0 {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
								v92 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v42, v88&int32(16383), v91)
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									v96 = int32(m.ExcTag)
									v97 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
									{
										m.ExcTag = uint32(v96)
										m.ExcVals[0] = uint64(v97)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									v111 = v92
									v112 = l0 + int32(8)
									v114 = v112
									v115 = int32(2)
									v116 = v111
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
									v123 = v116
									m.G0 = v11 + int32(32)
									return v123
								}
							} else {
								v50 = int32(0)
								v114 = l0 + int32(8)
								v115 = v50
								v116 = v50
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 472, 4))) = v115
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1468, 4))) = int32(0)
								v123 = v116
								m.G0 = v11 + int32(32)
								return v123
							}
						}
					}
				}
			}
		} else {
			v123 = int32(200)
			m.G0 = v11 + int32(32)
			return v123
		}
	}
}
func F__ZN11ha_innobase18get_auto_incrementEyyyPyS0_(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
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
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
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
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v136 int64
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
		if v16 != 0 {
			v19 = v16
		} else {
			v18 = F__current_thd(m)
			mBase = m.M
			v19 = v18
		}
	} else {
		v18 = F__current_thd(m)
		mBase = m.M
		v19 = v18
	}
	v20 = F__ZL16check_trx_existsP3THD(m, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
		if v20 != v23 {
			F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v22, v20)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v19
				v28 = F__ZN11ha_innobase21innobase_lock_autoincEv(m, l0)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 216, 4))) = v28
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 216, 4)))
					if v33 != 0 {
						v119 = v33
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
						v128 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v119, v124&int32(16383), v127)
						mBase = m.M
						v129 = m.ExcPending
						if v129 != 0 {
							return
						} else {
							return
						}
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
						v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(320))), 0, 8)))
						if v37 == int64(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 216, 4))) = int32(45)
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
							v46 = F___pthread_mutex_unlock(m, v43+int32(256))
							mBase = m.M
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 216, 4)))
							if v51 != 0 {
								v119 = v51
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
								v128 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v119, v124&int32(16383), v127)
								mBase = m.M
								v129 = m.ExcPending
								if v129 != 0 {
									return
								} else {
									return
								}
							} else {
								v53 = int64(0)
								v54 = v50
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 128, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 504, 4)))
								v61 = m.T0[v60].(func(*base.Module, int32) int64)(m, v58)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return
								} else {
									if base.Ui64(l2) < base.Ui64(int64(2)) {
										v83 = v53
									} else {
										if base.Ui64(v53^int64(-1)) < base.Ui64(l2) {
											v83 = v53
										} else {
											if base.Ui64(v61) <= base.Ui64(v53) {
												v83 = v53
											} else {
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
												if v71 == int32(3) {
													v83 = v53
												} else {
													v77 = l2 + (l1 ^ int64(-1)) + v53
													v78 = base.I64_rem_u_s(v77, l2)
													v80 = v77 - v78 + l1
													if base.Ui64(v80) < base.Ui64(v61) {
														v82 = v80
													} else {
														v82 = v53
													}
													v83 = v82
												}
											}
										}
									}
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4)))
									if v85 == int32(0) {
										if l3 == int64(0) {
											v92 = int32(1)
										} else {
											v92 = base.I32_wrap_i64(l3)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))) = v92
										v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										if base.Ui64(v94) < base.Ui64(v83) {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
											v104 = v83
										} else {
											v104 = v94
										}
									} else {
										v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 192, 8)))
										if v98 != int64(0) {
											v104 = v96
										} else {
											if base.Ui64(v83) <= base.Ui64(v96) {
												v104 = v96
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
												v104 = v83
											}
										}
									}
									if base.Ui64(v104) <= base.Ui64(v61) {
										v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v130
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746724, 0, 4)))
										if v133 != 0 {
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
											v136 = F__Z21innobase_next_autoincyyyyy(m, v135, v130, l2, l1, v61)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 192, 8))) = v136
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
												v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 192, 8)))
												v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
												if base.Ui64(v140) < base.Ui64(v141) {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
												} else {
													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
													v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8)))
													if base.Ui64(v140) <= base.Ui64(v146) {
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8))) = v140
													}
												}
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
												v163 = F___pthread_mutex_unlock(m, v160+int32(256))
												mBase = m.M
												return
											}
										} else {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 192, 8))) = int64(0)
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
											v163 = F___pthread_mutex_unlock(m, v160+int32(256))
											mBase = m.M
											return
										}
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 192, 8))) = int64(0)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
										v113 = F___pthread_mutex_unlock(m, v110+int32(256))
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(0)
										return
									}
								}
							}
						} else {
							v53 = v37
							v54 = v32
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 128, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 504, 4)))
							v61 = m.T0[v60].(func(*base.Module, int32) int64)(m, v58)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return
							} else {
								if base.Ui64(l2) < base.Ui64(int64(2)) {
									v83 = v53
								} else {
									if base.Ui64(v53^int64(-1)) < base.Ui64(l2) {
										v83 = v53
									} else {
										if base.Ui64(v61) <= base.Ui64(v53) {
											v83 = v53
										} else {
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
											if v71 == int32(3) {
												v83 = v53
											} else {
												v77 = l2 + (l1 ^ int64(-1)) + v53
												v78 = base.I64_rem_u_s(v77, l2)
												v80 = v77 - v78 + l1
												if base.Ui64(v80) < base.Ui64(v61) {
													v82 = v80
												} else {
													v82 = v53
												}
												v83 = v82
											}
										}
									}
								}
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4)))
								if v85 == int32(0) {
									if l3 == int64(0) {
										v92 = int32(1)
									} else {
										v92 = base.I32_wrap_i64(l3)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))) = v92
									v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
									if base.Ui64(v94) < base.Ui64(v83) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
										v104 = v83
									} else {
										v104 = v94
									}
								} else {
									v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 192, 8)))
									if v98 != int64(0) {
										v104 = v96
									} else {
										if base.Ui64(v83) <= base.Ui64(v96) {
											v104 = v96
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
											v104 = v83
										}
									}
								}
								if base.Ui64(v104) <= base.Ui64(v61) {
									v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v130
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746724, 0, 4)))
									if v133 != 0 {
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										v136 = F__Z21innobase_next_autoincyyyyy(m, v135, v130, l2, l1, v61)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 192, 8))) = v136
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 192, 8)))
											v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
											if base.Ui64(v140) < base.Ui64(v141) {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
											} else {
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
												v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8)))
												if base.Ui64(v140) <= base.Ui64(v146) {
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8))) = v140
												}
											}
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
											v163 = F___pthread_mutex_unlock(m, v160+int32(256))
											mBase = m.M
											return
										}
									} else {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 192, 8))) = int64(0)
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
										v163 = F___pthread_mutex_unlock(m, v160+int32(256))
										mBase = m.M
										return
									}
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 192, 8))) = int64(0)
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
									v113 = F___pthread_mutex_unlock(m, v110+int32(256))
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(0)
									return
								}
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v19
			v28 = F__ZN11ha_innobase21innobase_lock_autoincEv(m, l0)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 216, 4))) = v28
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 216, 4)))
				if v33 != 0 {
					v119 = v33
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
					v128 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v119, v124&int32(16383), v127)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						return
					} else {
						return
					}
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
					v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(320))), 0, 8)))
					if v37 == int64(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 216, 4))) = int32(45)
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
						v46 = F___pthread_mutex_unlock(m, v43+int32(256))
						mBase = m.M
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 216, 4)))
						if v51 != 0 {
							v119 = v51
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
							v128 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v119, v124&int32(16383), v127)
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								return
							} else {
								return
							}
						} else {
							v53 = int64(0)
							v54 = v50
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 128, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 504, 4)))
							v61 = m.T0[v60].(func(*base.Module, int32) int64)(m, v58)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return
							} else {
								if base.Ui64(l2) < base.Ui64(int64(2)) {
									v83 = v53
								} else {
									if base.Ui64(v53^int64(-1)) < base.Ui64(l2) {
										v83 = v53
									} else {
										if base.Ui64(v61) <= base.Ui64(v53) {
											v83 = v53
										} else {
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
											if v71 == int32(3) {
												v83 = v53
											} else {
												v77 = l2 + (l1 ^ int64(-1)) + v53
												v78 = base.I64_rem_u_s(v77, l2)
												v80 = v77 - v78 + l1
												if base.Ui64(v80) < base.Ui64(v61) {
													v82 = v80
												} else {
													v82 = v53
												}
												v83 = v82
											}
										}
									}
								}
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4)))
								if v85 == int32(0) {
									if l3 == int64(0) {
										v92 = int32(1)
									} else {
										v92 = base.I32_wrap_i64(l3)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))) = v92
									v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
									if base.Ui64(v94) < base.Ui64(v83) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
										v104 = v83
									} else {
										v104 = v94
									}
								} else {
									v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 192, 8)))
									if v98 != int64(0) {
										v104 = v96
									} else {
										if base.Ui64(v83) <= base.Ui64(v96) {
											v104 = v96
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
											v104 = v83
										}
									}
								}
								if base.Ui64(v104) <= base.Ui64(v61) {
									v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v130
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746724, 0, 4)))
									if v133 != 0 {
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										v136 = F__Z21innobase_next_autoincyyyyy(m, v135, v130, l2, l1, v61)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 192, 8))) = v136
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 192, 8)))
											v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
											if base.Ui64(v140) < base.Ui64(v141) {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
											} else {
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
												v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8)))
												if base.Ui64(v140) <= base.Ui64(v146) {
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8))) = v140
												}
											}
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
											v163 = F___pthread_mutex_unlock(m, v160+int32(256))
											mBase = m.M
											return
										}
									} else {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 192, 8))) = int64(0)
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
										v163 = F___pthread_mutex_unlock(m, v160+int32(256))
										mBase = m.M
										return
									}
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 192, 8))) = int64(0)
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
									v113 = F___pthread_mutex_unlock(m, v110+int32(256))
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(0)
									return
								}
							}
						}
					} else {
						v53 = v37
						v54 = v32
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 128, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 504, 4)))
						v61 = m.T0[v60].(func(*base.Module, int32) int64)(m, v58)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return
						} else {
							if base.Ui64(l2) < base.Ui64(int64(2)) {
								v83 = v53
							} else {
								if base.Ui64(v53^int64(-1)) < base.Ui64(l2) {
									v83 = v53
								} else {
									if base.Ui64(v61) <= base.Ui64(v53) {
										v83 = v53
									} else {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
										if v71 == int32(3) {
											v83 = v53
										} else {
											v77 = l2 + (l1 ^ int64(-1)) + v53
											v78 = base.I64_rem_u_s(v77, l2)
											v80 = v77 - v78 + l1
											if base.Ui64(v80) < base.Ui64(v61) {
												v82 = v80
											} else {
												v82 = v53
											}
											v83 = v82
										}
									}
								}
							}
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4)))
							if v85 == int32(0) {
								if l3 == int64(0) {
									v92 = int32(1)
								} else {
									v92 = base.I32_wrap_i64(l3)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))) = v92
								v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
								if base.Ui64(v94) < base.Ui64(v83) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
									v104 = v83
								} else {
									v104 = v94
								}
							} else {
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 192, 8)))
								if v98 != int64(0) {
									v104 = v96
								} else {
									if base.Ui64(v83) <= base.Ui64(v96) {
										v104 = v96
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v83
										v104 = v83
									}
								}
							}
							if base.Ui64(v104) <= base.Ui64(v61) {
								v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1560, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v130
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746724, 0, 4)))
								if v133 != 0 {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
									v136 = F__Z21innobase_next_autoincyyyyy(m, v135, v130, l2, l1, v61)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 192, 8))) = v136
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 192, 8)))
										v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										if base.Ui64(v140) < base.Ui64(v141) {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
											v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8)))
											if base.Ui64(v140) <= base.Ui64(v146) {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 8))) = v140
											}
										}
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
										v163 = F___pthread_mutex_unlock(m, v160+int32(256))
										mBase = m.M
										return
									}
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 192, 8))) = int64(0)
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 208, 8))) = l1
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = l2
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
									v163 = F___pthread_mutex_unlock(m, v160+int32(256))
									mBase = m.M
									return
								}
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 192, 8))) = int64(0)
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
								v113 = F___pthread_mutex_unlock(m, v110+int32(256))
								mBase = m.M
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(0)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN11ha_innobase20get_foreign_key_listEP3THDP4ListI19st_foreign_key_infoE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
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
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v14 = F__ZL16check_trx_existsP3THD(m, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	if v10 != 0 {
		v13 = v10
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v12 = F__current_thd(m)
	mBase = m.M
	v13 = v12
	goto L2
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v14 != v19 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v18, v14)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v24 = v18
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v13
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1428, 4))) = int32(8457862)
	goto L13
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v24 = v23
	goto L11
L13:
	;
	v31 = int32(0)
	v35 = base.AtomicRmwCmpxchg32(m, int32(18741824), v31, v31, int32(2147483647))
	goto L17
L14:
	;
	if v35 != 0 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	goto L14
L17:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 180, 4)))
	if v44 != v43+int32(184) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L22
L24:
	;
	v51 = v44
	goto L27
L25:
	;
	goto L26
L26:
	;
	goto L52
L27:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	v56 = F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t(m, l1, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v91 != 0 {
		goto L42
	} else {
		goto L43
	}
L30:
	;
	if v56 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	goto L32
L32:
	;
	v60 = m.G1
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(372))), 0, 4)))
	goto L35
L33:
	;
	if v65 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L7
	} else {
		goto L37
	}
L35:
	;
	v65 = F_thd_alloc(m, v63, int32(8))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(0)
	goto L29
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(18586424)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v65
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v86 + int32(1)
	goto L29
L41:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if v113 != v118+int32(184) {
		v51 = v113
		goto L27
	} else {
		goto L51
	}
L42:
	;
	v96 = v91
	goto L45
L43:
	;
	goto L44
L44:
	;
	v103 = v51
	goto L48
L45:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if v99 != 0 {
		v96 = v99
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v113 = v96
	goto L41
L48:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v103 != v108 {
		v103 = v107
		goto L48
	} else {
		goto L50
	}
L49:
	;
	v113 = v107
	goto L41
L50:
	;
	goto L49
L51:
	;
	goto L28
L52:
	;
	v129 = int32(18741824)
	goto L56
L53:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 1428, 4))) = int32(8953159)
	return int32(0)
L55:
	;
	goto L53
L56:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v141 = int32(1)
	v145 = v140 & int32(2147483647)
	if v145 != v141 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v152 != 0 {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v148 = v140 - v141
	goto L60
L59:
	;
	v148 = int32(0)
	goto L60
L60:
	;
	if v145 != int32(2147483647) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v152 = v148
	goto L63
L62:
	;
	v152 = int32(0)
	goto L63
L63:
	;
	v154 = base.AtomicRmwCmpxchg32(m, v129, int32(0), v140, v152)
	if v154 != v140 {
		goto L56
	} else {
		goto L64
	}
L64:
	;
	goto L57
L65:
	;
	goto L55
L66:
	;
	v156 = int32(0)
	if base.B2i32(v139 == v156)&base.B2i32(v156 <= v140) != 0 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	F___wasilibc_futex_wake_wasix(m, v129, v145)
	mBase = m.M
	goto L65
}
func F__ZN11ha_innobase21is_innodb_strict_modeEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755804, 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755812, 0, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l0, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		return base.B2i32(v10 != int32(0))
	}
}
func F__ZN11ha_innobase26check_if_incompatible_dataEP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int64
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int64
	_ = v135
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v15 = v13 + int32(280)
	v17 = int32(0)
	v21 = base.AtomicRmwCmpxchg32(m, v15, v17, v17, int32(2147483647))
	if v21 != 0 {
		F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v15)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			v33 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v31, int32(216), 4)))))
			if v33&int32(1) == int32(0) {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
				v43 = int32(0)
				v45 = int32(12288)
				if base.B2i32(v40&int32(16384) == v43)&base.B2i32(v40&v45 != v45) == v43 {
					v52 = int32(21)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v39, int32(216), 4))), uint32(v52))
					v70 = int32(1)
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
					v66 = int32(base.Ui32(v56)>>(uint(int32(11))%32))&int32(6) | v61<<(uint(int32(3))%32)&int32(24)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v39, int32(216), 4))), uint32(v66))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
					v70 = v69
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 228, 4))) = v70
			} else {
			}
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
			v77 = v75 + int32(280)
			for {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
				v89 = int32(1)
				v93 = v88 & int32(2147483647)
				if v93 != v89 {
					v96 = v88 - v89
				} else {
					v96 = int32(0)
				}
				if v93 != int32(2147483647) {
					v100 = v96
				} else {
					v100 = int32(0)
				}
				v102 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v88, v100)
				if v102 != v88 {
					continue
				} else {
					break
				}
				break
			}
			if v100 != 0 {
			} else {
				v104 = int32(0)
				if base.B2i32(v87 == v104)&base.B2i32(v104 <= v88) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v77, v93)
					mBase = m.M
				}
			}
			v113 = int32(1)
			if l2 != v113 {
				v139 = v113
				return v139
			} else {
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
				if v116&int32(1) != 0 {
					v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
					if v119 != int64(0) {
						v139 = v113
						return v139
					} else {
						if v116&int32(32768) != 0 {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
							v125 = F__ZNK11ha_innobase12get_row_typeEv(m, l0)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								return int32(0)
							} else {
								if v124 != v125 {
									v139 = v113
								} else {
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
									v129 = v128
									if v129&int32(524288) != 0 {
										v139 = v113
									} else {
										v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
										v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
										if v132 != v133 {
											v139 = v113
										} else {
											v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
											v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
											v139 = base.B2i32(v135 != v136)
										}
									}
								}
								return v139
							}
						} else {
							v129 = v116
							if v129&int32(524288) != 0 {
								v139 = v113
							} else {
								v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
								v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
								if v132 != v133 {
									v139 = v113
								} else {
									v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
									v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									v139 = base.B2i32(v135 != v136)
								}
							}
							return v139
						}
					}
				} else {
					if v116&int32(32768) != 0 {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
						v125 = F__ZNK11ha_innobase12get_row_typeEv(m, l0)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							if v124 != v125 {
								v139 = v113
							} else {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
								v129 = v128
								if v129&int32(524288) != 0 {
									v139 = v113
								} else {
									v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
									if v132 != v133 {
										v139 = v113
									} else {
										v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
										v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
										v139 = base.B2i32(v135 != v136)
									}
								}
							}
							return v139
						}
					} else {
						v129 = v116
						if v129&int32(524288) != 0 {
							v139 = v113
						} else {
							v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
							v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
							if v132 != v133 {
								v139 = v113
							} else {
								v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
								v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
								v139 = base.B2i32(v135 != v136)
							}
						}
						return v139
					}
				}
			}
		}
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
		v33 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v31, int32(216), 4)))))
		if v33&int32(1) == int32(0) {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
			v43 = int32(0)
			v45 = int32(12288)
			if base.B2i32(v40&int32(16384) == v43)&base.B2i32(v40&v45 != v45) == v43 {
				v52 = int32(21)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v39, int32(216), 4))), uint32(v52))
				v70 = int32(1)
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
				v66 = int32(base.Ui32(v56)>>(uint(int32(11))%32))&int32(6) | v61<<(uint(int32(3))%32)&int32(24)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v39, int32(216), 4))), uint32(v66))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
				v70 = v69
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 228, 4))) = v70
		} else {
		}
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
		v77 = v75 + int32(280)
		for {
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
			v89 = int32(1)
			v93 = v88 & int32(2147483647)
			if v93 != v89 {
				v96 = v88 - v89
			} else {
				v96 = int32(0)
			}
			if v93 != int32(2147483647) {
				v100 = v96
			} else {
				v100 = int32(0)
			}
			v102 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v88, v100)
			if v102 != v88 {
				continue
			} else {
				break
			}
			break
		}
		if v100 != 0 {
		} else {
			v104 = int32(0)
			if base.B2i32(v87 == v104)&base.B2i32(v104 <= v88) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v77, v93)
				mBase = m.M
			}
		}
		v113 = int32(1)
		if l2 != v113 {
			v139 = v113
			return v139
		} else {
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
			if v116&int32(1) != 0 {
				v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
				if v119 != int64(0) {
					v139 = v113
					return v139
				} else {
					if v116&int32(32768) != 0 {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
						v125 = F__ZNK11ha_innobase12get_row_typeEv(m, l0)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							if v124 != v125 {
								v139 = v113
							} else {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
								v129 = v128
								if v129&int32(524288) != 0 {
									v139 = v113
								} else {
									v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
									if v132 != v133 {
										v139 = v113
									} else {
										v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
										v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
										v139 = base.B2i32(v135 != v136)
									}
								}
							}
							return v139
						}
					} else {
						v129 = v116
						if v129&int32(524288) != 0 {
							v139 = v113
						} else {
							v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
							v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
							if v132 != v133 {
								v139 = v113
							} else {
								v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
								v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
								v139 = base.B2i32(v135 != v136)
							}
						}
						return v139
					}
				}
			} else {
				if v116&int32(32768) != 0 {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
					v125 = F__ZNK11ha_innobase12get_row_typeEv(m, l0)
					mBase = m.M
					v126 = m.ExcPending
					if v126 != 0 {
						return int32(0)
					} else {
						if v124 != v125 {
							v139 = v113
						} else {
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
							v129 = v128
							if v129&int32(524288) != 0 {
								v139 = v113
							} else {
								v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
								v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
								if v132 != v133 {
									v139 = v113
								} else {
									v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
									v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									v139 = base.B2i32(v135 != v136)
								}
							}
						}
						return v139
					}
				} else {
					v129 = v116
					if v129&int32(524288) != 0 {
						v139 = v113
					} else {
						v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
						v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
						if v132 != v133 {
							v139 = v113
						} else {
							v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
							v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
							v139 = base.B2i32(v135 != v136)
						}
					}
					return v139
				}
			}
		}
	}
}
func F__ZN11ha_innobase27multi_range_read_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int64 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4))) = l0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4)))
	if v14 != int32(5) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v17 | int32(64)
	} else {
	}
	v23 = F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m, l0+int32(1240), l1, l2, l3, l5, l6, l7, l8)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int64(0)
	} else {
		return v23
	}
}
func F__ZN11ha_innobase28discard_or_import_tablespaceEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v255 int32
	_ = v255
	var v287 int32
	_ = v287
	var v291 int64
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v339 int64
	_ = v339
	var v341 int32
	_ = v341
	var v343 int64
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int64
	_ = v351
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int64
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v442 int32
	_ = v442
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int64
	_ = v573
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int64
	_ = v623
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v688 int64
	_ = v688
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v745 int64
	_ = v745
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v767 int32
	_ = v767
	var v768 int64
	_ = v768
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v784 int64
	_ = v784
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v828 int32
	_ = v828
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v849 int32
	_ = v849
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v908 int32
	_ = v908
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v952 int64
	_ = v952
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v995 int32
	_ = v995
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1009 int32
	_ = v1009
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1049 int32
	_ = v1049
	var v1053 int32
	_ = v1053
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1075 int32
	_ = v1075
	var v1079 int32
	_ = v1079
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	v16 = m.G0
	v18 = v16 - int32(208)
	m.G0 = v18
	goto L4
L1:
	;
	m.G0 = v18 + int32(208)
	return v1102
L2:
	;
	v1102 = int32(165)
	goto L1
L3:
	;
	if v44&int32(16384) != 0 {
		goto L22
	} else {
		goto L23
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v21 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L20
	} else {
		goto L21
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v24, int32(1), int32(1836), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	v34 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v32, int32(112), 4)))))
	if v34 != int32(2) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v1102 = int32(165)
	goto L1
L11:
	;
	if v34 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
	if v44&int32(30) == int32(0) {
		goto L3
	} else {
		goto L17
	}
L14:
	;
	v1102 = int32(200)
	goto L1
L15:
	;
	goto L16
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v40 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1594, 1))) = uint8(v40)
	goto L13
L17:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746728, 0, 1))))
	if v50 == int32(0) {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v53, int32(1), int32(4047), int32(0))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	goto L2
L20:
	;
	return int32(0)
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1464, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v73, int32(2), int32(3007), int32(0))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	if v81 == v83 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v1102 = int32(164)
	goto L1
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1464, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v86
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v85, int32(2), int32(1809), v18)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L20
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	F__Z28trx_start_if_not_started_lowP5trx_tb(m, v80, int32(1))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L20
	} else {
		goto L30
	}
L29:
	;
	v1102 = int32(164)
	goto L1
L30:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v98 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1438, 1))) = uint8(v98)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	v105 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v101, v102, int32(3), int32(0))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L20
	} else {
		goto L33
	}
L31:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 4, 4)))
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093)), 36, 4)))
	v1098 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v1079, v1094&int32(16383), int32(0))
	mBase = m.M
	v1099 = m.ExcPending
	if v1099 != 0 {
		goto L20
	} else {
		goto L298
	}
L32:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 36, 4)))
	v124 = v122 & int32(8388608)
	if l1 != 0 {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	if v105 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v111 = F__Z15lock_sys_tablesP5trx_t(m, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L20
	} else {
		goto L37
	}
L35:
	;
	v115 = v105
	goto L36
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
	F__ZN5trx_t6commitEv(m, v117)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L20
	} else {
		goto L39
	}
L37:
	;
	if v111 == int32(0) {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	v115 = v111
	goto L36
L39:
	;
	v1079 = v115
	goto L31
L40:
	;
	if v124 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if v124 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L43:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1464, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v127
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v126, int32(1), int32(1812), v18+int32(48))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L20
	} else {
		goto L46
	}
L44:
	;
	v138 = v120
	v139 = v121
	goto L45
L45:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4)))
	v141 = m.G0
	v143 = v141 - int32(16)
	m.G0 = v143
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 36, 4)))
	v147 = v145 & int32(98304)
	if v147 != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	v138 = v135
	v139 = v136
	goto L45
L47:
	;
	m.G0 = v143 + int32(16)
	v1079 = v908
	goto L31
L48:
	;
	v857 = F__ZN5trx_t8rollbackEPKy(m, v140, int32(0))
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L20
	} else {
		goto L227
	}
L49:
	;
	v838 = base.AtomicRmwSub32(m, int32(80), int32(27587008), int32(1))
	F__Z22fts_optimize_add_tableP12dict_table_t(m, v139)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L20
	} else {
		goto L226
	}
L50:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, v139)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L20
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	goto L57
L53:
	;
	F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m, v139, int32(0))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L20
	} else {
		goto L54
	}
L54:
	;
	v153 = F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m, v140, v139)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L20
	} else {
		goto L55
	}
L55:
	;
	if v153 != 0 {
		v828 = v153
		goto L49
	} else {
		goto L56
	}
L56:
	;
	goto L52
L57:
	;
	v158 = int32(0)
	v162 = base.AtomicRmwCmpxchg32(m, int32(18741824), v158, v158, int32(2147483647))
	goto L61
L58:
	;
	if v162 != 0 {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	goto L58
L61:
	;
	goto L63
L63:
	;
	goto L60
L64:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L20
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1428, 4))) = int32(8659215)
	v171 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1438, 2))) = uint16(v171)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v174 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L66
L68:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 4)))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	v791 = F___pthread_mutex_lock(m, int32(27619004))
	mBase = m.M
	F_rewind(m, v789)
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L20
	} else {
		goto L218
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 28, 4))) = int32(0)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 36, 4))) = v287 | int32(8912896)
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
	v293 = F__Z32row_import_update_discarded_flagP5trx_tyb(m, v140, v291, int32(1))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L20
	} else {
		goto L90
	}
L70:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1432, 1))))
	if v175&int32(8) == int32(0) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 192, 4)))
	v182 = v139 + int32(196)
	if v180 == v182 {
		v255 = v180
		goto L72
	} else {
		goto L73
	}
L72:
	;
	if v255 != v182 {
		goto L68
	} else {
		goto L88
	}
L73:
	;
	v185 = v180
	goto L74
L74:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 36, 4)))
	if v200 != v201 {
		v255 = v185
		goto L72
	} else {
		goto L76
	}
L75:
	;
	v255 = v239
	goto L72
L76:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	if v203 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v239 != v182 {
		v185 = v239
		goto L74
	} else {
		goto L87
	}
L78:
	;
	v206 = v203
	goto L81
L79:
	;
	goto L80
L80:
	;
	v221 = v185
	goto L84
L81:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	if v219 != 0 {
		v206 = v219
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v239 = v206
	goto L77
L84:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	if v221 != v236 {
		v221 = v235
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v239 = v235
	goto L77
L86:
	;
	goto L85
L87:
	;
	goto L75
L88:
	;
	goto L69
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8))) = int64(0)
	goto L128
L90:
	;
	if v293 != 0 {
		v491 = v293
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v296 = F__Z28row_import_update_index_rootP5trx_tP12dict_table_tb(m, v140, v139, int32(1))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L20
	} else {
		goto L92
	}
L92:
	;
	if v296 != 0 {
		v491 = v296
		goto L89
	} else {
		goto L93
	}
L93:
	;
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 37, 2))))
	if v298&int32(384) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v301 = F__Z15fts_drop_tablesP5trx_tRK12dict_table_t(m, v140, v139)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L20
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v303 = int32(37)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	if v305 == int32(0) {
		v491 = v303
		goto L89
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 49, 1))))
	if v308&int32(8) != 0 {
		v491 = v303
		goto L89
	} else {
		goto L99
	}
L99:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741876, 0, 4)))
	if v312 == int32(0) {
		v491 = v303
		goto L89
	} else {
		goto L100
	}
L100:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 49, 1))))
	if v315&int32(8) != 0 {
		v491 = v303
		goto L89
	} else {
		goto L101
	}
L101:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	if v319 == int32(0) {
		v491 = v303
		goto L89
	} else {
		goto L102
	}
L102:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 49, 1))))
	if v322&int32(8) != 0 {
		v491 = v303
		goto L89
	} else {
		goto L103
	}
L103:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
	if v326 == int32(0) {
		v491 = v303
		goto L89
	} else {
		goto L104
	}
L104:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 49, 1))))
	if v329&int32(8) != 0 {
		v491 = v303
		goto L89
	} else {
		goto L105
	}
L105:
	;
	v332 = F__Z16pars_info_createv(m)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L20
	} else {
		goto L106
	}
L106:
	;
	v334 = int32(0)
	F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj(m, v140, v143, v334, v334)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L20
	} else {
		goto L107
	}
L107:
	;
	v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v332, int32(8667190), v339)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L20
	} else {
		goto L108
	}
L108:
	;
	v343 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8)))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v332, int32(8666901), v343)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L20
	} else {
		goto L109
	}
L109:
	;
	v347 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v332, int32(8943302), v140)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L20
	} else {
		goto L110
	}
L110:
	;
	if v347 != 0 {
		v491 = v347
		goto L89
	} else {
		goto L111
	}
L111:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	v361 = base.I32_rem_u_s(base.I32_wrap_i64(v351)*int32(31)+base.I32_wrap_i64(int64(base.Ui64(v351)>>(uint(int64(32))%64))), v360)
	v364 = v350 + v361<<(uint(int32(2))%32)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	if v139 != v365 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v368 = v365
	goto L115
L113:
	;
	v387 = v365
	v401 = v364
	goto L114
L114:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4))) = v402
	v404 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4))) = v404
	v407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = v407
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4))) = v404
	v422 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v407)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v407)*int32(31), v412)
	v425 = v410 + v422<<(uint(int32(2))%32)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	if v426 != 0 {
		goto L118
	} else {
		goto L119
	}
L115:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 8, 4)))
	if v382 != v139 {
		v368 = v382
		goto L115
	} else {
		goto L117
	}
L116:
	;
	v387 = v382
	v401 = v368 + int32(8)
	goto L114
L117:
	;
	goto L116
L118:
	;
	v428 = v426
	goto L121
L119:
	;
	v460 = v425
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4))) = v139
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 92, 4)))
	if v462 == int32(0) {
		v491 = v404
		goto L89
	} else {
		goto L124
	}
L121:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 8, 4)))
	if v442 != 0 {
		v428 = v442
		goto L121
	} else {
		goto L123
	}
L122:
	;
	v460 = v428 + int32(8)
	goto L120
L123:
	;
	goto L122
L124:
	;
	v466 = v462
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 20, 4))) = int32(-1)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 60, 4)))
	if v482 != 0 {
		v466 = v482
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v491 = v404
	goto L89
L127:
	;
	goto L126
L128:
	;
	F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m, v140, v143)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v767 = int32(m.ExcTag)
	v768 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v143
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v771 != 0 {
		goto L211
	} else {
		goto L212
	}
L131:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 32, 4)))
	v505 = F__Z21fil_delete_tablespacej(m, v504)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v507 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1439, 1))) = uint8(v507)
	goto L133
L133:
	;
	v509 = int32(18741824)
	goto L137
L134:
	;
	if v505 != int32(-1) {
		goto L149
	} else {
		goto L150
	}
L136:
	;
	goto L134
L137:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v521 = int32(1)
	v525 = v520 & int32(2147483647)
	if v525 != v521 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	if v532 != 0 {
		goto L146
	} else {
		goto L147
	}
L139:
	;
	v528 = v520 - v521
	goto L141
L140:
	;
	v528 = int32(0)
	goto L141
L141:
	;
	if v525 != int32(2147483647) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v532 = v528
	goto L144
L143:
	;
	v532 = int32(0)
	goto L144
L144:
	;
	v534 = base.AtomicRmwCmpxchg32(m, v509, int32(0), v520, v532)
	if v534 != v520 {
		goto L137
	} else {
		goto L145
	}
L145:
	;
	goto L138
L146:
	;
	goto L136
L147:
	;
	v536 = int32(0)
	if base.B2i32(v519 == v536)&base.B2i32(v536 <= v520) != 0 {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	F___wasilibc_futex_wake_wasix(m, v509, v525)
	mBase = m.M
	goto L146
L149:
	;
	v547 = F__Z18os_file_close_funci(m, v505)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L130
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v552 = v550
	goto L153
L152:
	;
	goto L151
L153:
	;
	if v552 == v549 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	if v147 != 0 {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L157
L157:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	v748 = F__Z18os_file_close_funci(m, v747)
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L130
	} else {
		goto L210
	}
L158:
	;
	v570 = base.AtomicRmwSub32(m, int32(80), int32(27587008), int32(1))
	goto L160
L159:
	;
	goto L160
L160:
	;
	v571 = m.G0
	v573 = int64(32)
	goto L161
L161:
	;
	goto L163
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1428, 4))) = int32(8953159)
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v730 == int32(0) {
		v908 = v491
		goto L47
	} else {
		goto L205
	}
L163:
	;
	v596 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v598 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
	if v600 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	if v702&int32(1) != 0 {
		goto L201
	} else {
		goto L202
	}
L165:
	;
	m.ExcPending = 0
	m.G0 = v571
	F__ZSt9terminatev(m)
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L130
	} else {
		goto L200
	}
L166:
	;
	v714 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v716 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L164
L167:
	;
	v702 = int32(0)
	goto L166
L168:
	;
	goto L169
L169:
	;
	v606 = v600
	v609 = int32(0)
	goto L170
L170:
	;
	v621 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v606, int32(180), 4)))))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 184, 4)))
	v623 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 8)))
	if base.Ui64(v623) < base.Ui64(base.I64_extend_i32_u(v504)<<(uint(v573)%64)) {
		goto L174
	} else {
		goto L175
	}
L171:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L172:
	;
	goto L171
L173:
	;
	if v622 != 0 {
		v606 = v622
		v609 = v697
		goto L170
	} else {
		goto L199
	}
L174:
	;
	v697 = v609
	goto L173
L175:
	;
	if base.Ui64(base.I64_extend_i32_u(v504+int32(1))<<(uint(v573)%64)) <= base.Ui64(v623) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	if base.Ui32(int32(-1073741825)) < base.Ui32(v621) {
		v697 = int32(1)
		goto L173
	} else {
		goto L177
	}
L177:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4)))
	if v630 == v606 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v633
	goto L180
L179:
	;
	goto L180
L180:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
	if v636 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	goto L184
L182:
	;
	goto L183
L183:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
	v652 = v606 + v651
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 4, 4)))
	if v653 != 0 {
		goto L190
	} else {
		goto L191
	}
L184:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	m.ExcPending = 0
	m.G0 = v571
	F__ZSt9terminatev(m)
	mBase = m.M
	v649 = m.ExcPending
	if v649 != 0 {
		goto L165
	} else {
		goto L188
	}
L187:
	;
	goto L172
L188:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L189:
	;
	if v660 != 0 {
		goto L193
	} else {
		goto L194
	}
L190:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653+v651)), 0, 4))) = v655
	v660 = v655
	goto L189
L191:
	;
	goto L192
L192:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4))) = v658
	v660 = v658
	goto L189
L193:
	;
	v663 = v660 + v651
	goto L195
L194:
	;
	v663 = int32(18742568)
	goto L195
L195:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 4, 4))) = v664
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 8))) = int64(0)
	v668 = int32(18742568)
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))) = v670 - int32(1)
	v675 = base.AtomicLoad32_16u(m, v606, int32(178))
	v676 = int32(18742564)
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4)))
	v681 = v675 & int32(7)
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v681 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v685 = int32(512) << (uint(v681) % 32)
	goto L198
L197:
	;
	v685 = v684
	goto L198
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4))) = v678 - v685
	v688 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v606, int32(16), 8))), uint64(v688))
	goto L174
L199:
	;
	v702 = v697
	goto L166
L200:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L201:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(1))
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L130
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	goto L162
L204:
	;
	goto L161
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v730
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
	if v730 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v908 = v491
	goto L47
L207:
	;
	F_dlfree(m, v730)
	mBase = m.M
	goto L206
L208:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v738 == int32(0) {
		goto L207
	} else {
		goto L209
	}
L209:
	;
	v742 = F_malloc_usable_size(m, v730)
	mBase = m.M
	v745 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v742))
	goto L207
L210:
	;
	v552 = v552 + int32(4)
	goto L153
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v771
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
	if v771 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L212:
	;
	goto L213
L213:
	;
	{
		m.ExcTag = uint32(v767)
		m.ExcVals[0] = uint64(v768)
		m.ExcPending = 1
	}
	goto L20
L214:
	;
	goto L213
L215:
	;
	F_dlfree(m, v771)
	mBase = m.M
	goto L214
L216:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v777 == int32(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v781 = F_malloc_usable_size(m, v771)
	mBase = m.M
	v784 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v781))
	goto L215
L218:
	;
	F__Z18ut_print_timestampP8_IO_FILE(m, v789)
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L20
	} else {
		goto L219
	}
L219:
	;
	v799 = F_fwrite(m, int32(8925371), int32(23), int32(1), v789)
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		goto L20
	} else {
		goto L220
	}
L220:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v789, v140, v801)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L20
	} else {
		goto L221
	}
L221:
	;
	v807 = F_fwrite(m, int32(8917164), int32(29), int32(1), v789)
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L20
	} else {
		goto L222
	}
L222:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 12, 4)))
	F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v789, v140, v809)
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L20
	} else {
		goto L223
	}
L223:
	;
	F_fputc(m, int32(10), v789)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L20
	} else {
		goto L224
	}
L224:
	;
	v816 = F___pthread_mutex_unlock(m, int32(27619004))
	mBase = m.M
	v817 = int32(38)
	if v147 == int32(0) {
		v849 = v817
		goto L48
	} else {
		goto L225
	}
L225:
	;
	v828 = v817
	goto L49
L226:
	;
	v849 = v828
	goto L48
L227:
	;
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1439, 1))))
	if v859 != int32(1) {
		v908 = v849
		goto L47
	} else {
		goto L228
	}
L228:
	;
	v862 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1439, 1))) = uint8(v862)
	goto L229
L229:
	;
	v864 = int32(18741824)
	goto L233
L230:
	;
	v908 = v849
	goto L47
L232:
	;
	goto L230
L233:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v876 = int32(1)
	v880 = v875 & int32(2147483647)
	if v880 != v876 {
		goto L235
	} else {
		goto L236
	}
L234:
	;
	if v887 != 0 {
		goto L242
	} else {
		goto L243
	}
L235:
	;
	v883 = v875 - v876
	goto L237
L236:
	;
	v883 = int32(0)
	goto L237
L237:
	;
	if v880 != int32(2147483647) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v887 = v883
	goto L240
L239:
	;
	v887 = int32(0)
	goto L240
L240:
	;
	v889 = base.AtomicRmwCmpxchg32(m, v864, int32(0), v875, v887)
	if v889 != v875 {
		goto L233
	} else {
		goto L241
	}
L241:
	;
	goto L234
L242:
	;
	goto L232
L243:
	;
	v891 = int32(0)
	if base.B2i32(v874 == v891)&base.B2i32(v891 <= v875) != 0 {
		goto L242
	} else {
		goto L244
	}
L244:
	;
	F___wasilibc_futex_wake_wasix(m, v864, v880)
	mBase = m.M
	goto L242
L245:
	;
	F__ZN2ib5errorD2Ev(m, v930)
	mBase = m.M
	v1063 = m.ExcPending
	if v1063 != 0 {
		goto L20
	} else {
		goto L296
	}
L246:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	F__Z20trx_commit_for_mysqlP5trx_t(m, v920)
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L20
	} else {
		goto L249
	}
L247:
	;
	goto L248
L248:
	;
	v958 = F__Z20row_import_for_mysqlP12dict_table_tP14row_prebuilt_t(m, v121, v120)
	mBase = m.M
	v959 = m.ExcPending
	if v959 != 0 {
		goto L20
	} else {
		goto L258
	}
L249:
	;
	v924 = v18 - int32(-64)
	base.MemoryFill(m, v924, int32(0), int32(140))
	v930 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v924)
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L20
	} else {
		goto L250
	}
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 204, 4))) = int32(8925778)
	goto L251
L251:
	;
	v936 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v930, v18+int32(204))
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v951 = int32(m.ExcTag)
	v952 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN2ib5errorD2Ev(m, v930)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L20
	} else {
		goto L257
	}
L254:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 4, 4)))
	v942 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v936, v939+int32(12))
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 204, 4))) = int32(8858030)
	v948 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v942, v18+int32(204))
	mBase = m.M
	v949 = m.ExcPending
	if v949 != 0 {
		goto L253
	} else {
		goto L256
	}
L256:
	;
	goto L245
L257:
	;
	{
		m.ExcTag = uint32(v951)
		m.ExcVals[0] = uint64(v952)
		m.ExcPending = 1
	}
	goto L20
L258:
	;
	if v958 != 0 {
		v1079 = v958
		goto L31
	} else {
		goto L259
	}
L259:
	;
	v960 = int32(0)
	v963 = F__ZN11ha_innobase8info_lowEjb(m, l0, int32(92), v960)
	mBase = m.M
	v964 = m.ExcPending
	if v964 != 0 {
		goto L20
	} else {
		goto L260
	}
L260:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 4, 4)))
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 28, 4)))
	v969 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v971 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	if v973 != 0 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	v992 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v993 = int32(27589076)
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 0, 4)))
	if v995 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L262:
	;
	v976 = base.AtomicLoad32_8u(m, int32(27589040), int32(0))
	if v976 != 0 {
		goto L261
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	v977 = int32(18741676)
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741676, 0, 4)))
	v980 = v967 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4))) = v980
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741676, 0, 4))) = v980
	v984 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 137, 1))) = uint8(v984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 8, 4))) = int32(18741672)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 12, 4))) = v978
	goto L261
L265:
	;
	goto L264
L266:
	;
	v1020 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 12, 4)))
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 4, 4)))
	v1024 = F__Z32dict_stats_update_persistent_tryP5trx_tP12dict_table_t(m, v1022, v1023)
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L20
	} else {
		goto L276
	}
L267:
	;
	v999 = F___private_cond_signal(m, v993, int32(-1))
	mBase = m.M
	goto L266
L268:
	;
	goto L269
L269:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 12, 4)))
	if v1000 != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1002 = int32(27589084)
	goto L273
L271:
	;
	goto L272
L272:
	;
	goto L266
L273:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589084, 0, 4)))
	v1009 = base.AtomicRmwCmpxchg32(m, v1002, int32(0), v1005, v1005+int32(1))
	if v1005 != v1009 {
		goto L273
	} else {
		goto L275
	}
L274:
	;
	F___wasilibc_futex_wake_wasix(m, v1002, int32(2147483647))
	mBase = m.M
	goto L272
L275:
	;
	goto L274
L276:
	;
	if v1024 == int32(0) {
		v1102 = v960
		goto L1
	} else {
		goto L277
	}
L277:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v1028 != 0 {
		goto L280
	} else {
		goto L281
	}
L278:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 12, 4)))
	v1034 = int32(47)
	v1035 = F___strchrnul(m, v1033, v1034)
	mBase = m.M
	v1037 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 0, 1))))
	if v1037 == v1034 {
		goto L285
	} else {
		goto L286
	}
L279:
	;
	goto L278
L280:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 32, 4)))
	if v1029 != 0 {
		v1032 = v1029
		goto L279
	} else {
		goto L283
	}
L281:
	;
	goto L282
L282:
	;
	v1031 = F__current_thd(m)
	mBase = m.M
	v1032 = v1031
	goto L279
L283:
	;
	goto L282
L284:
	;
	v1042 = F__Z9ut_strerr7dberr_t(m, v1024)
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L20
	} else {
		goto L288
	}
L285:
	;
	v1041 = v1035
	goto L287
L286:
	;
	v1041 = int32(0)
	goto L287
L287:
	;
	goto L284
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v1042
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v1033
	if v1041 != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1049 = v1041 + int32(1)
	goto L291
L290:
	;
	v1049 = int32(0)
	goto L291
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v1049
	if v1041 != 0 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1053 = v1041 - v1033
	goto L294
L293:
	;
	v1053 = int32(0)
	goto L294
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v1053
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v1032, int32(1), int32(1088), int32(8517015), v18+int32(32))
	mBase = m.M
	v1061 = m.ExcPending
	if v1061 != 0 {
		goto L20
	} else {
		goto L295
	}
L295:
	;
	v1102 = v960
	goto L1
L296:
	;
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 12, 4)))
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 1464, 4)))
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 4, 4)))
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v1068
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v1066, int32(2), int32(1813), v18+int32(16))
	mBase = m.M
	v1075 = m.ExcPending
	if v1075 != 0 {
		goto L20
	} else {
		goto L297
	}
L297:
	;
	v1102 = int32(156)
	goto L1
L298:
	;
	v1102 = v1098
	goto L1
}
func F__ZN11ha_innobase7ft_readEPh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v321 int32
	_ = v321
	var v335 int64
	_ = v335
	var v336 int64
	_ = v336
	var v338 int64
	_ = v338
	var v340 int64
	_ = v340
	var v343 int64
	_ = v343
	var v345 int64
	_ = v345
	var v347 int64
	_ = v347
	var v349 int64
	_ = v349
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int64
	_ = v485
	var v495 int32
	_ = v495
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	if v18 == v19 {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	m.G0 = v15 + int32(32)
	return v657
L2:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 472, 4))) = v644
	v657 = v652
	goto L1
L3:
	;
	v638 = int32(0)
	v644 = v638
	v646 = v637
	v652 = v638
	goto L2
L4:
	;
	v637 = l0 + int32(8)
	goto L3
L5:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v609 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v595, int32(0), v608)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L26
	} else {
		goto L164
	}
L6:
	;
	v644 = int32(2)
	v646 = v589
	v652 = int32(137)
	goto L2
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v22 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8449332), int32(8706166), int32(9995))
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L26
	} else {
		goto L163
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v191
	if v191 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v25 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v22 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L14:
	;
	v657 = int32(137)
	goto L1
L15:
	;
	goto L16
L16:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v29 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	v139 = int32(0)
	v140 = v137
	goto L60
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760062), int32(8704886), int32(4143))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L26
	} else {
		goto L58
	}
L19:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v30 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760938), int32(8704886), int32(4126))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L26
	} else {
		goto L57
	}
L22:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v31, v32)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	F___wrap_free(m, v34)
	mBase = m.M
	F___wrap_free(m, v30)
	mBase = m.M
	goto L25
L23:
	;
	goto L24
L24:
	;
	v39 = F__Z10rbt_createmPFiPKvS0_E(m, int32(24), int32(12583))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L24
L26:
	;
	return int32(0)
L27:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v50 = int32(0)
	v51 = v48
	goto L29
L28:
	;
	if v50 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v54 != v47 {
		v50 = v54
		v51 = v54
		goto L29
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	goto L30
L32:
	;
	v58 = v50
	goto L35
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
	goto L17
L35:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
	if v68 != 0 {
		goto L18
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	v70 = v58 + int32(16)
	F__Z10rbt_insertP8ib_rbt_tPKvS2_(m, v39, v70, v70)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L26
	} else {
		goto L38
	}
L38:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v58 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v106 != 0 {
		v58 = v106
		goto L35
	} else {
		goto L56
	}
L40:
	;
	v106 = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v79 == v80 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v106 = v98
	goto L39
L44:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v84 = v58
	goto L47
L45:
	;
	goto L46
L46:
	;
	v94 = v79
	goto L53
L47:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v82 == v87 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v98 = v87
	goto L43
L49:
	;
	v106 = int32(0)
	goto L39
L50:
	;
	goto L51
L51:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	if v84 == v90 {
		v84 = v87
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
	if v96 != v80 {
		v94 = v96
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v98 = v94
	goto L43
L55:
	;
	goto L54
L56:
	;
	goto L36
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v191 = v139
	goto L10
L60:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	if v143 != v136 {
		v139 = v143
		v140 = v143
		goto L60
	} else {
		goto L62
	}
L61:
	;
	goto L59
L62:
	;
	goto L61
L63:
	;
	v191 = v178
	goto L10
L64:
	;
	v178 = int32(0)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if v151 == v152 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v178 = v170
	goto L63
L68:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	v156 = v22
	goto L71
L69:
	;
	goto L70
L70:
	;
	v166 = v151
	goto L77
L71:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	if v154 == v159 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v170 = v159
	goto L67
L73:
	;
	v178 = int32(0)
	goto L63
L74:
	;
	goto L75
L75:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	if v156 == v162 {
		v156 = v159
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	if v168 != v152 {
		v166 = v168
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v170 = v166
	goto L67
L79:
	;
	goto L78
L80:
	;
	v657 = int32(137)
	goto L1
L81:
	;
	goto L82
L82:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 1))))
	if v196&int32(8) != 0 {
		goto L4
	} else {
		goto L83
	}
L83:
	;
	goto L88
L84:
	;
	v644 = v580
	v646 = v581
	v652 = int32(194)
	goto L2
L85:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 12, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 1464, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v568
	v570 = int32(2)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v565, v570, int32(1812), v15+int32(16))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L26
	} else {
		goto L162
	}
L86:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 12, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 1464, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v554
	v556 = int32(2)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v551, v556, int32(1814), v15)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L26
	} else {
		goto L161
	}
L87:
	;
	v589 = l0 + int32(8)
	goto L6
L88:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 84, 4)))
	if v213 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v589 = l0 + int32(8)
	goto L6
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 1468, 4))) = int32(0)
	if v482 != int32(1500) {
		goto L134
	} else {
		goto L135
	}
L91:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 4))) = v213
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = v217
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16, 4)))
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 76, 2))))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+int32(78))), 0, 1))))
	v230 = (v222 | v225<<(uint(int32(16))%32)) & int32(1048575)
	if v230 != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L93
L93:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760452), int32(8706166), int32(10039))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L26
	} else {
		goto L133
	}
L94:
	;
	v231 = int32(2)
	goto L96
L95:
	;
	v231 = int32(1)
	goto L96
L96:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(28))), 0, 4)))
	if v231 != int32(base.Ui32(v234)>>(uint(int32(10))%32))&int32(1023) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v595 = int32(52)
	goto L5
L98:
	;
	goto L99
L99:
	;
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 32, 2))))
	v242 = int32(1023)
	v243 = v241 & v242
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 2))) = uint16(v243)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 2, 2))) = uint16(v243)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 32, 4)))
	v249 = v247 & v242
	if v249 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4))) = int32(8)
	v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8)))
	v336 = int64(56)
	v338 = int64(65280)
	v340 = int64(40)
	v343 = int64(16711680)
	v345 = int64(24)
	v347 = int64(4278190080)
	v349 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = v335<<(uint(v336)%64) | v335&v338<<(uint(v340)%64) | (v335&v343<<(uint(v345)%64) | v335&v347<<(uint(v349)%64)) | (int64(base.Ui64(v335)>>(uint(v349)%64))&v347 | int64(base.Ui64(v335)>>(uint(v345)%64))&v343 | (int64(base.Ui64(v335)>>(uint(v340)%64))&v338 | int64(base.Ui64(v335)>>(uint(v336)%64))))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 1))))
	v374 = v372 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 1))) = uint8(v374)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v15 + int32(24)
	if v230 != 0 {
		goto L110
	} else {
		goto L111
	}
L101:
	;
	v261 = v249
	v265 = int32(0)
	v266 = int32(16)
	goto L104
L102:
	;
	goto L103
L103:
	;
	goto L100
L104:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v271 = v270 + v266
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 40, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+v265)), 0, 4)))
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 1))))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	v279 = v275 | v276&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v279
	v282 = v271 - int32(4)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v283
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 5, 2))))
	v290 = v279&int32(-16776961) | v287<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v290
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
	v297 = v290&int32(-117440513) | v294&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v297
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v297&int32(-939524097) | v301&int32(939524096)
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 25, 1))))
	if v306&int32(16) == int32(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L103
L106:
	;
	v321 = v261 - int32(1)
	if v321 != 0 {
		v261 = v321
		v265 = v265 + int32(12)
		v266 = v266 + int32(20)
		goto L104
	} else {
		goto L109
	}
L107:
	;
	if v275 != int32(14) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v283 | int32(2048)
	goto L106
L109:
	;
	goto L105
L110:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16, 4)))
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 76, 2))))
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+int32(78))), 0, 1))))
	v387 = v381 | v384<<(uint(int32(16))%32)
	if v387&int32(1048575) == int32(0) {
		goto L114
	} else {
		goto L115
	}
L111:
	;
	goto L112
L112:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 2))) = uint16(v231)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 32, 4)))
	if base.Ui32(v231) < base.Ui32(v417&int32(1023)) {
		goto L117
	} else {
		goto L118
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 20, 4))) = v405
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 28, 4))) = v406
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 24, 1))))
	v411 = v409 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 24, 1))) = uint8(v411)
	goto L112
L114:
	;
	v405 = int32(16877331)
	v406 = int32(7)
	goto L113
L115:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 52, 4)))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v387&int32(1023)*int32(20))), 4, 1))))
	if v398 != int32(6) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v405 = int32(16877323)
	v406 = int32(8)
	goto L113
L117:
	;
	v425 = v231 * int32(20)
	v429 = v231
	goto L120
L118:
	;
	goto L119
L119:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 12, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v471 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v436 = v435 + v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(8))), 0, 4))) = int32(-1)
	v444 = v436 + int32(4)
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	v447 = v445 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))) = uint8(v447)
	v452 = v429 + int32(1)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 32, 4)))
	if base.Ui32(v452) < base.Ui32(v453&int32(1023)) {
		v425 = v425 + int32(20)
		v429 = v452
		goto L120
	} else {
		goto L122
	}
L121:
	;
	goto L119
L122:
	;
	goto L121
L123:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 72, 4)))
	if v473 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v476 = int32(0)
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 1468, 4))) = v476
	goto L129
L126:
	;
	v474 = v471
	goto L128
L127:
	;
	v474 = int32(0)
	goto L128
L128:
	;
	v476 = v474
	goto L125
L129:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v482 = F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm(m, l1, int32(2), v479, int32(1), int32(0))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v484 = int32(m.ExcTag)
	v485 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 1468, 4))) = int32(0)
	{
		m.ExcTag = uint32(v484)
		m.ExcVals[0] = uint64(v485)
		m.ExcPending = 1
	}
	goto L26
L132:
	;
	goto L90
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	switch v482 - int32(40) {
	case 0:
		goto L86
	case 1:
		goto L85
	default:
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v507 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	if v482 == int32(1501) {
		goto L87
	} else {
		goto L138
	}
L138:
	;
	if v482 != 0 {
		v595 = v482
		goto L5
	} else {
		goto L139
	}
L139:
	;
	v637 = l0 + int32(8)
	goto L3
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v540
	if v540 != 0 {
		goto L157
	} else {
		goto L158
	}
L141:
	;
	v540 = int32(0)
	goto L140
L142:
	;
	goto L143
L143:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 8, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
	if v513 == v514 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v540 = v532
	goto L140
L145:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
	v518 = v507
	goto L148
L146:
	;
	goto L147
L147:
	;
	v528 = v513
	goto L154
L148:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 12, 4)))
	if v516 == v521 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v532 = v521
	goto L144
L150:
	;
	v540 = int32(0)
	goto L140
L151:
	;
	goto L152
L152:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 8, 4)))
	if v518 == v524 {
		v518 = v521
		goto L148
	} else {
		goto L153
	}
L153:
	;
	goto L149
L154:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 4, 4)))
	if v530 != v514 {
		v528 = v530
		goto L154
	} else {
		goto L156
	}
L155:
	;
	v532 = v528
	goto L144
L156:
	;
	goto L155
L157:
	;
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 1))))
	if v542&int32(8) != 0 {
		goto L4
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	goto L89
L160:
	;
	goto L88
L161:
	;
	v580 = v556
	v581 = l0 + int32(8)
	goto L84
L162:
	;
	v580 = v570
	v581 = l0 + int32(8)
	goto L84
L163:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L164:
	;
	v644 = int32(2)
	v646 = l0 + int32(8)
	v652 = v609
	goto L2
}
func F__ZN11ha_innobase8rnd_initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	if l1 == int32(0) {
		v6 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v6)
	} else {
	}
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 1))))
	if v10&int32(2) != 0 {
		v14 = int32(64)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1608, 4)))
		v14 = v13
	}
	v15 = F__ZN11ha_innobase19change_active_indexEj(m, l0, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if l1 != 0 {
		} else {
			if v15 == int32(0) {
			} else {
				v21 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v21)
			}
		}
		if l1 == int32(0) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4))) = int32(0)
		} else {
		}
		v28 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1612, 1))) = uint8(v28)
		return v15
	}
}
func F__ZN11ha_sequence21column_bitmaps_signalEb(m *base.Module, l0 int32, l1 int32) {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 120, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, v3, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN11ha_sequence32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 588, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v4, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
