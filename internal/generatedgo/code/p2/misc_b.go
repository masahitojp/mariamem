package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_BF_set_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	v5 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	v32 = l0
	v36 = v5
	v37 = v5
	v38 = v5
	for {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = int64(0)
		v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v47
		v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v51
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
		v55 = v47 << (uint(int32(8)) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v55
		if v53 != 0 {
			v59 = v32 + int32(1)
		} else {
			v59 = l0
		}
		v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
		v61 = v55 | v60
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v61
		v63 = int32(8)
		v64 = v51 << (uint(v63) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v64
		v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
		v67 = v64 | v66
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v67
		v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
		v71 = v61 << (uint(v63) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v71
		if v69 != 0 {
			v75 = v59 + int32(1)
		} else {
			v75 = l0
		}
		v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
		v77 = v71 | v76
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v77
		v79 = int32(8)
		v80 = v67 << (uint(v79) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v80
		v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
		v83 = v80 | v82
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v83
		v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
		v87 = v77 << (uint(v79) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v87
		if v85 != 0 {
			v91 = v75 + int32(1)
		} else {
			v91 = l0
		}
		v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
		v93 = v87 | v92
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v93
		v96 = v83 << (uint(int32(8)) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v96
		v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
		v99 = v96 | v98
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v99
		v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
		v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(8)+l3&int32(1)<<(uint(int32(2))%32))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v36)), 0, 4))) = v103
		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(16511116))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v36)), 0, 4))) = v103 ^ v108
		v112 = v93 ^ v99 | v37
		if v101 != 0 {
			v115 = v91 + int32(1)
		} else {
			v115 = l0
		}
		v120 = (v98|(v66|v82))&int32(128) | v38
		v122 = v36 + int32(4)
		if v122 != int32(72) {
			v32 = v115
			v36 = v122
			v37 = v112
			v38 = v120
			continue
		} else {
			break
		}
		break
	}
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v125 ^ (int32(65536)-(v112&int32(65535)|int32(base.Ui32(v112)>>(uint(int32(16))%32))))&(l3<<(uint(int32(15))%32)&(v120<<(uint(int32(9))%32)))
	return
}
func F_Base64_Decode_nonCT(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v599 int32
	_ = v599
	var v609 int32
	_ = v609
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v728 int32
	_ = v728
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v767 int32
	_ = v767
	var v787 int32
	_ = v787
	v5 = int32(0)
	if base.Ui32(l1) < base.Ui32(int32(4)) {
		v728 = v5
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v787
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v767
	v787 = int32(0)
	goto L1
L3:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v752) <= base.Ui32(v746) {
		v767 = v746
		goto L2
	} else {
		goto L185
	}
L4:
	;
	if l2 == int32(0) {
		v767 = v728
		goto L2
	} else {
		goto L184
	}
L5:
	;
	v22 = l1
	v26 = v5
	v31 = v5
	goto L6
L6:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v26)), 0, 1))))
	if v38 != int32(32) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v746 = v713
	goto L3
L8:
	;
	switch v73 - int32(10) {
	case 0, 3:
		goto L17
	default:
		v110 = v68
		v111 = v71
		v112 = v73
		goto L16
	}
L9:
	;
	v68 = v22
	v71 = v26
	v73 = v38
	goto L8
L10:
	;
	goto L11
L11:
	;
	v42 = v22
	v46 = v26
	goto L12
L12:
	;
	v57 = int32(1)
	v58 = v46 + v57
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+(l0+int32(1)))), 0, 1))))
	v62 = v42 - v57
	if base.Ui32(v62) < base.Ui32(int32(2)) {
		v68 = v62
		v71 = v58
		v73 = v60
		goto L8
	} else {
		goto L14
	}
L13:
	;
	v68 = v62
	v71 = v58
	v73 = v60
	goto L8
L14:
	;
	if v60 == int32(32) {
		v42 = v62
		v46 = v58
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	if v112 == int32(32) {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	v85 = int32(1)
	v86 = v71 + v85
	v88 = v68 - v85
	if v88 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v100 != int32(10) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v99 = v86
	v100 = v73
	v101 = v88
	goto L18
L20:
	;
	if v73 != int32(13) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v93 = int32(2)
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v86)), 0, 1))))
	v99 = v71 + v93
	v100 = v96
	v101 = v68 - v93
	goto L18
L22:
	;
	return int32(-154)
L23:
	;
	goto L24
L24:
	;
	if v101 == int32(0) {
		v728 = v31
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v99)), 0, 1))))
	v110 = v101
	v111 = v99
	v112 = v109
	goto L16
L26:
	;
	v166 = v154 & int32(255)
	if v166 == int32(0) {
		v728 = v31
		goto L4
	} else {
		goto L36
	}
L27:
	;
	v126 = v118
	v129 = v111 + int32(1)
	goto L32
L28:
	;
	v118 = v110 - int32(1)
	if v118 == int32(0) {
		v728 = v31
		goto L4
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v111)), 0, 1))))
	v150 = v110
	v153 = v111
	v154 = v124
	goto L26
L31:
	;
	goto L27
L32:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v129)), 0, 1))))
	if v142 != int32(32) {
		v150 = v126
		v153 = v129
		v154 = v142
		goto L26
	} else {
		goto L34
	}
L33:
	;
	v728 = v31
	goto L4
L34:
	;
	v145 = int32(1)
	v148 = v126 - v145
	if v148 != 0 {
		v126 = v148
		v129 = v129 + v145
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v169 = int32(-132)
	v171 = v150 - int32(1)
	if v171 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v174 = int32(1)
	v175 = v153 + v174
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v175)), 0, 1))))
	if v171 == v174 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	switch v216 - int32(10) {
	case 0, 3:
		goto L50
	default:
		v253 = v211
		v254 = v214
		v255 = v216
		goto L49
	}
L39:
	;
	v211 = v171
	v214 = v175
	v216 = v177
	goto L38
L40:
	;
	goto L41
L41:
	;
	if v177 != int32(32) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v211 = v171
	v214 = v175
	v216 = v177
	goto L38
L43:
	;
	goto L44
L44:
	;
	v183 = v171
	v187 = v175
	goto L45
L45:
	;
	v198 = int32(1)
	v199 = v187 + v198
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v187+v198)), 0, 1))))
	v205 = v183 - v198
	if base.Ui32(v205) < base.Ui32(int32(2)) {
		v211 = v205
		v214 = v199
		v216 = v203
		goto L38
	} else {
		goto L47
	}
L46:
	;
	v211 = v205
	v214 = v199
	v216 = v203
	goto L38
L47:
	;
	if v203 == int32(32) {
		v183 = v205
		v187 = v199
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	if v255 == int32(32) {
		goto L61
	} else {
		goto L62
	}
L50:
	;
	v228 = int32(1)
	v229 = v214 + v228
	v231 = v211 - v228
	if v231 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v243 != int32(10) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v242 = v229
	v243 = v216
	v244 = v231
	goto L51
L53:
	;
	if v216 != int32(13) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v236 = int32(2)
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v229)), 0, 1))))
	v242 = v214 + v236
	v243 = v239
	v244 = v211 - v236
	goto L51
L55:
	;
	return int32(-154)
L56:
	;
	goto L57
L57:
	;
	if v244 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v242)), 0, 1))))
	v253 = v244
	v254 = v242
	v255 = v252
	goto L49
L59:
	;
	v309 = v293 - int32(1)
	if v309 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L69
	}
L60:
	;
	v269 = v261
	v272 = v254 + int32(1)
	goto L65
L61:
	;
	v261 = v253 - int32(1)
	if v261 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v254)), 0, 1))))
	v293 = v253
	v296 = v254
	v299 = v267
	goto L59
L64:
	;
	goto L60
L65:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v272)), 0, 1))))
	if v285 != int32(32) {
		v293 = v269
		v296 = v272
		v299 = v285
		goto L59
	} else {
		goto L67
	}
L66:
	;
	v787 = v169
	goto L1
L67:
	;
	v288 = int32(1)
	v291 = v269 - v288
	if v291 != 0 {
		v269 = v291
		v272 = v272 + v288
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v312 = int32(1)
	v313 = v296 + v312
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v313)), 0, 1))))
	if v309 == v312 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	switch v354 - int32(10) {
	case 0, 3:
		goto L82
	default:
		v391 = v349
		v392 = v352
		v393 = v354
		goto L81
	}
L71:
	;
	v349 = v309
	v352 = v313
	v354 = v315
	goto L70
L72:
	;
	goto L73
L73:
	;
	if v315 != int32(32) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v349 = v309
	v352 = v313
	v354 = v315
	goto L70
L75:
	;
	goto L76
L76:
	;
	v321 = v309
	v325 = v313
	goto L77
L77:
	;
	v336 = int32(1)
	v337 = v325 + v336
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v325+v336)), 0, 1))))
	v343 = v321 - v336
	if base.Ui32(v343) < base.Ui32(int32(2)) {
		v349 = v343
		v352 = v337
		v354 = v341
		goto L70
	} else {
		goto L79
	}
L78:
	;
	v349 = v343
	v352 = v337
	v354 = v341
	goto L70
L79:
	;
	if v341 == int32(32) {
		v321 = v343
		v325 = v337
		goto L77
	} else {
		goto L80
	}
L80:
	;
	goto L78
L81:
	;
	if v393 == int32(32) {
		goto L93
	} else {
		goto L94
	}
L82:
	;
	v366 = int32(1)
	v367 = v352 + v366
	v369 = v349 - v366
	if v369 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v381 != int32(10) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v380 = v367
	v381 = v354
	v382 = v369
	goto L83
L85:
	;
	if v354 != int32(13) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v374 = int32(2)
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v367)), 0, 1))))
	v380 = v352 + v374
	v381 = v377
	v382 = v349 - v374
	goto L83
L87:
	;
	return int32(-154)
L88:
	;
	goto L89
L89:
	;
	if v382 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v380)), 0, 1))))
	v391 = v382
	v392 = v380
	v393 = v390
	goto L81
L91:
	;
	v447 = v431 - int32(1)
	if v447 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L101
	}
L92:
	;
	v407 = v399
	v410 = v392 + int32(1)
	goto L97
L93:
	;
	v399 = v391 - int32(1)
	if v399 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v392)), 0, 1))))
	v431 = v391
	v434 = v392
	v438 = v405
	goto L91
L96:
	;
	goto L92
L97:
	;
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v410)), 0, 1))))
	if v423 != int32(32) {
		v431 = v407
		v434 = v410
		v438 = v423
		goto L91
	} else {
		goto L99
	}
L98:
	;
	v787 = v169
	goto L1
L99:
	;
	v426 = int32(1)
	v429 = v407 - v426
	if v429 != 0 {
		v407 = v429
		v410 = v410 + v426
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v450 = int32(1)
	v451 = v434 + v450
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v451)), 0, 1))))
	if v447 == v450 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	switch v492 - int32(10) {
	case 0, 3:
		goto L114
	default:
		v529 = v487
		v530 = v490
		v531 = v492
		goto L113
	}
L103:
	;
	v487 = v447
	v490 = v451
	v492 = v453
	goto L102
L104:
	;
	goto L105
L105:
	;
	if v453 != int32(32) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v487 = v447
	v490 = v451
	v492 = v453
	goto L102
L107:
	;
	goto L108
L108:
	;
	v459 = v447
	v463 = v451
	goto L109
L109:
	;
	v474 = int32(1)
	v475 = v463 + v474
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v463+v474)), 0, 1))))
	v481 = v459 - v474
	if base.Ui32(v481) < base.Ui32(int32(2)) {
		v487 = v481
		v490 = v475
		v492 = v479
		goto L102
	} else {
		goto L111
	}
L110:
	;
	v487 = v481
	v490 = v475
	v492 = v479
	goto L102
L111:
	;
	if v479 == int32(32) {
		v459 = v481
		v463 = v475
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	if v531 == int32(32) {
		goto L125
	} else {
		goto L126
	}
L114:
	;
	v504 = int32(1)
	v505 = v490 + v504
	v507 = v487 - v504
	if v507 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v519 != int32(10) {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	v518 = v505
	v519 = v492
	v520 = v507
	goto L115
L117:
	;
	if v492 != int32(13) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v512 = int32(2)
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v505)), 0, 1))))
	v518 = v490 + v512
	v519 = v515
	v520 = v487 - v512
	goto L115
L119:
	;
	return int32(-154)
L120:
	;
	goto L121
L121:
	;
	if v520 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L122
	}
L122:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v518)), 0, 1))))
	v529 = v520
	v530 = v518
	v531 = v528
	goto L113
L123:
	;
	v585 = v438 & int32(255)
	v587 = base.B2i32(v585 != int32(61))
	if v585 != int32(61) {
		goto L133
	} else {
		goto L134
	}
L124:
	;
	v545 = v537
	v548 = v530 + int32(1)
	goto L129
L125:
	;
	v537 = v529 - int32(1)
	if v537 == int32(0) {
		v787 = v169
		goto L1
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v530)), 0, 1))))
	v569 = v529
	v572 = v530
	v573 = v543
	goto L123
L128:
	;
	goto L124
L129:
	;
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v548)), 0, 1))))
	if v561 != int32(32) {
		v569 = v545
		v572 = v548
		v573 = v561
		goto L123
	} else {
		goto L131
	}
L130:
	;
	v787 = v169
	goto L1
L131:
	;
	v564 = int32(1)
	v567 = v545 - v564
	if v567 != 0 {
		v545 = v567
		v548 = v548 + v564
		goto L129
	} else {
		goto L132
	}
L132:
	;
	goto L130
L133:
	;
	if base.Ui32(v166) < base.Ui32(int32(43)) {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	if v573&int32(255) == int32(61) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	return int32(-154)
L136:
	;
	return int32(-154)
L137:
	;
	goto L138
L138:
	;
	v599 = v299 & int32(255)
	if base.Ui32(v599) < base.Ui32(int32(43)) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	return int32(-154)
L140:
	;
	goto L141
L141:
	;
	if base.Ui32(v585) < base.Ui32(int32(43)) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	return int32(-154)
L143:
	;
	goto L144
L144:
	;
	v609 = v573 & int32(255)
	if base.Ui32(v609) < base.Ui32(int32(43)) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	return int32(-154)
L146:
	;
	goto L147
L147:
	;
	if base.Ui32(int32(122)) < base.Ui32(v166) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	return int32(-154)
L149:
	;
	goto L150
L150:
	;
	if base.Ui32(int32(122)) < base.Ui32(v599) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	return int32(-154)
L152:
	;
	goto L153
L153:
	;
	if base.Ui32(int32(122)) < base.Ui32(v585) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	return int32(-154)
L155:
	;
	goto L156
L156:
	;
	if base.Ui32(int32(122)) < base.Ui32(v609) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	return int32(-154)
L158:
	;
	goto L159
L159:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v632 = v31 + int32(1)
	if base.Ui32(v630) < base.Ui32(v632+v587+base.B2i32(v609 != int32(61))) {
		v787 = v169
		goto L1
	} else {
		goto L160
	}
L160:
	;
	v638 = int32(15941152)
	v640 = int32(43)
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638+v599-v640)), 0, 1))))
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v638-v640)), 0, 1))))
	v647 = int32(0)
	v650 = base.B2i32(v585 == int32(61))
	if v650 == v647 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585+int32(15941109))), 0, 1))))
	v656 = v655
	goto L163
