package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_finish_page(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v202 int32
	_ = v202
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1048592, 8)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(4294967295)) < base.Ui64(v14^v15) {
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
		if v19 != 0 {
		} else {
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v22)
			if v20 != int32(8192) {
				v27 = int32(8192) - v20
				v29 = v27 & int32(65535)
				if v29 != 0 {
					base.MemoryFill(m, v21, int32(255), v29)
				} else {
				}
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v32 + v29
				v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v35 + base.I64_extend_i32_u(v27)&int64(65535)
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
				if v41 == int32(0) {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1048624, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1048624, 4))) = v45 + v29
				} else {
				}
				v49 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v49)
			} else {
			}
			v54 = v21 - v20
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
			if v56&int32(2) != 0 {
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(26))), 0, 1))))
				v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001936, 0, 2))))
				v64 = v54 + v63
				v66 = v64 - int32(16)
				v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
				v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 2))))
				v71 = int32(1)
				v73 = int32(9)
				v76 = int32(base.Ui32(v70-v71)>>(uint(v73)%32)) & int32(65535)
				v79 = int32(base.Ui32(v70) >> (uint(v73) % 32))
				if base.Ui32(v79) <= base.Ui32(v71) {
					v82 = v71
				} else {
					v82 = v79
				}
				if v76 != v82 {
				} else {
					v85 = v76 << (uint(int32(9)) % 32)
					if base.Ui32(v70) <= base.Ui32(v85) {
					} else {
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v66)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v85)), 0, 1))) = uint8(v89)
					}
				}
				if base.Ui32(int32(8191)) < base.Ui32(v70) {
				} else {
					v94 = v61 + v67
					v96 = v82 << (uint(int32(9)) % 32)
					v100 = (int32(0) - v82) & int32(3)
					if v100 != 0 {
						v101 = v82
						v103 = v96
						v105 = v100
						for {
							v116 = v103 + v54
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v64-int32(16))), 0, 1))) = uint8(v117)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v94)
							v121 = v103 + int32(512)
							v122 = int32(1)
							v123 = v101 + v122
							v125 = v105 - v122
							if v125 != 0 {
								v101 = v123
								v103 = v121
								v105 = v125
								continue
							} else {
								break
							}
							break
						}
						v126 = v123
						v128 = v121
					} else {
						v126 = v82
						v128 = v96
					}
					if base.Ui32(int32(6655)) < base.Ui32(v70) {
					} else {
						v144 = v21 + (v128 - v20)
						v148 = v126 - int32(16)
						for {
							v156 = v148 + v64
							v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v157)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v94)
							v163 = v144 + int32(512)
							v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(1))), 0, 1))) = uint8(v164)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))) = uint8(v94)
							v170 = v144 + int32(1024)
							v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(2))), 0, 1))) = uint8(v171)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v94)
							v177 = v144 + int32(1536)
							v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(3))), 0, 1))) = uint8(v178)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v94)
							v184 = v148 + int32(4)
							if v184 != 0 {
								v144 = v144 + int32(2048)
								v148 = v184
								continue
							} else {
								break
							}
							break
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(26))), 0, 4))) = int32(0)
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
				v215 = v202
			} else {
				v215 = v56
			}
			if v215&int32(1) == int32(0) {
			} else {
				v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001936, 0, 2))))
				v226 = F_crc32_z(m, int32(0), v54+v222, int32(8192)-v222)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 7, 4))) = v226
			}
		}
	}
	return
}
func F_translog_flush_buffers(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v64 int32
	_ = v64
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v145 int64
	_ = v145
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
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v217 int32
	_ = v217
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v273 int64
	_ = v273
	var v275, v275__h uint64
	_, _ = v275, v275__h
	var v281 int64
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v395 int64
	_ = v395
	var v399 int32
	_ = v399
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v429 int64
	_ = v429
	var v432 int64
	_ = v432
	var v433 int64
	_ = v433
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int64
	_ = v455
	var v457 int64
	_ = v457
	var v461 int32
	_ = v461
	var v464 int64
	_ = v464
	var v466 int64
	_ = v466
	var v469 int64
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v504 int64
	_ = v504
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v751 int32
	_ = v751
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v858 int32
	_ = v858
	var v866 int64
	_ = v866
	var v868 int32
	_ = v868
	var v869 int64
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v904 int32
	_ = v904
	var v905 int64
	_ = v905
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v935 int32
	_ = v935
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int64
	_ = v948
	var v950 int32
	_ = v950
	var v952 int64
	_ = v952
	var v969 int32
	_ = v969
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v987 int64
	_ = v987
	var v988 int64
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v995 int64
	_ = v995
	var v998 int64
	_ = v998
	var v999 int64
	_ = v999
	var v1001 int64
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1016 int64
	_ = v1016
	var v1018 int32
	_ = v1018
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v30 = (v26 + int32(1)) & int32(7)
	if v30 == v26 {
		v77 = v30
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1048576, 8)))
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1048584, 8)))
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v94 <= v93 {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392928, 0, 1))))
	v45 = v30
	goto L3
