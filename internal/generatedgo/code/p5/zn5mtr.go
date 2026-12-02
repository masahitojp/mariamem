package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5mtr_t12commit_filesEy(m *base.Module, l0 int32, l1 int64) int64 {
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
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v67 int32
	_ = v67
	var v72 int64
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	v8 = m.G0
	v9 = int32(16)
	v10 = v8 - v9
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v14 = v12 | v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v14)
	if l1 != int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = F__ZN9mtr_buf_t4pushIPhEET_j(m, l0+int32(160), int32(11))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	if v67 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return int64(0)
L5:
	;
	v25 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 2))) = uint16(v25)
	v27 = int32(250)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v27)
	v29 = int64(56)
	v31 = int64(65280)
	v33 = int64(40)
	v36 = int64(16711680)
	v38 = int64(24)
	v40 = int64(4278190080)
	v42 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3, 8))) = l1<<(uint(v29)%64) | l1&v31<<(uint(v33)%64) | (l1&v36<<(uint(v38)%64) | l1&v40<<(uint(v42)%64)) | (int64(base.Ui64(l1)>>(uint(v42)%64))&v40 | int64(base.Ui64(l1)>>(uint(v38)%64))&v36 | (int64(base.Ui64(l1)>>(uint(v33)%64))&v31 | int64(base.Ui64(l1)>>(uint(v29)%64))))
	goto L3
L6:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616808, 0, 4)))
	m.T0[v89].(func(*base.Module, int32, int32, int32))(m, v10, l0, v87)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L4
	} else {
		goto L12
	}
L7:
	;
	v72 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v72
	v76 = F__ZN5mtr_t7encryptEv(m, l0)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(0)
	v84 = F__ZN5mtr_t6crc32cEv(m, l0)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	v86 = l0 + int32(696)
	v87 = v76 + int32(8)
	goto L6
L11:
	;
	v86 = l0 + int32(696)
	v87 = v84
	goto L6
L12:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v92 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4)))
	if v130 != 0 {
		goto L24
	} else {
		goto L25
	}
L14:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v93 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = int32(0)
	goto L13
L17:
	;
	v96 = v93
	goto L20
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(0)
	v114 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v114
	v117 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v114
	goto L13
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v92, v96)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L4
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	if v101 != 0 {
		v96 = v101
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m, v132, v130)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
	m.G0 = v10 + int32(16)
	return v137
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = int32(0)
	goto L26
}
func F__ZN5mtr_t12parse_lengthEPKhPj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	v5 = l0 + int32(1)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v8 = v6 & int32(15)
	if v8 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
		return v5
	} else {
		v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
		v15 = v13 & int32(255)
		if int32(0) <= v13 {
			v81 = v15
			v85 = v81
		} else {
			if base.Ui32(v13) <= base.Ui32(int32(-65)) {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 1))))
				v85 = v20 | v15<<(uint(int32(8))%32)&int32(16128) + int32(128)
			} else {
				if base.Ui32(v13) <= base.Ui32(int32(-33)) {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2, 1))))
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 1))))
					v85 = v30 | v15<<(uint(int32(16))%32)&int32(2031616) | v36<<(uint(int32(8))%32) + int32(16512)
				} else {
					if base.Ui32(v13) <= base.Ui32(int32(-17)) {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3, 1))))
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 1))))
						v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2, 1))))
						v85 = v44 | (v15<<(uint(int32(24))%32)&int32(251658240) | v49<<(uint(int32(16))%32)) | v54<<(uint(int32(8))%32) + int32(2113664)
					} else {
						if v13 != int32(-16) {
							v81 = int32(-1)
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 4)))
							v70 = int32(8)
							v74 = int32(base.Ui32((v64^base.I32_rotr(v64, int32(16)))&int32(-16711936))>>(uint(v70)%32)) ^ base.I32_rotr(v64, v70)
							v76 = v74 + int32(270549120)
							if base.Ui32(v76) < base.Ui32(v74) {
								v78 = int32(-1)
							} else {
								v78 = v76
							}
							v81 = v78
						}
						v85 = v81
					}
				}
			}
		}
		v86 = int32(-1)
		v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
		if v87 == int32(255) {
			v97 = v86
		} else {
			v97 = base.I32_clz((v87^v86)<<(uint(int32(24))%32)) + int32(1)
		}
		v99 = v97 & int32(255)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v85 - v99 + int32(15)
		return v99 + v5
	}
}
func F__ZN5mtr_t13commit_shrinkER11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v181 int64
	_ = v181
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v203 int64
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int64
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v290 int64
	_ = v290
	var v292 int64
	_ = v292
	var v294 int64
	_ = v294
	var v297 int64
	_ = v297
	var v299 int64
	_ = v299
	var v301 int64
	_ = v301
	var v303 int64
	_ = v303
	var v327 int32
	_ = v327
	var v337 int32
	_ = v337
	var v339 int64
	_ = v339
	var v342 int64
	_ = v342
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	F__Z27log_write_and_flush_preparev(m)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v22 = v20 | int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v22)
	goto L3
