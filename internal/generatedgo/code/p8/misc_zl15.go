package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL15alloc_tmp_pathsjPP20json_path_with_flagsPP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v90 int32
	_ = v90
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v285 int32
	_ = v285
	v8, v8__h = 0x0, 0x0
	v11 = m.G0
	if l0 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = m.G1
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9964, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
			if v20 == int32(5) {
				v23 = v16 + int32(12)
			} else {
				v23 = v19
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
			v27 = F_alloc_root(m, v24, l0*int32(80))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
				v35 = base.I64_extend_i32_u(l0) * int64(24)
				v36 = base.I32_wrap_i64(v35)
				if base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))) != 0 {
					v42 = int32(-1)
				} else {
					v42 = v36 | int32(4)
				}
				v43 = F_alloc_root(m, v24, v42)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v43 == int32(0) {
						v285 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
						return v285
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = l0
						v58 = int32(24)
						v59 = v36 - v58
						v61 = base.I32_div_u_s(v59, v58)
						v63 = v61 + int32(1)
						v65 = v63 & int32(3)
						if base.Ui32(int32(72)) <= base.Ui32(v59) {
							v76 = int32(0)
							v77 = v63 & int32(536870908)
							for {
								v82 = v76 + v43
								v83 = int32(4)
								v85 = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v83)), 0, 4))) = v85
								v89, v89__h = 0x0, 0x0
								v90 = int32(0)
								base.Simd_p_v128_store(m, v82+int32(8), v90, v89, v89__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(24))), 0, 2))) = uint16(v90)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(28))), 0, 4))) = v85
								base.Simd_p_v128_store(m, v82+int32(32), v90, v8, v8__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(48))), 0, 2))) = uint16(v90)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(52))), 0, 4))) = v85
								base.Simd_p_v128_store(m, v82+int32(56), v90, v8, v8__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(72))), 0, 2))) = uint16(v90)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(76))), 0, 4))) = v85
								base.Simd_p_v128_store(m, v82+int32(80), v90, v8, v8__h)
								v128 = int32(96)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v128)), 0, 2))) = uint16(v90)
								v135 = v77 - v83
								if v135 != 0 {
									v76 = v76 + v128
									v77 = v135
									continue
								} else {
									break
								}
								break
							}
							if v65 == int32(0) {
							} else {
								v143 = v76 + int32(100)
								v156 = v143 + v43
								v157 = v65 * int32(24)
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(18519724)
									v167, v167__h = 0x0, 0x0
									v168 = int32(0)
									base.Simd_p_v128_store(m, v156+int32(4), v168, v167, v167__h)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(20))), 0, 2))) = uint16(v168)
									v174 = int32(24)
									v177 = v157 - v174
									if v177 != 0 {
										v156 = v156 + v174
										v157 = v177
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v143 = int32(4)
							v156 = v143 + v43
							v157 = v65 * int32(24)
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(18519724)
								v167, v167__h = 0x0, 0x0
								v168 = int32(0)
								base.Simd_p_v128_store(m, v156+int32(4), v168, v167, v167__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(20))), 0, 2))) = uint16(v168)
								v174 = int32(24)
								v177 = v157 - v174
								if v177 != 0 {
									v156 = v156 + v174
									v157 = v177
									continue
								} else {
									break
								}
								break
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v43 + int32(4)
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v191 == int32(0) {
							return int32(1)
						} else {
							v197 = l0 & int32(3)
							v198 = int32(0)
							if base.Ui32(int32(4)) <= base.Ui32(l0) {
								v207 = int32(72)
								v209 = v198
								for {
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v218 = int32(18482912)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v207-int32(72))), 0, 4))) = v218
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v207-int32(48))), 0, 4))) = v218
									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v207-int32(24))), 0, 4))) = v218
									v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v207)), 0, 4))) = v218
									v239 = v209 + int32(4)
									if l0&int32(-4) != v239 {
										v207 = v207 + int32(96)
										v209 = v239
										continue
									} else {
										break
									}
									break
								}
								if v197 == int32(0) {
								} else {
									v248 = v239
									v258 = v248 * int32(24)
									v259 = v197
									for {
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+v258)), 0, 4))) = int32(18482912)
										v272 = v259 - int32(1)
										if v272 != 0 {
											v258 = v258 + int32(24)
											v259 = v272
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v248 = v198
								v258 = v248 * int32(24)
								v259 = v197
								for {
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+v258)), 0, 4))) = int32(18482912)
									v272 = v259 - int32(1)
									if v272 != 0 {
										v258 = v258 + int32(24)
										v259 = v272
										continue
									} else {
										break
									}
									break
								}
							}
							return int32(0)
						}
					}
				}
			}
		}
	} else {
		v51 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v51
		v285 = v51
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
		return v285
	}
}
func F__ZL15dict_stats_saveP12dict_table_tjy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int64
	_ = v217
	var v219 int32
	_ = v219
	var v221 int64
	_ = v221
	var v223 int32
	_ = v223
	var v225 int64
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v549 int32
	_ = v549
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v571 int32
	_ = v571
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v597 int32
	_ = v597
	var v600 int64
	_ = v600
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v626 int32
	_ = v626
	var v633 int32
	_ = v633
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v661 int32
	_ = v661
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int64
	_ = v765
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v797 int64
	_ = v797
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v809 int64
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v815 int64
	_ = v815
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v836 int32
	_ = v836
	var v841 int32
	_ = v841
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v920 int32
	_ = v920
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v944 int32
	_ = v944
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1017 int32
	_ = v1017
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1039 int32
	_ = v1039
	v17 = m.G0
	v19 = v17 - int32(1600)
	m.G0 = v19
	goto L7
