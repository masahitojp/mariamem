package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_CRL_set_signature(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v7 = int32(-173)
	if l0 == int32(0) {
		v63 = v7
		return v63
	} else {
		if l2 <= int32(0) {
			v63 = v7
			return v63
		} else {
			if l1 == int32(0) {
				v63 = v7
				return v63
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v14 == int32(0) {
					v63 = v7
					return v63
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					if v17 == int32(0) {
						v20 = F_wolfSSL_Malloc(m, l2)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return int32(0)
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v20
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
							if v27 == int32(0) {
								return int32(-125)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 268, 4))) = l2
								if l2 != 0 {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
									base.MemoryCopy(m, v58, l1, l2)
								} else {
								}
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 268, 4))) = l2
								v63 = int32(1)
								return v63
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 268, 4)))
						if base.Ui32(v33) < base.Ui32(l2) {
							v35 = F_wolfSSL_Malloc(m, l2)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								if v35 == int32(0) {
									return int32(-125)
								} else {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
									if v42 != 0 {
										F_wolfSSL_Free(m, v42)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return int32(0)
										} else {
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v46 = v45
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v35
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 268, 4))) = l2
											if l2 != 0 {
												v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
												base.MemoryCopy(m, v58, l1, l2)
											} else {
											}
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 268, 4))) = l2
											v63 = int32(1)
											return v63
										}
									} else {
										v46 = v41
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v35
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 268, 4))) = l2
										if l2 != 0 {
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
											base.MemoryCopy(m, v58, l1, l2)
										} else {
										}
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 268, 4))) = l2
										v63 = int32(1)
										return v63
									}
								}
							}
						} else {
							if v33 == int32(0) {
							} else {
								base.MemoryFill(m, v17, int32(0), v33)
							}
							if l2 != 0 {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
								base.MemoryCopy(m, v58, l1, l2)
							} else {
							}
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 268, 4))) = l2
							v63 = int32(1)
							return v63
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_CRL_sign(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v615 int32
	_ = v615
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v785 int32
	_ = v785
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v854 int32
	_ = v854
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v966 int32
	_ = v966
	var v970 int32
	_ = v970
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v995 int32
	_ = v995
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = int32(-173)
	if l0 == v4 {
		v995 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return v995
L2:
	;
	if l1 == int32(0) {
		v995 = v18
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v995 = v18
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v25 == int32(0) {
		v995 = v18
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	switch v28 - int32(16) {
	case 0:
		goto L8
	default:
		v995 = v18
		goto L1
	case 2:
		goto L7
	}
L6:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	if v73 == int32(0) {
		v995 = v18
		goto L1
	} else {
		goto L19
	}
L7:
	;
	v52 = F_wolfSSL_EVP_get_digestbyname(m, int32(8810609))
	mBase = m.M
	if v52 == l2 {
		v66 = int32(1280016919)
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v33 = F_wolfSSL_EVP_get_digestbyname(m, int32(8810609))
	mBase = m.M
	if v33 == l2 {
		v47 = int32(2025223209)
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4)))
	v70 = v47
	v71 = v4
	v72 = v49
	goto L6
L10:
	;
	v37 = F_wolfSSL_EVP_get_digestbyname(m, int32(8812810))
	mBase = m.M
	if v37 == l2 {
		v47 = int32(2025223214)
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v41 = F_wolfSSL_EVP_get_digestbyname(m, int32(8816124))
	mBase = m.M
	if v41 == l2 {
		v47 = int32(2025223215)
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v44 = F_wolfSSL_EVP_get_digestbyname(m, int32(8817347))
	mBase = m.M
	if v44 != l2 {
		v995 = v18
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v47 = int32(2025223207)
	goto L9
L14:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	v70 = v66
	v71 = v68
	v72 = int32(0)
	goto L6
L15:
	;
	v56 = F_wolfSSL_EVP_get_digestbyname(m, int32(8812810))
	mBase = m.M
	if v56 == l2 {
		v66 = int32(1296794135)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v60 = F_wolfSSL_EVP_get_digestbyname(m, int32(8816124))
	mBase = m.M
	if v60 == l2 {
		v66 = int32(1246462487)
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v63 = F_wolfSSL_EVP_get_digestbyname(m, int32(8817347))
	mBase = m.M
	if v63 != l2 {
		v995 = v18
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v66 = int32(826901015)
	goto L14
L19:
	;
	v76 = int32(0)
	v78 = F_wolfSSL_i2d_X509_NAME(m, v73, v76)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(0)
L21:
	;
	if v78 <= int32(0) {
		v995 = v76
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v84 = F_wolfSSL_Malloc(m, v78)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	if v84 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v995 = int32(-125)
	goto L1
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v84
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v93 = F_wolfSSL_i2d_X509_NAME(m, v90, v16+int32(16))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L20
	} else {
		goto L27
	}
L27:
	;
	if v93 <= int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	F_wolfSSL_Free(m, v84)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L20
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 200, 4)))
	if v99 <= int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v995 = v76
	goto L1
L32:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
	if v110 <= int32(0) {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 165, 1))))
	if v102 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	if v99 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	base.MemoryCopy(m, v25+int32(101), v25+int32(168), v99)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 204, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 165, 1))) = uint8(v108)
	goto L32
L38:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 165, 1))))
	if v121 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 166, 1))))
	if v113 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	if v110 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	base.MemoryCopy(m, v25+int32(133), v25+int32(208), v110)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 244, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 166, 1))) = uint8(v119)
	goto L38
L44:
	;
	F_wolfSSL_Free(m, v84)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L20
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v129 = F_wc_InitRng(m, v16+int32(16))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L20
	} else {
		goto L48
	}
L47:
	;
	v995 = int32(-173)
	goto L1
L48:
	;
	if v129 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v134 = v25 + int32(101)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 165, 1))))
	v137 = v25 + int32(133)
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 166, 1))))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 248, 4)))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 304, 1))))
	v144 = v140 << (uint(int32(30)) % 32) >> (uint(int32(31)) % 32)
	v146 = v25 + int32(40)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 256, 4)))
	v151 = int32(0)
	v153 = F_wc_MakeCRL_ex(m, v84, v78, v134, v135, v137, v138, v139, v144&v146, v144&int32(20), v70, v150, v151, v151)
	mBase = m.M
	if v153 < v151 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	goto L51
L51:
	;
	F_wolfSSL_Free(m, v84)
	mBase = m.M
	v990 = m.ExcPending
	if v990 != 0 {
		goto L20
	} else {
		goto L251
	}
L52:
	;
	F_wolfSSL_Free(m, v978)
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L20
	} else {
		goto L249
	}
L53:
	;
	v977 = v153
	v978 = v84
	goto L52
L54:
	;
	goto L55
L55:
	;
	v156 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v156)
	if v153 == v156 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v977 = int32(-173)
	v978 = v84
	goto L52
L57:
	;
	goto L58
L58:
	;
	if v72 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v72 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v167 = int32(0)
	goto L61
L61:
	;
	if v71 == int32(0) {
		v231 = v167
		goto L66
	} else {
		goto L67
	}
L62:
	;
	v167 = v165
	goto L61
L63:
	;
	v165 = int32(-173)
	goto L62
L64:
	;
	goto L65
L65:
	;
	v164 = F_sp_unsigned_bin_size(m, v72)
	mBase = m.M
	v165 = v164
	goto L62
L66:
	;
	if v231 <= int32(0) {
		goto L82
	} else {
		goto L83
	}
L67:
	;
	if int32(0) < v167 {
		v231 = v167
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v172 = int32(0)
	v174, v174__h = 0x0, 0x0
	v175 = m.G0
	v177 = v175 - int32(208)
	m.G0 = v177
	if v71 == v172 {
		v227 = v172
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v231 = v227
	goto L66
L70:
	;
	m.G0 = v177 + int32(208)
	goto L69
L71:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
	if v181 == int32(0) {
		v227 = v172
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 32, 8))) = int64(0)
	v187, v187__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v177, int32(16), v187, v187__h)
	v190 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 40, 4))) = v190
	base.Simd_p_v128_store(m, v177, v190, v174, v174__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 32, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 28, 4))) = v177 + int32(48)
	v200 = F_wc_ecc_curve_load(m, v181, v177, int32(8))
	mBase = m.M
	if v200 == v190 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
	v204 = F_sp_count_bits(m, v203)
	mBase = m.M
	F_wc_ecc_curve_free(m, v177)
	mBase = m.M
	v206 = v204
	goto L75
L74:
	;
	v206 = v200
	goto L75
L75:
	;
	v209 = int32(3)
	if v184<<(uint(v209)%32) < v206 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v214 = (v206 + int32(7)) >> (uint(v209) % 32)
	goto L78
L77:
	;
	v214 = v184
	goto L78
L78:
	;
	v217 = int32(7)
	if v206&v217 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v221 = v217
	goto L81
L80:
	;
	v221 = int32(9)
	goto L81
L81:
	;
	v222 = v214<<(uint(int32(1))%32) + v221
	v227 = v222 - base.B2i32(v222 < int32(130))
	goto L70
L82:
	;
	v235 = int32(1024)
	goto L84
L83:
	;
	v235 = v231
	goto L84
L84:
	;
	v239 = int32(0)
	v242 = F_AddSignature(m, v239, v153, v16+int32(12), v235, v70)
	mBase = m.M
	if v242 < v239 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v245 = v153 + v235 - int32(-64)
	goto L87
L86:
	;
	v245 = v242
	goto L87
L87:
	;
	if v245 <= int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v977 = v245
	v978 = v84
	goto L52
