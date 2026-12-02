package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z28btr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tP9btr_pos_tS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int64
	_ = v265
	var v266 int64
	_ = v266
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int64
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v334 int64
	_ = v334
	var v335 int32
	_ = v335
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v359 int64
	_ = v359
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v404 int64
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v433 int64
	_ = v433
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v460 int64
	_ = v460
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v487 int64
	_ = v487
	var v499 int64
	_ = v499
	var v507 int64
	_ = v507
	var v515 int32
	_ = v515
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
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v555 int64
	_ = v555
	var v563 int32
	_ = v563
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v618 int64
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v627 int64
	_ = v627
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v640 int64
	_ = v640
	var v641 int32
	_ = v641
	var v667 int32
	_ = v667
	var v668 int64
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v681 int32
	_ = v681
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v709 int64
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v730 int32
	_ = v730
	var v733 int64
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v763 int32
	_ = v763
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v805 int32
	_ = v805
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v833 int32
	_ = v833
	var v836 int64
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v854 int32
	_ = v854
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v893 int64
	_ = v893
	var v895 int64
	_ = v895
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v909 int64
	_ = v909
	var v915 int64
	_ = v915
	var v917 int64
	_ = v917
	var v925 int64
	_ = v925
	var v940 int32
	_ = v940
	var v948 int64
	_ = v948
	var v987 int32
	_ = v987
	var v988 int64
	_ = v988
	var v994 int32
	_ = v994
	v5 = int32(0)
	v8 = int64(0)
	v22 = m.G0
	v24 = v22 - int32(1440)
	m.G0 = v24
	goto L1
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v26 == int32(-1) {
		v948 = v8
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v987 = int32(m.ExcTag)
	v988 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN5mtr_tD2Ev(m, v40)
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L179
	} else {
		goto L180
	}
L4:
	;
	m.G0 = v24 + int32(1440)
	return v948
L5:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v29&int32(8) != 0 {
		v948 = v8
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v32&int32(4) != 0 {
		v948 = v8
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 49, 1))))
	if v36&int32(8) != 0 {
		v948 = v8
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L12
L11:
	;
	goto L10
L12:
	;
	v40 = v24 + int32(720)
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 688, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 160, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v24 + int32(752)
	v55 = v24 + int32(884)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 176, 4))) = v55
	v58 = v24 + int32(892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 168, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 164, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 172, 4))) = v55
	goto L15
L13:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 676, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 672, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 680, 4))) = l1
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 704, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 712, 8))) = int64(0)
	v75 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 8))) = v68<<(uint(int64(32))%64) | v75
	v78 = int32(3)
	switch v62 - int32(1) {
	case 0:
		goto L18
	case 1:
		v83 = v78
		goto L16
	default:
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 708, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 624, 4))) = l1
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4))) = v86
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 616, 4))) = v88
	v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 656, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 648, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 640, 8))) = v90<<(uint(int64(32))%64) | v75
	switch v86 - int32(1) {
	case 0:
		goto L21
	case 1:
		v102 = v78
		goto L19
	default:
		goto L20
	}
L17:
	;
	v83 = v62
	goto L16
L18:
	;
	v83 = int32(4)
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 652, 4))) = v102
	v104 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 604, 4))) = v104
	v107 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v107)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 688, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 160, 4))) = v104
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 2))) = uint16(v104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v104
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 712, 4))) = v104
	v126 = v24 + int32(884)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 176, 4))) = v126
	v129 = v24 + int32(892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 168, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 164, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 172, 4))) = v126
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 6, 1))))
	v135 = v133 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 6, 1))) = uint8(v135)
	goto L22
L20:
	;
	v102 = v86
	goto L19
L21:
	;
	v102 = int32(4)
	goto L19
L22:
	;
	v137 = v104
	goto L23
L23:
	;
	v161 = base.AtomicRmwCmpxchg32(m, l1, int32(284), v137, v137+int32(1))
	v162 = base.B2i32(v161 == v137)
	if v162 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v169 = l1 + int32(160)
	if v162 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	if int32(0) <= v161 {
		v137 = v161
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	goto L27
L29:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v169)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L3
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
	if base.Ui32(v175) <= base.Ui32(v174) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L31
L33:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v24+int32(740), v24+int32(752), int32(8))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L3
	} else {
		goto L36
	}
L34:
	;
	v185 = v174
	goto L35
L35:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
	v189 = v186 + v185<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v169
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
	v194 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4))) = v193 + v194
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 232, 8)))
	v201 = int32(-1)
	v204 = v201
	v210 = v24
	v211 = int64(0)
	v213 = v201
	v216 = v194
	v217 = v5
	v218 = v5
	v219 = v194
	goto L40
L36:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
	v185 = v184
	goto L35
L37:
	;
	F__ZN5mtr_tD2Ev(m, v40)
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L3
	} else {
		goto L178
	}
L38:
	;
	F__ZN5mtr_t6commitEv(m, v40)
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L3
	} else {
		goto L162
	}
L39:
	;
	v811 = int32(0)
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 616, 4)))
	v813 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 2, 2))))
	if v813 == v811 {
		v833 = v811
		v836 = v709
		v837 = v710
		v838 = v810
		goto L38
	} else {
		goto L159
	}
L40:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 704, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 648, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 680, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 4)))
	v230 = int32(0)
	v232 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v227, v228, int32(1), v40, v230, v230)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L3
	} else {
		goto L42
	}
L41:
	;
	v805 = int32(0)
	if v216&int32(1) != 0 {
		v810 = v805
		goto L39
	} else {
		goto L158
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 704, 4))) = v232
	if v232 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	goto L41
