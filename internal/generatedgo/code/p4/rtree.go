package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_rtree_area_increase(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	mBase := m.M
	_ = mBase
	var v28 float64
	_ = v28
	var v32 float64
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 float64
	_ = v46
	var v50 float64
	_ = v50
	var v57 float64
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v406 int64
	_ = v406
	var v407 int64
	_ = v407
	var v409 int64
	_ = v409
	var v411 int64
	_ = v411
	var v414 int64
	_ = v414
	var v416 int64
	_ = v416
	var v418 int64
	_ = v418
	var v420 int64
	_ = v420
	var v441 int64
	_ = v441
	var v442 int64
	_ = v442
	var v477 int64
	_ = v477
	var v479 int64
	_ = v479
	var v481 int64
	_ = v481
	var v482 int64
	_ = v482
	var v484 int64
	_ = v484
	var v486 int64
	_ = v486
	var v489 int64
	_ = v489
	var v491 int64
	_ = v491
	var v493 int64
	_ = v493
	var v495 int64
	_ = v495
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v552 int64
	_ = v552
	var v554 int64
	_ = v554
	var v560 int64
	_ = v560
	var v561 int64
	_ = v561
	var v563 int64
	_ = v563
	var v565 int64
	_ = v565
	var v568 int64
	_ = v568
	var v570 int64
	_ = v570
	var v572 int64
	_ = v572
	var v574 int64
	_ = v574
	var v595 int64
	_ = v595
	var v596 int64
	_ = v596
	var v631 int64
	_ = v631
	var v633 int64
	_ = v633
	var v635 int64
	_ = v635
	var v636 int64
	_ = v636
	var v638 int64
	_ = v638
	var v640 int64
	_ = v640
	var v643 int64
	_ = v643
	var v645 int64
	_ = v645
	var v647 int64
	_ = v647
	var v649 int64
	_ = v649
	var v670 int64
	_ = v670
	var v671 int64
	_ = v671
	var v706 int64
	_ = v706
	var v708 int64
	_ = v708
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v725 float32
	_ = v725
	var v726 int32
	_ = v726
	var v737 float32
	_ = v737
	var v739 float32
	_ = v739
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v752 float32
	_ = v752
	var v753 int32
	_ = v753
	var v764 float32
	_ = v764
	var v766 float32
	_ = v766
	var v772 int64
	_ = v772
	var v773 int64
	_ = v773
	var v775 int64
	_ = v775
	var v777 int64
	_ = v777
	var v780 int64
	_ = v780
	var v782 int64
	_ = v782
	var v784 int64
	_ = v784
	var v786 int64
	_ = v786
	var v808 float64
	_ = v808
	var v809 int64
	_ = v809
	var v845 float64
	_ = v845
	var v847 float64
	_ = v847
	var v848 int64
	_ = v848
	var v849 int64
	_ = v849
	var v851 int64
	_ = v851
	var v853 int64
	_ = v853
	var v856 int64
	_ = v856
	var v858 int64
	_ = v858
	var v860 int64
	_ = v860
	var v862 int64
	_ = v862
	var v884 float64
	_ = v884
	var v885 int64
	_ = v885
	var v921 float64
	_ = v921
	var v923 float64
	_ = v923
	var v930 float64
	_ = v930
	var v942 float64
	_ = v942
	var v945 float64
	_ = v945
	var v946 float64
	_ = v946
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v969 float64
	_ = v969
	var v973 float64
	_ = v973
	var v991 float64
	_ = v991
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(4607182418800017408)
	if l3 <= int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v991
L2:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v969
	v991 = base.F64_sub(v969, v973)
	goto L1
L3:
	;
	v28 = float64(1)
	v969 = v28
	v973 = v28
	goto L2
L4:
	;
	goto L5
L5:
	;
	v32 = float64(1)
	v35 = l1
	v36 = l2
	v37 = l3
	v41 = l0 + int32(21)
	v46 = v32
	v50 = v32
	goto L6
L6:
	;
	v57 = float64(-1)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v58 != 0 {
		v991 = v57
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v969 = v945
	v973 = v946
	goto L2
L8:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(1))), 0, 1))))
	switch v61 {
	case 0:
		v969 = v46
		v973 = v50
		goto L2
	default:
		v991 = v57
		goto L1
	case 2:
		goto L20
	case 3:
		goto L19
	case 4:
		goto L15
	case 5:
		goto L11
	case 6:
		goto L10
	case 8:
		goto L18
	case 9:
		goto L14
	case 10:
		goto L13
	case 11:
		goto L12
	case 12:
		goto L17
	case 13:
		goto L16
	case 14:
		goto L21
	}
