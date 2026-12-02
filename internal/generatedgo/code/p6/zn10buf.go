package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10buf_page_tC2ERKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int64
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v63 int64
	_ = v63
	var v67 int64
	_ = v67
	var v71 int64
	_ = v71
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int64
	_ = v109
	var v113 int64
	_ = v113
	var v117 int64
	_ = v117
	var v121 int64
	_ = v121
	var v125 int64
	_ = v125
	var v129 int64
	_ = v129
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v168 int64
	_ = v168
	var v172 int64
	_ = v172
	var v176 int64
	_ = v176
	var v180 int64
	_ = v180
	var v184 int64
	_ = v184
	var v188 int64
	_ = v188
	v3 = int32(0)
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v7
	v9 = int32(16)
	v10 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v10))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v3
	v17 = int32(30)
	v18 = base.AtomicLoad32_16u(m, l1, v17)
	base.AtomicStore32_16(m, l0, v17, v18)
	base.MemoryFill(m, l0+int32(32), v3, int32(136))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v28
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v30)
	v32 = int32(178)
	v33 = base.AtomicLoad32_16u(m, l1, v32)
	base.AtomicStore32_16(m, l0, v32, v33)
	v36 = int32(180)
	v37 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(180), 4)))))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v37))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v40
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v42
	v50 = m.G0
	v52 = v50 - int32(32)
	v54 = v52 + int32(16)
	v55 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8))) = v55
	v58 = v52 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8))) = v55
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 8))) = v63
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(44))), 0, 8))) = v67
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(52))), 0, 8))) = v71
	v84 = m.G0
	v86 = v84 - int32(48)
	v88 = v86 + int32(8)
	v89 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8))) = v89
	v92 = v86 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8))) = v89
	v96 = v86 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8))) = v89
	v100 = v86 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8))) = v89
	v104 = v86 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 8))) = v89
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v89
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(60))), 0, 8))) = v109
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 8))) = v113
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(76))), 0, 8))) = v117
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(84))), 0, 8))) = v121
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(92))), 0, 8))) = v125
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 8))) = v129
	v143 = m.G0
	v145 = v143 - int32(48)
	v147 = v145 + int32(8)
	v148 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8))) = v148
	v151 = v145 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8))) = v148
	v155 = v145 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8))) = v148
	v159 = v145 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8))) = v148
	v163 = v145 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8))) = v148
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v148
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(108))), 0, 8))) = v168
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(116))), 0, 8))) = v172
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(124))), 0, 8))) = v176
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(132))), 0, 8))) = v180
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(140))), 0, 8))) = v184
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(148))), 0, 8))) = v188
	return l0
}
func F__ZN10buf_pool_t10block_fromEPKv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7<<(uint(int32(2))%32)+int32(16874736))), 0, 4)))
	return l0&int32(-2097152) + int32(base.Ui32(l0&int32(2097151)-v12)>>(uint(v7)%32))*int32(224)
}
func F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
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
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	v5 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740384, 0, 4)))
	if v7 == l0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 184, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740384, 0, 4))) = v10
	} else {
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
	if v13 == int32(0) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740404, 0, 4)))
		v29 = l0 + v28
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
		if v30 != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v28)), 0, 4))) = v32
			v37 = v32
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740400, 0, 4))) = v35
			v37 = v35
		}
		if v37 != 0 {
			v40 = v37 + v28
		} else {
			v40 = int32(18740392)
		}
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v41
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = int64(0)
		v45 = int32(18740392)
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4))) = v47 - int32(1)
		v52 = base.AtomicLoad32_16u(m, l0, int32(178))
		v53 = int32(18740388)
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740388, 0, 4)))
		v58 = v52 & int32(7)
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		if v58 != 0 {
			v62 = int32(512) << (uint(v58) % 32)
		} else {
			v62 = v61
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740388, 0, 4))) = v55 - v62
		v65 = int64(0)
		atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v65))
		return
	}
}
func F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v203 int64
	_ = v203
	var v205 int32
	_ = v205
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v233 int64
	_ = v233
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int64
	_ = v365
	var v369 int64
	_ = v369
	var v373 int64
	_ = v373
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v432 int32
	_ = v432
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v41 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v42 = base.I32_rem_u_s(base.I32_wrap_i64(l0)+base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64)))*int32(1048577), v41)
	v43 = int32(2)
	v47 = base.I32_div_u_s(v42, int32(15))
	v52 = v31 + v42<<(uint(v43)%32) + v47<<(uint(v43)%32) + int32(4)
	v54 = v52 & int32(-64)
	goto L7
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1472, 4))) = v18 + int32(1)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1468, 4)))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v25 + int64(1)
	goto L1
