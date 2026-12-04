package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Alter_info16algorithm_clauseEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v2 != int32(5) {
		v6 = v2
	} else {
		v6 = int32(0)
	}
	if base.Ui32(v6) <= base.Ui32(int32(5)) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6<<(uint(int32(2))%32))), 16846012, 4)))
		v13 = v11
	} else {
		v13 = int32(0)
	}
	return v13
}
func F__ZNK10Le_creator6createEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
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
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16363304)
			v51 = v44 | v43
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18769668)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16234312)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16233400)
		} else {
		}
		return v11
	}
}
func F__ZNK10Lt_creator6createEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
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
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16363304)
			v51 = v44 | v43
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18769668)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16235272)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16234360)
		} else {
		}
		return v11
	}
}
func F__ZNK10MDL_ticket7get_keyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	return v2
}
func F__ZNK10inode_info10get_unusedEtPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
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
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int64
	_ = v214
	var v215 int64
	_ = v215
	var v217 int64
	_ = v217
	var v219 int64
	_ = v219
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v228 int64
	_ = v228
	var v248 int64
	_ = v248
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int64
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v345 int32
	_ = v345
	var v364 int32
	_ = v364
	var v368 int64
	_ = v368
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int64
	_ = v401
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v439 int32
	_ = v439
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v483 int32
	_ = v483
	var v505 int32
	_ = v505
	var v531 int32
	_ = v531
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v577 int32
	_ = v577
	var v604 int32
	_ = v604
	var v629 int32
	_ = v629
	v4 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(32)
	m.G0 = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v4
	v36 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, int64(0), v27+int32(12), v4, v4)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v36 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 168, 4)))
	v41 = v40 + l1
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 192, 4)))
	if v45&int32(16) != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	m.G0 = v27 + int32(32)
	return v629
L6:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 2))))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v76) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v52 = v45&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v52) {
		v70 = int32(-60)
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v62 = int32(base.Ui32(v45)>>(uint(int32(1))%32)) & int32(7)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v62 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52<<(uint(int32(1))%32))), 16875420, 2))))
	v70 = v57
	goto L6
L11:
	;
	v66 = int32(512) << (uint(v62) % 32)
	goto L13
L12:
	;
	v66 = v65
	goto L13
L13:
	;
	v70 = v66 - int32(60)
	goto L6
L14:
	;
	v84 = int32(192)
	goto L16
L15:
	;
	v84 = int32(base.Ui32(int32(524288))>>(uint(v76)%32))<<(uint(int32(2))%32) - int32(-64)
	goto L16
L16:
	;
	v85 = base.I32_div_u_s(v70, v84)
	if v42 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v604 = base.AtomicRmwSub32(m, v36, int32(180), int32(1))
	goto L5
L18:
	;
	v88 = int32(8)
	v93 = int32(16)
	v96 = int32(-16711936)
	v116 = v72<<(uint(v88)%32) | int32(base.Ui32(v72)>>(uint(v88)%32))
	v117 = v36
	v127 = int32(base.Ui32((v71^base.I32_rotr(v71, v93))&v96)>>(uint(v88)%32)) ^ base.I32_rotr(v71, v88)
	v131 = int32(base.Ui32((v42^base.I32_rotr(v42, v93))&v96)>>(uint(v88)%32)) ^ base.I32_rotr(v42, v88)
	goto L19
L19:
	;
	v138 = v116 & int32(65535)
	if base.Ui32(int32(38)) <= base.Ui32(v138) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L17
L21:
	;
	v156 = base.I64_extend_i32_u(v127)
	v159 = int32(0)
	v161 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v156, v27+int32(12), v159, v159)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L1
	} else {
		goto L29
	}
L22:
	;
	v143 = base.AtomicLoad32_16u(m, v117, int32(178))
	v145 = v143 & int32(7)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v145 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(37)
	goto L17
L25:
	;
	v149 = int32(512) << (uint(v145) % 32)
	goto L27
L26:
	;
	v149 = v148
	goto L27
L27:
	;
	if base.Ui32(v138) < base.Ui32(v149-int32(8)) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	if v161 == int32(0) {
		goto L17
	} else {
		goto L30
	}
L30:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 168, 4)))
	v166 = v165 + v138
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 10, 2))))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 6, 4)))
	if base.Ui32(v84) <= base.Ui32(v70) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v174 = int32(0)
	goto L34
L32:
	;
	goto L33
L33:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v560 = base.AtomicRmwSub32(m, v161, int32(180), int32(1))
	if v557 != 0 {
		goto L17
	} else {
		goto L90
	}
L34:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v200) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L33
L36:
	;
	v531 = v174 + int32(1)
	if base.Ui32(v531) < base.Ui32(v85) {
		v174 = v531
		goto L34
	} else {
		goto L89
	}
L37:
	;
	v208 = int32(192)
	goto L39
L38:
	;
	v208 = int32(base.Ui32(int32(524288))>>(uint(v200)%32))<<(uint(int32(2))%32) - int32(-64)
	goto L39
L39:
	;
	v209 = v208 * v174
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 168, 4)))
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+v210+int32(50))), 0, 8)))
	v215 = int64(56)
	v217 = int64(65280)
	v219 = int64(40)
	v222 = int64(16711680)
	v224 = int64(24)
	v226 = int64(4278190080)
	v228 = int64(8)
	v248 = int64(base.Ui64(v214)>>(uint(v228)%64))&v226 | int64(base.Ui64(v214)>>(uint(v224)%64))&v222 | (int64(base.Ui64(v214)>>(uint(v219)%64))&v217 | int64(base.Ui64(v214)>>(uint(v215)%64)))
	if base.I32_wrap_i64(v248)-int32(1) != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v256 = base.B2i32(base.Ui64(v214<<(uint(v215)%64)|v214&v217<<(uint(v219)%64)|(v214&v222<<(uint(v224)%64)|v214&v226<<(uint(v228)%64))|v248) <= base.Ui64(int64(2)))
	goto L42
L41:
	;
	v256 = int32(0)
	goto L42
L42:
	;
	if v256 != 0 {
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v257 = int32(37)
	v259 = v209 + int32(50)
	v261 = v259 & int32(65534)
	if base.Ui32(v261) < base.Ui32(int32(38)) {
		v483 = v257
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v483
	v505 = base.AtomicRmwSub32(m, v161, int32(180), int32(1))
	goto L17
L45:
	;
	v266 = base.AtomicLoad32_16u(m, v161, int32(178))
	v268 = v266 & int32(7)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v268 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v272 = int32(512) << (uint(v268) % 32)
	goto L48
L47:
	;
	v272 = v271
	goto L48
L48:
	;
	if base.Ui32(v272-int32(8)) <= base.Ui32(v261) {
		v483 = v257
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v277 = v156<<(uint(int64(32))%64) | base.I64_extend_i32_u(v261)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 8))) = v277
	v281 = int32(0)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v282 == v281 {
		v439 = v281
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v439 != 0 {
		goto L36
	} else {
		goto L82
	}
L51:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(24))), 0, 8)))
	v288 = int32(1540483477)
	v289 = base.I32_wrap_i64(v286) * v288
	v290 = int32(24)
	v303 = base.I32_wrap_i64(int64(base.Ui64(v286)>>(uint(int64(32))%64))) * v288
	v309 = ((int32(base.Ui32(v289)>>(uint(v290)%32))^v289)*v288^int32(-561034072))*v288 ^ (int32(base.Ui32(v303)>>(uint(v290)%32))^v303)*v288
	v314 = (int32(base.Ui32(v309)>>(uint(int32(13))%32)) ^ v309) * v288
	v317 = int32(base.Ui32(v314)>>(uint(int32(15))%32)) ^ v314
	v318 = int32(1)
	v321 = base.I32_popcnt(v282)
	if base.Ui32(v321) <= base.Ui32(v318) {
		v326 = v317 & (v282 - v318)
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v326<<(uint(int32(2))%32))), 0, 4)))
	if v330 == int32(0) {
		v439 = v281
		goto L50
	} else {
		goto L55
	}
L53:
	;
	if base.Ui32(v317) < base.Ui32(v282) {
		v326 = v317
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v325 = base.I32_rem_u_s(v317, v282)
	v326 = v325
	goto L52
L55:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	if v333 == int32(0) {
		v439 = v281
		goto L50
	} else {
		goto L56
	}
L56:
	;
	if base.Ui32(v321) < base.Ui32(int32(2)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v439 = v409
	goto L50
L58:
	;
	v345 = v333
	goto L61
L59:
	;
	goto L60
L60:
	;
	v376 = v333
	goto L70
L61:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 4, 4)))
	if v364 != v317 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v439 = v281
	goto L50
L63:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	if v370 != 0 {
		v345 = v370
		goto L61
	} else {
		goto L69
	}
L64:
	;
	if (v282-int32(1))&v364 != v326 {
		v439 = v281
		goto L50
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 8, 8)))
	if v368 == v286 {
		v409 = v345
		goto L57
	} else {
		goto L68
	}
L67:
	;
	goto L63
L68:
	;
	goto L63
L69:
	;
	goto L62
L70:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 4)))
	if v395 != v317 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v439 = v281
	goto L50
L72:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	if v403 != 0 {
		v376 = v403
		goto L70
	} else {
		goto L81
	}