L9:
	;
	v945 = base.F64_mul(v46, v930)
	v946 = base.F64_mul(v50, v942)
	v949 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(5))), 0, 2))))
	v951 = v949 << (uint(int32(1)) % 32)
	v954 = v37 - v951
	if int32(0) < v954 {
		v35 = v951 + v35
		v36 = v36 + v951
		v37 = v954
		v41 = v41 + int32(48)
		v46 = v945
		v50 = v946
		goto L6
	} else {
		goto L106
	}
L10:
	;
	v772 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8)))
	v773 = int64(56)
	v775 = int64(65280)
	v777 = int64(40)
	v780 = int64(16711680)
	v782 = int64(24)
	v784 = int64(4278190080)
	v786 = int64(8)
	v808 = base.F64_reinterpret_i64(v772<<(uint(v773)%64) | v772&v775<<(uint(v777)%64) | (v772&v780<<(uint(v782)%64) | v772&v784<<(uint(v786)%64)) | (int64(base.Ui64(v772)>>(uint(v786)%64))&v784 | int64(base.Ui64(v772)>>(uint(v782)%64))&v780 | (int64(base.Ui64(v772)>>(uint(v777)%64))&v775 | int64(base.Ui64(v772)>>(uint(v773)%64)))))
	v809 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8)))
	v845 = base.F64_reinterpret_i64(v809<<(uint(v773)%64) | v809&v775<<(uint(v777)%64) | (v809&v780<<(uint(v782)%64) | v809&v784<<(uint(v786)%64)) | (int64(base.Ui64(v809)>>(uint(v786)%64))&v784 | int64(base.Ui64(v809)>>(uint(v782)%64))&v780 | (int64(base.Ui64(v809)>>(uint(v777)%64))&v775 | int64(base.Ui64(v809)>>(uint(v773)%64)))))
	if base.F64_lt(v845, v808) != 0 {
		goto L100
	} else {
		goto L101
	}
L11:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v715 = int32(16)
	v718 = int32(-16711936)
	v720 = int32(8)
	v725 = base.F32_reinterpret_i32(int32(base.Ui32((v714^base.I32_rotr(v714, v715))&v718)>>(uint(v720)%32)) ^ base.I32_rotr(v714, v720))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v737 = base.F32_reinterpret_i32(int32(base.Ui32((v726^base.I32_rotr(v726, v715))&v718)>>(uint(v720)%32)) ^ base.I32_rotr(v726, v720))
	if base.F32_lt(v737, v725) != 0 {
		goto L94
	} else {
		goto L95
	}
L12:
	;
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8)))
	v561 = int64(56)
	v563 = int64(65280)
	v565 = int64(40)
	v568 = int64(16711680)
	v570 = int64(24)
	v572 = int64(4278190080)
	v574 = int64(8)
	v595 = v560<<(uint(v561)%64) | v560&v563<<(uint(v565)%64) | (v560&v568<<(uint(v570)%64) | v560&v572<<(uint(v574)%64)) | (int64(base.Ui64(v560)>>(uint(v574)%64))&v572 | int64(base.Ui64(v560)>>(uint(v570)%64))&v568 | (int64(base.Ui64(v560)>>(uint(v565)%64))&v563 | int64(base.Ui64(v560)>>(uint(v561)%64))))
	v596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8)))
	v631 = v596<<(uint(v561)%64) | v596&v563<<(uint(v565)%64) | (v596&v568<<(uint(v570)%64) | v596&v572<<(uint(v574)%64)) | (int64(base.Ui64(v596)>>(uint(v574)%64))&v572 | int64(base.Ui64(v596)>>(uint(v570)%64))&v568 | (int64(base.Ui64(v596)>>(uint(v565)%64))&v563 | int64(base.Ui64(v596)>>(uint(v561)%64))))
	if v631 < v595 {
		goto L88
	} else {
		goto L89
	}
L13:
	;
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8)))
	v407 = int64(56)
	v409 = int64(65280)
	v411 = int64(40)
	v414 = int64(16711680)
	v416 = int64(24)
	v418 = int64(4278190080)
	v420 = int64(8)
	v441 = v406<<(uint(v407)%64) | v406&v409<<(uint(v411)%64) | (v406&v414<<(uint(v416)%64) | v406&v418<<(uint(v420)%64)) | (int64(base.Ui64(v406)>>(uint(v420)%64))&v418 | int64(base.Ui64(v406)>>(uint(v416)%64))&v414 | (int64(base.Ui64(v406)>>(uint(v411)%64))&v409 | int64(base.Ui64(v406)>>(uint(v407)%64))))
	v442 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8)))
	v477 = v442<<(uint(v407)%64) | v442&v409<<(uint(v411)%64) | (v442&v414<<(uint(v416)%64) | v442&v418<<(uint(v420)%64)) | (int64(base.Ui64(v442)>>(uint(v420)%64))&v418 | int64(base.Ui64(v442)>>(uint(v416)%64))&v414 | (int64(base.Ui64(v442)>>(uint(v411)%64))&v409 | int64(base.Ui64(v442)>>(uint(v407)%64))))
	if v477 < v441 {
		goto L82
	} else {
		goto L83
	}