L44:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 684, 4)))
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 680, 4)))
	v743 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v737, v738, v210, int32(0), int32(-1), v24+int32(604))
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L3
	} else {
		goto L150
	}
L45:
	;
	if v257 != 0 {
		v733 = v709
		v734 = v710
		v735 = v216
		v736 = v711
		goto L44
	} else {
		goto L146
	}
L46:
	;
	if base.Ui32(v699) < base.Ui32(int32(2)) {
		v709 = v555
		v710 = v213
		v711 = v218
		goto L45
	} else {
		goto L145
	}
L47:
	;
	F__ZN5mtr_t6commitEv(m, v40)
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L3
	} else {
		goto L138
	}
L48:
	;
	if v225 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 704, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 168, 4)))
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 64, 2))))
	v247 = int32(8)
	v253 = (v246<<(uint(v247)%32) | int32(base.Ui32(v246)>>(uint(v247)%32))) & int32(65535)
	if v204 == int32(-1) {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	if v225 == v226 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v40, int32(1), int32(2))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L3
	} else {
		goto L52
	}
L52:
	;
	goto L49
L53:
	;
	if v257 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	v257 = v253
	v258 = v253
	goto L53
L55:
	;
	goto L56
L56:
	;
	if v204 != v253 {
		goto L47
	} else {
		goto L57
	}
L57:
	;
	v257 = v204
	v258 = v217
	goto L53
L58:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 676, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 708, 4))) = v261
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 652, 4))) = v263
	goto L60
L59:
	;
	goto L60
L60:
	;
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 8)))
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 640, 8)))
	if v265 == v266 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v257 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 648, 4))) = v244
	v555 = v211
	v563 = v219
	goto L61
L63:
	;
	goto L64
L64:
	;
	if v213 == int32(-1) {
		v507 = v211
		v515 = v219
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 648, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 624, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 640, 4)))
	v525 = int32(0)
	v527 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v522, v523, int32(1), v40, v525, v525)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L3
	} else {
		goto L98
	}
L66:
	;
	v274 = F__ZN13btr_est_cur_t14search_on_pageEmmb(m, v24+int32(664), v257, int32(1))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	if v274 == int32(0) {
		goto L47
	} else {
		goto L68
	}
L68:
	;
	v278 = int32(0)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 704, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 168, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 4)))
	if v281 == int32(-1) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v507 = int64(10)
	v515 = v278
	goto L65
L70:
	;
	goto L71
L71:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 640, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 664, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 668, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 680, 4)))
	v294 = int32(8)
	v300 = int32(0)
	v302 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v288, int32(base.Ui32((v281^base.I32_rotr(v281, int32(16)))&int32(-16711936))>>(uint(v294)%32))^base.I32_rotr(v281, v294), int32(1), v40, v300, v300)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L3
	} else {
		goto L72
	}
L72:
	;
	if v302 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v507 = int64(10)
	v515 = v278
	goto L65
L74:
	;
	goto L75
L75:
	;
	v307 = v287 - v286
	if base.Ui32(v307) <= base.Ui32(v287) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v310 = v307
	goto L78
L77:
	;
	v310 = int32(0)
	goto L78
L78:
	;
	v311 = base.I64_extend_i32_u(v310)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 168, 4)))
	v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 64, 2))))
	v315 = int32(8)
	if v257 != (v314<<(uint(v315)%32)|int32(base.Ui32(v314)>>(uint(v315)%32)))&int32(65535) {
		v450 = int32(0)
		v460 = v311
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v499 = base.I64_div_u_s(v211*v487, base.I64_extend_i32_u(v477))
	v507 = v499
	v515 = v278
	goto L65
L80:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v40, v470-int32(1), v470)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L3
	} else {
		goto L96
	}
L81:
	;
	v325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(54))), 0, 2))))
	v326 = int32(8)
	v334 = base.I64_extend_i32_u(v325<<(uint(v326)%32)|int32(base.Ui32(v325)>>(uint(v326)%32)))&int64(65535) + v311
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 12, 4)))
	v345 = int32(base.Ui32((v335^base.I32_rotr(v335, int32(16)))&int32(-16711936))>>(uint(v326)%32)) ^ base.I32_rotr(v335, v326)
	if v285 != v345 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v349 = int32(1)
	v353 = v345
	v359 = v334
	goto L85
L83:
	;
	v433 = v334
	goto L84
L84:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v40, v443-int32(1), v443)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L3
	} else {
		goto L95
	}
L85:
	;
	v370 = int32(0)
	v372 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v288, v353, int32(1), v40, v370, v370)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L3
	} else {
		goto L87
	}
L86:
	;
	v433 = v404
	goto L84
L87:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v40, v374-int32(2), v374-int32(1))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L3
	} else {
		goto L88
	}
L88:
	;
	if v372 == int32(0) {
		v477 = v349
		v487 = v359
		goto L79
	} else {
		goto L89
	}
L89:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 168, 4)))
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 64, 2))))
	v385 = int32(8)
	if v257 != (v384<<(uint(v385)%32)|int32(base.Ui32(v384)>>(uint(v385)%32)))&int32(65535) {
		v450 = v349
		v460 = v359
		goto L80
	} else {
		goto L90
	}
L90:
	;
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+int32(54))), 0, 2))))
	v396 = int32(8)
	v404 = v359 + base.I64_extend_i32_u(v395<<(uint(v396)%32)|int32(base.Ui32(v395)>>(uint(v396)%32)))&int64(65535)
	v406 = v349 + int32(1)
	if v406 == int32(9) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v450 = int32(9)
	v460 = v404
	goto L80