L73:
	;
	if base.Ui32(v282) <= base.Ui32(v395) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 8, 8)))
	if v401 == v286 {
		v409 = v376
		goto L57
	} else {
		goto L80
	}
L76:
	;
	v398 = base.I32_rem_u_s(v395, v282)
	v399 = v398
	goto L78
L77:
	;
	v399 = v395
	goto L78
L78:
	;
	if v399 != v326 {
		v439 = v281
		goto L50
	} else {
		goto L79
	}
L79:
	;
	goto L72
L80:
	;
	goto L72
L81:
	;
	goto L71
L82:
	;
	if base.Ui32(v259&int32(65535)) < base.Ui32(int32(38)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v483 = int32(17)
	goto L44
L84:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 76, 4)))
	if base.Ui32(v458) <= base.Ui32(v127) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v461-int32(8)) <= base.Ui32(v261) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = v277
	v469 = v27 + int32(16)
	F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v27+int32(24), l2, v469, v469)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L1
	} else {
		goto L87
	}
L87:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 1))))
	if v474 == int32(1) {
		goto L36
	} else {
		goto L88
	}
L88:
	;
	goto L83
L89:
	;
	goto L35
L90:
	;
	v561 = int32(8)
	v577 = v131 - int32(1)
	if v577 != 0 {
		v116 = v167<<(uint(v561)%32) | int32(base.Ui32(v167)>>(uint(v561)%32))
		v117 = v161
		v127 = int32(base.Ui32((v168^base.I32_rotr(v168, int32(16)))&int32(-16711936))>>(uint(v561)%32)) ^ base.I32_rotr(v168, v561)
		v131 = v577
		goto L19
	} else {
		goto L91
	}
L91:
	;
	goto L20
}
func F__ZNK12Schema_maxdb13map_data_typeEP3THDPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	if base.B2i32(l2 != int32(18769944))&base.B2i32(l2 != int32(18769956)) != 0 {
		v14 = l2
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397891, 0, 1))))
		if v12 != 0 {
			v13 = int32(18770004)
		} else {
			v13 = int32(18769968)
		}
		v14 = v13
	}
	return v14
}
func F__ZNK12Sql_cmd_call16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	return int32(88)
}
func F__ZNK12Sys_var_enum17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v4<<(uint(int32(2))%32))), 0, 4)))
	return v8
}
func F__ZNK12Sys_var_path17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v284 int32
	_ = v284
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	v5 = l1 + int32(2648)
	v6 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	if v15 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v144 = F_alloc_root(m, v141, v140+int32(1))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v140 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = v6
	v26 = v6
	goto L5
L5:
	;
	v32 = v5 + v26<<(uint(int32(3))%32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v126 = int32(1)
	if base.Ui32(v122) <= base.Ui32(v126) {
		goto L23
	} else {
		goto L24
	}
L7:
	;
	v122 = v113 + v24 + int32(3)
	v124 = v26 + int32(1)
	if v124 != v15 {
		v24 = v122
		v26 = v124
		goto L5
	} else {
		goto L22
	}
L8:
	;
	v35 = v32
	goto L10
L9:
	;
	v35 = int32(17040960)
	goto L10
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v36 == int32(0) {
		v113 = int32(0)
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v36) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v47 = v36 & int32(-4)
	v49 = v39
	v51 = v47
	v52, v52__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v36)
	goto L15
L13:
	;
	v83 = v36
	v86 = int32(0)
	goto L14
L14:
	;
	v93 = v86 + v39
	v94 = v36 - v86
	v95 = v83
	goto L19
L15:
	;
	v66, v66__h = base.Simd_p_fx291(m, v49, v52, v52__h, 0x6060606060606060, 0x6060606060606060, 0x100000001, 0x100000001)
	v67 = int32(4)
	v70 = v51 - v67
	if v70 != 0 {
		v49 = v49 + v67
		v51 = v70
		v52, v52__h = v66, v66__h
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v73, v73__h = base.Simd_p_fx96(m, v66, v66__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v73, v73__h)
	v78 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v36 == v47 {
		v113 = v78
		goto L7
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	v83 = v78
	v86 = v47
	goto L14
L19:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	v105 = v95 + base.B2i32(v102 == int32(96))
	v106 = int32(1)
	v109 = v94 - v106
	if v109 != 0 {
		v93 = v93 + v106
		v94 = v109
		v95 = v105
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v113 = v105
	goto L7
L21:
	;
	goto L20
L22:
	;
	goto L6
L23:
	;
	v129 = v126
	goto L25
L24:
	;
	v129 = v122
	goto L25
L25:
	;
	v140 = v129
	goto L1
L26:
	;
	return int32(0)
L27:
	;
	v148 = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	if v157 == v148 {
		v308 = v144
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v325 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318-v144+v144)), 0, 1))) = uint8(v325)
	return v144
L29:
	;
	v318 = v308 - base.B2i32(base.Ui32(v144) < base.Ui32(v308))
	if base.Ui32(v318) < base.Ui32(v144+v140) {
		goto L63
	} else {
		goto L64
	}
L30:
	;
	v165 = v144
	v168 = v148
	goto L31
L31:
	;
	v176 = v5 + v168<<(uint(int32(3))%32)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
	if v178 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v308 = v300
	goto L29
L33:
	;
	v179 = v176
	goto L35
L34:
	;
	v179 = int32(17040960)
	goto L35
L35:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	if base.Ui32(v140) < base.Ui32(v180+(v165+(int32(3)-v144))) {
		v308 = v165
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	if v184 == int32(8799276) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v302 = v168 + int32(1)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	if base.Ui32(v302) < base.Ui32(v303) {
		v165 = v300
		v168 = v302
		goto L31
	} else {
		goto L62
	}
L38:
	;
	if v180 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v194 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v194)
	v197 = v165 + int32(1)
	if v180 == int32(0) {
		v275 = v197
		goto L44
	} else {
		goto L45
	}
L41:
	;
	base.MemoryCopy(m, v165, int32(8799276), v180)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v189 = v165 + v180
	v190 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))) = uint8(v190)
	v300 = v189 + int32(1)
	goto L37
L44:
	;
	v284 = int32(11360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 2))) = uint16(v284)
	v300 = v275 + int32(2)
	goto L37
L45:
	;
	v200 = int32(0)
	if v180 != int32(1) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v210 = v197
	v211 = v200
	goto L49
L47:
	;
	v252 = v197
	v253 = v200
	goto L48
L48:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v184)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))) = uint8(v262)
	if v262 != int32(96) {
		goto L59
	} else {
		goto L60
	}
L49:
	;
	v219 = v211 + v184
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v220)
	if v220 != int32(96) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v180&int32(1) == int32(0) {
		v275 = v243
		goto L44
	} else {
		goto L58
	}
L51:
	;
	v230 = v210 + int32(1)
	goto L53
L52:
	;
	v226 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1, 1))) = uint8(v226)
	v230 = v210 + int32(2)
	goto L53
L53:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v233)
	if v233 != int32(96) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v243 = v230 + int32(1)
	goto L56
L55:
	;
	v239 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))) = uint8(v239)
	v243 = v230 + int32(2)
	goto L56
L56:
	;
	v245 = v211 + int32(2)
	if v180&int32(-2) != v245 {
		v210 = v243
		v211 = v245
		goto L49
	} else {
		goto L57
	}
L57:
	;
	goto L50
L58:
	;
	v252 = v243
	v253 = v245
	goto L48
L59:
	;
	v275 = v252 + int32(1)
	goto L44
L60:
	;
	goto L61
L61:
	;
	v268 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1, 1))) = uint8(v268)
	v275 = v252 + int32(2)
	goto L44
L62:
	;
	goto L32
L63:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))) = uint8(v321)
	goto L65
L64:
	;
	goto L65
L65:
	;
	goto L28
}
func F__ZNK12Time_zone_db24get_timezone_informationEP5my_tzPK13st_mysql_time(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, v14+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v88
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 32, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	goto L23
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	v33 = int32(0)
	if v23 != int32(1) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v24 = base.I64_extend_i32_s(v20)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	if v26 <= v24 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
	v87 = v30
	goto L3
L8:
	;
	goto L7
L9:
	;
	v38 = v23
	v39 = v33
	goto L12
L10:
	;
	v63 = v33
	goto L11
L11:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v31)), 0, 1))))
	v87 = v32 + v72*int32(12)
	goto L3
L12:
	;
	v49 = int32(base.Ui32(v38+v39) >> (uint(int32(1)) % 32))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v49<<(uint(int32(3))%32))), 0, 8)))
	v54 = base.B2i32(v24 < v53)
	if v24 < v53 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v63 = v56
	goto L11
L14:
	;
	v55 = v49
	goto L16
L15:
	;
	v55 = v38
	goto L16
L16:
	;
	if v24 < v53 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v56 = v39
	goto L19
L18:
	;
	v56 = v49
	goto L19
L19:
	;
	if base.Ui32(int32(1)) < base.Ui32(v55-v56) {
		v38 = v55
		v39 = v56
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L13
L21:
	;
	m.G0 = v14 + int32(16)
	return
L22:
	;
	goto L21
L23:
	;
	v98 = l1 + int32(4)
	v99 = v93 + v94
	v100 = int32(63)
	goto L26
L25:
	;
	v116 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v116)
	goto L22
