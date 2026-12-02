package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_rtree_find_first(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+l1<<(uint(int32(3))%32))), 0, 8)))
	if v12 == int64(-1) {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(137)
		return int32(-1)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 420, 4)))
		v26 = v23 + l1*int32(68)
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 14, 2))))
		if v27 != 0 {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
			base.MemoryCopy(m, v28, l2, v27)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = l3
		v33 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v33)
		v36 = F_rtree_find_req(m, l0, v26, v12, int32(0))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			return v36
		}
	}
}
func F_rtree_overlapping_area(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	mBase := m.M
	_ = mBase
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v43 float64
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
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
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v403 int64
	_ = v403
	var v405 int64
	_ = v405
	var v408 int64
	_ = v408
	var v410 int64
	_ = v410
	var v412 int64
	_ = v412
	var v414 int64
	_ = v414
	var v435 int64
	_ = v435
	var v436 int64
	_ = v436
	var v471 int64
	_ = v471
	var v473 int64
	_ = v473
	var v474 int64
	_ = v474
	var v475 int64
	_ = v475
	var v477 int64
	_ = v477
	var v479 int64
	_ = v479
	var v482 int64
	_ = v482
	var v484 int64
	_ = v484
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v509 int64
	_ = v509
	var v510 int64
	_ = v510
	var v545 int64
	_ = v545
	var v547 int64
	_ = v547
	var v553 int64
	_ = v553
	var v554 int64
	_ = v554
	var v556 int64
	_ = v556
	var v558 int64
	_ = v558
	var v561 int64
	_ = v561
	var v563 int64
	_ = v563
	var v565 int64
	_ = v565
	var v567 int64
	_ = v567
	var v588 int64
	_ = v588
	var v589 int64
	_ = v589
	var v624 int64
	_ = v624
	var v626 int64
	_ = v626
	var v627 int64
	_ = v627
	var v628 int64
	_ = v628
	var v630 int64
	_ = v630
	var v632 int64
	_ = v632
	var v635 int64
	_ = v635
	var v637 int64
	_ = v637
	var v639 int64
	_ = v639
	var v641 int64
	_ = v641
	var v662 int64
	_ = v662
	var v663 int64
	_ = v663
	var v698 int64
	_ = v698
	var v700 int64
	_ = v700
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v717 float32
	_ = v717
	var v718 int32
	_ = v718
	var v729 float32
	_ = v729
	var v731 float32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v743 float32
	_ = v743
	var v744 int32
	_ = v744
	var v755 float32
	_ = v755
	var v757 float32
	_ = v757
	var v765 int64
	_ = v765
	var v766 int64
	_ = v766
	var v768 int64
	_ = v768
	var v770 int64
	_ = v770
	var v773 int64
	_ = v773
	var v775 int64
	_ = v775
	var v777 int64
	_ = v777
	var v779 int64
	_ = v779
	var v801 float64
	_ = v801
	var v802 int64
	_ = v802
	var v838 float64
	_ = v838
	var v840 float64
	_ = v840
	var v841 int64
	_ = v841
	var v842 int64
	_ = v842
	var v844 int64
	_ = v844
	var v846 int64
	_ = v846
	var v849 int64
	_ = v849
	var v851 int64
	_ = v851
	var v853 int64
	_ = v853
	var v855 int64
	_ = v855
	var v877 float64
	_ = v877
	var v878 int64
	_ = v878
	var v914 float64
	_ = v914
	var v916 float64
	_ = v916
	var v941 float64
	_ = v941
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v951 float64
	_ = v951
	var v952 int32
	_ = v952
	var v964 float64
	_ = v964
	if l3 <= int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return float64(1)
L2:
	;
	goto L3
L3:
	;
	v29 = l0 + int32(20)
	v30 = l1
	v31 = l2
	v32 = l3
	v43 = float64(1)
	goto L5
L4:
	;
	return v964
L5:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	switch v51 {
	case 0:
		goto L7
	default:
		v964 = float64(-1)
		goto L4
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
L6:
	;
	v964 = v43
	goto L4
L7:
	;
	goto L6
L8:
	;
	v944 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29-int32(4))), 0, 2))))
	v946 = v944 << (uint(int32(1)) % 32)
	v951 = base.F64_mul(v43, v941)
	v952 = v32 - v946
	if int32(0) < v952 {
		v29 = v29 + int32(48)
		v30 = v30 + v946
		v31 = v31 + v946
		v32 = v952
		v43 = v951
		goto L5
	} else {
		goto L140
	}