L89:
	;
	goto L90
L90:
	;
	v248 = F_wolfSSL_Malloc(m, v245)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L20
	} else {
		goto L91
	}
L91:
	;
	if v248 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v977 = int32(-125)
	v978 = v84
	goto L52
L93:
	;
	goto L94
L94:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 165, 1))))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 166, 1))))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 248, 4)))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 304, 1))))
	v260 = v256 << (uint(int32(30)) % 32) >> (uint(int32(31)) % 32)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 256, 4)))
	v265 = F_wc_MakeCRL_ex(m, v84, v78, v134, v253, v137, v254, v255, v260&v146, v260&int32(20), v70, v264, v248, v245)
	mBase = m.M
	if v265 < int32(0) {
		v970 = v265
		goto L95
	} else {
		goto L96
	}
L95:
	;
	F_wolfSSL_Free(m, v84)
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L20
	} else {
		goto L248
	}
L96:
	;
	v270 = F_wc_SignCRL_ex(m, v248, v265, v70, v248, v245, v72, v71, v16+int32(16))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L20
	} else {
		goto L97
	}
L97:
	;
	if v270 < int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v970 = v270
	goto L95
L99:
	;
	goto L100
L100:
	;
	v274 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v274
	v280 = int32(-140)
	v282 = v16 + int32(12)
	if v248 == v274 {
		v472 = v280
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v472 < int32(0) {
		v970 = v280
		goto L95
	} else {
		goto L136
	}
L102:
	;
	goto L101
L103:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v299 = v297 + int32(1)
	if base.Ui32(v270) < base.Ui32(v299) {
		v472 = v280
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v297)), 0, 1))))
	if v302 != int32(48) {
		v472 = v280
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v306 = v297 + int32(2)
	if base.Ui32(v270) < base.Ui32(v306) {
		v472 = v280
		goto L102
	} else {
		goto L106
	}
L106:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v299)), 0, 1))))
	v310 = base.I32_extend8_s(v309)
	if int32(0) <= v310 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if base.Ui32(v270) < base.Ui32(v448+v450) {
		v472 = v280
		goto L102
	} else {
		goto L135
	}
L108:
	;
	v448 = v309
	v450 = v306
	goto L107
L109:
	;
	goto L110
L110:
	;
	v314 = v309 & int32(127)
	if v310 != int32(-128) {
		goto L114
	} else {
		goto L115
	}
L111:
	;
	if v432 < int32(0) {
		v472 = v280
		goto L102
	} else {
		goto L133
	}
L112:
	;
	v337 = int32(3)
	v338 = v309 & v337
	if base.Ui32(v337) <= base.Ui32(v314-int32(1)) {
		goto L123
	} else {
		goto L124
	}
L113:
	;
	v333 = v297 + int32(3)
	if base.Ui32(v270) < base.Ui32(v333) {
		v472 = v280
		goto L102
	} else {
		goto L121
	}
L114:
	;
	if v314 == int32(1) {
		goto L113
	} else {
		goto L117
	}
L115:
	;
	v327 = v274
	goto L116
L116:
	;
	v328 = v306 + v314
	if base.Ui32(v270) < base.Ui32(v328) {
		v472 = v280
		goto L102
	} else {
		goto L119
	}
L117:
	;
	if base.Ui32(int32(4)) < base.Ui32(v314) {
		v472 = v280
		goto L102
	} else {
		goto L118
	}
L118:
	;
	v327 = int32(1) << (uint(v314<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L116
L119:
	;
	if v314 != 0 {
		v335 = v327
		v336 = v328
		goto L112
	} else {
		goto L120
	}
L120:
	;
	v432 = int32(0)
	v434 = v306
	v437 = v327
	goto L111
L121:
	;
	v335 = int32(128)
	v336 = v333
	goto L112
L122:
	;
	v432 = v419
	v434 = v336
	v437 = v335
	goto L111
L123:
	;
	v345 = v309 & int32(124)
	v348 = v297 + v345 + int32(2)
	v353 = v345
	goto L126
L124:
	;
	v384 = int32(0)
	v386 = v306
	goto L125
L125:
	;
	v394 = v248 + v386
	v398 = v384
	v404 = v338
	goto L130
L126:
	;
	v363 = v353 - int32(4)
	if v363 != 0 {
		v353 = v363
		goto L126
	} else {
		goto L128
	}
L127:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v348-int32(4))), 0, 4)))
	v373 = int32(8)
	v377 = int32(base.Ui32((v367^base.I32_rotr(v367, int32(16)))&int32(-16711936))>>(uint(v373)%32)) ^ base.I32_rotr(v367, v373)
	if v338 == int32(0) {
		v419 = v377
		goto L122
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	v384 = v377
	v386 = v348
	goto L125
L130:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	v410 = v407 | v398<<(uint(int32(8))%32)
	v411 = int32(1)
	v414 = v404 - v411
	if v414 != 0 {
		v394 = v394 + v411
		v398 = v410
		v404 = v414
		goto L130
	} else {
		goto L132
	}
L131:
	;
	v419 = v410
	goto L122
L132:
	;
	goto L131
L133:
	;
	if base.Ui32(v432) < base.Ui32(v437) {
		v472 = v280
		goto L102
	} else {
		goto L134
	}
L134:
	;
	v448 = v432
	v450 = v434
	goto L107
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4))) = v448
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v450
	v472 = v448
	goto L102
L136:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v478 = v16 + int32(12)
	v481 = int32(0)
	v490 = int32(-140)
	if v248 == v481 {
		v668 = v490
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v668 < int32(0) {
		v970 = v280
		goto L95
	} else {
		goto L172
	}
L138:
	;
	goto L137
L139:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	v495 = v493 + int32(1)
	if base.Ui32(v270) < base.Ui32(v495) {
		v668 = v490
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v493)), 0, 1))))
	if v498 != int32(48) {
		v668 = v490
		goto L138
	} else {
		goto L141
	}
L141:
	;
	v502 = v493 + int32(2)
	if base.Ui32(v270) < base.Ui32(v502) {
		v668 = v490
		goto L138
	} else {
		goto L142
	}
L142:
	;
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v495)), 0, 1))))
	v506 = base.I32_extend8_s(v505)
	if int32(0) <= v506 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	if base.Ui32(v270) < base.Ui32(v644+v646) {
		v668 = v490
		goto L138
	} else {
		goto L171
	}
L144:
	;
	v644 = v505
	v646 = v502
	goto L143
L145:
	;
	goto L146
L146:
	;
	v510 = v505 & int32(127)
	if v506 != int32(-128) {
		goto L150
	} else {
		goto L151
	}
L147:
	;
	if v628 < int32(0) {
		v668 = v490
		goto L138
	} else {
		goto L169
	}
L148:
	;
	v533 = int32(3)
	v534 = v505 & v533
	if base.Ui32(v533) <= base.Ui32(v510-int32(1)) {
		goto L159
	} else {
		goto L160
	}
L149:
	;
	v529 = v493 + int32(3)
	if base.Ui32(v270) < base.Ui32(v529) {
		v668 = v490
		goto L138
	} else {
		goto L157
	}
L150:
	;
	if v510 == int32(1) {
		goto L149
	} else {
		goto L153
	}
L151:
	;
	v523 = v481
	goto L152
L152:
	;
	v524 = v502 + v510
	if base.Ui32(v270) < base.Ui32(v524) {
		v668 = v490
		goto L138
	} else {
		goto L155
	}
L153:
	;
	if base.Ui32(int32(4)) < base.Ui32(v510) {
		v668 = v490
		goto L138
	} else {
		goto L154
	}
L154:
	;
	v523 = int32(1) << (uint(v510<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L152
L155:
	;
	if v510 != 0 {
		v531 = v523
		v532 = v524
		goto L148
	} else {
		goto L156
	}
L156:
	;
	v628 = int32(0)
	v630 = v502
	v633 = v523
	goto L147
L157:
	;
	v531 = int32(128)
	v532 = v529
	goto L148
L158:
	;
	v628 = v615
	v630 = v532
	v633 = v531
	goto L147
L159:
	;
	v541 = v505 & int32(124)
	v544 = v493 + v541 + int32(2)
	v549 = v541
	goto L162
L160:
	;
	v580 = int32(0)
	v582 = v502
	goto L161
L161:
	;
	v590 = v248 + v582
	v594 = v580
	v600 = v534
	goto L166
L162:
	;
	v559 = v549 - int32(4)
	if v559 != 0 {
		v549 = v559
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v544-int32(4))), 0, 4)))
	v569 = int32(8)
	v573 = int32(base.Ui32((v563^base.I32_rotr(v563, int32(16)))&int32(-16711936))>>(uint(v569)%32)) ^ base.I32_rotr(v563, v569)
	if v534 == int32(0) {
		v615 = v573
		goto L158
	} else {
		goto L165
	}
L164:
	;
	goto L163
L165:
	;
	v580 = v573
	v582 = v544
	goto L161
L166:
	;
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 1))))
	v606 = v603 | v594<<(uint(int32(8))%32)
	v607 = int32(1)
	v610 = v600 - v607
	if v610 != 0 {
		v590 = v590 + v607
		v594 = v606
		v600 = v610
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v615 = v606
	goto L158
L168:
	;
	goto L167
L169:
	;
	if base.Ui32(v628) < base.Ui32(v633) {
		v668 = v490
		goto L138
	} else {
		goto L170
	}
L170:
	;
	v644 = v628
	v646 = v630
	goto L143
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4))) = v644
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = v646
	v668 = v644
	goto L138