L14:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v353 = int32(16)
	v356 = int32(-16711936)
	v358 = int32(8)
	v362 = int32(base.Ui32((v352^base.I32_rotr(v352, v353))&v356)>>(uint(v358)%32)) ^ base.I32_rotr(v352, v358)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v373 = int32(base.Ui32((v363^base.I32_rotr(v363, v353))&v356)>>(uint(v358)%32)) ^ base.I32_rotr(v363, v358)
	if base.Ui32(v373) < base.Ui32(v362) {
		goto L76
	} else {
		goto L77
	}
L15:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v299 = int32(16)
	v302 = int32(-16711936)
	v304 = int32(8)
	v308 = int32(base.Ui32((v298^base.I32_rotr(v298, v299))&v302)>>(uint(v304)%32)) ^ base.I32_rotr(v298, v304)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v319 = int32(base.Ui32((v309^base.I32_rotr(v309, v299))&v302)>>(uint(v304)%32)) ^ base.I32_rotr(v309, v304)
	if v319 < v308 {
		goto L70
	} else {
		goto L71
	}
L16:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 5, 1))))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))))
	v256 = int32(8)
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 3, 1))))
	v260 = int32(16)
	v262 = v254 | v255<<(uint(v256)%32) | v259<<(uint(v260)%32)
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 5, 1))))
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))))
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
	v271 = v263 | v264<<(uint(v256)%32) | v268<<(uint(v260)%32)
	if base.Ui32(v271) < base.Ui32(v262) {
		goto L64
	} else {
		goto L65
	}
L17:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	v175 = v173 << (uint(int32(8)) % 32)
	v176 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v180 = v176 & int32(255) << (uint(int32(16)) % 32)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 1))))
	if v176 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L18:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	v140 = int32(8)
	v142 = v138 | v139<<(uint(v140)%32)
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 2))))
	v150 = (v143<<(uint(v140)%32) | int32(base.Ui32(v143)>>(uint(v140)%32))) & int32(65535)
	if base.Ui32(v150) < base.Ui32(v142) {
		goto L40
	} else {
		goto L41
	}
L19:
	;
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 2))))
	v101 = int32(8)
	v106 = base.I32_extend16_s(v100<<(uint(v101)%32) | int32(base.Ui32(v100)>>(uint(v101)%32)))
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 2))))
	v113 = base.I32_extend16_s(v107<<(uint(v101)%32) | int32(base.Ui32(v107)>>(uint(v101)%32)))
	if v113 < v106 {
		goto L34
	} else {
		goto L35
	}
L20:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v81 = int32(1)
	v83 = int32(255)
	v84 = (v80 + v81) & v83
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v89 = (v85 + v81) & v83
	if base.Ui32(v89) < base.Ui32(v84) {
		goto L28
	} else {
		goto L29
	}
L21:
	;
	v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v63 = int32(1)
	v65 = base.I32_extend8_s(v62 + v63)
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v69 = base.I32_extend8_s(v66 + v63)
	if v69 < v65 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v71 = v65
	goto L24
L23:
	;
	v71 = v69
	goto L24
L24:
	;
	if v62 < v66 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v74 = v62
	goto L27
L26:
	;
	v74 = v66
	goto L27
L27:
	;
	v930 = base.F64_sub(base.F64_convert_i32_s(v71), base.F64_convert_i32_s(v74))
	v942 = base.F64_sub(base.F64_convert_i32_s(v65), base.F64_convert_i32_s(v62))
	goto L9
L28:
	;
	v91 = v84
	goto L30
L29:
	;
	v91 = v89
	goto L30
L30:
	;
	if base.Ui32(v80) < base.Ui32(v85) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v94 = v80
	goto L33
L32:
	;
	v94 = v85
	goto L33
L33:
	;
	v930 = base.F64_sub(base.F64_convert_i32_u(v91), base.F64_convert_i32_u(v94))
	v942 = base.F64_sub(base.F64_convert_i32_u(v84), base.F64_convert_i32_u(v80))
	goto L9
L34:
	;
	v115 = v106
	goto L36
L35:
	;
	v115 = v113
	goto L36
L36:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
	v118 = int32(8)
	v123 = base.I32_extend16_s(v117<<(uint(v118)%32) | int32(base.Ui32(v117)>>(uint(v118)%32)))
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))))
	v130 = base.I32_extend16_s(v124<<(uint(v118)%32) | int32(base.Ui32(v124)>>(uint(v118)%32)))
	if v123 < v130 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v132 = v123
	goto L39
L38:
	;
	v132 = v130
	goto L39