L9:
	;
	v941 = base.F64_convert_i32_s(v63 - v55)
	goto L8
L10:
	;
	v765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v766 = int64(56)
	v768 = int64(65280)
	v770 = int64(40)
	v773 = int64(16711680)
	v775 = int64(24)
	v777 = int64(4278190080)
	v779 = int64(8)
	v801 = base.F64_reinterpret_i64(v765<<(uint(v766)%64) | v765&v768<<(uint(v770)%64) | (v765&v773<<(uint(v775)%64) | v765&v777<<(uint(v779)%64)) | (int64(base.Ui64(v765)>>(uint(v779)%64))&v777 | int64(base.Ui64(v765)>>(uint(v775)%64))&v773 | (int64(base.Ui64(v765)>>(uint(v770)%64))&v768 | int64(base.Ui64(v765)>>(uint(v766)%64)))))
	v802 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v838 = base.F64_reinterpret_i64(v802<<(uint(v766)%64) | v802&v768<<(uint(v770)%64) | (v802&v773<<(uint(v775)%64) | v802&v777<<(uint(v779)%64)) | (int64(base.Ui64(v802)>>(uint(v779)%64))&v777 | int64(base.Ui64(v802)>>(uint(v775)%64))&v773 | (int64(base.Ui64(v802)>>(uint(v770)%64))&v768 | int64(base.Ui64(v802)>>(uint(v766)%64)))))
	if base.F64_gt(v801, v838) != 0 {
		goto L131
	} else {
		goto L132
	}
L11:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v707 = int32(16)
	v710 = int32(-16711936)
	v712 = int32(8)
	v717 = base.F32_reinterpret_i32(int32(base.Ui32((v706^base.I32_rotr(v706, v707))&v710)>>(uint(v712)%32)) ^ base.I32_rotr(v706, v712))
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v729 = base.F32_reinterpret_i32(int32(base.Ui32((v718^base.I32_rotr(v718, v707))&v710)>>(uint(v712)%32)) ^ base.I32_rotr(v718, v712))
	if base.F32_gt(v717, v729) != 0 {
		goto L122
	} else {
		goto L123
	}
L12:
	;
	v553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	v554 = int64(56)
	v556 = int64(65280)
	v558 = int64(40)
	v561 = int64(16711680)
	v563 = int64(24)
	v565 = int64(4278190080)
	v567 = int64(8)
	v588 = v553<<(uint(v554)%64) | v553&v556<<(uint(v558)%64) | (v553&v561<<(uint(v563)%64) | v553&v565<<(uint(v567)%64)) | (int64(base.Ui64(v553)>>(uint(v567)%64))&v565 | int64(base.Ui64(v553)>>(uint(v563)%64))&v561 | (int64(base.Ui64(v553)>>(uint(v558)%64))&v556 | int64(base.Ui64(v553)>>(uint(v554)%64))))
	v589 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8)))
	v624 = v589<<(uint(v554)%64) | v589&v556<<(uint(v558)%64) | (v589&v561<<(uint(v563)%64) | v589&v565<<(uint(v567)%64)) | (int64(base.Ui64(v589)>>(uint(v567)%64))&v565 | int64(base.Ui64(v589)>>(uint(v563)%64))&v561 | (int64(base.Ui64(v589)>>(uint(v558)%64))&v556 | int64(base.Ui64(v589)>>(uint(v554)%64))))
	if v588 < v624 {
		goto L113
	} else {
		goto L114
	}