L3:
	;
	if int32(base.Ui32(v33)>>(uint(v45)%32))&int32(1) != 0 {
		v77 = v45
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v77 = v26
	goto L1
L5:
	;
	v64 = (v45 + int32(1)) & int32(7)
	if v64 != v26 {
		v45 = v64
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v944 = F___pthread_mutex_unlock(m, v935+int32(1048704))
	mBase = m.M
	v945 = int32(27393056)
	v946 = F___pthread_mutex_lock(m, v945)
	mBase = m.M
	v948 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27393024, 0, 8)))
	v950 = F___pthread_mutex_unlock(m, v945)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v948
	v952 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v948 < v952 {
		goto L156
	} else {
		goto L157
	}
L8:
	;
	if v905 == int64(0) {
		goto L153
	} else {
		goto L154
	}
L9:
	;
	v905 = v93 | v92
	goto L8
L10:
	;
	goto L11
L11:
	;
	if v92 == int64(0) {
		v905 = v93
		goto L8
	} else {
		goto L12
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v92
	v101 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393344, 0, 1))) = uint8(v101)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048592, 8)))
	v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048624, 4))))
	v109 = v107 + v108
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v115 = (v111 + v101) & int32(7)
	v117 = v115 * int32(1048800)
	v119 = v117 + int32(19002528)
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	if v121 != int32(8192) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v149 = v117 + int32(20051232)
	v150 = F___pthread_mutex_lock(m, v149)
	mBase = m.M
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048632, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048688, 4)))
	if v152 != 0 {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048616, 8))) = v109
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v130 = (int32(8192) - v121) & int32(65535)
	if v130 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v143 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v143)
	v145 = v109
	v147 = int32(0)
	goto L13
L17:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	base.MemoryFill(m, v132, int32(255), v130)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048624, 4))) = v135 + v130
	v145 = v109 - base.I64_extend_i32_u(v126)&int64(65535)
	v147 = v126
	goto L13
L20:
	;
	v273 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048616, 8))) = v273
	v275, v275__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v119, int32(1048576), v275, v275__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048600, 8))) = v273
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048592, 8))) = v281
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392994, 0, 4)))
	v285 = int32(19002488)
	v288 = F___pthread_rwlock_tryrdlock(m, v285)
	mBase = m.M
	if v288 != int32(10) {
		goto L37
	} else {
		goto L38
	}
L21:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048733, 1))))
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048592, 8)))
	goto L24
L22:
	;
	v217 = int32(0)
	goto L23
L23:
	;
	if v151 == int32(0) {
		goto L20
	} else {
		goto L30
	}
L24:
	;
	v182 = F___pthread_cond_timedwait(m, v117+int32(20051164), v149, int32(0))
	mBase = m.M
	goto L26
L25:
	;
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048592, 8)))
	if v154 != v184 {
		goto L20
	} else {
		goto L28
	}
L26:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048688, 4)))
	if v183 != 0 {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048632, 4)))
	if v151 != v186 {
		goto L20
	} else {
		goto L29
	}
L29:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048733, 1))))
	v217 = base.B2i32(v188 != v153&int32(255))
	goto L23
L30:
	;
	if v217 != 0 {
		goto L20
	} else {
		goto L31
	}