L172:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v674 = v672 + v673
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v674
	v676 = v674 - v476
	v677 = F_wolfSSL_Malloc(m, v676)
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L20
	} else {
		goto L173
	}
L173:
	;
	if v677 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v970 = int32(-125)
	goto L95
L175:
	;
	goto L176
L176:
	;
	if v676 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	base.MemoryCopy(m, v677, v248+v476, v676)
	goto L179
L178:
	;
	goto L179
L179:
	;
	v684 = int32(-140)
	v690 = int32(0)
	v691 = m.G0
	v693 = v691 - int32(96)
	m.G0 = v693
	base.MemoryFill(m, v693, v690, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 44, 4))) = int32(1)
	v702 = F_GetASN_Items(m, int32(15940256), v693, int32(3), v690, v248, v16+int32(12), v270)
	mBase = m.M
	if v702 == v690 {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v948 != 0 {
		goto L237
	} else {
		goto L238
	}
L181:
	;
	F_wolfSSL_Free(m, v677)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L20
	} else {
		goto L236
	}
L182:
	;
	if v702 < int32(0) {
		v944 = v684
		goto L181
	} else {
		goto L186
	}
L183:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4))) = v705
	goto L185
L184:
	;
	goto L185
L185:
	;
	m.G0 = v693 + int32(96)
	goto L182
L186:
	;
	v714 = v16 + int32(12)
	v717 = int32(0)
	v726 = int32(-140)
	if v248 == v717 {
		v923 = v726
		goto L188
	} else {
		goto L189
	}
L187:
	;
	if v923 < int32(0) {
		v944 = v684
		goto L181
	} else {
		goto L230
	}
L188:
	;
	goto L187
L189:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 4)))
	v731 = v729 + int32(1)
	if base.Ui32(v270) < base.Ui32(v731) {
		v923 = v726
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v729)), 0, 1))))
	if v734 != int32(3) {
		v923 = v726
		goto L188
	} else {
		goto L191
	}
L191:
	;
	v737 = v729 + int32(2)
	if base.Ui32(v270) < base.Ui32(v737) {
		v923 = v726
		goto L188
	} else {
		goto L192
	}
L192:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v731)), 0, 1))))
	v741 = base.I32_extend8_s(v740)
	if int32(0) <= v741 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	if base.Ui32(v270) < base.Ui32(v885+v887) {
		v923 = v726
		goto L188
	} else {
		goto L221
	}
L194:
	;
	v885 = v740
	v887 = v737
	goto L193
L195:
	;
	goto L196
L196:
	;
	v745 = v740 & int32(127)
	if v741 != int32(-128) {
		goto L200
	} else {
		goto L201
	}
L197:
	;
	if v868 < int32(0) {
		v923 = v726
		goto L188
	} else {
		goto L219
	}
L198:
	;
	v768 = int32(3)
	v769 = v740 & v768
	if base.Ui32(v768) <= base.Ui32(v745-int32(1)) {
		goto L209
	} else {
		goto L210
	}
L199:
	;
	v764 = v729 + int32(3)
	if base.Ui32(v270) < base.Ui32(v764) {
		v923 = v726
		goto L188
	} else {
		goto L207
	}
L200:
	;
	if v745 == int32(1) {
		goto L199
	} else {
		goto L203
	}
L201:
	;
	v758 = v717
	goto L202
L202:
	;
	v759 = v737 + v745
	if base.Ui32(v270) < base.Ui32(v759) {
		v923 = v726
		goto L188
	} else {
		goto L205
	}
L203:
	;
	if base.Ui32(int32(4)) < base.Ui32(v745) {
		v923 = v726
		goto L188
	} else {
		goto L204
	}
L204:
	;
	v758 = int32(1) << (uint(v745<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L202
L205:
	;
	if v745 != 0 {
		v766 = v758
		v767 = v759
		goto L198
	} else {
		goto L206
	}
L206:
	;
	v868 = int32(0)
	v870 = v737
	v873 = v758
	goto L197
L207:
	;
	v766 = int32(128)
	v767 = v764
	goto L198
L208:
	;
	v868 = v854
	v870 = v767
	v873 = v766
	goto L197
L209:
	;
	v776 = v740 & int32(124)
	v779 = v729 + v776 + int32(2)
	v785 = v776
	goto L212
L210:
	;
	v817 = int32(0)
	v819 = v737
	goto L211
L211:
	;
	v832 = v817
	v833 = v248 + v819
	v838 = v769
	goto L216
L212:
	;
	v795 = v785 - int32(4)
	if v795 != 0 {
		v785 = v795
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v779-int32(4))), 0, 4)))
	v805 = int32(8)
	v809 = int32(base.Ui32((v799^base.I32_rotr(v799, int32(16)))&int32(-16711936))>>(uint(v805)%32)) ^ base.I32_rotr(v799, v805)
	if v769 == int32(0) {
		v854 = v809
		goto L208
	} else {
		goto L215
	}
L214:
	;
	goto L213
L215:
	;
	v817 = v809
	v819 = v779
	goto L211
L216:
	;
	v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 1))))
	v844 = v841 | v832<<(uint(int32(8))%32)
	v845 = int32(1)
	v848 = v838 - v845
	if v848 != 0 {
		v832 = v844
		v833 = v833 + v845
		v838 = v848
		goto L216
	} else {
		goto L218
	}
L217:
	;
	v854 = v844
	goto L208
L218:
	;
	goto L217
L219:
	;
	if base.Ui32(v868) < base.Ui32(v873) {
		v923 = v726
		goto L188
	} else {
		goto L220
	}
L220:
	;
	v885 = v868
	v887 = v870
	goto L193
L221:
	;
	if v885 != 0 {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4))) = v885
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 4))) = v887
	v923 = v885
	goto L188
L223:
	;
	goto L222
L224:
	;
	goto L225
L225:
	;
	goto L229
L229:
	;
	goto L222
L230:
	;
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if base.Ui32(v270) <= base.Ui32(v927) {
		v944 = v684
		goto L181
	} else {
		goto L231
	}
L231:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v929 <= int32(0) {
		v944 = v684
		goto L181
	} else {
		goto L232
	}
L232:
	;
	v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v927)), 0, 1))))
	if v933 != 0 {
		v944 = v684
		goto L181
	} else {
		goto L233
	}
L233:
	;
	v934 = int32(1)
	v935 = v929 - v934
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v935
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v927 + v934
	v940 = F_wolfSSL_Malloc(m, v935)
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L20
	} else {
		goto L234
	}
L234:
	;
	if v940 != 0 {
		goto L180
	} else {
		goto L235
	}
L235:
	;
	v944 = int32(-125)
	goto L181
L236:
	;
	v970 = v944
	goto L95
L237:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	base.MemoryCopy(m, v940, v248+v949, v948)
	goto L239
L238:
	;
	goto L239
L239:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v953 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	F_wolfSSL_Free(m, v953)
	mBase = m.M
	v955 = m.ExcPending
	if v955 != 0 {
		goto L20
	} else {
		goto L243
	}
L241:
	;
	goto L242
L242:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v958 != 0 {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(0)
	goto L242
L244:
	;
	F_wolfSSL_Free(m, v958)
	mBase = m.M
	v960 = m.ExcPending
	if v960 != 0 {
		goto L20
	} else {
		goto L247
	}
L245:
	;
	goto L246
L246:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 264, 4))) = v676
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 272, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 268, 4))) = v952
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v940
	v966 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 260, 4))) = v966
	v970 = v966
	goto L95
L247:
	;
	goto L246
L248:
	;
	v977 = v970
	v978 = v248
	goto L52
L249:
	;
	v987 = F_wc_FreeRng(m, v16+int32(16))
	mBase = m.M
	v988 = m.ExcPending
	if v988 != 0 {
		goto L20
	} else {
		goto L250
	}
L250:
	;
	v995 = v977
	goto L1
L251:
	;
	v995 = int32(0)
	goto L1
}
func F_wolfSSL_X509_EXTENSION_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(132))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(132))
		} else {
		}
		return v3
	}
}
func F_wolfSSL_X509_NAME_add_entry_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v8 = int32(0)
	if l3 == v8 {
		v30 = v8
		return v30
	} else {
		v12 = F_wolfSSL_Malloc(m, int32(20))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 == int32(0) {
				v30 = v8
				return v30
			} else {
				v18 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v18
				v20, v20__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v12, v18, v20, v20__h)
				F_wolfssl_x509_name_entry_set(m, v12, l1, l2, l3, l4)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v25 = F_wolfSSL_X509_NAME_add_entry(m, l0, v12, l5, v12)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						F_wolfSSL_X509_NAME_ENTRY_free(m, v12)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							v30 = v25
							return v30
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_NAME_copy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	v5 = int32(-173)
	if l0 == int32(0) {
		v195 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v195
L2:
	;
	if l1 == int32(0) {
		v195 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v10 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v27 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = v13
	goto L4
L6:
	;
	goto L7
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = F_wolfSSL_Malloc(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v15
	if v15 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(1)
	v26 = v15
	goto L4
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryCopy(m, v26, v28, v27)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v33 = int32(0)
	v37 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(596), v33, l0)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	if v42 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	if v37 == int32(0) {
		v195 = v33
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	if v52 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v48 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(616), int32(1), l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L8
	} else {
		goto L23
	}
L23:
	;
	if v48 != 0 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	return int32(0)
L25:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4)))
	if v62 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v58 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(636), int32(2), l0)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	if v58 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	return int32(0)
L29:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	if v72 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v68 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(656), int32(3), l0)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L8
	} else {
		goto L31
	}