L3:
	;
	v24 = int32(27744040)
	v27 = F___pthread_rwlock_trywrlock(m, v24)
	mBase = m.M
	if v27 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	F__ZN5mtr_t8do_writeEv(m, v16, l0)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L31
	}
L6:
	;
	goto L4
L7:
	;
	goto L6
L8:
	;
	v32 = int32(-100)
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v34 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v47 = F___pthread_rwlock_trywrlock(m, v24)
	mBase = m.M
	if v47 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v37 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v38 = base.AtomicFence(m)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v39 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v42 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v43 = base.AtomicFence(m)
	v45 = v32 + int32(2)
	if v45 != 0 {
		v32 = v45
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L18
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v53 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v87 = F___pthread_rwlock_trywrlock(m, v24)
	mBase = m.M
	if v87 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v63 = base.AtomicRmwCmpxchg32(m, v24, int32(4), v59, v59+int32(1))
	if v59 != v63 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v66 = v53 | int32(-2147483648)
	v68 = base.AtomicRmwCmpxchg32(m, v24, int32(0), v53, v66)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v70 = F___timedwait(m, v24, v66)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v78 = base.AtomicRmwCmpxchg32(m, v24, int32(4), v74, v74-int32(1))
	if v74 != v78 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v70 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v70 != int32(27) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	goto L19
L31:
	;
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v101 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4))) = v102 + (l2 - v103)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = l2
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v109 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v121 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v123 = l1 + int32(164)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v124 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547784, 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(188))), 0, 4))) = v116
	goto L32
L34:
	;
	goto L35
L35:
	;
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8))) = v118
	goto L32
L36:
	;
	v131 = l1 + int32(168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8))) = int64(0)
	F__Z19log_write_and_flushv(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L1
	} else {
		goto L40
	}
L37:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v123, v125)
	mBase = m.M
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v123, v127)
	mBase = m.M
	F___wrap_free(m, v124)
	mBase = m.M
	goto L39
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
	v139 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4))))
	v141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4))))
	F__Z16os_file_truncatePKciyb(m, v137, v138, v139<<(uint(v141)%64))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v145 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8))) = int64(0)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v158 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v162 = int32(0)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740396, 0, 4)))
	if v164 == v162 {
		v248 = v162
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v123, v146)
	mBase = m.M
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v123, v148)
	mBase = m.M
	F___wrap_free(m, v145)
	mBase = m.M
	goto L45
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v249 != v154+v155<<(uint(int32(3))%32) {
		goto L69
	} else {
		goto L70
	}
L47:
	;
	v168 = v164
	goto L49
L48:
	;
	v248 = v212
	goto L46
L49:
	;
	v181 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v168, int32(16), 8)))))
	if v181 != int64(1) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v248 = int32(0)
	goto L46
L51:
	;
	if base.Ui64(v181) <= base.Ui64(v98) {
		v248 = int32(0)
		goto L46
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v168)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L1
	} else {
		goto L67
	}
L54:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 188, 4)))
	if v186 == int32(0) {
		v212 = v168
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740384, 0, 4)))
	if v212 != v225 {
		goto L48
	} else {
		goto L66
	}
L56:
	;
	v190 = v168
	v192 = v186
	goto L57
L57:
	;
	v203 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v192, int32(16), 8)))))
	if v203 == int64(1) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v212 = v209
	goto L55
L59:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 188, 4)))
	if v210 != 0 {
		v190 = v209
		v192 = v210
		goto L57
	} else {
		goto L65
	}
