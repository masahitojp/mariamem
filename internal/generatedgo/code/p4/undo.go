package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_UNDO_LOGREC_UNDO_ROW_DELETE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v273 int32
	_ = v273
	var v274 int64
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v626 int32
	_ = v626
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v723 int64
	_ = v723
	var v728 int32
	_ = v728
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v776 int32
	_ = v776
	var v781 int32
	_ = v781
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v813 int64
	_ = v813
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v867 int64
	_ = v867
	var v868 int64
	_ = v868
	var v872 int64
	_ = v872
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	v3 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v29 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		v33 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 4))))
		v36 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 1))))
		v39 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
		v43 = v33 | (v36<<(uint(int64(48))%64) | v39<<(uint(int64(32))%64))
		if v29 != 0 {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 336, 4)))
			if v45&int32(2) == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 336, 4))) = v45 | int32(393)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
				if base.Ui32(v73) < base.Ui32(v71) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v71
					v77 = int32(27396528)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v81 = F_my_realloc(m, v79, v71, int32(80))
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v81
						v86 = v81
						if v86 != 0 {
							v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v90 = l0 + int32(16)
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
							v92 = F_translog_read_record(m, v87, int32(0), v91, v86)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
								if v92 == v94 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = l1
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
									v109 = v107 + int32(9)
									v110 = m.G0
									v112 = v110 - int32(160)
									m.G0 = v112
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
									base.MemoryCopy(m, v112+int32(32), v29+int32(96), int32(128))
									v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 2))))
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
									if v124 != 0 {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 10, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 4))) = int32(0) - v126
										v133 = v107 + int32(23)
									} else {
										v133 = v107 + int32(19)
									}
									v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(13))), 0, 1))))
									v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))))
									v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 6, 2))))
									v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 5, 1))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 140, 8))) = int64(0)
									v140, v140__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v112, int32(108), v140, v140__h)
									v145 = v133 + v123*int32(7)
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 912, 4)))
									v147 = v145 + v146
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 88, 4))) = v147
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 904, 4)))
									v150 = v147 + v149
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 872, 4)))
									if v151 != 0 {
										v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 140, 4))) = v152
										v155 = v150 + int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 92, 4))) = v155
										v158 = v155 + v152
										v159 = v152
									} else {
										v158 = v150
										v159 = v3
									}
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 900, 4)))
									if v160 == int32(0) {
										v191 = v158
										v192 = v3
									} else {
										v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
										if base.Ui32(v165) <= base.Ui32(int32(250)) {
											v188 = v165
											v189 = v158 + int32(1)
										} else {
											switch v165 - int32(251) {
											case 0:
												v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 1))))
												v188 = v170
												v189 = v158 + int32(2)
											case 1:
												v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 2))))
												v188 = v173
												v189 = v158 + int32(3)
											case 2:
												v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 2))))
												v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(3))), 0, 1))))
												v188 = v176 | v179<<(uint(int32(16))%32)
												v189 = v158 + int32(4)
											default:
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 4)))
												v188 = v185
												v189 = v158 + int32(5)
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 120, 4))) = v188
										v191 = v189
										v192 = v188
									}
									v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 100, 4)))
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 96, 4)))
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 836, 4)))
									v197 = F_my_malloc(m, v195, int32(16))
									mBase = m.M
									v198 = m.ExcPending
									if v198 != 0 {
										return int32(0)
									} else {
										if v197 == int32(0) {
											v838 = int32(1)
											m.G0 = v112 + int32(160)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
											v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
											v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
											v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
											v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
											F_tprint(m, v875, int32(8950788), v27)
											mBase = m.M
											v878 = m.ExcPending
											if v878 != 0 {
												return int32(0)
											} else {
												v879 = v838
												m.G0 = v27 + int32(16)
												return v879
											}
										} else {
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 912, 4)))
											if v202 != 0 {
												base.MemoryCopy(m, v197, v145, v202)
											} else {
											}
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1132, 4)))
											v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 864, 4)))
											if v207 != 0 {
												v211 = v206
												v214 = v191
												for {
													v236 = v211 + int32(8)
													v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))))
													if v237 != 0 {
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(4))), 0, 4)))
														base.MemoryCopy(m, v197+v240, v214, v237)
													} else {
													}
													v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))))
													v244 = v214 + v243
													v246 = v211 + int32(40)
													if base.Ui32(v246) < base.Ui32(v206+v207*int32(40)) {
														v211 = v246
														v214 = v244
														continue
													} else {
														break
													}
													break
												}
												v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1132, 4)))
												v249 = v246
												v252 = v244
												v273 = v248
											} else {
												v249 = v206
												v252 = v191
												v273 = v206
											}
											v274 = v134<<(uint(int64(32))%64) | v135
											v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 860, 4)))
											v279 = v273 + v276*int32(40)
											if base.Ui32(v249) < base.Ui32(v279) {
												v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 92, 4)))
												v282 = v249
												v285 = v252
												v288 = v281
												v293 = v194
												v296 = v193
												for {
													v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(18))), 0, 1))))
													v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(14))), 0, 2))))
													v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v311)), 0, 1))))
													if v308&v313 == int32(0) {
														v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(19))), 0, 1))))
														if v319 == int32(0) {
															v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
															switch v361 {
															case 0, 2, 3, 7, 9:
																v363 = v282 + int32(8)
																v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4))) = v364 + v365
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v364
																v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																if v369 != 0 {
																	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																	base.MemoryCopy(m, v197+v372, v285, v369)
																} else {
																}
																v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																v471 = v285 + v375
																v473 = v288
																v475 = v296
															case 1:
																v378 = v282 + int32(8)
																v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
																if base.Ui32(v379) <= base.Ui32(int32(255)) {
																	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																	v388 = v382
																	v389 = v288 + int32(1)
																} else {
																	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v388 = v385
																	v389 = v288 + int32(2)
																}
																v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4))) = v390 + v388
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v388
																v395 = v282 + int32(4)
																if v388 != 0 {
																	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																	base.MemoryCopy(m, v197+v396, v285, v388)
																} else {
																}
																v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
																if v399 == int32(0) {
																} else {
																	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
																	v403 = v402 - v388
																	if v403 == int32(0) {
																	} else {
																		v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																		base.MemoryFill(m, v197+v406+v388, int32(32), v403)
																	}
																}
																v471 = v388 + v285
																v473 = v389
																v475 = v296
															case 4:
																v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																v440 = v197 + v439
																v441 = int32(8)
																v443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+v441)), 0, 2))))
																v445 = v443 - v441
																switch v445 - int32(1) {
																case 0:
																	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																	v461 = v449
																case 1:
																	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v461 = v450
																case 2:
																	v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(2))), 0, 1))))
																	v461 = v451 | v454<<(uint(int32(16))%32)
																case 3:
																	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
																	v459 = v458
																	v461 = v459
																default:
																	v459 = int32(0)
																	v461 = v459
																}
																if v445 != 0 {
																	base.MemoryCopy(m, v440, v288, v445)
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v440)), 0, 4))) = v285
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v461
																v471 = v285 + v461
																v473 = v445 + v288
																v475 = v296 + int32(4)
															default:
																v471 = v285
																v473 = v288
																v475 = v296
															case 8:
																v414 = v282 + int32(12)
																v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
																v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																v419 = v197 + v418
																v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v420)
																if v415 != int32(1) {
																	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 1, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 1, 1))) = uint8(v424)
																	v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v427 = v426
																} else {
																	v427 = v420
																}
																v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
																v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4))) = v429 + v427
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v427
																if v427 != 0 {
																	base.MemoryCopy(m, v428+v419, v285, v427)
																} else {
																}
																v471 = v427 + v285
																v473 = v428 + v288
																v475 = v296
															}
														} else {
															v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 88, 4)))
															v325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(16))), 0, 2))))
															v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v325)), 0, 1))))
															if v327&v319 == int32(0) {
																v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
																switch v361 {
																case 0, 2, 3, 7, 9:
																	v363 = v282 + int32(8)
																	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4))) = v364 + v365
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v364
																	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																	if v369 != 0 {
																		v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																		base.MemoryCopy(m, v197+v372, v285, v369)
																	} else {
																	}
																	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																	v471 = v285 + v375
																	v473 = v288
																	v475 = v296
																case 1:
																	v378 = v282 + int32(8)
																	v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
																	if base.Ui32(v379) <= base.Ui32(int32(255)) {
																		v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																		v388 = v382
																		v389 = v288 + int32(1)
																	} else {
																		v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																		v388 = v385
																		v389 = v288 + int32(2)
																	}
																	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4))) = v390 + v388
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v388
																	v395 = v282 + int32(4)
																	if v388 != 0 {
																		v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																		base.MemoryCopy(m, v197+v396, v285, v388)
																	} else {
																	}
																	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
																	if v399 == int32(0) {
																	} else {
																		v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
																		v403 = v402 - v388
																		if v403 == int32(0) {
																		} else {
																			v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																			base.MemoryFill(m, v197+v406+v388, int32(32), v403)
																		}
																	}
																	v471 = v388 + v285
																	v473 = v389
																	v475 = v296
																case 4:
																	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																	v440 = v197 + v439
																	v441 = int32(8)
																	v443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+v441)), 0, 2))))
																	v445 = v443 - v441
																	switch v445 - int32(1) {
																	case 0:
																		v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																		v461 = v449
																	case 1:
																		v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																		v461 = v450
																	case 2:
																		v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																		v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(2))), 0, 1))))
																		v461 = v451 | v454<<(uint(int32(16))%32)
																	case 3:
																		v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
																		v459 = v458
																		v461 = v459
																	default:
																		v459 = int32(0)
																		v461 = v459
																	}
																	if v445 != 0 {
																		base.MemoryCopy(m, v440, v288, v445)
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v440)), 0, 4))) = v285
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v461
																	v471 = v285 + v461
																	v473 = v445 + v288
																	v475 = v296 + int32(4)
																default:
																	v471 = v285
																	v473 = v288
																	v475 = v296
																case 8:
																	v414 = v282 + int32(12)
																	v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
																	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																	v419 = v197 + v418
																	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v420)
																	if v415 != int32(1) {
																		v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 1, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 1, 1))) = uint8(v424)
																		v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																		v427 = v426
																	} else {
																		v427 = v420
																	}
																	v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
																	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4))) = v429 + v427
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v427
																	if v427 != 0 {
																		base.MemoryCopy(m, v428+v419, v285, v427)
																	} else {
																	}
																	v471 = v427 + v285
																	v473 = v428 + v288
																	v475 = v296
																}
															} else {
																v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
																v334 = base.B2i32(v332 == int32(4))
																if v332 == int32(4) {
																	v335 = v296
																} else {
																	v335 = v293
																}
																v336 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v336
																if v332 == int32(4) {
																	v340 = int32(4)
																} else {
																	v340 = v336
																}
																v341 = v296 + v340
																v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
																if v342 == int32(0) {
																	v471 = v285
																	v473 = v288
																	v475 = v341
																} else {
																	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(12))), 0, 2))))
																	if v347 == int32(0) {
																		v471 = v285
																		v473 = v288
																		v475 = v341
																	} else {
																		v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																		v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
																		if v356 == int32(1) {
																			v359 = int32(32)
																		} else {
																			v359 = int32(0)
																		}
																		base.MemoryFill(m, v197+v352, v359, v347)
																		v471 = v285
																		v473 = v288
																		v475 = v341
																	}
																}
															}
														}
													} else {
														v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
														v334 = base.B2i32(v332 == int32(4))
														if v332 == int32(4) {
															v335 = v296
														} else {
															v335 = v293
														}
														v336 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v336
														if v332 == int32(4) {
															v340 = int32(4)
														} else {
															v340 = v336
														}
														v341 = v296 + v340
														v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
														if v342 == int32(0) {
															v471 = v285
															v473 = v288
															v475 = v341
														} else {
															v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(12))), 0, 2))))
															if v347 == int32(0) {
																v471 = v285
																v473 = v288
																v475 = v341
															} else {
																v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
																if v356 == int32(1) {
																	v359 = int32(32)
																} else {
																	v359 = int32(0)
																}
																base.MemoryFill(m, v197+v352, v359, v347)
																v471 = v285
																v473 = v288
																v475 = v341
															}
														}
													}
													v480 = v282 + int32(40)
													if base.Ui32(v480) < base.Ui32(v279) {
														v282 = v480
														v285 = v471
														v288 = v473
														v293 = v293 + int32(4)
														v296 = v475
														continue
													} else {
														break
													}
													break
												}
												v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 120, 4)))
												v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
												v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
												v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 140, 4)))
												v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4)))
												v493 = v482
												v494 = v483
												v497 = v485
												v504 = v484
												v512 = v486
											} else {
												v493 = v192
												v494 = int32(0)
												v497 = v159
												v504 = v3
												v512 = int32(0)
											}
											v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 868, 4)))
											v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1016, 4)))
											if base.Ui32(v497) < base.Ui32(int32(255)) {
												v522 = int32(1)
											} else {
												v522 = int32(3)
											}
											v525 = v512 + (v513 + v514 + v497 + v504 + v522 + v494)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 132, 4))) = v525
											v527 = v525 + v493
											v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 852, 4)))
											if base.Ui32(v528) < base.Ui32(v527) {
												v530 = v527
											} else {
												v530 = v528
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 124, 4))) = v530
											v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1543, 1))))
											if v538 != 0 {
												v540 = v537 + int32(1920)
												v541 = F___pthread_mutex_lock(m, v540)
												mBase = m.M
												v589 = int32(1)
												v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4))) = v590 + v589
												v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1864, 4)))
												if v594 != 0 {
													for {
														v603 = F_pthread_cond_wait(m, v537+int32(1948), v540)
														mBase = m.M
														v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1864, 4)))
														if v604 != 0 {
															continue
														} else {
															break
														}
														break
													}
													v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4)))
													v614 = v605 - int32(1)
												} else {
													v614 = v590
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4))) = v614
												v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1872, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1872, 4))) = v616 + int32(1)
												v626 = F___pthread_mutex_unlock(m, v540)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v589
											} else {
											}
											v636 = F_extent_to_bitmap_blocks(m, v29, v112+int32(32), v274, v123, v133)
											mBase = m.M
											v637 = m.ExcPending
											if v637 != 0 {
												return int32(0)
											} else {
												if v636 != 0 {
													F__ma_mark_file_crashed(m, v114)
													mBase = m.M
													v685 = m.ExcPending
													if v685 != 0 {
														return int32(0)
													} else {
														v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4)))
														if v686 != 0 {
															v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
															v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1543, 1))))
															if v693 != 0 {
																v695 = v692 + int32(1920)
																v696 = F___pthread_mutex_lock(m, v695)
																mBase = m.M
																v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4)))
																v701 = v699 - int32(1)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4))) = v701
																if v701 != 0 {
																	v776 = int32(0)
																} else {
																	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4)))
																	if v704 != 0 {
																		v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2052, 4)))
																		v709 = v704 << (uint(int32(4)) % 32)
																		for {
																			v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1196, 4)))
																			v715 = v709 + v705
																			v716 = int32(16)
																			v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-v716)), 0, 4)))
																			v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-int32(12))), 0, 4)))
																			v723 = int64(0)
																			F_pagecache_unlock_by_link(m, v714, v718, v721, int32(3), v723, v723, int32(0))
																			mBase = m.M
																			v728 = v709 - v716
																			if v728 != 0 {
																				v709 = v728
																				continue
																			} else {
																				break
																			}
																			break
																		}
																	} else {
																	}
																	v735 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4))) = v735
																	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1876, 4)))
																	if v738 == v735 {
																		v776 = v735
																	} else {
																		v743 = F_pthread_cond_broadcast(m, v692+int32(1948))
																		mBase = m.M
																		v776 = v735
																	}
																}
																v781 = F___pthread_mutex_unlock(m, v695)
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v776
															} else {
															}
														} else {
														}
														v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4)))
														if v793 != 0 {
															v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
															v799 = v793 << (uint(int32(4)) % 32)
															for {
																v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1196, 4)))
																v804 = v799 + v794
																v805 = int32(16)
																v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-v805)), 0, 4)))
																v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(12))), 0, 4)))
																v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
																v813 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 80, 8)))
																v816 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(4))), 0, 1))))
																F_pagecache_unlock_by_link(m, v803, v807, v810, int32(3), v813, int64(0), v816)
																mBase = m.M
																v819 = v799 - v805
																if v819 != 0 {
																	v799 = v819
																	continue
																} else {
																	break
																}
																break
															}
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4))) = int32(0)
														v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 80, 8))) = int64(0)
														v833 = int32(1)
														F_my_free(m, v197)
														mBase = m.M
														v837 = m.ExcPending
														if v837 != 0 {
															return int32(0)
														} else {
															v838 = v833
															m.G0 = v112 + int32(160)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
															v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
															v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
															*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
															*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
															v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
															*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
															v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
															F_tprint(m, v875, int32(8950788), v27)
															mBase = m.M
															v878 = m.ExcPending
															if v878 != 0 {
																return int32(0)
															} else {
																v879 = v838
																m.G0 = v27 + int32(16)
																return v879
															}
														}
													}
												} else {
													v640 = F__ma_bitmap_get_page_bits(m, v29, v114+int32(1824), v274)
													mBase = m.M
													v641 = m.ExcPending
													if v641 != 0 {
														return int32(0)
													} else {
														v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 21, 1))) = uint8(v640)
														v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 20, 1))))
														v646 = v644 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 20, 1))) = uint8(v646)
														v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 596, 4)))
														v652 = F_get_rowpos_in_head_or_tail_page(m, v29, v642, v648, v136, int32(1), v137, v112+int32(8))
														mBase = m.M
														v653 = m.ExcPending
														if v653 != 0 {
															return int32(0)
														} else {
															if v652 != 0 {
																F__ma_mark_file_crashed(m, v114)
																mBase = m.M
																v685 = m.ExcPending
																if v685 != 0 {
																	return int32(0)
																} else {
																	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4)))
																	if v686 != 0 {
																		v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																		v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1543, 1))))
																		if v693 != 0 {
																			v695 = v692 + int32(1920)
																			v696 = F___pthread_mutex_lock(m, v695)
																			mBase = m.M
																			v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4)))
																			v701 = v699 - int32(1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4))) = v701
																			if v701 != 0 {
																				v776 = int32(0)
																			} else {
																				v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4)))
																				if v704 != 0 {
																					v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2052, 4)))
																					v709 = v704 << (uint(int32(4)) % 32)
																					for {
																						v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1196, 4)))
																						v715 = v709 + v705
																						v716 = int32(16)
																						v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-v716)), 0, 4)))
																						v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-int32(12))), 0, 4)))
																						v723 = int64(0)
																						F_pagecache_unlock_by_link(m, v714, v718, v721, int32(3), v723, v723, int32(0))
																						mBase = m.M
																						v728 = v709 - v716
																						if v728 != 0 {
																							v709 = v728
																							continue
																						} else {
																							break
																						}
																						break
																					}
																				} else {
																				}
																				v735 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4))) = v735
																				v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1876, 4)))
																				if v738 == v735 {
																					v776 = v735
																				} else {
																					v743 = F_pthread_cond_broadcast(m, v692+int32(1948))
																					mBase = m.M
																					v776 = v735
																				}
																			}
																			v781 = F___pthread_mutex_unlock(m, v695)
																			mBase = m.M
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v776
																		} else {
																		}
																	} else {
																	}
																	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4)))
																	if v793 != 0 {
																		v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
																		v799 = v793 << (uint(int32(4)) % 32)
																		for {
																			v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																			v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1196, 4)))
																			v804 = v799 + v794
																			v805 = int32(16)
																			v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-v805)), 0, 4)))
																			v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(12))), 0, 4)))
																			v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
																			v813 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 80, 8)))
																			v816 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(4))), 0, 1))))
																			F_pagecache_unlock_by_link(m, v803, v807, v810, int32(3), v813, int64(0), v816)
																			mBase = m.M
																			v819 = v799 - v805
																			if v819 != 0 {
																				v799 = v819
																				continue
																			} else {
																				break
																			}
																			break
																		}
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4))) = int32(0)
																	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 80, 8))) = int64(0)
																	v833 = int32(1)
																	F_my_free(m, v197)
																	mBase = m.M
																	v837 = m.ExcPending
																	if v837 != 0 {
																		return int32(0)
																	} else {
																		v838 = v833
																		m.G0 = v112 + int32(160)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
																		v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
																		v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
																		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
																		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
																		v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
																		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
																		v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
																		F_tprint(m, v875, int32(8950788), v27)
																		mBase = m.M
																		v878 = m.ExcPending
																		if v878 != 0 {
																			return int32(0)
																		} else {
																			v879 = v838
																			m.G0 = v27 + int32(16)
																			return v879
																		}
																	}
																}
															} else {
																v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4)))
																v660 = (v123-v654)*int32(-7) + v136 - int32(7)
																v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 852, 4)))
																if base.Ui32(v661) < base.Ui32(v660) {
																	v663 = v660
																} else {
																	v663 = v661
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4))) = v663
																v665 = int32(0)
																v668 = v112 + int32(32)
																v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 21, 1))))
																v677 = F_write_block_record(m, v29, v665, v197, v668, v668, base.B2i32(v671 != v665), v112+int32(8), v43, v665)
																mBase = m.M
																v678 = m.ExcPending
																if v678 != 0 {
																	return int32(0)
																} else {
																	if v677 == int32(0) {
																		v833 = v665
																		F_my_free(m, v197)
																		mBase = m.M
																		v837 = m.ExcPending
																		if v837 != 0 {
																			return int32(0)
																		} else {
																			v838 = v833
																			m.G0 = v112 + int32(160)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
																			v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
																			v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
																			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
																			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
																			v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
																			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
																			v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
																			F_tprint(m, v875, int32(8950788), v27)
																			mBase = m.M
																			v878 = m.ExcPending
																			if v878 != 0 {
																				return int32(0)
																			} else {
																				v879 = v838
																				m.G0 = v27 + int32(16)
																				return v879
																			}
																		}
																	} else {
																		F__ma_mark_file_crashed(m, v114)
																		mBase = m.M
																		v685 = m.ExcPending
																		if v685 != 0 {
																			return int32(0)
																		} else {
																			v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4)))
																			if v686 != 0 {
																				v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																				v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1543, 1))))
																				if v693 != 0 {
																					v695 = v692 + int32(1920)
																					v696 = F___pthread_mutex_lock(m, v695)
																					mBase = m.M
																					v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4)))
																					v701 = v699 - int32(1)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4))) = v701
																					if v701 != 0 {
																						v776 = int32(0)
																					} else {
																						v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4)))
																						if v704 != 0 {
																							v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2052, 4)))
																							v709 = v704 << (uint(int32(4)) % 32)
																							for {
																								v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1196, 4)))
																								v715 = v709 + v705
																								v716 = int32(16)
																								v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-v716)), 0, 4)))
																								v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-int32(12))), 0, 4)))
																								v723 = int64(0)
																								F_pagecache_unlock_by_link(m, v714, v718, v721, int32(3), v723, v723, int32(0))
																								mBase = m.M
																								v728 = v709 - v716
																								if v728 != 0 {
																									v709 = v728
																									continue
																								} else {
																									break
																								}
																								break
																							}
																						} else {
																						}
																						v735 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4))) = v735
																						v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1876, 4)))
																						if v738 == v735 {
																							v776 = v735
																						} else {
																							v743 = F_pthread_cond_broadcast(m, v692+int32(1948))
																							mBase = m.M
																							v776 = v735
																						}
																					}
																					v781 = F___pthread_mutex_unlock(m, v695)
																					mBase = m.M
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v776
																				} else {
																				}
																			} else {
																			}
																			v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4)))
																			if v793 != 0 {
																				v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
																				v799 = v793 << (uint(int32(4)) % 32)
																				for {
																					v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																					v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1196, 4)))
																					v804 = v799 + v794
																					v805 = int32(16)
																					v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-v805)), 0, 4)))
																					v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(12))), 0, 4)))
																					v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
																					v813 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 80, 8)))
																					v816 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(4))), 0, 1))))
																					F_pagecache_unlock_by_link(m, v803, v807, v810, int32(3), v813, int64(0), v816)
																					mBase = m.M
																					v819 = v799 - v805
																					if v819 != 0 {
																						v799 = v819
																						continue
																					} else {
																						break
																					}
																					break
																				}
																			} else {
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4))) = int32(0)
																			v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 80, 8))) = int64(0)
																			v833 = int32(1)
																			F_my_free(m, v197)
																			mBase = m.M
																			v837 = m.ExcPending
																			if v837 != 0 {
																				return int32(0)
																			} else {
																				v838 = v833
																				m.G0 = v112 + int32(160)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
																				v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
																				v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
																				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
																				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
																				v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
																				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
																				v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
																				F_tprint(m, v875, int32(8950788), v27)
																				mBase = m.M
																				v878 = m.ExcPending
																				if v878 != 0 {
																					return int32(0)
																				} else {
																					v879 = v838
																					m.G0 = v27 + int32(16)
																					return v879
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
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_eprint(m, v98, int32(8661303), int32(0))
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										return int32(0)
									} else {
										v879 = int32(1)
										m.G0 = v27 + int32(16)
										return v879
									}
								}
							}
						} else {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
							F_eprint(m, v98, int32(8661303), int32(0))
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								v879 = int32(1)
								m.G0 = v27 + int32(16)
								return v879
							}
						}
					}
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v86 = v85
					if v86 != 0 {
						v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v90 = l0 + int32(16)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
						v92 = F_translog_read_record(m, v87, int32(0), v91, v86)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
							if v92 == v94 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = l1
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
								v109 = v107 + int32(9)
								v110 = m.G0
								v112 = v110 - int32(160)
								m.G0 = v112
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
								base.MemoryCopy(m, v112+int32(32), v29+int32(96), int32(128))
								v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 2))))
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
								if v124 != 0 {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 10, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 4))) = int32(0) - v126
									v133 = v107 + int32(23)
								} else {
									v133 = v107 + int32(19)
								}
								v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(13))), 0, 1))))
								v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))))
								v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 6, 2))))
								v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 5, 1))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 140, 8))) = int64(0)
								v140, v140__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v112, int32(108), v140, v140__h)
								v145 = v133 + v123*int32(7)
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 912, 4)))
								v147 = v145 + v146
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 88, 4))) = v147
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 904, 4)))
								v150 = v147 + v149
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 872, 4)))
								if v151 != 0 {
									v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 140, 4))) = v152
									v155 = v150 + int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 92, 4))) = v155
									v158 = v155 + v152
									v159 = v152
								} else {
									v158 = v150
									v159 = v3
								}
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 900, 4)))
								if v160 == int32(0) {
									v191 = v158
									v192 = v3
								} else {
									v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
									if base.Ui32(v165) <= base.Ui32(int32(250)) {
										v188 = v165
										v189 = v158 + int32(1)
									} else {
										switch v165 - int32(251) {
										case 0:
											v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 1))))
											v188 = v170
											v189 = v158 + int32(2)
										case 1:
											v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 2))))
											v188 = v173
											v189 = v158 + int32(3)
										case 2:
											v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 2))))
											v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(3))), 0, 1))))
											v188 = v176 | v179<<(uint(int32(16))%32)
											v189 = v158 + int32(4)
										default:
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 4)))
											v188 = v185
											v189 = v158 + int32(5)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 120, 4))) = v188
									v191 = v189
									v192 = v188
								}
								v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 100, 4)))
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 96, 4)))
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 836, 4)))
								v197 = F_my_malloc(m, v195, int32(16))
								mBase = m.M
								v198 = m.ExcPending
								if v198 != 0 {
									return int32(0)
								} else {
									if v197 == int32(0) {
										v838 = int32(1)
										m.G0 = v112 + int32(160)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
										v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
										v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
										v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
										v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
										F_tprint(m, v875, int32(8950788), v27)
										mBase = m.M
										v878 = m.ExcPending
										if v878 != 0 {
											return int32(0)
										} else {
											v879 = v838
											m.G0 = v27 + int32(16)
											return v879
										}
									} else {
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 912, 4)))
										if v202 != 0 {
											base.MemoryCopy(m, v197, v145, v202)
										} else {
										}
										v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1132, 4)))
										v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 864, 4)))
										if v207 != 0 {
											v211 = v206
											v214 = v191
											for {
												v236 = v211 + int32(8)
												v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))))
												if v237 != 0 {
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(4))), 0, 4)))
													base.MemoryCopy(m, v197+v240, v214, v237)
												} else {
												}
												v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))))
												v244 = v214 + v243
												v246 = v211 + int32(40)
												if base.Ui32(v246) < base.Ui32(v206+v207*int32(40)) {
													v211 = v246
													v214 = v244
													continue
												} else {
													break
												}
												break
											}
											v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1132, 4)))
											v249 = v246
											v252 = v244
											v273 = v248
										} else {
											v249 = v206
											v252 = v191
											v273 = v206
										}
										v274 = v134<<(uint(int64(32))%64) | v135
										v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 860, 4)))
										v279 = v273 + v276*int32(40)
										if base.Ui32(v249) < base.Ui32(v279) {
											v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 92, 4)))
											v282 = v249
											v285 = v252
											v288 = v281
											v293 = v194
											v296 = v193
											for {
												v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(18))), 0, 1))))
												v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(14))), 0, 2))))
												v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v311)), 0, 1))))
												if v308&v313 == int32(0) {
													v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(19))), 0, 1))))
													if v319 == int32(0) {
														v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
														switch v361 {
														case 0, 2, 3, 7, 9:
															v363 = v282 + int32(8)
															v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
															v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4))) = v364 + v365
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v364
															v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
															if v369 != 0 {
																v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																base.MemoryCopy(m, v197+v372, v285, v369)
															} else {
															}
															v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
															v471 = v285 + v375
															v473 = v288
															v475 = v296
														case 1:
															v378 = v282 + int32(8)
															v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
															if base.Ui32(v379) <= base.Ui32(int32(255)) {
																v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																v388 = v382
																v389 = v288 + int32(1)
															} else {
																v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																v388 = v385
																v389 = v288 + int32(2)
															}
															v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4))) = v390 + v388
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v388
															v395 = v282 + int32(4)
															if v388 != 0 {
																v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																base.MemoryCopy(m, v197+v396, v285, v388)
															} else {
															}
															v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
															if v399 == int32(0) {
															} else {
																v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
																v403 = v402 - v388
																if v403 == int32(0) {
																} else {
																	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																	base.MemoryFill(m, v197+v406+v388, int32(32), v403)
																}
															}
															v471 = v388 + v285
															v473 = v389
															v475 = v296
														case 4:
															v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
															v440 = v197 + v439
															v441 = int32(8)
															v443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+v441)), 0, 2))))
															v445 = v443 - v441
															switch v445 - int32(1) {
															case 0:
																v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																v461 = v449
															case 1:
																v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																v461 = v450
															case 2:
																v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(2))), 0, 1))))
																v461 = v451 | v454<<(uint(int32(16))%32)
															case 3:
																v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
																v459 = v458
																v461 = v459
															default:
																v459 = int32(0)
																v461 = v459
															}
															if v445 != 0 {
																base.MemoryCopy(m, v440, v288, v445)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v440)), 0, 4))) = v285
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v461
															v471 = v285 + v461
															v473 = v445 + v288
															v475 = v296 + int32(4)
														default:
															v471 = v285
															v473 = v288
															v475 = v296
														case 8:
															v414 = v282 + int32(12)
															v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
															v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
															v419 = v197 + v418
															v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v420)
															if v415 != int32(1) {
																v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 1, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 1, 1))) = uint8(v424)
																v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																v427 = v426
															} else {
																v427 = v420
															}
															v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
															v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4))) = v429 + v427
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v427
															if v427 != 0 {
																base.MemoryCopy(m, v428+v419, v285, v427)
															} else {
															}
															v471 = v427 + v285
															v473 = v428 + v288
															v475 = v296
														}
													} else {
														v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 88, 4)))
														v325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(16))), 0, 2))))
														v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v325)), 0, 1))))
														if v327&v319 == int32(0) {
															v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
															switch v361 {
															case 0, 2, 3, 7, 9:
																v363 = v282 + int32(8)
																v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4))) = v364 + v365
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v364
																v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																if v369 != 0 {
																	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																	base.MemoryCopy(m, v197+v372, v285, v369)
																} else {
																}
																v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
																v471 = v285 + v375
																v473 = v288
																v475 = v296
															case 1:
																v378 = v282 + int32(8)
																v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
																if base.Ui32(v379) <= base.Ui32(int32(255)) {
																	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																	v388 = v382
																	v389 = v288 + int32(1)
																} else {
																	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v388 = v385
																	v389 = v288 + int32(2)
																}
																v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4))) = v390 + v388
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v388
																v395 = v282 + int32(4)
																if v388 != 0 {
																	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																	base.MemoryCopy(m, v197+v396, v285, v388)
																} else {
																}
																v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
																if v399 == int32(0) {
																} else {
																	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
																	v403 = v402 - v388
																	if v403 == int32(0) {
																	} else {
																		v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
																		base.MemoryFill(m, v197+v406+v388, int32(32), v403)
																	}
																}
																v471 = v388 + v285
																v473 = v389
																v475 = v296
															case 4:
																v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																v440 = v197 + v439
																v441 = int32(8)
																v443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+v441)), 0, 2))))
																v445 = v443 - v441
																switch v445 - int32(1) {
																case 0:
																	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																	v461 = v449
																case 1:
																	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v461 = v450
																case 2:
																	v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(2))), 0, 1))))
																	v461 = v451 | v454<<(uint(int32(16))%32)
																case 3:
																	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
																	v459 = v458
																	v461 = v459
																default:
																	v459 = int32(0)
																	v461 = v459
																}
																if v445 != 0 {
																	base.MemoryCopy(m, v440, v288, v445)
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v440)), 0, 4))) = v285
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v461
																v471 = v285 + v461
																v473 = v445 + v288
																v475 = v296 + int32(4)
															default:
																v471 = v285
																v473 = v288
																v475 = v296
															case 8:
																v414 = v282 + int32(12)
																v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
																v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																v419 = v197 + v418
																v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v420)
																if v415 != int32(1) {
																	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 1, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 1, 1))) = uint8(v424)
																	v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
																	v427 = v426
																} else {
																	v427 = v420
																}
																v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
																v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4))) = v429 + v427
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v427
																if v427 != 0 {
																	base.MemoryCopy(m, v428+v419, v285, v427)
																} else {
																}
																v471 = v427 + v285
																v473 = v428 + v288
																v475 = v296
															}
														} else {
															v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
															v334 = base.B2i32(v332 == int32(4))
															if v332 == int32(4) {
																v335 = v296
															} else {
																v335 = v293
															}
															v336 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v336
															if v332 == int32(4) {
																v340 = int32(4)
															} else {
																v340 = v336
															}
															v341 = v296 + v340
															v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
															if v342 == int32(0) {
																v471 = v285
																v473 = v288
																v475 = v341
															} else {
																v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(12))), 0, 2))))
																if v347 == int32(0) {
																	v471 = v285
																	v473 = v288
																	v475 = v341
																} else {
																	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
																	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
																	if v356 == int32(1) {
																		v359 = int32(32)
																	} else {
																		v359 = int32(0)
																	}
																	base.MemoryFill(m, v197+v352, v359, v347)
																	v471 = v285
																	v473 = v288
																	v475 = v341
																}
															}
														}
													}
												} else {
													v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
													v334 = base.B2i32(v332 == int32(4))
													if v332 == int32(4) {
														v335 = v296
													} else {
														v335 = v293
													}
													v336 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v336
													if v332 == int32(4) {
														v340 = int32(4)
													} else {
														v340 = v336
													}
													v341 = v296 + v340
													v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
													if v342 == int32(0) {
														v471 = v285
														v473 = v288
														v475 = v341
													} else {
														v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(12))), 0, 2))))
														if v347 == int32(0) {
															v471 = v285
															v473 = v288
															v475 = v341
														} else {
															v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
															v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
															if v356 == int32(1) {
																v359 = int32(32)
															} else {
																v359 = int32(0)
															}
															base.MemoryFill(m, v197+v352, v359, v347)
															v471 = v285
															v473 = v288
															v475 = v341
														}
													}
												}
												v480 = v282 + int32(40)
												if base.Ui32(v480) < base.Ui32(v279) {
													v282 = v480
													v285 = v471
													v288 = v473
													v293 = v293 + int32(4)
													v296 = v475
													continue
												} else {
													break
												}
												break
											}
											v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 120, 4)))
											v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
											v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
											v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 140, 4)))
											v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4)))
											v493 = v482
											v494 = v483
											v497 = v485
											v504 = v484
											v512 = v486
										} else {
											v493 = v192
											v494 = int32(0)
											v497 = v159
											v504 = v3
											v512 = int32(0)
										}
										v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 868, 4)))
										v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1016, 4)))
										if base.Ui32(v497) < base.Ui32(int32(255)) {
											v522 = int32(1)
										} else {
											v522 = int32(3)
										}
										v525 = v512 + (v513 + v514 + v497 + v504 + v522 + v494)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 132, 4))) = v525
										v527 = v525 + v493
										v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 852, 4)))
										if base.Ui32(v528) < base.Ui32(v527) {
											v530 = v527
										} else {
											v530 = v528
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 124, 4))) = v530
										v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1543, 1))))
										if v538 != 0 {
											v540 = v537 + int32(1920)
											v541 = F___pthread_mutex_lock(m, v540)
											mBase = m.M
											v589 = int32(1)
											v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4))) = v590 + v589
											v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1864, 4)))
											if v594 != 0 {
												for {
													v603 = F_pthread_cond_wait(m, v537+int32(1948), v540)
													mBase = m.M
													v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1864, 4)))
													if v604 != 0 {
														continue
													} else {
														break
													}
													break
												}
												v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4)))
												v614 = v605 - int32(1)
											} else {
												v614 = v590
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1868, 4))) = v614
											v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1872, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1872, 4))) = v616 + int32(1)
											v626 = F___pthread_mutex_unlock(m, v540)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v589
										} else {
										}
										v636 = F_extent_to_bitmap_blocks(m, v29, v112+int32(32), v274, v123, v133)
										mBase = m.M
										v637 = m.ExcPending
										if v637 != 0 {
											return int32(0)
										} else {
											if v636 != 0 {
												F__ma_mark_file_crashed(m, v114)
												mBase = m.M
												v685 = m.ExcPending
												if v685 != 0 {
													return int32(0)
												} else {
													v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4)))
													if v686 != 0 {
														v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
														v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1543, 1))))
														if v693 != 0 {
															v695 = v692 + int32(1920)
															v696 = F___pthread_mutex_lock(m, v695)
															mBase = m.M
															v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4)))
															v701 = v699 - int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4))) = v701
															if v701 != 0 {
																v776 = int32(0)
															} else {
																v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4)))
																if v704 != 0 {
																	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2052, 4)))
																	v709 = v704 << (uint(int32(4)) % 32)
																	for {
																		v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1196, 4)))
																		v715 = v709 + v705
																		v716 = int32(16)
																		v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-v716)), 0, 4)))
																		v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-int32(12))), 0, 4)))
																		v723 = int64(0)
																		F_pagecache_unlock_by_link(m, v714, v718, v721, int32(3), v723, v723, int32(0))
																		mBase = m.M
																		v728 = v709 - v716
																		if v728 != 0 {
																			v709 = v728
																			continue
																		} else {
																			break
																		}
																		break
																	}
																} else {
																}
																v735 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4))) = v735
																v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1876, 4)))
																if v738 == v735 {
																	v776 = v735
																} else {
																	v743 = F_pthread_cond_broadcast(m, v692+int32(1948))
																	mBase = m.M
																	v776 = v735
																}
															}
															v781 = F___pthread_mutex_unlock(m, v695)
															mBase = m.M
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v776
														} else {
														}
													} else {
													}
													v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4)))
													if v793 != 0 {
														v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
														v799 = v793 << (uint(int32(4)) % 32)
														for {
															v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
															v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1196, 4)))
															v804 = v799 + v794
															v805 = int32(16)
															v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-v805)), 0, 4)))
															v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(12))), 0, 4)))
															v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
															v813 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 80, 8)))
															v816 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v803, v807, v810, int32(3), v813, int64(0), v816)
															mBase = m.M
															v819 = v799 - v805
															if v819 != 0 {
																v799 = v819
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4))) = int32(0)
													v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 80, 8))) = int64(0)
													v833 = int32(1)
													F_my_free(m, v197)
													mBase = m.M
													v837 = m.ExcPending
													if v837 != 0 {
														return int32(0)
													} else {
														v838 = v833
														m.G0 = v112 + int32(160)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
														v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
														v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
														v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
														v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
														F_tprint(m, v875, int32(8950788), v27)
														mBase = m.M
														v878 = m.ExcPending
														if v878 != 0 {
															return int32(0)
														} else {
															v879 = v838
															m.G0 = v27 + int32(16)
															return v879
														}
													}
												}
											} else {
												v640 = F__ma_bitmap_get_page_bits(m, v29, v114+int32(1824), v274)
												mBase = m.M
												v641 = m.ExcPending
												if v641 != 0 {
													return int32(0)
												} else {
													v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 21, 1))) = uint8(v640)
													v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 20, 1))))
													v646 = v644 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 20, 1))) = uint8(v646)
													v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 596, 4)))
													v652 = F_get_rowpos_in_head_or_tail_page(m, v29, v642, v648, v136, int32(1), v137, v112+int32(8))
													mBase = m.M
													v653 = m.ExcPending
													if v653 != 0 {
														return int32(0)
													} else {
														if v652 != 0 {
															F__ma_mark_file_crashed(m, v114)
															mBase = m.M
															v685 = m.ExcPending
															if v685 != 0 {
																return int32(0)
															} else {
																v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4)))
																if v686 != 0 {
																	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1543, 1))))
																	if v693 != 0 {
																		v695 = v692 + int32(1920)
																		v696 = F___pthread_mutex_lock(m, v695)
																		mBase = m.M
																		v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4)))
																		v701 = v699 - int32(1)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4))) = v701
																		if v701 != 0 {
																			v776 = int32(0)
																		} else {
																			v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4)))
																			if v704 != 0 {
																				v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2052, 4)))
																				v709 = v704 << (uint(int32(4)) % 32)
																				for {
																					v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1196, 4)))
																					v715 = v709 + v705
																					v716 = int32(16)
																					v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-v716)), 0, 4)))
																					v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-int32(12))), 0, 4)))
																					v723 = int64(0)
																					F_pagecache_unlock_by_link(m, v714, v718, v721, int32(3), v723, v723, int32(0))
																					mBase = m.M
																					v728 = v709 - v716
																					if v728 != 0 {
																						v709 = v728
																						continue
																					} else {
																						break
																					}
																					break
																				}
																			} else {
																			}
																			v735 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4))) = v735
																			v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1876, 4)))
																			if v738 == v735 {
																				v776 = v735
																			} else {
																				v743 = F_pthread_cond_broadcast(m, v692+int32(1948))
																				mBase = m.M
																				v776 = v735
																			}
																		}
																		v781 = F___pthread_mutex_unlock(m, v695)
																		mBase = m.M
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v776
																	} else {
																	}
																} else {
																}
																v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4)))
																if v793 != 0 {
																	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
																	v799 = v793 << (uint(int32(4)) % 32)
																	for {
																		v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																		v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1196, 4)))
																		v804 = v799 + v794
																		v805 = int32(16)
																		v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-v805)), 0, 4)))
																		v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(12))), 0, 4)))
																		v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
																		v813 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 80, 8)))
																		v816 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(4))), 0, 1))))
																		F_pagecache_unlock_by_link(m, v803, v807, v810, int32(3), v813, int64(0), v816)
																		mBase = m.M
																		v819 = v799 - v805
																		if v819 != 0 {
																			v799 = v819
																			continue
																		} else {
																			break
																		}
																		break
																	}
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4))) = int32(0)
																v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 80, 8))) = int64(0)
																v833 = int32(1)
																F_my_free(m, v197)
																mBase = m.M
																v837 = m.ExcPending
																if v837 != 0 {
																	return int32(0)
																} else {
																	v838 = v833
																	m.G0 = v112 + int32(160)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
																	v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
																	v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
																	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
																	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
																	v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
																	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
																	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
																	F_tprint(m, v875, int32(8950788), v27)
																	mBase = m.M
																	v878 = m.ExcPending
																	if v878 != 0 {
																		return int32(0)
																	} else {
																		v879 = v838
																		m.G0 = v27 + int32(16)
																		return v879
																	}
																}
															}
														} else {
															v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4)))
															v660 = (v123-v654)*int32(-7) + v136 - int32(7)
															v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 852, 4)))
															if base.Ui32(v661) < base.Ui32(v660) {
																v663 = v660
															} else {
																v663 = v661
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4))) = v663
															v665 = int32(0)
															v668 = v112 + int32(32)
															v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 21, 1))))
															v677 = F_write_block_record(m, v29, v665, v197, v668, v668, base.B2i32(v671 != v665), v112+int32(8), v43, v665)
															mBase = m.M
															v678 = m.ExcPending
															if v678 != 0 {
																return int32(0)
															} else {
																if v677 == int32(0) {
																	v833 = v665
																	F_my_free(m, v197)
																	mBase = m.M
																	v837 = m.ExcPending
																	if v837 != 0 {
																		return int32(0)
																	} else {
																		v838 = v833
																		m.G0 = v112 + int32(160)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
																		v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
																		v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
																		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
																		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
																		v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
																		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
																		v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
																		F_tprint(m, v875, int32(8950788), v27)
																		mBase = m.M
																		v878 = m.ExcPending
																		if v878 != 0 {
																			return int32(0)
																		} else {
																			v879 = v838
																			m.G0 = v27 + int32(16)
																			return v879
																		}
																	}
																} else {
																	F__ma_mark_file_crashed(m, v114)
																	mBase = m.M
																	v685 = m.ExcPending
																	if v685 != 0 {
																		return int32(0)
																	} else {
																		v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4)))
																		if v686 != 0 {
																			v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																			v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1543, 1))))
																			if v693 != 0 {
																				v695 = v692 + int32(1920)
																				v696 = F___pthread_mutex_lock(m, v695)
																				mBase = m.M
																				v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4)))
																				v701 = v699 - int32(1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1872, 4))) = v701
																				if v701 != 0 {
																					v776 = int32(0)
																				} else {
																					v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4)))
																					if v704 != 0 {
																						v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2052, 4)))
																						v709 = v704 << (uint(int32(4)) % 32)
																						for {
																							v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1196, 4)))
																							v715 = v709 + v705
																							v716 = int32(16)
																							v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-v716)), 0, 4)))
																							v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715-int32(12))), 0, 4)))
																							v723 = int64(0)
																							F_pagecache_unlock_by_link(m, v714, v718, v721, int32(3), v723, v723, int32(0))
																							mBase = m.M
																							v728 = v709 - v716
																							if v728 != 0 {
																								v709 = v728
																								continue
																							} else {
																								break
																							}
																							break
																						}
																					} else {
																					}
																					v735 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 2056, 4))) = v735
																					v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1876, 4)))
																					if v738 == v735 {
																						v776 = v735
																					} else {
																						v743 = F_pthread_cond_broadcast(m, v692+int32(1948))
																						mBase = m.M
																						v776 = v735
																					}
																				}
																				v781 = F___pthread_mutex_unlock(m, v695)
																				mBase = m.M
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v776
																			} else {
																			}
																		} else {
																		}
																		v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4)))
																		if v793 != 0 {
																			v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
																			v799 = v793 << (uint(int32(4)) % 32)
																			for {
																				v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
																				v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1196, 4)))
																				v804 = v799 + v794
																				v805 = int32(16)
																				v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-v805)), 0, 4)))
																				v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(12))), 0, 4)))
																				v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
																				v813 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 80, 8)))
																				v816 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804-int32(4))), 0, 1))))
																				F_pagecache_unlock_by_link(m, v803, v807, v810, int32(3), v813, int64(0), v816)
																				mBase = m.M
																				v819 = v799 - v805
																				if v819 != 0 {
																					v799 = v819
																					continue
																				} else {
																					break
																				}
																				break
																			}
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4))) = int32(0)
																		v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 80, 8))) = int64(0)
																		v833 = int32(1)
																		F_my_free(m, v197)
																		mBase = m.M
																		v837 = m.ExcPending
																		if v837 != 0 {
																			return int32(0)
																		} else {
																			v838 = v833
																			m.G0 = v112 + int32(160)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
																			v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
																			v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8)))
																			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v868)
																			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = uint32(v867)
																			v872 = int64(base.Ui64(v867) >> (uint(int64(32)) % 64))
																			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v872)
																			v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
																			F_tprint(m, v875, int32(8950788), v27)
																			mBase = m.M
																			v878 = m.ExcPending
																			if v878 != 0 {
																				return int32(0)
																			} else {
																				v879 = v838
																				m.G0 = v27 + int32(16)
																				return v879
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
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v98, int32(8661303), int32(0))
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									v879 = int32(1)
									m.G0 = v27 + int32(16)
									return v879
								}
							}
						}
					} else {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v98, int32(8661303), int32(0))
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							v879 = int32(1)
							m.G0 = v27 + int32(16)
							return v879
						}
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v43
				if v43 == int64(0) {
					v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v55 << (uint(int64(56)) % 64)
				} else {
				}
				v60 = int32(27396504)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4))) = v62 + int32(1)
				v879 = int32(0)
				m.G0 = v27 + int32(16)
				return v879
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v43
			if v43 == int64(0) {
				v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v55 << (uint(int64(56)) % 64)
			} else {
			}
			v60 = int32(27396504)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4))) = v62 + int32(1)
			v879 = int32(0)
			m.G0 = v27 + int32(16)
			return v879
		}
	}
}
func F_undo(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	for {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = int32(0)
		v8 = base.AtomicRmwCmpxchg32(m, l0, v6, v5, v6)
		if v5 != v8 {
			continue
		} else {
			break
		}
		break
	}
	if v5 == int32(3) {
		F___wasilibc_futex_wake_wasix(m, l0, int32(2147483647))
		mBase = m.M
	} else {
	}
	return
}
