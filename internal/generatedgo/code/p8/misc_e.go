package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_EncodePublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	v9 = m.G0
	v11 = v9 - int32(208)
	m.G0 = v11
	switch l0 - int32(10) {
	case 0:
		v16 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v16
		v18 = int32(-173)
		if l3 == v16 {
			v52 = v18
			v53 = v16
		} else {
			if l1 != 0 {
				if l2 < int32(6) {
					v52 = v18
					v53 = int32(0)
				} else {
					v26 = v11 + int32(16)
					base.MemoryFill(m, v26, int32(0), int32(180))
					v30 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v30)
					v32 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 113, 1))) = uint8(v32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = int32(15937980)
					v36 = int32(9)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v36
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))) = uint8(v30)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))) = l3 + int32(2060)
					v50 = F_SizeASN_Items(m, int32(15938528), v26, v36, v11+int32(12))
					mBase = m.M
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
					v52 = v50
					v53 = v51
				}
			} else {
				v26 = v11 + int32(16)
				base.MemoryFill(m, v26, int32(0), int32(180))
				v30 = int32(8)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v30)
				v32 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 113, 1))) = uint8(v32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = int32(15937980)
				v36 = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v36
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))) = uint8(v30)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))) = l3 + int32(2060)
				v50 = F_SizeASN_Items(m, int32(15938528), v26, v36, v11+int32(12))
				mBase = m.M
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
				v52 = v50
				v53 = v51
			}
		}
		if base.Ui32(l2) < base.Ui32(v53) {
			v57 = int32(-132)
		} else {
			v57 = int32(0)
		}
		if v52 != 0 {
			v58 = v52
		} else {
			v58 = v57
		}
		if l1 != 0 {
			v59 = v58
		} else {
			v59 = v52
		}
		if l1 == int32(0) {
		} else {
			if v59 != 0 {
			} else {
				v66 = F_SetASN_Items(m, int32(15938528), v11+int32(16), int32(9), l1)
				mBase = m.M
			}
		}
		if v59 != 0 {
			v68 = v59
		} else {
			v68 = v53
		}
		if v68 <= int32(0) {
			v71 = int32(-134)
		} else {
			v71 = v68
		}
		v165 = v71
	default:
		v165 = int32(-134)
	case 2:
		v74 = int32(0)
		v75 = F_SetEccPublicKey(m, l1, l4, l2, int32(1), v74)
		mBase = m.M
		if v75 <= v74 {
			v78 = int32(-134)
		} else {
			v78 = v75
		}
		v165 = v78
	case 3:
		v84 = m.G0
		v86 = v84 - int32(144)
		m.G0 = v86
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = int32(32)
		if l5 == int32(0) {
			v153 = int32(-173)
		} else {
			v97 = F_wc_ed25519_export_public(m, l5, v86+int32(16), v86+int32(12))
			mBase = m.M
			if v97 != 0 {
				v153 = v97
			} else {
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
				v99 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 140, 4))) = v99
				if l2 != 0 {
					v103 = v99
				} else {
					v103 = l1
				}
				if v103 != 0 {
					v153 = int32(-132)
				} else {
					v105 = v86 + int32(48)
					v106 = int32(0)
					base.MemoryFill(m, v105, v106, int32(80))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 4))) = v98
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 96, 4))) = int32(15938005)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 100, 4))) = int32(3)
					v120 = F_SizeASN_Items(m, int32(15938592), v105, int32(4), v86+int32(140))
					mBase = m.M
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 140, 4)))
					if base.Ui32(l2) < base.Ui32(v123) {
						v125 = int32(-132)
					} else {
						v125 = v106
					}
					if v120 != 0 {
						v126 = v120
					} else {
						v126 = v125
					}
					if l1 != 0 {
						v127 = v126
					} else {
						v127 = v120
					}
					if l1 == int32(0) {
						v142 = l1
						v143 = v127
					} else {
						if v127 != 0 {
							v142 = l1
							v143 = v127
						} else {
							v134 = F_SetASN_Items(m, int32(15938592), v86+int32(48), int32(4), l1)
							mBase = m.M
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 116, 4)))
							v142 = v136
							v143 = int32(0)
						}
					}
					if v143 != 0 {
						if v143 != 0 {
							v152 = v143
						} else {
							v152 = v123
						}
						v153 = v152
					} else {
						if v142 == int32(0) {
							if v143 != 0 {
								v152 = v143
							} else {
								v152 = v123
							}
							v153 = v152
						} else {
							if v98 == int32(0) {
								v153 = v123
							} else {
								base.MemoryCopy(m, v142, v86+int32(16), v98)
								v153 = v123
							}
						}
					}
				}
			}
		}
		m.G0 = v86 + int32(144)
		if v153 <= int32(0) {
			v163 = int32(-134)
		} else {
			v163 = v153
		}
		v165 = v163
	}
	m.G0 = v11 + int32(208)
	return v165
}
func F_EncryptDerKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v533 int32
	_ = v533
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v570 int32
	_ = v570
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609, v609__h uint64
	_, _ = v609, v609__h
	var v610 int32
	_ = v610
	var v611, v611__h uint64
	_, _ = v611, v611__h
	var v612, v612__h uint64
	_, _ = v612, v612__h
	var v613, v613__h uint64
	_, _ = v613, v613__h
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v626, v626__h uint64
	_, _ = v626, v626__h
	var v639, v639__h uint64
	_, _ = v639, v639__h
	var v640, v640__h uint64
	_, _ = v640, v640__h
	var v653, v653__h uint64
	_, _ = v653, v653__h
	var v667, v667__h uint64
	_, _ = v667, v667__h
	var v670, v670__h uint64
	_, _ = v670, v670__h
	var v673, v673__h uint64
	_, _ = v673, v673__h
	var v676, v676__h uint64
	_, _ = v676, v676__h
	var v679, v679__h uint64
	_, _ = v679, v679__h
	var v681 int32
	_ = v681
	var v682, v682__h uint64
	_, _ = v682, v682__h
	var v684 int32
	_ = v684
	var v685, v685__h uint64
	_, _ = v685, v685__h
	var v687 int32
	_ = v687
	var v688, v688__h uint64
	_, _ = v688, v688__h
	var v690 int32
	_ = v690
	var v691, v691__h uint64
	_, _ = v691, v691__h
	var v693 int32
	_ = v693
	var v694, v694__h uint64
	_, _ = v694, v694__h
	var v696 int32
	_ = v696
	var v697, v697__h uint64
	_, _ = v697, v697__h
	var v699 int32
	_ = v699
	var v700, v700__h uint64
	_, _ = v700, v700__h
	var v702 int32
	_ = v702
	var v703, v703__h uint64
	_, _ = v703, v703__h
	var v705 int32
	_ = v705
	var v706, v706__h uint64
	_, _ = v706, v706__h
	var v708 int32
	_ = v708
	var v709, v709__h uint64
	_, _ = v709, v709__h
	var v711 int32
	_ = v711
	var v712, v712__h uint64
	_, _ = v712, v712__h
	var v714, v714__h uint64
	_, _ = v714, v714__h
	var v715, v715__h uint64
	_, _ = v715, v715__h
	var v716, v716__h uint64
	_, _ = v716, v716__h
	var v729, v729__h uint64
	_, _ = v729, v729__h
	var v742, v742__h uint64
	_, _ = v742, v742__h
	var v743, v743__h uint64
	_, _ = v743, v743__h
	var v756, v756__h uint64
	_, _ = v756, v756__h
	var v770, v770__h uint64
	_, _ = v770, v770__h
	var v773, v773__h uint64
	_, _ = v773, v773__h
	var v776, v776__h uint64
	_, _ = v776, v776__h
	var v779, v779__h uint64
	_, _ = v779, v779__h
	var v782, v782__h uint64
	_, _ = v782, v782__h
	var v785, v785__h uint64
	_, _ = v785, v785__h
	var v788, v788__h uint64
	_, _ = v788, v788__h
	var v791, v791__h uint64
	_, _ = v791, v791__h
	var v794, v794__h uint64
	_, _ = v794, v794__h
	var v797, v797__h uint64
	_, _ = v797, v797__h
	var v800, v800__h uint64
	_, _ = v800, v800__h
	var v803, v803__h uint64
	_, _ = v803, v803__h
	var v806, v806__h uint64
	_, _ = v806, v806__h
	var v809, v809__h uint64
	_, _ = v809, v809__h
	var v812, v812__h uint64
	_, _ = v812, v812__h
	var v815, v815__h uint64
	_, _ = v815, v815__h
	var v817, v817__h uint64
	_, _ = v817, v817__h
	var v818 int32
	_ = v818
	var v821, v821__h uint64
	_, _ = v821, v821__h
	var v829 int32
	_ = v829
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v869 int32
	_ = v869
	var v874 int32
	_ = v874
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v896 int32
	_ = v896
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v924 int32
	_ = v924
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v946 int32
	_ = v946
	v9 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(144)
	m.G0 = v16
	if l0 == v9 {
		v946 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(144)
	return v946
L2:
	;
	if l1 == int32(0) {
		v946 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v946 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v946 = v9
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l5 == int32(0) {
		v946 = v9
		goto L1
	} else {
		goto L6
	}
L6:
	;
	base.MemoryFill(m, v16, int32(0), int32(140))
	v32 = v16 + int32(24)
	v33 = int32(79)
	if (v32^l2)&int32(3) != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v210 = int32(-173)
	if v16 == int32(0) {
		v301 = v210
		goto L57
	} else {
		goto L58
	}
L8:
	;
	if v200 != 0 {
		goto L53
	} else {
		goto L54
	}
L9:
	;
	v200 = int32(0)
	v202 = v193
	goto L8
L10:
	;
	v174 = v166
	v175 = v167
	v176 = v168
	goto L47
L11:
	;
	if v156 == int32(0) {
		v193 = v157
		goto L9
	} else {
		goto L46
	}
L12:
	;
	v156 = v33
	v157 = v32
	v158 = l2
	goto L11
L13:
	;
	goto L14
L14:
	;
	if l2&int32(3) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v120 == int32(0) {
		v193 = v118
		goto L9
	} else {
		goto L37
	}
L16:
	;
	v117 = v33
	v118 = v32
	v119 = l2
	v120 = int32(1)
	goto L15
L17:
	;
	goto L18
L18:
	;
	goto L20
L20:
	;
	goto L21
L21:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v50)
	if v50 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v200 = v33
	v202 = v32
	goto L8
L23:
	;
	goto L24
L24:
	;
	v55 = v16 + int32(25)
	v57 = int32(78)
	v61 = l2 + int32(1)
	if v61&int32(3) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v117 = v57
	v118 = v55
	v119 = v61
	v120 = int32(1)
	goto L15
L26:
	;
	goto L27
L27:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v68)
	if v68 == int32(0) {
		v200 = v57
		v202 = v55
		goto L8
	} else {
		goto L28
	}