L1:
	;
	m.G0 = v19 + int32(1600)
	return v1039
L2:
	;
	F__ZN5trx_t4freeEv(m, v173)
	mBase = m.M
	v1030 = m.ExcPending
	if v1030 != 0 {
		goto L251
	} else {
		goto L280
	}
L3:
	;
	v975 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1439, 1))) = uint8(v975)
	goto L264
L4:
	;
	v957 = F__ZN5trx_t8rollbackEPKy(m, v173, int32(0))
	mBase = m.M
	v958 = m.ExcPending
	if v958 != 0 {
		goto L251
	} else {
		goto L263
	}
L5:
	;
	v933 = v19 + int32(1148)
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1152, 4)))
	if v934 != 0 {
		goto L260
	} else {
		goto L261
	}
L6:
	;
	F__ZN5trx_t6commitEv(m, v173)
	mBase = m.M
	v906 = m.ExcPending
	if v906 != 0 {
		goto L251
	} else {
		goto L254
	}
L7:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
	goto L10
L8:
	;
	if v878 != 0 {
		v920 = v878
		goto L5
	} else {
		goto L253
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v903 = m.ExcPending
	if v903 != 0 {
		goto L251
	} else {
		goto L252
	}
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v27 != 0 {
		v1039 = int32(54)
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))))
	if v28&int32(128) != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v31 = m.G0
	v33 = v31 - int32(144)
	m.G0 = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v35 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1176, 4))) = int32(0)
	v137, v137__h = 0x0, 0x0
	v138 = int32(1160)
	base.Simd_p_v128_store(m, v19, v138, v137, v137__h)
	v143 = F__ZN10dict_stats4openEP3THD(m, v19+v138, v24)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L9
	} else {
		goto L48
	}
L15:
	;
	F__Z22dict_stats_empty_tableP12dict_table_t(m, l0)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L9
	} else {
		goto L47
	}
L16:
	;
	v124 = F__ZN2ib4warnD2Ev(m, v41)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L9
	} else {
		goto L46
	}
L17:
	;
	base.MemoryFill(m, v33, int32(0), int32(140))
	v41 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v33)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	base.MemoryFill(m, v33, int32(0), int32(140))
	v73 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v33)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L9
	} else {
		goto L29
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 140, 4))) = int32(8922175)
	goto L21
L21:
	;
	v47 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v41, v33+int32(140))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v63 = int32(m.ExcTag)
	v64 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v33
	v67 = F__ZN2ib4warnD2Ev(m, v41)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L9
	} else {
		goto L28
	}
L24:
	;
	v51 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v47, l0+int32(12))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 140, 4))) = int32(8928778)
	v57 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v51, v33+int32(140))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v60 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v57, int32(18753704))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	goto L16
L28:
	;
	{
		m.ExcTag = uint32(v63)
		m.ExcVals[0] = uint64(v64)
		m.ExcPending = 1
	}
	goto L9
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 140, 4))) = int32(8922175)
	goto L30