L92:
	;
	goto L93
L93:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 12, 4)))
	v416 = int32(8)
	v420 = int32(base.Ui32((v410^base.I32_rotr(v410, int32(16)))&int32(-16711936))>>(uint(v416)%32)) ^ base.I32_rotr(v410, v416)
	if v420 != v285 {
		v349 = v406
		v353 = v420
		v359 = v404
		goto L85
	} else {
		goto L94
	}
L94:
	;
	goto L86
L95:
	;
	v507 = v433
	v515 = int32(1)
	goto L65
L96:
	;
	if v450 != 0 {
		v477 = v450
		v487 = v460
		goto L79
	} else {
		goto L97
	}
L97:
	;
	v507 = int64(10)
	v515 = v278
	goto L65
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 648, 4))) = v527
	if v527 == int32(0) {
		goto L47
	} else {
		goto L99
	}
L99:
	;
	if v521 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v40, int32(1), int32(2))
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L3
	} else {
		goto L103
	}
L101:
	;
	v537 = v527
	goto L102
L102:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 168, 4)))
	v539 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 64, 2))))
	v540 = int32(8)
	if v257 != (v539<<(uint(v540)%32)|int32(base.Ui32(v539)>>(uint(v540)%32)))&int32(65535) {
		goto L47
	} else {
		goto L104
	}
L103:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 648, 4)))
	v537 = v536
	goto L102
L104:
	;
	v555 = v507
	v563 = v515
	goto L61
L105:
	;
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v40, int32(0), int32(1))
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L3
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	if v213 == int32(-1) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	v580 = F__ZN13btr_est_cur_t14search_on_pageEmmb(m, v24+int32(664), v257, int32(1))
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L3
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v587 = F__ZN13btr_est_cur_t14search_on_pageEmmb(m, v24+int32(608), v257, int32(0))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L3
	} else {
		goto L114
	}
L112:
	;
	if v580 == int32(0) {
		goto L47
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	if v587 == int32(0) {
		goto L47
	} else {
		goto L115
	}
L115:
	;
	if v218 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v640 = int64(0)
	v641 = int32(0)
	if v257 == v641 {
		v833 = v641
		v836 = v640
		v837 = v213
		v838 = v641
		goto L38
	} else {
		goto L137
	}
L117:
	;
	if v213 != int32(-1) {
		v699 = v593
		goto L46
	} else {
		goto L136
	}
L118:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 664, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 608, 4)))
	if v593 == v594 {
		goto L117
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	if v213 != int32(-1) {
		goto L126
	} else {
		goto L127
	}
L121:
	;
	if base.Ui32(v594) <= base.Ui32(v593) {
		goto L116
	} else {
		goto L122
	}
L122:
	;
	v597 = int32(1)
	v600 = v594 + (v593 ^ int32(-1))
	if v600 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v709 = int64(0)
	v710 = v213
	v711 = v597
	goto L45
L124:
	;
	goto L125
L125:
	;
	v709 = base.I64_extend_i32_u(v600)
	v710 = v258 - v257
	v711 = v597
	goto L45
L126:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 608, 4)))
	v699 = v608
	goto L46
L127:
	;
	goto L128
L128:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 668, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 664, 4)))
	if base.Ui32(v609) <= base.Ui32(v610) {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	v630 = int32(1)
	v709 = v627 + base.I64_extend_i32_u(v626-v630)
	v710 = v629
	v711 = v630
	goto L45
L130:
	;
	v626 = v612
	v627 = int64(0)
	v629 = v258 - v257
	goto L129
L131:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 608, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v612) {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v618 = base.I64_extend_i32_u(v609 - v610)
	v619 = v258 - v257
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 608, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v620) {
		v626 = v620
		v627 = v618
		v629 = v619
		goto L129
	} else {
		goto L135
	}
L134:
	;
	v709 = v555
	v710 = int32(-1)
	v711 = int32(1)
	goto L45
L135:
	;
	v709 = v618
	v710 = v619
	v711 = int32(1)
	goto L45
L136:
	;
	v709 = v555
	v710 = int32(-1)
	v711 = int32(0)
	goto L45
L137:
	;
	v733 = v640
	v734 = v213
	v735 = v641
	v736 = int32(1)
	goto L44
L138:
	;
	v668 = int64(0)
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 604, 4)))
	if v669 == int32(0) {
		v925 = v668
		goto L37
	} else {
		goto L139
	}
L139:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 8, 4)))
	if v672 == int32(0) {
		v925 = v668
		goto L37
	} else {
		goto L140
	}
L140:
	;
	v681 = v672
	goto L141
L141:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v669, v681)
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L3
	} else {
		goto L143
	}
L142:
	;
	v925 = v668
	goto L37
L143:
	;
	if v696 != 0 {
		v681 = v696
		goto L141
	} else {
		goto L144
	}
L144:
	;
	goto L142
L145:
	;
	v709 = v555 + base.I64_extend_i32_u(v699-int32(1))
	v710 = v213
	v711 = v218
	goto L45
L146:
	;
	if v216 == int32(0) {
		goto L43
	} else {
		goto L147
	}
L147:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 672, 4)))
	v715 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2, 2))))
	if v715 == int32(0) {
		goto L43
	} else {
		goto L148
	}
L148:
	;
	v719 = int32(1)
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 684, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v730 = base.B2i32(v721&(v723-v719)&int32(65531) != int32(112))
	if v216&v719 != 0 {
		v810 = v730
		goto L39
	} else {
		goto L149
	}