L31:
	;
	if v68 != 0 {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	return int32(0)
L33:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	if v82 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v78 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(676), int32(4), l0)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L8
	} else {
		goto L35
	}
L35:
	;
	if v78 != 0 {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	return int32(0)
L37:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	if v92 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v88 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(696), int32(5), l0)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L8
	} else {
		goto L39
	}
L39:
	;
	if v88 != 0 {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	return int32(0)
L41:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	if v102 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v98 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(716), int32(6), l0)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L8
	} else {
		goto L43
	}
L43:
	;
	if v98 != 0 {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	return int32(0)
L45:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4)))
	if v112 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v108 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(736), int32(7), l0)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L8
	} else {
		goto L47
	}
L47:
	;
	if v108 != 0 {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	return int32(0)
L49:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	if v122 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v118 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(756), int32(8), l0)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L8
	} else {
		goto L51
	}
L51:
	;
	if v118 != 0 {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	return int32(0)
L53:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v132 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v128 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(776), int32(9), l0)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L8
	} else {
		goto L55
	}
L55:
	;
	if v128 != 0 {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	return int32(0)
L57:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4)))
	if v142 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v138 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(796), int32(10), l0)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L8
	} else {
		goto L59
	}
L59:
	;
	if v138 != 0 {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	return int32(0)
L61:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
	if v152 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v148 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(816), int32(11), l0)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L8
	} else {
		goto L63
	}
L63:
	;
	if v148 != 0 {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	return int32(0)
L65:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 868, 4)))
	if v162 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v158 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(836), int32(12), l0)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L8
	} else {
		goto L67
	}
L67:
	;
	if v158 != 0 {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	return int32(0)
L69:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4)))
	if v172 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v168 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(856), int32(13), l0)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L8
	} else {
		goto L71
	}
L71:
	;
	if v168 != 0 {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	return int32(0)
L73:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4)))
	if v182 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v178 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(876), int32(14), l0)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L8
	} else {
		goto L75
	}
L75:
	;
	if v178 != 0 {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	return int32(0)
L77:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 592, 4))) = v192
	v195 = int32(1)
	goto L1
L78:
	;
	v188 = F_wolfSSL_X509_NAME_add_entry(m, l1, l0+int32(896), int32(15), l0)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L8
	} else {
		goto L79
	}
L79:
	;
	if v188 != 0 {
		goto L77
	} else {
		goto L80
	}
L80:
	;
	return int32(0)
}
func F_wolfSSL_X509_NAME_free(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	F_FreeX509Name(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if l0 != 0 {
			F_wolfSSL_Free(m, l0)
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F_wolfSSL_X509_NAME_print_ex_fp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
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
	var v30 int32
	_ = v30
	v5 = int32(0)
	v8 = F_wolfSSL_BIO_new(m, int32(18530588))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			return int32(0)
		} else {
			if l0 == int32(0) {
				v28 = v5
				v29 = F_wolfSSL_BIO_free(m, v8)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					return v28
				}
			} else {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 1))))
				if v18 != int32(6) {
					v28 = v5
					v29 = F_wolfSSL_BIO_free(m, v8)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						return v28
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l0
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 81, 1))))
					v24 = v22 & int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 81, 1))) = uint8(v24)
					v26 = F_wolfSSL_X509_NAME_print_ex(m, v8, l1, l2, l3)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						v28 = v26
						v29 = F_wolfSSL_BIO_free(m, v8)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							return v28
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_REVOKED_get_ext(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v3 = int32(0)
	if l0 == v3 {
		v37 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v37
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v7 == int32(0) {
		v37 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(0) < l1 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v12 = v7
	v13 = l1
	goto L7
L5:
	;
	v25 = v7
	goto L6
L6:
	;
	v30 = v25 + int32(4)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	if v31 == int32(5) {
		v37 = v30
		goto L1
	} else {
		goto L14
	}
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if v16 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v16 == int32(0) {
		v37 = v3
		goto L1
	} else {
		goto L13
	}
L9:
	;
	v17 = int32(1)
	if base.Ui32(v17) < base.Ui32(v13) {
		v12 = v16
		v13 = v13 - v17
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	goto L11
L13:
	;
	v25 = v16
	goto L6
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v37 = v34
	goto L1
}
func F_wolfSSL_X509_REVOKED_get_serial_number(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	v6 = int32(-173)
	if l0 == int32(0) {
		v25 = v6
	} else {
		if l2 == int32(0) {
			v25 = v6
		} else {
			if l1 == int32(0) {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v22
				v25 = int32(1)
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v15 < v14 {
					v25 = int32(-132)
				} else {
					if v14 == int32(0) {
					} else {
						base.MemoryCopy(m, l1, l0, v14)
					}
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v22
					v25 = int32(1)
				}
			}
		}
	}
	return v25
}
func F_wolfSSL_X509_STORE_CTX_get_chain(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		return v6
	}
}
func F_wolfSSL_X509_STORE_CTX_new(m *base.Module) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_wolfSSL_X509_STORE_CTX_new_ex(m, int32(0))
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}
func F_wolfSSL_X509_STORE_set_flags(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	v3 = int32(0)
	v6, v6__h = 0x0, 0x0
	if l0 == v3 {
		return int32(0)
	} else {
		if l1&int32(3) == int32(0) {
			v79 = int32(1)
			if l1&int32(524288) != 0 {
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4))) = v83 | int32(524288)
			} else {
			}
			return v79
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v16 == int32(0) {
				v79 = int32(-173)
				if l1&int32(524288) != 0 {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4))) = v83 | int32(524288)
				} else {
				}
				return v79
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
				if v20 != 0 {
					v65 = int32(1)
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 1))))
					v68 = v66 | v65
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 1))) = uint8(v68)
					if l1&v65 == int32(0) {
						v79 = v65
					} else {
						v75 = v66 | int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 1))) = uint8(v75)
						v79 = v65
					}
					if l1&int32(524288) != 0 {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4))) = v83 | int32(524288)
					} else {
					}
					return v79
				} else {
					v22 = F_wolfSSL_Malloc(m, int32(44))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v22
						if v22 == int32(0) {
							v79 = int32(-125)
							if l1&int32(524288) != 0 {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4))) = v83 | int32(524288)
							} else {
							}
							return v79
						} else {
							v30 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v30
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = int64(0)
							v34, v34__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v22, int32(16), v34, v34__h)
							base.Simd_p_v128_store(m, v22, v30, v6, v6__h)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
							if v16 != 0 {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
								v43 = v41
							} else {
								v43 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 4))) = v43
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 8))) = int64(0)
							v51 = F_wc_InitMutex(m, v39+int32(12))
							mBase = m.M
							if v51 != 0 {
								v55 = int32(-106)
							} else {
								v52 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4))) = v52
								v55 = v52
							}
							if v55 == int32(0) {
								v65 = int32(1)
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 1))))
								v68 = v66 | v65
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 1))) = uint8(v68)
								if l1&v65 == int32(0) {
									v79 = v65
								} else {
									v75 = v66 | int32(3)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 1))) = uint8(v75)
									v79 = v65
								}
								if l1&int32(524288) != 0 {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4))) = v83 | int32(524288)
								} else {
								}
								return v79
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
								F_FreeCRL(m, v58, int32(1))
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = int32(0)
									v79 = v3
									if l1&int32(524288) != 0 {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4))) = v83 | int32(524288)
									} else {
									}
									return v79
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_VERIFY_PARAM_inherit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v15 = v13 | v14
	if v15&int32(8) != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v15&int32(16) != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v22 = int32(2)
	v23 = v15 & v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v25&v22 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	if v15&int32(4) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L9:
	;
	v106 = int32(284)
	v107 = l0 + v106
	goto L45
L10:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
	if v92 == int32(0) {
		goto L8
	} else {
		goto L40
	}
L11:
	;
	v46 = int32(0)
	v48 = l1 + int32(24)
	v49 = F_strlen(m, v48)
	mBase = m.M
	if v49 == v46 {
		v81 = v46
		goto L22
	} else {
		goto L23
	}
L12:
	;
	v28 = v23
	goto L14
L13:
	;
	v28 = int32(1)
	goto L14
L14:
	;
	if v28 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v25 & int32(-3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v29
	if v23 != 0 {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v35 == int32(0) {
		goto L10
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v38 == int32(0) {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	if v15&int32(1) == int32(0) {
		goto L10
	} else {
		goto L21
	}
L21:
	;
	goto L11
L22:
	;
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v81)), 24, 1))) = uint8(v84)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v86
	if v23 != 0 {
		goto L9
	} else {
		goto L39
	}
L23:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v48-int32(1))), 0, 1))))
	if v55 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v71 = l0 + int32(24)
	if v69 != 0 {
		goto L35
	} else {
		goto L36
	}
L25:
	;
	v56 = int32(255)
	if base.Ui32(v56) <= base.Ui32(v49) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v60 = int32(255)
	v62 = v49 - int32(1)
	if base.Ui32(v60) <= base.Ui32(v62) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v59 = v56
	goto L30
L29:
	;
	v59 = v49
	goto L30
L30:
	;
	v69 = v59
	goto L24
L31:
	;
	v65 = v60
	goto L33
L32:
	;
	v65 = v62
	goto L33
L33:
	;
	if v62 == int32(0) {
		v81 = v65
		goto L22
	} else {
		goto L34
	}
L34:
	;
	v69 = v65
	goto L24