L39:
	;
	v930 = base.F64_sub(base.F64_convert_i32_s(v115), base.F64_convert_i32_s(v132))
	v942 = base.F64_sub(base.F64_convert_i32_s(v106), base.F64_convert_i32_s(v123))
	goto L9
L40:
	;
	v152 = v142
	goto L42
L41:
	;
	v152 = v150
	goto L42
L42:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v155 = int32(8)
	v157 = v153 | v154<<(uint(v155)%32)
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
	v165 = (v158<<(uint(v155)%32) | int32(base.Ui32(v158)>>(uint(v155)%32))) & int32(65535)
	if base.Ui32(v157) < base.Ui32(v165) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v167 = v157
	goto L45
L44:
	;
	v167 = v165
	goto L45
L45:
	;
	v930 = base.F64_convert_i32_s(v152 - v167)
	v942 = base.F64_sub(base.F64_convert_i32_u(v150), base.F64_convert_i32_u(v165))
	goto L9
L46:
	;
	v190 = v175 | v181 | v180 | int32(-16777216)
	goto L48
L47:
	;
	v190 = v180 | v181 | v175
	goto L48
L48:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v193 = v191 << (uint(int32(8)) % 32)
	v194 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v198 = v194 & int32(255) << (uint(int32(16)) % 32)
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	if v194 < int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v208 = v193 | v199 | v198 | int32(-16777216)
	goto L51
L50:
	;
	v208 = v198 | v199 | v193
	goto L51
L51:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))))
	v211 = v209 << (uint(int32(8)) % 32)
	v212 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 3, 1))))
	v216 = v212 & int32(255) << (uint(int32(16)) % 32)
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 5, 1))))
	if v212 < int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v226 = v211 | v217 | v216 | int32(-16777216)
	goto L54
L53:
	;
	v226 = v216 | v217 | v211
	goto L54
L54:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))))
	v229 = v227 << (uint(int32(8)) % 32)
	v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
	v234 = v230 & int32(255) << (uint(int32(16)) % 32)
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 5, 1))))
	if v230 < int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v244 = v229 | v235 | v234 | int32(-16777216)
	goto L57
L56:
	;
	v244 = v234 | v235 | v229
	goto L57
L57:
	;
	if v244 < v226 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v246 = v226
	goto L60
L59:
	;
	v246 = v244
	goto L60
L60:
	;
	if v190 < v208 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v249 = v190
	goto L63
L62:
	;
	v249 = v208
	goto L63
L63:
	;
	v930 = base.F64_sub(base.F64_convert_i32_s(v246), base.F64_convert_i32_s(v249))
	v942 = base.F64_convert_i32_s(v226 - v190)
	goto L9
L64:
	;
	v273 = v262
	goto L66
L65:
	;
	v273 = v271
	goto L66
L66:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 1))))
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	v276 = int32(8)
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v280 = int32(16)
	v282 = v274 | v275<<(uint(v276)%32) | v279<<(uint(v280)%32)
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v291 = v283 | v284<<(uint(v276)%32) | v288<<(uint(v280)%32)
	if base.Ui32(v282) < base.Ui32(v291) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v293 = v282
	goto L69
L68:
	;
	v293 = v291
	goto L69
L69:
	;
	v930 = base.F64_convert_i32_s(v273 - v293)
	v942 = base.F64_convert_i32_s(v262 - v282)
	goto L9
L70:
	;
	v321 = v308
	goto L72
L71:
	;
	v321 = v319
	goto L72
L72:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v324 = int32(16)
	v327 = int32(-16711936)
	v329 = int32(8)
	v333 = int32(base.Ui32((v323^base.I32_rotr(v323, v324))&v327)>>(uint(v329)%32)) ^ base.I32_rotr(v323, v329)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v344 = int32(base.Ui32((v334^base.I32_rotr(v334, v324))&v327)>>(uint(v329)%32)) ^ base.I32_rotr(v334, v329)
	if v333 < v344 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v346 = v333
	goto L75
L74:
	;
	v346 = v344
	goto L75
L75:
	;
	v930 = base.F64_sub(base.F64_convert_i32_s(v321), base.F64_convert_i32_s(v346))
	v942 = base.F64_sub(base.F64_convert_i32_s(v308), base.F64_convert_i32_s(v333))
	goto L9
L76:
	;
	v375 = v362
	goto L78
L77:
	;
	v375 = v373
	goto L78
L78:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v378 = int32(16)
	v381 = int32(-16711936)
	v383 = int32(8)
	v387 = int32(base.Ui32((v377^base.I32_rotr(v377, v378))&v381)>>(uint(v383)%32)) ^ base.I32_rotr(v377, v383)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v398 = int32(base.Ui32((v388^base.I32_rotr(v388, v378))&v381)>>(uint(v383)%32)) ^ base.I32_rotr(v388, v383)
	if base.Ui32(v387) < base.Ui32(v398) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v400 = v387
	goto L81