L30:
	;
	v79 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v73, v33+int32(140))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v116 = F__ZN2ib4warnD2Ev(m, v73)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L9
	} else {
		goto L42
	}
L32:
	;
	v109 = int32(m.ExcTag)
	v110 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v33
	v113 = F__ZN2ib4warnD2Ev(m, v73)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L9
	} else {
		goto L41
	}
L33:
	;
	v83 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v79, l0+int32(12))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 140, 4))) = int32(8921895)
	v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v33+int32(140))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 52, 4)))
	v95 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v89, v92+int32(4))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))))
	if v99&int32(2048) != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v102 = int32(8852956)
	goto L39
L38:
	;
	v102 = int32(8852540)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 140, 4))) = v102
	v106 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v95, v33+int32(140))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	goto L31
L41:
	;
	{
		m.ExcTag = uint32(v109)
		m.ExcVals[0] = uint64(v110)
		m.ExcPending = 1
	}
	goto L9
L42:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v120&int32(8) != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v123 = int32(37)
	goto L45
L44:
	;
	v123 = int32(63)
	goto L45
L45:
	;
	v129 = v123
	goto L15
L46:
	;
	v129 = int32(40)
	goto L15
L47:
	;
	m.G0 = v33 + int32(144)
	v1039 = v129
	goto L1
L48:
	;
	if v143 != 0 {
		v1039 = int32(47)
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__Z12dict_fs2utf8PKcPcmS1_m(m, v145, v19+int32(1392), v19+int32(1184))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L9
	} else {
		goto L50
	}
L50:
	;
	v155 = m.G0
	v157 = v155 - int32(16)
	m.G0 = v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 8))) = int64(0)
	v162 = int64(1000000000)
	v165 = F___wasi_clock_time_get(m, int32(0), v162, v157+int32(8))
	mBase = m.M
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 8)))
	v168 = base.I64_div_u_s(v166, v162)
	goto L53
L51:
	;
	v173 = F__Z10trx_createv(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L9
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	m.G0 = v157 + int32(16)
	goto L51
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1464, 4))) = v24
	F__Z22trx_start_internal_lowP5trx_tb(m, v173, int32(1))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L9
	} else {
		goto L56
	}
L56:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1592, 1))))
	if v180 != 0 {
		v193 = int32(54)
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v200 = F__Z16pars_info_createv(m)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L9
	} else {
		goto L66
	}
L58:
	;
	v195 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v173, int32(112), 4)))))
	if v195 == int32(0) {
		v1017 = v193
		goto L2
	} else {
		goto L64
	}
L59:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1172, 4)))
	v184 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v181, v173, int32(3), int32(0))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L9
	} else {
		goto L60
	}
L60:
	;
	if v184 != 0 {
		v193 = v184
		goto L58
	} else {
		goto L61
	}
L61:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1176, 4)))
	v189 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v186, v173, int32(3), int32(0))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L9
	} else {
		goto L62
	}
L62:
	;
	if v189 == int32(0) {
		goto L57
	} else {
		goto L63
	}
L63:
	;
	v193 = v189
	goto L58
L64:
	;
	F__ZN5trx_t6commitEv(m, v173)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L9
	} else {
		goto L65
	}
L65:
	;
	v1017 = v193
	goto L2
L66:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v200, int32(8637197), v19+int32(1392))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v200, int32(8637282), v19+int32(1184))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L9
	} else {
		goto L68
	}
L68:
	;
	F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v200, int32(8622118), base.I32_wrap_i64(v168))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L9
	} else {
		goto L69
	}
L69:
	;
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v200, int32(8458274), v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L9
	} else {
		goto L70
	}
L70:
	;
	v221 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v200, int32(8610317), v221)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L9
	} else {
		goto L71
	}
L71:
	;
	v225 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v200, int32(8481884), v225)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L9
	} else {
		goto L72
	}
L72:
	;
	goto L73
L73:
	;
	v230 = int32(0)
	v234 = base.AtomicRmwCmpxchg32(m, int32(18739648), v230, v230, int32(2147483647))
	goto L77