L60:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v192)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	if base.Ui64(v203) <= base.Ui64(v98) {
		v212 = v190
		goto L55
	} else {
		goto L64
	}
L63:
	;
	v209 = v190
	goto L59
L64:
	;
	v209 = v192
	goto L59
L65:
	;
	goto L58
L66:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740384, 0, 4))) = v228
	goto L48
L67:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740396, 0, 4)))
	if v233 != 0 {
		v168 = v233
		goto L49
	} else {
		goto L68
	}
L68:
	;
	goto L50
L69:
	;
	v263 = v155<<(uint(int32(3))%32) + v154 - int32(8)
	v271 = v4
	goto L72
L70:
	;
	v368 = v4
	goto L71
L71:
	;
	v370 = int32(18740408)
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740408, 0, 4))) = v372 + v368
	F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(0))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L1
	} else {
		goto L88
	}
L72:
	;
	v274 = v263 + int32(4)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	if v275 == int32(256) {
		v352 = v271
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v368 = v352
	goto L71
L74:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v263 != v355 {
		v263 = v263 - int32(8)
		v271 = v352
		goto L72
	} else {
		goto L87
	}
L75:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 8)))
	v281 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v278, int32(180), 4)))))
	if base.Ui64(v279) < base.Ui64(base.I64_extend_i32_u(l2)|v156<<(uint(int64(32))%64)) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	if v283&int32(16) == int32(0) {
		v352 = v271
		goto L74
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(v281) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 168, 4)))
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8)))
	v290 = int64(56)
	v292 = int64(65280)
	v294 = int64(40)
	v297 = int64(16711680)
	v299 = int64(24)
	v301 = int64(4278190080)
	v303 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 16, 8))) = v289<<(uint(v290)%64) | v289&v292<<(uint(v294)%64) | (v289&v297<<(uint(v299)%64) | v289&v301<<(uint(v303)%64)) | (int64(base.Ui64(v289)>>(uint(v303)%64))&v301 | int64(base.Ui64(v289)>>(uint(v299)%64))&v297 | (int64(base.Ui64(v289)>>(uint(v294)%64))&v292 | int64(base.Ui64(v289)>>(uint(v290)%64))))
	F__ZN10buf_pool_t22insert_into_flush_listEP10buf_page_tP11buf_block_ty(m, v248, v278, v98)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v352 = v271 + int32(1)
	goto L74
L81:
	;
	v337 = base.AtomicRmwSub32(m, v278, int32(180), v281&int32(-536870912)-int32(3))
	goto L83
L82:
	;
	goto L83
L83:
	;
	v339 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v278, int32(16), 8)))))
	if base.Ui64(int64(2)) <= base.Ui64(v339) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v342 = int64(1)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v278, int32(16), 8))), uint64(v342))
	goto L86
L85:
	;
	goto L86
L86:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = v345 & int32(-17)
	v352 = v271
	goto L74
L87:
	;
	goto L73
L88:
	;
	v379 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L89
L89:
	;
	v380 = int32(27744040)
	goto L93
L90:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v418 = v416 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v418)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v420 != 0 {
		goto L105
	} else {
		goto L106
	}
L92:
	;
	goto L90
L93:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v392 = int32(1)
	v396 = v391 & int32(2147483647)
	if v396 != v392 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v403 != 0 {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v399 = v391 - v392
	goto L97
L96:
	;
	v399 = int32(0)
	goto L97
L97:
	;
	if v396 != int32(2147483647) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v403 = v399
	goto L100
L99:
	;
	v403 = int32(0)
	goto L100
L100:
	;
	v405 = base.AtomicRmwCmpxchg32(m, v380, int32(0), v391, v403)
	if v405 != v391 {
		goto L93
	} else {
		goto L101
	}
L101:
	;
	goto L94
L102:
	;
	goto L92
L103:
	;
	v407 = int32(0)
	if base.B2i32(v390 == v407)&base.B2i32(v407 <= v391) != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	F___wasilibc_futex_wake_wasix(m, v380, v396)
	mBase = m.M
	goto L102
L105:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v426 = v421 + v420<<(uint(int32(3))%32)
	goto L108
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v459 != 0 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	v439 = v426 - int32(8)
	F__ZNK15mtr_memo_slot_t7releaseEv(m, v439)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L1
	} else {
		goto L110
	}
L109:
	;
	goto L107