L28:
	;
	v73 = v16 + int32(26)
	v75 = int32(77)
	v79 = l2 + int32(2)
	if v79&int32(3) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v117 = v75
	v118 = v73
	v119 = v79
	v120 = int32(1)
	goto L15
L30:
	;
	goto L31
L31:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v86)
	if v86 == int32(0) {
		v200 = v75
		v202 = v73
		goto L8
	} else {
		goto L32
	}
L32:
	;
	v90 = int32(3)
	v91 = v16 + int32(27)
	v93 = int32(76)
	v97 = l2 + v90
	if v97&v90 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v117 = v93
	v118 = v91
	v119 = v97
	v120 = int32(1)
	goto L15
L34:
	;
	goto L35
L35:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v104)
	if v104 == int32(0) {
		v200 = v93
		v202 = v91
		goto L8
	} else {
		goto L36
	}
L36:
	;
	v117 = int32(75)
	v118 = v16 + int32(28)
	v119 = l2 + int32(4)
	v120 = int32(1)
	goto L15
L37:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v124 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v200 = v117
	v202 = v118
	goto L8
L39:
	;
	goto L40
L40:
	;
	if base.Ui32(v117) < base.Ui32(int32(4)) {
		v156 = v117
		v157 = v118
		v158 = v119
		goto L11
	} else {
		goto L41
	}