L74:
	;
	if v234 != 0 {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	goto L74
L77:
	;
	goto L79
L79:
	;
	goto L76
L80:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L9
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v241 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1439, 1))) = uint8(v241)
	v244 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v200, int32(8805339), v173)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L9
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	if v244 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v247 = int32(47)
	v248 = F___strchrnul(m, v246, v247)
	mBase = m.M
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	if v250 == v247 {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	goto L87
L87:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1152, 8))) = int64(0)
	v276 = v19 + int32(1152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1148, 4))) = v276
	v284 = l0 + int32(92)
	goto L100
L88:
	;
	v255 = F__Z9ut_strerr7dberr_t(m, v244)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L9
	} else {
		goto L92
	}
L89:
	;
	v254 = v248
	goto L91
L90:
	;
	v254 = int32(0)
	goto L91
L91:
	;
	goto L88
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = v255
	if v254 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v261 = v254 + int32(1)
	goto L95
L94:
	;
	v261 = int32(0)
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4))) = v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4))) = v246
	if v254 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v266 = v254 - v246
	goto L98
L97:
	;
	v266 = int32(0)
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v266
	F__Z15sql_print_errorPKcz(m, int32(8513506), v19+int32(80))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L9
	} else {
		goto L99
	}
L99:
	;
	v944 = v244
	goto L4
L100:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	if v296 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1148, 4)))
	v580 = v579
	goto L193
L102:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1144, 4))) = v297
	v300 = v19 + int32(1144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1120, 4))) = v300
	v303 = v19 + int32(96)
	v309 = v19 + int32(1148)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 4, 4)))
	if v310 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L103:
	;
	goto L104
L104:
	;
	goto L101
L105:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 1))) = uint8(v558)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = v559
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 20, 4))) = v296
	v284 = v296 + int32(60)
	goto L100
L106:
	;
	v417 = F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb(m)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L9
	} else {
		goto L136
	}
L107:
	;
	v314 = v19 + int32(1152)
	v400 = v314
	v410 = v314
	goto L106
L108:
	;
	goto L109
L109:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v322 = v310
	goto L110
L110:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 4)))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
	if v336 == int32(0) {
		v359 = v335
		v360 = v336
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v400 = v322
	v410 = v322 + int32(4)
	goto L106
L112:
	;
	if v360-v359 < int32(0) {
		goto L120
	} else {
		goto L121
	}
L113:
	;
	goto L112
L114:
	;
	if v335 != v336 {
		v359 = v335
		v360 = v336
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v340 = int32(1)
	v344 = v315 + v340
	v345 = v332 + v340
	goto L116
L116:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	if v349 == int32(0) {
		v359 = v348
		v360 = v349
		goto L113
	} else {
		goto L118
	}
L117:
	;
	v359 = v348
	v360 = v349
	goto L113
L118:
	;
	v352 = int32(1)
	if v348 == v349 {
		v344 = v344 + v352
		v345 = v345 + v352
		goto L116
	} else {
		goto L119
	}
L119:
	;
	goto L117
L120:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	if v364 != 0 {
		v322 = v364
		goto L110
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	if v368 == int32(0) {
		v391 = v367
		v392 = v368
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v400 = v322
	v410 = v322
	goto L106
L124:
	;
	if int32(0) <= v392-v391 {
		goto L132
	} else {
		goto L133
	}
L125:
	;
	goto L124
L126:
	;
	if v367 != v368 {
		v391 = v367
		v392 = v368
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v372 = int32(1)
	v376 = v332 + v372
	v377 = v315 + v372
	goto L128
L128:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))))
	if v381 == int32(0) {
		v391 = v380
		v392 = v381
		goto L125
	} else {
		goto L130
	}
L129:
	;
	v391 = v380
	v392 = v381
	goto L125
L130:
	;
	v384 = int32(1)
	if v380 == v381 {
		v376 = v376 + v384
		v377 = v377 + v384
		goto L128
	} else {
		goto L131
	}
L131:
	;
	goto L129
L132:
	;
	v558 = int32(0)
	v559 = v322
	goto L105
L133:
	;
	goto L134
L134:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4)))
	if v397 != 0 {
		v322 = v397
		goto L110
	} else {
		goto L135
	}
L135:
	;
	goto L111
L136:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(1120))), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 16, 4))) = v420
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 8, 4))) = v400
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v417
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
	if v429 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4))) = v429
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4)))
	v432 = v431
	goto L139
L138:
	;
	v432 = v417
	goto L139