L110:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v439 != v442 {
		v426 = v439
		goto L108
	} else {
		goto L111
	}
L111:
	;
	goto L109
L112:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4)))
	if v515 != 0 {
		goto L123
	} else {
		goto L124
	}
L113:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 4)))
	if v460 != 0 {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = int32(0)
	goto L112
L116:
	;
	v462 = v460
	goto L119
L117:
	;
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(0)
	v493 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v493
	v496 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v493
	goto L112
L119:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v459, v462)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L1
	} else {
		goto L121
	}
L120:
	;
	goto L118
L121:
	;
	if v474 != 0 {
		v462 = v474
		goto L119
	} else {
		goto L122
	}
L122:
	;
	goto L120
L123:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m, v517, v515)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L1
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	m.G0 = v16 + int32(16)
	return
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = int32(0)
	goto L125
}
func F__ZN5mtr_t17page_lock_upgradeERK11buf_block_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v6 == int32(0) {
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v11 = v6 << (uint(int32(3)) % 32)
		v12 = int32(8)
		v13 = v11 - v12
		if v13&v12 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			if v18 != l1 {
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				if v20&int32(4) == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v20 ^ int32(6)
				}
			}
			v31 = v9 + int32(8)
		} else {
			v31 = v9
		}
		if v13 == int32(0) {
		} else {
			v35 = v31
			for {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				if v40 != l1 {
				} else {
					v42 = int32(4)
					v43 = v35 + v42
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					if v44&v42 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v44 ^ int32(6)
					}
				}
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(8))), 0, 4)))
				if v56 != l1 {
				} else {
					v59 = v35 + int32(12)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
					if v60&int32(4) == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v60 ^ int32(6)
					}
				}
				v71 = v35 + int32(16)
				if v71 != v9+v11 {
					v35 = v71
					continue
				} else {
					break
				}
				break
			}
		}
	}
	return l1
}
func F__ZN5mtr_t4freeERK11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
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
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v94 int64
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v140 int64
	_ = v140
	var v147 int32
	_ = v147
	var v151 int64
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v17 = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(v13)<<(uint(int64(32))%64)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v27 = v19 + v18<<(uint(int32(3))%32)
	v29 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v200&int32(1) == int32(0) {
		goto L59
	} else {
		goto L60
	}
L4:
	;
	v37 = v27 - int32(4)
	v39 = v27 - int32(8)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v29 == v40 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v39 != v187 {
		v27 = v39
		v29 = v180
		goto L4
	} else {
		goto L58
	}
L7:
	;
	v43 = v40
	goto L10
L8:
	;
	v79 = v40
	goto L9
L9:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v89&int32(6) == int32(0) {
		v180 = v29
		goto L6
	} else {
		goto L22
	}
L10:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v53&int32(6) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v79 = v76
	goto L9
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
	v180 = v29
	goto L6
L13:
	;
	goto L14
L14:
	;
	v60 = base.AtomicRmwSub32(m, v43, int32(180), int32(1))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v65 = v61 + v62<<(uint(int32(3))%32)
	v66 = v65 - v27
	if v27 != v65 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v66 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v71 = v61
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = (v39 + v66 - v71) >> (uint(int32(3)) % 32)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v76 == v29 {
		v43 = v76
		goto L10
	} else {
		goto L21
	}
L18:
	;
	base.MemoryCopy(m, v39, v27, v66)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v71 = v70
	goto L17
L21:
	;
	goto L11
L22:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	if v94 != v17 {
		v180 = v29
		goto L6
	} else {
		goto L23
	}
L23:
	;
	if v89&int32(2) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if base.B2i32(base.Ui32(v13) < base.Ui32(int32(-2))) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L25:
	;
	v99 = v79 + int32(32)
	v100 = m.G1
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(4))), 0, 4)))
	goto L26
L26:
	;
	v105 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v79, int32(164), 4)))))
	if v103 == v105 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 160, 4)))
	if v107&int32(65535) != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v120 = int32(0)
	v123 = base.AtomicRmwCmpxchg32(m, v99, v120, v120, int32(3))
	if v123 != 0 {
		goto L38
	} else {
		goto L39
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 160, 4))) = v107 + int32(1)
	goto L24
L31:
	;
	goto L32