L80:
	;
	v400 = v398
	goto L81
L81:
	;
	v930 = base.F64_sub(base.F64_convert_i32_u(v375), base.F64_convert_i32_u(v400))
	v942 = base.F64_sub(base.F64_convert_i32_u(v362), base.F64_convert_i32_u(v387))
	goto L9
L82:
	;
	v479 = v441
	goto L84
L83:
	;
	v479 = v477
	goto L84
L84:
	;
	v481 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	v482 = int64(56)
	v484 = int64(65280)
	v486 = int64(40)
	v489 = int64(16711680)
	v491 = int64(24)
	v493 = int64(4278190080)
	v495 = int64(8)
	v516 = v481<<(uint(v482)%64) | v481&v484<<(uint(v486)%64) | (v481&v489<<(uint(v491)%64) | v481&v493<<(uint(v495)%64)) | (int64(base.Ui64(v481)>>(uint(v495)%64))&v493 | int64(base.Ui64(v481)>>(uint(v491)%64))&v489 | (int64(base.Ui64(v481)>>(uint(v486)%64))&v484 | int64(base.Ui64(v481)>>(uint(v482)%64))))
	v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	v552 = v517<<(uint(v482)%64) | v517&v484<<(uint(v486)%64) | (v517&v489<<(uint(v491)%64) | v517&v493<<(uint(v495)%64)) | (int64(base.Ui64(v517)>>(uint(v495)%64))&v493 | int64(base.Ui64(v517)>>(uint(v491)%64))&v489 | (int64(base.Ui64(v517)>>(uint(v486)%64))&v484 | int64(base.Ui64(v517)>>(uint(v482)%64))))
	if v516 < v552 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v554 = v516
	goto L87
L86:
	;
	v554 = v552
	goto L87
L87:
	;
	v930 = base.F64_sub(base.F64_convert_i64_s(v479), base.F64_convert_i64_s(v554))
	v942 = base.F64_sub(base.F64_convert_i64_s(v441), base.F64_convert_i64_s(v516))
	goto L9
L88:
	;
	v633 = v595
	goto L90
L89:
	;
	v633 = v631
	goto L90
L90:
	;
	v635 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	v636 = int64(56)
	v638 = int64(65280)
	v640 = int64(40)
	v643 = int64(16711680)
	v645 = int64(24)
	v647 = int64(4278190080)
	v649 = int64(8)
	v670 = v635<<(uint(v636)%64) | v635&v638<<(uint(v640)%64) | (v635&v643<<(uint(v645)%64) | v635&v647<<(uint(v649)%64)) | (int64(base.Ui64(v635)>>(uint(v649)%64))&v647 | int64(base.Ui64(v635)>>(uint(v645)%64))&v643 | (int64(base.Ui64(v635)>>(uint(v640)%64))&v638 | int64(base.Ui64(v635)>>(uint(v636)%64))))
	v671 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	v706 = v671<<(uint(v636)%64) | v671&v638<<(uint(v640)%64) | (v671&v643<<(uint(v645)%64) | v671&v647<<(uint(v649)%64)) | (int64(base.Ui64(v671)>>(uint(v649)%64))&v647 | int64(base.Ui64(v671)>>(uint(v645)%64))&v643 | (int64(base.Ui64(v671)>>(uint(v640)%64))&v638 | int64(base.Ui64(v671)>>(uint(v636)%64))))
	if v670 < v706 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v708 = v670
	goto L93
L92:
	;
	v708 = v706
	goto L93
L93:
	;
	v930 = base.F64_sub(base.F64_convert_i64_s(v633), base.F64_convert_i64_s(v708))
	v942 = base.F64_sub(base.F64_convert_i64_s(v595), base.F64_convert_i64_s(v670))
	goto L9
L94:
	;
	v739 = v725
	goto L96
L95:
	;
	v739 = v737
	goto L96
L96:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v742 = int32(16)
	v745 = int32(-16711936)
	v747 = int32(8)
	v752 = base.F32_reinterpret_i32(int32(base.Ui32((v741^base.I32_rotr(v741, v742))&v745)>>(uint(v747)%32)) ^ base.I32_rotr(v741, v747))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v764 = base.F32_reinterpret_i32(int32(base.Ui32((v753^base.I32_rotr(v753, v742))&v745)>>(uint(v747)%32)) ^ base.I32_rotr(v753, v747))
	if base.F32_lt(v752, v764) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v766 = v752
	goto L99
L98:
	;
	v766 = v764
	goto L99
L99:
	;
	v930 = base.F64_sub(base.F64_promote_f32(v739), base.F64_promote_f32(v766))
	v942 = base.F64_sub(base.F64_promote_f32(v725), base.F64_promote_f32(v752))
	goto L9