L162:
	;
	v656 = v647
	goto L163
L163:
	;
	v658 = base.B2i32(v609 == int32(61))
	if v658 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(15941109))), 0, 1))))
	v664 = v663
	goto L166
L165:
	;
	v664 = v647
	goto L166
L166:
	;
	v665 = int32(255)
	if v646&v665 == v665 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	return int32(-154)
L168:
	;
	goto L169
L169:
	;
	v671 = int32(255)
	if v642&v671 == v671 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	return int32(-154)
L171:
	;
	goto L172
L172:
	;
	if v656 == int32(255) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	return int32(-154)
L174:
	;
	goto L175
L175:
	;
	if v664 == int32(255) {
		v787 = int32(-154)
		goto L1
	} else {
		goto L176
	}
L176:
	;
	v691 = v646<<(uint(int32(2))%32) | int32(base.Ui32(v642&int32(240))>>(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v31)), 0, 1))) = uint8(v691)
	if v650 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v698 = int32(2)
	v700 = v642<<(uint(int32(4))%32) | int32(base.Ui32(v656)>>(uint(v698)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v632)), 0, 1))) = uint8(v700)
	v704 = v31 + v698
	goto L179
L178:
	;
	v704 = v632
	goto L179
L179:
	;
	if v609 == int32(61) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v746 = v704
	goto L3
L181:
	;
	goto L182
L182:
	;
	v705 = int32(1)
	v710 = v664 | v656<<(uint(int32(6))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v704)), 0, 1))) = uint8(v710)
	v713 = v704 + v705
	v715 = v569 - v705
	if base.Ui32(int32(3)) < base.Ui32(v715) {
		v22 = v715
		v26 = v572 + v705
		v31 = v713
		goto L6
	} else {
		goto L183
	}
L183:
	;
	goto L7
L184:
	;
	v746 = v728
	goto L3
L185:
	;
	v755 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v746)), 0, 1))) = uint8(v755)
	v767 = v746
	goto L2
}
func F_Base64_Encode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v204 int32
	_ = v204
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v360 int32
	_ = v360
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v428 int32
	_ = v428
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v654 int32
	_ = v654
	var v664 int32
	_ = v664
	var v692 int32
	_ = v692
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v817 int32
	_ = v817
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v856 int32
	_ = v856
	var v881 int32
	_ = v881
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v905 int32
	_ = v905
	var v912 int32
	_ = v912
	var v944 int32
	_ = v944
	var v971 int32
	_ = v971
	v5 = int32(0)
	v22 = int32(2)
	v25 = base.I32_div_u_s(l1+v22, int32(3))
	v27 = v25 << (uint(v22) % 32)
	v31 = int32(base.Ui32(v27+int32(60)) >> (uint(int32(6)) % 32))
	switch int32(-1) {
	case 0:
		goto L4
	case 1:
		goto L3
	default:
		v37 = v31
		goto L2
	}
L1:
	;
	return v971
L2:
	;
	v38 = int32(-173)
	if l3 == int32(0) {
		v944 = v38
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v37 = int32(0)
	goto L2
L4:
	;
	v37 = v31 * int32(3)
	goto L2
L5:
	;
	v971 = v944
	goto L1
L6:
	;
	v41 = v37 + v27
	if l2 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v42) < base.Ui32(v41) {
		v944 = v38
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v44 = int32(0)
	if base.Ui32(l1) < base.Ui32(int32(3)) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L9
L11:
	;
	v944 = v912
	goto L5
L12:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v881) < base.Ui32(v897) {
		goto L271
	} else {
		goto L272
	}
L13:
	;
	if v459 == int32(0) {
		v817 = v456
		goto L135
	} else {
		goto L136
	}
L14:
	;
	v456 = v44
	v459 = l1
	v472 = int32(0)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v53 = v44
	v54 = l0
	v62 = v5
	v68 = v5
	goto L17
L17:
	;
	v69 = int32(2)
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v69)), 0, 1))))
	v72 = int32(1)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v72)), 0, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v75)>>(uint(v69)%32))+int32(15941232))), 0, 1))))
	goto L19
L18:
	;
	v456 = v439
	v459 = v446
	v472 = int32(0) - v445
	goto L13
L19:
	;
	v106 = int32(-132)
	if l2 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v107) < base.Ui32(v53+v72) {
		v881 = v53
		v891 = v106
		v893 = v5
		goto L12
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L30
L28:
	;
	goto L27
L29:
	;
	v154 = int32(4)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(v154)%32)&int32(48)|int32(base.Ui32(v74&int32(240))>>(uint(v154)%32))+int32(15941232))), 0, 1))))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L43
L30:
	;
	v111 = v53 + int32(1)
	if l2 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v53)), 0, 1))) = uint8(v80)
	goto L29
L43:
	;
	if l2 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	goto L53
L50:
	;
	if base.Ui32(v53+int32(2)) <= base.Ui32(v167) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v881 = v111
	v891 = v106
	v893 = v5
	goto L12
L52:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(2))%32)&int32(60)|int32(base.Ui32(v71)>>(uint(int32(6))%32))+int32(15941232))), 0, 1))))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L66
L53:
	;
	v204 = v53 + int32(2)
	if l2 == int32(0) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v111)), 0, 1))) = uint8(v165)
	goto L52
L66:
	;
	if base.Ui32(v251) < base.Ui32(v53+int32(3)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v279 = l2
	goto L74
L73:
	;
	v279 = int32(0)
	goto L74
L74:
	;
	if v279 != 0 {
		v881 = v204
		v891 = v106
		v893 = v5
		goto L12
	} else {
		goto L75
	}
L75:
	;
	goto L77
L76:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71&int32(63)+int32(15941232))), 0, 1))))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L90
L77:
	;
	v283 = v53 + int32(3)
	if l2 == int32(0) {
		goto L76
	} else {
		goto L80
	}
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v204)), 0, 1))) = uint8(v250)
	goto L76
L90:
	;
	if l2 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	goto L100
L97:
	;
	if base.Ui32(v53+int32(4)) <= base.Ui32(v330) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v881 = v283
	v891 = v106
	v893 = v5
	goto L12
L99:
	;
	goto L115
L100:
	;
	v360 = v53 + int32(4)
	if l2 == int32(0) {
		goto L99
	} else {
		goto L103
	}
L103:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v283)), 0, 1))) = uint8(v329)
	goto L99
L113:
	;
	v442 = int32(3)
	v445 = v62 - v442
	v446 = l1 + v445
	if base.Ui32(int32(2)) < base.Ui32(v446) {
		v53 = v439
		v54 = v54 + v442
		v62 = v445
		v68 = v406
		goto L17
	} else {
		goto L134
	}
L115:
	;
	goto L116
L116:
	;
	v406 = v68 + int32(1)
	if v406&int32(15) != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v439 = v360
	goto L113
L118:
	;
	goto L119
L119:
	;
	if l1+v62 == int32(3) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v439 = v360
	goto L113
L121:
	;
	goto L122
L122:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L125
L124:
	;
	if l2 == int32(0) {
		v439 = v416
		goto L113
	} else {
		goto L132
	}
L125:
	;
	v416 = v53 + int32(5)
	if l2 == int32(0) {
		goto L124
	} else {
		goto L128
	}
L128:
	;
	if base.Ui32(v416) <= base.Ui32(v412) {
		goto L124
	} else {
		goto L129
	}
L129:
	;
	v881 = v360
	v891 = v106
	v893 = v5
	goto L12
L132:
	;
	v428 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v360)), 0, 1))) = uint8(v428)
	v439 = v416
	goto L113
L134:
	;
	goto L18
L135:
	;
	goto L251
L136:
	;
	v475 = l0 + v472
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))))
	if v459 == int32(2) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(1))), 0, 1))))
	v483 = v482
	goto L139
L138:
	;
	v483 = int32(0)
	goto L139
L139:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(int32(2))%32))+int32(15941232))), 0, 1))))
	goto L140
L140:
	;
	v514 = int32(-132)
	if l2 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v515) < base.Ui32(v456+int32(1)) {
		v881 = v456
		v891 = v514
		v893 = v5
		goto L12
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	goto L151
L149:
	;
	goto L148
L150:
	;
	v566 = int32(4)
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v483)>>(uint(v566)%32))+int32(15941232)+v476<<(uint(v566)%32)&int32(48))), 0, 1))))
	goto L165
L151:
	;
	v519 = v456 + int32(1)
	if l2 == int32(0) {
		goto L150
	} else {
		goto L154
	}
L154:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v456)), 0, 1))) = uint8(v488)
	goto L150
L165:
	;
	if l2 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	goto L175
L172:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v456+int32(2)) <= base.Ui32(v603) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v881 = v519
	v891 = v514
	v893 = v5
	goto L12
L174:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v459 == int32(2) {
		goto L193
	} else {
		goto L194
	}
L175:
	;
	v607 = v456 + int32(2)
	if l2 == int32(0) {
		goto L174
	} else {
		goto L178
	}
L178:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v519)), 0, 1))) = uint8(v575)
	goto L174
L191:
	;
	if l2 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L192:
	;
	goto L235
L193:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483<<(uint(int32(2))%32)&int32(60)+int32(15941232))), 0, 1))))
	goto L196
L194:
	;
	goto L195
L195:
	;
	goto L221
L196:
	;
	if base.Ui32(v654) < base.Ui32(v456+int32(3)) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v692 = l2
	goto L204
L203:
	;
	v692 = int32(0)
	goto L204
L204:
	;
	if v692 != 0 {
		v881 = v607
		v891 = v514
		v893 = v5
		goto L12
	} else {
		goto L205
	}
L205:
	;
	goto L206
L206:
	;
	if l2 == int32(0) {
		goto L192
	} else {
		goto L209
	}
L209:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v607)), 0, 1))) = uint8(v664)
	goto L192
L220:
	;
	v817 = v456 + int32(4)
	goto L135
L221:
	;
	v743 = v456 + int32(3)
	if base.Ui32(v654) < base.Ui32(v743) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v745 = l2
	goto L226
L225:
	;
	v745 = int32(0)
	goto L226
L226:
	;
	if v745 != 0 {
		v881 = v607
		v891 = v514
		v893 = v5
		goto L12
	} else {
		goto L227
	}
L227:
	;
	if l2 == int32(0) {
		goto L220
	} else {
		goto L228
	}
L228:
	;
	v749 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v607)), 0, 1))) = uint8(v749)
	v777 = v743
	v783 = int32(1)
	goto L191
L235:
	;
	goto L236
L236:
	;
	v777 = v456 + int32(3)
	v783 = int32(1)
	goto L191
L237:
	;
	goto L240
L238:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v783+v777) <= base.Ui32(v786) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	v881 = v777
	v891 = v514
	v893 = v5
	goto L12
L240:
	;
	v792 = v777 + int32(1)
	if l2 == int32(0) {
		v817 = v792
		goto L135
	} else {
		goto L243
	}
L243:
	;
	v796 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v777)), 0, 1))) = uint8(v796)
	v817 = v792
	goto L135
L245:
	;
	v881 = v817
	v891 = int32(-132)
	v893 = v5
	goto L12
L246:
	;
	v881 = v833
	v891 = int32(0)
	v893 = int32(1)
	goto L12
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v833
	v912 = int32(-202)
	goto L11
L248:
	;
	if v833 == v41 {
		goto L247
	} else {
		goto L270
	}
L250:
	;
	if l2 == int32(0) {
		goto L248
	} else {
		goto L265
	}
L251:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L254
L254:
	;
	v833 = v817 + int32(1)
	if l2 == int32(0) {
		goto L250
	} else {
		goto L257
	}
L257:
	;
	if base.Ui32(v833) <= base.Ui32(v829) {
		goto L250
	} else {
		goto L258
	}
L258:
	;
	goto L245
L265:
	;
	v856 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v817)), 0, 1))) = uint8(v856)
	if v833 == v41 {
		goto L246
	} else {
		goto L266
	}
L266:
	;
	v971 = int32(-154)
	goto L1
L270:
	;
	v971 = int32(-154)
	goto L1
L271:
	;
	v899 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v881)), 0, 1))) = uint8(v899)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v881
	if v893 != 0 {
		v912 = v899
		goto L11
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v881
	v905 = int32(0)
	if v893 == v905 {
		v944 = v891
		goto L5
	} else {
		goto L275
	}
L274:
	;
	v944 = v891
	goto L5
L275:
	;
	v912 = v905
	goto L11
}
func F_BufferLoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v94 int32
	_ = v94
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v128, v128__h uint64
	_, _ = v128, v128__h
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int64
	_ = v166
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v252, v252__h uint64
	_, _ = v252, v252__h
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int64
	_ = v269
	var v271 int32
	_ = v271
	var v272 int64
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int64
	_ = v283
	var v284 int64
	_ = v284
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int64
	_ = v309
	var v310 int64
	_ = v310
	var v313 int64
	_ = v313
	var v314 int64
	_ = v314
	var v320 int32
	_ = v320
	var v329 int32
	_ = v329
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v379 int32
	_ = v379
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v469 int32
	_ = v469
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v543 int32
	_ = v543
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v566 int32
	_ = v566
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v589 int32
	_ = v589
	var v596 int32
	_ = v596
	v6 = int32(0)
	v9, v9__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(368)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 4))) = v6
	v18 = int32(-173)
	if l0 == v6 {
		v596 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(368)
	return v596
L2:
	;
	if l1 == int32(0) {
		v596 = v18
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v596 = v18
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	F_FreeDer(m, v14+int32(236))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L9
	} else {
		goto L150
	}
L6:
	;
	v31 = int32(0)
	v34 = F_PemToDer(m, l1, l2, int32(5), v14+int32(236), v31, v31, v31)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v41 = l1
	v42 = l2
	goto L8
L8:
	;
	v45 = F_wolfSSL_Malloc(m, int32(308))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L9
	} else {
		goto L13
	}
L9:
	;
	return int32(0)
L10:
	;
	if v34 != 0 {
		v581 = int32(-1)
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = v40
	v42 = v39
	goto L8
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v45
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	base.MemoryFill(m, v14, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v65
	goto L23
L13:
	;
	if v45 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v47 = int32(0)
	base.MemoryFill(m, v45, v47, int32(308))
	v55 = F_pthread_mutex_init(m, v45+int32(16), v47)
	mBase = m.M
	if v55 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v581 = int32(-125)
	goto L5
L17:
	;
	if v56 == int32(0) {
		goto L12
	} else {
		goto L21
	}
L18:
	;
	v56 = int32(-106)
	goto L20
L19:
	;
	v56 = v47
	goto L20
L20:
	;
	goto L17
L21:
	;
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L9
	} else {
		goto L22
	}
L22:
	;
	goto L16
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 248, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v73 = F_ParseCRL(m, v71, v14, v41, v42, l4, v72)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L9
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	F_FreeDecodedCRL(m, v14)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L9
	} else {
		goto L149
	}
