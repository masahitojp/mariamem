package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10recv_sys_t5clearEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	v1 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737183, 0, 1))) = uint8(v1)
	v9 = int32(18737240)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v18 = int32(18737244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 8))) = int64(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4)))
	if v27 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v9, v12)
	mBase = m.M
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v9, v14)
	mBase = m.M
	F___wrap_free(m, v11)
	mBase = m.M
	goto L4
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L19
	} else {
		goto L22
	}
L6:
	;
	v28 = v27
	goto L9
L7:
	;
	goto L8
L8:
	;
	return
L9:
	;
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v33
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	if v36 == v33 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 200, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	v42 = v28 + v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v50 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41)), 0, 4))) = v45
	v50 = v45
	goto L12
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4))) = v48
	v50 = v48
	goto L12
L16:
	;
	v53 = v50 + v41
	goto L18
L17:
	;
	v53 = int32(18739348)
	goto L18
L18:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = int64(0)
	v58 = int32(18739348)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4))) = v60 - int32(1)
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v28)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return
L20:
	;
	if v39 != 0 {
		v28 = v39
		goto L9
	} else {
		goto L21
	}
L21:
	;
	goto L10
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10recv_sys_t6reportEx(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int64
	_ = v5
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737232, 0, 8)))
	v5 = l0 - v4
	if int64(15) <= v5 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737232, 0, 8))) = l0
	} else {
	}
	return base.B2i32(int64(14) < v5)
}
func F__ZN10recv_sys_t6rewindEPKhS1_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v291 int64
	_ = v291
	var v293 int32
	_ = v293
	var v296 int64
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v314 int64
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int64
	_ = v324
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v341 int64
	_ = v341
	var v342 int64
	_ = v342
	var v346 int32
	_ = v346
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v375 int32
	_ = v375
	var v376 int64
	_ = v376
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v468 int32
	_ = v468
	var v485 int32
	_ = v485
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	v21 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if base.Ui64(v21) < base.Ui64(v18) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744224, 0, 4)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744216, 0, 8)))
	v32 = base.I64_extend_i32_u(v25-int32(1)) & (v18 - v30)
	v33 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8))), uint64(v32))
	v36 = v18 - v32
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8))), uint64(v36))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8))), uint64(v18))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8))) = v18
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	v47 = v45
	goto L3
L2:
	;
	v47 = v18
	goto L3
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8))) = v47
	if l0 != l1 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v50 = l0
	goto L7
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = int32(18737244)
	m.G0 = v14 + int32(16)
	return
L7:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v63 = v14 + int32(12)
	v66 = v50 + int32(1)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v69 = v67 & int32(15)
	if v69 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v61 < int32(0) {
		v502 = v92
		v504 = v93
		goto L16
	} else {
		goto L17
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v69
	v92 = v66
	goto L9
L11:
	;
	goto L12
L12:
	;
	v71 = F__ZL18mlog_decode_varintPKh(m, v66)
	mBase = m.M
	v72 = int32(-1)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v73 == int32(255) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v83 = v72
	goto L15
L14:
	;
	v83 = base.I32_clz((v73^v72)<<(uint(int32(24))%32)) + int32(1)
	goto L15
L15:
	;
	v85 = v83 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v71 - v85 + int32(15)
	v92 = v85 + v66
	goto L9
L16:
	;
	v508 = v502 + v504
	if v508 != l1 {
		v50 = v508
		goto L7
	} else {
		goto L120
	}
L17:
	;
	v96 = int32(-1)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v97 == int32(255) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v107 = v96
	goto L20
L19:
	;
	v107 = base.I32_clz((v97^v96)<<(uint(int32(24))%32)) + int32(1)
	goto L20
L20:
	;
	if base.Ui32(int32(5)) < base.Ui32(v107) {
		v502 = v92
		v504 = v93
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v111 = v107 & int32(255)
	if base.Ui32(v93) <= base.Ui32(v111) {
		v502 = v92
		v504 = v93
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v117 = v115 & int32(255)
	if int32(0) <= v115 {
		v183 = v117
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v187 == int32(-1) {
		v502 = v92
		v504 = v93
		goto L16
	} else {
		goto L39
	}
L24:
	;
	v187 = v183
	goto L23
L25:
	;
	if base.Ui32(v115) <= base.Ui32(int32(-65)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 1))))
	v187 = v122 | v117<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L23
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v115) <= base.Ui32(int32(-33)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 1))))
	v187 = v132 | v117<<(uint(int32(16))%32)&int32(2031616) | v138<<(uint(int32(8))%32) + int32(16512)
	goto L23
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v115) <= base.Ui32(int32(-17)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 3, 1))))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 1))))
	v187 = v146 | (v117<<(uint(int32(24))%32)&int32(251658240) | v151<<(uint(int32(16))%32)) | v156<<(uint(int32(8))%32) + int32(2113664)
	goto L23
