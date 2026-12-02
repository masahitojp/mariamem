package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Item_aes_crypt25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v9) <= base.Ui32(int32(3)) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 860, 4)))
		m.T0[v15].(func(*base.Module, int32, int32))(m, v7+int32(8), l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			v23 = F__Z25mark_unsupported_functionPKcS0_Pvj(m, v20, int32(8894286), l1, int32(4))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v23
				m.G0 = v7 + int32(16)
				return v25
			}
		}
	} else {
		v25 = int32(0)
		m.G0 = v7 + int32(16)
		return v25
	}
}
func F__ZN14Item_aes_crypt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v190 int32
	_ = v190
	var v217 int32
	_ = v217
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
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
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v431 int64
	_ = v431
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	v3 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(224)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 4))) = v3
	v21 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4))) = v21
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 2))) = uint16(v3)
	v25 = int64(343597383680)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 4))) = v17 + int32(142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v17 + int32(38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v21
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = v25
	goto L3
L1:
	;
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 1))))
	if v500 == int32(1) {
		goto L128
	} else {
		goto L129
	}
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v482)
	v487 = v472
	v493 = v478
	goto L1
L3:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, v42, l0+int32(128))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		v423 = v17
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v414 != 0 {
		goto L125
	} else {
		goto L126
	}
L5:
	;
	v430 = int32(m.ExcTag)
	v431 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v423
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 1))))
	if v434 == int32(1) {
		goto L108
	} else {
		goto L109
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v50, v17+int32(120))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		v423 = v17
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v57 = int32(1)
	if v47 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v472 = int32(0)
	v478 = v17
	v482 = v57
	goto L2
L9:
	;
	goto L10
L10:
	;
	if v55 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v472 = int32(0)
	v478 = v17
	v482 = v57
	goto L2
L12:
	;
	goto L13
L13:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v64) < base.Ui32(int32(4)) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v299 != 0 {
		goto L67
	} else {
		goto L68
	}
L15:
	;
	v67 = m.G0
	v69 = v67 - int32(112)
	m.G0 = v69
	v71 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 8))) = int64(343597383680)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 2))) = uint16(v71)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v69 + int32(30)
	goto L17
L16:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 1))))
	if v275 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 160, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32) int32)(m, v84, v69+int32(8))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v235 == int32(0) {
		v274 = int32(1)
		goto L16
	} else {
		goto L57
	}
L19:
	;
	v236 = int32(m.ExcTag)
	v237 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v69
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 1))))
	if v240 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L20:
	;
	if v89 == int32(0) {
		v274 = int32(1)
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	v96 = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18554344, 8, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v106 == v96 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L18
L23:
	;
	v235 = v217
	goto L22
L24:
	;
	v217 = v118 + int32(1)
	goto L23
L25:
	;
	goto L43
L26:
	;
	if v95 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v113 = v106
	v117 = v105 + int32(4)
	v118 = v96
	goto L30
L28:
	;
	goto L29
L29:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 48, 4)))
	v137 = v106
	v141 = int32(1)
	goto L34
L30:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v125 == int32(0) {
		goto L24
	} else {
		goto L32
	}
L31:
	;
	goto L25
L32:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v128 != 0 {
		v113 = v128
		v117 = v117 + int32(4)
		v118 = v118 + int32(1)
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v150 = v137
	v154 = v94
	v160 = v95
	goto L37
L35:
	;
	goto L25
L36:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v141<<(uint(int32(2))%32))), 0, 4)))
	if v190 != 0 {
		v137 = v190
		v141 = v141 + int32(1)
		goto L34
	} else {
		goto L42
	}
L37:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v162)), 0, 1))))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v165)), 0, 1))))
	if v164 != v167 {
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v95)), 0, 1))))
	if v175 == int32(0) {
		v217 = v141
		goto L23
	} else {
		goto L41
	}
L39:
	;
	v169 = int32(1)
	v174 = v160 - v169
	if v174 != 0 {
		v150 = v150 + v169
		v154 = v154 + v169
		v160 = v174
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	goto L36
L42:
	;
	goto L35
L43:
	;
	goto L45
L45:
	;
	goto L47
L47:
	;
	goto L48
L48:
	;
	v235 = int32(0)
	goto L22
L49:
	;
	v243 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 1))) = uint8(v243)
	goto L52
L50:
	;
	goto L51
L51:
	;
	{
		m.ExcTag = uint32(v236)
		m.ExcVals[0] = uint64(v237)
		m.ExcPending = 1
	}
	v423 = v17
	goto L5