L31:
	;
	goto L32
L32:
	;
	v247 = F___pthread_cond_timedwait(m, v117+int32(20051164), v149, int32(0))
	mBase = m.M
	goto L34
L33:
	;
	goto L20
L34:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048632, 4)))
	if v248 != 0 {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002452, 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	v359 = int32(19002488)
	goto L62
L37:
	;
	goto L36
L38:
	;
	v293 = int32(-100)
	goto L39
L39:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	if v295 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v308 = F___pthread_rwlock_tryrdlock(m, v285)
	mBase = m.M
	if v308 != int32(10) {
		goto L37
	} else {
		goto L47
	}
L41:
	;
	goto L40
L42:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	if v298 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v299 = base.AtomicFence(m)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	if v300 == int32(0) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	if v303 != 0 {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v304 = base.AtomicFence(m)
	v306 = v293 + int32(2)
	if v306 != 0 {
		v293 = v306
		goto L39
	} else {
		goto L46
	}
L46:
	;
	goto L41
L47:
	;
	goto L48
L48:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	v315 = int32(2147483647)
	if v314&v315 != v315 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L37
L50:
	;
	v350 = F___pthread_rwlock_tryrdlock(m, v285)
	mBase = m.M
	if v350 == int32(10) {
		goto L48
	} else {
		goto L60
	}
L51:
	;
	goto L52
L52:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v326 = base.AtomicRmwCmpxchg32(m, v285, int32(4), v322, v322+int32(1))
	if v322 != v326 {
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v328 = int32(-1)
	v330 = base.AtomicRmwCmpxchg32(m, v285, int32(0), v314, v328)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 8, 4)))
	v333 = F___timedwait(m, v285, v328)
	mBase = m.M
	goto L55
L54:
	;
	goto L53
L55:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v341 = base.AtomicRmwCmpxchg32(m, v285, int32(4), v337, v337-int32(1))
	if v337 != v341 {
		goto L55
	} else {
		goto L57
	}
L56:
	;
	if v333 == int32(0) {
		goto L50
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	if v333 != int32(27) {
		goto L37
	} else {
		goto L59
	}
L59:
	;
	goto L50
L60:
	;
	goto L49
L61:
	;
	v392 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048696, 1))) = uint8(v392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048632, 4))) = v358
	v395 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048624, 8))) = v395
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))) = uint8(v115)
	v399 = int32(27392988)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4))) = v119
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392999, 0, 2))) = uint16(v392)
	v409 = int32(27392994)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392994, 0, 4))) = v392
	v412 = int32(27392932)
	v413 = F___pthread_mutex_lock(m, v412)
	mBase = m.M
	v414 = int32(27392928)
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392928, 0, 1))))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048700, 4)))
	v420 = v416 | int32(1)<<(uint(v418)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392928, 0, 1))) = uint8(v420)
	v423 = F___pthread_mutex_unlock(m, v412)
	mBase = m.M
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 1048592, 8))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392994, 0, 4))) = v284
	v429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048576, 8)))
	if v429 == v395 {
		goto L74
	} else {
		goto L75
	}
L62:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	v371 = int32(1)
	v375 = v370 & int32(2147483647)
	if v375 != v371 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v382 != 0 {
		goto L71
	} else {
		goto L72
	}
L64:
	;
	v378 = v370 - v371
	goto L66
L65:
	;
	v378 = int32(0)
	goto L66
L66:
	;
	if v375 != int32(2147483647) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v382 = v378
	goto L69
L68:
	;
	v382 = int32(0)
	goto L69
L69:
	;
	v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
	if v384 != v370 {
		goto L62
	} else {
		goto L70
	}
L70:
	;
	goto L63
L71:
	;
	goto L61
L72:
	;
	v386 = int32(0)
	if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	F___wasilibc_futex_wake_wasix(m, v359, v375)
	mBase = m.M
	goto L71
L74:
	;
	v432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048584, 8)))
	v433 = v432
	goto L76