L149:
	;
	v833 = int32(0)
	v836 = v709
	v837 = v710
	v838 = v730
	goto L38
L150:
	;
	v745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 2, 2))))
	v747 = v745 - int32(1)
	if v747 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v751 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743+v747<<(uint(int32(1))%32))), 4, 2))))
	v755 = v751 & int32(16383)
	goto L153
L152:
	;
	v755 = int32(0)
	goto L153
L153:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v755)), 0, 4)))
	v763 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 4))) = int32(base.Ui32((v757^base.I32_rotr(v757, int32(16)))&int32(-16711936))>>(uint(v763)%32)) ^ base.I32_rotr(v757, v763)
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 628, 4)))
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 624, 4)))
	v775 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v769, v770, v743, int32(0), int32(-1), v24+int32(604))
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L3
	} else {
		goto L154
	}
L154:
	;
	v777 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 2, 2))))
	v779 = v777 - int32(1)
	if v779 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v783 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+v779<<(uint(int32(1))%32))), 4, 2))))
	v787 = v783 & int32(16383)
	goto L157
L156:
	;
	v787 = int32(0)
	goto L157
L157:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+v787)), 0, 4)))
	v797 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 640, 4))) = int32(base.Ui32((v791^base.I32_rotr(v791, int32(16)))&int32(-16711936))>>(uint(v797)%32)) ^ base.I32_rotr(v791, v797)
	v204 = v257 - int32(1)
	v210 = v775
	v211 = v733
	v213 = v734
	v216 = v735
	v217 = v258
	v218 = v736
	v219 = v563
	goto L40
L158:
	;
	v833 = int32(0)
	v836 = v709
	v837 = v710
	v838 = v805
	goto L38
L159:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4)))
	switch v816 - int32(3) {
	case 0:
		goto L160
	case 1:
		goto L161
	default:
		v833 = v811
		v836 = v709
		v837 = v710
		v838 = v810
		goto L38
	}
L160:
	;
	v821 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 628, 2))))
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v826 = v821 & (v823 - int32(1))
	v833 = base.B2i32(v826 != int32(99)) & base.B2i32(v826 != int32(101))
	v836 = v709
	v837 = v710
	v838 = v810
	goto L38
L161:
	;
	v819 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 660, 2))))
	v833 = base.B2i32(base.Ui32(v813) <= base.Ui32(v819))
	v836 = v709
	v837 = v710
	v838 = v810
	goto L38
L162:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 604, 4)))
	if v842 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v893 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v893
	v895 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 640, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = v895
	if v563 == int32(0) {
		v909 = v836
		goto L170
	} else {
		goto L171
	}
L164:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 8, 4)))
	if v845 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v854 = v845
	goto L166
L166:
	;
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v842, v854)
	mBase = m.M
	v871 = m.ExcPending
	if v871 != 0 {
		goto L3
	} else {
		goto L168
	}
L167:
	;
	goto L163
L168:
	;
	if v869 != 0 {
		v854 = v869
		goto L166
	} else {
		goto L169
	}
L169:
	;
	goto L167
L170:
	;
	v915 = v909 << (uint(base.I64_extend_i32_u(base.B2i32(v563 == int32(0))&base.B2i32(base.Ui32(v837) < base.Ui32(v258)))) % 64)
	if base.Ui64(v915) < base.Ui64(v198) {
		goto L175
	} else {
		goto L176
	}
L171:
	;
	if v893 != v895 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v909 = base.I64_extend_i32_u(v833) + (v836 + base.I64_extend_i32_u(v838))
	goto L170
L173:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 664, 4)))
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 608, 4)))
	if v900 != v901 {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v909 = base.I64_extend_i32_u(v833 & v838)
	goto L170
L175:
	;
	v917 = v915
	goto L177
L176:
	;
	v917 = v198
	goto L177
L177:
	;
	v925 = v917
	goto L37
L178:
	;
	v948 = v925
	goto L4
L179:
	;
	return int64(0)
L180:
	;
	{
		m.ExcTag = uint32(v987)
		m.ExcVals[0] = uint64(v988)
		m.ExcPending = 1
	}
	goto L179
}
func F__Z28calc_lookup_values_from_condP3THDP4ItemP10TABLE_LISTP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	v5 = int32(0)
	if l1 == v5 {
		v67 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v67
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v11 == int32(11) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 872, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 112, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L3
	} else {
		goto L23
	}
