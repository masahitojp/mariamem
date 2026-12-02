package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5mtr_t18index_lock_upgradeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v8 = v4 + v5<<(uint(int32(3))%32)
	v10 = v8 - int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v11 != int32(64) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8-int32(8))), 0, 4)))
		v19 = base.AtomicRmwAdd32(m, v16, int32(124), int32(-2147483648))
		if v19 != 0 {
			F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v16, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 130, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(64)
				return
			}
		} else {
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 130, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(64)
			return
		}
	} else {
		return
	}
}
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v17 int64
	_ = v17
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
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
	var v125 int32
	_ = v125
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v183 int64
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v214 int32
	_ = v214
	v10 = base.I64_extend_i32_u(l3)
	v17 = v10<<(uint(int64(56))%64) | v10&int64(65280)<<(uint(int64(40))%64)
	v27 = v17 | (v10&int64(16711680)<<(uint(int64(24))%64) | v10&int64(4278190080)<<(uint(int64(8))%64))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v28&int32(1) != 0 {
		v76 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v214
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v27
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v83) {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v31 != 0 {
		v76 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v34 != 0 {
		v76 = l2 + int32(1)
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v37 != 0 {
		v76 = l2 + int32(2)
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if v40 != 0 {
		v76 = l2 + int32(3)
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v43 != base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(int64(32))%64)))&int32(255) {
		v76 = l2 + int32(4)
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
	if v52 != base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(int64(40))%64)))&int32(255) {
		v76 = l2 + int32(5)
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v61 != base.I32_wrap_i64(int64(base.Ui64(v17)>>(uint(int64(48))%64)))&int32(255) {
		v76 = l2 + int32(6)
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))))
	if v69 == base.I32_wrap_i64(v10&int64(255)) {
		v214 = int32(0)
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v76 = l2 + int32(7)
	goto L2
L12:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v157&int32(1) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L13:
	;
	v86 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v86))
	goto L12
L14:
	;
	goto L15
L15:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v91 = v89 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v91)
	if v89&int32(3) == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L12
L17:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v97 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v105 = v102
	v106 = v97 << (uint(int32(3)) % 32)
	goto L19
L19:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v109 != l1 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L16
L21:
	;
	v141 = int32(8)
	v144 = v106 - v141
	if v144 != 0 {
		v105 = v105 + v141
		v106 = v144
		goto L19
	} else {
		goto L29
	}
L22:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(4))), 0, 4)))
	if v113&int32(6) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v113&int32(16) != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(4))), 0, 4))) = v113 | int32(16)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v125&int32(8) != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v129 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v129) < base.Ui64(int64(2)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v137 = int32(8)
	goto L28
L27:
	;
	v137 = int32(0)
	goto L28
L28:
	;
	v138 = v130&int32(247) | v137
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v138)
	goto L12
L29:
	;
	goto L20
L30:
	;
	v162 = v76 - v78
	v165 = l2 + int32(8) - v76
	if base.Ui32(v165) <= base.Ui32(int32(490)) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	v214 = int32(1)
	goto L1
L33:
	;
	v201 = v165 + v162
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v201)
	goto L32
L34:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v172 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v168, l1, v165, int32(1), v162&int32(65535))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v187 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v183, l1, v165, int32(0), v162&int32(65535))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L37
	} else {
		goto L42
	}
L37:
	;
	return int32(0)
L38:
	;
	if v165 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	base.MemoryCopy(m, v172, v76, v165)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 516, 4))) = v172 + v165 - v177 - int32(8)
	goto L33