L26:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v102)
	if v102 == int32(0) {
		goto L22
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	v106 = int32(1)
	v107 = v98 + v106
	v111 = v100 - v106
	if v111 != 0 {
		v98 = v107
		v99 = v99 + v106
		v100 = v111
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
}
func F__ZNK12sp_lex_instr9get_queryEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
	m.T0[v11].(func(*base.Module, int32, int32))(m, v6+int32(8), l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		if v14 != 0 {
			v17 = F__ZN6String6appendEPKcm(m, l1, int32(8927028), int32(7))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v21 = F__ZN6String6appendEPKcm(m, l1, v19, v20)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					m.G0 = v6 + int32(16)
					return
				}
			}
		} else {
			m.G0 = v6 + int32(16)
			return
		}
	}
}
func F__ZNK13Opt_hints_key24get_unfixed_warning_codeEv(m *base.Module, l0 int32) int32 {
	return int32(4222)
}
func F__ZNK13Schema_oracle28find_native_function_builderEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string(m, int32(27464040), l1, l2)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK13SysTablespace13get_incrementEv(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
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
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v9 == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550068, 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
		v90 = v13 << (uint(int32(20)-v16) % 32)
		m.G0 = v7 + int32(160)
		return v90
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19-int32(188))), 0, 4)))
		if base.Ui32(v9) < base.Ui32(v22) {
			v25 = v7 + int32(16)
			base.MemoryFill(m, v25, int32(0), int32(140))
			v31 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v25)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8922582)
				v39 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v31, v7+int32(156))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN2ib5errorD2Ev(m, v31)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(188))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v44
					v48 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v39, v7+int32(12))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZN2ib5errorD2Ev(m, v31)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v61)
								m.ExcVals[0] = uint64(v62)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918998)
						v54 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v48, v7+int32(156))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							v61 = int32(m.ExcTag)
							v62 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZN2ib5errorD2Ev(m, v31)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
							} else {
								{
									m.ExcTag = uint32(v61)
									m.ExcVals[0] = uint64(v62)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v58 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v54, l0+int32(40))
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								v61 = int32(m.ExcTag)
								v62 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZN2ib5errorD2Ev(m, v31)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
								} else {
									{
										m.ExcTag = uint32(v61)
										m.ExcVals[0] = uint64(v62)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								F__ZN2ib5errorD2Ev(m, v31)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(188))), 0, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
									v75 = v74
									v76 = v73
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550068, 0, 4)))
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
									v83 = v78 << (uint(int32(20)-v81) % 32)
									v84 = v75 - v76
									if base.Ui32(v83) < base.Ui32(v84) {
										v86 = v83
									} else {
										v86 = v84
									}
									v90 = v86
									m.G0 = v7 + int32(160)
									return v90
								}
							}
						}
					}
				}
			}
		} else {
			v75 = v9
			v76 = v22
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550068, 0, 4)))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
			v83 = v78 << (uint(int32(20)-v81) % 32)
			v84 = v75 - v76
			if base.Ui32(v83) < base.Ui32(v84) {
				v86 = v83
			} else {
				v86 = v84
			}
			v90 = v86
			m.G0 = v7 + int32(160)
			return v90
		}
	}
}
func F__ZNK13TRP_ROR_UNION16trace_basic_infoEP5PARAMP18Json_writer_object(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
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
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = F__ZN11Json_writer10add_memberEPKc(m, v14, int32(8631794))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10300, 4)))
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v18, int32(8561401))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	v51 = v11 + int32(4)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v55 = v52
	goto L16
L8:
	;
	v33 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16764744)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v37
	if v37 == v33 {
		v49 = v33
		goto L7
	} else {
		goto L13
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
	if v23 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v26)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16764744)
	v49 = v26
	goto L7
L12:
	;
	goto L11
L13:
	;
	v44 = F__ZN11Json_writer10add_memberEPKc(m, v37, int32(8609175))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	F__ZN11Json_writer11start_arrayEv(m, v37)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v49 = v37
	goto L7
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v61 == v55 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	m.G0 = v11 + int32(32)
	return
L18:
	;
	goto L17
L19:
	;
	if v49 == int32(0) {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L28
L22:
	;
	goto L23
L23:
	;
	F__ZN11Json_writer9end_arrayEv(m, v49)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L27
	}
L26:
	;
	goto L18
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10300, 4)))
	if v73 != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16259480)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v119 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L30:
	;
	v108 = int32(m.ExcTag)
	v109 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v114 = F__ZN17Json_writer_arrayD2Ev(m, v11+int32(16))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L44
	}
L31:
	;
	goto L39
L32:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16259480)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v87
	if v87 == v83 {
		goto L31
	} else {
		goto L37
	}
L33:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
	if v74 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16259480)
	goto L31
L36:
	;
	goto L35
L37:
	;
	F__ZN11Json_writer12start_objectEv(m, v87)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	goto L31
L39:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v95, l1, v11)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L29
L41:
	;
	v100 = int32(m.ExcTag)
	v101 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v104 = F__ZN18Json_writer_objectD2Ev(m, v11)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L30
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	{
		m.ExcTag = uint32(v100)
		m.ExcVals[0] = uint64(v101)
		m.ExcPending = 1
	}
	goto L30
L44:
	;
	{
		m.ExcTag = uint32(v108)
		m.ExcVals[0] = uint64(v109)
		m.ExcPending = 1
	}
	goto L4
L45:
	;
	v55 = v55 + int32(4)
	goto L16
L46:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
	if v122&int32(1) != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	goto L48
L48:
	;
	F__ZN11Json_writer10end_objectEv(m, v119)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L45
L50:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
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
}
func F__ZNK13Time_zone_utc24get_timezone_informationEP5my_tzPK13st_mysql_time(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	goto L3
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	return
L2:
	;
	goto L1
L3:
	;
	v9 = l1 + int32(4)
	v10 = int32(8795424)
	v11 = int32(63)
	goto L6
L5:
	;
	v27 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v27)
	goto L2