L8:
	;
	if v19 != int32(12) {
		v67 = v5
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v24 == int32(0) {
		v67 = v5
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v28 = v24
	v32 = v23
	goto L11
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	v67 = v5
	goto L1
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v52 != 0 {
		v28 = v52
		v32 = v51
		goto L11
	} else {
		goto L22
	}
L14:
	;
	if v35 == int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v39 = F__Z16get_lookup_valueP3THDP9Item_funcP10TABLE_LISTP22st_lookup_field_values(m, l0, v28, l2, l3)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L3
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v45 = F__Z28calc_lookup_values_from_condP3THDP4ItemP10TABLE_LISTP22st_lookup_field_values(m, l0, v28, l2, l3)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L3
	} else {
		goto L20
	}
L18:
	;
	if v39 == int32(0) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	return int32(1)
L20:
	;
	if v45 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	return int32(1)
L22:
	;
	goto L12
L23:
	;
	if v56 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v60 = F__Z16get_lookup_valueP3THDP9Item_funcP10TABLE_LISTP22st_lookup_field_values(m, l0, l1, l2, l3)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L3
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v67 = int32(0)
	goto L1
L27:
	;
	if v60 != 0 {
		v67 = int32(1)
		goto L1
	} else {
		goto L28
	}
L28:
	;
	goto L26
}
func F__Z28ddl_log_release_memory_entryP23st_ddl_log_memory_entry(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = int32(27498776)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = l0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v10 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v4
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v4
	}
	if v4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v10
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1)
	return
}
func F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v197 int32
	_ = v197
	v17 = m.G0
	v18 = int32(16)
	v19 = v17 - v18
	m.G0 = v19
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v23)&l0)), 34, 4)))
	v32 = int32(8)
	v37 = F__ZN5mtr_t12x_lock_spaceEj(m, l4, int32(base.Ui32((v26^base.I32_rotr(v26, v18))&int32(-16711936))>>(uint(v32)%32))^base.I32_rotr(v26, v32))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		return int32(0)
	} else {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 192, 4)))
		if v41&int32(16) == int32(0) {
		} else {
		}
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v26 != v56 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(37)
			v197 = int32(0)
			m.G0 = v19 + int32(16)
			return v197
		} else {
			v58 = int32(0)
			v59 = base.I64_extend_i32_u(v26)
			v60 = int64(56)
			v62 = int64(65280)
			v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
			v69 = v67 << (uint(int64(32)) % 64)
			v70 = v69 | v59
			v71 = int64(16711680)
			v73 = int64(24)
			v75 = int64(4278190080)
			v77 = int64(8)
			v102 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v59<<(uint(v60)%64)|v59&v62<<(uint(int64(40))%64)|(v70&v71<<(uint(v73)%64)|v70&v75<<(uint(v77)%64))|(v67<<(uint(v73)%64)&v75|v67<<(uint(v77)%64)&v71|(int64(base.Ui64(v67)>>(uint(v77)%64))&v62|int64(base.Ui64(v69)>>(uint(v60)%64)))), int32(4), v58, int32(16), l4, l6)
			mBase = m.M
			v103 = m.ExcPending
			if v103 != 0 {
				return int32(0)
			} else {
				if v102 == int32(0) {
					v197 = v58
					m.G0 = v19 + int32(16)
					return v197
				} else {
					v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
					v107 = int32(8)
					v113 = (v106<<(uint(v107)%32) | int32(base.Ui32(v106)>>(uint(v107)%32))) & int32(65535)
					v116 = base.AtomicLoad32_16u(m, v102, int32(178))
					v118 = v116 & int32(7)
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
					if v118 != 0 {
						v122 = int32(512) << (uint(v118) % 32)
					} else {
						v122 = v121
					}
					if base.Ui32(v122) <= base.Ui32(v113) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(37)
						v197 = int32(0)
						m.G0 = v19 + int32(16)
						return v197
					} else {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
						v125 = v124 + v113
						v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
						if v126 == int64(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(37)
							v197 = int32(0)
							m.G0 = v19 + int32(16)
							return v197
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 60, 4)))
							v135 = int32(8)
							v139 = int32(base.Ui32((v129^base.I32_rotr(v129, int32(16)))&int32(-16711936))>>(uint(v135)%32)) ^ base.I32_rotr(v129, v135)
							v140 = int32(97937874)
							if base.B2i32(base.Ui32(v139) < base.Ui32(v140))-base.B2i32(base.Ui32(v140) < base.Ui32(v139)) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(37)
								v197 = int32(0)
								m.G0 = v19 + int32(16)
								return v197
							} else {
								v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 192, 1))))
								if v145&int32(16) != 0 {
									if l3 != 0 {
										v154 = F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m, v37, v125, v102, l1, l2, l4, l5, l6)
										mBase = m.M
										v155 = m.ExcPending
										if v155 != 0 {
											return int32(0)
										} else {
											v197 = v154
											m.G0 = v19 + int32(16)
											return v197
										}
									} else {
										v156 = int32(0)
										v161 = F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m, v19+int32(12), v37, int32(2), v156, l4)
										mBase = m.M
										v162 = m.ExcPending
										if v162 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v161
											if v161 != 0 {
												v197 = v156
												m.G0 = v19 + int32(16)
												return v197
											} else {
												v164 = F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m, v37, v125, v102, l1, l2, l4, l5, l6)
												mBase = m.M
												v165 = m.ExcPending
												if v165 != 0 {
													return int32(0)
												} else {
													v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
													if v166 == int32(0) {
														v197 = v164
														m.G0 = v19 + int32(16)
														return v197
													} else {
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4)))
														if base.Ui32(v169) < base.Ui32(v166) {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8668937), int32(8595088), int32(487))
															mBase = m.M
															v175 = m.ExcPending
															if v175 != 0 {
																m.ExcPending = 0
																m.G0 = v19
																F__ZSt9terminatev(m)
																mBase = m.M
																v181 = m.ExcPending
																if v181 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4))) = v169 - v166
															v197 = v164
															m.G0 = v19 + int32(16)
															return v197
														}
													}
												}
											}
										}
									}
								} else {
									v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 2))))
									if v148 == int32(768) {
										if l3 != 0 {
											v154 = F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m, v37, v125, v102, l1, l2, l4, l5, l6)
											mBase = m.M
											v155 = m.ExcPending
											if v155 != 0 {
												return int32(0)
											} else {
												v197 = v154
												m.G0 = v19 + int32(16)
												return v197
											}
										} else {
											v156 = int32(0)
											v161 = F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m, v19+int32(12), v37, int32(2), v156, l4)
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v161
												if v161 != 0 {
													v197 = v156
													m.G0 = v19 + int32(16)
													return v197
												} else {
													v164 = F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m, v37, v125, v102, l1, l2, l4, l5, l6)
													mBase = m.M
													v165 = m.ExcPending
													if v165 != 0 {
														return int32(0)
													} else {
														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
														if v166 == int32(0) {
															v197 = v164
															m.G0 = v19 + int32(16)
															return v197
														} else {
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4)))
															if base.Ui32(v169) < base.Ui32(v166) {
																F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8668937), int32(8595088), int32(487))
																mBase = m.M
																v175 = m.ExcPending
																if v175 != 0 {
																	m.ExcPending = 0
																	m.G0 = v19
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v181 = m.ExcPending
																	if v181 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4))) = v169 - v166
																v197 = v164
																m.G0 = v19 + int32(16)
																return v197
															}
														}
													}
												}
											}
										}
									} else {
										F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v102, int32(3), l4)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											if l3 != 0 {
												v154 = F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m, v37, v125, v102, l1, l2, l4, l5, l6)
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return int32(0)
												} else {
													v197 = v154
													m.G0 = v19 + int32(16)
													return v197
												}
											} else {
												v156 = int32(0)
												v161 = F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m, v19+int32(12), v37, int32(2), v156, l4)
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v161
													if v161 != 0 {
														v197 = v156
														m.G0 = v19 + int32(16)
														return v197
													} else {
														v164 = F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m, v37, v125, v102, l1, l2, l4, l5, l6)
														mBase = m.M
														v165 = m.ExcPending
														if v165 != 0 {
															return int32(0)
														} else {
															v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
															if v166 == int32(0) {
																v197 = v164
																m.G0 = v19 + int32(16)
																return v197
															} else {
																v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4)))
																if base.Ui32(v169) < base.Ui32(v166) {
																	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8668937), int32(8595088), int32(487))
																	mBase = m.M
																	v175 = m.ExcPending
																	if v175 != 0 {
																		m.ExcPending = 0
																		m.G0 = v19
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v181 = m.ExcPending
																		if v181 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4))) = v169 - v166
																	v197 = v164
																	m.G0 = v19 + int32(16)
																	return v197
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
func F__Z28infer_derived_key_statisticsP18st_select_lex_unitP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v403 int32
	_ = v403
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v483 int32
	_ = v483
	var v484 int64
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v505 int32
	_ = v505
	var v506 int64
	_ = v506
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v529 int32
	_ = v529
	var v530 int64
	_ = v530
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v556 int32
	_ = v556
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	goto L3
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(16257352)
	if v544 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L2:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))))
	v544 = v539
	v556 = v540
	goto L1
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10300, 4)))
	if v22 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	goto L2