L139:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 4, 4)))
	v437 = base.B2i32(v433 == v432)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 1))) = uint8(v437)
	if v433 == v432 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 8, 4))) = v549 + int32(1)
	v558 = int32(1)
	v559 = v417
	goto L105
L141:
	;
	goto L140
L142:
	;
	v440 = v432
	goto L143
L143:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 8, 4)))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 12, 1))))
	if v445 != 0 {
		goto L141
	} else {
		goto L145
	}
L144:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v505 != v440 {
		goto L176
	} else {
		goto L177
	}
L145:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	if v447 == v444 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L144
L147:
	;
	if v433 != v446 {
		v440 = v446
		goto L143
	} else {
		goto L174
	}
L148:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 4, 4)))
	if v449 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	if v447 == int32(0) {
		goto L146
	} else {
		goto L172
	}
L151:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v459 == v440 {
		goto L155
	} else {
		goto L156
	}
L152:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 12, 1))))
	if v452 != 0 {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v453 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 12, 1))) = uint8(v453)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 12, 1))) = uint8(base.B2i32(v433 == v446))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 12, 1))) = uint8(v453)
	goto L147
L154:
	;
	v478 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 12, 1))) = uint8(v478)
	v480 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 12, 1))) = uint8(v480)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v483
	if v483 != 0 {
		goto L165
	} else {
		goto L166
	}
L155:
	;
	v476 = v444
	v477 = v446
	goto L154
L156:
	;
	goto L157
L157:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4))) = v462
	if v462 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 4))) = v444
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	v466 = v465
	goto L160
L159:
	;
	v466 = v446
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 8, 4))) = v466
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4)))
	if v468 == v444 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4))) = v444
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4))) = v461
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 8, 4)))
	v476 = v461
	v477 = v474
	goto L154
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = v461
	goto L161
L163:
	;
	goto L164
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 4, 4))) = v461
	goto L161
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 8, 4))) = v477
	goto L167
L166:
	;
	goto L167
L167:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 8, 4))) = v486
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	if v488 == v477 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 4, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4))) = v482
	goto L140
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4))) = v482
	goto L168
L170:
	;
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 4, 4))) = v482
	goto L168
L172:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 12, 1))))
	if v496 != 0 {
		goto L146
	} else {
		goto L173
	}
L173:
	;
	v497 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 12, 1))) = uint8(v497)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 12, 1))) = uint8(base.B2i32(v433 == v446))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 12, 1))) = uint8(v497)
	goto L147
L174:
	;
	goto L141
L175:
	;
	v523 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 12, 1))) = uint8(v523)
	v525 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 12, 1))) = uint8(v525)
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4))) = v528
	if v528 != 0 {
		goto L186
	} else {
		goto L187
	}
L176:
	;
	v521 = v444
	v522 = v446
	goto L175
L177:
	;
	goto L178
L178:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v507
	if v507 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 8, 4))) = v444
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	v511 = v510
	goto L181
L180:
	;
	v511 = v446
	goto L181
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 8, 4))) = v511
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	if v513 == v444 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4))) = v444
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4))) = v505
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 8, 4)))
	v521 = v505
	v522 = v519
	goto L175
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))) = v505
	goto L182
L184:
	;
	goto L185
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4))) = v505
	goto L182
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 8, 4))) = v522
	goto L188
L187:
	;
	goto L188
L188:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 8, 4))) = v531
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4)))
	if v533 == v522 {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = v522
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 8, 4))) = v527
	goto L141
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4))) = v527
	goto L189
L191:
	;
	goto L192
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 4, 4))) = v527
	goto L189
L193:
	;
	if v580 != v276 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v873 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1432, 1))))
	if v873&int32(96) != int32(64) {
		goto L6
	} else {
		goto L249
	}
L195:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 20, 4)))
	if l2 != int64(0) {
		goto L199
	} else {
		goto L200
	}
L196:
	;
	goto L197
L197:
	;
	goto L194
L198:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 4, 4)))
	if v836 != 0 {
		goto L240
	} else {
		goto L241
	}
L199:
	;
	v600 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 8)))
	if v600 != l2 {
		goto L198
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 25, 1))))
	if v602&int32(28) != 0 {
		goto L198
	} else {
		goto L203
	}
L202:
	;
	goto L201
L203:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 37, 1))))
	if v605&int32(18) != 0 {
		goto L198
	} else {
		goto L204
	}