L6:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v13)
	if v13 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v17 = int32(1)
	v18 = v9 + v17
	v22 = v11 - v17
	if v22 != 0 {
		v9 = v18
		v10 = v10 + v17
		v11 = v22
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
}
func F__ZNK13my_var_sp_row19check_assignabilityEP3THDRK4ListI4ItemEPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v6 = F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m, l0, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v11<<(uint(int32(2))%32))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4)))
		if v16 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			if v17 == int32(16059696) {
				v24 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v24)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 588, 4)))
				return base.B2i32(v26 != v29)
			} else {
				v20 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v20)
				return v20
			}
		} else {
			v20 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v20)
			return v20
		}
	}
}
func F__ZNK14ErrConvInteger11lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v59 int32
	_ = v59
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8)))
	v6 = l1 + int32(4)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 1))))
	if v9&int32(1) != 0 {
		v12 = int32(10)
	} else {
		v12 = int32(-10)
	}
	v17 = m.G0
	v19 = v17 - int32(80)
	if int64(0) <= v4 {
		if v4 != int64(0) {
			v36 = v4
			v37 = v6
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 1))) = uint8(v38)
			v41 = v19 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v36) {
				v44 = v36
				v47 = v41
				for {
					v52 = v47 - int32(1)
					v54 = base.I64_div_u_s(v44, int64(10))
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v44+v54*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v59)
					if base.Ui64(int64(21474836479)) < base.Ui64(v44) {
						v44 = v54
						v47 = v52
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v44) < base.Ui64(int64(10)) {
					v96 = v52
				} else {
					v65 = v54
					v68 = v52
					v75 = base.I32_wrap_i64(v65)
					v76 = v68
					for {
						v81 = v76 - int32(1)
						v83 = base.I32_div_u_s(v75, int32(10))
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
						if base.Ui32(int32(9)) < base.Ui32(v75) {
							v75 = v83
							v76 = v81
							continue
						} else {
							break
						}
						break
					}
					v96 = v81
				}
			} else {
				v65 = v36
				v68 = v41
				v75 = base.I32_wrap_i64(v65)
				v76 = v68
				for {
					v81 = v76 - int32(1)
					v83 = base.I32_div_u_s(v75, int32(10))
					v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
					if base.Ui32(int32(9)) < base.Ui32(v75) {
						v75 = v83
						v76 = v81
						continue
					} else {
						break
					}
					break
				}
				v96 = v81
			}
			v104 = v37 - int32(1)
			v105 = v96
			for {
				v109 = int32(1)
				v110 = v104 + v109
				v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v111)
				if v111 != 0 {
					v104 = v110
					v105 = v105 + v109
					continue
				} else {
					break
				}
				break
			}
			v117 = v110
		} else {
			v32 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v32)
			v117 = l1 + int32(5)
		}
	} else {
		if int32(0) <= v12 {
			if v4 != int64(0) {
				v36 = v4
				v37 = v6
				v38 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 1))) = uint8(v38)
				v41 = v19 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v36) {
					v44 = v36
					v47 = v41
					for {
						v52 = v47 - int32(1)
						v54 = base.I64_div_u_s(v44, int64(10))
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v44+v54*int64(4294967286)))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v59)
						if base.Ui64(int64(21474836479)) < base.Ui64(v44) {
							v44 = v54
							v47 = v52
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v44) < base.Ui64(int64(10)) {
						v96 = v52
					} else {
						v65 = v54
						v68 = v52
						v75 = base.I32_wrap_i64(v65)
						v76 = v68
						for {
							v81 = v76 - int32(1)
							v83 = base.I32_div_u_s(v75, int32(10))
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
							if base.Ui32(int32(9)) < base.Ui32(v75) {
								v75 = v83
								v76 = v81
								continue
							} else {
								break
							}
							break
						}
						v96 = v81
					}
				} else {
					v65 = v36
					v68 = v41
					v75 = base.I32_wrap_i64(v65)
					v76 = v68
					for {
						v81 = v76 - int32(1)
						v83 = base.I32_div_u_s(v75, int32(10))
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
						if base.Ui32(int32(9)) < base.Ui32(v75) {
							v75 = v83
							v76 = v81
							continue
						} else {
							break
						}
						break
					}
					v96 = v81
				}
				v104 = v37 - int32(1)
				v105 = v96
				for {
					v109 = int32(1)
					v110 = v104 + v109
					v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v111)
					if v111 != 0 {
						v104 = v110
						v105 = v105 + v109
						continue
					} else {
						break
					}
					break
				}
				v117 = v110
			} else {
				v32 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v32)
				v117 = l1 + int32(5)
			}
		} else {
			v24 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v24)
			v36 = int64(0) - v4
			v37 = l1 + int32(5)
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 1))) = uint8(v38)
			v41 = v19 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v36) {
				v44 = v36
				v47 = v41
				for {
					v52 = v47 - int32(1)
					v54 = base.I64_div_u_s(v44, int64(10))
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v44+v54*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v59)
					if base.Ui64(int64(21474836479)) < base.Ui64(v44) {
						v44 = v54
						v47 = v52
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v44) < base.Ui64(int64(10)) {
					v96 = v52
				} else {
					v65 = v54
					v68 = v52
					v75 = base.I32_wrap_i64(v65)
					v76 = v68
					for {
						v81 = v76 - int32(1)
						v83 = base.I32_div_u_s(v75, int32(10))
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
						if base.Ui32(int32(9)) < base.Ui32(v75) {
							v75 = v83
							v76 = v81
							continue
						} else {
							break
						}
						break
					}
					v96 = v81
				}
			} else {
				v65 = v36
				v68 = v41
				v75 = base.I32_wrap_i64(v65)
				v76 = v68
				for {
					v81 = v76 - int32(1)
					v83 = base.I32_div_u_s(v75, int32(10))
					v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
					if base.Ui32(int32(9)) < base.Ui32(v75) {
						v75 = v83
						v76 = v81
						continue
					} else {
						break
					}
					break
				}
				v96 = v81
			}
			v104 = v37 - int32(1)
			v105 = v96
			for {
				v109 = int32(1)
				v110 = v104 + v109
				v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v111)
				if v111 != 0 {
					v104 = v110
					v105 = v105 + v109
					continue
				} else {
					break
				}
				break
			}
			v117 = v110
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v117 - v6
	return
}
func F__ZNK15Query_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	return base.B2i32(v2 != int32(0))
}
func F__ZNK18Vers_history_point5printEP6String15enum_query_typePKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v6 = F__ZN6String6appendEPKcm(m, l1, l3, l4)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v10 = v8 << (uint(int32(3)) % 32)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16844160))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16844164))), 0, 4)))
		v17 = F__ZN6String6appendEPKcm(m, l1, v13, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 296, 4)))
			m.T0[v21].(func(*base.Module, int32, int32, int32))(m, v19, l1, l2)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZNK18st_select_lex_unit11explainableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4)))
	if v5 != 0 {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 208, 1))))
		v42 = v6 ^ int32(1)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
		if v10 != 0 {
			v11 = int32(0)
			if v9 == v11 {
				v42 = v11
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4)))
				if v14 == int32(0) {
					v42 = v11
				} else {
					v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 1))))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
					v42 = v17 ^ int32(1) | base.B2i32(v20 != int32(0))
				}
			}
		} else {
			v24 = int32(0)
			if v9 == v24 {
				v42 = v24
			} else {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 481, 1))))
				if v27&int32(8) == int32(0) {
					v42 = v24
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4)))
					if v32 == int32(0) {
						v42 = v24
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 144, 4)))
						v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 128, 8)))
						v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 440, 8)))
						v42 = base.B2i32(v37&v38 == int64(0))
					}
				}
			}
		}
	}
	return v42 & int32(1)
}
func F__ZNK19Field_sys_refcursor8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	var v6 int32
	_ = v6
	F__ZN6String9set_asciiEPKcm(m, l1, int32(8519893), int32(13))
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZNK19Field_time_with_dec8decimalsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	return v2
}
func F__ZNK19Sroutine_hash_entry16sp_cache_routineEP3THDPP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(432)
	m.G0 = v14
	v17 = v14 + int32(32)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v23 = l0 + int32(20)
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 2))))
	v27 = v14 + int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v25
	v32 = l0 + int32(29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v24 - v25 - int32(3)
	v40 = v23 + v25 + int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v40
	if v25 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v40
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(8863664)
		v49 = m.G0
		v51 = v49 - int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = v20
		if v32 != 0 {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
			v54 = v17
			v55 = v32
			v56 = v53
			for {
				v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v59)
				if v59 != 0 {
					v61 = int32(1)
					v54 = v54 + v61
					v55 = v55 + v61
					continue
				} else {
				}
				v66 = v56 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = v66
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
				if v68 != 0 {
					v55 = v68
					v56 = v66
					continue
				} else {
					break
				}
				break
			}
			v69 = v54
		} else {
			v69 = v17
		}
		v74 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
	} else {
		v76 = F___stpcpy(m, v17, v40)
		mBase = m.M
	}
	m.G0 = v20 + int32(16)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 76, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32) int32)(m, v80, l1, v27, l2)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		return int32(0)
	} else {
		m.G0 = v14 + int32(432)
		return v83
	}
}
func F__ZNK28Sp_handler_package_procedure16sp_cache_routineEP3THDPK23Database_qualified_namePP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	v11 = m.G0
	v13 = v11 - int32(224)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v19 = F_strlen(m, v15)
	mBase = m.M
	v26 = v19 + int32(1)
	goto L4
L1:
	;
	v61 = m.G0
	v63 = v61 - int32(32)
	m.G0 = v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v66 != 0 {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	if v38 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	goto L2
L4:
	;
	v28 = int32(0)
	if v26 == v28 {
		v38 = v28
		goto L3
	} else {
		goto L6
	}
L5:
	;
	v38 = v33
	goto L3
L6:
	;
	v32 = v26 - int32(1)
	v33 = v32 + v15
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v34 != int32(46) {
		v26 = v32
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v42
	goto L1
L9:
	;
	goto L10
L10:
	;
	v45 = v13 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v45
	v47 = int32(201)
	v48 = v38 - v15
	if base.Ui32(v47) <= base.Ui32(v48) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v51 = v47
	goto L13
L12:
	;
	v51 = v48
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v51
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	base.MemoryCopy(m, v45, v15, v51)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v45)), 0, 1))) = uint8(v55)
	goto L1
L17:
	;
	if v80 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	F_lex_string_casedn_root(m, v63+int32(12), v69, v70, v71)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v80 = v78
	v81 = v79
	goto L17
L21:
	;
	return int32(0)
L22:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	v80 = v76
	v81 = v77
	goto L17
L23:
	;
	m.G0 = v63 + int32(32)
	m.G0 = v13 + int32(224)
	return v163
L24:
	;
	v163 = int32(1)
	goto L23
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4))) = v80
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 1))) = uint8(v87)
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4))) = v87
	v99 = F__ZNK10Sp_handler16sp_cache_routineEP3THDPK23Database_qualified_namePP7sp_head(m, int32(18561416), l1, v63+int32(12), v63+int32(8))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	if v99 != 0 {
		v163 = v99
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	if v101 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, v101)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L21
	} else {
		goto L32
	}
L30:
	;
	v106 = v87
	goto L31
L31:
	;
	v107 = int32(0)
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v112 = base.I32_wrap_i64(v108)
	v116 = F_strlen(m, v112)
	mBase = m.M
	v123 = v116 + int32(1)
	goto L35
L32:
	;
	v106 = v104
	goto L31
L33:
	;
	if v135 != 0 {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	goto L33
L35:
	;
	v125 = int32(0)
	if v123 == v125 {
		v135 = v125
		goto L34
	} else {
		goto L37
	}
L36:
	;
	v135 = v130
	goto L34
L37:
	;
	v129 = v123 - int32(1)
	v130 = v129 + v112
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v131 != int32(46) {
		v123 = v129
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v140 = v135 - v112 + int32(1)
	goto L41
L40:
	;
	v140 = int32(0)
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = base.I32_wrap_i64(int64(base.Ui64(v108)>>(uint(int64(32))%64))) - v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v112 + v140
	if v106 == int32(0) {
		v158 = v107
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v158
	v163 = v99
	goto L23
L43:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 24, 4)))
	v151 = m.T0[v150].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L21
	} else {
		goto L44
	}
L44:
	;
	v153 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v106+int32(2520), v63, v151)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L21
	} else {
		goto L45
	}