L5:
	;
	v529 = int32(m.ExcTag)
	v530 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v535 = F__ZN18Json_writer_objectD2Ev(m, v18+int32(32))
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L151
	} else {
		goto L152
	}
L6:
	;
	goto L26
L7:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))) = uint8(v63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(16257352)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v67
	if v67 == v63 {
		v80 = v63
		goto L6
	} else {
		goto L23
	}
L8:
	;
	v56 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))) = uint8(v56)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(16257352)
	v80 = v56
	goto L6
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4)))
	if v51 == int32(0) {
		goto L7
	} else {
		goto L22
	}
L10:
	;
	if v46 == int32(0) {
		goto L8
	} else {
		goto L21
	}
L11:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 1))) = uint8(v32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(16257352)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v36
	if v36 == v32 {
		v50 = v22
		goto L9
	} else {
		goto L16
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
	if v23 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 1))) = uint8(v26)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(16257352)
	v46 = v22
	goto L10
L15:
	;
	goto L14
L16:
	;
	goto L17
L17:
	;
	F__ZN11Json_writer12start_objectEv(m, v36)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 10300, 4)))
	v46 = v44
	goto L10
L19:
	;
	goto L5
L20:
	;
	goto L18
L21:
	;
	v50 = v46
	goto L9
L22:
	;
	goto L8
L23:
	;
	v74 = F__ZN11Json_writer10add_memberEPKc(m, v67, int32(8501648))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	F__ZN11Json_writer12start_objectEv(m, v67)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v80 = v67
	goto L6
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 168, 4)))
	if v82 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L4
L28:
	;
	v505 = int32(m.ExcTag)
	v506 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v511 = F__ZN18Json_writer_objectD2Ev(m, v18+int32(16))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L5
	} else {
		goto L150
	}
L29:
	;
	if v80 != 0 {
		goto L43
	} else {
		goto L44
	}
L30:
	;
	v109 = int32(8951523)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 172, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 184, 1))))
	if v87 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v86)), 0, 1))))
	if v91 == int32(0) {
		v109 = v82
		goto L29
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v95 = v81 + int32(168)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 176, 4)))
	if base.Ui32(v96) <= base.Ui32(v86) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v109 = v107
	goto L29
L38:
	;
	v100 = F__ZN13Binary_string11realloc_rawEm(m, v95, v86+int32(1))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L28
	} else {
		goto L41
	}
L39:
	;
	v103 = v82
	goto L40
L40:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v86)), 0, 1))) = uint8(v105)
	goto L37
L41:
	;
	if v100 != 0 {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v103 = v102
	goto L40
L43:
	;
	v112 = F__ZN11Json_writer10add_memberEPKc(m, v80, int32(8502306))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L28
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 368, 4)))
	if l2 != v129 {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	F__ZN11Json_writer7add_strEPKc(m, v80, v109)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L28
	} else {
		goto L47
	}