L41:
	;
	v131 = v117
	v132 = v118
	v133 = v119
	goto L42
L42:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v141 = int32(-2139062144)
	if (int32(16843008)-v138|v138)&v141 != v141 {
		v166 = v131
		v167 = v132
		v168 = v133
		goto L10
	} else {
		goto L44
	}
L43:
	;
	v156 = v151
	v157 = v147
	v158 = v149
	goto L11
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v138
	v146 = int32(4)
	v147 = v132 + v146
	v149 = v133 + v146
	v151 = v131 - v146
	if base.Ui32(int32(3)) < base.Ui32(v151) {
		v131 = v151
		v132 = v147
		v133 = v149
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v166 = v156
	v167 = v157
	v168 = v158
	goto L10
L47:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))) = uint8(v180)
	if v180 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v193 = v185
	goto L9
L49:
	;
	v200 = v174
	v202 = v175
	goto L8
L50:
	;
	goto L51
L51:
	;
	v184 = int32(1)
	v185 = v175 + v184
	v189 = v174 - v184
	if v189 != 0 {
		v174 = v189
		v175 = v185
		v176 = v176 + v184
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	base.MemoryFill(m, v202, int32(0), v200)
	goto L55
L54:
	;
	goto L55
L55:
	;
	goto L7
L56:
	;
	if v303 != 0 {
		v946 = v9
		goto L1
	} else {
		goto L90
	}
L57:
	;
	v303 = v301
	goto L56
L58:
	;
	if v32 == int32(0) {
		v301 = v210
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v216 = F_strcmp(m, v32, int32(15939666))
	mBase = m.M
	if v216 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(34359738376)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v222 != 0 {
		v301 = int32(0)
		goto L57
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v227 = F_strcmp(m, v32, int32(15939674))
	mBase = m.M
	if v227 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(8)
	v303 = int32(0)
	goto L56
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(103079215111)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v233 != 0 {
		v301 = int32(0)
		goto L57
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v238 = F_strcmp(m, v32, int32(15939687))
	mBase = m.M
	if v238 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(8)
	v303 = int32(0)
	goto L56
L68:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(68719476738)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v244 != 0 {
		v301 = int32(0)
		goto L57
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v249 = F_strcmp(m, v32, int32(15939699))
	mBase = m.M
	if v249 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16)
	v303 = int32(0)
	goto L56
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(103079215106)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v255 != 0 {
		v301 = int32(0)
		goto L57
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v260 = F_strcmp(m, v32, int32(15939711))
	mBase = m.M
	if v260 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16)
	v303 = int32(0)
	goto L56
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(137438953474)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v266 != 0 {
		v301 = int32(0)
		goto L57
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v271 = F_strcmp(m, v32, int32(15939723))
	mBase = m.M
	if v271 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16)
	v303 = int32(0)
	goto L56
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(68719476740)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v277 != 0 {
		v301 = int32(0)
		goto L57
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v282 = F_strcmp(m, v32, int32(15939735))
	mBase = m.M
	if v282 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16)
	v303 = int32(0)
	goto L56
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(103079215108)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v288 != 0 {
		v301 = int32(0)
		goto L57
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v294 = F_strcmp(m, v32, int32(15939747))
	mBase = m.M
	if v294 != 0 {
		v301 = int32(-174)
		goto L57
	} else {
		goto L88
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16)
	v303 = int32(0)
	goto L56
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(137438953476)
	v297 = int32(0)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v298 != 0 {
		v301 = v297
		goto L57
	} else {
		goto L89
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16)
	v301 = v297
	goto L57
L90:
	;
	v305 = v16 + int32(104)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v307 = F_wolfSSL_RAND_bytes(m, v305, v306)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	return int32(0)
L92:
	;
	if v307 != int32(1) {
		v946 = v9
		goto L1
	} else {
		goto L93
	}
L93:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v315 = base.I32_rem_s(v314, v313)
	v316 = v313 - v315
	if l6 < v316+v314 {
		v946 = v9
		goto L1
	} else {
		goto L94
	}
L94:
	;
	if v316 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	base.MemoryFill(m, l0+v314, v316, v316)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v322 = v321 + v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v322
	v327 = m.G0
	v329 = v327 - int32(448)
	m.G0 = v329
	v331 = int32(-173)
	if v16 == int32(0) {
		v429 = v331
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v429 != 0 {
		v946 = v9
		goto L1
	} else {
		goto L127
	}
L99:
	;
	m.G0 = v329 + int32(448)
	goto L98
L100:
	;
	if l0 == int32(0) {
		v429 = v331
		goto L99
	} else {
		goto L101
	}
L101:
	;
	if l3 == int32(0) {
		v429 = v331
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v338 == int32(0) {
		v429 = v331
		goto L99
	} else {
		goto L103
	}
L103:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if base.Ui32(v341) < base.Ui32(int32(8)) {
		v429 = v331
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v344, v344__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v329, int32(16), v344, v344__h)
	base.Simd_p_v128_store(m, v329, int32(0), v344, v344__h)
	v351 = v16 + int32(104)
	v354 = F_wc_PBKDF1(m, v329, l3, l4, v351, int32(8), int32(1), v338, l7)
	mBase = m.M
	if v354 != 0 {
		v429 = v354
		goto L99
	} else {
		goto L105
	}
L105:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v356 == int32(8) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v361 = int32(0)
	v362 = F_wc_Des_SetKey(m, v329+int32(32), v329, v351, v361)
	mBase = m.M
	if v362 == v361 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	v370 = v356
	v371 = int32(0)
	goto L108
L108:
	;
	if v370 == int32(7) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	v367 = F_wc_Des_CbcEncrypt(m, v329+int32(32), l0, l0, v322)
	mBase = m.M
	v368 = v367
	goto L111
L110:
	;
	v368 = v362
	goto L111
L111:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v370 = v369
	v371 = v368
	goto L108
L112:
	;
	v418 = base.AtomicFence(m)
	v419, v419__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v329, int32(16), v419, v419__h)
	base.Simd_p_v128_store(m, v329, int32(0), v419, v419__h)
	v425 = base.AtomicFence(m)
	v429 = v417
	goto L99
L113:
	;
	v376 = int32(0)
	v378 = F_wc_Des3Init(m, v329+int32(32), v376, int32(-2))
	mBase = m.M
	if v378 == v376 {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	v393 = v371
	v394 = v370
	goto L115
L115:
	;
	if v394 != int32(2) {
		v417 = v393
		goto L112
	} else {
		goto L122
	}
L116:
	;
	v383 = int32(0)
	v384 = F_wc_Des3_SetKey(m, v329+int32(32), v329, v351, v383)
	mBase = m.M
	if v384 == v383 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v391 = v378
	goto L118
L118:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v393 = v391
	v394 = v392
	goto L115
L119:
	;
	v389 = F_wc_Des3_CbcEncrypt(m, v329+int32(32), l0, l0, v322)
	mBase = m.M
	v390 = v389
	goto L121
L120:
	;
	v390 = v384
	goto L121
L121:
	;
	v391 = v390
	goto L118
L122:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v402 = F_wc_AesInit(m, v329+int32(32), int32(0), int32(-2))
	mBase = m.M
	if v402 != 0 {
		v417 = v402
		goto L112
	} else {
		goto L123
	}
L123:
	;
	v405 = int32(0)
	v406 = F_wc_AesSetKey(m, v329+int32(32), v329, v397, v351, v405)
	mBase = m.M
	if v406 == v405 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v411 = F_wc_AesCbcEncrypt(m, v329+int32(32), l0, l0, v322)
	mBase = m.M
	v412 = v411
	goto L126
L125:
	;
	v412 = v406
	goto L126
L126:
	;
	F_wc_AesFree(m, v329+int32(32))
	mBase = m.M
	v417 = v412
	goto L112
L127:
	;
	v434 = F_strlen(m, v32)
	mBase = m.M
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v440 = v434 + v435<<(uint(int32(1))%32) + int32(2)
	v441 = F_wolfSSL_Malloc(m, v440)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L91
	} else {
		goto L128
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v441
	if v441 == int32(0) {
		v946 = v9
		goto L1
	} else {
		goto L129
	}
L129:
	;
	if v440 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v488 = int32(8863027)
	if v440 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L131:
	;
	goto L130
L132:
	;
	goto L133
L133:
	;
	v453 = v440 - int32(1)
	if v453 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))) = uint8(v456)
	goto L130
L135:
	;
	goto L136
L136:
	;
	v462 = int32(0)
	goto L138
L137:
	;
	v478 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))) = uint8(v478)
	goto L130
L138:
	;
	v466 = v441 + v462
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v462)), 0, 1))))
	if v468 == int32(0) {
		goto L137
	} else {
		goto L140
	}