L35:
	;
	base.MemoryCopy(m, v71, v48, v69)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v74 = int32(256) - v69
	if v74 == int32(0) {
		v81 = v69
		goto L22
	} else {
		goto L38
	}
L38:
	;
	base.MemoryFill(m, v71+v69, int32(0), v74)
	v81 = v69
	goto L22
L39:
	;
	goto L10
L40:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
	if v95 == int32(0) {
		goto L9
	} else {
		goto L41
	}
L41:
	;
	if v15&int32(1) == int32(0) {
		goto L8
	} else {
		goto L42
	}
L42:
	;
	goto L9
L43:
	;
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v152)
	goto L8
L45:
	;
	goto L46
L46:
	;
	goto L48
L48:
	;
	goto L49
L49:
	;
	v127 = int32(0)
	goto L51
L50:
	;
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))) = uint8(v143)
	goto L43
L51:
	;
	v131 = v107 + v127
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v106+v127)), 0, 1))))
	if v133 == int32(0) {
		goto L50
	} else {
		goto L53
	}
L52:
	;
	v141 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v138)), 0, 1))) = uint8(v141)
	goto L43
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))) = uint8(v133)
	v138 = v127 + int32(1)
	if int32(45) != v138 {
		v127 = v138
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v166 | v167
	goto L1
L56:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v166 = v162
	goto L55
L57:
	;
	goto L58
L58:
	;
	v163 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v163
	v166 = v163
	goto L55
}
func F_wolfSSL_X509_d2i(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_X509_d2i_ex(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_X509_get_authorityKeyID(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v4 = int32(0)
	if l0 == v4 {
		return int32(0)
	} else {
		v11 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
		if v11 < int32(0) {
			if l2 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v15 = v14
			} else {
				v15 = v4
			}
			v16 = m.G0
			v18 = v16 - int32(16)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
			if base.Ui32(v21) <= base.Ui32(v15) {
				v23 = int32(-1)
			} else {
				v23 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v23
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			v33 = v32
			v34 = v21&v25 | v15&(v27^int32(-1))
		} else {
			v33 = v4
			v34 = v4
		}
		if l1 == int32(0) {
			return v33
		} else {
			if l2 == int32(0) {
				return v33
			} else {
				if v33 == int32(0) {
					return v33
				} else {
					if v34 <= int32(0) {
						return v33
					} else {
						if v34 != 0 {
							base.MemoryCopy(m, l1, v33, v34)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v34
						return l1
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_get_ext_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v39 int32
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v272 int32
	_ = v272
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v641 int32
	_ = v641
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v713, v713__h uint64
	_, _ = v713, v713__h
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v731 int32
	_ = v731
	var v766 int32
	_ = v766
	var v774 int32
	_ = v774
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v789 int32
	_ = v789
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v823 int32
	_ = v823
	var v830 int32
	_ = v830
	var v839 int32
	_ = v839
	var v848 int32
	_ = v848
	var v853 int32
	_ = v853
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v888 int32
	_ = v888
	var v893 int32
	_ = v893
	var v901 int32
	_ = v901
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(1440)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1436, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1428, 4))) = v4
	v20 = int32(-1)
	if l0 == v4 {
		v901 = v20
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(1440)
	return v901
L2:
	;
	if l2 < int32(-1) {
		v901 = v20
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = F_wolfSSL_X509_get_ext_count(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v25 <= l2 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v901 = v20
	goto L1
L7:
	;
	goto L8
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v30 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v901 = v20
	goto L1
L10:
	;
	goto L11
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v33 == int32(0) {
		v901 = v20
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v37 = int32(0)
	v38, v38__h = 0x0, 0x0
	if v14 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v74 = int32(0)
	v76 = F_ParseCert(m, v14, int32(6), v74, v74)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L4
	} else {
		goto L18
	}
L14:
	;
	v39 = int32(0)
	base.MemoryFill(m, v14, v39, int32(1420))
	v42, v42__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(1272), v42, v42__h)
	v45 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1148, 1))) = uint8(v45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1136, 1))) = uint8(v45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1124, 1))) = uint8(v45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1112, 1))) = uint8(v45)
	v53 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1100, 1))) = uint8(v53)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1088, 1))) = uint8(v45)
	v57 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1006, 2))) = uint16(v57)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 856, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 852, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 844, 4))) = v33
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 1))) = uint8(v45)
	base.Simd_p_v128_store(m, v14, int32(1256), v38, v38__h)
	base.Simd_p_v128_store(m, v14, int32(1288), v38, v38__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1304, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1252, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1276, 4))) = int32(-2)
	goto L16
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	F_FreeDecodedCert(m, v14)
	mBase = m.M
	v893 = m.ExcPending
	if v893 != 0 {
		goto L4
	} else {
		goto L205
	}
L18:
	;
	if v76 < int32(0) {
		v888 = v20
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 896, 4)))
	if v80 == int32(0) {
		v888 = v20
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 900, 4)))
	if v83 == int32(0) {
		v888 = v20
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1428, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1428, 4))) = v86 + int32(1)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v80)), 0, 1))))
	if v91 != int32(163) {
		v888 = v20
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v95 = v14 + int32(1428)
	v97 = v14 + int32(1436)
	v98 = int32(0)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = v98
	v109 = int32(-132)
	v111 = v106 + int32(1)
	if base.Ui32(v83) < base.Ui32(v111) {
		v272 = v109
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v290 < int32(0) {
		v888 = v20
		goto L17
	} else {
		goto L60
	}
L24:
	;
	v290 = v272
	goto L23
L25:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v106)), 0, 1))))
	v115 = base.I32_extend8_s(v114)
	if int32(0) <= v115 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if base.Ui32(v83) < base.Ui32(v250+v253) {
		v272 = int32(-132)
		goto L24
	} else {
		goto L56
	}
L27:
	;
	v250 = v114
	v253 = v111
	goto L26
L28:
	;
	goto L29
L29:
	;
	v119 = v114 & int32(127)
	if v115 != int32(-128) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v242 = int32(-140)
	if v234 < int32(0) {
		v272 = v242
		goto L24
	} else {
		goto L54
	}
L31:
	;
	v143 = int32(3)
	v144 = v114 & v143
	if base.Ui32(v143) <= base.Ui32(v119-int32(1)) {
		goto L44
	} else {
		goto L45
	}
L32:
	;
	v139 = v106 + int32(2)
	if base.Ui32(v83) < base.Ui32(v139) {
		v272 = v109
		goto L24
	} else {
		goto L42
	}
L33:
	;
	if v119 == int32(1) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	v133 = v98
	goto L35
L35:
	;
	v134 = v111 + v119
	if base.Ui32(v83) < base.Ui32(v134) {
		v272 = v109
		goto L24
	} else {
		goto L40
	}
L36:
	;
	if base.Ui32(int32(4)) < base.Ui32(v119) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v290 = int32(-140)
	goto L23
L38:
	;
	goto L39
L39:
	;
	v133 = int32(1) << (uint(v119<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L35
L40:
	;
	if v119 != 0 {
		v141 = v133
		v142 = v134
		goto L31
	} else {
		goto L41
	}
L41:
	;
	v234 = int32(0)
	v237 = v111
	v240 = v133
	goto L30
L42:
	;
	v141 = int32(128)
	v142 = v139
	goto L31
L43:
	;
	v234 = v222
	v237 = v142
	v240 = v141
	goto L30
L44:
	;
	v151 = v114 & int32(124)
	v154 = v106 + v151 + int32(1)
	v159 = v151
	goto L47
L45:
	;
	v189 = int32(0)
	v192 = v111
	goto L46
L46:
	;
	v202 = v189
	v203 = v80 + v192
	v204 = v144
	goto L51
L47:
	;
	v168 = v159 - int32(4)
	if v168 != 0 {
		v159 = v168
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v154-int32(4))), 0, 4)))
	v178 = int32(8)
	v182 = int32(base.Ui32((v172^base.I32_rotr(v172, int32(16)))&int32(-16711936))>>(uint(v178)%32)) ^ base.I32_rotr(v172, v178)
	if v144 == int32(0) {
		v222 = v182
		goto L43
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v189 = v182
	v192 = v154
	goto L46
L51:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	v213 = v210 | v202<<(uint(int32(8))%32)
	v214 = int32(1)
	v217 = v204 - v214
	if v217 != 0 {
		v202 = v213
		v203 = v203 + v214
		v204 = v217
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v222 = v213
	goto L43
L53:
	;
	goto L52
L54:
	;
	if base.Ui32(v234) < base.Ui32(v240) {
		v272 = v242
		goto L24
	} else {
		goto L55
	}
L55:
	;
	v250 = v234
	v253 = v237
	goto L26
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v253
	if v250 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v290 = int32(0)
	goto L23
L58:
	;
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = v250
	v272 = v250
	goto L24
L60:
	;
	v294 = v14 + int32(1428)
	v297 = int32(0)
	v306 = int32(-140)
	if v80 == v297 {
		v484 = v306
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v484 < int32(0) {
		v888 = v20
		goto L17
	} else {
		goto L96
	}
L62:
	;
	goto L61
L63:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v311 = v309 + int32(1)
	if base.Ui32(v83) < base.Ui32(v311) {
		v484 = v306
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v309)), 0, 1))))
	if v314 != int32(48) {
		v484 = v306
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v318 = v309 + int32(2)
	if base.Ui32(v83) < base.Ui32(v318) {
		v484 = v306
		goto L62
	} else {
		goto L66
	}
L66:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v311)), 0, 1))))
	v322 = base.I32_extend8_s(v321)
	if int32(0) <= v322 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if base.Ui32(v83) < base.Ui32(v460+v462) {
		v484 = v306
		goto L62
	} else {
		goto L95
	}
