package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL7cmp_rowPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 20, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZL7eq_funcP3THDiP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int64
	_ = v142
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v167 int64
	_ = v167
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216, v216__h uint64
	_, _ = v216, v216__h
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int64
	_ = v248
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v271 int32
	_ = v271
	var v273 int64
	_ = v273
	var v305 int64
	_ = v305
	var v307 int64
	_ = v307
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int64
	_ = v354
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v379 int64
	_ = v379
	var v411 int64
	_ = v411
	var v413 int64
	_ = v413
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v428, v428__h uint64
	_, _ = v428, v428__h
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int64
	_ = v460
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v483 int32
	_ = v483
	var v485 int64
	_ = v485
	var v517 int64
	_ = v517
	var v519 int64
	_ = v519
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v534, v534__h uint64
	_, _ = v534, v534__h
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int64
	_ = v566
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v589 int32
	_ = v589
	var v591 int64
	_ = v591
	var v623 int64
	_ = v623
	var v625 int64
	_ = v625
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v640, v640__h uint64
	_, _ = v640, v640__h
	var v657 int32
	_ = v657
	v5 = int32(0)
	v7, v7__h = 0x0, 0x0
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	switch l1 - int32(33) {
	case 0:
		v125 = F_alloc_root(m, v11, int32(440))
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v132 = m.ExcPending
			if v132 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v125 == int32(0) {
				v657 = v5
				return v657
			} else {
				v135 = F__ZN4ItemC2EP3THD(m, v125, l0)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 96, 4))) = int32(2)
				v138 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 80, 4))) = v138
				v140 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 112, 1))) = uint8(v140)
				v142 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 104, 8))) = v142
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 92, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 120, 8))) = v142
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(16362360)
				v151 = v135 + int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 84, 4))) = v151
				v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 68, 2))))
				v155 = v153 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 68, 2))) = uint16(v155)
				v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(16363304)
				v165 = v158 | v157
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 70, 2))) = uint16(v165)
				v167 = int64(80)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 200, 8))) = v167
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 192, 4))) = v135 + int32(210)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 184, 8))) = v142
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 168, 4))) = v138
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 164, 1))) = uint8(v140)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 148, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 144, 4))) = int32(18769668)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 140, 4))) = v135 + int32(92)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 136, 4))) = v151
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 208, 2))) = uint16(v138)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 300, 8))) = v167
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 309, 1))) = uint8(v138)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 292, 4))) = v135 + int32(310)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 196, 4))) = v138
				v199 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				v201 = v199 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v201)>>(uint(int64(32))%64))) != 0 {
					v206 = int32(-1)
				} else {
					v206 = base.I32_wrap_i64(v201)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v206
				v208 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 308, 1))) = uint8(v208)
				v210 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 392, 4))) = v210
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 296, 4))) = v208
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 412, 2))) = uint16(v208)
				v216, v216__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v135, int32(396), v216, v216__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 416, 4))) = v210
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 436, 2))) = uint16(v208)
				base.Simd_p_v128_store(m, v135, int32(420), v7, v7__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 128, 4))) = int32(16760772)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(16759860)
				return v135
			}
		}
	default:
		v657 = v5
		return v657
	case 27:
		v549 = F_alloc_root(m, v11, int32(440))
		mBase = m.M
		v550 = m.ExcPending
		if v550 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v556 = m.ExcPending
			if v556 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v549 == int32(0) {
				v657 = v5
			} else {
				v559 = F__ZN4ItemC2EP3THD(m, v549, l0)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 96, 4))) = int32(2)
				v562 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 80, 4))) = v562
				v564 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 112, 1))) = uint8(v564)
				v566 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 104, 8))) = v566
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 92, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 120, 8))) = v566
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4))) = int32(16362360)
				v575 = v559 + int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 84, 4))) = v575
				v577 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 68, 2))))
				v579 = v577 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 68, 2))) = uint16(v579)
				v581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v582 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4))) = int32(16363304)
				v589 = v582 | v581
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 70, 2))) = uint16(v589)
				v591 = int64(80)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 200, 8))) = v591
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 192, 4))) = v559 + int32(210)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 184, 8))) = v566
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 168, 4))) = v562
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 164, 1))) = uint8(v564)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 148, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 144, 4))) = int32(18769668)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 140, 4))) = v559 + int32(92)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 136, 4))) = v575
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 208, 2))) = uint16(v562)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 300, 8))) = v591
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 309, 1))) = uint8(v562)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 292, 4))) = v559 + int32(310)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 196, 4))) = v562
				v623 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				v625 = v623 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v625)>>(uint(int64(32))%64))) != 0 {
					v630 = int32(-1)
				} else {
					v630 = base.I32_wrap_i64(v625)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 4, 4))) = v630
				v632 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 308, 1))) = uint8(v632)
				v634 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 392, 4))) = v634
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 296, 4))) = v632
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 412, 2))) = uint16(v632)
				v640, v640__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v559, int32(396), v640, v640__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 416, 4))) = v634
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 436, 2))) = uint16(v632)
				base.Simd_p_v128_store(m, v559, int32(420), v7, v7__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 128, 4))) = int32(16235272)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4))) = int32(16234360)
				v657 = v559
			}
			return v657
		}
	case 28:
		v15 = F_alloc_root(m, v11, int32(448))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v15 == int32(0) {
				v657 = v5
				return v657
			} else {
				v27 = F__ZN4ItemC2EP3THD(m, v15, l0)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = int32(2)
				v30 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v30
				v32 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 1))) = uint8(v32)
				v34 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 8))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 120, 8))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16362360)
				v43 = v27 + int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4))) = v43
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 2))))
				v47 = v45 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 2))) = uint16(v47)
				v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16363304)
				v57 = v50 | v49
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))) = uint16(v57)
				v59 = int64(80)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 200, 8))) = v59
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = v27 + int32(210)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 8))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 168, 4))) = v30
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 1))) = uint8(v32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 148, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 144, 4))) = int32(18769668)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 140, 4))) = v27 + int32(92)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 136, 4))) = v43
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 208, 2))) = uint16(v30)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 300, 8))) = v59
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 309, 1))) = uint8(v30)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 292, 4))) = v27 + int32(310)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 196, 4))) = v30
				v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				v93 = v91 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(32))%64))) != 0 {
					v98 = int32(-1)
				} else {
					v98 = base.I32_wrap_i64(v93)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v98
				v100 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 308, 1))) = uint8(v100)
				v102 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 392, 4))) = v102
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 296, 4))) = v100
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 412, 2))) = uint16(v100)
				v108, v108__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v27, int32(396), v108, v108__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 416, 4))) = v102
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 436, 2))) = uint16(v100)
				base.Simd_p_v128_store(m, v27, int32(420), v7, v7__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 440, 4))) = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4))) = int32(16230468)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16229556)
				return v27
			}
		}
	case 29:
		v443 = F_alloc_root(m, v11, int32(440))
		mBase = m.M
		v444 = m.ExcPending
		if v444 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v450 = m.ExcPending
			if v450 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v443 == int32(0) {
				v657 = v5
				return v657
			} else {
				v453 = F__ZN4ItemC2EP3THD(m, v443, l0)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 96, 4))) = int32(2)
				v456 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 80, 4))) = v456
				v458 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 112, 1))) = uint8(v458)
				v460 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 104, 8))) = v460
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 92, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 120, 8))) = v460
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4))) = int32(16362360)
				v469 = v453 + int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 84, 4))) = v469
				v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 68, 2))))
				v473 = v471 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 68, 2))) = uint16(v473)
				v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4))) = int32(16363304)
				v483 = v476 | v475
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 70, 2))) = uint16(v483)
				v485 = int64(80)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 200, 8))) = v485
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 192, 4))) = v453 + int32(210)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 184, 8))) = v460
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 168, 4))) = v456
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 164, 1))) = uint8(v458)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 148, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 144, 4))) = int32(18769668)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 140, 4))) = v453 + int32(92)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 136, 4))) = v469
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 208, 2))) = uint16(v456)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 300, 8))) = v485
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 309, 1))) = uint8(v456)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 292, 4))) = v453 + int32(310)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 196, 4))) = v456
				v517 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				v519 = v517 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v519)>>(uint(int64(32))%64))) != 0 {
					v524 = int32(-1)
				} else {
					v524 = base.I32_wrap_i64(v519)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4))) = v524
				v526 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 308, 1))) = uint8(v526)
				v528 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 392, 4))) = v528
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 296, 4))) = v526
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 412, 2))) = uint16(v526)
				v534, v534__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v453, int32(396), v534, v534__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 416, 4))) = v528
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 436, 2))) = uint16(v526)
				base.Simd_p_v128_store(m, v453, int32(420), v7, v7__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 128, 4))) = int32(16233352)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4))) = int32(16232440)
				return v453
			}
		}
	case 41:
		v337 = F_alloc_root(m, v11, int32(440))
		mBase = m.M
		v338 = m.ExcPending
		if v338 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v344 = m.ExcPending
			if v344 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v337 == int32(0) {
				v657 = v5
				return v657
			} else {
				v347 = F__ZN4ItemC2EP3THD(m, v337, l0)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 96, 4))) = int32(2)
				v350 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 80, 4))) = v350
				v352 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 112, 1))) = uint8(v352)
				v354 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 104, 8))) = v354
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 92, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 120, 8))) = v354
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = int32(16362360)
				v363 = v347 + int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 84, 4))) = v363
				v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 68, 2))))
				v367 = v365 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 68, 2))) = uint16(v367)
				v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v370 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = int32(16363304)
				v377 = v370 | v369
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 70, 2))) = uint16(v377)
				v379 = int64(80)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 200, 8))) = v379
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 192, 4))) = v347 + int32(210)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 184, 8))) = v354
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 168, 4))) = v350
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 164, 1))) = uint8(v352)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 148, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 144, 4))) = int32(18769668)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 140, 4))) = v347 + int32(92)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 136, 4))) = v363
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 208, 2))) = uint16(v350)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 300, 8))) = v379
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 309, 1))) = uint8(v350)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 292, 4))) = v347 + int32(310)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 196, 4))) = v350
				v411 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				v413 = v411 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v413)>>(uint(int64(32))%64))) != 0 {
					v418 = int32(-1)
				} else {
					v418 = base.I32_wrap_i64(v413)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 4, 4))) = v418
				v420 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 308, 1))) = uint8(v420)
				v422 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 392, 4))) = v422
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 296, 4))) = v420
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 412, 2))) = uint16(v420)
				v428, v428__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v347, int32(396), v428, v428__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 416, 4))) = v422
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 436, 2))) = uint16(v420)
				base.Simd_p_v128_store(m, v347, int32(420), v7, v7__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 128, 4))) = int32(16234312)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = int32(16233400)
				return v347
			}
		}
	case 42:
		v231 = F_alloc_root(m, v11, int32(440))
		mBase = m.M
		v232 = m.ExcPending
		if v232 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v238 = m.ExcPending
			if v238 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v231 == int32(0) {
				v657 = v5
				return v657
			} else {
				v241 = F__ZN4ItemC2EP3THD(m, v231, l0)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 96, 4))) = int32(2)
				v244 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 80, 4))) = v244
				v246 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 112, 1))) = uint8(v246)
				v248 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 104, 8))) = v248
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 92, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 120, 8))) = v248
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = int32(16362360)
				v257 = v241 + int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 84, 4))) = v257
				v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 68, 2))))
				v261 = v259 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 68, 2))) = uint16(v261)
				v263 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = int32(16363304)
				v271 = v264 | v263
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 70, 2))) = uint16(v271)
				v273 = int64(80)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 200, 8))) = v273
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 192, 4))) = v241 + int32(210)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 184, 8))) = v248
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 168, 4))) = v244
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 164, 1))) = uint8(v246)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 148, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 144, 4))) = int32(18769668)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 140, 4))) = v241 + int32(92)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 136, 4))) = v257
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 208, 2))) = uint16(v244)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 300, 8))) = v273
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 309, 1))) = uint8(v244)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 292, 4))) = v241 + int32(310)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 196, 4))) = v244
				v305 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				v307 = v305 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v307)>>(uint(int64(32))%64))) != 0 {
					v312 = int32(-1)
				} else {
					v312 = base.I32_wrap_i64(v307)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4))) = v312
				v314 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 308, 1))) = uint8(v314)
				v316 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 392, 4))) = v316
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 296, 4))) = v314
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 412, 2))) = uint16(v314)
				v322, v322__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v241, int32(396), v322, v322__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 416, 4))) = v316
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 436, 2))) = uint16(v314)
				base.Simd_p_v128_store(m, v241, int32(420), v7, v7__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 128, 4))) = int32(16232392)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = int32(16231480)
				return v241
			}
		}
	}
}