L100:
	;
	v847 = v808
	goto L102
L101:
	;
	v847 = v845
	goto L102
L102:
	;
	v848 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	v849 = int64(56)
	v851 = int64(65280)
	v853 = int64(40)
	v856 = int64(16711680)
	v858 = int64(24)
	v860 = int64(4278190080)
	v862 = int64(8)
	v884 = base.F64_reinterpret_i64(v848<<(uint(v849)%64) | v848&v851<<(uint(v853)%64) | (v848&v856<<(uint(v858)%64) | v848&v860<<(uint(v862)%64)) | (int64(base.Ui64(v848)>>(uint(v862)%64))&v860 | int64(base.Ui64(v848)>>(uint(v858)%64))&v856 | (int64(base.Ui64(v848)>>(uint(v853)%64))&v851 | int64(base.Ui64(v848)>>(uint(v849)%64)))))
	v885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	v921 = base.F64_reinterpret_i64(v885<<(uint(v849)%64) | v885&v851<<(uint(v853)%64) | (v885&v856<<(uint(v858)%64) | v885&v860<<(uint(v862)%64)) | (int64(base.Ui64(v885)>>(uint(v862)%64))&v860 | int64(base.Ui64(v885)>>(uint(v858)%64))&v856 | (int64(base.Ui64(v885)>>(uint(v853)%64))&v851 | int64(base.Ui64(v885)>>(uint(v849)%64)))))
	if base.F64_gt(v921, v884) != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v923 = v884
	goto L105
L104:
	;
	v923 = v921
	goto L105
L105:
	;
	v930 = base.F64_sub(v847, v923)
	v942 = base.F64_sub(v808, v884)
	goto L9
L106:
	;
	goto L7
}
func F_rtree_d_mbr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v197 int64
	_ = v197
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v206 int64
	_ = v206
	var v208 int64
	_ = v208
	var v210 int64
	_ = v210
	var v212 int64
	_ = v212
	var v273 int64
	_ = v273
	var v274 int64
	_ = v274
	var v275 int64
	_ = v275
	var v277 int64
	_ = v277
	var v279 int64
	_ = v279
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v374, v374__h uint64
	_, _ = v374, v374__h
	var v377 int64
	_ = v377
	var v378 int64
	_ = v378
	var v379 int64
	_ = v379
	var v381 int64
	_ = v381
	var v383 int64
	_ = v383
	var v386 int64
	_ = v386
	var v388 int64
	_ = v388
	var v390 int64
	_ = v390
	var v392 int64
	_ = v392
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	if l2 <= int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	goto L3
L3:
	;
	v16 = l0 + int32(20)
	v17 = l1
	v18 = l2
	v19 = l3
	goto L4
L4:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	switch v27 {
	case 0:
		v460 = v19
		v461 = v27
		goto L7
	default:
		goto L6
	case 2:
		goto L19
	case 3:
		goto L18
	case 4:
		goto L14
	case 5:
		goto L10
	case 6:
		goto L9
	case 8:
		goto L17
	case 9:
		goto L13
	case 10:
		goto L12
	case 11:
		goto L11
	case 12:
		goto L16
	case 13:
		goto L15
	case 14:
		goto L20
	}
L5:
	;
	return
L6:
	;
	goto L5
L7:
	;
	v470 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(4))), 0, 2))))
	v472 = v470 << (uint(int32(1)) % 32)
	v476 = v461 - v472
	if int32(0) < v476 {
		v16 = v16 + int32(48)
		v17 = v17 + v472
		v18 = v476
		v19 = v460
		goto L4
	} else {
		goto L27
	}
L8:
	;
	v460 = v19 + int32(16)
	v461 = v18
	goto L7