L75:
	;
	v433 = v429
	goto L76
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048584, 8))) = v433
	if v121 != int32(8192) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048688, 4)))
	v525 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048688, 4))) = v524 + v525
	v528 = F___pthread_mutex_unlock(m, v149)
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048732, 1))) = uint8(v525)
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048688, 4)))
	if v531 != 0 {
		goto L90
	} else {
		goto L91
	}
L78:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v147)
	v439 = int32(27392984)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4))) = v147 + v441
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 1048624, 4))) = v147
	v447 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048696, 1))) = uint8(v447)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v450 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393000, 0, 1))) = uint8(v450)
	v452 = int32(27392984)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v454 = int32(27392960)
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	v457 = int64(base.Ui64(v455) >> (uint(int64(13)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 2))) = uint16(v457)
	v461 = int32(base.Ui32(base.I32_wrap_i64(v455)) >> (uint(int32(29)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 2, 1))) = uint8(v461)
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	v466 = int64(base.Ui64(v464) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 5, 1))) = uint8(v466)
	v469 = int64(base.Ui64(v464) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 3, 2))) = uint16(v469)
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v473 = int32(19001908)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 6, 1))) = uint8(v474)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
	if v479&int32(1) != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v482 = int32(11)
	goto L83
L82:
	;
	v482 = int32(7)
	goto L83
L83:
	;
	v483 = v453 + v482
	if v479&int32(2) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v486 = int32(27393441)
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393441, 0, 1))))
	v490 = v488 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393441, 0, 1))) = uint8(v490)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))) = uint8(v488)
	v495 = v483 + int32(16)
	goto L86
L85:
	;
	v495 = v483
	goto L86
L86:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v500 = v495 - v499
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v500)
	v502 = int32(27392960)
	v504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8))) = v504 + base.I64_extend_i32_u(v500)
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392999, 0, 1))))
	if v509 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 1048624, 4))) = v514 + v500
	goto L89
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4))) = v495
	goto L77
L90:
	;
	goto L93
L91:
	;
	goto L92
L92:
	;
	v587 = v104 - v121
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
	if v589&int32(2) != 0 {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	v561 = F___pthread_cond_timedwait(m, v106+int32(1048636), v106+int32(1048704), int32(0))
	mBase = m.M
	goto L95
L94:
	;
	goto L92
L95:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048688, 4)))
	if v562 != 0 {
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001936, 0, 2))))
	v594 = v587 + v593
	v596 = v594 - int32(16)
	v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392994, 0, 1))))
	v601 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392996, 0, 2))))
	v602 = int32(1)
	v604 = int32(9)
	v607 = int32(base.Ui32(v601-v602)>>(uint(v604)%32)) & int32(65535)
	v610 = int32(base.Ui32(v601) >> (uint(v604) % 32))
	if base.Ui32(v610) <= base.Ui32(v602) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v814 = v589
	goto L99
L99:
	;
	if v814&int32(1) != 0 {
		goto L121
	} else {
		goto L122
	}
L100:
	;
	if base.Ui32(int32(8191)) < base.Ui32(v601) {
		goto L106
	} else {
		goto L107
	}
L101:
	;
	v613 = v602
	goto L103
L102:
	;
	v613 = v610
	goto L103
L103:
	;
	if v607 != v613 {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v616 = v607 << (uint(int32(9)) % 32)
	if base.Ui32(v601) <= base.Ui32(v616) {
		goto L100
	} else {
		goto L105
	}
L105:
	;
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607+v596)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587+v616)), 0, 1))) = uint8(v620)
	goto L100
L106:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392996, 0, 2))) = uint16(v147)
	v778 = int32(27392994)
	v780 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392994, 0, 2))))
	if v121 != int32(8192) {
		goto L118
	} else {
		goto L119
	}
L107:
	;
	v625 = v597 + v599
	v627 = v613 << (uint(int32(9)) % 32)
	v631 = (int32(0) - v613) & int32(3)
	if v631 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v635 = v613
	v640 = v627
	v642 = v631
	goto L111
L109:
	;
	v672 = v613
	v677 = v627
	goto L110
L110:
	;
	if base.Ui32(int32(6655)) < base.Ui32(v601) {
		goto L106
	} else {
		goto L114
	}