L25:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 85, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 97, 4))) = v86
	v94 = int32(117)
	v98 = int32(101)
	base.Simd_p_fx356(m, v14, v85)
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 141, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 133, 8))) = v100
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 149, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 141, 8))) = v102
	v106 = int32(149)
	base.Simd_p_fx357(m, v14, v85)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 173, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 165, 1))) = uint8(v108)
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 174, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 166, 1))) = uint8(v110)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 256, 4))) = v112
	v114 = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 200, 4))) = v114
	base.Simd_p_fx358(m, v85)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 240, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 204, 4))) = v108
	base.Simd_p_fx359(m, v85)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 244, 4))) = v110
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 184, 4)))
	v143 = F_wolfSSL_d2i_X509_NAME(m, v85+int32(8), v14+int32(180), v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L9
	} else {
		goto L30
	}
L26:
	;
	if v73 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if base.B2i32(l4 == int32(0))&base.B2i32(v73 == int32(-190)) != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_CRL_Entry_free(m, v82)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L9
	} else {
		goto L29
	}
L29:
	;
	v566 = v73
	goto L24
L30:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	if v145 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_CRL_Entry_free(m, v557)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L9
	} else {
		goto L148
	}
L32:
	;
	v261 = l0 + int32(12)
	v264 = F___pthread_mutex_lock(m, v261)
	mBase = m.M
	goto L72
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8))) = int64(0)
	goto L32
L34:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 264, 4)))
	if v230 != 0 {
		goto L64
	} else {
		goto L65
	}
L35:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 276, 4)))
	if v222 == int32(0) {
		goto L34
	} else {
		goto L63
	}
L36:
	;
	v552 = int32(-1)
	goto L31
L37:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 248, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 252, 4))) = v152
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 1))))
	v156 = v154 & int32(2)
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 304, 1))))
	v160 = v156 | v157&int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 304, 1))) = uint8(v160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = int32(0)
	if v156 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 80, 1))) = uint8(v164)
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 72, 8))) = v166
	base.Simd_p_fx360(m, v14, v85)
	goto L40
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 260, 4))) = base.B2i32(v73 != int32(-190))
	if v73 != int32(-190) {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 268, 8))) = v179
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v183 = v181 - v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 264, 4))) = v183
	v185 = F_wolfSSL_Malloc(m, v183)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L9
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v185
	if v185 == int32(0) {
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 268, 4)))
	v191 = F_wolfSSL_Malloc(m, v190)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v191
	if v191 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v196 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 276, 4))) = v201
	if v201 == int32(0) {
		goto L34
	} else {
		goto L52
	}
L48:
	;
	F_wolfSSL_Free(m, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L9
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
	goto L36
L51:
	;
	goto L50
L52:
	;
	v205 = F_wolfSSL_Malloc(m, v201)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L9
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 280, 4))) = v205
	if v205 != 0 {
		goto L35
	} else {
		goto L54
	}
L54:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v208 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	F_wolfSSL_Free(m, v208)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L9
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v213 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L57
L59:
	;
	F_wolfSSL_Free(m, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L9
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = int32(0)
	goto L36
L62:
	;
	goto L61
L63:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	base.MemoryCopy(m, v205, v41+v225, v222)
	goto L34
L64:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	base.MemoryCopy(m, v231, v41+v232, v230)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 268, 4)))
	if v235 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	base.MemoryCopy(m, v236, v237, v235)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 1))))
	v241 = v239 & int32(1)
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 304, 1))))
	v245 = v241 | v242&int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 304, 1))) = uint8(v245)
	if v241 == int32(0) {
		goto L32
	} else {
		goto L70
	}
L70:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 300, 4))) = v249
	base.Simd_p_fx361(m, v14, v85)
	goto L32
L71:
	;
	if v264 != 0 {
		v552 = int32(-106)
		goto L31
	} else {
		goto L75
	}
L72:
	;
	goto L74
L74:
	;
	goto L71
L75:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v266 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v543 = F___pthread_mutex_unlock(m, v261)
	mBase = m.M
	goto L145
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v85
	goto L76
L78:
	;
	v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 81, 8)))
	v271 = v85 + int32(81)
	v272 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
	v274 = int32(97)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v274)), 0, 4)))
	v278 = v85 + v274
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 89, 8)))
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 8)))
	if v269^v272|base.I64_extend_i32_u(v276^v279)|(v283^v284) == int64(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v330, v330__h = 0x0, 0x0
	v331 = int32(304)
	base.Simd_p_v128_store(m, v14, v331, v330, v330__h)
	base.Simd_p_v128_store(m, v14, int32(320), v9, v9__h)
	base.Simd_p_v128_store(m, v14, int32(336), v9, v9__h)
	v337 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 4))) = v337
	base.Simd_p_v128_store(m, v14, int32(240), v9, v9__h)
	base.Simd_p_v128_store(m, v14, int32(256), v9, v9__h)
	base.Simd_p_v128_store(m, v14, int32(272), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 288, 4))) = v337
	v347 = int32(-110)
	v349 = v14 + v331
	v350 = int32(11)
	if v349 == v337 {
		v367 = int32(-98)
		goto L90
	} else {
		goto L91
	}
L80:
	;
	v320 = v266
	v329 = v6
	goto L79
L81:
	;
	goto L82
L82:
	;
	v295 = v266
	goto L83
L83:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
	if v300 == int32(0) {
		goto L77
	} else {
		goto L85
	}
L84:
	;
	v320 = v300
	v329 = v295
	goto L79
L85:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(97))), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 81, 8)))
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 89, 8)))
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 8)))
	if base.I64_extend_i32_u(v305^v306)|(v309^v310)|(v313^v314) != int64(0) {
		v295 = v300
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = v509
	if v329 != 0 {
		goto L139
	} else {
		goto L140
	}
L88:
	;
	v507 = F___pthread_mutex_unlock(m, v261)
	mBase = m.M
	goto L136
L89:
	;
	if v367 != 0 {
		v504 = v347
		goto L88
	} else {
		goto L93
	}
L90:
	;
	goto L89
L91:
	;
	goto L92
L92:
	;
	v359 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))) = uint16(v359)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4))) = v359
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 4, 1))) = uint8(v359)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 2, 2))) = uint16(v350)
	v367 = v359
	goto L90
L93:
	;
	v369 = v14 + int32(240)
	v370 = int32(11)
	if v369 == int32(0) {
		v387 = int32(-98)
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v387 != 0 {
		v504 = v347
		goto L88
	} else {
		goto L98
	}
L95:
	;
	goto L94
L96:
	;
	goto L97
L97:
	;
	v379 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 2))) = uint16(v379)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 8, 4))) = v379
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 1))) = uint8(v379)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 2, 2))) = uint16(v370)
	v387 = v379
	goto L95
L98:
	;
	v388 = int32(-173)
	v394 = F_sp_read_radix(m, v14+int32(304), v85+int32(40), int32(16))
	mBase = m.M
	if v394 != 0 {
		v504 = v388
		goto L88
	} else {
		goto L99
	}
L99:
	;
	v400 = F_sp_read_radix(m, v14+int32(240), v320+int32(40), int32(16))
	mBase = m.M
	if v400 != 0 {
		v504 = v388
		goto L88
	} else {
		goto L100
	}
L100:
	;
	v402 = v14 + int32(304)
	v404 = v14 + int32(240)
	if v402 == v404 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v493 = int32(1)
	if base.Ui32(v492+v493) <= base.Ui32(v493) {
		goto L127
	} else {
		goto L128
	}
L102:
	;
	v492 = int32(0)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v412 = int32(-1)
	if v402 == int32(0) {
		v481 = v412
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v492 = v481
	goto L101
L106:
	;
	if v404 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v492 = int32(1)
	goto L101
L108:
	;
	goto L109
L109:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 1))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 1))))
	if base.Ui32(v419) < base.Ui32(v418) {
		v481 = v412
		goto L105
	} else {
		goto L110
	}
L110:
	;
	v421 = int32(1)
	if base.Ui32(v418) < base.Ui32(v419) {
		v481 = v421
		goto L105
	} else {
		goto L111
	}
L111:
	;
	v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 2))))
	v424 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 2))))
	if base.Ui32(v424) < base.Ui32(v423) {
		v469 = v421
		goto L112
	} else {
		goto L113
	}
L112:
	;
	if v418 == int32(1) {
		goto L124
	} else {
		goto L125
	}
L113:
	;
	if base.Ui32(v423) < base.Ui32(v424) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v469 = int32(-1)
	goto L112
L115:
	;
	v427 = int32(0)
	if v423 == v427 {
		v469 = v427
		goto L112
	} else {
		goto L116
	}
L116:
	;
	v435 = v423<<(uint(int32(2))%32) + int32(4)
	v438 = v402 + v435
	v439 = v404 + v435
	v444 = v423 + int32(1)
	goto L117
L117:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	if base.Ui32(v446) < base.Ui32(v445) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v469 = v427
	goto L112
L119:
	;
	v469 = int32(1)
	goto L112
L120:
	;
	goto L121
L121:
	;
	if base.Ui32(v445) < base.Ui32(v446) {
		goto L114
	} else {
		goto L122
	}
L122:
	;
	v450 = int32(4)
	v455 = v444 - int32(1)
	if int32(2) <= v455 {
		v438 = v438 - v450
		v439 = v439 - v450
		v444 = v455
		goto L117
	} else {
		goto L123
	}
L123:
	;
	goto L118
L124:
	;
	v477 = int32(0) - v469
	goto L126
L125:
	;
	v477 = v469
	goto L126
L126:
	;
	v481 = v477
	goto L105
L127:
	;
	v499 = F___pthread_mutex_unlock(m, v261)
	mBase = m.M
	goto L131
L128:
	;
	goto L129
L129:
	;
	if int32(0) <= v492 {
		goto L87
	} else {
		goto L134
	}
L130:
	;
	v552 = int32(-334)
	goto L31
L131:
	;
	goto L133
L133:
	;
	goto L130
L134:
	;
	v504 = v492
	goto L88
L135:
	;
	v552 = v504
	goto L31
L136:
	;
	goto L138
L138:
	;
	goto L135
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 4))) = v85
	F_CRL_Entry_free(m, v320)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L9
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v85
	F_CRL_Entry_free(m, v320)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L9
	} else {
		goto L143
	}
L142:
	;
	goto L76
L143:
	;
	goto L76
L144:
	;
	v566 = int32(1)
	goto L24
L145:
	;
	goto L147
L147:
	;
	goto L144
L148:
	;
	v566 = v552
	goto L24
L149:
	;
	v581 = v566
	goto L5