L204:
	;
	v608 = int32(0)
	v616 = v608
	v619 = v608
	goto L205
L205:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 28, 4)))
	if base.Ui32(v616) < base.Ui32(int32(base.Ui32(v626)>>(uint(int32(10))%32))&int32(1023)) {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v809 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 100, 4))))
	v812 = F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t(m, v597, v168, int32(8496840), v809, int32(0), int32(8420486), v173)
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L9
	} else {
		goto L236
	}
L207:
	;
	v633 = v616 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = v633
	v641 = F_snprintf(m, v19+int32(1120), int32(16), int32(8428783), v19-int32(-64))
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		goto L9
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	goto L206
L210:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 40, 4)))
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v644
	v652 = F_snprintf(m, v19+int32(96), int32(1024), int32(8519065), v19+int32(48))
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L9
	} else {
		goto L211
	}
L211:
	;
	if v616 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	if base.Ui32(int32(2)) < base.Ui32(l1) {
		goto L219
	} else {
		goto L220
	}
L213:
	;
	v661 = int32(0)
	goto L214
L214:
	;
	v676 = F_strlen(m, v19+int32(96))
	mBase = m.M
	v677 = int32(1024) - v676
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 40, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v661+int32(16))), 0, 4)))
	v683 = F_strlen(m, v682)
	mBase = m.M
	if base.Ui32(v677) < base.Ui32(v683+int32(2)) {
		goto L212
	} else {
		goto L216
	}
L215:
	;
	goto L212
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v682
	v694 = F_snprintf(m, v19+int32(96)+v676, v677, int32(8506328), v19+int32(32))
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L9
	} else {
		goto L217
	}
L217:
	;
	v697 = v661 + int32(12)
	if v619 != v697 {
		v661 = v697
		goto L214
	} else {
		goto L218
	}
L218:
	;
	goto L215
L219:
	;
	v762 = v616 << (uint(int32(3)) % 32)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 84, 4)))
	v765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762+v763)), 0, 8)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 88, 4)))
	v770 = F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t(m, v597, v168, v19+int32(1120), v765, v766+v762, v19+int32(96), v173)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L9
	} else {
		goto L230
	}
L220:
	;
	if l1 == int32(0) {
		goto L219
	} else {
		goto L221
	}
L221:
	;
	v721 = F_strlen(m, v19+int32(96))
	mBase = m.M
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32)+int32(16872064))), 0, 4)))
	v723 = F_strlen(m, v722)
	mBase = m.M
	v725 = int32(1023) - v721
	if base.Ui32(v725) < base.Ui32(v723) {
		goto L219
	} else {
		goto L222
	}
L222:
	;
	v728 = v19 + int32(96)
	v731 = F_strlen(m, v728)
	mBase = m.M
	v732 = v731 + v728
	if v725 == int32(0) {
		v753 = v732
		goto L224
	} else {
		goto L225
	}
L223:
	;
	goto L219
L224:
	;
	v755 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 1))) = uint8(v755)
	goto L223
L225:
	;
	v736 = v722
	v737 = v725
	v738 = v732
	goto L226
L226:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 1))))
	if v740 == int32(0) {
		v753 = v738
		goto L224
	} else {
		goto L228
	}
L227:
	;
	v753 = v745
	goto L224
L228:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v740)
	v744 = int32(1)
	v745 = v738 + v744
	v749 = v737 - v744
	if v749 != 0 {
		v736 = v736 + v744
		v737 = v749
		v738 = v745
		goto L226
	} else {
		goto L229
	}
L229:
	;
	goto L227
L230:
	;
	if v770 != 0 {
		v920 = v770
		goto L5
	} else {
		goto L231
	}
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v633
	v775 = int32(16)
	v779 = F_snprintf(m, v19+int32(1120), v775, int32(8428798), v19+v775)
	mBase = m.M
	v780 = m.ExcPending
	if v780 != 0 {
		goto L9
	} else {
		goto L232
	}
L232:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 40, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v616*int32(12))), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v785
	v791 = F_snprintf(m, v19+int32(96), int32(1024), int32(8519065), v19)
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L9
	} else {
		goto L233
	}
L233:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 92, 4)))
	v797 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795+v762)), 0, 8)))
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 88, 4)))
	v802 = F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t(m, v597, v168, v19+int32(1120), v797, v798+v762, v19+int32(96), v173)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L9
	} else {
		goto L234
	}