L68:
	;
	v460 = v321
	v462 = v318
	goto L67
L69:
	;
	goto L70
L70:
	;
	v326 = v321 & int32(127)
	if v322 != int32(-128) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	if v444 < int32(0) {
		v484 = v306
		goto L62
	} else {
		goto L93
	}
L72:
	;
	v349 = int32(3)
	v350 = v321 & v349
	if base.Ui32(v349) <= base.Ui32(v326-int32(1)) {
		goto L83
	} else {
		goto L84
	}
L73:
	;
	v345 = v309 + int32(3)
	if base.Ui32(v83) < base.Ui32(v345) {
		v484 = v306
		goto L62
	} else {
		goto L81
	}
L74:
	;
	if v326 == int32(1) {
		goto L73
	} else {
		goto L77
	}
L75:
	;
	v339 = v297
	goto L76
L76:
	;
	v340 = v318 + v326
	if base.Ui32(v83) < base.Ui32(v340) {
		v484 = v306
		goto L62
	} else {
		goto L79
	}
L77:
	;
	if base.Ui32(int32(4)) < base.Ui32(v326) {
		v484 = v306
		goto L62
	} else {
		goto L78
	}
L78:
	;
	v339 = int32(1) << (uint(v326<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L76
L79:
	;
	if v326 != 0 {
		v347 = v339
		v348 = v340
		goto L72
	} else {
		goto L80
	}
L80:
	;
	v444 = int32(0)
	v446 = v318
	v449 = v339
	goto L71
L81:
	;
	v347 = int32(128)
	v348 = v345
	goto L72
L82:
	;
	v444 = v431
	v446 = v348
	v449 = v347
	goto L71
L83:
	;
	v357 = v321 & int32(124)
	v360 = v309 + v357 + int32(2)
	v365 = v357
	goto L86
L84:
	;
	v396 = int32(0)
	v398 = v318
	goto L85
L85:
	;
	v406 = v80 + v398
	v410 = v396
	v416 = v350
	goto L90
L86:
	;
	v375 = v365 - int32(4)
	if v375 != 0 {
		v365 = v375
		goto L86
	} else {
		goto L88
	}
L87:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v360-int32(4))), 0, 4)))
	v385 = int32(8)
	v389 = int32(base.Ui32((v379^base.I32_rotr(v379, int32(16)))&int32(-16711936))>>(uint(v385)%32)) ^ base.I32_rotr(v379, v385)
	if v350 == int32(0) {
		v431 = v389
		goto L82
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v396 = v389
	v398 = v360
	goto L85
L90:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	v422 = v419 | v410<<(uint(int32(8))%32)
	v423 = int32(1)
	v426 = v416 - v423
	if v426 != 0 {
		v406 = v406 + v423
		v410 = v422
		v416 = v426
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v431 = v422
	goto L82
L92:
	;
	goto L91
L93:
	;
	if base.Ui32(v444) < base.Ui32(v449) {
		v484 = v306
		goto L62
	} else {
		goto L94
	}
L94:
	;
	v460 = v444
	v462 = v446
	goto L67
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(1436))), 0, 4))) = v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))) = v462
	v484 = v460
	goto L62
L96:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1428, 4)))
	if base.Ui32(v83) <= base.Ui32(v488) {
		v888 = v20
		goto L17
	} else {
		goto L97
	}
L97:
	;
	v499 = v4
	goto L98
L98:
	;
	v501 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1432, 4))) = v501
	v504 = v14 + int32(1428)
	v516 = int32(-140)
	if v80 == v501 {
		v694 = v516
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v888 = v20
	goto L17
L100:
	;
	if v694 < int32(0) {
		v888 = v20
		goto L17
	} else {
		goto L135
	}
L101:
	;
	goto L100
L102:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	v521 = v519 + int32(1)
	if base.Ui32(v83) < base.Ui32(v521) {
		v694 = v516
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v519)), 0, 1))))
	if v524 != int32(48) {
		v694 = v516
		goto L101
	} else {
		goto L104
	}
L104:
	;
	v528 = v519 + int32(2)
	if base.Ui32(v83) < base.Ui32(v528) {
		v694 = v516
		goto L101
	} else {
		goto L105
	}
L105:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v521)), 0, 1))))
	v532 = base.I32_extend8_s(v531)
	if int32(0) <= v532 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if base.Ui32(v83) < base.Ui32(v670+v672) {
		v694 = v516
		goto L101
	} else {
		goto L134
	}
L107:
	;
	v670 = v531
	v672 = v528
	goto L106
L108:
	;
	goto L109
L109:
	;
	v536 = v531 & int32(127)
	if v532 != int32(-128) {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	if v654 < int32(0) {
		v694 = v516
		goto L101
	} else {
		goto L132
	}
L111:
	;
	v559 = int32(3)
	v560 = v531 & v559
	if base.Ui32(v559) <= base.Ui32(v536-int32(1)) {
		goto L122
	} else {
		goto L123
	}
L112:
	;
	v555 = v519 + int32(3)
	if base.Ui32(v83) < base.Ui32(v555) {
		v694 = v516
		goto L101
	} else {
		goto L120
	}
L113:
	;
	if v536 == int32(1) {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	v549 = v501
	goto L115
L115:
	;
	v550 = v528 + v536
	if base.Ui32(v83) < base.Ui32(v550) {
		v694 = v516
		goto L101
	} else {
		goto L118
	}
L116:
	;
	if base.Ui32(int32(4)) < base.Ui32(v536) {
		v694 = v516
		goto L101
	} else {
		goto L117
	}
L117:
	;
	v549 = int32(1) << (uint(v536<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L115
L118:
	;
	if v536 != 0 {
		v557 = v549
		v558 = v550
		goto L111
	} else {
		goto L119
	}
L119:
	;
	v654 = int32(0)
	v656 = v528
	v659 = v549
	goto L110
L120:
	;
	v557 = int32(128)
	v558 = v555
	goto L111
L121:
	;
	v654 = v641
	v656 = v558
	v659 = v557
	goto L110
L122:
	;
	v567 = v531 & int32(124)
	v570 = v519 + v567 + int32(2)
	v575 = v567
	goto L125
L123:
	;
	v606 = int32(0)
	v608 = v528
	goto L124
L124:
	;
	v616 = v80 + v608
	v620 = v606
	v626 = v560
	goto L129
L125:
	;
	v585 = v575 - int32(4)
	if v585 != 0 {
		v575 = v585
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v570-int32(4))), 0, 4)))
	v595 = int32(8)
	v599 = int32(base.Ui32((v589^base.I32_rotr(v589, int32(16)))&int32(-16711936))>>(uint(v595)%32)) ^ base.I32_rotr(v589, v595)
	if v560 == int32(0) {
		v641 = v599
		goto L121
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	v606 = v599
	v608 = v570
	goto L124
L129:
	;
	v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 1))))
	v632 = v629 | v620<<(uint(int32(8))%32)
	v633 = int32(1)
	v636 = v626 - v633
	if v636 != 0 {
		v616 = v616 + v633
		v620 = v632
		v626 = v636
		goto L129
	} else {
		goto L131
	}
L130:
	;
	v641 = v632
	goto L121
L131:
	;
	goto L130
L132:
	;
	if base.Ui32(v654) < base.Ui32(v659) {
		v694 = v516
		goto L101
	} else {
		goto L133
	}
L133:
	;
	v670 = v654
	v672 = v656
	goto L106
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(1436))), 0, 4))) = v670
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4))) = v672
	v694 = v670
	goto L101
L135:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1428, 4)))
	v704 = int32(0)
	v705 = m.G0
	v707 = v705 - int32(32)
	m.G0 = v707
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 24, 4))) = v704
	v713, v713__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v707, v704, v713, v713__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 16, 4))) = int32(6)
	v720 = F_GetASN_Items(m, int32(15938354), v707, int32(1), v704, v80, v14+int32(1428), v83)
	mBase = m.M
	if v720 == v704 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if v720 < int32(0) {
		v888 = v20
		goto L17
	} else {
		goto L140
	}
L137:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(1432))), 0, 4))) = v723
	goto L139
L138:
	;
	goto L139
L139:
	;
	m.G0 = v707 + int32(32)
	goto L136
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1428, 4))) = v698
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1432, 4)))
	if v731 <= int32(2145394089) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	if v499 <= l2 {
		goto L178
	} else {
		goto L179
	}
L142:
	;
	v766 = int32(0)
	goto L167
L143:
	;
	if v731 <= int32(2145000873) {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	goto L145
L145:
	;
	if v731 <= int32(2146311593) {
		goto L154
	} else {
		goto L155
	}
L146:
	;
	if v731 == int32(67109166) {
		v806 = v731
		goto L141
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	if v731 == int32(2145000874) {
		v806 = v731
		goto L141
	} else {
		goto L151
	}
L149:
	;
	if v731 != int32(2143886762) {
		goto L142
	} else {
		goto L150
	}
L150:
	;
	v806 = v731
	goto L141
L151:
	;
	if v731 == int32(2145131946) {
		v806 = v731
		goto L141
	} else {
		goto L152
	}
L152:
	;
	if v731 != int32(2145328554) {
		goto L142
	} else {
		goto L153
	}
L153:
	;
	v806 = v731
	goto L141
L154:
	;
	if v731 == int32(2145394090) {
		v806 = v731
		goto L141
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	if v731 == int32(2146311594) {
		v806 = v731
		goto L141
	} else {
		goto L160
	}
L157:
	;
	if v731 == int32(2145459626) {
		v806 = v731
		goto L141
	} else {
		goto L158
	}
L158:
	;
	if v731 != int32(2146180522) {
		goto L142
	} else {
		goto L159
	}
L159:
	;
	v806 = v731
	goto L141
L160:
	;
	if v731 == int32(2146442666) {
		v806 = v731
		goto L141
	} else {
		goto L161
	}
L161:
	;
	if v731 == int32(2146508202) {
		v806 = v731
		goto L141
	} else {
		goto L162
	}
L162:
	;
	goto L142
L163:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 4)))
	v806 = v802
	goto L141