L13:
	;
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	v401 = int64(56)
	v403 = int64(65280)
	v405 = int64(40)
	v408 = int64(16711680)
	v410 = int64(24)
	v412 = int64(4278190080)
	v414 = int64(8)
	v435 = v400<<(uint(v401)%64) | v400&v403<<(uint(v405)%64) | (v400&v408<<(uint(v410)%64) | v400&v412<<(uint(v414)%64)) | (int64(base.Ui64(v400)>>(uint(v414)%64))&v412 | int64(base.Ui64(v400)>>(uint(v410)%64))&v408 | (int64(base.Ui64(v400)>>(uint(v405)%64))&v403 | int64(base.Ui64(v400)>>(uint(v401)%64))))
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8)))
	v471 = v436<<(uint(v401)%64) | v436&v403<<(uint(v405)%64) | (v436&v408<<(uint(v410)%64) | v436&v412<<(uint(v414)%64)) | (int64(base.Ui64(v436)>>(uint(v414)%64))&v412 | int64(base.Ui64(v436)>>(uint(v410)%64))&v408 | (int64(base.Ui64(v436)>>(uint(v405)%64))&v403 | int64(base.Ui64(v436)>>(uint(v401)%64))))
	if v435 < v471 {
		goto L104
	} else {
		goto L105
	}
L14:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v348 = int32(16)
	v351 = int32(-16711936)
	v353 = int32(8)
	v357 = int32(base.Ui32((v347^base.I32_rotr(v347, v348))&v351)>>(uint(v353)%32)) ^ base.I32_rotr(v347, v353)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v368 = int32(base.Ui32((v358^base.I32_rotr(v358, v348))&v351)>>(uint(v353)%32)) ^ base.I32_rotr(v358, v353)
	if base.Ui32(v357) < base.Ui32(v368) {
		goto L95
	} else {
		goto L96
	}
L15:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v295 = int32(16)
	v298 = int32(-16711936)
	v300 = int32(8)
	v304 = int32(base.Ui32((v294^base.I32_rotr(v294, v295))&v298)>>(uint(v300)%32)) ^ base.I32_rotr(v294, v300)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v315 = int32(base.Ui32((v305^base.I32_rotr(v305, v295))&v298)>>(uint(v300)%32)) ^ base.I32_rotr(v305, v300)
	if v304 < v315 {
		goto L86
	} else {
		goto L87
	}
L16:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 5, 1))))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))))
	v251 = int32(8)
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3, 1))))
	v255 = int32(16)
	v257 = v249 | v250<<(uint(v251)%32) | v254<<(uint(v255)%32)
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 5, 1))))
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 3, 1))))
	v266 = v258 | v259<<(uint(v251)%32) | v263<<(uint(v255)%32)
	if base.Ui32(v257) < base.Ui32(v266) {
		goto L77
	} else {
		goto L78
	}
L17:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	v170 = v168 << (uint(int32(8)) % 32)
	v171 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v175 = v171 & int32(255) << (uint(int32(16)) % 32)
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
	if v171 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L18:
	;
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))))
	v126 = int32(8)
	v131 = int32(65535)
	v132 = (v125<<(uint(v126)%32) | int32(base.Ui32(v125)>>(uint(v126)%32))) & v131
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2, 2))))
	v140 = (v133<<(uint(v126)%32) | int32(base.Ui32(v133)>>(uint(v126)%32))) & v131
	if base.Ui32(v132) < base.Ui32(v140) {
		goto L47
	} else {
		goto L48
	}
L19:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	v89 = int32(8)
	v94 = base.I32_extend16_s(v88<<(uint(v89)%32) | int32(base.Ui32(v88)>>(uint(v89)%32)))
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 2))))
	v101 = base.I32_extend16_s(v95<<(uint(v89)%32) | int32(base.Ui32(v95)>>(uint(v89)%32)))
	if v101 < v94 {
		goto L38
	} else {
		goto L39
	}