L42:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 516, 4))) = v187 - v189 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), v76, v165)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	goto L33
}
func F__ZN5mtr_t6crc32cEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v58 int64
	_ = v58
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v75 int32
	_ = v75
	var v78 int64
	_ = v78
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v96 int64
	_ = v96
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v109 int64
	_ = v109
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v122 int64
	_ = v122
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v267 int64
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v342 int64
	_ = v342
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int64
	_ = v354
	var v355 int32
	_ = v355
	var v357 int64
	_ = v357
	var v364 int64
	_ = v364
	var v367 int64
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int64
	_ = v375
	var v381 int32
	_ = v381
	var v384 int64
	_ = v384
	var v387 int64
	_ = v387
	var v388 int64
	_ = v388
	var v392 int32
	_ = v392
	var v394 int64
	_ = v394
	var v395 int64
	_ = v395
	var v397 int64
	_ = v397
	var v402 int64
	_ = v402
	var v409 int64
	_ = v409
	var v410 int64
	_ = v410
	var v415 int64
	_ = v415
	var v422 int64
	_ = v422
	var v423 int64
	_ = v423
	var v428 int64
	_ = v428
	var v435 int64
	_ = v435
	var v436 int64
	_ = v436
	var v438 int32
	_ = v438
	var v443 int64
	_ = v443
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v2
	v10 = int32(5)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v13 = l0 + int32(164)
	if v11 != v13 {
		v17 = v11
		v18 = v2
		v19 = v10
		for {
			v24 = v17 + int32(8)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 516, 4)))
			v31 = base.I64_extend_i32_u(v18 ^ int32(-1))
			v32 = v24 + v25
			v36 = (v17 + int32(23)) & int32(-16)
			if base.Ui32(v32) < base.Ui32(v36) {
				v136 = v24
				v137 = v31
			} else {
				if v24 == v36 {
					v136 = v24
					v137 = v31
				} else {
					v39 = int32(0)
					v42 = (v39 - v24) & int32(3)
					if v42 == v39 {
						v66 = v24
						v69 = v31
					} else {
						v45 = v24
						v48 = v31
						v49 = v42
						for {
							v51 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
							v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v51^v48&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
							v61 = v58 ^ int64(base.Ui64(v48)>>(uint(int64(8))%64))
							v62 = int32(1)
							v63 = v45 + v62
							v65 = v49 - v62
							if v65 != 0 {
								v45 = v63
								v48 = v61
								v49 = v65
								continue
							} else {
								break
							}
							break
						}
						v66 = v63
						v69 = v61
					}
					if base.Ui32(int32(-4)) < base.Ui32(v24-v36) {
						v136 = v36
						v137 = v69
					} else {
						v75 = v66
						v78 = v69
						for {
							v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
							v82 = int64(255)
							v86 = int32(2)
							v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v81^v78&v82)<<(uint(v86)%32))), 16320896, 4))))
							v89 = int64(8)
							v91 = v88 ^ int64(base.Ui64(v78)>>(uint(v89)%64))
							v96 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(1))), 0, 1))))
							v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v96^v91&v82)<<(uint(v86)%32))), 16320896, 4))))
							v104 = int64(base.Ui64(v91)>>(uint(v89)%64)) ^ v103
							v109 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v86)), 0, 1))))
							v116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v109^v104&v82)<<(uint(v86)%32))), 16320896, 4))))
							v117 = int64(base.Ui64(v104)>>(uint(v89)%64)) ^ v116
							v122 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(3))), 0, 1))))
							v129 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v122^v117&v82)<<(uint(v86)%32))), 16320896, 4))))
							v130 = int64(base.Ui64(v117)>>(uint(v89)%64)) ^ v129
							v132 = v75 + int32(4)
							if v132 != v36 {
								v75 = v132
								v78 = v130
								continue
							} else {
								break
							}
							break
						}
						v136 = v36
						v137 = v130
					}
				}
			}
			v140 = v32 - v136
			if int32(16) <= v140 {
				v145 = base.I32_wrap_i64(v137)
				v147 = v136
				v149 = v32 - v136
				for {
					v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(12))), 0, 4)))
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(8))), 0, 4)))
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(4))), 0, 4)))
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
					v161 = v160 ^ v145
					v162 = int32(6)
					v164 = int32(1020)
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v161)>>(uint(v162)%32))&v164)), 16322944, 4)))
					v167 = int32(255)
					v169 = int32(2)
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161&v167<<(uint(v169)%32))), 16321920, 4)))
					v173 = int32(14)
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v161)>>(uint(v173)%32))&v164)), 16323968, 4)))
					v179 = int32(22)
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v161)>>(uint(v179)%32))&v164)), 16320896, 4)))
					v185 = v159 ^ (v166 ^ v171 ^ v177 ^ v183)
					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v185)>>(uint(v162)%32))&v164)), 16322944, 4)))
					v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185&v167<<(uint(v169)%32))), 16321920, 4)))
					v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v185)>>(uint(v173)%32))&v164)), 16323968, 4)))
					v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v185)>>(uint(v179)%32))&v164)), 16320896, 4)))
					v209 = v156 ^ (v190 ^ v195 ^ v201 ^ v207)
					v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v209)>>(uint(v162)%32))&v164)), 16322944, 4)))
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209&v167<<(uint(v169)%32))), 16321920, 4)))
					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v209)>>(uint(v173)%32))&v164)), 16323968, 4)))
					v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v209)>>(uint(v179)%32))&v164)), 16320896, 4)))
					v233 = v153 ^ (v214 ^ v219 ^ v225 ^ v231)
					v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v233)>>(uint(v162)%32))&v164)), 16322944, 4)))
					v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233&v167<<(uint(v169)%32))), 16321920, 4)))
					v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v233)>>(uint(v173)%32))&v164)), 16323968, 4)))
					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v233)>>(uint(v179)%32))&v164)), 16320896, 4)))
					v256 = v238 ^ v243 ^ v249 ^ v255
					v257 = int32(16)
					v258 = v147 + v257
					v260 = v149 - v257
					if int32(15) < v260 {
						v145 = v256
						v147 = v258
						v149 = v260
						continue
					} else {
						break
					}
					break
				}
				v266 = v258
				v267 = base.I64_extend_i32_u(v256)
				v268 = v260
			} else {
				v266 = v136
				v267 = v137
				v268 = v140
			}
			if int32(8) <= v268 {
				v274 = base.I32_wrap_i64(v267)
				v276 = v266
				v278 = v32 - v266
				for {
					v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(4))), 0, 4)))
					v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
					v284 = v283 ^ v274
					v285 = int32(6)
					v287 = int32(1020)
					v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v284)>>(uint(v285)%32))&v287)), 16322944, 4)))
					v290 = int32(255)
					v292 = int32(2)
					v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284&v290<<(uint(v292)%32))), 16321920, 4)))
					v296 = int32(14)
					v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v284)>>(uint(v296)%32))&v287)), 16323968, 4)))
					v302 = int32(22)
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v284)>>(uint(v302)%32))&v287)), 16320896, 4)))
					v308 = v282 ^ (v289 ^ v294 ^ v300 ^ v306)
					v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v308)>>(uint(v285)%32))&v287)), 16322944, 4)))
					v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308&v290<<(uint(v292)%32))), 16321920, 4)))
					v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v308)>>(uint(v296)%32))&v287)), 16323968, 4)))
					v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v308)>>(uint(v302)%32))&v287)), 16320896, 4)))
					v331 = v313 ^ v318 ^ v324 ^ v330
					v332 = int32(8)
					v333 = v276 + v332
					v335 = v278 - v332
					if int32(7) < v335 {
						v274 = v331
						v276 = v333
						v278 = v335
						continue
					} else {
						break
					}
					break
				}
				v341 = v333
				v342 = base.I64_extend_i32_u(v331)
			} else {
				v341 = v266
				v342 = v267
			}
			if v341 == v32 {
				v443 = v342
			} else {
				v348 = (v32 - v341) & int32(3)
				if v348 == int32(0) {
					v372 = v341
					v375 = v342
				} else {
					v351 = v341
					v354 = v342
					v355 = v348
					for {
						v357 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
						v364 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v357^v354&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
						v367 = v364 ^ int64(base.Ui64(v354)>>(uint(int64(8))%64))
						v368 = int32(1)
						v369 = v351 + v368
						v371 = v355 - v368
						if v371 != 0 {
							v351 = v369
							v354 = v367
							v355 = v371
							continue
						} else {
							break
						}
						break
					}
					v372 = v369
					v375 = v367
				}
				if base.Ui32(int32(-4)) < base.Ui32(v341-v32) {
					v443 = v375
				} else {
					v381 = v372
					v384 = v375
					for {
						v387 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
						v388 = int64(255)
						v392 = int32(2)
						v394 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v387^v384&v388)<<(uint(v392)%32))), 16320896, 4))))
						v395 = int64(8)
						v397 = v394 ^ int64(base.Ui64(v384)>>(uint(v395)%64))
						v402 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(1))), 0, 1))))
						v409 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v402^v397&v388)<<(uint(v392)%32))), 16320896, 4))))
						v410 = int64(base.Ui64(v397)>>(uint(v395)%64)) ^ v409
						v415 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+v392)), 0, 1))))
						v422 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v415^v410&v388)<<(uint(v392)%32))), 16320896, 4))))
						v423 = int64(base.Ui64(v410)>>(uint(v395)%64)) ^ v422
						v428 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(3))), 0, 1))))
						v435 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v428^v423&v388)<<(uint(v392)%32))), 16320896, 4))))
						v436 = int64(base.Ui64(v423)>>(uint(v395)%64)) ^ v435
						v438 = v381 + int32(4)
						if v438 != v32 {
							v381 = v438
							v384 = v436
							continue
						} else {
							break
						}
						break
					}
					v443 = v436
				}
			}
			v448 = base.I32_wrap_i64(v443) ^ int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v448
			v453 = v19 + v25
			v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			if v454 != v13 {
				v17 = v454
				v18 = v448
				v19 = v453
				continue
			} else {
				break
			}
			break
		}
		v459 = v453
	} else {
		v459 = v10
	}
	return v459
}
func F__ZN5mtr_t7releaseEPKv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v8 == int32(0) {
		v28 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZNK15mtr_memo_slot_t7releaseEv(m, v28)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v12 = v8 << (uint(int32(3)) % 32)
	v16 = v7
	v17 = v12
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v20 == l1 {
		v28 = v16
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v28 = v7 + v12
	goto L1
L5:
	;
	v22 = int32(8)
	v25 = v17 - v22
	if v25 != 0 {
		v16 = v16 + v22
		v17 = v25
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	return
L8:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v38 = v34 + v35<<(uint(int32(3))%32)
	v40 = v28 + int32(8)
	v41 = v38 - v40
	if v40 != v38 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v46 = v34
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = (v41 + v28 - v46) >> (uint(int32(3)) % 32)
	return
L12:
	;
	base.MemoryCopy(m, v28, v40, v41)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v46 = v45
	goto L11
}
func F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	if l2&int32(16) == int32(0) {
		v36 = l2
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		if base.Ui64(int64(-8589934592)) <= base.Ui64(v10) {
			v13 = int64(2)
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v13))
			v36 = l2 & int32(-17)
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
			v20 = v18 | int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v20)
			if v18&int32(8) != 0 {
				v36 = l2
			} else {
				v25 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
				if base.Ui64(v25) < base.Ui64(int64(2)) {
					v33 = int32(8)
				} else {
					v33 = int32(0)
				}
				v34 = v26&int32(247) | v33
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v34)
				v36 = l2
			}
		}
	}
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v40) <= base.Ui32(v39) {
		F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v50 = v49
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v54 = v51 + v50<<(uint(int32(3))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = l1
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v57 + int32(1)
			return
		}
	} else {
		v50 = v39
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v54 = v51 + v50<<(uint(int32(3))%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v36
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = l1
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v57 + int32(1)
		return
	}
}