L111:
	;
	v659 = v640 + v587
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+v594-int32(16))), 0, 1))) = uint8(v660)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))) = uint8(v625)
	v664 = v640 + int32(512)
	v665 = int32(1)
	v666 = v635 + v665
	v668 = v642 - v665
	if v668 != 0 {
		v635 = v666
		v640 = v664
		v642 = v668
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v672 = v666
	v677 = v664
	goto L110
L113:
	;
	goto L112
L114:
	;
	v702 = v104 + (v677 - v121)
	v709 = v672 - int32(16)
	goto L115
L115:
	;
	v723 = v709 + v594
	v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 1))) = uint8(v724)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))) = uint8(v625)
	v730 = v702 + int32(512)
	v731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+int32(1))), 0, 1))) = uint8(v731)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 1))) = uint8(v625)
	v737 = v702 + int32(1024)
	v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+int32(2))), 0, 1))) = uint8(v738)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 1))) = uint8(v625)
	v744 = v702 + int32(1536)
	v745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+int32(3))), 0, 1))) = uint8(v745)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 1))) = uint8(v625)
	v751 = v709 + int32(4)
	if v751 != 0 {
		v702 = v702 + int32(2048)
		v709 = v751
		goto L115
	} else {
		goto L117
	}
L116:
	;
	goto L106
L117:
	;
	goto L116
L118:
	;
	v786 = v780 + int32(1)
	goto L120
L119:
	;
	v786 = int32(0)
	goto L120
L120:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392994, 0, 2))) = uint16(v786)
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
	v814 = v789
	goto L99
L121:
	;
	v819 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001936, 0, 2))))
	v823 = F_crc32_z(m, int32(0), v587+v819, int32(8192)-v819)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 7, 4))) = v823
	goto L123
L122:
	;
	goto L123
L123:
	;
	v826 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048732, 1))) = uint8(v826)
	v829 = v106 + int32(1048636)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 0, 4)))
	if v831 == v826 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	if v121 == int32(8192) {
		goto L134
	} else {
		goto L135
	}
L125:
	;
	v835 = F___private_cond_signal(m, v829, int32(-1))
	mBase = m.M
	goto L124
L126:
	;
	goto L127
L127:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 12, 4)))
	if v836 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v838 = v106 + int32(1048644)
	goto L131
L129:
	;
	goto L130
L130:
	;
	goto L124
L131:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 0, 4)))
	v845 = base.AtomicRmwCmpxchg32(m, v838, int32(0), v841, v841+int32(1))
	if v841 != v845 {
		goto L131
	} else {
		goto L133
	}
L132:
	;
	F___wasilibc_futex_wake_wasix(m, v838, int32(2147483647))
	mBase = m.M
	goto L130
L133:
	;
	goto L132
L134:
	;
	v866 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048600, 8))) = v866
	v868 = F___pthread_mutex_lock(m, v149)
	mBase = m.M
	v869 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1048592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048608, 8))) = v869
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048688, 4)))
	v873 = v871 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048688, 4))) = v873
	if v873 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L135:
	;
	v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 1))))
	if v858&int32(3) != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	if v147 == int32(0) {
		goto L134
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1048628, 4))) = v147
	goto L134
L139:
	;
	base.MemoryCopy(m, v119, v587, v147)
	goto L134
L140:
	;
	v878 = v117 + int32(20051164)
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
	if v880 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	goto L142
L142:
	;
	v904 = F___pthread_mutex_unlock(m, v149)
	mBase = m.M
	v935 = v91
	v939 = v111
	goto L7
L143:
	;
	goto L142
L144:
	;
	v884 = F___private_cond_signal(m, v878, int32(-1))
	mBase = m.M
	goto L143
L145:
	;
	goto L146
L146:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 12, 4)))
	if v885 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v887 = v117 + int32(20051172)
	goto L150
L148:
	;
	goto L149
L149:
	;
	goto L143
L150:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	v894 = base.AtomicRmwCmpxchg32(m, v887, int32(0), v890, v890+int32(1))
	if v890 != v894 {
		goto L150
	} else {
		goto L152
	}
L151:
	;
	F___wasilibc_futex_wake_wasix(m, v887, int32(2147483647))
	mBase = m.M
	goto L149