L20:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v68 = int32(1)
	v70 = int32(255)
	v71 = (v67 + v68) & v70
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v76 = (v72 + v68) & v70
	if base.Ui32(v71) < base.Ui32(v76) {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v53 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v53 < v52 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v55 = v52
	goto L24
L23:
	;
	v55 = v53
	goto L24
L24:
	;
	v56 = int32(1)
	v58 = base.I32_extend8_s(v52 + v56)
	v61 = base.I32_extend8_s(v53 + v56)
	if v58 < v61 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v63 = v58
	goto L27
L26:
	;
	v63 = v61
	goto L27
L27:
	;
	if v55 < v63 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	return float64(0)
L29:
	;
	v78 = v71
	goto L31
L30:
	;
	v78 = v76
	goto L31
L31:
	;
	if base.Ui32(v72) < base.Ui32(v67) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v80 = v67
	goto L34
L33:
	;
	v80 = v72
	goto L34
L34:
	;
	if base.Ui32(v80) < base.Ui32(v78) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v941 = base.F64_convert_i32_u((v78 - v80) & int32(255))
	goto L8
L36:
	;
	goto L37
L37:
	;
	return float64(0)
L38:
	;
	v103 = v94
	goto L40
L39:
	;
	v103 = v101
	goto L40
L40:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))))
	v105 = int32(8)
	v110 = base.I32_extend16_s(v104<<(uint(v105)%32) | int32(base.Ui32(v104)>>(uint(v105)%32)))
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2, 2))))
	v117 = base.I32_extend16_s(v111<<(uint(v105)%32) | int32(base.Ui32(v111)>>(uint(v105)%32)))
	if v110 < v117 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v119 = v110
	goto L43
L42:
	;
	v119 = v117
	goto L43
L43:
	;
	if v119 <= v103 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return float64(0)
L45:
	;
	goto L46
L46:
	;
	v941 = base.F64_convert_i32_s(v119 - v103)
	goto L8
L47:
	;
	v142 = v132
	goto L49
L48:
	;
	v142 = v140
	goto L49
L49:
	;
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	v144 = int32(8)
	v149 = int32(65535)
	v150 = (v143<<(uint(v144)%32) | int32(base.Ui32(v143)>>(uint(v144)%32))) & v149
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 2))))
	v158 = (v151<<(uint(v144)%32) | int32(base.Ui32(v151)>>(uint(v144)%32))) & v149
	if base.Ui32(v158) < base.Ui32(v150) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v160 = v150
	goto L52
L51:
	;
	v160 = v158
	goto L52
L52:
	;
	if base.Ui32(v160) < base.Ui32(v142) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v941 = base.F64_convert_i32_u((v142 - v160) & int32(65535))
	goto L8
L54:
	;
	goto L55
L55:
	;
	return float64(0)
L56:
	;
	v185 = v170 | v176 | v175 | int32(-16777216)
	goto L58
L57:
	;
	v185 = v175 | v176 | v170
	goto L58
L58:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))))
	v188 = v186 << (uint(int32(8)) % 32)
	v189 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v193 = v189 & int32(255) << (uint(int32(16)) % 32)
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2, 1))))
	if v189 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v203 = v188 | v194 | v193 | int32(-16777216)
	goto L61
L60:
	;
	v203 = v193 | v194 | v188
	goto L61
L61:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))))
	v206 = v204 << (uint(int32(8)) % 32)
	v207 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3, 1))))
	v211 = v207 & int32(255) << (uint(int32(16)) % 32)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 5, 1))))
	if v207 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v221 = v206 | v212 | v211 | int32(-16777216)
	goto L64
L63:
	;
	v221 = v211 | v212 | v206
	goto L64
L64:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 1))))
	v224 = v222 << (uint(int32(8)) % 32)
	v225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 3, 1))))
	v229 = v225 & int32(255) << (uint(int32(16)) % 32)
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 5, 1))))
	if v225 < int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v239 = v224 | v230 | v229 | int32(-16777216)
	goto L67
L66:
	;
	v239 = v229 | v230 | v224
	goto L67
L67:
	;
	if v221 < v239 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v241 = v221
	goto L70
L69:
	;
	v241 = v239
	goto L70
L70:
	;
	if v203 < v185 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v243 = v185
	goto L73
L72:
	;
	v243 = v203
	goto L73
L73:
	;
	if v243 < v241 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v941 = base.F64_convert_i32_s(v241 - v243)
	goto L8
L75:
	;
	goto L76
L76:
	;
	return float64(0)
L77:
	;
	v268 = v257
	goto L79
L78:
	;
	v268 = v266
	goto L79