L234:
	;
	if v802 == int32(0) {
		v616 = v633
		v619 = v619 + int32(12)
		goto L205
	} else {
		goto L235
	}
L235:
	;
	v920 = v802
	goto L5
L236:
	;
	if v812 != 0 {
		v920 = v812
		goto L5
	} else {
		goto L237
	}
L237:
	;
	v815 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 96, 4))))
	v818 = F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t(m, v597, v168, int32(8613192), v815, int32(0), int32(8420457), v173)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L9
	} else {
		goto L238
	}
L238:
	;
	if v818 != 0 {
		v920 = v818
		goto L5
	} else {
		goto L239
	}
L239:
	;
	goto L198
L240:
	;
	v841 = v836
	goto L243
L241:
	;
	v854 = v580
	goto L246
L243:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 4)))
	if v853 != 0 {
		v841 = v853
		goto L243
	} else {
		goto L245
	}
L245:
	;
	v580 = v841
	goto L193
L246:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4)))
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 4)))
	if v854 != v871 {
		v854 = v870
		goto L246
	} else {
		goto L248
	}
L247:
	;
	v580 = v870
	goto L193
L248:
	;
	goto L247
L249:
	;
	v878 = F__ZN5trx_t21bulk_insert_apply_lowEv(m, v173)
	mBase = m.M
	v879 = m.ExcPending
	if v879 != 0 {
		goto L9
	} else {
		goto L250
	}
L250:
	;
	goto L8
L251:
	;
	return int32(0)
L252:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L253:
	;
	goto L6
L254:
	;
	v908 = v19 + int32(1148)
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1152, 4)))
	if v909 != 0 {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	v963 = int32(0)
	goto L3
L256:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIPKcP12dict_index_tEENS_19__map_value_compareIS3_S6_17ut_strcmp_functorLb1EEE12ut_allocatorIS6_Lb1EEE7destroyEPNS_11__tree_nodeIS6_PvEE(m, v908, v910)
	mBase = m.M
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIPKcP12dict_index_tEENS_19__map_value_compareIS3_S6_17ut_strcmp_functorLb1EEE12ut_allocatorIS6_Lb1EEE7destroyEPNS_11__tree_nodeIS6_PvEE(m, v908, v912)
	mBase = m.M
	F___wrap_free(m, v909)
	mBase = m.M
	goto L258
L257:
	;
	goto L258
L258:
	;
	goto L255
L259:
	;
	v944 = v920
	goto L4
L260:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIPKcP12dict_index_tEENS_19__map_value_compareIS3_S6_17ut_strcmp_functorLb1EEE12ut_allocatorIS6_Lb1EEE7destroyEPNS_11__tree_nodeIS6_PvEE(m, v933, v935)
	mBase = m.M
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIPKcP12dict_index_tEENS_19__map_value_compareIS3_S6_17ut_strcmp_functorLb1EEE12ut_allocatorIS6_Lb1EEE7destroyEPNS_11__tree_nodeIS6_PvEE(m, v933, v937)
	mBase = m.M
	F___wrap_free(m, v934)
	mBase = m.M
	goto L262
L261:
	;
	goto L262
L262:
	;
	goto L259
L263:
	;
	v963 = v944
	goto L3
L264:
	;
	v977 = int32(18739648)
	goto L268
L265:
	;
	v1017 = v963
	goto L2
L267:
	;
	goto L265
L268:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v989 = int32(1)
	v993 = v988 & int32(2147483647)
	if v993 != v989 {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	if v1000 != 0 {
		goto L277
	} else {
		goto L278
	}
L270:
	;
	v996 = v988 - v989
	goto L272
L271:
	;
	v996 = int32(0)
	goto L272
L272:
	;
	if v993 != int32(2147483647) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v1000 = v996
	goto L275
L274:
	;
	v1000 = int32(0)
	goto L275
L275:
	;
	v1002 = base.AtomicRmwCmpxchg32(m, v977, int32(0), v988, v1000)
	if v1002 != v988 {
		goto L268
	} else {
		goto L276
	}
L276:
	;
	goto L269
L277:
	;
	goto L267
L278:
	;
	v1004 = int32(0)
	if base.B2i32(v987 == v1004)&base.B2i32(v1004 <= v988) != 0 {
		goto L277
	} else {
		goto L279
	}
L279:
	;
	F___wasilibc_futex_wake_wasix(m, v977, v993)
	mBase = m.M
	goto L277
L280:
	;
	F__ZN10dict_stats5closeEv(m, v19+int32(1160))
	mBase = m.M
	v1034 = m.ExcPending
	if v1034 != 0 {
		goto L251
	} else {
		goto L281
	}
L281:
	;
	v1039 = v1017
	goto L1
}
func F__ZL15innodb_trx_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18741184)
	return int32(0)
}
func F__ZL15make_old_formatP3THDP15st_schema_table(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v127 int64
	_ = v127
	var v133 int64
	_ = v133
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if v13 == v3 {
		v191 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v191
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
	v23 = v12 + int32(56)
	goto L3
L3:
	;
	v30 = v23 - int32(28)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v31 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v191 = int32(1)
	goto L1
L5:
	;
	goto L4
L6:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(40))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v34
	goto L9
L7:
	;
	goto L8
L8:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v181 != 0 {
		v23 = v23 + int32(40)
		goto L3
	} else {
		goto L32
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v38 = F_alloc_root(m, v36, int32(176))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v38 == int32(0) {
		goto L5
	} else {
		goto L15
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v50 = int32(16784344)
	v53 = v10 + int32(8)
	v55 = int32(0)
	v56, v56__h = 0x0, 0x0
	v57 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v57
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 1))) = uint8(v55)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))) = uint16(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v55
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v57
	base.Simd_p_v128_store(m, v38, int32(32), v56, v56__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 2))) = uint16(v55)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 8))) = int64(-72057594037927932)
	v80 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 1))) = uint8(v80)
	if v66&int32(4096) != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(24))), 0, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v38, l0, v162, v165, int32(18483136))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L13
	} else {
		goto L26
	}