L9:
	;
	v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	v379 = int64(56)
	v381 = int64(65280)
	v383 = int64(40)
	v386 = int64(16711680)
	v388 = int64(24)
	v390 = int64(4278190080)
	v392 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v378<<(uint(v379)%64) | v378&v381<<(uint(v383)%64) | (v378&v386<<(uint(v388)%64) | v378&v390<<(uint(v392)%64)) | (int64(base.Ui64(v378)>>(uint(v392)%64))&v390 | int64(base.Ui64(v378)>>(uint(v388)%64))&v386 | (int64(base.Ui64(v378)>>(uint(v383)%64))&v381 | int64(base.Ui64(v378)>>(uint(v379)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v377<<(uint(v379)%64) | v377&v381<<(uint(v383)%64) | (v377&v386<<(uint(v388)%64) | v377&v390<<(uint(v392)%64)) | (int64(base.Ui64(v377)>>(uint(v392)%64))&v390 | int64(base.Ui64(v377)>>(uint(v388)%64))&v386 | (int64(base.Ui64(v377)>>(uint(v383)%64))&v381 | int64(base.Ui64(v377)>>(uint(v379)%64))))
	goto L8
L10:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v350 = int32(16)
	v353 = int32(-16711936)
	v355 = int32(8)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	__sv2, __sv2__h = base.Simd_p_i32x4_splat(int32(base.Ui32((v349^base.I32_rotr(v349, v350))&v353)>>(uint(v355)%32)) ^ base.I32_rotr(v349, v355))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, int32(1), int32(base.Ui32((v361^base.I32_rotr(v361, v350))&v353)>>(uint(v355)%32))^base.I32_rotr(v361, v355))
	base.Simd_p_fx271(m, v19, __sv1, __sv1__h)
	goto L8
L11:
	;
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	v275 = int64(56)
	v277 = int64(65280)
	v279 = int64(40)
	v282 = int64(16711680)
	v284 = int64(24)
	v286 = int64(4278190080)
	v288 = int64(8)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i64_u(v274<<(uint(v275)%64) | v274&v277<<(uint(v279)%64) | (v274&v282<<(uint(v284)%64) | v274&v286<<(uint(v288)%64)) | (int64(base.Ui64(v274)>>(uint(v288)%64))&v286 | int64(base.Ui64(v274)>>(uint(v284)%64))&v282 | (int64(base.Ui64(v274)>>(uint(v279)%64))&v277 | int64(base.Ui64(v274)>>(uint(v275)%64)))))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i64_u(v273<<(uint(v275)%64) | v273&v277<<(uint(v279)%64) | (v273&v282<<(uint(v284)%64) | v273&v286<<(uint(v288)%64)) | (int64(base.Ui64(v273)>>(uint(v288)%64))&v286 | int64(base.Ui64(v273)>>(uint(v284)%64))&v282 | (int64(base.Ui64(v273)>>(uint(v279)%64))&v277 | int64(base.Ui64(v273)>>(uint(v275)%64)))))
	goto L8
L12:
	;
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	v199 = int64(56)
	v201 = int64(65280)
	v203 = int64(40)
	v206 = int64(16711680)
	v208 = int64(24)
	v210 = int64(4278190080)
	v212 = int64(8)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i64_s(v198<<(uint(v199)%64) | v198&v201<<(uint(v203)%64) | (v198&v206<<(uint(v208)%64) | v198&v210<<(uint(v212)%64)) | (int64(base.Ui64(v198)>>(uint(v212)%64))&v210 | int64(base.Ui64(v198)>>(uint(v208)%64))&v206 | (int64(base.Ui64(v198)>>(uint(v203)%64))&v201 | int64(base.Ui64(v198)>>(uint(v199)%64)))))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i64_s(v197<<(uint(v199)%64) | v197&v201<<(uint(v203)%64) | (v197&v206<<(uint(v208)%64) | v197&v210<<(uint(v212)%64)) | (int64(base.Ui64(v197)>>(uint(v212)%64))&v210 | int64(base.Ui64(v197)>>(uint(v208)%64))&v206 | (int64(base.Ui64(v197)>>(uint(v203)%64))&v201 | int64(base.Ui64(v197)>>(uint(v199)%64)))))
	goto L8
L13:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v173 = int32(16)
	v176 = int32(-16711936)
	v178 = int32(8)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_u(int32(base.Ui32((v172^base.I32_rotr(v172, v173))&v176)>>(uint(v178)%32)) ^ base.I32_rotr(v172, v178))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_u(int32(base.Ui32((v171^base.I32_rotr(v171, v173))&v176)>>(uint(v178)%32)) ^ base.I32_rotr(v171, v178))
	goto L8
L14:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v147 = int32(16)
	v150 = int32(-16711936)
	v152 = int32(8)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_s(int32(base.Ui32((v146^base.I32_rotr(v146, v147))&v150)>>(uint(v152)%32)) ^ base.I32_rotr(v146, v152))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_s(int32(base.Ui32((v145^base.I32_rotr(v145, v147))&v150)>>(uint(v152)%32)) ^ base.I32_rotr(v145, v152))
	goto L8
L15:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	v128 = int32(8)
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	v132 = int32(16)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_u(v126 | v127<<(uint(v128)%32) | v131<<(uint(v132)%32))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_u(v123 | v124<<(uint(v128)%32) | v125<<(uint(v132)%32))
	goto L8
L16:
	;
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v87 = v83 & int32(255) << (uint(int32(16)) % 32)
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v90 = v88 << (uint(int32(8)) % 32)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))))
	if v83 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))))
	v65 = int32(8)
	v70 = int32(65535)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_u((v64<<(uint(v65)%32) | int32(base.Ui32(v64)>>(uint(v65)%32))) & v70)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_u((v63<<(uint(v65)%32) | int32(base.Ui32(v63)>>(uint(v65)%32))) & v70)
	goto L8