L47:
	;
	v117 = F__ZN11Json_writer10add_memberEPKc(m, v80, int32(8637023))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L28
	} else {
		goto L48
	}
L48:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v80, v119, v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L28
	} else {
		goto L49
	}
L49:
	;
	v124 = F__ZN11Json_writer10add_memberEPKc(m, v80, int32(8461569))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L28
	} else {
		goto L50
	}
L50:
	;
	F__ZN11Json_writer6add_llEx(m, v80, base.I64_extend_i32_u(l2))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L28
	} else {
		goto L51
	}
L51:
	;
	goto L45
L52:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 10300, 4)))
	if v159 != 0 {
		goto L68
	} else {
		goto L69
	}
L53:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	if v131 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	if v140 == int32(0) {
		goto L52
	} else {
		goto L60
	}
L55:
	;
	goto L54
L56:
	;
	v140 = int32(0)
	goto L55
L57:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v134 != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v135 = int32(1)
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 41, 1))))
	if v136&v135 != 0 {
		v140 = v135
		goto L55
	} else {
		goto L59
	}
L59:
	;
	goto L56
L60:
	;
	if v80 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v144 = F__ZN11Json_writer10add_memberEPKc(m, v80, int32(8559429))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L28
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+l2<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(1)
	v544 = v80
	v556 = int32(0)
	goto L1
L64:
	;
	F__ZN11Json_writer6add_llEx(m, v80, int64(1))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L28
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	goto L75
L67:
	;
	v170 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v170)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16762568)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v174
	if v174 == v170 {
		v186 = v170
		goto L66
	} else {
		goto L72
	}
L68:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 36, 4)))
	if v160 == int32(0) {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v163 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v163)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16762568)
	v186 = v163
	goto L66
L71:
	;
	goto L70
L72:
	;
	v181 = F__ZN11Json_writer10add_memberEPKc(m, v174, int32(8456040))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L28
	} else {
		goto L73
	}
L73:
	;
	F__ZN11Json_writer11start_arrayEv(m, v174)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L28
	} else {
		goto L74
	}
L74:
	;
	v186 = v174
	goto L66
L75:
	;
	v194 = v20
	v199 = int32(0)
	v200 = v186
	v201 = int32(1)
	goto L78
L76:
	;
	goto L27
L77:
	;
	v483 = int32(m.ExcTag)
	v484 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v487 = F__ZN17Json_writer_arrayD2Ev(m, v18)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L28
	} else {
		goto L149
	}
L78:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 368, 4)))
	if l2 != v203 {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v444 != 0 {
		goto L141
	} else {
		goto L142
	}
L80:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v443 != 0 {
		v194 = v443
		v199 = v439
		v200 = v440
		v201 = v441
		goto L78
	} else {
		goto L140
	}
L81:
	;
	v421 = int32(0)
	if v186 == v421 {
		goto L136
	} else {
		goto L137
	}
L82:
	;
	v226 = v194 + int32(336)
	if l2 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L83:
	;
	v219 = int32(0)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 332, 4)))
	if v220 == v219 {
		v417 = v199
		goto L81
	} else {
		goto L91
	}
L84:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 32, 1))))
	if v205&int32(1) == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	if v200 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	F__ZN11Json_writer7add_strEPKc(m, v186, int32(8580796))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L77
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v213 = int32(1)
	v215 = v199 + v213
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 332, 4)))
	if v216 == int32(0) {
		v439 = v215
		v440 = v200
		v441 = v201
		goto L80
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	v223 = v215
	v224 = v213
	goto L82
L91:
	;
	v223 = v199
	v224 = v219
	goto L82
L92:
	;
	if v200 != 0 {
		goto L132
	} else {
		goto L133
	}
L93:
	;
	if v224 == int32(0) {
		v417 = v223
		goto L81
	} else {
		goto L131
	}
L94:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	if v229 == int32(0) {
		goto L92
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v249 = v226
	goto L100
L97:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 396, 4)))
	v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v233)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L77
	} else {
		goto L98
	}
L98:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 112, 4)))
	v240 = m.T0[v239].(func(*base.Module, int32) int32)(m, v236)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L77
	} else {
		goto L99
	}
L99:
	;
	goto L93
L100:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	if v257 == int32(0) {
		goto L92
	} else {
		goto L102
	}
L101:
	;
	goto L93
L102:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 4, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 396, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32) int32)(m, v261)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L77
	} else {
		goto L103
	}
L103:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 112, 4)))
	v268 = m.T0[v267].(func(*base.Module, int32) int32)(m, v264)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L77
	} else {
		goto L104
	}
L104:
	;
	if v268 != 0 {
		goto L93
	} else {
		goto L105
	}
L105:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 56, 4)))
	if v271 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if int32(0) <= v357 {
		v249 = v257
		goto L100
	} else {
		goto L130
	}
L107:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 52, 4)))
	v277 = v270
	v279 = int32(0)
	goto L110
L108:
	;
	goto L109
L109:
	;
	v331 = v270
	v333 = int32(0)
	goto L126
L110:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 28, 4)))
	if v290 == v271 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L93
L112:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 24, 4)))
	v293 = int32(0)
	if v271 == v293 {
		v317 = v293
		goto L116
	} else {
		goto L117
	}
L113:
	;
	goto L114
L114:
	;
	v325 = v279 + int32(1)
	if l2 != v325 {
		v277 = v277 + int32(28)
		v279 = v325
		goto L110
	} else {
		goto L125
	}