L139:
	;
	v476 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v473)), 0, 1))) = uint8(v476)
	goto L130
L140:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))) = uint8(v468)
	v473 = v462 + int32(1)
	if v453 != v473 {
		v462 = v473
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v552 = F_strlen(m, v551)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4))) = v440 - v552
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v557 = v552 + v551
	v559 = v16 + int32(140)
	v560 = int32(0)
	v570 = int32(-173)
	if v305 == v560 {
		v924 = v570
		goto L162
	} else {
		goto L163
	}
L143:
	;
	goto L142
L144:
	;
	goto L145
L145:
	;
	v496 = F_strlen(m, v487)
	mBase = m.M
	if base.Ui32(v440) < base.Ui32(v496) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v498 = F_strlen(m, v488)
	mBase = m.M
	goto L142
L147:
	;
	goto L148
L148:
	;
	if v440 != v496 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v501 = v487 + v496
	v504 = v440 + (v496 ^ int32(-1))
	if v504 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L150:
	;
	goto L151
L151:
	;
	goto L142
L152:
	;
	v533 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))) = uint8(v533)
	goto L151
L153:
	;
	v526 = v501
	goto L152
L154:
	;
	goto L155
L155:
	;
	v511 = int32(0)
	goto L157
L156:
	;
	v526 = v516
	goto L152