L32:
	;
	v115 = base.AtomicRmwAdd32(m, v79, int32(156), int32(-2147483648))
	if v115 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v99, v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 162, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 160, 4))) = v118
	goto L24
L36:
	;
	return
L37:
	;
	goto L35
L38:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v99)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v128 = base.AtomicRmwOr32(m, v79, int32(156), int32(-2147483648))
	if v128 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v99, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L36
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v79, int32(164), 4))), uint32(v103))
	goto L24
L45:
	;
	goto L44
L46:
	;
	v164 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v79, int32(216), 4)))))
	if v164 != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v140 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v79, int32(16), 8))), uint64(v140))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
	goto L46
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(18)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v147&int32(8) != 0 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v151 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v79, int32(16), 8)))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v151) < base.Ui64(int64(2)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v159 = int32(8)
	goto L53
L52:
	;
	v159 = int32(0)
	goto L53
L53:
	;
	v160 = v152&int32(247) | v159
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v160)
	goto L46
L54:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v79, int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L36
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v168 = int32(180)
	v169 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v79, int32(180), 4)))))
	v175 = base.AtomicRmwSub32(m, v79, v168, v169&int32(-536870912)-int32(3))
	v180 = v79
	goto L6
L57:
	;
	goto L56
L58:
	;
	goto L5
L59:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 516, 4)))
	if base.Ui32(int32(509)) <= base.Ui32(v206+int32(11)) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	return
L62:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v211 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v265 = v205
	v268 = v206
	goto L64
L64:
	;
	v269 = v268 + v265
	v271 = v269 + int32(9)
	v274 = base.I32_wrap_i64(int64(base.Ui64(v17) >> (uint(int64(32)) % 64)))
	v276 = v269 + int32(8)
	if base.Ui64(v17) < base.Ui64(int64(549755813888)) {
		v334 = v274
		v336 = int32(1)
		goto L76
	} else {
		goto L77
	}
L65:
	;
	v214 = int32(0)
	v217 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v214, int32(520), v214)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L36
	} else {
		goto L68
	}
L66:
	;
	v228 = v211
	goto L67
L67:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 8, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+int32(24))), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+int32(36))), 0, 4)))
	v237 = v235 + int32(520)
	if base.Ui32(v232) < base.Ui32(v237) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	if v217 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4))) = v217
	goto L71
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v217
	v228 = v217
	goto L67
L72:
	;
	v240 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v228, int32(520))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L36
	} else {
		goto L75
	}
L73:
	;
	v247 = v235
	v248 = v229
	v249 = v237
	goto L74
L74:
	;
	v250 = v247 + v248
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 516, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(36))), 0, 4))) = v249
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4))) = v256
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 516, 4)))
	v265 = v250
	v268 = v263
	goto L64
L75:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(36))), 0, 4)))
	v247 = v244
	v248 = v240
	v249 = v244 + int32(520)
	goto L74
L76:
	;
	v337 = v276 + v336
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v334)
	v340 = v336 + int32(1)
	v341 = base.I32_wrap_i64(v17)
	if base.Ui32(v341) < base.Ui32(int32(128)) {
		goto L90
	} else {
		goto L91
	}
L77:
	;
	if base.Ui64(v17) <= base.Ui64(int64(70918499991551)) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v282 = int32(128)
	v283 = v274 - v282
	v287 = int32(base.Ui32(v283)>>(uint(int32(8))%32)) | v282
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))) = uint8(v287)
	v334 = v283
	v336 = int32(2)
	goto L76
L79:
	;
	goto L80
L80:
	;
	if base.Ui64(v17) <= base.Ui64(int64(9078117754732543)) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v329 = int32(base.Ui32(v325) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v276)), 1, 1))) = uint8(v329)
	v334 = v325
	v336 = v324 + int32(2)
	goto L76
L82:
	;
	v293 = v274 - int32(16512)
	v297 = int32(base.Ui32(v293)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))) = uint8(v297)
	v324 = int32(1)
	v325 = v293
	goto L81
L83:
	;
	goto L84
L84:
	;
	if base.Ui64(v17) <= base.Ui64(int64(1161999622361579519)) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 1, 1))) = uint8(v317)
	v322 = int32(base.Ui32(v316) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+v276)), 0, 1))) = uint8(v322)
	v324 = v318
	v325 = v316
	goto L81