L17:
	;
	v86 = int32(223)
	goto L19
L18:
	;
	v86 = int32(255)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v86
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 8))) = v89
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 8))) = v89
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v38
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 2320, 4)))
	if v96 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v108 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16259232)
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 2))))
	v114 = v112 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 2))) = uint16(v114)
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 8))) = v116
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 8))) = v118
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 4))) = v17 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 8))) = v120
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 8))) = v123
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 120, 8))) = v125
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 8))) = v127
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16263796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 8))) = v133
	base.Simd_p_v128_store(m, v38, int32(152), v56, v56__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 1))) = uint8(v108)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = int32(2)
	if v146 == v108 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 560, 4)))
	v100 = int32(1)
	if base.Ui32(v100) < base.Ui32(v99-v100) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 512, 4))) = v104 + int32(1)
	goto L20
L23:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
	v160 = v158 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))) = uint16(v160)
	goto L16
L24:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 560, 4)))
	if v151 == int32(1) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 528, 4))) = v154 + int32(1)
	goto L23
L26:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2320, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 560, 4)))
	if v173 == int32(12) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v176 = v169 + int32(1608)
	goto L29
L28:
	;
	v176 = v172
	goto L29
L29:
	;
	v177 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v176, l0, v38)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	if v177 != 0 {
		goto L5
	} else {
		goto L31
	}
L31:
	;
	goto L8
L32:
	;
	v191 = v3
	goto L1
}
func F__ZL15remove_sj_condsP3THDPP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L10
	}
L4:
	;
	return int32(0)
L5:
	;
	if v14 != int32(1) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 872, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v22 != int32(1) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 440, 4)))
	if v26 == int32(-1) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
	return v29
L10:
	;
	if v36 != int32(11) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 132, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v42 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v50 = v41
	v51 = v42
	v52 = v41 + int32(4)
	goto L13
L13:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 112, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L4
	} else {
		goto L16
	}
L14:
	;
	goto L1
L15:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v101 != 0 {
		v50 = v98
		v51 = v101
		v52 = v98 + int32(4)
		goto L13
	} else {
		goto L29
	}
L16:
	;
	if v58 != int32(1) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 872, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if v64 != int32(1) {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 440, 4)))
	if v68 == int32(-1) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L21
L21:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v73 = F_alloc_root(m, v71, int32(96))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v73 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	return int32(1)
L27:
	;
	goto L28
L28:
	;
	v85 = F__ZN4ItemC2EP3THD(m, v73, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v85
	goto L15
L29:
	;
	goto L14
}