L157:
	;
	v516 = v511 + v501
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+v511)), 0, 1))))
	if v518 == int32(0) {
		goto L156
	} else {
		goto L159
	}
L158:
	;
	v526 = v523 + v501
	goto L152
L159:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))) = uint8(v518)
	v523 = v511 + int32(1)
	if v504 != v523 {
		v511 = v523
		goto L157
	} else {
		goto L160
	}
L160:
	;
	goto L158
L161:
	;
	if v924 == int32(0) {
		v946 = int32(1)
		goto L1
	} else {
		goto L190
	}
L162:
	;
	goto L161
L163:
	;
	if v557 == int32(0) {
		v924 = v570
		goto L162
	} else {
		goto L164
	}
L164:
	;
	if v559 == int32(0) {
		v924 = v570
		goto L162
	} else {
		goto L165
	}
L165:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	v579 = v556 << (uint(int32(1)) % 32)
	if base.Ui32(v577) < base.Ui32(v579) {
		v924 = v570
		goto L162
	} else {
		goto L166
	}
L166:
	;
	if v556 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	if base.Ui32(v904) < base.Ui32(v903) {
		goto L187
	} else {
		goto L188
	}
L168:
	;
	v903 = v577
	v904 = v560
	goto L167
L169:
	;
	goto L170