L52:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	F_my_free(m, v245)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	m.ExcPending = 0
	m.G0 = v69
	F__ZSt9terminatev(m)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		v423 = v17
		goto L5
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	v259 = v235 - int32(1)
	v260 = int32(3)
	v261 = base.I32_div_u_s(v259, v260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = (v259-v261*v260)<<(uint(int32(6))%32) + int32(128)
	v274 = int32(0)
	goto L16
L58:
	;
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 1))) = uint8(v278)
	goto L61
L59:
	;
	goto L60
L60:
	;
	m.G0 = v69 + int32(112)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v274)
	if v274 == int32(0) {
		goto L14
	} else {
		goto L66
	}
L61:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	F_my_free(m, v280)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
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
	m.G0 = v69
	F__ZSt9terminatev(m)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		v423 = v17
		goto L5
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
	v487 = int32(0)
	v493 = v17
	goto L1
L67:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v300) < base.Ui32(int32(3)) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v323 = v3
	v324 = int32(0)
	goto L69
L69:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v324 == int32(2) {
		goto L81
	} else {
		goto L82
	}
L70:
	;
	v472 = int32(0)
	v478 = v17
	v482 = v57
	goto L2
L71:
	;
	goto L72
L72:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 148, 4)))
	v310 = m.T0[v309].(func(*base.Module, int32, int32) int32)(m, v305, v17+int32(16))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		v423 = v17
		goto L5
	} else {
		goto L73
	}
L73:
	;
	if v310 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v472 = int32(0)
	v478 = v17
	v482 = v57
	goto L2
L75:
	;
	goto L76
L76:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 4)))
	v317 = base.B2i32(base.Ui32(v315) < base.Ui32(int32(16)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v317)
	if base.Ui32(v315) < base.Ui32(int32(16)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v487 = int32(0)
	v493 = v17
	goto L1
L78:
	;
	goto L79
L79:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v323 = v310
	v324 = v320
	goto L69
L80:
	;
	v334 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v332
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v336 != 0 {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	v332 = v325
	goto L83
L82:
	;
	v332 = v325&int32(-16) + int32(16)
	goto L83
L83:
	;
	goto L80
L84:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v347 = int32(base.Ui32(v345) >> (uint(int32(3)) % 32))
	v352 = v17 - (v347+int32(15))&int32(1073741808)
	m.G0 = v352
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v347 != 0 {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	v339 = base.B2i32(base.Ui32(v332) <= base.Ui32(v336))
	goto L87
L86:
	;
	v339 = int32(0)
	goto L87
L87:
	;
	if v339 != 0 {
		goto L84
	} else {
		goto L88
	}
L88:
	;
	v340 = F__ZN13Binary_string10real_allocEm(m, v334, v332)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		v423 = v17
		goto L5
	} else {
		goto L89
	}
L89:
	;
	if v340 == int32(0) {
		goto L84
	} else {
		goto L90
	}
L90:
	;
	v472 = int32(0)
	v478 = v17
	v482 = v57
	goto L2
L91:
	;
	base.MemoryFill(m, v352, int32(0), v347)
	goto L93
L92:
	;
	goto L93
L93:
	;
	if v354 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v362 = v352
	v365 = v355
	goto L97
L95:
	;
	goto L96
L96:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	if v323 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L97:
	;
	if v362 == v352+v347 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	v375 = v352
	goto L101
L100:
	;
	v375 = v362
	goto L101
L101:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 1))))
	v378 = v376 ^ v377
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v378)
	v380 = int32(1)
	v383 = v365 + v380
	if base.Ui32(v383) < base.Ui32(v354+v355) {
		v362 = v375 + v380
		v365 = v383
		goto L97
	} else {
		goto L102
	}
L102:
	;
	goto L98
L103:
	;
	v414 = F_my_aes_crypt(m, v399, v400, v401, v402, v403, v17+int32(12), v352, v347, v413, v412)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		v423 = v352
		goto L5
	} else {
		goto L107
	}
L104:
	;
	v408 = int32(0)
	v412 = v408
	v413 = v408
	goto L103
L105:
	;
	goto L106
L106:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 4, 4)))
	v412 = v410
	v413 = v411
	goto L103
L107:
	;
	goto L4
L108:
	;
	v437 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 1))) = uint8(v437)
	goto L111
L109:
	;
	goto L110
L110:
	;
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))))
	if v450 == int32(1) {
		goto L117
	} else {
		goto L118
	}