L18:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))))
	v47 = int32(8)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_s(base.I32_extend16_s(v46<<(uint(v47)%32) | int32(base.Ui32(v46)>>(uint(v47)%32))))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_s(base.I32_extend16_s(v45<<(uint(v47)%32) | int32(base.Ui32(v45)>>(uint(v47)%32))))
	goto L8
L19:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_u(v36)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_u((v36 + int32(1)) & int32(255))
	goto L8
L20:
	;
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_s(v28)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_s(base.I32_extend8_s(v28 + int32(1)))
	goto L8
L21:
	;
	v100 = v87 | (v90 | v91) | int32(-16777216)
	goto L23
L22:
	;
	v100 = v87 | v91 | v90
	goto L23
L23:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	v105 = v101 & int32(255) << (uint(int32(16)) % 32)
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	v108 = v106 << (uint(int32(8)) % 32)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5, 1))))
	if v101 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v118 = v105 | (v108 | v109) | int32(-16777216)
	goto L26
L25:
	;
	v118 = v105 | v109 | v108
	goto L26
L26:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = base.F64_convert_i32_s(v118)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.F64_convert_i32_s(v100)
	goto L8
L27:
	;
	goto L6
}
func F_rtree_insert_level(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 420, 4)))
	v20 = v17 + l1*int32(68)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+l1<<(uint(int32(3))%32))), 0, 8)))
	if v25 == int64(-1) {
		v28 = F__mi_new(m, l0, v20)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v28 == int64(-1) {
				v117 = int32(-1)
				m.G0 = v14 + int32(16)
				return v117
			} else {
				v35 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v35)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
				v39 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))) = uint8(v39)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v42)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
				v46 = F_rtree_add_key(m, l0, v20, l2, l3, v44, v42)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
					v49 = F__mi_write_keypage(m, l0, v20, v28, v48)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						if v49 == int32(0) {
							v103 = v46
							v106 = v28
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 128, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+l1<<(uint(int32(3))%32))), 0, 8))) = v106
							v117 = v103
						} else {
							v117 = v35
						}
						m.G0 = v14 + int32(16)
						return v117
					}
				}
			}
		}
	} else {
		v56 = F_rtree_insert_req(m, l0, v20, l2, l3, v25, v14+int32(8), l4, int32(0))
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return int32(0)
		} else {
			if v56 != int32(1) {
				v117 = v56
				m.G0 = v14 + int32(16)
				return v117
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 320, 4)))
				v63 = v60 + v62
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 300, 4)))
				if v66 != 0 {
					v67 = int32(-128)
				} else {
					v67 = int32(0)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v67)
				v69 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))) = uint8(v69)
				v71 = int32(-1)
				v72 = F__mi_new(m, l0, v20)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					if v72 == int64(-1) {
						v117 = v71
						m.G0 = v14 + int32(16)
						return v117
					} else {
						v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10, 2))))
						v77 = v63 + v76
						F__mi_kpointer(m, l0, v77, v25)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v80 = v66 + v77
							v81 = F_rtree_set_key_mbr(m, l0, v20, v80, l3, v25)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								if v81 != 0 {
									v117 = v71
									m.G0 = v14 + int32(16)
									return v117
								} else {
									v84 = F_rtree_add_key(m, l0, v20, v80, l3, v63, int32(0))
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return int32(0)
									} else {
										if v84 == int32(-1) {
											v117 = v71
											m.G0 = v14 + int32(16)
											return v117
										} else {
											v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
											F__mi_kpointer(m, l0, v77, v88)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
												v92 = F_rtree_set_key_mbr(m, l0, v20, v80, l3, v91)
												mBase = m.M
												v93 = m.ExcPending
												if v93 != 0 {
													return int32(0)
												} else {
													if v92 != 0 {
														v117 = v71
														m.G0 = v14 + int32(16)
														return v117
													} else {
														v95 = F_rtree_add_key(m, l0, v20, v80, l3, v63, int32(0))
														mBase = m.M
														v96 = m.ExcPending
														if v96 != 0 {
															return int32(0)
														} else {
															if v95 == int32(-1) {
																v117 = v71
																m.G0 = v14 + int32(16)
																return v117
															} else {
																v99 = F__mi_write_keypage(m, l0, v20, v72, v63)
																mBase = m.M
																v100 = m.ExcPending
																if v100 != 0 {
																	return int32(0)
																} else {
																	if v99 != 0 {
																		v117 = v71
																	} else {
																		v103 = int32(1)
																		v106 = v72
																		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 128, 4)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+l1<<(uint(int32(3))%32))), 0, 8))) = v106
																		v117 = v103
																	}
																	m.G0 = v14 + int32(16)
																	return v117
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
		}
	}
}