L79:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	v271 = int32(8)
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v275 = int32(16)
	v277 = v269 | v270<<(uint(v271)%32) | v274<<(uint(v275)%32)
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v286 = v278 | v279<<(uint(v271)%32) | v283<<(uint(v275)%32)
	if base.Ui32(v286) < base.Ui32(v277) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v288 = v277
	goto L82
L81:
	;
	v288 = v286
	goto L82
L82:
	;
	if base.Ui32(v288) < base.Ui32(v268) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v941 = base.F64_convert_i32_u(v268 - v288)
	goto L8
L84:
	;
	goto L85
L85:
	;
	return float64(0)
L86:
	;
	v317 = v304
	goto L88
L87:
	;
	v317 = v315
	goto L88
L88:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v319 = int32(16)
	v322 = int32(-16711936)
	v324 = int32(8)
	v328 = int32(base.Ui32((v318^base.I32_rotr(v318, v319))&v322)>>(uint(v324)%32)) ^ base.I32_rotr(v318, v324)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v339 = int32(base.Ui32((v329^base.I32_rotr(v329, v319))&v322)>>(uint(v324)%32)) ^ base.I32_rotr(v329, v324)
	if v339 < v328 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v341 = v328
	goto L91
L90:
	;
	v341 = v339
	goto L91
L91:
	;
	if v341 < v317 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v941 = base.F64_convert_i32_s(v317 - v341)
	goto L8
L93:
	;
	goto L94
L94:
	;
	return float64(0)
L95:
	;
	v370 = v357
	goto L97
L96:
	;
	v370 = v368
	goto L97
L97:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v372 = int32(16)
	v375 = int32(-16711936)
	v377 = int32(8)
	v381 = int32(base.Ui32((v371^base.I32_rotr(v371, v372))&v375)>>(uint(v377)%32)) ^ base.I32_rotr(v371, v377)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v392 = int32(base.Ui32((v382^base.I32_rotr(v382, v372))&v375)>>(uint(v377)%32)) ^ base.I32_rotr(v382, v377)
	if base.Ui32(v392) < base.Ui32(v381) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v394 = v381
	goto L100
L99:
	;
	v394 = v392
	goto L100
L100:
	;
	if base.Ui32(v394) < base.Ui32(v370) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v941 = base.F64_convert_i32_u(v370 - v394)
	goto L8
L102:
	;
	goto L103
L103:
	;
	return float64(0)
L104:
	;
	v473 = v435
	goto L106
L105:
	;
	v473 = v471
	goto L106
L106:
	;
	v474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v475 = int64(56)
	v477 = int64(65280)
	v479 = int64(40)
	v482 = int64(16711680)
	v484 = int64(24)
	v486 = int64(4278190080)
	v488 = int64(8)
	v509 = v474<<(uint(v475)%64) | v474&v477<<(uint(v479)%64) | (v474&v482<<(uint(v484)%64) | v474&v486<<(uint(v488)%64)) | (int64(base.Ui64(v474)>>(uint(v488)%64))&v486 | int64(base.Ui64(v474)>>(uint(v484)%64))&v482 | (int64(base.Ui64(v474)>>(uint(v479)%64))&v477 | int64(base.Ui64(v474)>>(uint(v475)%64))))
	v510 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v545 = v510<<(uint(v475)%64) | v510&v477<<(uint(v479)%64) | (v510&v482<<(uint(v484)%64) | v510&v486<<(uint(v488)%64)) | (int64(base.Ui64(v510)>>(uint(v488)%64))&v486 | int64(base.Ui64(v510)>>(uint(v484)%64))&v482 | (int64(base.Ui64(v510)>>(uint(v479)%64))&v477 | int64(base.Ui64(v510)>>(uint(v475)%64))))
	if v545 < v509 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v547 = v509
	goto L109
L108:
	;
	v547 = v545
	goto L109
L109:
	;
	if v547 < v473 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v941 = base.F64_convert_i64_s(v473 - v547)
	goto L8
L111:
	;
	goto L112
L112:
	;
	return float64(0)
L113:
	;
	v626 = v588
	goto L115
L114:
	;
	v626 = v624
	goto L115