L4:
	;
	m.G0 = v14 + int32(16)
	return v454
L5:
	;
	v445 = int32(0)
	if l1 == v445 {
		v454 = v445
		goto L4
	} else {
		goto L112
	}
L6:
	;
	v432 = base.AtomicRmwSub32(m, v423, int32(180), int32(1))
	v454 = int32(-1)
	goto L4
L7:
	;
	goto L10
L9:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L110
	} else {
		goto L111
	}
L10:
	;
	v71 = int32(0)
	goto L12
L12:
	;
	v80 = int32(0)
	v81 = base.AtomicRmwCmpxchg32(m, v54, v80, v71, v71+int32(1))
	v82 = base.B2i32(v81 == v71)
	if v82 == v80 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v81 == v71 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	if base.Ui32(v81) < base.Ui32(int32(1073741824)) {
		v71 = v81
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	goto L16
L18:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v191 != 0 {
		goto L51
	} else {
		goto L52
	}
L19:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742772, 0, 4)))
	v100 = v89
	goto L20
L20:
	;
	if v100 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L35
L22:
	;
	v108 = int32(-200)
	goto L25
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v116 = v108 + int32(10)
	if v116 != 0 {
		v108 = v116
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v122 = int32(0)
	goto L28
L27:
	;
	goto L26
L28:
	;
	v131 = int32(0)
	v132 = base.AtomicRmwCmpxchg32(m, v54, v131, v122, v122+int32(1))
	v133 = base.B2i32(v132 == v122)
	if v133 == v131 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v133 == int32(0) {
		v100 = v100 - int32(1)
		goto L20
	} else {
		goto L34
	}
L30:
	;
	if base.Ui32(v132) < base.Ui32(int32(1073741824)) {
		v122 = v132
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	goto L32
L34:
	;
	goto L18
L35:
	;
	goto L37
L36:
	;
	goto L18
L37:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L38
L38:
	;
	v161 = int32(0)
	goto L40
L40:
	;
	v170 = int32(0)
	v171 = base.AtomicRmwCmpxchg32(m, v54, v170, v161, v161+int32(1))
	v172 = base.B2i32(v171 == v161)
	if v172 == v170 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v172 == int32(0) {
		goto L35
	} else {
		goto L46
	}
L42:
	;
	if base.Ui32(v171) < base.Ui32(int32(1073741824)) {
		v161 = v171
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	goto L44
L46:
	;
	goto L36
L47:
	;
	v352 = base.AtomicRmwSub32(m, v343, int32(180), int32(1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = int64(100000)
	v361 = m.G0
	v363 = v361 - int32(16)
	m.G0 = v363
	v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 8)))
	if v365 <= int64(0) {
		goto L101
	} else {
		goto L102
	}
L48:
	;
	v279 = m.G1
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(4))), 0, 4)))
	goto L84
L49:
	;
	v258 = F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb(m, l0, l1, v52, int32(1))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L9
	} else {
		goto L74
	}
L50:
	;
	v223 = int32(1)
	v225 = base.AtomicRmwAdd32(m, v196, int32(180), v223)
	v228 = base.AtomicRmwSub32(m, v54, int32(0), v223)
	if base.Ui32(v225) <= base.Ui32(int32(1073741823)) {
		goto L59
	} else {
		goto L60
	}
L51:
	;
	v196 = v191
	goto L54
L52:
	;
	goto L53
L53:
	;
	v217 = int32(1)
	v219 = base.AtomicRmwSub32(m, v54, int32(0), v217)
	if l3 != v217 {
		goto L49
	} else {
		goto L58
	}
L54:
	;
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 8)))
	if v203 == l0 {
		goto L50
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4)))
	if v205 != 0 {
		v196 = v205
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v454 = int32(-1)
	goto L4
L59:
	;
	if l3 == int32(-1) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	if int32(-1073741825) < v225 {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 8)))
	if v233 == l0 {
		v454 = v196
		goto L4
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v237 = base.AtomicRmwSub32(m, v196, int32(180), int32(1))
	goto L5
L65:
	;
	goto L64
L66:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 168, 4)))
	if v256 != 0 {
		v454 = v196
		goto L4
	} else {
		goto L73
	}
L67:
	;
	if l3 == int32(1) {
		v423 = v196
		goto L6
	} else {
		goto L68
	}
L68:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 168, 4)))
	if v242 == int32(0) {
		v343 = v196
		goto L47
	} else {
		goto L69
	}