L115:
	;
	if v317 == int32(0) {
		v357 = v279
		goto L106
	} else {
		goto L124
	}
L116:
	;
	goto L115
L117:
	;
	v298 = v272
	v299 = v292
	v300 = v271
	goto L118
L118:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
	if v304 == v305 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v317 = v304 - v305
	goto L116
L120:
	;
	v307 = int32(1)
	v312 = v300 - v307
	if v312 != 0 {
		v298 = v298 + v307
		v299 = v299 + v307
		v300 = v312
		goto L118
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	goto L119
L123:
	;
	v317 = v293
	goto L116
L124:
	;
	goto L114
L125:
	;
	goto L111
L126:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 28, 4)))
	if v344 == int32(0) {
		v357 = v333
		goto L106
	} else {
		goto L128
	}
L127:
	;
	goto L93
L128:
	;
	v350 = v333 + int32(1)
	if l2 != v350 {
		v331 = v331 + int32(28)
		v333 = v350
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	goto L101
L131:
	;
	v439 = v223
	v440 = v200
	v441 = v201
	goto L80
L132:
	;
	F__ZN11Json_writer7add_strEPKc(m, v186, int32(8415935))
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L77
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v439 = v223 + int32(1)
	v440 = v200
	v441 = v201
	goto L80
L135:
	;
	goto L134
L136:
	;
	v439 = v417
	v440 = int32(0)
	v441 = v421
	goto L80
L137:
	;
	goto L138
L138:
	;
	F__ZN11Json_writer7add_strEPKc(m, v186, int32(8411789))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L77
	} else {
		goto L139
	}
L139:
	;
	v439 = v417
	v440 = v186
	v441 = v421
	goto L80
L140:
	;
	goto L79
L141:
	;
	F__ZN11Json_writer9end_arrayEv(m, v444)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L77
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v447 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v447)
	if v441 == int32(0) {
		goto L2
	} else {
		goto L145
	}
L144:
	;
	goto L143
L145:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+l2<<(uint(int32(2))%32)-int32(4))), 0, 4))) = v439
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if v458 == int32(0) {
		goto L2
	} else {
		goto L146
	}
L146:
	;
	v462 = F__ZN11Json_writer10add_memberEPKc(m, v458, int32(8621801))
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L77
	} else {
		goto L147
	}
L147:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	F__ZN11Json_writer6add_llEx(m, v464, base.I64_extend_i32_u(v439))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L77
	} else {
		goto L148
	}
L148:
	;
	goto L76
L149:
	;
	{
		m.ExcTag = uint32(v483)
		m.ExcVals[0] = uint64(v484)
		m.ExcPending = 1
	}
	goto L28
L150:
	;
	{
		m.ExcTag = uint32(v505)
		m.ExcVals[0] = uint64(v506)
		m.ExcPending = 1
	}
	goto L5
L151:
	;
	return
L152:
	;
	{
		m.ExcTag = uint32(v529)
		m.ExcVals[0] = uint64(v530)
		m.ExcPending = 1
	}
	goto L151
L153:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	if v571 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L154:
	;
	if v556&int32(1) != 0 {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	goto L156
L156:
	;
	F__ZN11Json_writer10end_objectEv(m, v544)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	goto L153
L158:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L151
	} else {
		goto L160
	}
L159:
	;
	goto L157
L160:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L161:
	;
	m.G0 = v18 + int32(48)
	return
L162:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 1))))
	if v574&int32(1) != 0 {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	goto L164
L164:
	;
	F__ZN11Json_writer10end_objectEv(m, v571)
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	goto L161
L166:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L151
	} else {
		goto L168
	}
L167:
	;
	goto L165
L168:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z28set_postjoin_aggr_write_funcP13st_join_table(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4)))
	if v10 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(11421)
	return
L2:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 78, 1))))
	if v41 != int32(1) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4)))
	if v13 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 110, 1))))
	if v16 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 644, 4)))
	if v18 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(11418)
	return
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 260, 4)))
	v22 = v18
	v23 = v21
	goto L8
L8:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	if v27&int32(4) != 0 {
		goto L6
	} else {
		goto L10
	}
L9:
	;
	goto L1
L10:
	;
	v33 = v22 - int32(1)
	if v33 != 0 {
		v22 = v33
		v23 = v23 + int32(120)
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(11420)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 110, 1))))
	if v57 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 110, 1))))
	if v44 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 948, 4)))
	if v45 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 784, 4)))
	if v46 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4)))
	if v49 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(11419)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 948, 4))) = l0
	return
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4)))
	v62 = v60 << (uint(int32(2)) % 32)
	if v62 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	return
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 372, 4)))
	base.MemoryCopy(m, v63+v64<<(uint(int32(2))%32), v68, v62)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 4)))
	v72 = int32(2)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v71<<(uint(v72)%32)+v75<<(uint(v72)%32))), 0, 4))) = int32(0)
	goto L20
}
func F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v16) < base.Ui32(v21) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v30 == int32(5) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v16*int32(12))), 8, 4)))
	v28 = v27
	goto L9
L8:
	;
	v28 = int32(0)
	goto L9
L9:
	;
	goto L6
L10:
	;
	v33 = l0 + int32(12)
	goto L12
L11:
	;
	v33 = v29
	goto L12
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 436, 4)))
	v37 = F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m, l1, v33, v28+int32(20), v36, l3)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	v40 = v16 + int32(1)
	if v9 != v40 {
		v16 = v40
		goto L4
	} else {
		goto L15
	}
L15:
	;
	goto L5
}