L45:
	;
	if v153 == int32(0) {
		v158 = v107
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4396, 4)))
	v158 = v157
	goto L42
}
func F__ZNK30Func_handler_add_time_datetime18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 284, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v11)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 260, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, v20, v9, v11)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v33 = v24
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v36 = F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m, v9, v35)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
						if base.Ui32(v36) < base.Ui32(v33) {
							v44 = v33
						} else {
							v44 = v36
						}
						if base.Ui32(int32(6)) <= base.Ui32(v44) {
							v47 = int32(6)
						} else {
							v47 = v44
						}
						v48 = base.I64_extend_i32_u(v47)
						if v44 != 0 {
							v53 = int64(20)
						} else {
							v53 = int64(19)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v48<<(uint(int64(32))%64) | (v53 + v48)
						return int32(0)
					}
				}
			}
		} else {
			v26 = int32(6)
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))))
			if base.Ui32(v26) <= base.Ui32(v27) {
				v30 = v26
			} else {
				v30 = v27
			}
			v33 = v30
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
			v36 = F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m, v9, v35)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
				if base.Ui32(v36) < base.Ui32(v33) {
					v44 = v33
				} else {
					v44 = v36
				}
				if base.Ui32(int32(6)) <= base.Ui32(v44) {
					v47 = int32(6)
				} else {
					v47 = v44
				}
				v48 = base.I64_extend_i32_u(v47)
				if v44 != 0 {
					v53 = int64(20)
				} else {
					v53 = int64(19)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v48<<(uint(int64(32))%64) | (v53 + v48)
				return int32(0)
			}
		}
	}
}
func F__ZNK30subselect_single_select_engine4colsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 368, 4)))
	return v3
}
func F__ZNK32Item_nodeset_func_ancestorbyname12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(800))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16708840)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 2))) = uint16(v36)
			v77 = int32(146)
			v81 = int32(192)
			base.MemoryCopy(m, v9+v77, l0+v77, v81)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 344, 4))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 352, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4))) = v87
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 2))) = uint16(v36)
			v93 = int32(358)
			base.MemoryCopy(m, v9+v93, l0+v93, v81)
			v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 8))) = v99
			v101 = int32(552)
			base.Simd_p_fx303(m, l0, v9)
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 576, 4))) = v105
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 580, 4))) = v107
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 588, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 584, 4))) = v109
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 2))) = uint16(v36)
			v115 = int32(594)
			base.MemoryCopy(m, v9+v115, l0+v115, v81)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16709732)
			v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16699264)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 788, 8))) = v123
			v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 796, 1))) = uint8(v127)
			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v129
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK32Sp_rcontext_handler_package_body12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 72, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2548, 4)))
	return v5
}
func F__ZNK32Sp_rcontext_handler_package_body15get_name_prefixEv(m *base.Module, l0 int32) int32 {
	return int32(16770320)
}
func F__ZNK33Item_func_json_object_filter_keys17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK34Func_handler_str_to_date_time_usec18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(25769803793)
	return int32(0)
}
func F__ZNK36Func_handler_bit_or_dec_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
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
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = F__ZN4VDecC2EP4Item(m, v8+int32(68), v13)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		if v16 == int32(0) {
			v19 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v19)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			m.G0 = v8 + int32(128)
			return
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))))
			v26 = F__ZNK10my_decimal11to_longlongEb(m, v16, base.B2i32(v23 == int32(0)))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
				v32 = F__ZN4VDecC2EP4Item(m, v8+int32(8), v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					if v34 != 0 {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 1))))
						v38 = F__ZNK10my_decimal11to_longlongEb(m, v34, base.B2i32(v35 == int32(0)))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return
						} else {
							v42 = v38 | v26
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v42
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(base.B2i32(v34 == int32(0)))
							m.G0 = v8 + int32(128)
							return
						}
					} else {
						v42 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v42
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(base.B2i32(v34 == int32(0)))
						m.G0 = v8 + int32(128)
						return
					}
				}
			}
		}
	}
}
func F__ZNK39Item_datetime_literal_for_invalid_dates12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v57 int32
	_ = v57
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v68 int32
	_ = v68
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(120))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v20
			v22 = int32(4)
			base.Simd_p_fx113(m, l0, v10)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16260496)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v34
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v37 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v36
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 2))) = uint16(v37)
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 8))) = v42
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			v45 = int32(60)
			v46, v46__h = base.Simd_p_v128_load(m, l0, v45)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16290748)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16289872)
			base.Simd_p_v128_store(m, v10, v45, v46, v46__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v44)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			v55 = int32(100)
			v56, v56__h = base.Simd_p_v128_load_rng(m, l0, v55, int32(84), int32(32))
			v57 = int32(84)
			v58, v58__h = base.Simd_p_v128_load_nc(m, l0, v57)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16061600)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16060724)
			base.Simd_p_v128_store(m, v10, v57, v58, v58__h)
			base.Simd_p_v128_store(m, v10, v55, v56, v56__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4))) = v54
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v10
		} else {
		}
		return v10
	}
}
func F__ZNK41Func_handler_bit_neg_decimal_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = F__ZN4VDecC2EP4Item(m, v5+int32(-60), v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		if v15 == int32(0) {
			v27 = int64(0)
			v28 = int32(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v27
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v28)
			m.G0 = v7 - int32(-64)
			return
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))))
			v22 = F__ZNK10my_decimal11to_longlongEb(m, v15, base.B2i32(v19 == int32(0)))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v27 = v22 ^ int64(-1)
				v28 = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v27
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v28)
				m.G0 = v7 - int32(-64)
				return
			}
		}
	}
}
func F__ZNK45Func_handler_shift_right_decimal_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int64
	_ = v39
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	v4 = int64(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = F__ZN4VDecC2EP4Item(m, v9+int32(-60), v16)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if v19 != 0 {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))))
			v23 = F__ZNK10my_decimal11to_longlongEb(m, v19, base.B2i32(v20 == int32(0)))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v25 = v23
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32) int64)(m, v27)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					v32 = int32(1)
					if v19 == int32(0) {
						v46 = v4
						v47 = v32
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
						if v35&int32(1) != 0 {
							v46 = v4
							v47 = v32
						} else {
							v39 = int64(0)
							if v30&int64(4294967232) == v39 {
								v44 = int64(base.Ui64(v25) >> (uint(v30) % 64))
							} else {
								v44 = v39
							}
							v46 = v44
							v47 = int32(0)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v47)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v46
					m.G0 = v11 - int32(-64)
					return
				}
			}
		} else {
			v25 = v4
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32) int64)(m, v27)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				v32 = int32(1)
				if v19 == int32(0) {
					v46 = v4
					v47 = v32
				} else {
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
					if v35&int32(1) != 0 {
						v46 = v4
						v47 = v32
					} else {
						v39 = int64(0)
						if v30&int64(4294967232) == v39 {
							v44 = int64(base.Ui64(v25) >> (uint(v30) % 64))
						} else {
							v44 = v39
						}
						v46 = v44
						v47 = int32(0)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v47)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v46
				m.G0 = v11 - int32(-64)
				return
			}
		}
	}
}
func F__ZNK4Item11val_int_minEv(m *base.Module, l0 int32) int64 {
	return int64(-9223372036854775807 - 1)
}
func F__ZNK4Item15all_used_tablesEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 236, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int64(0)
	} else {
		return v4
	}
}
func F__ZNK5Field11binlog_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 240, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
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
	var v38 int32
	_ = v38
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
	var v52 int32
	_ = v52
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
		v17 = v12
	} else {
		v13 = m.G1
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
		v17 = v16
	}
	if l2 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16248, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 688, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = l2
	} else {
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10364, 4)))
	if int32(2) <= v21 {
		v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10072, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10072, 8))) = v24 + int64(1)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2516, 4)))
		v29 = int32(1000)
		v32 = base.I32_div_u_s(l1-v29, v29)
		v33 = int32(2)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v32<<(uint(v33)%32))), 0, 4)))
		v38 = base.I32_rem_u_s(l1, v29)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v38<<(uint(v33)%32))), 0, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if l2 != 0 {
			v47 = l2
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16248, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 688, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 4)))
			v47 = v46
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v47
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v43
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v17, int32(1), l1, v42, v9)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return
		} else {
			m.G0 = v9 + int32(16)
			return
		}
	} else {
		m.G0 = v9 + int32(16)
		return
	}
}
func F__ZNK5Field24check_assignability_fromEPK12Type_handlerb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v31 int32
	_ = v31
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
	var v44 int32
	_ = v44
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 236, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 124, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v20
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 124, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v30 = F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m, v10+int32(44), v28)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 == int32(0) {
						v119 = int32(0)
						m.G0 = v10 + int32(48)
						return v119
					} else {
						if l2 == int32(0) {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v36 != 0 {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
								v42 = v37
							} else {
								v38 = m.G1
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(372))), 0, 4)))
								v42 = v41
							}
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1882, 1))))
							if v44&int32(96) != 0 {
								v64 = int32(1)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 344, 4)))
								if v67 == int32(0) {
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 236, 4)))
									v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v106
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v105
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v100
										if v64 != 0 {
											v114 = int32(0)
										} else {
											v114 = int32(2048)
										}
										F_my_printf_error(m, int32(4078), int32(8746623), v114, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											v119 = v64
											m.G0 = v10 + int32(48)
											return v119
										}
									}
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 352, 4)))
									if v70 == int32(0) {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 236, 4)))
										v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v106
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v105
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v100
											if v64 != 0 {
												v114 = int32(0)
											} else {
												v114 = int32(2048)
											}
											F_my_printf_error(m, int32(4078), int32(8746623), v114, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												v119 = v64
												m.G0 = v10 + int32(48)
												return v119
											}
										}
									} else {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 236, 4)))
										v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 344, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 352, 4)))
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(32))), 0, 4))) = v85
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v82
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v81
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v73
											if v64 != 0 {
												v95 = int32(0)
											} else {
												v95 = int32(2048)
											}
											F_my_printf_error(m, int32(4078), int32(8746063), v95, v10+int32(16))
											mBase = m.M
											v99 = m.ExcPending
											if v99 != 0 {
												return int32(0)
											} else {
												v119 = v64
												m.G0 = v10 + int32(48)
												return v119
											}
										}
									}
								}
							} else {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 236, 4)))
								v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 192, 4)))
									v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v51)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 192, 4)))
										v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, l1)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											v64 = v55 ^ v59
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 344, 4)))
											if v67 == int32(0) {
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 236, 4)))
												v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v104 = m.ExcPending
												if v104 != 0 {
													return int32(0)
												} else {
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v106
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v105
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v100
													if v64 != 0 {
														v114 = int32(0)
													} else {
														v114 = int32(2048)
													}
													F_my_printf_error(m, int32(4078), int32(8746623), v114, v10)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														return int32(0)
													} else {
														v119 = v64
														m.G0 = v10 + int32(48)
														return v119
													}
												}
											} else {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 352, 4)))
												if v70 == int32(0) {
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 236, 4)))
													v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
													mBase = m.M
													v104 = m.ExcPending
													if v104 != 0 {
														return int32(0)
													} else {
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v106
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v105
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v100
														if v64 != 0 {
															v114 = int32(0)
														} else {
															v114 = int32(2048)
														}
														F_my_printf_error(m, int32(4078), int32(8746623), v114, v10)
														mBase = m.M
														v116 = m.ExcPending
														if v116 != 0 {
															return int32(0)
														} else {
															v119 = v64
															m.G0 = v10 + int32(48)
															return v119
														}
													}
												} else {
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 236, 4)))
													v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, l0)
													mBase = m.M
													v77 = m.ExcPending
													if v77 != 0 {
														return int32(0)
													} else {
														v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
														v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 344, 4)))
														v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 352, 4)))
														v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(32))), 0, 4))) = v85
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v82
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v81
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v73
														if v64 != 0 {
															v95 = int32(0)
														} else {
															v95 = int32(2048)
														}
														F_my_printf_error(m, int32(4078), int32(8746063), v95, v10+int32(16))
														mBase = m.M
														v99 = m.ExcPending
														if v99 != 0 {
															return int32(0)
														} else {
															v119 = v64
															m.G0 = v10 + int32(48)
															return v119
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 236, 4)))
							v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 192, 4)))
								v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v51)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 192, 4)))
									v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, l1)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v64 = v55 ^ v59
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 344, 4)))
										if v67 == int32(0) {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 236, 4)))
											v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v106
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v105
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v100
												if v64 != 0 {
													v114 = int32(0)
												} else {
													v114 = int32(2048)
												}
												F_my_printf_error(m, int32(4078), int32(8746623), v114, v10)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
													return int32(0)
												} else {
													v119 = v64
													m.G0 = v10 + int32(48)
													return v119
												}
											}
										} else {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 352, 4)))
											if v70 == int32(0) {
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 236, 4)))
												v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v104 = m.ExcPending
												if v104 != 0 {
													return int32(0)
												} else {
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v106
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v105
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v100
													if v64 != 0 {
														v114 = int32(0)
													} else {
														v114 = int32(2048)
													}
													F_my_printf_error(m, int32(4078), int32(8746623), v114, v10)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														return int32(0)
													} else {
														v119 = v64
														m.G0 = v10 + int32(48)
														return v119
													}
												}
											} else {
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 236, 4)))
												v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v77 = m.ExcPending
												if v77 != 0 {
													return int32(0)
												} else {
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 344, 4)))
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 352, 4)))
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(32))), 0, 4))) = v85
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v82
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v81
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v73
													if v64 != 0 {
														v95 = int32(0)
													} else {
														v95 = int32(2048)
													}
													F_my_printf_error(m, int32(4078), int32(8746063), v95, v10+int32(16))
													mBase = m.M
													v99 = m.ExcPending
													if v99 != 0 {
														return int32(0)
													} else {
														v119 = v64
														m.G0 = v10 + int32(48)
														return v119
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
func F__ZNK5Field37information_schema_numeric_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
	return
}
func F__ZNK5tpool13simulated_aio18get_implementationEv(m *base.Module, l0 int32) int32 {
	return int32(8674714)
}
func F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 float64
	_ = v81
	var v90 int32
	_ = v90
	var v94 float64
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v155 float64
	_ = v155
	var v158 float64
	_ = v158
	var v159 float64
	_ = v159
	var v166 float64
	_ = v166
	var v178 float64
	_ = v178
	var v184 int32
	_ = v184
	v6 = float64(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = v14 + v15
	goto L3
L2:
	;
	v18 = int32(0)
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v14, v18, int32(2))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v24 = v22 + v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
	v26 = v18 - v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v30 = v28 - (v12 + v13)
	if base.Ui32(v30) < base.Ui32(v26) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v178 = v6
	v184 = int32(1)
	goto L8
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v178
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v184)
	return