L86:
	;
	v303 = v274 - int32(2113664)
	v316 = v303
	v317 = int32(base.Ui32(v303)>>(uint(int32(24))%32)) | int32(-32)
	v318 = int32(2)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v310 = v274 - int32(270549120)
	v312 = int32(base.Ui32(v310) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 2, 1))) = uint8(v312)
	v316 = v310
	v317 = int32(240)
	v318 = int32(3)
	goto L85
L89:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v400)), 0, 1))) = uint8(v399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v408 = v276 + (v400 + int32(1))
	v411 = v408 + (v276 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))) = uint8(v411)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 516, 4))) = v408 - v414 - int32(8)
	goto L61
L90:
	;
	v399 = v341
	v400 = v340
	goto L89
L91:
	;
	goto L92
L92:
	;
	v344 = v276 + v340
	if base.Ui32(v341) <= base.Ui32(int32(16511)) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v347 = int32(128)
	v348 = v341 - v347
	v352 = int32(base.Ui32(v348)>>(uint(int32(8))%32)) | v347
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))) = uint8(v352)
	v399 = v348
	v400 = v336 + int32(2)
	goto L89
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(v341) <= base.Ui32(int32(2113663)) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v395 = int32(base.Ui32(v391) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v392)), 1, 1))) = uint8(v395)
	v399 = v391
	v400 = v392 + int32(2)
	goto L89
L97:
	;
	v359 = v341 - int32(16512)
	v363 = int32(base.Ui32(v359)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))) = uint8(v363)
	v391 = v359
	v392 = v340
	goto L96
L98:
	;
	goto L99
L99:
	;
	if base.Ui32(v341) <= base.Ui32(int32(270549119)) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))) = uint8(v385)
	v389 = int32(base.Ui32(v383) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v384)), 0, 1))) = uint8(v389)
	v391 = v383
	v392 = v384
	goto L96
L101:
	;
	v370 = v341 - int32(2113664)
	v383 = v370
	v384 = v336 + int32(2)
	v385 = int32(base.Ui32(v370)>>(uint(int32(24))%32)) | int32(-32)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v376 = v341 - int32(270549120)
	v378 = int32(base.Ui32(v376) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 2, 1))) = uint8(v378)
	v383 = v376
	v384 = v336 + int32(3)
	v385 = int32(240)
	goto L100
}
func F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v114 int64
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	v6 = int32(0)
	v8 = base.B2i32(l4 == v6)
	if v8 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	base.MemoryCopy(m, l2, l3, l4)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v17) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v91&int32(1) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L5:
	;
	v20 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v20))
	goto L4
L6:
	;
	goto L7
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v25 = v23 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v25)
	if v23&int32(3) == int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	goto L4
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v31 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v39 = v36
	v40 = v31 << (uint(int32(3)) % 32)
	goto L11
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v43 != l1 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L8
L13:
	;
	v75 = int32(8)
	v78 = v40 - v75
	if v78 != 0 {
		v39 = v39 + v75
		v40 = v78
		goto L11
	} else {
		goto L21
	}
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(4))), 0, 4)))
	if v47&int32(6) == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v47&int32(16) != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(4))), 0, 4))) = v47 | int32(16)
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v59&int32(8) != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v63 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v63) < base.Ui64(int64(2)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v71 = int32(8)
	goto L20
L19:
	;
	v71 = int32(0)
	goto L20
L20:
	;
	v72 = v64&int32(247) | v71
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v72)
	goto L4
L21:
	;
	goto L12
L22:
	;
	v96 = l2 - v12
	if base.Ui32(l4) <= base.Ui32(int32(490)) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	return
L25:
	;
	v132 = v96 + l4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v132)
	goto L24
L26:
	;
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v103 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v99, l1, l4, int32(1), v96&int32(65535))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v118 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v114, l1, l4, int32(0), v96&int32(65535))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L29
	} else {
		goto L34
	}
L29:
	;
	return
L30:
	;
	if v8 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	base.MemoryCopy(m, v103, l2, l4)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 516, 4))) = v103 + l4 - v108 - int32(8)
	goto L25
L34:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 516, 4))) = v118 - v120 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), l2, l4)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	goto L25
}
func F__ZN5mtr_tC2EP5trx_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l0 + int32(32)
	v17 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v17
	v20 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v17
	return l0
}