L69:
	;
	F__ZN10buf_page_t9read_waitEP5trx_t(m, v196, l2)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L9
	} else {
		goto L70
	}
L70:
	;
	v249 = base.AtomicRmwSub32(m, v196, int32(156), int32(1))
	if v249 != int32(-2147483647) {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v196+int32(32))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L9
	} else {
		goto L72
	}
L72:
	;
	goto L66
L73:
	;
	v272 = v196
	goto L48
L74:
	;
	if v258 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v454 = int32(0)
	goto L4
L76:
	;
	goto L77
L77:
	;
	F__Z21buf_read_ahead_random9page_id_t(m, l0)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L9
	} else {
		goto L78
	}
L78:
	;
	if l1 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 168, 4)))
	if v267 != 0 {
		v454 = v258
		goto L4
	} else {
		goto L82
	}
L82:
	;
	v272 = v258
	goto L48
L83:
	;
	v316 = F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE(m, v272, v52)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L9
	} else {
		goto L95
	}
L84:
	;
	v284 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v272, int32(164), 4)))))
	if v282 == v284 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 160, 4))) = v286 + int32(1)
	goto L83
L86:
	;
	goto L87
L87:
	;
	v291 = v272 + int32(32)
	v292 = int32(0)
	v295 = base.AtomicRmwCmpxchg32(m, v291, v292, v292, int32(3))
	if v295 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v272, int32(164), 4))), uint32(v282))
	goto L83
L89:
	;
	if l3 == int32(1) {
		v423 = v272
		goto L6
	} else {
		goto L94
	}
L90:
	;
	v296 = int32(0)
	v299 = base.AtomicRmwCmpxchg32(m, v272, int32(156), v296, int32(-2147483648))
	if v299 == v296 {
		goto L88
	} else {
		goto L91
	}
L91:
	;
	v302 = int32(3)
	v304 = base.AtomicRmwSub32(m, v291, int32(0), v302)
	if v304 == v302 {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v291)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L9
	} else {
		goto L93
	}
L93:
	;
	goto L89
L94:
	;
	v343 = v272
	goto L47
L95:
	;
	if v316 == int32(0) {
		goto L5
	} else {
		goto L96
	}
L96:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 160, 4)))
	v322 = v320 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 160, 4))) = v322
	if v322 != 0 {
		v454 = v316
		goto L4
	} else {
		goto L97
	}
L97:
	;
	v324 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v316, int32(164), 4))), uint32(v324))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v316, int32(156), 4))), uint32(v324))
	v330 = int32(3)
	v332 = base.AtomicRmwSub32(m, v316, int32(32), v330)
	if v332 == v330 {
		v454 = v316
		goto L4
	} else {
		goto L98
	}
L98:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v316+int32(32))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L9
	} else {
		goto L99
	}
L99:
	;
	v454 = v316
	goto L4
L100:
	;
	goto L10
L101:
	;
	m.G0 = v363 + int32(16)
	goto L100
L102:
	;
	v369 = base.I64_div_u_s(v365, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 8))) = v369
	v373 = v369*int64(3294967296) + v365
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 8, 4))) = uint32(v373)
	v375 = m.G1
	goto L103
L103:
	;
	v381 = F_clock_nanosleep(m, v363)
	mBase = m.M
	if v381 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L101
L105:
	;
	v382 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4))) = v381
	v386 = int32(-1)
	goto L107
L106:
	;
	v386 = int32(0)
	goto L107
L107:
	;
	if v386 != int32(-1) {
		goto L101
	} else {
		goto L108
	}
L108:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	if v389 == int32(27) {
		goto L103
	} else {
		goto L109
	}
L109:
	;
	goto L104
L110:
	;
	return int32(0)
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(37)
	v454 = v445
	goto L4
}
func F__ZN10buf_pool_t8withdrawER10buf_page_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739860, 0, 4)))
	if base.Ui32(v6) <= base.Ui32(l0) {
		v8 = int32(18739856)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4))) = v10 - int32(1)
		F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740592, 0, 4)))
			v22 = l0 + v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(0)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740588, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v26
			if v26 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v21)), 4, 4))) = l0
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740588, 0, 4))) = l0
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740584, 0, 4)))
			if v33 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740584, 0, 4))) = l0
			} else {
			}
			v38 = int32(18740580)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740580, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740580, 0, 4))) = v40 + int32(1)
			return base.B2i32(base.Ui32(v6) <= base.Ui32(l0))
		}
	} else {
		return base.B2i32(base.Ui32(v6) <= base.Ui32(l0))
	}
}