L33:
	;
	goto L34
L34:
	;
	if v115 != int32(-16) {
		v183 = int32(-1)
		goto L24
	} else {
		goto L35
	}
L35:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 4)))
	v172 = int32(8)
	v176 = int32(base.Ui32((v166^base.I32_rotr(v166, int32(16)))&int32(-16711936))>>(uint(v172)%32)) ^ base.I32_rotr(v166, v172)
	v178 = v176 + int32(270549120)
	if base.Ui32(v178) < base.Ui32(v176) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v180 = int32(-1)
	goto L38
L37:
	;
	v180 = v178
	goto L38
L38:
	;
	v183 = v180
	goto L24
L39:
	;
	v190 = v93 - v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v190
	v192 = int32(-1)
	v193 = v111 + v92
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	if v194 == int32(255) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v204 = v192
	goto L42
L41:
	;
	v204 = base.I32_clz((v194^v192)<<(uint(int32(24))%32)) + int32(1)
	goto L42
L42:
	;
	if base.Ui32(int32(5)) < base.Ui32(v204) {
		v502 = v193
		v504 = v190
		goto L16
	} else {
		goto L43
	}
L43:
	;
	if base.Ui32(v190) < base.Ui32(v204&int32(255)) {
		v502 = v193
		v504 = v190
		goto L16
	} else {
		goto L44
	}
L44:
	;
	v212 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v214 = v212 & int32(255)
	if int32(0) <= v212 {
		v280 = v214
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v284 == int32(-1) {
		v502 = v193
		v504 = v190
		goto L16
	} else {
		goto L61
	}
L46:
	;
	v284 = v280
	goto L45
L47:
	;
	if base.Ui32(v212) <= base.Ui32(int32(-65)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1, 1))))
	v284 = v219 | v214<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L45
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v212) <= base.Ui32(int32(-33)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2, 1))))
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1, 1))))
	v284 = v229 | v214<<(uint(int32(16))%32)&int32(2031616) | v235<<(uint(int32(8))%32) + int32(16512)
	goto L45
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(v212) <= base.Ui32(int32(-17)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 3, 1))))
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1, 1))))
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2, 1))))
	v284 = v243 | (v214<<(uint(int32(24))%32)&int32(251658240) | v248<<(uint(int32(16))%32)) | v253<<(uint(int32(8))%32) + int32(2113664)
	goto L45
L55:
	;
	goto L56
L56:
	;
	if v212 != int32(-16) {
		v280 = int32(-1)
		goto L46
	} else {
		goto L57
	}
L57:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1, 4)))
	v269 = int32(8)
	v273 = int32(base.Ui32((v263^base.I32_rotr(v263, int32(16)))&int32(-16711936))>>(uint(v269)%32)) ^ base.I32_rotr(v263, v269)
	v275 = v273 + int32(270549120)
	if base.Ui32(v275) < base.Ui32(v273) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v277 = int32(-1)
	goto L60
L59:
	;
	v277 = v275
	goto L60
L60:
	;
	v280 = v277
	goto L46
L61:
	;
	v291 = base.I64_extend_i32_u(v284) | base.I64_extend_i32_u(v187)<<(uint(int64(32))%64)
	goto L63
L62:
	;
	v502 = v193
	v504 = v190
	goto L16
L63:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	if v293 != int32(18737244) {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	goto L62
L65:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L118
	} else {
		goto L119
	}