L111:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	F_my_free(m, v439)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L110
L113:
	;
	m.ExcPending = 0
	m.G0 = v423
	F__ZSt9terminatev(m)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L112
L115:
	;
	return int32(0)
L116:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L117:
	;
	v453 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))) = uint8(v453)
	goto L120
L118:
	;
	goto L119
L119:
	;
	{
		m.ExcTag = uint32(v430)
		m.ExcVals[0] = uint64(v431)
		m.ExcPending = 1
	}
	goto L115
L120:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 4)))
	F_my_free(m, v455)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	m.ExcPending = 0
	m.G0 = v423
	F__ZSt9terminatev(m)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L115
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	v472 = int32(0)
	v478 = v352
	v482 = v57
	goto L2
L126:
	;
	goto L127
L127:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v466
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519724)
	v472 = l1
	v478 = v352
	v482 = int32(0)
	goto L2
L128:
	;
	v503 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 1))) = uint8(v503)
	goto L131
L129:
	;
	goto L130
L130:
	;
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))))
	if v514 == int32(1) {
		goto L136
	} else {
		goto L137
	}
L131:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	F_my_free(m, v505)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L130
L133:
	;
	m.ExcPending = 0
	m.G0 = v493
	F__ZSt9terminatev(m)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L115
	} else {
		goto L135
	}
L134:
	;
	goto L132
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L136:
	;
	v517 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))) = uint8(v517)
	goto L139
L137:
	;
	goto L138
L138:
	;
	m.G0 = v17 + int32(224)
	return v487
L139:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 4)))
	F_my_free(m, v519)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	goto L138
L141:
	;
	m.ExcPending = 0
	m.G0 = v493
	F__ZSt9terminatev(m)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L115
	} else {
		goto L143
	}
L142:
	;
	goto L140