L164:
	;
	v801 = v766 + int32(18527236)
	goto L163
L165:
	;
	v801 = v766 + int32(18527256)
	goto L163
L166:
	;
	v801 = v766 + int32(18527276)
	goto L163
L167:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(18527220))), 0, 4)))
	if v731 != v774 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	v801 = v766 + int32(18527216)
	goto L163
L169:
	;
	if v766 == int32(2160) {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	goto L171
L171:
	;
	goto L168
L172:
	;
	v806 = int32(-1)
	goto L141
L173:
	;
	goto L174
L174:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(18527240))), 0, 4)))
	if v781 == v731 {
		goto L164
	} else {
		goto L175
	}
L175:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(18527260))), 0, 4)))
	if v785 == v731 {
		goto L165
	} else {
		goto L176
	}
L176:
	;
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(18527280))), 0, 4)))
	if v789 == v731 {
		goto L166
	} else {
		goto L177
	}
L177:
	;
	v766 = v766 + int32(80)
	goto L167
L178:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1436, 4)))
	v878 = v877 + v698
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1428, 4))) = v878
	if base.Ui32(v878) < base.Ui32(v83) {
		v499 = v499 + int32(1)
		goto L98
	} else {
		goto L204
	}
L179:
	;
	if v806 <= int32(2146180521) {
		goto L184
	} else {
		goto L185
	}
L180:
	;
	if v871 == int32(0) {
		goto L178
	} else {
		goto L202
	}
L181:
	;
	v866 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v871 = int32(base.Ui32(v866)>>(uint(int32(2))%32)) & int32(1)
	goto L180
L182:
	;
	v861 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v871 = int32(base.Ui32(v861)>>(uint(int32(4))%32)) & int32(1)
	goto L180
L183:
	;
	v858 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v871 = int32(base.Ui32(v858) >> (uint(int32(15)) % 32))
	goto L180
L184:
	;
	if v806 <= int32(2145131945) {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	if v806 <= int32(2146442665) {
		goto L195
	} else {
		goto L196
	}
L187:
	;
	if v806 == int32(67109166) {
		goto L181
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	if v806 == int32(2145131946) {
		goto L183
	} else {
		goto L192
	}
L190:
	;
	if v806 != int32(2145000874) {
		goto L178
	} else {
		goto L191
	}
L191:
	;
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v871 = base.B2i32(v823 != int32(0))
	goto L180
L192:
	;
	if v806 != int32(2145394090) {
		goto L178
	} else {
		goto L193
	}
L193:
	;
	v830 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v871 = v830 & int32(1)
	goto L180
L194:
	;
	v853 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v871 = int32(base.Ui32(v853)>>(uint(int32(10))%32)) & int32(1)
	goto L180
L195:
	;
	if v806 == int32(2146180522) {
		goto L194
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	if v806 == int32(2146442666) {
		goto L182
	} else {
		goto L200
	}
L198:
	;
	if v806 != int32(2146311594) {
		goto L178
	} else {
		goto L199
	}
L199:
	;
	v839 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v871 = int32(base.Ui32(v839)>>(uint(int32(13))%32)) & int32(1)
	goto L180
L200:
	;
	if v806 != int32(2146508202) {
		goto L178
	} else {
		goto L201
	}
L201:
	;
	v848 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v871 = int32(base.Ui32(v848)>>(uint(int32(7))%32)) & int32(1)
	goto L180
L202:
	;
	if l1 != v806 {
		goto L178
	} else {
		goto L203
	}
L203:
	;
	v888 = v499
	goto L17
L204:
	;
	goto L99
L205:
	;
	v901 = v888
	goto L1
}
func F_wolfSSL_X509_get_pubkey_buffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v34 int32
	_ = v34
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(1440)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v4
	v18 = int32(-1)
	if l0 == v4 {
		v310 = v18
		m.G0 = v12 + int32(1440)
		return v310
	} else {
		if l2 == int32(0) {
			v310 = v18
			m.G0 = v12 + int32(1440)
			return v310
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v23 == int32(0) {
				v301 = v4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v301
				v310 = int32(1)
				m.G0 = v12 + int32(1440)
				return v310
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				if v26 == int32(0) {
					v301 = v4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v301
					v310 = int32(1)
					m.G0 = v12 + int32(1440)
					return v310
				} else {
					v30 = v12 + int32(16)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
					v32 = int32(0)
					v33, v33__h = 0x0, 0x0
					if v30 != 0 {
						v34 = int32(0)
						base.MemoryFill(m, v30, v34, int32(1420))
						v37, v37__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v30, int32(1272), v37, v37__h)
						v40 = int32(12)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1148, 1))) = uint8(v40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1136, 1))) = uint8(v40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1124, 1))) = uint8(v40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1112, 1))) = uint8(v40)
						v48 = int32(19)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1100, 1))) = uint8(v48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1088, 1))) = uint8(v40)
						v52 = int32(127)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1006, 2))) = uint16(v52)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 856, 4))) = v32
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 852, 4))) = v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 844, 4))) = v26
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 116, 1))) = uint8(v40)
						base.Simd_p_v128_store(m, v30, int32(1256), v33, v33__h)
						base.Simd_p_v128_store(m, v30, int32(1288), v33, v33__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1304, 4))) = v34
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1252, 4))) = v32
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1276, 4))) = int32(-2)
					} else {
					}
					v68 = int32(-1)
					v74 = F_wc_GetPubX509(m, v12+int32(16), int32(0), v12+int32(8))
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						if v74 < int32(0) {
							F_FreeDecodedCert(m, v12+int32(16))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v310 = v68
								m.G0 = v12 + int32(1440)
								return v310
							}
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 864, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 860, 4)))
							v87 = v12 + int32(864)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 868, 4)))
							v91 = int32(0)
							v100 = int32(-140)
							if v85 == v91 {
								v278 = v100
							} else {
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
								v105 = v103 + int32(1)
								if base.Ui32(v90) < base.Ui32(v105) {
									v278 = v100
								} else {
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v103)), 0, 1))))
									if v108 != int32(48) {
										v278 = v100
									} else {
										v112 = v103 + int32(2)
										if base.Ui32(v90) < base.Ui32(v112) {
											v278 = v100
										} else {
											v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v105)), 0, 1))))
											v116 = base.I32_extend8_s(v115)
											if int32(0) <= v116 {
												v254 = v115
												v256 = v112
												if base.Ui32(v90) < base.Ui32(v254+v256) {
													v278 = v100
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(12))), 0, 4))) = v254
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v256
													v278 = v254
												}
											} else {
												v120 = v115 & int32(127)
												if v116 != int32(-128) {
													if v120 == int32(1) {
														v139 = v103 + int32(3)
														if base.Ui32(v90) < base.Ui32(v139) {
															v278 = v100
														} else {
															v141 = int32(128)
															v142 = v139
															v143 = int32(3)
															v144 = v115 & v143
															if base.Ui32(v143) <= base.Ui32(v120-int32(1)) {
																v151 = v115 & int32(124)
																v154 = v103 + v151 + int32(2)
																v159 = v151
																for {
																	v169 = v159 - int32(4)
																	if v169 != 0 {
																		v159 = v169
																		continue
																	} else {
																		break
																	}
																	break
																}
																v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v154-int32(4))), 0, 4)))
																v179 = int32(8)
																v183 = int32(base.Ui32((v173^base.I32_rotr(v173, int32(16)))&int32(-16711936))>>(uint(v179)%32)) ^ base.I32_rotr(v173, v179)
																if v144 == int32(0) {
																	v225 = v183
																} else {
																	v190 = v183
																	v192 = v154
																	v200 = v85 + v192
																	v204 = v190
																	v210 = v144
																	for {
																		v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
																		v216 = v213 | v204<<(uint(int32(8))%32)
																		v217 = int32(1)
																		v220 = v210 - v217
																		if v220 != 0 {
																			v200 = v200 + v217
																			v204 = v216
																			v210 = v220
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v225 = v216
																}
															} else {
																v190 = int32(0)
																v192 = v112
																v200 = v85 + v192
																v204 = v190
																v210 = v144
																for {
																	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
																	v216 = v213 | v204<<(uint(int32(8))%32)
																	v217 = int32(1)
																	v220 = v210 - v217
																	if v220 != 0 {
																		v200 = v200 + v217
																		v204 = v216
																		v210 = v220
																		continue
																	} else {
																		break
																	}
																	break
																}
																v225 = v216
															}
															v238 = v225
															v240 = v142
															v243 = v141
															if v238 < int32(0) {
																v278 = v100
															} else {
																if base.Ui32(v238) < base.Ui32(v243) {
																	v278 = v100
																} else {
																	v254 = v238
																	v256 = v240
																	if base.Ui32(v90) < base.Ui32(v254+v256) {
																		v278 = v100
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(12))), 0, 4))) = v254
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v256
																		v278 = v254
																	}
																}
															}
														}
													} else {
														if base.Ui32(int32(4)) < base.Ui32(v120) {
															v278 = v100
														} else {
															v133 = int32(1) << (uint(v120<<(uint(int32(3))%32)-int32(8)) % 32)
															v134 = v112 + v120
															if base.Ui32(v90) < base.Ui32(v134) {
																v278 = v100
															} else {
																if v120 != 0 {
																	v141 = v133
																	v142 = v134
																	v143 = int32(3)
																	v144 = v115 & v143
																	if base.Ui32(v143) <= base.Ui32(v120-int32(1)) {
																		v151 = v115 & int32(124)
																		v154 = v103 + v151 + int32(2)
																		v159 = v151
																		for {
																			v169 = v159 - int32(4)
																			if v169 != 0 {
																				v159 = v169
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v154-int32(4))), 0, 4)))
																		v179 = int32(8)
																		v183 = int32(base.Ui32((v173^base.I32_rotr(v173, int32(16)))&int32(-16711936))>>(uint(v179)%32)) ^ base.I32_rotr(v173, v179)
																		if v144 == int32(0) {
																			v225 = v183
																		} else {
																			v190 = v183
																			v192 = v154
																			v200 = v85 + v192
																			v204 = v190
																			v210 = v144
																			for {
																				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
																				v216 = v213 | v204<<(uint(int32(8))%32)
																				v217 = int32(1)
																				v220 = v210 - v217
																				if v220 != 0 {
																					v200 = v200 + v217
																					v204 = v216
																					v210 = v220
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v225 = v216
																		}
																	} else {
																		v190 = int32(0)
																		v192 = v112
																		v200 = v85 + v192
																		v204 = v190
																		v210 = v144
																		for {
																			v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
																			v216 = v213 | v204<<(uint(int32(8))%32)
																			v217 = int32(1)
																			v220 = v210 - v217
																			if v220 != 0 {
																				v200 = v200 + v217
																				v204 = v216
																				v210 = v220
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v225 = v216
																	}
																	v238 = v225
																	v240 = v142
																	v243 = v141
																} else {
																	v238 = int32(0)
																	v240 = v112
																	v243 = v133
																}
																if v238 < int32(0) {
																	v278 = v100
																} else {
																	if base.Ui32(v238) < base.Ui32(v243) {
																		v278 = v100
																	} else {
																		v254 = v238
																		v256 = v240
																		if base.Ui32(v90) < base.Ui32(v254+v256) {
																			v278 = v100
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(12))), 0, 4))) = v254
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v256
																			v278 = v254
																		}
																	}
																}
															}
														}
													}
												} else {
													v133 = v91
													v134 = v112 + v120
													if base.Ui32(v90) < base.Ui32(v134) {
														v278 = v100
													} else {
														if v120 != 0 {
															v141 = v133
															v142 = v134
															v143 = int32(3)
															v144 = v115 & v143
															if base.Ui32(v143) <= base.Ui32(v120-int32(1)) {
																v151 = v115 & int32(124)
																v154 = v103 + v151 + int32(2)
																v159 = v151
																for {
																	v169 = v159 - int32(4)
																	if v169 != 0 {
																		v159 = v169
																		continue
																	} else {
																		break
																	}
																	break
																}
																v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v154-int32(4))), 0, 4)))
																v179 = int32(8)
																v183 = int32(base.Ui32((v173^base.I32_rotr(v173, int32(16)))&int32(-16711936))>>(uint(v179)%32)) ^ base.I32_rotr(v173, v179)
																if v144 == int32(0) {
																	v225 = v183
																} else {
																	v190 = v183
																	v192 = v154
																	v200 = v85 + v192
																	v204 = v190
																	v210 = v144
																	for {
																		v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
																		v216 = v213 | v204<<(uint(int32(8))%32)
																		v217 = int32(1)
																		v220 = v210 - v217
																		if v220 != 0 {
																			v200 = v200 + v217
																			v204 = v216
																			v210 = v220
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v225 = v216
																}
															} else {
																v190 = int32(0)
																v192 = v112
																v200 = v85 + v192
																v204 = v190
																v210 = v144
																for {
																	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
																	v216 = v213 | v204<<(uint(int32(8))%32)
																	v217 = int32(1)
																	v220 = v210 - v217
																	if v220 != 0 {
																		v200 = v200 + v217
																		v204 = v216
																		v210 = v220
																		continue
																	} else {
																		break
																	}
																	break
																}
																v225 = v216
															}
															v238 = v225
															v240 = v142
															v243 = v141
														} else {
															v238 = int32(0)
															v240 = v112
															v243 = v133
														}
														if v238 < int32(0) {
															v278 = v100
														} else {
															if base.Ui32(v238) < base.Ui32(v243) {
																v278 = v100
															} else {
																v254 = v238
																v256 = v240
																if base.Ui32(v90) < base.Ui32(v254+v256) {
																	v278 = v100
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(12))), 0, 4))) = v254
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v256
																	v278 = v254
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
							v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 864, 4)))
							v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							F_FreeDecodedCert(m, v12+int32(16))
							mBase = m.M
							v285 = m.ExcPending
							if v285 != 0 {
								return int32(0)
							} else {
								if v278 < int32(0) {
									v310 = v68
								} else {
									v289 = v280 - v84 + v281
									if l1 == int32(0) {
										v301 = v289
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v301
										v310 = int32(1)
									} else {
										if v85 == int32(0) {
											v301 = v289
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v301
											v310 = int32(1)
										} else {
											v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											if v294 < v289 {
												v310 = v68
											} else {
												if v289 == int32(0) {
													v301 = v289
												} else {
													base.MemoryCopy(m, l1, v84+v85, v289)
													v301 = v289
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v301
												v310 = int32(1)
											}
										}
									}
								}
								m.G0 = v12 + int32(1440)
								return v310
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_load_crl_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	v4 = int32(0)
	if l0 == v4 {
		v118 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v118
L2:
	;
	if l1 == int32(0) {
		v118 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = F_wolfSSL_BIO_new(m, int32(18530588))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v12 == int32(0) {
		v118 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
	if v18 != int32(6) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = int32(0)
	v29 = F_fopen(m, l1, int32(8707508))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L12
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	if v21 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v24 = F_fclose(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v112 = F_wolfSSL_BIO_free(m, v12)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L41
	}
L12:
	;
	if v29 == int32(0) {
		v110 = v27
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
	if v33 != int32(6) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v36 = F_fclose(m, v29)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v29
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
	v41 = v39 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))) = uint8(v41)
	v43 = F_fclose(m, v29)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L18
	}
L17:
	;
	v110 = v27
	goto L11
L18:
	;
	v46 = F_fopen(m, l1, int32(8707508))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L19
	}
L19:
	;
	if v46 == int32(0) {
		v110 = v27
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
	if v50 != int32(6) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v53 = F_fclose(m, v46)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v46
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
	v58 = v56 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))) = uint8(v58)
	switch l2 - int32(1) {
	case 0:
		goto L27
	case 1:
		goto L26
	default:
		v110 = v27
		goto L11
	}