L66:
	;
	v362 = v330 + int32(28)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v364 = v363
	goto L90
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = int32(18737244)
	goto L62
L68:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 28, 4)))
	if v339 != 0 {
		goto L85
	} else {
		goto L86
	}
L69:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 16, 8)))
	if v296 == v291 {
		v330 = v293
		goto L68
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	if v299 == int32(0) {
		goto L67
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v303 = v299
	v305 = int32(18737244)
	goto L74
L74:
	;
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 16, 8)))
	v315 = base.B2i32(base.Ui64(v314) < base.Ui64(v291))
	if base.Ui64(v314) < base.Ui64(v291) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v316 == int32(18737244) {
		goto L67
	} else {
		goto L83
	}
L76:
	;
	v316 = v305
	goto L78
L77:
	;
	v316 = v303
	goto L78
L78:
	;
	if base.Ui64(v314) < base.Ui64(v291) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v319 = int32(4)
	goto L81
L80:
	;
	v319 = int32(0)
	goto L81
L81:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+v319)), 0, 4)))
	if v321 != 0 {
		v303 = v321
		v305 = v316
		goto L74
	} else {
		goto L82
	}
L82:
	;
	goto L75
L83:
	;
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 8)))
	if base.Ui64(v291) < base.Ui64(v324) {
		goto L67
	} else {
		goto L84
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v316
	v330 = v316
	goto L68
L85:
	;
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 16, 8)))
	if v341 != v342 {
		goto L66
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE(m, v330)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L65
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	goto L67
L90:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	if v375 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4))) = v364
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = int32(0)
	if v379 != 0 {
		goto L98
	} else {
		goto L99
	}
L92:
	;
	v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 16, 8)))
	if v376 != v341 {
		v364 = v375
		goto L90
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	goto L91
L95:
	;
	goto L94
L96:
	;
	goto L64
L97:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L65
	} else {
		goto L117
	}
L98:
	;
	v382 = v379
	goto L101
L99:
	;
	goto L100
L100:
	;
	goto L96
L101:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399<<(uint(int32(2))%32)+int32(16874736))), 0, 4)))
	v409 = v382&int32(-2097152) + int32(base.Ui32(v382&int32(2097151)-v404)>>(uint(v399)%32))*int32(224)
	goto L103
L102:
	;
	goto L100
L103:
	;
	v410 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 2))))
	v412 = v410 - int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 2))) = uint16(v412)
	if v412&int32(65535) == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v418 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 4))) = v418
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	if v421 == v418 {
		goto L97
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	if v393 != 0 {
		v382 = v393
		goto L101
	} else {
		goto L116
	}
L107:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	v426 = v409 + v425
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 4, 4)))
	if v427 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if v434 != 0 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+v425)), 0, 4))) = v429
	v434 = v429
	goto L108
L110:
	;
	goto L111
L111:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4))) = v432
	v434 = v432
	goto L108
L112:
	;
	v437 = v434 + v425
	goto L114
L113:
	;
	v437 = int32(18739348)
	goto L114
L114:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 4))) = v438
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 8))) = int64(0)
	v442 = int32(18739348)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4))) = v444 - int32(1)
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v409)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L65
	} else {
		goto L115
	}
L115:
	;
	goto L106
L116:
	;
	goto L102
L117:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L118:
	;
	return
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L120:
	;
	goto L8
}
func F__ZN10recv_sys_t8tmp_freeEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4)))
	if v4 != 0 {
		v5 = m.G0
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16874020, 0, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32, int32) int32)(m, v4, int32(0), int32(1048585))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4)))
			if v19 == int32(0) {
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v23 == int32(0) {
				} else {
					v27 = F_malloc_usable_size(m, v19)
					mBase = m.M
					v30 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v27))
				}
			}
			F_dlfree(m, v19)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4))) = int32(0)
			return
		}
	} else {
		return
	}
}
func F__ZN10recv_sys_t9parse_oomEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	v2 = m.G0
	v4 = v2 - int32(16)
	m.G0 = v4
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737192, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4))) = v8
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = v11
	F__Z21sql_print_informationPKcz(m, int32(8426851), v4)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		m.G0 = v4 + int32(16)
		return
	}
}