L9:
	;
	if v24 != v18 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v39 = v34
	v41 = v28
	goto L15
L11:
	;
	v34 = v30 - v26
	if v34 != 0 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v67 = v28
	goto L9
L14:
	;
	goto L13
L15:
	;
	v49 = int32(1)
	v50 = v41 - v49
	if v41 == v49 {
		v67 = v50
		goto L9
	} else {
		goto L17
	}
L16:
	;
	v67 = v50
	goto L9
L17:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+(v33-int32(1)))), 0, 1))))
	v62 = v39 - base.B2i32(v54 != int32(36))&base.B2i32(v54&int32(223) != int32(66))
	if v62 != 0 {
		v39 = v62
		v41 = v50
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v77 = int32(0)
	v78 = v33
	v80 = v67
	v81 = v6
	goto L22
L20:
	;
	v166 = v6
	goto L21
L21:
	;
	v178 = v166
	v184 = int32(0)
	goto L8
L22:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v24)), 0, 1))))
	v94 = base.F64_add(base.F64_mul(v81, float64(10)), base.F64_convert_i32_u(v90-int32(48)))
	if v78 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	if base.Ui32(int32(309)) <= base.Ui32(v26) {
		goto L39
	} else {
		goto L40
	}
L24:
	;
	v143 = int32(1)
	v149 = v77 + v143
	if v149 != v26 {
		v77 = v149
		v78 = v142 + v143
		v80 = v142 ^ int32(-1) + v97
		v81 = v94
		goto L22
	} else {
		goto L37
	}
L25:
	;
	v142 = v122
	goto L24
L26:
	;
	v97 = v78 + v80
	goto L28
L27:
	;
	v97 = int32(0)
	goto L28