L143:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN14Item_cache_row8set_nullEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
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
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v2 = int32(0)
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v5&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v8)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v12 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v15 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v19 = v2
	v20 = v2
	goto L7
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v19)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 884, 4)))
	m.T0[v26].(func(*base.Module, int32))(m, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L4
L9:
	;
	return
L10:
	;
	v32 = v20 + int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v32) < base.Ui32(v33) {
		v19 = v19 + int32(4)
		v20 = v32
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
}
func F__ZN14Item_cache_str7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v3 != 0 {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v12 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
			return v15
		}
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 876, 4)))
		v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 != 0 {
				v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v12 != 0 {
					return int32(0)
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
					return v15
				}
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZN14Item_cache_str8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 float64
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 float64
	_ = v60
	var v62 float64
	_ = v62
	v3 = float64(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 876, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return float64(0)
		} else {
			if v15 == int32(0) {
				v62 = v3
				m.G0 = v8 + int32(48)
				return v62
			} else {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v21 != 0 {
					v62 = v3
					m.G0 = v8 + int32(48)
					return v62
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
					if v22 == int32(0) {
						v62 = v3
						m.G0 = v8 + int32(48)
						return v62
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
						v29 = v8 + int32(8)
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 104, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
						v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v25, v26, v27, v29, v29|int32(4))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return float64(0)
						} else {
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v36
							v39 = int32(8779917)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v39
							v41 = int32(257)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 46, 2))) = uint16(v41)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 2))) = uint16(v41)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v48 = int32(0)
							v50 = base.B2i32(v26 == v45) | base.B2i32(v47 != v48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v50)
							F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v8+int32(8), v48, v8+int32(6), v39, v25, v26, v27)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return float64(0)
							} else {
								v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
								v62 = v60
								m.G0 = v8 + int32(48)
								return v62
							}
						}
					}
				}
			}
		}
	} else {
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v21 != 0 {
			v62 = v3
			m.G0 = v8 + int32(48)
			return v62
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
			if v22 == int32(0) {
				v62 = v3
				m.G0 = v8 + int32(48)
				return v62
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				v29 = v8 + int32(8)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 104, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v25, v26, v27, v29, v29|int32(4))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return float64(0)
				} else {
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v36
					v39 = int32(8779917)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v39
					v41 = int32(257)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 46, 2))) = uint16(v41)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 2))) = uint16(v41)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v48 = int32(0)
					v50 = base.B2i32(v26 == v45) | base.B2i32(v47 != v48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v50)
					F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v8+int32(8), v48, v8+int32(6), v39, v25, v26, v27)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return float64(0)
					} else {
						v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
						v62 = v60
						m.G0 = v8 + int32(48)
						return v62
					}
				}
			}
		}
	}
}
func F__ZN14Item_case_expr5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v6 = l1 + int32(4)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v10 = F__ZN13Binary_string11realloc_rawEm(m, v6, v7+int32(22))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		if v10 == int32(0) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v7+int32(21))), 0, 1))) = uint8(v18)
			v22 = F__ZN6String6appendEPKcm(m, l1, int32(8799982), int32(10))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
				v28 = v26 + v27
				v30 = F_longlong10_to_str(m, v24, v28, int32(10))
				mBase = m.M
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v30 - v28 + v32
				return
			}
		} else {
			return
		}
	}
}
func F__ZN14Item_composite19illegal_method_callEPKc(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	v2 = m.G0
	v4 = v2 - int32(16)
	m.G0 = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(1)
	F_my_error(m, int32(1241), int32(0), v4)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		m.G0 = v4 + int32(16)
		return
	}
}
func F__ZN14Item_composite8val_realEv(m *base.Module, l0 int32) float64 {
	var v5 int32
	_ = v5
	F__ZN14Item_composite19illegal_method_callEPKc(m)
	v5 = m.ExcPending
	if v5 != 0 {
		return float64(0)
	} else {
		return float64(0)
	}
}
func F__ZN14Item_func_case10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v4 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 912, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v10 != 0 {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 2))))
				if v13&int32(1) == int32(0) {
				} else {
					v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v20 = v18 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v20)
				}
			} else {
				v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v20 = v18 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v20)
			}
			return v4
		}
	}
}
func F__ZN14Item_func_case6int_opEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 916, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int64(0)
	} else {
		if v6 == int32(0) {
			v12 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
			return int64(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v6)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int64(0)
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v20)
				return v18
			}
		}
	}
}
func F__ZN14Item_func_case6str_opEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 916, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v10)
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, v6, l1)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v14 != 0 {
					v20 = v14
				} else {
					v17 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v17)
					v20 = int32(0)
				}
				return v20
			}
		} else {
			v17 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v17)
			v20 = int32(0)
			return v20
		}
	}
}
func F__ZN14Item_func_caseD2Ev(m *base.Module, l0 int32) int32 {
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16240764)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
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
func F__ZN14Item_func_like7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v2)
	v4 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v2)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v8 != 0 {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v9
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v15 = v13 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v15)
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v17)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	return
}
func F__ZN14Item_func_plus6int_opEv(m *base.Module, l0 int32) int64 {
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
	var v11 int64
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
	var v19 int64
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
	var v37 int32
	_ = v37
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v89 int64
	_ = v89
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int64
	_ = v112
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int64)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int64(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
		v19 = m.T0[v18].(func(*base.Module, int32) int64)(m, v16)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int64(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 74, 1))))
			if v23 == int32(0) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v27)
				if v27 != 0 {
					v112 = int64(0)
					return v112
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10, 1))))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))))
					if v32 == int32(1) {
						v37 = int32(0)
						if base.B2i32(v30&int32(1) == v37)&base.B2i32(v19 < int64(0)) == v37 {
							if base.Ui64(v11^int64(-1)) < base.Ui64(v19) {
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v101 != 0 {
									v102 = int32(8792778)
								} else {
									v102 = int32(8725797)
								}
								F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v102)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int64(0)
								} else {
									v112 = int64(0)
									return v112
								}
							} else {
								v73 = int32(1)
								v74 = v11 + v19
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v75 == int32(1) {
									if base.B2i32(int64(0) <= v74)|v73 != 0 {
										v112 = v74
										return v112
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return int64(0)
										} else {
											v112 = int64(0)
											return v112
										}
									}
								} else {
									if v73^int32(1)|base.B2i32(int64(0) <= v74) != 0 {
										v89 = int64(0)
										if v89 < v74 {
											v92 = v74
										} else {
											v92 = v89
										}
										if v73 != 0 {
											v93 = v92
										} else {
											v93 = v74
										}
										return v93
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int64(0)
										} else {
											v112 = int64(0)
											return v112
										}
									}
								}
							}
						} else {
							v73 = base.I32_wrap_i64(int64(base.Ui64(v11) >> (uint(int64(63)) % 64)))
							v74 = v11 + v19
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
							if v75 == int32(1) {
								if base.B2i32(int64(0) <= v74)|v73 != 0 {
									v112 = v74
									return v112
								} else {
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int64(0)
									} else {
										v112 = int64(0)
										return v112
									}
								}
							} else {
								if v73^int32(1)|base.B2i32(int64(0) <= v74) != 0 {
									v89 = int64(0)
									if v89 < v74 {
										v92 = v74
									} else {
										v92 = v89
									}
									if v73 != 0 {
										v93 = v92
									} else {
										v93 = v74
									}
									return v93
								} else {
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int64(0)
									} else {
										v112 = int64(0)
										return v112
									}
								}
							}
						}
					} else {
						if v30&int32(1) != 0 {
							if int64(0) <= v11 {
								if base.Ui64(v11^int64(-1)) < base.Ui64(v19) {
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v101 != 0 {
										v102 = int32(8792778)
									} else {
										v102 = int32(8725797)
									}
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v102)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int64(0)
									} else {
										v112 = int64(0)
										return v112
									}
								} else {
									v73 = int32(1)
									v74 = v11 + v19
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v75 == int32(1) {
										if base.B2i32(int64(0) <= v74)|v73 != 0 {
											v112 = v74
											return v112
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int64(0)
											} else {
												v112 = int64(0)
												return v112
											}
										}
									} else {
										if v73^int32(1)|base.B2i32(int64(0) <= v74) != 0 {
											v89 = int64(0)
											if v89 < v74 {
												v92 = v74
											} else {
												v92 = v89
											}
											if v73 != 0 {
												v93 = v92
											} else {
												v93 = v74
											}
											return v93
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return int64(0)
											} else {
												v112 = int64(0)
												return v112
											}
										}
									}
								}
							} else {
								v73 = base.I32_wrap_i64(int64(base.Ui64(v19) >> (uint(int64(63)) % 64)))
								v74 = v11 + v19
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v75 == int32(1) {
									if base.B2i32(int64(0) <= v74)|v73 != 0 {
										v112 = v74
										return v112
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return int64(0)
										} else {
											v112 = int64(0)
											return v112
										}
									}
								} else {
									if v73^int32(1)|base.B2i32(int64(0) <= v74) != 0 {
										v89 = int64(0)
										if v89 < v74 {
											v92 = v74
										} else {
											v92 = v89
										}
										if v73 != 0 {
											v93 = v92
										} else {
											v93 = v74
										}
										return v93
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int64(0)
										} else {
											v112 = int64(0)
											return v112
										}
									}
								}
							}
						} else {
							if int64(0) <= v11|v19 {
								v73 = int32(1)
								v74 = v11 + v19
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v75 == int32(1) {
									if base.B2i32(int64(0) <= v74)|v73 != 0 {
										v112 = v74
										return v112
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return int64(0)
										} else {
											v112 = int64(0)
											return v112
										}
									}
								} else {
									if v73^int32(1)|base.B2i32(int64(0) <= v74) != 0 {
										v89 = int64(0)
										if v89 < v74 {
											v92 = v74
										} else {
											v92 = v89
										}
										if v73 != 0 {
											v93 = v92
										} else {
											v93 = v74
										}
										return v93
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int64(0)
										} else {
											v112 = int64(0)
											return v112
										}
									}
								}
							} else {
								v66 = int32(0)
								if int64(0) <= v11&v19 {
									v73 = v66
									v74 = v11 + v19
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v75 == int32(1) {
										if base.B2i32(int64(0) <= v74)|v73 != 0 {
											v112 = v74
											return v112
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int64(0)
											} else {
												v112 = int64(0)
												return v112
											}
										}
									} else {
										if v73^int32(1)|base.B2i32(int64(0) <= v74) != 0 {
											v89 = int64(0)
											if v89 < v74 {
												v92 = v74
											} else {
												v92 = v89
											}
											if v73 != 0 {
												v93 = v92
											} else {
												v93 = v74
											}
											return v93
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return int64(0)
											} else {
												v112 = int64(0)
												return v112
											}
										}
									}
								} else {
									if v11 < int64(-9223372036854775807-1)-v19 {
										v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
										if v101 != 0 {
											v102 = int32(8792778)
										} else {
											v102 = int32(8725797)
										}
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v102)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int64(0)
										} else {
											v112 = int64(0)
											return v112
										}
									} else {
										v73 = v66
										v74 = v11 + v19
										v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
										if v75 == int32(1) {
											if base.B2i32(int64(0) <= v74)|v73 != 0 {
												v112 = v74
												return v112
											} else {
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
												mBase = m.M
												v83 = m.ExcPending
												if v83 != 0 {
													return int64(0)
												} else {
													v112 = int64(0)
													return v112
												}
											}
										} else {
											if v73^int32(1)|base.B2i32(int64(0) <= v74) != 0 {
												v89 = int64(0)
												if v89 < v74 {
													v92 = v74
												} else {
													v92 = v89
												}
												if v73 != 0 {
													v93 = v92
												} else {
													v93 = v74
												}
												return v93
											} else {
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int64(0)
												} else {
													v112 = int64(0)
													return v112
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
				v105 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v105)
				v112 = int64(0)
				return v112
			}
		}
	}
}
func F__ZN14Item_func_rand8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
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
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 float64
	_ = v64
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v4 == int32(0) {
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
		v56 = base.I32_rem_u_s(v50+v51*int32(3), v55)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v56
		v61 = base.I32_rem_u_s(v56+v50+int32(33), v55)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v61
		v64 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8)))
		return base.F64_div(base.F64_convert_i32_u(v56), v64)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 284, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return float64(0)
		} else {
			if v11 != 0 {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
				if v15 != int32(1) {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
					v56 = base.I32_rem_u_s(v50+v51*int32(3), v55)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v56
					v61 = base.I32_rem_u_s(v56+v50+int32(33), v55)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v61
					v64 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8)))
					return base.F64_div(base.F64_convert_i32_u(v56), v64)
				} else {
					v18 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v18)
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, v21)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return float64(0)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						v27 = base.I32_wrap_i64(v24)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = int64(4742290407612743680)
						v36 = int32(1073741823)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v36
						v39 = base.I32_rem_u_s(v27*int32(268435457), v36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v39
						v42 = base.I32_rem_u_s(v27*int32(65537)+int32(55555555), v36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v42
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
						v56 = base.I32_rem_u_s(v50+v51*int32(3), v55)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v56
						v61 = base.I32_rem_u_s(v56+v50+int32(33), v55)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v61
						v64 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8)))
						return base.F64_div(base.F64_convert_i32_u(v56), v64)
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, v21)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return float64(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v27 = base.I32_wrap_i64(v24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = int64(4742290407612743680)
					v36 = int32(1073741823)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v36
					v39 = base.I32_rem_u_s(v27*int32(268435457), v36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v39
					v42 = base.I32_rem_u_s(v27*int32(65537)+int32(55555555), v36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v42
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
					v56 = base.I32_rem_u_s(v50+v51*int32(3), v55)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v56
					v61 = base.I32_rem_u_s(v56+v50+int32(33), v55)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v61
					v64 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8)))
					return base.F64_div(base.F64_convert_i32_u(v56), v64)
				}
			}
		}
	}
}
func F__ZN14Item_func_sha218fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v14 = v12 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v14)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 284, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if v21 == int32(0) {
			v60 = int32(512)
			v61 = m.G1
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2500, 4)))
			v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v65
			v74 = v66 * base.I64_extend_i32_u(int32(base.Ui32(v60)>>(uint(int32(2))%32))&int32(16382))
			if base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(int64(32))%64))) != 0 {
				v79 = int32(-1)
			} else {
				v79 = base.I32_wrap_i64(v74)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
			m.G0 = v8 + int32(16)
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int64)(m, v28)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = base.I32_wrap_i64(v31)
				if v33 <= int32(255) {
					if v33 == int32(0) {
						v60 = int32(256)
						v61 = m.G1
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2500, 4)))
						v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v65
						v74 = v66 * base.I64_extend_i32_u(int32(base.Ui32(v60)>>(uint(int32(2))%32))&int32(16382))
						if base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(int64(32))%64))) != 0 {
							v79 = int32(-1)
						} else {
							v79 = base.I32_wrap_i64(v74)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
						m.G0 = v8 + int32(16)
						return int32(0)
					} else {
						if v33 != int32(224) {
							v46 = m.G1
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(372))), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2516, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2332, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8815358)
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v49, int32(1), int32(1583), v52, v8)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								m.G0 = v8 + int32(16)
								return int32(0)
							}
						} else {
							v60 = v33
							v61 = m.G1
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2500, 4)))
							v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v65
							v74 = v66 * base.I64_extend_i32_u(int32(base.Ui32(v60)>>(uint(int32(2))%32))&int32(16382))
							if base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(int64(32))%64))) != 0 {
								v79 = int32(-1)
							} else {
								v79 = base.I32_wrap_i64(v74)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
							m.G0 = v8 + int32(16)
							return int32(0)
						}
					}
				} else {
					if v33 == int32(256) {
						v60 = v33
						v61 = m.G1
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2500, 4)))
						v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v65
						v74 = v66 * base.I64_extend_i32_u(int32(base.Ui32(v60)>>(uint(int32(2))%32))&int32(16382))
						if base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(int64(32))%64))) != 0 {
							v79 = int32(-1)
						} else {
							v79 = base.I32_wrap_i64(v74)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
						m.G0 = v8 + int32(16)
						return int32(0)
					} else {
						if v33 == int32(384) {
							v60 = v33
							v61 = m.G1
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2500, 4)))
							v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v65
							v74 = v66 * base.I64_extend_i32_u(int32(base.Ui32(v60)>>(uint(int32(2))%32))&int32(16382))
							if base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(int64(32))%64))) != 0 {
								v79 = int32(-1)
							} else {
								v79 = base.I32_wrap_i64(v74)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
							m.G0 = v8 + int32(16)
							return int32(0)
						} else {
							if v33 == int32(512) {
								v60 = v33
								v61 = m.G1
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2500, 4)))
								v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 4))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v65
								v74 = v66 * base.I64_extend_i32_u(int32(base.Ui32(v60)>>(uint(int32(2))%32))&int32(16382))
								if base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(int64(32))%64))) != 0 {
									v79 = int32(-1)
								} else {
									v79 = base.I32_wrap_i64(v74)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
								m.G0 = v8 + int32(16)
								return int32(0)
							} else {
								v46 = m.G1
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(372))), 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2516, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2332, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8815358)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v49, int32(1), int32(1583), v52, v8)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return int32(0)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN14Item_func_sqrt8val_realEv(m *base.Module, l0 int32) float64 {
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
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	var v12 float64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 float64
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) float64)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return float64(0)
	} else {
		v12 = float64(0)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 74, 1))))
		v17 = base.F64_lt(v8, v12) | v16
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v17)
		if v17&int32(1) != 0 {
			v23 = v12
		} else {
			v23 = base.F64_sqrt(v8)
		}
		return v23
	}
}
func F__ZN14Item_func_week25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v9 != int32(2) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 860, 4)))
		m.T0[v15].(func(*base.Module, int32, int32))(m, v7+int32(8), l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			v23 = F__Z25mark_unsupported_functionPKcS0_Pvj(m, v20, int32(8894286), l1, int32(4))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v23
				m.G0 = v7 + int32(16)
				return v25
			}
		}
	} else {
		v25 = int32(0)
		m.G0 = v7 + int32(16)
		return v25
	}
}
func F__ZN14Item_load_file18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v13 = v11 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
	if v8&int32(4096) != 0 {
		v19 = int32(223)
	} else {
		v19 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v19
	return int32(0)
}
func F__ZN14Item_outer_ref10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 1))))
	if v9&int32(4) == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, v8, l1, l2)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v60 = int32(1)
				return v60
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = v22
				v25 = v21
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 1))))
				if v26&int32(4) == int32(0) {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4)))
					v34 = m.T0[v33].(func(*base.Module, int32, int32, int32) int32)(m, v23, l1, v25)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						if v34 != 0 {
							v45 = int32(1)
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							if v48 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
							} else {
							}
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
							v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									v60 = v45
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
									v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
									v60 = v45
								}
								return v60
							}
						} else {
							v37 = int32(1)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
							v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v23, v37)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								if v41 != 0 {
									v45 = v37
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
									if v48 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
									} else {
									}
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
									v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										if v54 != 0 {
											v60 = v45
										} else {
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
											v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
											v60 = v45
										}
										return v60
									}
								} else {
									v43 = F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return int32(0)
									} else {
										v45 = v43
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
										if v48 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
										} else {
										}
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
										v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return int32(0)
										} else {
											if v54 != 0 {
												v60 = v45
											} else {
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
												v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
												v60 = v45
											}
											return v60
										}
									}
								}
							}
						}
					}
				} else {
					v37 = int32(1)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v23, v37)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 != 0 {
							v45 = v37
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							if v48 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
							} else {
							}
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
							v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									v60 = v45
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
									v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
									v60 = v45
								}
								return v60
							}
						} else {
							v43 = F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								v45 = v43
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
								if v48 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
								} else {
								}
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
								v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 != 0 {
										v60 = v45
									} else {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
										v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
										v60 = v45
									}
									return v60
								}
							}
						}
					}
				}
			}
		}
	} else {
		v23 = v8
		v25 = v7
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 1))))
		if v26&int32(4) == int32(0) {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32, int32, int32) int32)(m, v23, l1, v25)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v34 != 0 {
					v45 = int32(1)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					if v48 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
					} else {
					}
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
					v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 != 0 {
							v60 = v45
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
							v60 = v45
						}
						return v60
					}
				} else {
					v37 = int32(1)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v23, v37)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 != 0 {
							v45 = v37
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							if v48 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
							} else {
							}
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
							v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									v60 = v45
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
									v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
									v60 = v45
								}
								return v60
							}
						} else {
							v43 = F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								v45 = v43
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
								if v48 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
								} else {
								}
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
								v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 != 0 {
										v60 = v45
									} else {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
										v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
										v60 = v45
									}
									return v60
								}
							}
						}
					}
				}
			}
		} else {
			v37 = int32(1)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
			v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v23, v37)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				if v41 != 0 {
					v45 = v37
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					if v48 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
					} else {
					}
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
					v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 != 0 {
							v60 = v45
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
							v60 = v45
						}
						return v60
					}
				} else {
					v43 = F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v45 = v43
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
						if v48 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
						} else {
						}
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							if v54 != 0 {
								v60 = v45
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
								v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v57
								v60 = v45
							}
							return v60
						}
					}
				}
			}
		}
	}
}
func F__ZN14Item_outer_ref26check_inner_refs_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = v5
	goto L2
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v18
	return int32(0)
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 169, 1))) = uint8(v16)
	goto L1