L170:
	;
	if base.Ui32(v556) < base.Ui32(int32(16)) {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	v903 = v896
	v904 = v889
	goto L167
L172:
	;
	v851 = v305 + v840
	v853 = v556 - v840
	v854 = v838
	goto L184
L173:
	;
	v838 = v560
	v840 = v560
	goto L172
L174:
	;
	goto L175
L175:
	;
	if base.Ui32(v557) < base.Ui32(v305+v556) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	if base.Ui32(v305) < base.Ui32(v557+v579) {
		v838 = v560
		v840 = v560
		goto L172
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v590 = v556 & int32(-16)
	v592 = v590 << (uint(int32(1)) % 32)
	v599 = v557
	v601 = v305
	v605 = v590
	goto L180
L179:
	;
	goto L178
L180:
	;
	v607 = int32(15941136)
	v608 = int32(0)
	v609, v609__h = base.Simd_p_v128_load(m, v601, v608)
	v610 = int32(4)
	v611, v611__h = base.Simd_p_i8x16_shr_u(v609, v609__h, v610)
	v614 = int32(3)
	v617 = int32(2)
	v620 = int32(1)
	v613, v613__h, v626, v626__h, v640, v640__h, v653, v653__h = base.Simd_p_fx34(m, v611, v611__h)
	v667, v667__h = base.Simd_p_v128_load8_splat(m, v607+base.Simd_p_i32x4_extract_lane(v653, v653__h, v608), v608)
	v670, v670__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v653, v653__h, v620), v608, v620, v667, v667__h)
	v673, v673__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v653, v653__h, v617), v608, v617, v670, v670__h)
	v676, v676__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v653, v653__h, v614), v608, v614, v673, v673__h)
	v679, v679__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v640, v640__h, v608), v608, v610, v676, v676__h)
	v681 = int32(5)
	v682, v682__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v640, v640__h, v620), v608, v681, v679, v679__h)
	v684 = int32(6)
	v685, v685__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v640, v640__h, v617), v608, v684, v682, v682__h)
	v687 = int32(7)
	v688, v688__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v640, v640__h, v614), v608, v687, v685, v685__h)
	v690 = int32(8)
	v691, v691__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v626, v626__h, v608), v608, v690, v688, v688__h)
	v693 = int32(9)
	v694, v694__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v626, v626__h, v620), v608, v693, v691, v691__h)
	v696 = int32(10)
	v697, v697__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v626, v626__h, v617), v608, v696, v694, v694__h)
	v699 = int32(11)
	v700, v700__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v626, v626__h, v614), v608, v699, v697, v697__h)
	v702 = int32(12)
	v703, v703__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v613, v613__h, v608), v608, v702, v700, v700__h)
	v705 = int32(13)
	v706, v706__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v613, v613__h, v620), v608, v705, v703, v703__h)
	v708 = int32(14)
	v709, v709__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v613, v613__h, v617), v608, v708, v706, v706__h)
	v711 = int32(15)
	v712, v712__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v613, v613__h, v614), v608, v711, v709, v709__h)
	v716, v716__h, v729, v729__h, v743, v743__h, v756, v756__h = base.Simd_p_fx35(m, v609, v609__h, 0xf0f0f0f0f0f0f0f, 0xf0f0f0f0f0f0f0f)
	v770, v770__h = base.Simd_p_v128_load8_splat(m, v607+base.Simd_p_i32x4_extract_lane(v756, v756__h, v608), v608)
	v773, v773__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v756, v756__h, v620), v608, v620, v770, v770__h)
	v776, v776__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v756, v756__h, v617), v608, v617, v773, v773__h)
	v779, v779__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v756, v756__h, v614), v608, v614, v776, v776__h)
	v782, v782__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v743, v743__h, v608), v608, v610, v779, v779__h)
	v785, v785__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v743, v743__h, v620), v608, v681, v782, v782__h)
	v788, v788__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v743, v743__h, v617), v608, v684, v785, v785__h)
	v791, v791__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v743, v743__h, v614), v608, v687, v788, v788__h)
	v794, v794__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v729, v729__h, v608), v608, v690, v791, v791__h)
	v797, v797__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v729, v729__h, v620), v608, v693, v794, v794__h)
	v800, v800__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v729, v729__h, v617), v608, v696, v797, v797__h)
	v803, v803__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v729, v729__h, v614), v608, v699, v800, v800__h)
	v806, v806__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v716, v716__h, v608), v608, v702, v803, v803__h)
	v809, v809__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v716, v716__h, v620), v608, v705, v806, v806__h)
	v812, v812__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v716, v716__h, v617), v608, v708, v809, v809__h)
	v815, v815__h = base.Simd_p_v128_load8_lane(m, v607+base.Simd_p_i32x4_extract_lane(v716, v716__h, v614), v608, v711, v812, v812__h)
	v818 = int32(16)
	base.Simd_p_fx36(m, v599, v712, v712__h, v815, v815__h)
	v829 = v605 - v818
	if v829 != 0 {
		v599 = v599 + int32(32)
		v601 = v601 + v818
		v605 = v829
		goto L180
	} else {
		goto L182
	}