L115:
	;
	v627 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v628 = int64(56)
	v630 = int64(65280)
	v632 = int64(40)
	v635 = int64(16711680)
	v637 = int64(24)
	v639 = int64(4278190080)
	v641 = int64(8)
	v662 = v627<<(uint(v628)%64) | v627&v630<<(uint(v632)%64) | (v627&v635<<(uint(v637)%64) | v627&v639<<(uint(v641)%64)) | (int64(base.Ui64(v627)>>(uint(v641)%64))&v639 | int64(base.Ui64(v627)>>(uint(v637)%64))&v635 | (int64(base.Ui64(v627)>>(uint(v632)%64))&v630 | int64(base.Ui64(v627)>>(uint(v628)%64))))
	v663 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v698 = v663<<(uint(v628)%64) | v663&v630<<(uint(v632)%64) | (v663&v635<<(uint(v637)%64) | v663&v639<<(uint(v641)%64)) | (int64(base.Ui64(v663)>>(uint(v641)%64))&v639 | int64(base.Ui64(v663)>>(uint(v637)%64))&v635 | (int64(base.Ui64(v663)>>(uint(v632)%64))&v630 | int64(base.Ui64(v663)>>(uint(v628)%64))))
	if v698 < v662 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v700 = v662
	goto L118
L117:
	;
	v700 = v698
	goto L118
L118:
	;
	if v700 < v626 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v941 = base.F64_convert_i64_s(v626 - v700)
	goto L8
L120:
	;
	goto L121
L121:
	;
	return float64(0)
L122:
	;
	v731 = v717
	goto L124
L123:
	;
	v731 = v729
	goto L124
L124:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v733 = int32(16)
	v736 = int32(-16711936)
	v738 = int32(8)
	v743 = base.F32_reinterpret_i32(int32(base.Ui32((v732^base.I32_rotr(v732, v733))&v736)>>(uint(v738)%32)) ^ base.I32_rotr(v732, v738))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v755 = base.F32_reinterpret_i32(int32(base.Ui32((v744^base.I32_rotr(v744, v733))&v736)>>(uint(v738)%32)) ^ base.I32_rotr(v744, v738))
	if base.F32_lt(v743, v755) != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v757 = v743
	goto L127
L126:
	;
	v757 = v755
	goto L127
L127:
	;
	if base.F32_ge(v731, v757) == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v941 = base.F64_promote_f32(base.F32_sub(v757, v731))
	goto L8
L129:
	;
	goto L130
L130:
	;
	return float64(0)
L131:
	;
	v840 = v801
	goto L133
L132:
	;
	v840 = v838
	goto L133
L133:
	;
	v841 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	v842 = int64(56)
	v844 = int64(65280)
	v846 = int64(40)
	v849 = int64(16711680)
	v851 = int64(24)
	v853 = int64(4278190080)
	v855 = int64(8)
	v877 = base.F64_reinterpret_i64(v841<<(uint(v842)%64) | v841&v844<<(uint(v846)%64) | (v841&v849<<(uint(v851)%64) | v841&v853<<(uint(v855)%64)) | (int64(base.Ui64(v841)>>(uint(v855)%64))&v853 | int64(base.Ui64(v841)>>(uint(v851)%64))&v849 | (int64(base.Ui64(v841)>>(uint(v846)%64))&v844 | int64(base.Ui64(v841)>>(uint(v842)%64)))))
	v878 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8)))
	v914 = base.F64_reinterpret_i64(v878<<(uint(v842)%64) | v878&v844<<(uint(v846)%64) | (v878&v849<<(uint(v851)%64) | v878&v853<<(uint(v855)%64)) | (int64(base.Ui64(v878)>>(uint(v855)%64))&v853 | int64(base.Ui64(v878)>>(uint(v851)%64))&v849 | (int64(base.Ui64(v878)>>(uint(v846)%64))&v844 | int64(base.Ui64(v878)>>(uint(v842)%64)))))
	if base.F64_lt(v877, v914) != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v916 = v877
	goto L136
L135:
	;
	v916 = v914
	goto L136
L136:
	;
	if base.F64_ge(v840, v916) == int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v941 = base.F64_sub(v916, v840)
	goto L8
L138:
	;
	goto L139
L139:
	;
	return float64(0)
L140:
	;
	v964 = v951
	goto L4
}