L150:
	;
	v596 = v581
	goto L1
}
func F_BuildFinished(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v192 int32
	_ = v192
	var v193, v193__h uint64
	_, _ = v193, v193__h
	var v196 int32
	_ = v196
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v200 int32
	_ = v200
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v317 int32
	_ = v317
	var v318, v318__h uint64
	_, _ = v318, v318__h
	var v321 int32
	_ = v321
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v325 int32
	_ = v325
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v440 int32
	_ = v440
	var v441, v441__h uint64
	_, _ = v441, v441__h
	var v444 int32
	_ = v444
	var v445, v445__h uint64
	_, _ = v445, v445__h
	var v448 int32
	_ = v448
	var v449, v449__h uint64
	_, _ = v449, v449__h
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v546, v546__h uint64
	_, _ = v546, v546__h
	var v547 int32
	_ = v547
	var v553, v553__h uint64
	_, _ = v553, v553__h
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565, v565__h uint64
	_, _ = v565, v565__h
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v654 int32
	_ = v654
	var v655, v655__h uint64
	_, _ = v655, v655__h
	var v658 int32
	_ = v658
	var v659, v659__h uint64
	_, _ = v659, v659__h
	var v662 int32
	_ = v662
	var v663, v663__h uint64
	_, _ = v663, v663__h
	var v666 int32
	_ = v666
	var v667, v667__h uint64
	_, _ = v667, v667__h
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v778, v778__h uint64
	_, _ = v778, v778__h
	var v781 int32
	_ = v781
	var v782, v782__h uint64
	_, _ = v782, v782__h
	var v785 int32
	_ = v785
	var v786, v786__h uint64
	_, _ = v786, v786__h
	var v789 int32
	_ = v789
	var v790, v790__h uint64
	_, _ = v790, v790__h
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v819 int32
	_ = v819
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v902, v902__h uint64
	_, _ = v902, v902__h
	var v905 int32
	_ = v905
	var v906, v906__h uint64
	_, _ = v906, v906__h
	var v909 int32
	_ = v909
	var v910, v910__h uint64
	_, _ = v910, v910__h
	var v913 int32
	_ = v913
	var v914, v914__h uint64
	_, _ = v914, v914__h
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v943 int32
	_ = v943
	var v951 int32
	_ = v951
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v973 int32
	_ = v973
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v999 int32
	_ = v999
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1009, v1009__h uint64
	_, _ = v1009, v1009__h
	var v1010 int32
	_ = v1010
	var v1016, v1016__h uint64
	_, _ = v1016, v1016__h
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1059, v1059__h uint64
	_, _ = v1059, v1059__h
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1075 int32
	_ = v1075
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(144)
	m.G0 = v9
	if l0 == v4 {
		v1084 = int32(-173)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if v14&int32(524288) != 0 {
			v19, v19__h = 0x0, 0x0
			v20 = m.G0
			v22 = v20 + int32(-64)
			m.G0 = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = int32(48)
			base.Simd_p_v128_store(m, v22, int32(32), v19, v19__h)
			base.Simd_p_v128_store(m, v22, int32(16), v19, v19__h)
			base.Simd_p_v128_store(m, v22, int32(0), v19, v19__h)
			v35 = F_BuildTlsHandshakeHash(m, l0, v22, v20+int32(-4))
			mBase = m.M
			if v35 != 0 {
				v87 = v35
			} else {
				v41 = F_strncmp(m, l2, int32(15919504), int32(4))
				mBase = m.M
				if v41 == int32(0) {
					v53 = int32(15919520)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4)))
					v61 = F_IsAtLeastTLSv1_2(m, l0)
					mBase = m.M
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
					v65 = F_wc_PRF_TLS(m, l1, int32(12), v55+int32(165), int32(48), v53, int32(15), v22, v60, v61, v62, v63, v64)
					mBase = m.M
					v66 = base.AtomicFence(m)
					if base.Ui32(int32(4)) <= base.Ui32(v60) {
						v70 = v60 & int32(-4)
						if v70 != 0 {
							base.MemoryFill(m, v22, int32(0), v70)
						} else {
						}
						v76 = v70 + v22
						v77 = v60 & int32(3)
					} else {
						v76 = v22
						v77 = v60
					}
					if v77 == int32(0) {
					} else {
						if v77 == int32(0) {
						} else {
							base.MemoryFill(m, v76, int32(0), v77)
						}
					}
					v84 = base.AtomicFence(m)
					v87 = v65
				} else {
					v48 = F_strncmp(m, l2, int32(15919536), int32(4))
					mBase = m.M
					if v48 != 0 {
						v87 = int32(-173)
					} else {
						v53 = int32(15919552)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4)))
						v61 = F_IsAtLeastTLSv1_2(m, l0)
						mBase = m.M
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
						v65 = F_wc_PRF_TLS(m, l1, int32(12), v55+int32(165), int32(48), v53, int32(15), v22, v60, v61, v62, v63, v64)
						mBase = m.M
						v66 = base.AtomicFence(m)
						if base.Ui32(int32(4)) <= base.Ui32(v60) {
							v70 = v60 & int32(-4)
							if v70 != 0 {
								base.MemoryFill(m, v22, int32(0), v70)
							} else {
							}
							v76 = v70 + v22
							v77 = v60 & int32(3)
						} else {
							v76 = v22
							v77 = v60
						}
						if v77 == int32(0) {
						} else {
							if v77 == int32(0) {
							} else {
								base.MemoryFill(m, v76, int32(0), v77)
							}
						}
						v84 = base.AtomicFence(m)
						v87 = v65
					}
				}
			}
			m.G0 = v22 - int32(-64)
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v92 = v87
			v93 = v91
		} else {
			v92 = v4
			v93 = v14
		}
		if v93&int32(524288) != 0 {
			v1084 = v92
		} else {
			v96 = int32(0)
			base.MemoryFill(m, v9, v96, int32(96))
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v101 = v99 + int32(460)
			v103 = int32(-173)
			if v101 == v96 {
				v111 = v103
			} else {
				if v9 == int32(0) {
					v111 = v103
				} else {
					base.MemoryCopy(m, v9, v101, int32(96))
					v111 = int32(0)
				}
			}
			if v111 != 0 {
				v1084 = v111
			} else {
				v112 = int32(4)
				v118 = m.G0
				v120 = v118 - int32(16)
				m.G0 = v120
				v122 = int32(-173)
				if v9 == int32(0) {
					v230 = v122
				} else {
					if l2 == int32(0) {
						v230 = v122
					} else {
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
						if base.Ui32(int32(63)) < base.Ui32(v130) {
							v230 = int32(-132)
						} else {
							v133 = int32(0)
							if l2|v112 == v133 {
								v230 = v133
							} else {
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v138 = v137 + v112
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v138
								if base.Ui32(v138) < base.Ui32(v137) {
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v141 + int32(1)
								} else {
								}
								v146 = v9 + int32(12)
								if v130 == int32(0) {
									v174 = l2
									v175 = v112
								} else {
									v152 = int32(64) - v130
									if base.Ui32(v152) <= base.Ui32(v112) {
										v154 = int32(-1)
									} else {
										v154 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4))) = v154
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
									v162 = v156&v152 | v112&(v158^int32(-1))
									if v162 != 0 {
										base.MemoryCopy(m, v146+v130, l2, v162)
									} else {
									}
									v165 = v162 + v130
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v165
									v167 = v112 - v162
									v168 = l2 + v162
									if v165 != int32(64) {
										v174 = v168
										v175 = v167
									} else {
										F_Transform_1(m, v9, v146)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
										v174 = v168
										v175 = v167
									}
								}
								if base.Ui32(int32(64)) <= base.Ui32(v175) {
									v181 = v174
									v182 = v175
									for {
										v188 = int32(48)
										v192 = int32(32)
										v196 = int32(16)
										v200 = int32(0)
										base.Simd_p_fx23(m, v181, v146)
										F_Transform_1(m, v9, v146)
										mBase = m.M
										v205 = int32(-64)
										v206 = v181 - v205
										v208 = v182 + v205
										if base.Ui32(int32(63)) < base.Ui32(v208) {
											v181 = v206
											v182 = v208
											continue
										} else {
											break
										}
										break
									}
									v212 = v206
									v213 = v208
								} else {
									v212 = v174
									v213 = v175
								}
								if v213 == int32(0) {
									v230 = v133
								} else {
									if v213 != 0 {
										base.MemoryCopy(m, v146, v212, v213)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v213
									v230 = v133
								}
							}
						}
					}
				}
				m.G0 = v120 + int32(16)
				if v230 != 0 {
					v1084 = v230
				} else {
					v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v236 = v234 + int32(165)
					v237 = int32(48)
					v243 = m.G0
					v245 = v243 - int32(16)
					m.G0 = v245
					v247 = int32(-173)
					if v9 == int32(0) {
						v355 = v247
					} else {
						if v236 == int32(0) {
							v355 = v247
						} else {
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v255) {
								v355 = int32(-132)
							} else {
								v258 = int32(0)
								if v236|v237 == v258 {
									v355 = v258
								} else {
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
									v263 = v262 + v237
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v263
									if base.Ui32(v263) < base.Ui32(v262) {
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v266 + int32(1)
									} else {
									}
									v271 = v9 + int32(12)
									if v255 == int32(0) {
										v299 = v236
										v300 = v237
									} else {
										v277 = int32(64) - v255
										if base.Ui32(v277) <= base.Ui32(v237) {
											v279 = int32(-1)
										} else {
											v279 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4))) = v279
										v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
										v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
										v287 = v281&v277 | v237&(v283^int32(-1))
										if v287 != 0 {
											base.MemoryCopy(m, v271+v255, v236, v287)
										} else {
										}
										v290 = v287 + v255
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v290
										v292 = v237 - v287
										v293 = v236 + v287
										if v290 != int32(64) {
											v299 = v293
											v300 = v292
										} else {
											F_Transform_1(m, v9, v271)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
											v299 = v293
											v300 = v292
										}
									}
									if base.Ui32(int32(64)) <= base.Ui32(v300) {
										v306 = v299
										v307 = v300
										for {
											v313 = int32(48)
											v317 = int32(32)
											v321 = int32(16)
											v325 = int32(0)
											base.Simd_p_fx23(m, v306, v271)
											F_Transform_1(m, v9, v271)
											mBase = m.M
											v330 = int32(-64)
											v331 = v306 - v330
											v333 = v307 + v330
											if base.Ui32(int32(63)) < base.Ui32(v333) {
												v306 = v331
												v307 = v333
												continue
											} else {
												break
											}
											break
										}
										v337 = v331
										v338 = v333
									} else {
										v337 = v299
										v338 = v300
									}
									if v338 == int32(0) {
										v355 = v258
									} else {
										if v338 != 0 {
											base.MemoryCopy(m, v271, v337, v338)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v338
										v355 = v258
									}
								}
							}
						}
					}
					m.G0 = v245 + int32(16)
					if v355 != 0 {
						v1084 = v355
					} else {
						v359 = int32(15919312)
						v360 = int32(48)
						v366 = m.G0
						v368 = v366 - int32(16)
						m.G0 = v368
						if v9 == int32(0) {
							v478 = int32(-173)
						} else {
							v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v378) {
								v478 = int32(-132)
							} else {
								v381 = int32(0)
								v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v386 = v385 + v360
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v386
								if base.Ui32(v386) < base.Ui32(v385) {
									v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v389 + int32(1)
								} else {
								}
								v394 = v9 + int32(12)
								if v378 == int32(0) {
									v422 = v359
									v423 = v360
								} else {
									v400 = int32(64) - v378
									if base.Ui32(v400) <= base.Ui32(v360) {
										v402 = int32(-1)
									} else {
										v402 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 12, 4))) = v402
									v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 12, 4)))
									v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 12, 4)))
									v410 = v404&v400 | v360&(v406^int32(-1))
									if v410 != 0 {
										base.MemoryCopy(m, v394+v378, v359, v410)
									} else {
									}
									v413 = v410 + v378
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v413
									v415 = v360 - v410
									v416 = v359 + v410
									if v413 != int32(64) {
										v422 = v416
										v423 = v415
									} else {
										F_Transform_1(m, v9, v394)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
										v422 = v416
										v423 = v415
									}
								}
								if base.Ui32(int32(64)) <= base.Ui32(v423) {
									v429 = v422
									v430 = v423
									for {
										v436 = int32(48)
										v440 = int32(32)
										v444 = int32(16)
										v448 = int32(0)
										base.Simd_p_fx23(m, v429, v394)
										F_Transform_1(m, v9, v394)
										mBase = m.M
										v453 = int32(-64)
										v454 = v429 - v453
										v456 = v430 + v453
										if base.Ui32(int32(63)) < base.Ui32(v456) {
											v429 = v454
											v430 = v456
											continue
										} else {
											break
										}
										break
									}
									v460 = v454
									v461 = v456
								} else {
									v460 = v422
									v461 = v423
								}
								if v461 == int32(0) {
									v478 = v381
								} else {
									if v461 != 0 {
										base.MemoryCopy(m, v394, v460, v461)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v461
									v478 = v381
								}
							}
						}
						m.G0 = v368 + int32(16)
						if v478 != 0 {
							v1084 = v478
						} else {
							v483 = v9 + int32(112)
							v488 = int32(-173)
							if v9 == int32(0) {
								v558 = v488
							} else {
								if v483 == int32(0) {
									v558 = v488
								} else {
									v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
									if base.Ui32(int32(63)) < base.Ui32(v494) {
										v558 = int32(-132)
									} else {
										v498 = v9 + int32(12)
										v500 = int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+v494)), 0, 1))) = uint8(v500)
										v503 = v494 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v503
										if base.Ui32(int32(56)) <= base.Ui32(v494) {
											if v494 == int32(63) {
											} else {
												v510 = v494 ^ int32(63)
												if v510 == int32(0) {
												} else {
													base.MemoryFill(m, v503+v498, int32(0), v510)
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(64)
											F_Transform_1(m, v9, v498)
											mBase = m.M
											v520 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v520
											v523 = v520
										} else {
											v523 = v503
										}
										v527 = int32(56) - v523
										if v527 != 0 {
											base.MemoryFill(m, v523+v498, int32(0), v527)
										} else {
										}
										v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
										v532 = int32(3)
										v533 = v531 << (uint(v532) % 32)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v533
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v533
										v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
										v541 = v536<<(uint(v532)%32) | int32(base.Ui32(v531)>>(uint(int32(29))%32))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v541
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v541
										F_Transform_1(m, v9, v498)
										mBase = m.M
										v545 = int32(76)
										v547 = int32(0)
										base.Simd_p_fx24(m, v9, v483)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v547
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
										v553, v553__h = 0xefcdab8967452301, 0x1032547698badcfe
										base.Simd_p_v128_store(m, v9, v545, v553, v553__h)
										v558 = int32(0)
									}
								}
							}
							if v558 != 0 {
								v1084 = v558
							} else {
								v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
								v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
								if v9 == int32(0) {
									v574 = int32(-173)
								} else {
									v565, v565__h = 0xefcdab8967452301, 0x1032547698badcfe
									base.Simd_p_v128_store(m, v9, int32(76), v565, v565__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = v560
									v569 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v569
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
									v574 = v569
								}
								if v574 != 0 {
									v1084 = v574
								} else {
									v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v577 = v575 + int32(165)
									v578 = int32(48)
									v584 = m.G0
									v586 = v584 - int32(16)
									m.G0 = v586
									v588 = int32(-173)
									if v9 == int32(0) {
										v696 = v588
									} else {
										if v577 == int32(0) {
											v696 = v588
										} else {
											v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
											if base.Ui32(int32(63)) < base.Ui32(v596) {
												v696 = int32(-132)
											} else {
												v599 = int32(0)
												if v577|v578 == v599 {
													v696 = v599
												} else {
													v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
													v604 = v603 + v578
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v604
													if base.Ui32(v604) < base.Ui32(v603) {
														v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v607 + int32(1)
													} else {
													}
													v612 = v9 + int32(12)
													if v596 == int32(0) {
														v640 = v577
														v641 = v578
													} else {
														v618 = int32(64) - v596
														if base.Ui32(v618) <= base.Ui32(v578) {
															v620 = int32(-1)
														} else {
															v620 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 12, 4))) = v620
														v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 12, 4)))
														v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 12, 4)))
														v628 = v622&v618 | v578&(v624^int32(-1))
														if v628 != 0 {
															base.MemoryCopy(m, v612+v596, v577, v628)
														} else {
														}
														v631 = v628 + v596
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v631
														v633 = v578 - v628
														v634 = v577 + v628
														if v631 != int32(64) {
															v640 = v634
															v641 = v633
														} else {
															F_Transform_1(m, v9, v612)
															mBase = m.M
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
															v640 = v634
															v641 = v633
														}
													}
													if base.Ui32(int32(64)) <= base.Ui32(v641) {
														v647 = v640
														v648 = v641
														for {
															v654 = int32(48)
															v658 = int32(32)
															v662 = int32(16)
															v666 = int32(0)
															base.Simd_p_fx23(m, v647, v612)
															F_Transform_1(m, v9, v612)
															mBase = m.M
															v671 = int32(-64)
															v672 = v647 - v671
															v674 = v648 + v671
															if base.Ui32(int32(63)) < base.Ui32(v674) {
																v647 = v672
																v648 = v674
																continue
															} else {
																break
															}
															break
														}
														v678 = v672
														v679 = v674
													} else {
														v678 = v640
														v679 = v641
													}
													if v679 == int32(0) {
														v696 = v599
													} else {
														if v679 != 0 {
															base.MemoryCopy(m, v612, v678, v679)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v679
														v696 = v599
													}
												}
											}
										}
									}
									m.G0 = v586 + int32(16)
									if v696 != 0 {
										v1084 = v696
									} else {
										v700 = int32(15919360)
										v701 = int32(48)
										v707 = m.G0
										v709 = v707 - int32(16)
										m.G0 = v709
										if v9 == int32(0) {
											v819 = int32(-173)
										} else {
											v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
											if base.Ui32(int32(63)) < base.Ui32(v719) {
												v819 = int32(-132)
											} else {
												v722 = int32(0)
												v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
												v727 = v726 + v701
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v727
												if base.Ui32(v727) < base.Ui32(v726) {
													v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v730 + int32(1)
												} else {
												}
												v735 = v9 + int32(12)
												if v719 == int32(0) {
													v763 = v700
													v764 = v701
												} else {
													v741 = int32(64) - v719
													if base.Ui32(v741) <= base.Ui32(v701) {
														v743 = int32(-1)
													} else {
														v743 = int32(0)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 12, 4))) = v743
													v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 12, 4)))
													v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 12, 4)))
													v751 = v745&v741 | v701&(v747^int32(-1))
													if v751 != 0 {
														base.MemoryCopy(m, v735+v719, v700, v751)
													} else {
													}
													v754 = v751 + v719
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v754
													v756 = v701 - v751
													v757 = v700 + v751
													if v754 != int32(64) {
														v763 = v757
														v764 = v756
													} else {
														F_Transform_1(m, v9, v735)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
														v763 = v757
														v764 = v756
													}
												}
												if base.Ui32(int32(64)) <= base.Ui32(v764) {
													v770 = v763
													v771 = v764
													for {
														v777 = int32(48)
														v781 = int32(32)
														v785 = int32(16)
														v789 = int32(0)
														base.Simd_p_fx23(m, v770, v735)
														F_Transform_1(m, v9, v735)
														mBase = m.M
														v794 = int32(-64)
														v795 = v770 - v794
														v797 = v771 + v794
														if base.Ui32(int32(63)) < base.Ui32(v797) {
															v770 = v795
															v771 = v797
															continue
														} else {
															break
														}
														break
													}
													v801 = v795
													v802 = v797
												} else {
													v801 = v763
													v802 = v764
												}
												if v802 == int32(0) {
													v819 = v722
												} else {
													if v802 != 0 {
														base.MemoryCopy(m, v735, v801, v802)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v802
													v819 = v722
												}
											}
										}
										m.G0 = v709 + int32(16)
										if v819 != 0 {
											v1084 = v819
										} else {
											v824 = v9 + int32(112)
											v825 = int32(16)
											v831 = m.G0
											v833 = v831 - v825
											m.G0 = v833
											v835 = int32(-173)
											if v9 == int32(0) {
												v943 = v835
											} else {
												if v824 == int32(0) {
													v943 = v835
												} else {
													v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
													if base.Ui32(int32(63)) < base.Ui32(v843) {
														v943 = int32(-132)
													} else {
														v846 = int32(0)
														if v824|v825 == v846 {
															v943 = v846
														} else {
															v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
															v851 = v850 + v825
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v851
															if base.Ui32(v851) < base.Ui32(v850) {
																v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v854 + int32(1)
															} else {
															}
															v859 = v9 + int32(12)
															if v843 == int32(0) {
																v887 = v824
																v888 = v825
															} else {
																v865 = int32(64) - v843
																if base.Ui32(v865) <= base.Ui32(v825) {
																	v867 = int32(-1)
																} else {
																	v867 = int32(0)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 12, 4))) = v867
																v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 12, 4)))
																v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 12, 4)))
																v875 = v869&v865 | v825&(v871^int32(-1))
																if v875 != 0 {
																	base.MemoryCopy(m, v859+v843, v824, v875)
																} else {
																}
																v878 = v875 + v843
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v878
																v880 = v825 - v875
																v881 = v824 + v875
																if v878 != int32(64) {
																	v887 = v881
																	v888 = v880
																} else {
																	F_Transform_1(m, v9, v859)
																	mBase = m.M
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
																	v887 = v881
																	v888 = v880
																}
															}
															if base.Ui32(int32(64)) <= base.Ui32(v888) {
																v894 = v887
																v895 = v888
																for {
																	v901 = int32(48)
																	v905 = int32(32)
																	v909 = int32(16)
																	v913 = int32(0)
																	base.Simd_p_fx23(m, v894, v859)
																	F_Transform_1(m, v9, v859)
																	mBase = m.M
																	v918 = int32(-64)
																	v919 = v894 - v918
																	v921 = v895 + v918
																	if base.Ui32(int32(63)) < base.Ui32(v921) {
																		v894 = v919
																		v895 = v921
																		continue
																	} else {
																		break
																	}
																	break
																}
																v925 = v919
																v926 = v921
															} else {
																v925 = v887
																v926 = v888
															}
															if v926 == int32(0) {
																v943 = v846
															} else {
																if v926 != 0 {
																	base.MemoryCopy(m, v859, v925, v926)
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v926
																v943 = v846
															}
														}
													}
												}
											}
											m.G0 = v833 + int32(16)
											if v943 != 0 {
												v1084 = v943
											} else {
												v951 = int32(-173)
												if v9 == int32(0) {
													v1021 = v951
												} else {
													if l1 == int32(0) {
														v1021 = v951
													} else {
														v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
														if base.Ui32(int32(63)) < base.Ui32(v957) {
															v1021 = int32(-132)
														} else {
															v961 = v9 + int32(12)
															v963 = int32(128)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961+v957)), 0, 1))) = uint8(v963)
															v966 = v957 + int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v966
															if base.Ui32(int32(56)) <= base.Ui32(v957) {
																if v957 == int32(63) {
																} else {
																	v973 = v957 ^ int32(63)
																	if v973 == int32(0) {
																	} else {
																		base.MemoryFill(m, v966+v961, int32(0), v973)
																	}
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(64)
																F_Transform_1(m, v9, v961)
																mBase = m.M
																v983 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v983
																v986 = v983
															} else {
																v986 = v966
															}
															v990 = int32(56) - v986
															if v990 != 0 {
																base.MemoryFill(m, v986+v961, int32(0), v990)
															} else {
															}
															v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
															v995 = int32(3)
															v996 = v994 << (uint(v995) % 32)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v996
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v996
															v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
															v1004 = v999<<(uint(v995)%32) | int32(base.Ui32(v994)>>(uint(int32(29))%32))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v1004
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v1004
															F_Transform_1(m, v9, v961)
															mBase = m.M
															v1008 = int32(76)
															v1010 = int32(0)
															base.Simd_p_fx24(m, v9, l1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v1010
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
															v1016, v1016__h = 0xefcdab8967452301, 0x1032547698badcfe
															base.Simd_p_v128_store(m, v9, v1008, v1016, v1016__h)
															v1021 = int32(0)
														}
													}
												}
												if v1021 != 0 {
													v1084 = v1021
												} else {
													v1023 = int32(0)
													base.MemoryFill(m, v9, v1023, int32(100))
													v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
													v1028 = v1026 + int32(360)
													v1030 = int32(-173)
													if v1028 == v1023 {
														v1038 = v1030
													} else {
														if v9 == int32(0) {
															v1038 = v1030
														} else {
															base.MemoryCopy(m, v9, v1028, int32(100))
															v1038 = int32(0)
														}
													}
													if v1038 != 0 {
														v1084 = v1038
													} else {
														v1040 = F_wc_ShaUpdate(m, v9, l2, int32(4))
														mBase = m.M
														if v1040 != 0 {
															v1084 = v1040
														} else {
															v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
															v1045 = F_wc_ShaUpdate(m, v9, v1041+int32(165), int32(48))
															mBase = m.M
															if v1045 != 0 {
																v1084 = v1045
															} else {
																v1048 = F_wc_ShaUpdate(m, v9, int32(15919312), int32(40))
																mBase = m.M
																if v1048 != 0 {
																	v1084 = v1048
																} else {
																	v1051 = F_wc_ShaFinal(m, v9, v9+int32(112))
																	mBase = m.M
																	if v1051 != 0 {
																		v1084 = v1051
																	} else {
																		v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
																		v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
																		if v9 == int32(0) {
																			v1067 = int32(-173)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(-1009589776)
																			v1059, v1059__h = 0xefcdab8967452301, 0x1032547698badcfe
																			v1060 = int32(76)
																			base.Simd_p_v128_store(m, v9, v1060, v1059, v1059__h)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v1052
																			v1063 = int32(0)
																			base.MemoryFill(m, v9, v1063, v1060)
																			v1067 = v1063
																		}
																		if v1067 != 0 {
																			v1084 = v1067
																		} else {
																			v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																			v1072 = F_wc_ShaUpdate(m, v9, v1068+int32(165), int32(48))
																			mBase = m.M
																			if v1072 != 0 {
																				v1083 = v1072
																			} else {
																				v1075 = F_wc_ShaUpdate(m, v9, int32(15919360), int32(40))
																				mBase = m.M
																				if v1075 != 0 {
																					v1083 = v1075
																				} else {
																					v1079 = F_wc_ShaUpdate(m, v9, v9+int32(112), int32(20))
																					mBase = m.M
																					if v1079 != 0 {
																						v1083 = v1079
																					} else {
																						v1082 = F_wc_ShaFinal(m, v9, l1+int32(16))
																						mBase = m.M
																						v1083 = v1082
																					}
																				}
																			}
																			v1084 = v1083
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
	}
	m.G0 = v9 + int32(144)
	return v1084
}
func F_BuildMsgOrHashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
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
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	if l0 != 0 {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
		if v7 == int32(0) {
			if l4 == int32(13) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l3
			} else {
			}
			v51 = int32(-173)
			if l1 == int32(0) {
				v112 = v51
				return v112
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
				if v54 == int32(0) {
					v112 = v51
					return v112
				} else {
					v57 = int32(5)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v62 = F_HashRaw(m, l0, l1+v57, v59-v57)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						if v62 != 0 {
							v112 = v62
							return v112
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v65 = v64
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
							if v68 == int32(0) {
								v104 = v65
								v105 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
								v112 = v105
								return v112
							} else {
								if v65 <= int32(0) {
									v104 = v65
									v105 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
									v112 = v105
									return v112
								} else {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
									if v73 == int32(0) {
										v104 = v65
										v105 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
										v112 = v105
										return v112
									} else {
										v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
										if v76 == int32(1) {
											v104 = v65
											v105 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
											v112 = v105
											return v112
										} else {
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
											v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
											m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v80<<(uint(int32(4))%32)|v80)&int32(3855)+v86<<(uint(int32(8))%32)&int32(3840)|v86<<(uint(int32(12))%32)&int32(983040), int32(22), l1, v65, l0, v98)
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return int32(0)
											} else {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												v104 = v101
												v105 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
												v112 = v105
												return v112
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
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
			if v10 == int32(0) {
				if l4 == int32(13) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l3
				} else {
				}
				v51 = int32(-173)
				if l1 == int32(0) {
					v112 = v51
					return v112
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					if v54 == int32(0) {
						v112 = v51
						return v112
					} else {
						v57 = int32(5)
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v62 = F_HashRaw(m, l0, l1+v57, v59-v57)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							if v62 != 0 {
								v112 = v62
								return v112
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v65 = v64
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
								if v68 == int32(0) {
									v104 = v65
									v105 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
									v112 = v105
									return v112
								} else {
									if v65 <= int32(0) {
										v104 = v65
										v105 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
										v112 = v105
										return v112
									} else {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
										if v73 == int32(0) {
											v104 = v65
											v105 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
											v112 = v105
											return v112
										} else {
											v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
											if v76 == int32(1) {
												v104 = v65
												v105 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
												v112 = v105
												return v112
											} else {
												v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
												v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
												m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v80<<(uint(int32(4))%32)|v80)&int32(3855)+v86<<(uint(int32(8))%32)&int32(3840)|v86<<(uint(int32(12))%32)&int32(983040), int32(22), l1, v65, l0, v98)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													return int32(0)
												} else {
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v104 = v101
													v105 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
													v112 = v105
													return v112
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
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
				if v15&int32(64) != 0 {
					v18 = int32(13)
				} else {
					v18 = int32(5)
				}
				v19 = l3 - v18
				if v19 <= int32(0) {
					return int32(-132)
				} else {
					v24 = F_wolfSSL_Malloc(m, v19)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v24 == int32(0) {
							return int32(-125)
						} else {
							if v19 != 0 {
								base.MemoryCopy(m, v24, l1+v18, v19)
							} else {
							}
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v37 = int32(0)
							v40 = F_BuildMessage(m, l0, l1, v34, v24, v19, int32(22), int32(1), v37, v37, v37)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v40
								F_wolfSSL_Free(m, v24)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									if int32(0) <= v45 {
										v65 = v45
										v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
										if v68 == int32(0) {
											v104 = v65
											v105 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
											v112 = v105
											return v112
										} else {
											if v65 <= int32(0) {
												v104 = v65
												v105 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
												v112 = v105
												return v112
											} else {
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
												if v73 == int32(0) {
													v104 = v65
													v105 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
													v112 = v105
													return v112
												} else {
													v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
													if v76 == int32(1) {
														v104 = v65
														v105 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
														v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
														v112 = v105
														return v112
													} else {
														v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
														v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
														v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
														m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v80<<(uint(int32(4))%32)|v80)&int32(3855)+v86<<(uint(int32(8))%32)&int32(3840)|v86<<(uint(int32(12))%32)&int32(983040), int32(22), l1, v65, l0, v98)
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															return int32(0)
														} else {
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															v104 = v101
															v105 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
															v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
															v112 = v105
															return v112
														}
													}
												}
											}
										}
									} else {
										v112 = v45
										return v112
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
		if v15&int32(64) != 0 {
			v18 = int32(13)
		} else {
			v18 = int32(5)
		}
		v19 = l3 - v18
		if v19 <= int32(0) {
			return int32(-132)
		} else {
			v24 = F_wolfSSL_Malloc(m, v19)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					return int32(-125)
				} else {
					if v19 != 0 {
						base.MemoryCopy(m, v24, l1+v18, v19)
					} else {
					}
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v37 = int32(0)
					v40 = F_BuildMessage(m, l0, l1, v34, v24, v19, int32(22), int32(1), v37, v37, v37)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v40
						F_wolfSSL_Free(m, v24)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if int32(0) <= v45 {
								v65 = v45
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
								if v68 == int32(0) {
									v104 = v65
									v105 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
									v112 = v105
									return v112
								} else {
									if v65 <= int32(0) {
										v104 = v65
										v105 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
										v112 = v105
										return v112
									} else {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
										if v73 == int32(0) {
											v104 = v65
											v105 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
											v112 = v105
											return v112
										} else {
											v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
											if v76 == int32(1) {
												v104 = v65
												v105 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
												v112 = v105
												return v112
											} else {
												v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
												v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
												m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v80<<(uint(int32(4))%32)|v80)&int32(3855)+v86<<(uint(int32(8))%32)&int32(3840)|v86<<(uint(int32(12))%32)&int32(983040), int32(22), l1, v65, l0, v98)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													return int32(0)
												} else {
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v104 = v101
													v105 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v105)
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v108 + v104
													v112 = v105
													return v112
												}
											}
										}
									}
								}
							} else {
								v112 = v45
								return v112
							}
						}
					}
				}
			}
		}
	}
}
func F_b2d(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	v4 = int32(0)
	v15 = l0 + l1<<(uint(int32(2))%32)
	v17 = v15 - int32(4)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = base.B2i32(base.Ui32(v18) < base.Ui32(int32(65536)))
	if base.Ui32(v18) < base.Ui32(int32(65536)) {
		v21 = int32(16)
	} else {
		v21 = v4
	}
	if base.Ui32(v18) < base.Ui32(int32(65536)) {
		v26 = v18 << (uint(int32(16)) % 32)
	} else {
		v26 = v18
	}
	v28 = base.B2i32(base.Ui32(v26) < base.Ui32(int32(16777216)))
	if base.Ui32(v26) < base.Ui32(int32(16777216)) {
		v29 = v21 | int32(8)
	} else {
		v29 = v21
	}
	if base.Ui32(v26) < base.Ui32(int32(16777216)) {
		v34 = v26 << (uint(int32(8)) % 32)
	} else {
		v34 = v26
	}
	v36 = base.B2i32(base.Ui32(v34) < base.Ui32(int32(268435456)))
	if base.Ui32(v34) < base.Ui32(int32(268435456)) {
		v37 = v29 | int32(4)
	} else {
		v37 = v29
	}
	if base.Ui32(v34) < base.Ui32(int32(268435456)) {
		v42 = v34 << (uint(int32(4)) % 32)
	} else {
		v42 = v34
	}
	v44 = base.B2i32(base.Ui32(v42) < base.Ui32(int32(1073741824)))
	if base.Ui32(v42) < base.Ui32(int32(1073741824)) {
		v45 = v37 | int32(2)
	} else {
		v45 = v37
	}
	if base.Ui32(v42) < base.Ui32(int32(1073741824)) {
		v51 = v42 << (uint(int32(2)) % 32)
	} else {
		v51 = v42
	}
	if base.Ui32(v51) < base.Ui32(int32(1073741824)) {
		v54 = int32(32)
	} else {
		v54 = v45 + int32(1)
	}
	if v51 < int32(0) {
		v57 = v45
	} else {
		v57 = v54
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32) - v57
	if base.Ui32(v57) <= base.Ui32(int32(10)) {
		v63 = int32(11) - v57
		if base.Ui32(l0) < base.Ui32(v17) {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15-int32(8))), 0, 4)))
			v69 = v68
		} else {
			v69 = int32(0)
		}
		v101 = int32(base.Ui32(v18) >> (uint(v63) % 32))
		v105 = v18<<(uint(v57+int32(21))%32) | int32(base.Ui32(v69)>>(uint(v63)%32))
	} else {
		if int32(2) <= l1 {
			v79 = v15 - int32(8)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
			v81 = v80
			v82 = v79
		} else {
			v81 = v4
			v82 = v17
		}
		v84 = v57 - int32(11)
		if v84 == int32(0) {
			v101 = v18
			v105 = v81
		} else {
			v89 = int32(43) - v57
			if base.Ui32(l0) < base.Ui32(v82) {
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82-int32(4))), 0, 4)))
				v96 = v95
			} else {
				v96 = int32(0)
			}
			v101 = v18<<(uint(v84)%32) | int32(base.Ui32(v81)>>(uint(v89)%32))
			v105 = v81<<(uint(v84)%32) | int32(base.Ui32(v96)>>(uint(v89)%32))
		}
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(v105) | base.I64_extend_i32_u(v101|int32(1072693248))<<(uint(int64(32))%64))
}
func F_bad_chr(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-1)
	return int32(1)
}
func F_big5strokexfrm(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v102 int32
	_ = v102
	var v119 int32
	_ = v119
	var v134 int32
	_ = v134
	var v153 int32
	_ = v153
	var v168 int32
	_ = v168
	var v187 int32
	_ = v187
	var v202 int32
	_ = v202
	var v217 int32
	_ = v217
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v260 int32
	_ = v260
	var v273 int32
	_ = v273
	var v286 int32
	_ = v286
	var v299 int32
	_ = v299
	var v312 int32
	_ = v312
	var v325 int32
	_ = v325
	var v338 int32
	_ = v338
	var v351 int32
	_ = v351
	var v364 int32
	_ = v364
	var v377 int32
	_ = v377
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v422 int32
	_ = v422
	v4 = int32(42048)
	if l0&int32(65534) == v4 {
		v422 = v4
		return v422
	} else {
		v9 = int32(42050)
		if base.Ui32((l0+int32(23486))&int32(65535)) < base.Ui32(int32(18)) {
			v422 = v9
			return v422
		} else {
			if base.Ui32((l0+int32(14016))&int32(65535)) < base.Ui32(int32(5)) {
				v422 = v9
				return v422
			} else {
				v22 = int32(42068)
				if base.Ui32((l0+int32(23468))&int32(65535)) < base.Ui32(int32(43)) {
					v422 = v22
					return v422
				} else {
					if base.Ui32((l0+int32(14011))&int32(65535)) < base.Ui32(int32(8)) {
						v422 = v22
						return v422
					} else {
						v35 = int32(42145)
						if base.Ui32((l0+int32(23391))&int32(65535)) < base.Ui32(int32(93)) {
							v422 = v35
							return v422
						} else {
							if base.Ui32((l0+int32(14003))&int32(65535)) < base.Ui32(int32(22)) {
								v422 = v35
								return v422
							} else {
								v48 = int32(42238)
								if base.Ui32((l0+int32(23298))&int32(65535)) < base.Ui32(int32(226)) {
									v422 = v48
									return v422
								} else {
									if base.Ui32((l0+int32(13981))&int32(65535)) < base.Ui32(int32(72)) {
										v422 = v48
										return v422
									} else {
										v61 = int32(42464)
										if base.Ui32((l0+int32(23072))&int32(65535)) < base.Ui32(int32(266)) {
											v422 = v61
											return v422
										} else {
											if base.Ui32((l0+int32(13909))&int32(65535)) < base.Ui32(int32(175)) {
												v422 = v61
												return v422
											} else {
												v74 = int32(42730)
												if base.Ui32((l0+int32(22806))&int32(65535)) < base.Ui32(int32(473)) {
													v422 = v74
													return v422
												} else {
													if base.Ui32((l0+int32(13734))&int32(65535)) < base.Ui32(int32(343)) {
														v422 = v74
														return v422
													} else {
														v87 = int32(43203)
														if base.Ui32((l0+int32(13391))&int32(65535)) < base.Ui32(int32(556)) {
															v422 = v87
															return v422
														} else {
															if l0 == int32(41568) {
																v422 = v87
																return v422
															} else {
																if base.Ui32((l0+int32(22333))&int32(65535)) < base.Ui32(int32(642)) {
																	v422 = v87
																	return v422
																} else {
																	v102 = int32(43845)
																	if l0 == int32(41561) {
																		v422 = v102
																		return v422
																	} else {
																		if l0 == int32(63962) {
																			v422 = v102
																			return v422
																		} else {
																			if base.Ui32((l0+int32(21691))&int32(65535)) < base.Ui32(int32(631)) {
																				v422 = v102
																				return v422
																			} else {
																				if base.Ui32((l0+int32(12835))&int32(65535)) < base.Ui32(int32(747)) {
																					v422 = v102
																					return v422
																				} else {
																					v119 = int32(44476)
																					if base.Ui32((l0+int32(12088))&int32(65535)) < base.Ui32(int32(899)) {
																						v422 = v119
																						return v422
																					} else {
																						if l0 == int32(41562) {
																							v422 = v119
																							return v422
																						} else {
																							if base.Ui32((l0+int32(21060))&int32(65535)) < base.Ui32(int32(754)) {
																								v422 = v119
																								return v422
																							} else {
																								v134 = int32(45230)
																								if base.Ui32((l0+int32(11189))&int32(65535)) < base.Ui32(int32(1030)) {
																									v422 = v134
																									return v422
																								} else {
																									if base.Ui32((l0+int32(23973))&int32(65535)) < base.Ui32(int32(2)) {
																										v422 = v134
																										return v422
																									} else {
																										if base.Ui32((l0+int32(20306))&int32(65535)) < base.Ui32(int32(789)) {
																											v422 = v134
																											return v422
																										} else {
																											v153 = int32(46019)
																											if base.Ui32((l0+int32(10159))&int32(65535)) < base.Ui32(int32(1120)) {
																												v422 = v153
																												return v422
																											} else {
																												if l0 == int32(63963) {
																													v422 = v153
																													return v422
																												} else {
																													if base.Ui32((l0+int32(19517))&int32(65535)) < base.Ui32(int32(768)) {
																														v422 = v153
																														return v422
																													} else {
																														v168 = int32(46787)
																														switch l0 - int32(41565) {
																														case 0, 2:
																															v422 = v168
																															return v422
																														case 1:
																															if base.Ui32((l0+int32(18749))&int32(65535)) < base.Ui32(int32(745)) {
																																v422 = v168
																																return v422
																															} else {
																																if base.Ui32((l0+int32(9039))&int32(65535)) < base.Ui32(int32(1087)) {
																																	v422 = v168
																																	return v422
																																} else {
																																	v187 = int32(47532)
																																	if base.Ui32((l0+int32(7952))&int32(65535)) < base.Ui32(int32(1014)) {
																																		v422 = v187
																																		return v422
																																	} else {
																																		if l0 == int32(63964) {
																																			v422 = v187
																																			return v422
																																		} else {
																																			if base.Ui32((l0+int32(18004))&int32(65535)) < base.Ui32(int32(585)) {
																																				v422 = v187
																																				return v422
																																			} else {
																																				v202 = int32(48117)
																																				if base.Ui32((l0+int32(6938))&int32(65535)) < base.Ui32(int32(1038)) {
																																					v422 = v202
																																					return v422
																																				} else {
																																					if l0 == int32(41569) {
																																						v422 = v202
																																						return v422
																																					} else {
																																						if base.Ui32((l0+int32(17419))&int32(65535)) < base.Ui32(int32(690)) {
																																							v422 = v202
																																							return v422
																																						} else {
																																							v217 = int32(48807)
																																							switch l0 - int32(63959) {
																																							case 0, 2:
																																								v422 = v217
																																								return v422
																																							case 1:
																																								if base.Ui32((l0+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
																																									v422 = v217
																																									return v422
																																								} else {
																																									if base.Ui32((l0+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
																																										v422 = v217
																																										return v422
																																									} else {
																																										v234 = int32(49269)
																																										if base.Ui32((l0+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
																																											v422 = v234
																																											return v422
																																										} else {
																																											if base.Ui32((l0+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
																																												v422 = v234
																																												return v422
																																											} else {
																																												v247 = int32(49743)
																																												if base.Ui32((l0+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
																																													v422 = v247
																																													return v422
																																												} else {
																																													if base.Ui32((l0+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
																																														v422 = v247
																																														return v422
																																													} else {
																																														v260 = int32(50015)
																																														if base.Ui32((l0+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
																																															v422 = v260
																																															return v422
																																														} else {
																																															if base.Ui32((l0+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
																																																v422 = v260
																																																return v422
																																															} else {
																																																v273 = int32(50261)
																																																if base.Ui32((l0+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
																																																	v422 = v273
																																																	return v422
																																																} else {
																																																	if base.Ui32((l0+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
																																																		v422 = v273
																																																		return v422
																																																	} else {
																																																		v286 = int32(50391)
																																																		if base.Ui32((l0+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
																																																			v422 = v286
																																																			return v422
																																																		} else {
																																																			if base.Ui32((l0+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
																																																				v422 = v286
																																																				return v422
																																																			} else {
																																																				v299 = int32(50539)
																																																				if base.Ui32((l0+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
																																																					v422 = v299
																																																					return v422
																																																				} else {
																																																					if base.Ui32((l0+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
																																																						v422 = v299
																																																						return v422
																																																					} else {
																																																						v312 = int32(50632)
																																																						if base.Ui32((l0+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
																																																							v422 = v312
																																																							return v422
																																																						} else {
																																																							if base.Ui32((l0+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
																																																								v422 = v312
																																																								return v422
																																																							} else {
																																																								v325 = int32(50673)
																																																								if base.Ui32((l0+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
																																																									v422 = v325
																																																									return v422
																																																								} else {
																																																									if base.Ui32((l0+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
																																																										v422 = v325
																																																										return v422
																																																									} else {
																																																										v338 = int32(50773)
																																																										if base.Ui32((l0+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
																																																											v422 = v338
																																																											return v422
																																																										} else {
																																																											if base.Ui32((l0+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
																																																												v422 = v338
																																																												return v422
																																																											} else {
																																																												v351 = int32(50789)
																																																												if base.Ui32((l0+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
																																																													v422 = v351
																																																													return v422
																																																												} else {
																																																													if base.Ui32((l0+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
																																																														v422 = v351
																																																														return v422
																																																													} else {
																																																														v364 = int32(50796)
																																																														if base.Ui32((l0+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
																																																															v422 = v364
																																																															return v422
																																																														} else {
																																																															if base.Ui32((l0+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
																																																																v422 = v364
																																																																return v422
																																																															} else {
																																																																v377 = int32(50806)
																																																																if base.Ui32((l0+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
																																																																	v422 = v377
																																																																	return v422
																																																																} else {
																																																																	if base.Ui32((l0+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
																																																																		v422 = v377
																																																																		return v422
																																																																	} else {
																																																																		v390 = int32(50809)
																																																																		if base.Ui32(l0-int32(63943)) < base.Ui32(int32(5)) {
																																																																			v422 = v390
																																																																			return v422
																																																																		} else {
																																																																			if base.Ui32(l0-int32(50809)) < base.Ui32(int32(4)) {
																																																																				v422 = v390
																																																																				return v422
																																																																			} else {
																																																																				v399 = int32(50813)
																																																																				if l0 == v399 {
																																																																					v422 = v399
																																																																					return v422
																																																																				} else {
																																																																					if l0&int32(65532) == int32(63948) {
																																																																						v422 = v399
																																																																						return v422
																																																																					} else {
																																																																						v407 = l0 - int32(63942)
																																																																						if base.Ui32(int32(15)) < base.Ui32(v407) {
																																																																							if l0 == int32(50814) {
																																																																								return int32(50814)
																																																																							} else {
																																																																								return int32(41280)
																																																																							}
																																																																						} else {
																																																																							v411 = int32(1) << (uint(v407) % 32)
																																																																							if v411&int32(58368) != 0 {
																																																																								return l0
																																																																							} else {
																																																																								if v411&int32(4097) == int32(0) {
																																																																									if v407 != int32(11) {
																																																																										if l0 == int32(50814) {
																																																																											return int32(50814)
																																																																										} else {
																																																																											return int32(41280)
																																																																										}
																																																																									} else {
																																																																										return int32(50814)
																																																																									}
																																																																								} else {
																																																																									v422 = int32(63942)
																																																																									return v422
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
																																							default:
																																								if l0 == int32(41566) {
																																									v422 = v217
																																									return v422
																																								} else {
																																									if base.Ui32((l0+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
																																										v422 = v217
																																										return v422
																																									} else {
																																										if base.Ui32((l0+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
																																											v422 = v217
																																											return v422
																																										} else {
																																											v234 = int32(49269)
																																											if base.Ui32((l0+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
																																												v422 = v234
																																												return v422
																																											} else {
																																												if base.Ui32((l0+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
																																													v422 = v234
																																													return v422
																																												} else {
																																													v247 = int32(49743)
																																													if base.Ui32((l0+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
																																														v422 = v247
																																														return v422
																																													} else {
																																														if base.Ui32((l0+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
																																															v422 = v247
																																															return v422
																																														} else {
																																															v260 = int32(50015)
																																															if base.Ui32((l0+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
																																																v422 = v260
																																																return v422
																																															} else {
																																																if base.Ui32((l0+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
																																																	v422 = v260
																																																	return v422
																																																} else {
																																																	v273 = int32(50261)
																																																	if base.Ui32((l0+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
																																																		v422 = v273
																																																		return v422
																																																	} else {
																																																		if base.Ui32((l0+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
																																																			v422 = v273
																																																			return v422
																																																		} else {
																																																			v286 = int32(50391)
																																																			if base.Ui32((l0+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
																																																				v422 = v286
																																																				return v422
																																																			} else {
																																																				if base.Ui32((l0+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
																																																					v422 = v286
																																																					return v422
																																																				} else {
																																																					v299 = int32(50539)
																																																					if base.Ui32((l0+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
																																																						v422 = v299
																																																						return v422
																																																					} else {
																																																						if base.Ui32((l0+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
																																																							v422 = v299
																																																							return v422
																																																						} else {
																																																							v312 = int32(50632)
																																																							if base.Ui32((l0+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
																																																								v422 = v312
																																																								return v422
																																																							} else {
																																																								if base.Ui32((l0+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
																																																									v422 = v312
																																																									return v422
																																																								} else {
																																																									v325 = int32(50673)
																																																									if base.Ui32((l0+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
																																																										v422 = v325
																																																										return v422
																																																									} else {
																																																										if base.Ui32((l0+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
																																																											v422 = v325
																																																											return v422
																																																										} else {
																																																											v338 = int32(50773)
																																																											if base.Ui32((l0+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
																																																												v422 = v338
																																																												return v422
																																																											} else {
																																																												if base.Ui32((l0+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
																																																													v422 = v338
																																																													return v422
																																																												} else {
																																																													v351 = int32(50789)
																																																													if base.Ui32((l0+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
																																																														v422 = v351
																																																														return v422
																																																													} else {
																																																														if base.Ui32((l0+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
																																																															v422 = v351
																																																															return v422
																																																														} else {
																																																															v364 = int32(50796)
																																																															if base.Ui32((l0+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
																																																																v422 = v364
																																																																return v422
																																																															} else {
																																																																if base.Ui32((l0+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
																																																																	v422 = v364
																																																																	return v422
																																																																} else {
																																																																	v377 = int32(50806)
																																																																	if base.Ui32((l0+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
																																																																		v422 = v377
																																																																		return v422
																																																																	} else {
																																																																		if base.Ui32((l0+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
																																																																			v422 = v377
																																																																			return v422
																																																																		} else {
																																																																			v390 = int32(50809)
																																																																			if base.Ui32(l0-int32(63943)) < base.Ui32(int32(5)) {
																																																																				v422 = v390
																																																																				return v422
																																																																			} else {
																																																																				if base.Ui32(l0-int32(50809)) < base.Ui32(int32(4)) {
																																																																					v422 = v390
																																																																					return v422
																																																																				} else {
																																																																					v399 = int32(50813)
																																																																					if l0 == v399 {
																																																																						v422 = v399
																																																																						return v422
																																																																					} else {
																																																																						if l0&int32(65532) == int32(63948) {
																																																																							v422 = v399
																																																																							return v422
																																																																						} else {
																																																																							v407 = l0 - int32(63942)
																																																																							if base.Ui32(int32(15)) < base.Ui32(v407) {
																																																																								if l0 == int32(50814) {
																																																																									return int32(50814)
																																																																								} else {
																																																																									return int32(41280)
																																																																								}
																																																																							} else {
																																																																								v411 = int32(1) << (uint(v407) % 32)
																																																																								if v411&int32(58368) != 0 {
																																																																									return l0
																																																																								} else {
																																																																									if v411&int32(4097) == int32(0) {
																																																																										if v407 != int32(11) {
																																																																											if l0 == int32(50814) {
																																																																												return int32(50814)
																																																																											} else {
																																																																												return int32(41280)
																																																																											}
																																																																										} else {
																																																																											return int32(50814)
																																																																										}
																																																																									} else {
																																																																										v422 = int32(63942)
																																																																										return v422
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
																																							}
																																						}
																																					}
																																				}
																																			}
																																		}
																																	}
																																}
																															}
																														default:
																															switch l0 - int32(63958) {
																															case 0, 2:
																																v422 = v168
																																return v422
																															case 1:
																																if base.Ui32((l0+int32(18749))&int32(65535)) < base.Ui32(int32(745)) {
																																	v422 = v168
																																	return v422
																																} else {
																																	if base.Ui32((l0+int32(9039))&int32(65535)) < base.Ui32(int32(1087)) {
																																		v422 = v168
																																		return v422
																																	} else {
																																		v187 = int32(47532)
																																		if base.Ui32((l0+int32(7952))&int32(65535)) < base.Ui32(int32(1014)) {
																																			v422 = v187
																																			return v422
																																		} else {
																																			if l0 == int32(63964) {
																																				v422 = v187
																																				return v422
																																			} else {
																																				if base.Ui32((l0+int32(18004))&int32(65535)) < base.Ui32(int32(585)) {
																																					v422 = v187
																																					return v422
																																				} else {
																																					v202 = int32(48117)
																																					if base.Ui32((l0+int32(6938))&int32(65535)) < base.Ui32(int32(1038)) {
																																						v422 = v202
																																						return v422
																																					} else {
																																						if l0 == int32(41569) {
																																							v422 = v202
																																							return v422
																																						} else {
																																							if base.Ui32((l0+int32(17419))&int32(65535)) < base.Ui32(int32(690)) {
																																								v422 = v202
																																								return v422
																																							} else {
																																								v217 = int32(48807)
																																								switch l0 - int32(63959) {
																																								case 0, 2:
																																									v422 = v217
																																									return v422
																																								case 1:
																																									if base.Ui32((l0+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
																																										v422 = v217
																																										return v422
																																									} else {
																																										if base.Ui32((l0+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
																																											v422 = v217
																																											return v422
																																										} else {
																																											v234 = int32(49269)
																																											if base.Ui32((l0+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
																																												v422 = v234
																																												return v422
																																											} else {
																																												if base.Ui32((l0+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
																																													v422 = v234
																																													return v422
																																												} else {
																																													v247 = int32(49743)
																																													if base.Ui32((l0+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
																																														v422 = v247
																																														return v422
																																													} else {
																																														if base.Ui32((l0+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
																																															v422 = v247
																																															return v422
																																														} else {
																																															v260 = int32(50015)
																																															if base.Ui32((l0+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
																																																v422 = v260
																																																return v422
																																															} else {
																																																if base.Ui32((l0+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
																																																	v422 = v260
																																																	return v422
																																																} else {
																																																	v273 = int32(50261)
																																																	if base.Ui32((l0+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
																																																		v422 = v273
																																																		return v422
																																																	} else {
																																																		if base.Ui32((l0+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
																																																			v422 = v273
																																																			return v422
																																																		} else {
																																																			v286 = int32(50391)
																																																			if base.Ui32((l0+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
																																																				v422 = v286
																																																				return v422
																																																			} else {
																																																				if base.Ui32((l0+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
																																																					v422 = v286
																																																					return v422
																																																				} else {
																																																					v299 = int32(50539)
																																																					if base.Ui32((l0+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
																																																						v422 = v299
																																																						return v422
																																																					} else {
																																																						if base.Ui32((l0+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
																																																							v422 = v299
																																																							return v422
																																																						} else {
																																																							v312 = int32(50632)
																																																							if base.Ui32((l0+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
																																																								v422 = v312
																																																								return v422
																																																							} else {
																																																								if base.Ui32((l0+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
																																																									v422 = v312
																																																									return v422
																																																								} else {
																																																									v325 = int32(50673)
																																																									if base.Ui32((l0+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
																																																										v422 = v325
																																																										return v422
																																																									} else {
																																																										if base.Ui32((l0+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
																																																											v422 = v325
																																																											return v422
																																																										} else {
																																																											v338 = int32(50773)
																																																											if base.Ui32((l0+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
																																																												v422 = v338
																																																												return v422
																																																											} else {
																																																												if base.Ui32((l0+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
																																																													v422 = v338
																																																													return v422
																																																												} else {
																																																													v351 = int32(50789)
																																																													if base.Ui32((l0+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
																																																														v422 = v351
																																																														return v422
																																																													} else {
																																																														if base.Ui32((l0+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
																																																															v422 = v351
																																																															return v422
																																																														} else {
																																																															v364 = int32(50796)
																																																															if base.Ui32((l0+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
																																																																v422 = v364
																																																																return v422
																																																															} else {
																																																																if base.Ui32((l0+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
																																																																	v422 = v364
																																																																	return v422
																																																																} else {
																																																																	v377 = int32(50806)
																																																																	if base.Ui32((l0+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
																																																																		v422 = v377
																																																																		return v422
																																																																	} else {
																																																																		if base.Ui32((l0+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
																																																																			v422 = v377
																																																																			return v422
																																																																		} else {
																																																																			v390 = int32(50809)
																																																																			if base.Ui32(l0-int32(63943)) < base.Ui32(int32(5)) {
																																																																				v422 = v390
																																																																				return v422
																																																																			} else {
																																																																				if base.Ui32(l0-int32(50809)) < base.Ui32(int32(4)) {
																																																																					v422 = v390
																																																																					return v422
																																																																				} else {
																																																																					v399 = int32(50813)
																																																																					if l0 == v399 {
																																																																						v422 = v399
																																																																						return v422
																																																																					} else {
																																																																						if l0&int32(65532) == int32(63948) {
																																																																							v422 = v399
																																																																							return v422
																																																																						} else {
																																																																							v407 = l0 - int32(63942)
																																																																							if base.Ui32(int32(15)) < base.Ui32(v407) {
																																																																								if l0 == int32(50814) {
																																																																									return int32(50814)
																																																																								} else {
																																																																									return int32(41280)
																																																																								}
																																																																							} else {
																																																																								v411 = int32(1) << (uint(v407) % 32)
																																																																								if v411&int32(58368) != 0 {
																																																																									return l0
																																																																								} else {
																																																																									if v411&int32(4097) == int32(0) {
																																																																										if v407 != int32(11) {
																																																																											if l0 == int32(50814) {
																																																																												return int32(50814)
																																																																											} else {
																																																																												return int32(41280)
																																																																											}
																																																																										} else {
																																																																											return int32(50814)
																																																																										}
																																																																									} else {
																																																																										v422 = int32(63942)
																																																																										return v422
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
																																								default:
																																									if l0 == int32(41566) {
																																										v422 = v217
																																										return v422
																																									} else {
																																										if base.Ui32((l0+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
																																											v422 = v217
																																											return v422
																																										} else {
																																											if base.Ui32((l0+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
																																												v422 = v217
																																												return v422
																																											} else {
																																												v234 = int32(49269)
																																												if base.Ui32((l0+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
																																													v422 = v234
																																													return v422
																																												} else {
																																													if base.Ui32((l0+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
																																														v422 = v234
																																														return v422
																																													} else {
																																														v247 = int32(49743)
																																														if base.Ui32((l0+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
																																															v422 = v247
																																															return v422
																																														} else {
																																															if base.Ui32((l0+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
																																																v422 = v247
																																																return v422
																																															} else {
																																																v260 = int32(50015)
																																																if base.Ui32((l0+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
																																																	v422 = v260
																																																	return v422
																																																} else {
																																																	if base.Ui32((l0+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
																																																		v422 = v260
																																																		return v422
																																																	} else {
																																																		v273 = int32(50261)
																																																		if base.Ui32((l0+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
																																																			v422 = v273
																																																			return v422
																																																		} else {
																																																			if base.Ui32((l0+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
																																																				v422 = v273
																																																				return v422
																																																			} else {
																																																				v286 = int32(50391)
																																																				if base.Ui32((l0+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
																																																					v422 = v286
																																																					return v422
																																																				} else {
																																																					if base.Ui32((l0+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
																																																						v422 = v286
																																																						return v422
																																																					} else {
																																																						v299 = int32(50539)
																																																						if base.Ui32((l0+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
																																																							v422 = v299
																																																							return v422
																																																						} else {
																																																							if base.Ui32((l0+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
																																																								v422 = v299
																																																								return v422
																																																							} else {
																																																								v312 = int32(50632)
																																																								if base.Ui32((l0+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
																																																									v422 = v312
																																																									return v422
																																																								} else {
																																																									if base.Ui32((l0+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
																																																										v422 = v312
																																																										return v422
																																																									} else {
																																																										v325 = int32(50673)
																																																										if base.Ui32((l0+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
																																																											v422 = v325
																																																											return v422
																																																										} else {
																																																											if base.Ui32((l0+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
																																																												v422 = v325
																																																												return v422
																																																											} else {
																																																												v338 = int32(50773)
																																																												if base.Ui32((l0+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
																																																													v422 = v338
																																																													return v422
																																																												} else {
																																																													if base.Ui32((l0+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
																																																														v422 = v338
																																																														return v422
																																																													} else {
																																																														v351 = int32(50789)
																																																														if base.Ui32((l0+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
																																																															v422 = v351
																																																															return v422
																																																														} else {
																																																															if base.Ui32((l0+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
																																																																v422 = v351
																																																																return v422
																																																															} else {
																																																																v364 = int32(50796)
																																																																if base.Ui32((l0+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
																																																																	v422 = v364
																																																																	return v422
																																																																} else {
																																																																	if base.Ui32((l0+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
																																																																		v422 = v364
																																																																		return v422
																																																																	} else {
																																																																		v377 = int32(50806)
																																																																		if base.Ui32((l0+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
																																																																			v422 = v377
																																																																			return v422
																																																																		} else {
																																																																			if base.Ui32((l0+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
																																																																				v422 = v377
																																																																				return v422
																																																																			} else {
																																																																				v390 = int32(50809)
																																																																				if base.Ui32(l0-int32(63943)) < base.Ui32(int32(5)) {
																																																																					v422 = v390
																																																																					return v422
																																																																				} else {
																																																																					if base.Ui32(l0-int32(50809)) < base.Ui32(int32(4)) {
																																																																						v422 = v390
																																																																						return v422
																																																																					} else {
																																																																						v399 = int32(50813)
																																																																						if l0 == v399 {
																																																																							v422 = v399
																																																																							return v422
																																																																						} else {
																																																																							if l0&int32(65532) == int32(63948) {
																																																																								v422 = v399
																																																																								return v422
																																																																							} else {
																																																																								v407 = l0 - int32(63942)
																																																																								if base.Ui32(int32(15)) < base.Ui32(v407) {
																																																																									if l0 == int32(50814) {
																																																																										return int32(50814)
																																																																									} else {
																																																																										return int32(41280)
																																																																									}
																																																																								} else {
																																																																									v411 = int32(1) << (uint(v407) % 32)
																																																																									if v411&int32(58368) != 0 {
																																																																										return l0
																																																																									} else {
																																																																										if v411&int32(4097) == int32(0) {
																																																																											if v407 != int32(11) {
																																																																												if l0 == int32(50814) {
																																																																													return int32(50814)
																																																																												} else {
																																																																													return int32(41280)
																																																																												}
																																																																											} else {
																																																																												return int32(50814)
																																																																											}
																																																																										} else {
																																																																											v422 = int32(63942)
																																																																											return v422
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
																																								}
																																							}
																																						}
																																					}
																																				}
																																			}
																																		}
																																	}
																																}
																															default:
																																if l0 == int32(50849) {
																																	v422 = v168
																																	return v422
																																} else {
																																	if base.Ui32((l0+int32(18749))&int32(65535)) < base.Ui32(int32(745)) {
																																		v422 = v168
																																		return v422
																																	} else {
																																		if base.Ui32((l0+int32(9039))&int32(65535)) < base.Ui32(int32(1087)) {
																																			v422 = v168
																																			return v422
																																		} else {
																																			v187 = int32(47532)
																																			if base.Ui32((l0+int32(7952))&int32(65535)) < base.Ui32(int32(1014)) {
																																				v422 = v187
																																				return v422
																																			} else {
																																				if l0 == int32(63964) {
																																					v422 = v187
																																					return v422
																																				} else {
																																					if base.Ui32((l0+int32(18004))&int32(65535)) < base.Ui32(int32(585)) {
																																						v422 = v187
																																						return v422
																																					} else {
																																						v202 = int32(48117)
																																						if base.Ui32((l0+int32(6938))&int32(65535)) < base.Ui32(int32(1038)) {
																																							v422 = v202
																																							return v422
																																						} else {
																																							if l0 == int32(41569) {
																																								v422 = v202
																																								return v422
																																							} else {
																																								if base.Ui32((l0+int32(17419))&int32(65535)) < base.Ui32(int32(690)) {
																																									v422 = v202
																																									return v422
																																								} else {
																																									v217 = int32(48807)
																																									switch l0 - int32(63959) {
																																									case 0, 2:
																																										v422 = v217
																																										return v422
																																									case 1:
																																										if base.Ui32((l0+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
																																											v422 = v217
																																											return v422
																																										} else {
																																											if base.Ui32((l0+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
																																												v422 = v217
																																												return v422
																																											} else {
																																												v234 = int32(49269)
																																												if base.Ui32((l0+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
																																													v422 = v234
																																													return v422
																																												} else {
																																													if base.Ui32((l0+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
																																														v422 = v234
																																														return v422
																																													} else {
																																														v247 = int32(49743)
																																														if base.Ui32((l0+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
																																															v422 = v247
																																															return v422
																																														} else {
																																															if base.Ui32((l0+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
																																																v422 = v247
																																																return v422
																																															} else {
																																																v260 = int32(50015)
																																																if base.Ui32((l0+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
																																																	v422 = v260
																																																	return v422
																																																} else {
																																																	if base.Ui32((l0+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
																																																		v422 = v260
																																																		return v422
																																																	} else {
																																																		v273 = int32(50261)
																																																		if base.Ui32((l0+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
																																																			v422 = v273
																																																			return v422
																																																		} else {
																																																			if base.Ui32((l0+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
																																																				v422 = v273
																																																				return v422
																																																			} else {
																																																				v286 = int32(50391)
																																																				if base.Ui32((l0+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
																																																					v422 = v286
																																																					return v422
																																																				} else {
																																																					if base.Ui32((l0+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
																																																						v422 = v286
																																																						return v422
																																																					} else {
																																																						v299 = int32(50539)
																																																						if base.Ui32((l0+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
																																																							v422 = v299
																																																							return v422
																																																						} else {
																																																							if base.Ui32((l0+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
																																																								v422 = v299
																																																								return v422
																																																							} else {
																																																								v312 = int32(50632)
																																																								if base.Ui32((l0+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
																																																									v422 = v312
																																																									return v422
																																																								} else {
																																																									if base.Ui32((l0+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
																																																										v422 = v312
																																																										return v422
																																																									} else {
																																																										v325 = int32(50673)
																																																										if base.Ui32((l0+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
																																																											v422 = v325
																																																											return v422
																																																										} else {
																																																											if base.Ui32((l0+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
																																																												v422 = v325
																																																												return v422
																																																											} else {
																																																												v338 = int32(50773)
																																																												if base.Ui32((l0+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
																																																													v422 = v338
																																																													return v422
																																																												} else {
																																																													if base.Ui32((l0+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
																																																														v422 = v338
																																																														return v422
																																																													} else {
																																																														v351 = int32(50789)
																																																														if base.Ui32((l0+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
																																																															v422 = v351
																																																															return v422
																																																														} else {
																																																															if base.Ui32((l0+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
																																																																v422 = v351
																																																																return v422
																																																															} else {
																																																																v364 = int32(50796)
																																																																if base.Ui32((l0+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
																																																																	v422 = v364
																																																																	return v422
																																																																} else {
																																																																	if base.Ui32((l0+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
																																																																		v422 = v364
																																																																		return v422
																																																																	} else {
																																																																		v377 = int32(50806)
																																																																		if base.Ui32((l0+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
																																																																			v422 = v377
																																																																			return v422
																																																																		} else {
																																																																			if base.Ui32((l0+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
																																																																				v422 = v377
																																																																				return v422
																																																																			} else {
																																																																				v390 = int32(50809)
																																																																				if base.Ui32(l0-int32(63943)) < base.Ui32(int32(5)) {
																																																																					v422 = v390
																																																																					return v422
																																																																				} else {
																																																																					if base.Ui32(l0-int32(50809)) < base.Ui32(int32(4)) {
																																																																						v422 = v390
																																																																						return v422
																																																																					} else {
																																																																						v399 = int32(50813)
																																																																						if l0 == v399 {
																																																																							v422 = v399
																																																																							return v422
																																																																						} else {
																																																																							if l0&int32(65532) == int32(63948) {
																																																																								v422 = v399
																																																																								return v422
																																																																							} else {
																																																																								v407 = l0 - int32(63942)
																																																																								if base.Ui32(int32(15)) < base.Ui32(v407) {
																																																																									if l0 == int32(50814) {
																																																																										return int32(50814)
																																																																									} else {
																																																																										return int32(41280)
																																																																									}
																																																																								} else {
																																																																									v411 = int32(1) << (uint(v407) % 32)
																																																																									if v411&int32(58368) != 0 {
																																																																										return l0
																																																																									} else {
																																																																										if v411&int32(4097) == int32(0) {
																																																																											if v407 != int32(11) {
																																																																												if l0 == int32(50814) {
																																																																													return int32(50814)
																																																																												} else {
																																																																													return int32(41280)
																																																																												}
																																																																											} else {
																																																																												return int32(50814)
																																																																											}
																																																																										} else {
																																																																											v422 = int32(63942)
																																																																											return v422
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
																																									default:
																																										if l0 == int32(41566) {
																																											v422 = v217
																																											return v422
																																										} else {
																																											if base.Ui32((l0+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
																																												v422 = v217
																																												return v422
																																											} else {
																																												if base.Ui32((l0+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
																																													v422 = v217
																																													return v422
																																												} else {
																																													v234 = int32(49269)
																																													if base.Ui32((l0+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
																																														v422 = v234
																																														return v422
																																													} else {
																																														if base.Ui32((l0+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
																																															v422 = v234
																																															return v422
																																														} else {
																																															v247 = int32(49743)
																																															if base.Ui32((l0+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
																																																v422 = v247
																																																return v422
																																															} else {
																																																if base.Ui32((l0+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
																																																	v422 = v247
																																																	return v422
																																																} else {
																																																	v260 = int32(50015)
																																																	if base.Ui32((l0+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
																																																		v422 = v260
																																																		return v422
																																																	} else {
																																																		if base.Ui32((l0+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
																																																			v422 = v260
																																																			return v422
																																																		} else {
																																																			v273 = int32(50261)
																																																			if base.Ui32((l0+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
																																																				v422 = v273
																																																				return v422
																																																			} else {
																																																				if base.Ui32((l0+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
																																																					v422 = v273
																																																					return v422
																																																				} else {
																																																					v286 = int32(50391)
																																																					if base.Ui32((l0+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
																																																						v422 = v286
																																																						return v422
																																																					} else {
																																																						if base.Ui32((l0+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
																																																							v422 = v286
																																																							return v422
																																																						} else {
																																																							v299 = int32(50539)
																																																							if base.Ui32((l0+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
																																																								v422 = v299
																																																								return v422
																																																							} else {
																																																								if base.Ui32((l0+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
																																																									v422 = v299
																																																									return v422
																																																								} else {
																																																									v312 = int32(50632)
																																																									if base.Ui32((l0+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
																																																										v422 = v312
																																																										return v422
																																																									} else {
																																																										if base.Ui32((l0+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
																																																											v422 = v312
																																																											return v422
																																																										} else {
																																																											v325 = int32(50673)
																																																											if base.Ui32((l0+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
																																																												v422 = v325
																																																												return v422
																																																											} else {
																																																												if base.Ui32((l0+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
																																																													v422 = v325
																																																													return v422
																																																												} else {
																																																													v338 = int32(50773)
																																																													if base.Ui32((l0+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
																																																														v422 = v338
																																																														return v422
																																																													} else {
																																																														if base.Ui32((l0+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
																																																															v422 = v338
																																																															return v422
																																																														} else {
																																																															v351 = int32(50789)
																																																															if base.Ui32((l0+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
																																																																v422 = v351
																																																																return v422
																																																															} else {
																																																																if base.Ui32((l0+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
																																																																	v422 = v351
																																																																	return v422
																																																																} else {
																																																																	v364 = int32(50796)
																																																																	if base.Ui32((l0+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
																																																																		v422 = v364
																																																																		return v422
																																																																	} else {
																																																																		if base.Ui32((l0+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
																																																																			v422 = v364
																																																																			return v422
																																																																		} else {
																																																																			v377 = int32(50806)
																																																																			if base.Ui32((l0+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
																																																																				v422 = v377
																																																																				return v422
																																																																			} else {
																																																																				if base.Ui32((l0+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
																																																																					v422 = v377
																																																																					return v422
																																																																				} else {
																																																																					v390 = int32(50809)
																																																																					if base.Ui32(l0-int32(63943)) < base.Ui32(int32(5)) {
																																																																						v422 = v390
																																																																						return v422
																																																																					} else {
																																																																						if base.Ui32(l0-int32(50809)) < base.Ui32(int32(4)) {
																																																																							v422 = v390
																																																																							return v422
																																																																						} else {
																																																																							v399 = int32(50813)
																																																																							if l0 == v399 {
																																																																								v422 = v399
																																																																								return v422
																																																																							} else {
																																																																								if l0&int32(65532) == int32(63948) {
																																																																									v422 = v399
																																																																									return v422
																																																																								} else {
																																																																									v407 = l0 - int32(63942)
																																																																									if base.Ui32(int32(15)) < base.Ui32(v407) {
																																																																										if l0 == int32(50814) {
																																																																											return int32(50814)
																																																																										} else {
																																																																											return int32(41280)
																																																																										}
																																																																									} else {
																																																																										v411 = int32(1) << (uint(v407) % 32)
																																																																										if v411&int32(58368) != 0 {
																																																																											return l0
																																																																										} else {
																																																																											if v411&int32(4097) == int32(0) {
																																																																												if v407 != int32(11) {
																																																																													if l0 == int32(50814) {
																																																																														return int32(50814)
																																																																													} else {
																																																																														return int32(41280)
																																																																													}
																																																																												} else {
																																																																													return int32(50814)
																																																																												}
																																																																											} else {
																																																																												v422 = int32(63942)
																																																																												return v422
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
							}
						}
					}
				}
			}
		}
	}
}
func F_bmove_upp(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	if l2 == int32(0) {
	} else {
		if base.Ui32(l2) < base.Ui32(int32(16)) {
			v45 = l0
			v46 = l1
			v50 = l2
			v56 = v50 & int32(3)
			if v56 != 0 {
				v59 = v45
				v60 = v46
				v62 = v56
				for {
					v67 = int32(1)
					v68 = v59 - v67
					v70 = v60 - v67
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v71)
					v74 = v62 - v67
					if v74 != 0 {
						v59 = v68
						v60 = v70
						v62 = v74
						continue
					} else {
						break
					}
					break
				}
				v75 = v68
				v76 = v70
				v80 = v50 & int32(-4)
			} else {
				v75 = v45
				v76 = v46
				v80 = v50
			}
			if base.Ui32(v50-int32(1)) < base.Ui32(int32(3)) {
			} else {
				v85 = int32(4)
				v92 = v75 - v85
				v93 = v76 - v85
				v94 = v80
				for {
					v97 = int32(3)
					v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v97)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v97)), 0, 1))) = uint8(v101)
					v103 = int32(2)
					v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v103)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v103)), 0, 1))) = uint8(v107)
					v109 = int32(1)
					v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v109)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v109)), 0, 1))) = uint8(v113)
					v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v115)
					v117 = int32(4)
					v122 = v94 - v117
					if v122 != 0 {
						v92 = v92 - v117
						v93 = v93 - v117
						v94 = v122
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(int32(-16)) < base.Ui32(l0-l1) {
				v45 = l0
				v46 = l1
				v50 = l2
				v56 = v50 & int32(3)
				if v56 != 0 {
					v59 = v45
					v60 = v46
					v62 = v56
					for {
						v67 = int32(1)
						v68 = v59 - v67
						v70 = v60 - v67
						v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v71)
						v74 = v62 - v67
						if v74 != 0 {
							v59 = v68
							v60 = v70
							v62 = v74
							continue
						} else {
							break
						}
						break
					}
					v75 = v68
					v76 = v70
					v80 = v50 & int32(-4)
				} else {
					v75 = v45
					v76 = v46
					v80 = v50
				}
				if base.Ui32(v50-int32(1)) < base.Ui32(int32(3)) {
				} else {
					v85 = int32(4)
					v92 = v75 - v85
					v93 = v76 - v85
					v94 = v80
					for {
						v97 = int32(3)
						v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v97)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v97)), 0, 1))) = uint8(v101)
						v103 = int32(2)
						v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v103)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v103)), 0, 1))) = uint8(v107)
						v109 = int32(1)
						v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v109)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v109)), 0, 1))) = uint8(v113)
						v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v115)
						v117 = int32(4)
						v122 = v94 - v117
						if v122 != 0 {
							v92 = v92 - v117
							v93 = v93 - v117
							v94 = v122
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v16 = int32(16)
				v23 = l2 & int32(-16)
				v29 = l1 - v16
				v30 = l0 - v16
				v33 = v23
				for {
					v34 = int32(0)
					base.Simd_p_fx0(m, v29, v30)
					v38 = int32(16)
					v43 = v33 - v38
					if v43 != 0 {
						v29 = v29 - v38
						v30 = v30 - v38
						v33 = v43
						continue
					} else {
						break
					}
					break
				}
				if l2 == v23 {
				} else {
					v45 = l0 - v23
					v46 = l1 - v23
					v50 = l2 & int32(15)
					v56 = v50 & int32(3)
					if v56 != 0 {
						v59 = v45
						v60 = v46
						v62 = v56
						for {
							v67 = int32(1)
							v68 = v59 - v67
							v70 = v60 - v67
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v71)
							v74 = v62 - v67
							if v74 != 0 {
								v59 = v68
								v60 = v70
								v62 = v74
								continue
							} else {
								break
							}
							break
						}
						v75 = v68
						v76 = v70
						v80 = v50 & int32(-4)
					} else {
						v75 = v45
						v76 = v46
						v80 = v50
					}
					if base.Ui32(v50-int32(1)) < base.Ui32(int32(3)) {
					} else {
						v85 = int32(4)
						v92 = v75 - v85
						v93 = v76 - v85
						v94 = v80
						for {
							v97 = int32(3)
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v97)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v97)), 0, 1))) = uint8(v101)
							v103 = int32(2)
							v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v103)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v103)), 0, 1))) = uint8(v107)
							v109 = int32(1)
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v109)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v109)), 0, 1))) = uint8(v113)
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v115)
							v117 = int32(4)
							v122 = v94 - v117
							if v122 != 0 {
								v92 = v92 - v117
								v93 = v93 - v117
								v94 = v122
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		}
	}
	return
}
func F_btowc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = l0 & int32(255)
	if base.Ui32(int32(128)) <= base.Ui32(v4) {
		v7 = int32(-1)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
		if v13 != 0 {
			v14 = v7
		} else {
			v14 = base.I32_extend8_s(l0) & int32(57343)
		}
		if l0 == int32(-1) {
			v17 = v7
		} else {
			v17 = v14
		}
		v18 = v17
	} else {
		v18 = v4
	}
	return v18
}