L24:
	;
	v110 = v27
	goto L11
L25:
	;
	F_FreeCRL(m, v98, int32(1))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L4
	} else {
		goto L40
	}
L26:
	;
	v88 = F_wolfSSL_d2i_X509_CRL_bio(m, v12, int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L37
	}
L27:
	;
	v62 = int32(0)
	v64 = F_wolfSSL_PEM_read_bio_X509_CRL(m, v12, v62, v62, v27)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	if v64 == int32(0) {
		v110 = v27
		goto L11
	} else {
		goto L29
	}
L29:
	;
	v69 = v64
	v72 = v27
	goto L30
L30:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v75 = F_wolfSSL_X509_STORE_add_crl(m, v74, v69)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L4
	} else {
		goto L32
	}
L31:
	;
	v110 = v84
	goto L11
L32:
	;
	if v75 == int32(0) {
		v98 = v69
		v101 = v72
		goto L25
	} else {
		goto L33
	}
L33:
	;
	F_FreeCRL(m, v69, int32(1))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L4
	} else {
		goto L34
	}
L34:
	;
	v84 = v72 + int32(1)
	v85 = F_wolfSSL_PEM_read_bio_X509_CRL(m, v12, int32(0), v84, v84)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L35
	}
L35:
	;
	if v85 != 0 {
		v69 = v85
		v72 = v84
		goto L30
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	if v88 == int32(0) {
		v110 = v27
		goto L11
	} else {
		goto L38
	}
L38:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v93 = F_wolfSSL_X509_STORE_add_crl(m, v92, v88)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v98 = v88
	v101 = base.B2i32(v93 != int32(0))
	goto L25
L40:
	;
	v110 = v101
	goto L11
L41:
	;
	v118 = v110
	goto L1
}
func F_wolfSSL_X509_new_ex(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	v4 = F_wolfSSL_Malloc(m, int32(3420))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v8 = int32(1)
			if v4 != 0 {
				v9 = int32(0)
				base.MemoryFill(m, v4, v9, int32(3420))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 156, 4))) = l0
				v16 = int32(1280)
				base.MemoryFill(m, v4+int32(760), v9, v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2040, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 752, 4))) = v4 + int32(764)
				base.MemoryFill(m, v4+int32(2052), v9, v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3332, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2044, 4))) = v4 + int32(2056)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 160, 1))) = uint8(v8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(164))), 0, 4))) = int32(1)
			} else {
			}
		} else {
		}
		return v4
	}
}
func F_wolfSSL_X509_subject_name_hash(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = F_X509NameHash(m, l0+int32(2044))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v8
		}
	}
}