L4:
	;
	if l0 != v12 {
		v8 = v10
		goto L2
	} else {
		goto L5
	}
L5:
	;
	goto L3
}
func F__ZN14Item_real_func7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 float64
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int64
	_ = v48
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int64(0)
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
		v15 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v15)
		v17 = base.F64_nearest(v10)
		if v14 != 0 {
			if base.F64_lt(v17, float64(0)) != 0 {
				v20 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v20)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(0)
			} else {
				if base.F64_ge(v17, float64(1.8446744073709552e+19)) != 0 {
					v26 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v26)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(-1)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = base.I64_trunc_sat_f64_u(v17)
				}
			}
		} else {
			if base.F64_le(v17, float64(-9.223372036854776e+18)) != 0 {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(-9223372036854775807 - 1)
				v37 = base.F64_lt(v17, float64(-9.223372036854776e+18))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v37)
			} else {
				if base.F64_ge(v17, float64(9.223372036854776e+18)) != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(9223372036854775807)
					v44 = base.F64_gt(v17, float64(9.223372036854776e+18))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v44)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = base.I64_trunc_sat_f64_s(v17)
				}
			}
		}
		v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
		m.G0 = v6 + int32(16)
		return v48
	}
}
func F__ZN14Item_subselect30unmark_as_eliminated_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v3)
	return v3
}
func F__ZN14Item_sum_ntile7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	if v7 == int64(0) {
		v10 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v10)
		return int64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v15)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int64(0)
		} else {
			if int64(0) < v18 {
				v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
				if v18 == v24 {
					v36 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v36)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v18
					v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
					v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
					v41 = base.I64_div_u_s(v40, v18)
					v43 = v40 - v41*v18
					v44 = int64(-1)
					v48 = v41 + int64(1)
					v50 = base.B2i32(base.Ui64(v43*v48) < base.Ui64(v39))
					if base.Ui64(v43*v48) < base.Ui64(v39) {
						v51 = v43 ^ v44
					} else {
						v51 = v44
					}
					if base.Ui64(v43*v48) < base.Ui64(v39) {
						v53 = v41
					} else {
						v53 = v48
					}
					v54 = base.I64_div_u_s(v39+v51, v53)
					return v54 + int64(1)
				} else {
					if v24 == int64(0) {
						v36 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v36)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v18
						v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
						v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
						v41 = base.I64_div_u_s(v40, v18)
						v43 = v40 - v41*v18
						v44 = int64(-1)
						v48 = v41 + int64(1)
						v50 = base.B2i32(base.Ui64(v43*v48) < base.Ui64(v39))
						if base.Ui64(v43*v48) < base.Ui64(v39) {
							v51 = v43 ^ v44
						} else {
							v51 = v44
						}
						if base.Ui64(v43*v48) < base.Ui64(v39) {
							v53 = v41
						} else {
							v53 = v48
						}
						v54 = base.I64_div_u_s(v39+v51, v53)
						return v54 + int64(1)
					} else {
						v30 = int32(0)
						F_my_error(m, int32(4024), v30, v30)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int64(0)
						} else {
							return int64(1)
						}
					}
				}
			} else {
				v30 = int32(0)
				F_my_error(m, int32(4024), v30, v30)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int64(0)
				} else {
					return int64(1)
				}
			}
		}
	}
}