L181:
	;
	if v556 == v590 {
		v889 = v592
		goto L171
	} else {
		goto L183
	}
L182:
	;
	goto L181
L183:
	;
	v838 = v592
	v840 = v590
	goto L172
L184:
	;
	v861 = v557 + v854
	v862 = int32(1)
	v864 = int32(15941136)
	v865 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 1))))
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864+v865&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+v862)), 0, 1))) = uint8(v869)
	v874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864+int32(base.Ui32(v865)>>(uint(int32(4))%32)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 0, 1))) = uint8(v874)
	v879 = v854 + int32(2)
	v881 = v853 - v862
	if v881 != 0 {
		v851 = v851 + v862
		v853 = v881
		v854 = v879
		goto L184
	} else {
		goto L186
	}
L185:
	;
	v889 = v879
	goto L171
L186:
	;
	goto L185
L187:
	;
	v913 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v904)), 0, 1))) = uint8(v913)
	v917 = v904 | int32(1)
	goto L189
L188:
	;
	v917 = v904
	goto L189
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4))) = v917
	v924 = int32(0)
	goto L162
L190:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v936 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	F_wolfSSL_Free(m, v936)
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L91
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	v939 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v939
	v946 = v939
	goto L1
L194:
	;
	goto L193
}
func F_EvictSessionFromCache(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66, v66__h uint64
	_, _ = v66, v66__h
	v3, v3__h = 0x0, 0x0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v5 != 0 {
		m.T0[v5].(func(*base.Module, int32, int32))(m, int32(0), l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
			v11 = int32(3)
			v12 = base.AtomicFence(m)
			v14 = l0 + int32(101)
			if v14&v11 != 0 {
				v17 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101, 1))) = uint8(v17)
				v20 = l0 + int32(102)
				if v20&int32(3) == v17 {
					v44 = v20
					v45 = v11
				} else {
					v25 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))) = uint8(v25)
					v28 = l0 + int32(103)
					if v28&int32(3) != 0 {
						v39 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 103, 1))) = uint8(v39)
						v44 = l0 + int32(104)
						v45 = int32(1)
					} else {
						v44 = v28
						v45 = int32(2)
					}
				}
				v46 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 40, 4))) = v46
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 8))) = int64(0)
				v50, v50__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v44, int32(16), v50, v50__h)
				base.Simd_p_v128_store(m, v44, v46, v3, v3__h)
				if v45 == v46 {
				} else {
					base.MemoryFill(m, v44+int32(44), int32(0), v45)
				}
			} else {
				v32, v32__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v14, int32(32), v32, v32__h)
				base.Simd_p_v128_store(m, v14, int32(16), v3, v3__h)
				base.Simd_p_v128_store(m, v14, int32(0), v3, v3__h)
			}
			v63 = base.AtomicFence(m)
			v64 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v64)
			v66, v66__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(84), v66, v66__h)
			base.Simd_p_v128_store(m, l0, int32(68), v3, v3__h)
			return
		}
	} else {
		v11 = int32(3)
		v12 = base.AtomicFence(m)
		v14 = l0 + int32(101)
		if v14&v11 != 0 {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101, 1))) = uint8(v17)
			v20 = l0 + int32(102)
			if v20&int32(3) == v17 {
				v44 = v20
				v45 = v11
			} else {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))) = uint8(v25)
				v28 = l0 + int32(103)
				if v28&int32(3) != 0 {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 103, 1))) = uint8(v39)
					v44 = l0 + int32(104)
					v45 = int32(1)
				} else {
					v44 = v28
					v45 = int32(2)
				}
			}
			v46 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 40, 4))) = v46
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 8))) = int64(0)
			v50, v50__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v44, int32(16), v50, v50__h)
			base.Simd_p_v128_store(m, v44, v46, v3, v3__h)
			if v45 == v46 {
			} else {
				base.MemoryFill(m, v44+int32(44), int32(0), v45)
			}
		} else {
			v32, v32__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v14, int32(32), v32, v32__h)
			base.Simd_p_v128_store(m, v14, int32(16), v3, v3__h)
			base.Simd_p_v128_store(m, v14, int32(0), v3, v3__h)
		}
		v63 = base.AtomicFence(m)
		v64 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v64)
		v66, v66__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(84), v66, v66__h)
		base.Simd_p_v128_store(m, l0, int32(68), v3, v3__h)
		return
	}
}
func F_end_slave_io_cache(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if l0 != v5 {
		v9 = v5
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
			if v11 != l0 {
				v9 = v11
				continue
			} else {
				break
			}
			break
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v5
	} else {
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F_my_free(m, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		return
	}
}
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l2
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	if l0 != 0 {
		v13 = l0
	} else {
		v13 = v12
	}
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999216, 0, 1))))
	if v15 == int32(0) {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		v28 = F_vfprintf(m, v13, l1, v27)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			F_fputc(m, int32(10), v13)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				if v13 != v12 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l2
					F_my_printv_error(m, int32(174), l1, int32(0), l2)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						v39 = F_fflush(m, v13)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return
						} else {
							m.G0 = v8 + int32(16)
							return
						}
					}
				} else {
					v39 = F_fflush(m, v13)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return
					} else {
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	} else {
		if v13 != v12 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v28 = F_vfprintf(m, v13, l1, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				F_fputc(m, int32(10), v13)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					if v13 != v12 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l2
						F_my_printv_error(m, int32(174), l1, int32(0), l2)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return
						} else {
							v39 = F_fflush(m, v13)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return
							} else {
								m.G0 = v8 + int32(16)
								return
							}
						}
					} else {
						v39 = F_fflush(m, v13)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return
						} else {
							m.G0 = v8 + int32(16)
							return
						}
					}
				}
			}
		} else {
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999216, 0, 1))) = uint8(v20)
			F_fputc(m, int32(10), v12)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v25 = F_fflush(m, v12)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v28 = F_vfprintf(m, v13, l1, v27)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						F_fputc(m, int32(10), v13)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return
						} else {
							if v13 != v12 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l2
								F_my_printv_error(m, int32(174), l1, int32(0), l2)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return
								} else {
									v39 = F_fflush(m, v13)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return
									} else {
										m.G0 = v8 + int32(16)
										return
									}
								}
							} else {
								v39 = F_fflush(m, v13)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return
								} else {
									m.G0 = v8 + int32(16)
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
func F_exit(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	F___funcs_on_exit(m)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		F___stdio_exit(m)
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			F__Exit(m, l0)
			v7 = m.ExcPending
			if v7 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