L28:
	;
	if base.Ui32(v97) <= base.Ui32(v78) {
		v122 = v78
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v101 = v78
	goto L30
L30:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v110 == int32(36) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v142 = v97
	goto L24
L32:
	;
	v118 = v101 + int32(1)
	if v118 != v97 {
		v101 = v118
		goto L30
	} else {
		goto L36
	}
L33:
	;
	if v110 == int32(98) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	if v110 != int32(66) {
		v122 = v101
		goto L25
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	goto L31
L37:
	;
	goto L23
L38:
	;
	v166 = base.F64_div(v94, v159)
	goto L21
L39:
	;
	v155 = F_pow(m, float64(10), base.F64_convert_i32_u(v26))
	mBase = m.M
	v159 = v155
	goto L38
L40:
	;
	goto L41
L41:
	;
	v158 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(int32(3))%32))), 16007296, 8)))
	v159 = v158
	goto L38
}
func F__ZNK7sp_head15sp_returns_typeEP3THDR6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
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
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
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
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	v10 = m.G0
	v12 = v10 - int32(1568)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v14 != 0 {
		v15 = m.G0
		v17 = v15 - int32(16)
		m.G0 = v17
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v20
		if v20&int64(512) == int64(0) {
			v28 = F__ZN6String6appendEPKcm(m, l2, int32(8927672), int32(8))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				v70 = int32(m.ExcTag)
				v71 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v17
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
				{
					m.ExcTag = uint32(v70)
					m.ExcVals[0] = uint64(v71)
					m.ExcPending = 1
				}
				return
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				if v32 != 0 {
					v33 = v14
				} else {
					v33 = l0 + int32(20)
				}
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
				v36 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v34, v35)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v70 = int32(m.ExcTag)
					v71 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
					{
						m.ExcTag = uint32(v70)
						m.ExcVals[0] = uint64(v71)
						m.ExcPending = 1
					}
					return
				} else {
					v38 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 1))) = uint8(v38)
					v43 = F__ZN6String6appendEPKcm(m, l2, v17+int32(14), int32(1))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						v70 = int32(m.ExcTag)
						v71 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v17
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
						{
							m.ExcTag = uint32(v70)
							m.ExcVals[0] = uint64(v71)
							m.ExcPending = 1
						}
						return
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						v47 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v45, v46)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							v70 = int32(m.ExcTag)
							v71 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
							{
								m.ExcTag = uint32(v70)
								m.ExcVals[0] = uint64(v71)
								m.ExcPending = 1
							}
							return
						} else {
							v49 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v49)
							v54 = F__ZN6String6appendEPKcm(m, l2, v17+int32(15), int32(1))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								v70 = int32(m.ExcTag)
								v71 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v17
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
								{
									m.ExcTag = uint32(v70)
									m.ExcVals[0] = uint64(v71)
									m.ExcPending = 1
								}
								return
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
								v58 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v56, v57)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									v70 = int32(m.ExcTag)
									v71 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
									{
										m.ExcTag = uint32(v70)
										m.ExcVals[0] = uint64(v71)
										m.ExcPending = 1
									}
									return
								} else {
									v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 385, 1))))
									if v60&int32(2) == int32(0) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
										m.G0 = v17 + int32(16)
										m.G0 = v12 + int32(1568)
										return
									} else {
										v67 = F__ZN6String6appendEPKcm(m, l2, int32(8776584), int32(5))
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											v70 = int32(m.ExcTag)
											v71 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
											{
												m.ExcTag = uint32(v70)
												m.ExcVals[0] = uint64(v71)
												m.ExcPending = 1
											}
											return
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
											m.G0 = v17 + int32(16)
											m.G0 = v12 + int32(1568)
											return
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			if v32 != 0 {
				v33 = v14
			} else {
				v33 = l0 + int32(20)
			}
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
			v36 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v34, v35)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v70 = int32(m.ExcTag)
				v71 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v17
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
				{
					m.ExcTag = uint32(v70)
					m.ExcVals[0] = uint64(v71)
					m.ExcPending = 1
				}
				return
			} else {
				v38 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 1))) = uint8(v38)
				v43 = F__ZN6String6appendEPKcm(m, l2, v17+int32(14), int32(1))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					v70 = int32(m.ExcTag)
					v71 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
					{
						m.ExcTag = uint32(v70)
						m.ExcVals[0] = uint64(v71)
						m.ExcPending = 1
					}
					return
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					v47 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v45, v46)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						v70 = int32(m.ExcTag)
						v71 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v17
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
						{
							m.ExcTag = uint32(v70)
							m.ExcVals[0] = uint64(v71)
							m.ExcPending = 1
						}
						return
					} else {
						v49 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v49)
						v54 = F__ZN6String6appendEPKcm(m, l2, v17+int32(15), int32(1))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							v70 = int32(m.ExcTag)
							v71 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
							{
								m.ExcTag = uint32(v70)
								m.ExcVals[0] = uint64(v71)
								m.ExcPending = 1
							}
							return
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
							v58 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v56, v57)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								v70 = int32(m.ExcTag)
								v71 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v17
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
								{
									m.ExcTag = uint32(v70)
									m.ExcVals[0] = uint64(v71)
									m.ExcPending = 1
								}
								return
							} else {
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 385, 1))))
								if v60&int32(2) == int32(0) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
									m.G0 = v17 + int32(16)
									m.G0 = v12 + int32(1568)
									return
								} else {
									v67 = F__ZN6String6appendEPKcm(m, l2, int32(8776584), int32(5))
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										v70 = int32(m.ExcTag)
										v71 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v17
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
										{
											m.ExcTag = uint32(v70)
											m.ExcVals[0] = uint64(v71)
											m.ExcPending = 1
										}
										return
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
										m.G0 = v17 + int32(16)
										m.G0 = v12 + int32(1568)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
		if v80 != 0 {
			v81 = m.G0
			v83 = v81 - int32(16)
			m.G0 = v83
			v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v86
			if v86&int64(512) == int64(0) {
				v94 = F__ZN6String6appendEPKcm(m, l2, int32(8927668), int32(12))
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					v125 = int32(m.ExcTag)
					v126 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v83
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
					{
						m.ExcTag = uint32(v125)
						m.ExcVals[0] = uint64(v126)
						m.ExcPending = 1
					}
					return
				} else {
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
					if v98 != 0 {
						v99 = v80
					} else {
						v99 = l0 + int32(20)
					}
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
					v102 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v100, v101)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						v125 = int32(m.ExcTag)
						v126 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v83
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
						{
							m.ExcTag = uint32(v125)
							m.ExcVals[0] = uint64(v126)
							m.ExcPending = 1
						}
						return
					} else {
						v104 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 15, 1))) = uint8(v104)
						v109 = F__ZN6String6appendEPKcm(m, l2, v83+int32(15), int32(1))
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							v125 = int32(m.ExcTag)
							v126 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v83
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
							{
								m.ExcTag = uint32(v125)
								m.ExcVals[0] = uint64(v126)
								m.ExcPending = 1
							}
							return
						} else {
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
							v113 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v111, v112)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								v125 = int32(m.ExcTag)
								v126 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v83
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
								{
									m.ExcTag = uint32(v125)
									m.ExcVals[0] = uint64(v126)
									m.ExcPending = 1
								}
								return
							} else {
								v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 385, 1))))
								if v115&int32(2) == int32(0) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
									m.G0 = v83 + int32(16)
									m.G0 = v12 + int32(1568)
									return
								} else {
									v122 = F__ZN6String6appendEPKcm(m, l2, int32(8776544), int32(8))
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										v125 = int32(m.ExcTag)
										v126 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v83
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
										{
											m.ExcTag = uint32(v125)
											m.ExcVals[0] = uint64(v126)
											m.ExcPending = 1
										}
										return
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
										m.G0 = v83 + int32(16)
										m.G0 = v12 + int32(1568)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
				if v98 != 0 {
					v99 = v80
				} else {
					v99 = l0 + int32(20)
				}
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
				v102 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v100, v101)
				mBase = m.M
				v103 = m.ExcPending
				if v103 != 0 {
					v125 = int32(m.ExcTag)
					v126 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v83
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
					{
						m.ExcTag = uint32(v125)
						m.ExcVals[0] = uint64(v126)
						m.ExcPending = 1
					}
					return
				} else {
					v104 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 15, 1))) = uint8(v104)
					v109 = F__ZN6String6appendEPKcm(m, l2, v83+int32(15), int32(1))
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						v125 = int32(m.ExcTag)
						v126 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v83
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
						{
							m.ExcTag = uint32(v125)
							m.ExcVals[0] = uint64(v126)
							m.ExcPending = 1
						}
						return
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
						v113 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v111, v112)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							v125 = int32(m.ExcTag)
							v126 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v83
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
							{
								m.ExcTag = uint32(v125)
								m.ExcVals[0] = uint64(v126)
								m.ExcPending = 1
							}
							return
						} else {
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 385, 1))))
							if v115&int32(2) == int32(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
								m.G0 = v83 + int32(16)
								m.G0 = v12 + int32(1568)
								return
							} else {
								v122 = F__ZN6String6appendEPKcm(m, l2, int32(8776544), int32(8))
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									v125 = int32(m.ExcTag)
									v126 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v83
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
									{
										m.ExcTag = uint32(v125)
										m.ExcVals[0] = uint64(v126)
										m.ExcPending = 1
									}
									return
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v85
									m.G0 = v83 + int32(16)
									m.G0 = v12 + int32(1568)
									return
								}
							}
						}
					}
				}
			}
		} else {
			v137 = int32(0)
			base.MemoryFill(m, v12+int32(856), v137, int32(712))
			v141 = v12 + int32(8)
			base.MemoryFill(m, v141, v137, int32(848))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 888, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 856, 4))) = v141
			v154 = F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE(m, l0, int32(0), l0+int32(88), v12+int32(856))
			mBase = m.M
			v155 = m.ExcPending
			if v155 != 0 {
				v171 = int32(m.ExcTag)
				v172 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
				if v175 == int32(1) {
					v178 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v178)
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
					F_my_free(m, v180)
					mBase = m.M
					v182 = m.ExcPending
					if v182 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v188 = m.ExcPending
						if v188 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v171)
							m.ExcVals[0] = uint64(v172)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v171)
						m.ExcVals[0] = uint64(v172)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
				if v156 == int32(0) {
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 324, 4)))
					m.T0[v166].(func(*base.Module, int32, int32))(m, v154, l2)
					mBase = m.M
					v168 = m.ExcPending
					if v168 != 0 {
						v171 = int32(m.ExcTag)
						v172 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
						if v175 == int32(1) {
							v178 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v178)
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
							F_my_free(m, v180)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v188 = m.ExcPending
								if v188 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v171)
									m.ExcVals[0] = uint64(v172)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v171)
								m.ExcVals[0] = uint64(v172)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
						m.T0[v191].(func(*base.Module, int32))(m, v154)
						mBase = m.M
						v193 = m.ExcPending
						if v193 != 0 {
							return
						} else {
							v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
							if v194 != int32(1) {
								m.G0 = v12 + int32(1568)
								return
							} else {
								v197 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v197)
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
								F_my_free(m, v199)
								mBase = m.M
								v201 = m.ExcPending
								if v201 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v207 = m.ExcPending
									if v207 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v12 + int32(1568)
									return
								}
							}
						}
					}
				} else {
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
					v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
					if v159 != v161 {
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 324, 4)))
						m.T0[v166].(func(*base.Module, int32, int32))(m, v154, l2)
						mBase = m.M
						v168 = m.ExcPending
						if v168 != 0 {
							v171 = int32(m.ExcTag)
							v172 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
							if v175 == int32(1) {
								v178 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v178)
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
								F_my_free(m, v180)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v188 = m.ExcPending
									if v188 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v171)
										m.ExcVals[0] = uint64(v172)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v171)
									m.ExcVals[0] = uint64(v172)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
							v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
							m.T0[v191].(func(*base.Module, int32))(m, v154)
							mBase = m.M
							v193 = m.ExcPending
							if v193 != 0 {
								return
							} else {
								v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
								if v194 != int32(1) {
									m.G0 = v12 + int32(1568)
									return
								} else {
									v197 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v197)
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
									F_my_free(m, v199)
									mBase = m.M
									v201 = m.ExcPending
									if v201 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v207 = m.ExcPending
										if v207 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v12 + int32(1568)
										return
									}
								}
							}
						}
					} else {
						v163 = F__ZN9Field_row17row_create_fieldsEP3THDP4ListI16Spvar_definitionE(m, v154, l1, v156)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
							v171 = int32(m.ExcTag)
							v172 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
							if v175 == int32(1) {
								v178 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v178)
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
								F_my_free(m, v180)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v188 = m.ExcPending
									if v188 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v171)
										m.ExcVals[0] = uint64(v172)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v171)
									m.ExcVals[0] = uint64(v172)
									m.ExcPending = 1
								}
								return
							}
						} else {
							if v163 != 0 {
								v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
								if v194 != int32(1) {
									m.G0 = v12 + int32(1568)
									return
								} else {
									v197 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v197)
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
									F_my_free(m, v199)
									mBase = m.M
									v201 = m.ExcPending
									if v201 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v207 = m.ExcPending
										if v207 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v12 + int32(1568)
										return
									}
								}
							} else {
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 324, 4)))
								m.T0[v166].(func(*base.Module, int32, int32))(m, v154, l2)
								mBase = m.M
								v168 = m.ExcPending
								if v168 != 0 {
									v171 = int32(m.ExcTag)
									v172 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
									if v175 == int32(1) {
										v178 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v178)
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
										F_my_free(m, v180)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v188 = m.ExcPending
											if v188 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v171)
												m.ExcVals[0] = uint64(v172)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v171)
											m.ExcVals[0] = uint64(v172)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
									v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
									m.T0[v191].(func(*base.Module, int32))(m, v154)
									mBase = m.M
									v193 = m.ExcPending
									if v193 != 0 {
										return
									} else {
										v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))))
										if v194 != int32(1) {
											m.G0 = v12 + int32(1568)
											return
										} else {
											v197 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1040, 1))) = uint8(v197)
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1024, 4)))
											F_my_free(m, v199)
											mBase = m.M
											v201 = m.ExcPending
											if v201 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v207 = m.ExcPending
												if v207 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v12 + int32(1568)
												return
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
func F__ZNK7sp_head30check_package_routine_end_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v12 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v75
L2:
	;
	v75 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v21 = F_strlen(m, v17)
	mBase = m.M
	v28 = v21 + int32(1)
	goto L8