L152:
	;
	goto L151
L153:
	;
	v910 = F___pthread_mutex_unlock(m, v91+int32(1048704))
	mBase = m.M
	return
L154:
	;
	goto L155
L155:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v93
	v913 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v935 = v917
	v939 = v913 + int32(7)
	goto L7
L156:
	;
	v969 = v77
	goto L159
L157:
	;
	goto L158
L158:
	;
	return
L159:
	;
	v983 = v969 * int32(1048800)
	v985 = v983 + int32(20051232)
	v986 = F___pthread_mutex_lock(m, v985)
	mBase = m.M
	v987 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 20051112, 8)))
	v988 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v988 < v987 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v1013 = int32(27393056)
	v1014 = F___pthread_mutex_lock(m, v1013)
	mBase = m.M
	v1016 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27393024, 0, 8)))
	v1018 = F___pthread_mutex_unlock(m, v1013)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v1016
	goto L158
L161:
	;
	v1007 = F___pthread_mutex_unlock(m, v985)
	mBase = m.M
	v1011 = (v969 + int32(1)) & int32(7)
	if v1011 != (v939+int32(1))&int32(7) {
		v969 = v1011
		goto L159
	} else {
		goto L169
	}
L162:
	;
	v991 = v983 + int32(19002528)
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 1048632, 4)))
	if v992 == int32(0) {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v995 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 1048616, 8)))
	if v995 == int64(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v998 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 1048592, 8)))
	v999 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 1048624, 4))))
	v1001 = v998 + v999
	goto L166
L165:
	;
	v1001 = v995
	goto L166
L166:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v1001
	v1003 = F_translog_buffer_flush(m, v991)
	mBase = m.M
	v1004 = m.ExcPending
	if v1004 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	return
L168:
	;
	goto L161
L169:
	;
	goto L160
}
func F_translog_new_page_header(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	v1 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393000, 0, 1))) = uint8(v1)
	v8 = int32(27392984)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v10 = int32(27392960)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	v13 = int64(base.Ui64(v11) >> (uint(int64(13)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v13)
	v17 = int32(base.Ui32(base.I32_wrap_i64(v11)) >> (uint(int32(29)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 1))) = uint8(v17)
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	v22 = int64(base.Ui64(v20) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 5, 1))) = uint8(v22)
	v25 = int64(base.Ui64(v20) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3, 2))) = uint16(v25)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v29 = int32(19001908)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 6, 1))) = uint8(v30)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001908, 0, 4)))
	if v35&int32(1) != 0 {
		v38 = int32(11)
	} else {
		v38 = int32(7)
	}
	v39 = v9 + v38
	if v35&int32(2) != 0 {
		v42 = int32(27393441)
		v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393441, 0, 1))))
		v46 = v44 + int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393441, 0, 1))) = uint8(v46)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v44)
		v51 = v39 + int32(16)
	} else {
		v51 = v39
	}
	v53 = int32(27392960)
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v58 = v51 - v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8))) = v55 + base.I64_extend_i32_u(v58)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v58)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392999, 0, 1))))
	if v65 == int32(0) {
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1048624, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1048624, 4))) = v70 + v58
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4))) = v51
	return
}
func F_translog_sync(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002456, 0, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = int32(19002488)
	v8 = F___pthread_rwlock_tryrdlock(m, v5)
	mBase = m.M
	if v8 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002452, 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v79 = int32(19002488)
	goto L30
L5:
	;
	goto L4
L6:
	;
	v13 = int32(-100)
	goto L7
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	if v15 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v28 = F___pthread_rwlock_tryrdlock(m, v5)
	mBase = m.M
	if v28 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	if v18 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v19 = base.AtomicFence(m)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	if v20 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	if v23 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v24 = base.AtomicFence(m)
	v26 = v13 + int32(2)
	if v26 != 0 {
		v13 = v26
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	v35 = int32(2147483647)
	if v34&v35 != v35 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v70 = F___pthread_rwlock_tryrdlock(m, v5)
	mBase = m.M
	if v70 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v46 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v42, v42+int32(1))
	if v42 != v46 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v48 = int32(-1)
	v50 = base.AtomicRmwCmpxchg32(m, v5, int32(0), v34, v48)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 8, 4)))
	v53 = F___timedwait(m, v5, v48)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v61 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v57, v57-int32(1))
	if v57 != v61 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v53 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v53 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393432, 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	if v113 != 0 {
		goto L42
	} else {
		goto L43
	}
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	v91 = int32(1)
	v95 = v90 & int32(2147483647)
	if v95 != v91 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v102 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v98 = v90 - v91
	goto L34