L5:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
	F_my_error(m, int32(4083), int32(0), v10)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L15
	} else {
		goto L18
	}
L6:
	;
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	goto L6
L8:
	;
	v30 = int32(0)
	if v28 == v30 {
		v40 = v30
		goto L7
	} else {
		goto L10
	}
L9:
	;
	v40 = v35
	goto L7
L10:
	;
	v34 = v28 - int32(1)
	v35 = v34 + v17
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v36 != int32(46) {
		v28 = v34
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v65 = v17
	goto L5
L13:
	;
	goto L14
L14:
	;
	v43 = int32(0)
	v46 = v40 + int32(1)
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v46, v17-v46+v16, base.I32_wrap_i64(v49), base.I32_wrap_i64(int64(base.Ui64(v49)>>(uint(int64(32))%64))), v43)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v58 == int32(0) {
		v75 = v43
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v65 = v46
	goto L5
L18:
	;
	v75 = int32(1)
	goto L1
}
func F__ZNK8Geometry8simplifyEP6Stringd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	return int32(-1)
}
func F__ZNK8ReadView15changes_visibleEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v10 int64
	_ = v10
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	v7 = int32(1)
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	if l1 == v8 {
		v50 = v7
		return v50
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		if base.Ui64(v10) <= base.Ui64(l1) {
			return int32(0)
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			if base.Ui64(l1) < base.Ui64(v14) {
				v50 = v7
				return v50
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v16 == v17 {
					v50 = v7
					return v50
				} else {
					v22 = (v17 - v16) >> (uint(int32(3)) % 32)
					v24 = v16
					for {
						v29 = int32(base.Ui32(v22) >> (uint(int32(1)) % 32))
						v32 = v24 + v29<<(uint(int32(3))%32)
						v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
						v36 = base.B2i32(base.Ui64(v35) < base.Ui64(l1))
						if base.Ui64(v35) < base.Ui64(l1) {
							v37 = v32 + int32(8)
						} else {
							v37 = v24
						}
						if base.Ui64(v35) < base.Ui64(l1) {
							v41 = v22 + (v29 ^ int32(-1))
						} else {
							v41 = v29
						}
						if v41 != 0 {
							v22 = v41
							v24 = v37
							continue
						} else {
							break
						}
						break
					}
					if v37 == v17 {
						return int32(1)
					} else {
						v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
						v50 = base.B2i32(base.Ui64(l1) < base.Ui64(v45))
						return v50
					}
				}
			}
		}
	}
}
func F__ZNK8ha_maria24max_supported_key_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v3 = int32(2300)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v9 = base.I32_div_u_s(v5-int32(21), int32(3))
	v11 = v9 - int32(125)
	if base.Ui32(v3) <= base.Ui32(v11) {
		v14 = v3
	} else {
		v14 = v11
	}
	return v14
}
func F__ZNK9Lex_identI16Compare_ident_ciE10streq_safeERKS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v8 != 0 {
		v9 = v6
	} else {
		v9 = int32(0)
	}
	if v9 == int32(0) {
		return base.B2i32(v6 == v8)
	} else {
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v17 = int64(32)
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v15), base.I32_wrap_i64(int64(base.Ui64(v15)>>(uint(v17)%64))), base.I32_wrap_i64(v20), base.I32_wrap_i64(int64(base.Ui64(v20)>>(uint(v17)%64))), int32(0))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v29 == int32(0))
		}
	}
}
func F__ZNK9Timestamp9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	v8 = int32(1)
	v13 = int32(base.Ui32(l2+v8)>>(uint(v8)%32)) + int32(4)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = v13 + v14
	v18 = F__ZN13Binary_string11realloc_rawEm(m, l1, v15+int32(1))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v90 = int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v15)), 0, 1))) = uint8(v24)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v28) >> (uint(int32(24)) % 32)))
			__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v28)>>(uint(int32(16))%32)))
			__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v28)>>(uint(int32(8))%32)))
			__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v28)
			base.Simd_p_v128_store32_lane(m, v26, v24, v24, __sv1, __sv1__h)
			if base.Ui32(int32(6)) < base.Ui32(l2) {
			} else {
				v48 = int32(1) << (uint(l2) % 32)
				if v48&int32(6) == int32(0) {
					if v48&int32(24) != 0 {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v79 = base.I32_div_u_s(v77, int32(100))
						v80 = int32(8)
						v86 = v79<<(uint(v80)%32) | int32(base.Ui32(v79&int32(65280))>>(uint(v80)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 2))) = uint16(v86)
					} else {
						if int32(1)<<(uint(l2)%32)&int32(96) == int32(0) {
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v63 = int32(base.Ui32(v61) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v63)
							v65 = int32(8)
							v71 = v61<<(uint(v65)%32) | int32(base.Ui32(v61&int32(65280))>>(uint(v65)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 5, 2))) = uint16(v71)
						}
					}
				} else {
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v75 = base.I32_div_u_s(v73, int32(10000))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v75)
				}
			}
			v90 = v13
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v90
		return v18
	}
}
func F__ZNK9XID_STATE14er_xaer_rmfailEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v10 = v8
	} else {
		v10 = int32(4)
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32))), 17029952, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v13
	F_my_error(m, int32(1399), int32(0), v5)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		m.G0 = v5 + int32(16)
		return
	}
}
func F__ZNK9ha_myisam11table_flagsEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
	return v2
}
func F__ZNK9trx_sys_t19history_size_approxEv(m *base.Module) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v30 int32
	_ = v30
	var v35, v35__h uint64
	_, _ = v35, v35__h
	v4, v4__h = 0x0, 0x0
	v6 = int32(0)
	for {
		v17 = int32(0)
		v28, v28__h = base.Simd_p_fx194(m, v6, v4, v4__h)
		v30 = v6 + int32(512)
		if v30 != int32(16384) {
			v4, v4__h = v28, v28__h
			v6 = v30
			continue
		} else {
			break
		}
		break
	}
	v35, v35__h = base.Simd_p_fx96(m, v28, v28__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v35, v35__h)
	return base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
}