L33:
	;
	v98 = int32(0)
	goto L34
L34:
	;
	if v95 != int32(2147483647) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v102 = v98
	goto L37
L36:
	;
	v102 = int32(0)
	goto L37
L37:
	;
	v104 = base.AtomicRmwCmpxchg32(m, v79, int32(0), v90, v102)
	if v104 != v90 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	goto L31
L39:
	;
	goto L29
L40:
	;
	v106 = int32(0)
	if base.B2i32(v89 == v106)&base.B2i32(v106 <= v90) != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	F___wasilibc_futex_wake_wasix(m, v79, v95)
	mBase = m.M
	goto L39
L42:
	;
	v115 = v113
	goto L44
L43:
	;
	v115 = v114
	goto L44
L44:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543028, 0, 4)))
	v120 = F_translog_sync_files(m, v115, v114, base.B2i32(base.Ui32(int32(1)) < base.Ui32(v117)))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	return
L46:
	;
	goto L3
}
func F_translog_walk_filenames(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	v3 = int32(0)
	v9 = F_my_dir(m, l0, v3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v13 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v163 = v3
	goto L5
L5:
	;
	return v163
L6:
	;
	F_my_dirend(m, v9)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L1
	} else {
		goto L41
	}
L7:
	;
	v17 = v3
	v19 = v13
	v20 = v3
	goto L10
L8:
	;
	goto L9
L9:
	;
	v157 = int32(0)
	goto L6
L10:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v17)), 0, 4)))
	v24 = int32(8843572)
	goto L15
L11:
	;
	goto L9
L12:
	;
	v140 = v20 + int32(1)
	if base.Ui32(v140) < base.Ui32(v136) {
		v17 = v17 + int32(8)
		v19 = v136
		v20 = v140
		goto L10
	} else {
		goto L40
	}
L13:
	;
	if v65-v67 != 0 {
		v136 = v19
		goto L12
	} else {
		goto L28
	}
L15:
	;
	goto L16
L16:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v31 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	goto L13
L18:
	;
	v63 = v24
	v65 = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v39 = v23 + int32(1)
	v40 = v24
	v41 = int32(8)
	v42 = v31
	goto L22
L21:
	;
	v63 = v59
	v65 = v61
	goto L17
L22:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v42 != v44 {
		v59 = v40
		v61 = v42
		goto L21
	} else {
		goto L24
	}
L23:
	;
	v59 = v53
	v61 = int32(0)
	goto L21
L24:
	;
	if v44 == int32(0) {
		v59 = v40
		v61 = v42
		goto L21
	} else {
		goto L25
	}
L25:
	;
	if v41 == int32(0) {
		v59 = v40
		v61 = v42
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v50 = int32(1)
	v53 = v40 + v50
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v54 != 0 {
		v39 = v39 + v50
		v40 = v53
		v41 = v41 - v50
		v42 = v54
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v75-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 11, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v82-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L30
	}
L30:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v89-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L31
	}
L31:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 13, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v96-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 14, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v103-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L33
	}
L33:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v110-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L34
	}
L34:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v117-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L35
	}
L35:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 17, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v124-int32(48))&int32(255)) {
		v136 = v19
		goto L12
	} else {
		goto L36
	}
L36:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 18, 1))))
	if v131 != 0 {
		v136 = v19
		goto L12
	} else {
		goto L37
	}
L37:
	;
	v133 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, v23)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	if v133 != 0 {
		v157 = int32(1)
		goto L6
	} else {
		goto L39
	}
L39:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v136 = v135
	goto L12
L40:
	;
	goto L11
L41:
	;
	v163 = v157
	goto L5
}
