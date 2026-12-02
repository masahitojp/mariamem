package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v323 int64
	_ = v323
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int64
	_ = v452
	var v467 int32
	_ = v467
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v607 int32
	_ = v607
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v769 int32
	_ = v769
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v20 = int32(18737200)
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8))) = v21 + base.I64_extend_i32_u(l2)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(int32(2)) <= base.Ui32(v27) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v769
L2:
	;
	v30 = l0
	v34 = v4
	v35 = v27
	v40 = v4
	v41 = v4
	v42 = v4
	goto L5
L3:
	;
	goto L4
L4:
	;
	v769 = int32(0)
	goto L1
L5:
	;
	v45 = v35 & int32(112)
	if v45 == int32(96) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v48 = F__ZL11log_unknownv(m)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v54 = v17 + int32(12)
	v57 = v30 + int32(1)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v60 = v58 & int32(15)
	if v60 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	return int32(0)
L11:
	;
	if v48 != 0 {
		v769 = v48
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	if v42&base.B2i32(v35<<(uint(int32(24))%32) < int32(0)) != 0 {
		goto L28
	} else {
		goto L29
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v60
	v83 = v57
	goto L13
L15:
	;
	goto L16
L16:
	;
	v62 = F__ZL18mlog_decode_varintPKh(m, v57)
	mBase = m.M
	v63 = int32(-1)
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v64 == int32(255) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v74 = v63
	goto L19
L18:
	;
	v74 = base.I32_clz((v64^v63)<<(uint(int32(24))%32)) + int32(1)
	goto L19
L19:
	;
	v76 = v74 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v62 - v76 + int32(15)
	v83 = v76 + v57
	goto L13
L20:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v747 = v736 + v746
	v748 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 0, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v748) {
		v30 = v747
		v34 = v738
		v35 = v748
		v40 = v742
		v41 = v743
		v42 = v744
		goto L5
	} else {
		goto L194
	}
L21:
	;
	v731 = int32(1)
	v733 = F__ZL20log_record_corruptedv(m)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L10
	} else {
		goto L192
	}
L22:
	;
	v717 = F__ZL21log_page_id_corruptedv(m)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L10
	} else {
		goto L190
	}
L23:
	;
	v736 = v704
	v738 = v705 + v706
	v742 = v309
	v743 = v310
	v744 = v324
	goto L20
L24:
	;
	v493 = int32(-1)
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	if v494 == int32(255) {
		goto L138
	} else {
		goto L139
	}
L25:
	;
	goto L132
L26:
	;
	if v306 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L27:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v305 = v83
	v306 = v303
	v307 = v34
	v309 = v40
	v310 = v41
	v311 = int32(0)
	goto L26
L28:
	;
	if base.Ui32(int32(16)) < base.Ui32(v45) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v91 = int32(-1)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v92 == int32(255) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v721 = v83
	v727 = v40
	v728 = v41
	goto L21
L32:
	;
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v120 = v118 & int32(255)
	if int32(0) <= v118 {
		v186 = v120
		goto L43
	} else {
		goto L44
	}
L33:
	;
	v102 = v91
	goto L35
L34:
	;
	v102 = base.I32_clz((v92^v91)<<(uint(int32(24))%32)) + int32(1)
	goto L35
L35:
	;
	if base.Ui32(v102) <= base.Ui32(int32(5)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v107 = v102 & int32(255)
	if base.Ui32(v107) < base.Ui32(v105) {
		goto L32
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if v35&int32(255) != int32(241) {
		v711 = v83
		v715 = v40
		v716 = v41
		goto L22
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	if v92 != 0 {
		v711 = v83
		v715 = v40
		v716 = v41
		goto L22
	} else {
		goto L41
	}
L41:
	;
	v736 = v83
	v738 = int32(0)
	v742 = v40
	v743 = v41
	v744 = v42
	goto L20
L42:
	;
	if v190 == int32(-1) {
		goto L58
	} else {
		goto L59
	}
L43:
	;
	v190 = v186
	goto L42
L44:
	;
	if base.Ui32(v118) <= base.Ui32(int32(-65)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))))
	v190 = v125 | v120<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L42
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v118) <= base.Ui32(int32(-33)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2, 1))))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))))
	v190 = v135 | v120<<(uint(int32(16))%32)&int32(2031616) | v141<<(uint(int32(8))%32) + int32(16512)
	goto L42
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v118) <= base.Ui32(int32(-17)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 3, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2, 1))))
	v190 = v149 | (v120<<(uint(int32(24))%32)&int32(251658240) | v154<<(uint(int32(16))%32)) | v159<<(uint(int32(8))%32) + int32(2113664)
	goto L42
L52:
	;
	goto L53
L53:
	;
	if v118 != int32(-16) {
		v186 = int32(-1)
		goto L43
	} else {
		goto L54
	}
L54:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 4)))
	v175 = int32(8)
	v179 = int32(base.Ui32((v169^base.I32_rotr(v169, int32(16)))&int32(-16711936))>>(uint(v175)%32)) ^ base.I32_rotr(v169, v175)
	v181 = v179 + int32(270549120)
	if base.Ui32(v181) < base.Ui32(v179) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v183 = int32(-1)
	goto L57
L56:
	;
	v183 = v181
	goto L57
L57:
	;
	v186 = v183
	goto L43
L58:
	;
	v711 = v83
	v715 = v40
	v716 = int32(-1)
	goto L22
L59:
	;
	goto L60
L60:
	;
	v194 = v105 - v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v194
	v196 = int32(-1)
	v197 = v83 + v107
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	if v198 == int32(255) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v208 = v196
	goto L63
L62:
	;
	v208 = base.I32_clz((v198^v196)<<(uint(int32(24))%32)) + int32(1)
	goto L63
L63:
	;
	if base.Ui32(int32(5)) < base.Ui32(v208) {
		v711 = v197
		v715 = v40
		v716 = v190
		goto L22
	} else {
		goto L64
	}
L64:
	;
	v212 = v208 & int32(255)
	if base.Ui32(v194) < base.Ui32(v212) {
		v711 = v197
		v715 = v40
		v716 = v190
		goto L22
	} else {
		goto L65
	}
L65:
	;
	v216 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	v218 = v216 & int32(255)
	if int32(0) <= v216 {
		v284 = v218
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v288 == int32(-1) {
		goto L82
	} else {
		goto L83
	}
L67:
	;
	v288 = v284
	goto L66
L68:
	;
	if base.Ui32(v216) <= base.Ui32(int32(-65)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 1, 1))))
	v288 = v223 | v218<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L66
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(v216) <= base.Ui32(int32(-33)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2, 1))))
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 1, 1))))
	v288 = v233 | v218<<(uint(int32(16))%32)&int32(2031616) | v239<<(uint(int32(8))%32) + int32(16512)
	goto L66
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(v216) <= base.Ui32(int32(-17)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 3, 1))))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 1, 1))))
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2, 1))))
	v288 = v247 | (v218<<(uint(int32(24))%32)&int32(251658240) | v252<<(uint(int32(16))%32)) | v257<<(uint(int32(8))%32) + int32(2113664)
	goto L66
L76:
	;
	goto L77
L77:
	;
	if v216 != int32(-16) {
		v284 = int32(-1)
		goto L67
	} else {
		goto L78
	}
L78:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 1, 4)))
	v273 = int32(8)
	v277 = int32(base.Ui32((v267^base.I32_rotr(v267, int32(16)))&int32(-16711936))>>(uint(v273)%32)) ^ base.I32_rotr(v267, v273)
	v279 = v277 + int32(270549120)
	if base.Ui32(v279) < base.Ui32(v277) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v281 = int32(-1)
	goto L81
L80:
	;
	v281 = v279
	goto L81
L81:
	;
	v284 = v281
	goto L67
L82:
	;
	v711 = v197
	v715 = int32(-1)
	v716 = v190
	goto L22
L83:
	;
	goto L84
L84:
	;
	v292 = v194 - v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v292
	v294 = v197 + v212
	v295 = int32(0)
	if base.I32_extend8_s(v35) < v295 {
		goto L25
	} else {
		goto L85
	}
L85:
	;
	v305 = v294
	v306 = v292
	v307 = v295
	v309 = v288
	v310 = v190
	v311 = base.B2i32(v190&int32(-2) == int32(-16))
	goto L26
L86:
	;
	v323 = base.I64_extend_i32_u(v309) | base.I64_extend_i32_u(v310)<<(uint(int64(32))%64)
	v324 = int32(1)
	switch int32(base.Ui32(v45)>>(uint(int32(4))%32)) - v324 {
	case 0:
		goto L92
	case 1, 5, 6:
		v736 = v305
		v738 = v307
		v742 = v309
		v743 = v310
		v744 = v324
		goto L20
	case 2, 3, 4:
		goto L90
	default:
		v331 = v324
		goto L91
	}
L87:
	;
	if v311 != 0 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v315) < base.Ui32(v306-v30+v305) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L89
	}
L89:
	;
	goto L86
L90:
	;
	if v311|v309 != 0 {
		v736 = v305
		v738 = v307
		v742 = v309
		v743 = v310
		v744 = v324
		goto L20
	} else {
		goto L96
	}
L91:
	;
	if v306 != 0 {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L93
	}
L92:
	;
	v331 = int32(24)
	goto L91
L93:
	;
	F__ZL23store_freed_or_init_rec9page_id_tb(m, v323, base.B2i32(v45 == int32(0)))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L10
	} else {
		goto L94
	}
L94:
	;
	F__ZN10recv_sys_t10parse_initE9page_id_t(m, v323)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L10
	} else {
		goto L95
	}
L95:
	;
	v736 = v305
	v738 = v331
	v742 = v309
	v743 = v310
	v744 = v324
	goto L20
L96:
	;
	if v306 == int32(0) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L97
	}
L97:
	;
	if v307 == int32(1) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L98
	}
L98:
	;
	if v311 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v345 = int32(-1)
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	if v346 == int32(255) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L101
L101:
	;
	if v45 != int32(48) {
		v488 = v305
		v489 = v306
		v490 = v307
		goto L24
	} else {
		goto L131
	}
L102:
	;
	v356 = v345
	goto L104
L103:
	;
	v356 = base.I32_clz((v346^v345)<<(uint(int32(24))%32)) + int32(1)
	goto L104
L104:
	;
	if base.Ui32(int32(3)) < base.Ui32(v356) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L105
	}
L105:
	;
	v360 = v356 & int32(255)
	if base.Ui32(v306) <= base.Ui32(v360) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L106
	}
L106:
	;
	v364 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	v366 = v364 & int32(255)
	if int32(0) <= v364 {
		v432 = v366
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v438) <= base.Ui32(v436) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L123
	}
L108:
	;
	v436 = v432
	goto L107
L109:
	;
	if base.Ui32(v364) <= base.Ui32(int32(-65)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 1))))
	v436 = v371 | v366<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L107
L111:
	;
	goto L112
L112:
	;
	if base.Ui32(v364) <= base.Ui32(int32(-33)) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 2, 1))))
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 1))))
	v436 = v381 | v366<<(uint(int32(16))%32)&int32(2031616) | v387<<(uint(int32(8))%32) + int32(16512)
	goto L107
L114:
	;
	goto L115
L115:
	;
	if base.Ui32(v364) <= base.Ui32(int32(-17)) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 3, 1))))
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 1))))
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 2, 1))))
	v436 = v395 | (v366<<(uint(int32(24))%32)&int32(251658240) | v400<<(uint(int32(16))%32)) | v405<<(uint(int32(8))%32) + int32(2113664)
	goto L107
L117:
	;
	goto L118
L118:
	;
	if v364 != int32(-16) {
		v432 = int32(-1)
		goto L108
	} else {
		goto L119
	}
L119:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 4)))
	v421 = int32(8)
	v425 = int32(base.Ui32((v415^base.I32_rotr(v415, int32(16)))&int32(-16711936))>>(uint(v421)%32)) ^ base.I32_rotr(v415, v421)
	v427 = v425 + int32(270549120)
	if base.Ui32(v427) < base.Ui32(v425) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v429 = int32(-1)
	goto L122
L121:
	;
	v429 = v427
	goto L122
L122:
	;
	v432 = v429
	goto L108
L123:
	;
	v440 = v307 + v436
	if base.Ui32(v440) < base.Ui32(int32(8)) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L124
	}
L124:
	;
	if base.Ui32(v438) <= base.Ui32(v440) {
		v721 = v305
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L125
	}
L125:
	;
	v444 = v306 - v360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v444
	v446 = v360 + v305
	if v45 != int32(48) {
		v488 = v446
		v489 = v444
		v490 = v440
		goto L24
	} else {
		goto L126
	}
L126:
	;
	v449 = v444 + v440
	if base.Ui32(v438) < base.Ui32(v449) {
		v721 = v446
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L127
	}
L127:
	;
	if v309 != 0 {
		v704 = v446
		v705 = v444
		v706 = v440
		goto L23
	} else {
		goto L128
	}
L128:
	;
	v452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8)))
	if v452 == int64(0) {
		v704 = v446
		v705 = v444
		v706 = v440
		goto L23
	} else {
		goto L129
	}
L129:
	;
	F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb(m, v323, v446-v440, base.B2i32(base.Ui32(v440) < base.Ui32(int32(47)))&base.B2i32(base.Ui32(int32(49)) < base.Ui32(v449)), base.B2i32(base.Ui32(v440) < base.Ui32(int32(55)))&base.B2i32(base.Ui32(int32(57)) < base.Ui32(v449)))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L10
	} else {
		goto L130
	}
L130:
	;
	v736 = v446
	v738 = v444 + v440
	v742 = v309
	v743 = v310
	v744 = v324
	goto L20
L131:
	;
	v704 = v305
	v705 = v306
	v706 = v307
	goto L23
L132:
	;
	v478 = F__ZL14log_parse_file9page_id_tbhPKhj(m, base.I64_extend_i32_u(v288)|base.I64_extend_i32_u(v190)<<(uint(int64(32))%64), l1, v35&int32(255), v294, v292)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	if v478 != 0 {
		v769 = v478
		goto L1
	} else {
		goto L137
	}
L134:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L10
	} else {
		goto L136
	}
L135:
	;
	goto L133
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	v736 = v294
	v738 = v295
	v742 = v288
	v743 = v190
	v744 = int32(0)
	goto L20
L138:
	;
	v504 = v493
	goto L140
L139:
	;
	v504 = base.I32_clz((v494^v493)<<(uint(int32(24))%32)) + int32(1)
	goto L140
L140:
	;
	if base.Ui32(int32(3)) < base.Ui32(v504) {
		v721 = v488
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L141
	}
L141:
	;
	v508 = v504 & int32(255)
	if base.Ui32(v489) < base.Ui32(v508) {
		v721 = v488
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L142
	}
L142:
	;
	v512 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	v514 = v512 & int32(255)
	if int32(0) <= v512 {
		v580 = v514
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v311|base.B2i32(base.Ui32(v587) < base.Ui32(v584+v490)) != 0 {
		v721 = v488
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L159
	}
L144:
	;
	v584 = v580
	goto L143
L145:
	;
	if base.Ui32(v512) <= base.Ui32(int32(-65)) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1, 1))))
	v584 = v519 | v514<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L143
L147:
	;
	goto L148
L148:
	;
	if base.Ui32(v512) <= base.Ui32(int32(-33)) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 2, 1))))
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1, 1))))
	v584 = v529 | v514<<(uint(int32(16))%32)&int32(2031616) | v535<<(uint(int32(8))%32) + int32(16512)
	goto L143
L150:
	;
	goto L151
L151:
	;
	if base.Ui32(v512) <= base.Ui32(int32(-17)) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 3, 1))))
	v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1, 1))))
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 2, 1))))
	v584 = v543 | (v514<<(uint(int32(24))%32)&int32(251658240) | v548<<(uint(int32(16))%32)) | v553<<(uint(int32(8))%32) + int32(2113664)
	goto L143
L153:
	;
	goto L154
L154:
	;
	if v512 != int32(-16) {
		v580 = int32(-1)
		goto L144
	} else {
		goto L155
	}
L155:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1, 4)))
	v569 = int32(8)
	v573 = int32(base.Ui32((v563^base.I32_rotr(v563, int32(16)))&int32(-16711936))>>(uint(v569)%32)) ^ base.I32_rotr(v563, v569)
	v575 = v573 + int32(270549120)
	if base.Ui32(v575) < base.Ui32(v573) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v577 = int32(-1)
	goto L158
L157:
	;
	v577 = v575
	goto L158
L158:
	;
	v580 = v577
	goto L144
L159:
	;
	v590 = v489 - v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v590
	v592 = v508 + v488
	if v45 == int32(64) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	if base.Ui32(v584) < base.Ui32(v590) {
		v721 = v592
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v596 = int32(-1)
	v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 1))))
	if v597 == int32(255) {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v704 = v592
	v705 = v590
	v706 = v490
	goto L23
L164:
	;
	v607 = v596
	goto L166
L165:
	;
	v607 = base.I32_clz((v597^v596)<<(uint(int32(24))%32)) + int32(1)
	goto L166
L166:
	;
	if base.Ui32(int32(3)) < base.Ui32(v607) {
		v721 = v592
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L167
	}
L167:
	;
	if v590 != v607&int32(255) {
		v721 = v592
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L168
	}
L168:
	;
	v615 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 1))))
	v617 = v615 & int32(255)
	if int32(0) <= v615 {
		v683 = v617
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v688 = int32(1)
	v689 = int32(base.Ui32(v687) >> (uint(v688) % 32))
	if v687&v688 != 0 {
		goto L185
	} else {
		goto L186
	}
L170:
	;
	v687 = v683
	goto L169
L171:
	;
	if base.Ui32(v615) <= base.Ui32(int32(-65)) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 1, 1))))
	v687 = v622 | v617<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L169
L173:
	;
	goto L174
L174:
	;
	if base.Ui32(v615) <= base.Ui32(int32(-33)) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 2, 1))))
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 1, 1))))
	v687 = v632 | v617<<(uint(int32(16))%32)&int32(2031616) | v638<<(uint(int32(8))%32) + int32(16512)
	goto L169
L176:
	;
	goto L177
L177:
	;
	if base.Ui32(v615) <= base.Ui32(int32(-17)) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 3, 1))))
	v651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 1, 1))))
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 2, 1))))
	v687 = v646 | (v617<<(uint(int32(24))%32)&int32(251658240) | v651<<(uint(int32(16))%32)) | v656<<(uint(int32(8))%32) + int32(2113664)
	goto L169
L179:
	;
	goto L180
L180:
	;
	if v615 != int32(-16) {
		v683 = int32(-1)
		goto L170
	} else {
		goto L181
	}
L181:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 1, 4)))
	v672 = int32(8)
	v676 = int32(base.Ui32((v666^base.I32_rotr(v666, int32(16)))&int32(-16711936))>>(uint(v672)%32)) ^ base.I32_rotr(v666, v672)
	v678 = v676 + int32(270549120)
	if base.Ui32(v678) < base.Ui32(v676) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v680 = int32(-1)
	goto L184
L183:
	;
	v680 = v678
	goto L184
L184:
	;
	v683 = v680
	goto L170
L185:
	;
	v698 = v490 + (v689 ^ int32(-1))
	goto L187
L186:
	;
	v698 = v689 + v490 + v688
	goto L187
L187:
	;
	if base.Ui32(v698) < base.Ui32(int32(8)) {
		v721 = v592
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L188
	}
L188:
	;
	if base.Ui32(v587) < base.Ui32(v698+v584) {
		v721 = v592
		v727 = v309
		v728 = v310
		goto L21
	} else {
		goto L189
	}
L189:
	;
	v704 = v592
	v705 = v590
	v706 = v490
	goto L23
L190:
	;
	if v717 != 0 {
		v769 = v717
		goto L1
	} else {
		goto L191
	}
L191:
	;
	v736 = v711
	v738 = int32(0)
	v742 = v715
	v743 = v716
	v744 = v42
	goto L20
L192:
	;
	if v733 != 0 {
		v769 = v733
		goto L1
	} else {
		goto L193
	}
L193:
	;
	v736 = v721
	v738 = v731
	v742 = v727
	v743 = v728
	v744 = v731
	goto L20
L194:
	;
	goto L6
}
func F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int64
	_ = v62
	var v64 int64
	_ = v64
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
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
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v318 int64
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v326 int64
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v340 int32
	_ = v340
	var v349 int64
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v521 int64
	_ = v521
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v568 int32
	_ = v568
	var v569 int64
	_ = v569
	var v571 int64
	_ = v571
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int64
	_ = v582
	var v590 int32
	_ = v590
	var v593 int64
	_ = v593
	var v595 int64
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v742 int32
	_ = v742
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v761, v761__h uint64
	_, _ = v761, v761__h
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v787 int32
	_ = v787
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	v3 = l2
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = l0
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616668, 0, 4)))
	if v24 == int32(27616660) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v18 + int32(32)
	return v818
L2:
	;
	goto L22
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616660, 0, 4)))
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8)))
	if v27 != l0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8)))
	if base.Ui64(v29) <= base.Ui64(v22) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v818 = int32(0)
	goto L1
L7:
	;
	v38 = int32(27616660)
	v39 = v33
	goto L10
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616668, 0, 4))) = int32(27616660)
	goto L2
L10:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 8)))
	v51 = base.B2i32(base.Ui64(v50) < base.Ui64(l0))
	if base.Ui64(v50) < base.Ui64(l0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616668, 0, 4))) = v52
	if v52 == int32(27616660) {
		goto L2
	} else {
		goto L19
	}
L12:
	;
	v52 = v38
	goto L14
L13:
	;
	v52 = v39
	goto L14
L14:
	;
	if base.Ui64(v50) < base.Ui64(l0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v55 = int32(4)
	goto L17
L16:
	;
	v55 = int32(0)
	goto L17
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v55)), 0, 4)))
	if v57 != 0 {
		v38 = v52
		v39 = v57
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 8)))
	if v62 != l0 {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 8)))
	if base.Ui64(v64) <= base.Ui64(v22) {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	v818 = int32(0)
	goto L1
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	if v86 != int32(18737244) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v818 = v787
	goto L1
L24:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L203
	} else {
		goto L204
	}
L25:
	;
	v556 = m.G0
	v558 = v556 - int32(32)
	m.G0 = v558
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	switch v560 & int32(112) {
	case 0, 16:
		goto L158
	default:
		goto L157
	}
L26:
	;
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8)))
	if v89 == l0 {
		v545 = v86
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(65536)
	v96 = v18 + int32(24)
	v100 = v18 + int32(4)
	v101 = m.G0
	v103 = v101 - int32(160)
	m.G0 = v103
	v105 = int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 152, 4))) = v105
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16856424, 0, 4)))
	v110 = F___wrap_malloc(m, v105)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v113 = base.B2i32(v110 == int32(0))
	if v110 != 0 {
		v192 = v110
		v199 = v113
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v199 != 0 {
		goto L49
	} else {
		goto L50
	}
L32:
	;
	v114 = int32(2)
	if base.Ui32(v108) < base.Ui32(v114) {
		v192 = v110
		v199 = v113
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v124 = v114
	goto L34
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 8))) = int64(1000000000)
	v140 = m.G0
	v142 = v140 - int32(16)
	m.G0 = v142
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(8))), 0, 8)))
	if v144 <= int64(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v192 = v180
	v199 = v183
	goto L31
L36:
	;
	v180 = F___wrap_malloc(m, int32(40))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L24
	} else {
		goto L46
	}
L37:
	;
	m.G0 = v142 + int32(16)
	goto L36
L38:
	;
	v148 = base.I64_div_u_s(v144, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = v148
	v152 = v148*int64(3294967296) + v144
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))) = uint32(v152)
	v154 = m.G1
	goto L39
L39:
	;
	v160 = F_clock_nanosleep(m, v142)
	mBase = m.M
	if v160 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L37
L41:
	;
	v161 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v160
	v165 = int32(-1)
	goto L43
L42:
	;
	v165 = int32(0)
	goto L43
L43:
	;
	if v165 != int32(-1) {
		goto L37
	} else {
		goto L44
	}
L44:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v168 == int32(27) {
		goto L39
	} else {
		goto L45
	}
L45:
	;
	goto L40
L46:
	;
	v183 = base.B2i32(v180 == int32(0))
	if v180 != 0 {
		v192 = v180
		v199 = v183
		goto L31
	} else {
		goto L47
	}
L47:
	;
	if base.Ui32(v124) < base.Ui32(v108) {
		v124 = v124 + int32(1)
		goto L34
	} else {
		goto L48
	}
L48:
	;
	goto L35
L49:
	;
	v204 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v103+int32(8))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L24
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	m.G0 = v103 + int32(160)
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(16))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v318
	v320 = int32(0)
	v321 = base.AtomicLoad32_8u(m, v100, v320)
	base.AtomicStore32_8(m, v192, int32(24), v321)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 32, 4))) = v324
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 25, 8))) = v326
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	if v329 == v320 {
		goto L83
	} else {
		goto L84
	}
L52:
	;
	v206 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 140, 1))) = uint8(v206)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 156, 4))) = int32(8921553)
	goto L53
L53:
	;
	v212 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v204, v103+int32(156))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	F__ZN2ib14fatal_or_errorD2Ev(m, v204)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L24
	} else {
		goto L76
	}
L55:
	;
	v297 = int32(m.ExcTag)
	v298 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v103
	F__ZN2ib14fatal_or_errorD2Ev(m, v204)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L24
	} else {
		goto L75
	}
L56:
	;
	v216 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v212, v103+int32(152))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 156, 4))) = int32(8918877)
	v222 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v216, v103+int32(156))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v225 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v222, int32(16856424))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L55
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 156, 4))) = int32(8918818)
	v231 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v225, v103+int32(156))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L55
	} else {
		goto L60
	}
L60:
	;
	v234 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v231, int32(16856424))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 156, 4))) = int32(8927161)
	v240 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v234, v103+int32(156))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L55
	} else {
		goto L62
	}
L62:
	;
	v242 = m.G1
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v247 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4))) = v269
	v273 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v240, v103+int32(4))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L55
	} else {
		goto L70
	}
L64:
	;
	v251 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v251
	v254 = v251
	goto L66
L65:
	;
	v254 = v247
	goto L66
L66:
	;
	v256 = v243 >> (uint(int32(31)) % 32)
	v258 = v243 ^ v256 - v256
	if base.Ui32(v258) <= base.Ui32(int32(79)) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v262 = v258
	goto L69
L68:
	;
	v262 = int32(0)
	goto L69
L69:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262<<(uint(int32(1))%32))), 8390192, 2))))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 20, 4)))
	v269 = F___lctrans_impl(m, v265+int32(8388608), v268)
	mBase = m.M
	goto L63
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 156, 4))) = int32(8896116)
	v279 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v273, v103+int32(156))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L55
	} else {
		goto L71
	}
L71:
	;
	v281 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v279, v242)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L55
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 156, 4))) = int32(8928814)
	v287 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v281, v103+int32(156))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L55
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 156, 4))) = int32(8858632)
	v293 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v287, v103+int32(156))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L55
	} else {
		goto L74
	}
L74:
	;
	goto L54
L75:
	;
	{
		m.ExcTag = uint32(v297)
		m.ExcVals[0] = uint64(v298)
		m.ExcPending = 1
	}
	goto L24
L76:
	;
	v307 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L24
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(8959772)
	goto L78
L78:
	;
	F___cxa_throw(m, v307, int32(8959940), int32(53))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L24
	} else {
		goto L79
	}
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L80:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v539
	v545 = v539
	goto L25
L81:
	;
	v508 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 1))) = uint8(v508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v340
	if v192 != 0 {
		goto L150
	} else {
		goto L151
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4))) = v360
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4))) = v192
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	if v377 != 0 {
		goto L94
	} else {
		goto L95
	}
L83:
	;
	v332 = int32(18737244)
	v360 = v332
	v361 = v332
	goto L82
L84:
	;
	goto L85
L85:
	;
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8)))
	v340 = v329
	goto L86
L86:
	;
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 16, 8)))
	if base.Ui64(v333) < base.Ui64(v349) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v360 = v340
	v361 = v340 + int32(4)
	goto L82
L88:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	if v351 != 0 {
		v340 = v351
		goto L86
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	if base.Ui64(v333) <= base.Ui64(v349) {
		goto L81
	} else {
		goto L92
	}
L91:
	;
	v360 = v340
	v361 = v340
	goto L82
L92:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4)))
	if v353 != 0 {
		v340 = v353
		goto L86
	} else {
		goto L93
	}
L93:
	;
	goto L87
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4))) = v377
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v381 = v380
	goto L96
L95:
	;
	v381 = v192
	goto L96
L96:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	v387 = base.B2i32(v383 == v381)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 12, 1))) = uint8(v387)
	if v383 == v381 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v499 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 1))) = uint8(v499)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v192
	v502 = int32(18737248)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737248, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737248, 0, 4))) = v504 + v499
	goto L80
L98:
	;
	goto L97
L99:
	;
	v390 = v381
	goto L100
L100:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 8, 4)))
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 1))))
	if v395 != 0 {
		goto L98
	} else {
		goto L102
	}
L101:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	if v455 != v390 {
		goto L133
	} else {
		goto L134
	}
L102:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	if v397 == v394 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L101
L104:
	;
	if v383 != v396 {
		v390 = v396
		goto L100
	} else {
		goto L131
	}
L105:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4)))
	if v399 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	if v397 == int32(0) {
		goto L103
	} else {
		goto L129
	}
L108:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	if v409 == v390 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 12, 1))))
	if v402 != 0 {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v403 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 1))) = uint8(v403)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 12, 1))) = uint8(base.B2i32(v383 == v396))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 12, 1))) = uint8(v403)
	goto L104
L111:
	;
	v428 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 12, 1))) = uint8(v428)
	v430 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 12, 1))) = uint8(v430)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4))) = v433
	if v433 != 0 {
		goto L122
	} else {
		goto L123
	}
L112:
	;
	v426 = v394
	v427 = v396
	goto L111
L113:
	;
	goto L114
L114:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4))) = v412
	if v412 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 8, 4))) = v394
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	v416 = v415
	goto L117
L116:
	;
	v416 = v396
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 8, 4))) = v416
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	if v418 == v394 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = v394
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4))) = v411
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 8, 4)))
	v426 = v411
	v427 = v424
	goto L111
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4))) = v411
	goto L118
L120:
	;
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 4, 4))) = v411
	goto L118
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 8, 4))) = v427
	goto L124
L123:
	;
	goto L124
L124:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4))) = v436
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if v438 == v427 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4))) = v427
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 8, 4))) = v432
	goto L97
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4))) = v432
	goto L125
L127:
	;
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4))) = v432
	goto L125
L129:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 12, 1))))
	if v446 != 0 {
		goto L103
	} else {
		goto L130
	}
L130:
	;
	v447 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 1))) = uint8(v447)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 12, 1))) = uint8(base.B2i32(v383 == v396))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 12, 1))) = uint8(v447)
	goto L104
L131:
	;
	goto L98
L132:
	;
	v473 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 12, 1))) = uint8(v473)
	v475 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 12, 1))) = uint8(v475)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4))) = v478
	if v478 != 0 {
		goto L143
	} else {
		goto L144
	}
L133:
	;
	v471 = v394
	v472 = v396
	goto L132
L134:
	;
	goto L135
L135:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v457
	if v457 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 8, 4))) = v394
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	v461 = v460
	goto L138
L137:
	;
	v461 = v396
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 8, 4))) = v461
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	if v463 == v394 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4))) = v394
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4))) = v455
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 8, 4)))
	v471 = v455
	v472 = v469
	goto L132
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4))) = v455
	goto L139
L141:
	;
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4))) = v455
	goto L139
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 8, 4))) = v472
	goto L145
L144:
	;
	goto L145
L145:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4))) = v481
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
	if v483 == v472 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 8, 4))) = v477
	goto L98
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4))) = v477
	goto L146
L148:
	;
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 4, 4))) = v477
	goto L146
L150:
	;
	if v192 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	goto L152
L152:
	;
	goto L80
L153:
	;
	goto L152
L154:
	;
	F_dlfree(m, v192)
	mBase = m.M
	goto L153
L155:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v514 == int32(0) {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v518 = F_malloc_usable_size(m, v192)
	mBase = m.M
	v521 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v518))
	goto L154
L157:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 32, 4)))
	if v590 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L158:
	;
	v563 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 25, 1))) = uint8(v563)
	F__ZN11page_recv_t6recs_t5clearEv(m, v545+int32(28))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L24
	} else {
		goto L159
	}
L159:
	;
	v569 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 16, 8)))
	v571 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 16, 8))) = v571
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 8, 8))) = v569
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_(m, v558+int32(24), v558+int32(8))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L24
	} else {
		goto L160
	}
L160:
	;
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 28, 1))))
	if v580 != 0 {
		goto L157
	} else {
		goto L161
	}
L161:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 24, 4)))
	v582 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 24, 8)))
	if base.Ui64(v571) <= base.Ui64(v582) {
		goto L157
	} else {
		goto L162
	}
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616668, 0, 4))) = v581
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 24, 8))) = v571
	goto L157
L163:
	;
	m.G0 = v558 + int32(32)
	goto L23
L164:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739352, 0, 4)))
	if v653 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L165:
	;
	v593 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 16, 8)))
	v595 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	if v593 != v595 {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v598 = v590 + int32(26)
	v599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 24, 2))))
	v600 = v598 + v599
	v601 = v600 + v3
	if base.Ui32(int32(4)) <= base.Ui32(v601^v600) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 168, 4)))
	v608 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 10, 2))))
	v613 = v607 + (v608-int32(1))&int32(65535)
	if base.Ui32(v600) <= base.Ui32(v613-int32(3)) {
		goto L164
	} else {
		goto L170
	}
L168:
	;
	v632 = v599
	goto L169
L169:
	;
	v636 = v632 + v598
	if v3 != 0 {
		goto L173
	} else {
		goto L174
	}
L170:
	;
	if base.Ui32(v600) <= base.Ui32(v613+int32(1)) {
		goto L164
	} else {
		goto L171
	}
L171:
	;
	v620 = v601 - v607
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v624) < base.Ui32(v620+int32(1)) {
		goto L164
	} else {
		goto L172
	}
L172:
	;
	v629 = (v620 + int32(4)) & int32(65532)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 10, 2))) = uint16(v629)
	v631 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 24, 2))))
	v632 = v631
	goto L169
L173:
	;
	base.MemoryCopy(m, v636, l1, v3)
	goto L175
L174:
	;
	goto L175
L175:
	;
	v638 = v3 + v632
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 24, 2))) = uint16(v638)
	v641 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v636)), 0, 1))) = uint8(v641)
	v787 = v641
	goto L163
L176:
	;
	v760 = int32(0)
	v761, v761__h = base.Simd_p_v128_load(m, int32(18737200), v760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 24, 2))) = uint16(v3)
	base.Simd_p_v128_store(m, v758, int32(8), v761, v761__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 4))) = v760
	v768 = v758 + int32(26)
	if v3 != 0 {
		goto L196
	} else {
		goto L197
	}
L177:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	v679 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v684 = v681 + v683
	if base.Ui32(int32(256)) < base.Ui32(v684) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	v656 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 10, 2))))
	if v656 == int32(0) {
		goto L177
	} else {
		goto L179
	}
L179:
	;
	v659 = v3 + int32(27) + v656
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v661) < base.Ui32(v659) {
		goto L177
	} else {
		goto L180
	}
L180:
	;
	v666 = (v659 + int32(3)) & int32(65532)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 10, 2))) = uint16(v666)
	v668 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 8, 2))))
	v670 = v668 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 8, 2))) = uint16(v670)
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 168, 4)))
	v758 = v672 + v656
	goto L176
L181:
	;
	v718 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	if v716 == int32(0) {
		v787 = int32(1)
		goto L163
	} else {
		goto L189
	}
L182:
	;
	v712 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(1))
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L24
	} else {
		goto L188
	}
L183:
	;
	if base.Ui32(v677<<(uint(int32(1))%32)) < base.Ui32(v684) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	v691 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	F__ZN10recv_sys_t15garbage_collectEv(m)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L24
	} else {
		goto L185
	}
L185:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	v697 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v702 = v699 + v701
	if base.Ui32(int32(256)) < base.Ui32(v702) {
		goto L182
	} else {
		goto L186
	}
L186:
	;
	if base.Ui32(v695<<(uint(int32(1))%32)) < base.Ui32(v702) {
		goto L182
	} else {
		goto L187
	}
L187:
	;
	v716 = int32(0)
	goto L181
L188:
	;
	v716 = v712
	goto L181
L189:
	;
	v722 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 8, 2))) = uint16(v722)
	v727 = (v3 + int32(30)) & int32(65532)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 10, 2))) = uint16(v727)
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	v731 = v716 + v730
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4))) = int32(0)
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739352, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 4, 4))) = v735
	if v735 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735+v730)), 0, 4))) = v716
	goto L192
L191:
	;
	goto L192
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739352, 0, 4))) = v716
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4)))
	if v742 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4))) = v716
	goto L195
L194:
	;
	goto L195
L195:
	;
	v747 = int32(18739348)
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4))) = v749 + int32(1)
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 168, 4)))
	v758 = v753
	goto L176
L196:
	;
	base.MemoryCopy(m, v768, l1, v3)
	goto L198
L197:
	;
	goto L198
L198:
	;
	v771 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v768)), 0, 1))) = uint8(v771)
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 32, 4)))
	if v773 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 32, 4))) = v758
	v787 = int32(0)
	goto L163
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4))) = v758
	goto L199
L201:
	;
	goto L202
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 28, 4))) = v758
	goto L199
L203:
	;
	return int32(0)
L204:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v152 int64
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int64
	_ = v162
	var v186 int32
	_ = v186
	var v199 int64
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v243 int64
	_ = v243
	var v248 int64
	_ = v248
	var v250 int64
	_ = v250
	var v251 int64
	_ = v251
	var v252 int64
	_ = v252
	var v254 int64
	_ = v254
	var v256 int64
	_ = v256
	var v258 int64
	_ = v258
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v490 int64
	_ = v490
	var v493 int64
	_ = v493
	var v502 int32
	_ = v502
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int64
	_ = v516
	var v517 int32
	_ = v517
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v539 int64
	_ = v539
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v567 int32
	_ = v567
	var v568 int64
	_ = v568
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v664 int32
	_ = v664
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v718 int64
	_ = v718
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v764 int32
	_ = v764
	v18 = m.G0
	v20 = v18 - int32(736)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
	if v25 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.I32_wrap_i64(v23) != 0 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v89 = int32(27616620)
	goto L1
L3:
	;
	v30 = base.I32_wrap_i64(int64(base.Ui64(v23) >> (uint(int64(32)) % 64)))
	v35 = v25
	v42 = int32(27616620)
	goto L4
L4:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v50 = base.B2i32(base.Ui32(v49) < base.Ui32(v30))
	if base.Ui32(v49) < base.Ui32(v30) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v51 == int32(27616620) {
		goto L2
	} else {
		goto L13
	}
L6:
	;
	v51 = v42
	goto L8
L7:
	;
	v51 = v35
	goto L8
L8:
	;
	if base.Ui32(v49) < base.Ui32(v30) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v54 = int32(4)
	goto L11
L10:
	;
	v54 = int32(0)
	goto L11
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v54)), 0, 4)))
	if v56 != 0 {
		v35 = v56
		v42 = v51
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	if base.Ui32(v59) <= base.Ui32(v30) {
		v89 = v51
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L2
L15:
	;
	m.G0 = v20 + int32(736)
	return v764
L16:
	;
	v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 1))))
	v731 = v729 & int32(223)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 1))) = uint8(v731)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 36, 4))) = v394
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 160, 4)))
	v736 = v734 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 160, 4))) = v736
	if v736 != 0 {
		goto L162
	} else {
		goto L163
	}
L17:
	;
	v683 = v20 + int32(8)
	base.MemoryFill(m, v683, int32(0), int32(140))
	v689 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v683)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L135
	} else {
		goto L151
	}
L18:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 25, 1))))
	if v97 != int32(1) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v101 = v20 + int32(8)
	v102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 688, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 160, 4))) = v102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = v102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4))) = v20 + int32(40)
	v117 = v20 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 176, 4))) = v117
	v120 = v20 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 168, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 164, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 172, 4))) = v117
	goto L20
L20:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v125 = int32(1)
	base.AtomicStore32_8(m, v124, int32(24), v125)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616660, 0, 4)))
	if v129 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 24, 8)))
	goto L38
L22:
	;
	v186 = int32(27616660)
	goto L21
L23:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 8)))
	v138 = v129
	v139 = int32(27616660)
	goto L24
L24:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 8)))
	v153 = base.B2i32(base.Ui64(v152) < base.Ui64(v133))
	if base.Ui64(v152) < base.Ui64(v133) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v154 == int32(27616660) {
		goto L22
	} else {
		goto L33
	}
L26:
	;
	v154 = v139
	goto L28
L27:
	;
	v154 = v138
	goto L28
L28:
	;
	if base.Ui64(v152) < base.Ui64(v133) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v157 = int32(4)
	goto L31
L30:
	;
	v157 = int32(0)
	goto L31
L31:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v157)), 0, 4)))
	if v159 != 0 {
		v138 = v159
		v139 = v154
		goto L24
	} else {
		goto L32
	}
L32:
	;
	goto L25
L33:
	;
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
	if base.Ui64(v162) <= base.Ui64(v133) {
		v186 = v154
		goto L21
	} else {
		goto L34
	}
L34:
	;
	goto L22
L35:
	;
	F__ZN5mtr_tD2Ev(m, v101)
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L135
	} else {
		goto L150
	}
L36:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 160, 4)))
	v629 = v627 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 160, 4))) = v629
	if v629 != 0 {
		goto L35
	} else {
		goto L147
	}
L37:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4)))
	if v295 != 0 {
		goto L138
	} else {
		goto L139
	}
L38:
	;
	v201 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v203 = F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty(m, l0, v101, v202, v199)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v567 = int32(m.ExcTag)
	v568 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F__ZN5mtr_tD2Ev(m, v101)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L135
	} else {
		goto L136
	}
L41:
	;
	v206 = F___pthread_mutex_lock(m, int32(18737152))
	mBase = m.M
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v208 = int32(255)
	base.AtomicStore32_8(m, v207, int32(24), v208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	if base.Ui32(int32(-3)) < base.Ui32(v203-int32(1)) {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 172, 4)))
	if v217 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 168, 4)))
	v221 = v220
	goto L45
L44:
	;
	v221 = v217
	goto L45
L45:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+int32(46))), 0, 4)))
	v230 = int32(8)
	v234 = int32(base.Ui32((v224^base.I32_rotr(v224, int32(16)))&int32(-16711936))>>(uint(v230)%32)) ^ base.I32_rotr(v224, v230)
	if base.Ui32(v234) < base.Ui32(int32(4)) {
		goto L36
	} else {
		goto L46
	}
L46:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 16, 8)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 34, 4)))
	v240 = base.I64_extend_i32_u(v239)
	v241 = int64(56)
	v243 = int64(65280)
	v248 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4))))
	v250 = v248 << (uint(int64(32)) % 64)
	v251 = v250 | v240
	v252 = int64(16711680)
	v254 = int64(24)
	v256 = int64(4278190080)
	v258 = int64(8)
	if v238 != v240<<(uint(v241)%64)|v240&v243<<(uint(int64(40))%64)|(v251&v252<<(uint(v254)%64)|v251&v256<<(uint(v258)%64))|(v248<<(uint(v254)%64)&v256|v248<<(uint(v258)%64)&v252|(int64(base.Ui64(v248)>>(uint(v258)%64))&v243|int64(base.Ui64(v250)>>(uint(v241)%64)))) {
		goto L36
	} else {
		goto L47
	}
L47:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+int32(54))), 0, 4)))
	v284 = int32(16)
	v289 = int32(8)
	v293 = int32(base.Ui32((v283^base.I32_rotr(v283, v284))&int32(-16711936))>>(uint(v289)%32)) ^ base.I32_rotr(v283, v289)
	v295 = v293 & v284
	if v295 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v295 != 0 {
		goto L80
	} else {
		goto L81
	}
L49:
	;
	if base.Ui32(int32(223)) < base.Ui32(v293) {
		goto L36
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v283 == int32(0) {
		goto L48
	} else {
		goto L54
	}
L52:
	;
	if base.Ui32(v293&int32(15)-int32(3)) < base.Ui32(int32(5)) {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	goto L36
L54:
	;
	if v293&int32(-67584) != 0 {
		goto L36
	} else {
		goto L55
	}
L55:
	;
	v309 = v293 & int32(33)
	if v309 == int32(32) {
		goto L36
	} else {
		goto L56
	}
L56:
	;
	v315 = int32(base.Ui32(v293)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v315)%32)&int32(38) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v323 = base.B2i32(base.Ui32(v315) <= base.Ui32(int32(5)))
	goto L59
L58:
	;
	v323 = int32(0)
	goto L59
L59:
	;
	if v323 != 0 {
		goto L36
	} else {
		goto L60
	}
L60:
	;
	if v293&int32(512) != 0 {
		goto L36
	} else {
		goto L61
	}
L61:
	;
	v329 = int32(base.Ui32(v293)>>(uint(int32(1))%32)) & int32(7)
	if v329 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if v309 != int32(33) {
		goto L36
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	if v239 == int32(0) {
		goto L48
	} else {
		goto L70
	}
L65:
	;
	if v315 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v333 = v315
	goto L68
L67:
	;
	v333 = int32(5)
	goto L68
L68:
	;
	if base.Ui32(v333) < base.Ui32(v329) {
		goto L36
	} else {
		goto L69
	}
L69:
	;
	goto L64
L70:
	;
	if v315 == int32(0) {
		goto L48
	} else {
		goto L71
	}
L71:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v340 == int32(16384) {
		goto L36
	} else {
		goto L72
	}
L72:
	;
	goto L48
L73:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v361 != v363 {
		goto L36
	} else {
		goto L86
	}
L74:
	;
	v361 = int32(0)
	goto L73
L75:
	;
	v361 = int32(65536)
	goto L73
L76:
	;
	v361 = int32(32768)
	goto L73
L77:
	;
	if v295 != 0 {
		goto L83
	} else {
		goto L84
	}
L78:
	;
	v361 = v295 << (uint(int32(10)) % 32)
	goto L73
L79:
	;
	v361 = int32(8192)
	goto L73
L80:
	;
	v349 = v293
	goto L82
L81:
	;
	v349 = int32(base.Ui32(v293) >> (uint(int32(6)) % 32))
	goto L82
L82:
	;
	switch v349 & int32(15) {
	case 0:
		goto L77
	default:
		goto L74
	case 3:
		v361 = int32(4096)
		goto L73
	case 4:
		goto L79
	case 5:
		goto L78
	case 6:
		goto L76
	case 7:
		goto L75
	}
L83:
	;
	v357 = int32(0)
	goto L85
L84:
	;
	v357 = int32(16384)
	goto L85
L85:
	;
	v361 = v357
	goto L73
L86:
	;
	if v295 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v375 = int32(0)
	goto L89
L88:
	;
	v370 = int32(base.Ui32(v293)>>(uint(int32(1))%32)) & int32(7)
	if v370 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v376 = F__Z25fil_space_read_crypt_datamPKh(m, v375, v221)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L40
	} else {
		goto L93
	}
L90:
	;
	v373 = int32(512) << (uint(v370) % 32)
	goto L92
L91:
	;
	v373 = int32(0)
	goto L92
L92:
	;
	v375 = v373
	goto L89
L93:
	;
	if v376 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v379 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v379 < int32(0) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v388 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v389 = int32(0)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	v394 = F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m, v390, v293, v389, v376, v389, v389)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L40
	} else {
		goto L102
	}
L97:
	;
	v382 = v378
	goto L99
L98:
	;
	v382 = l1
	goto L99
L99:
	;
	v383 = F__Z15fil_crypt_checkP17fil_space_crypt_tPKc(m, v376, v382)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L40
	} else {
		goto L100
	}
L100:
	;
	if v383 == int32(0) {
		goto L36
	} else {
		goto L101
	}
L101:
	;
	goto L96
L102:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v397 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v397 < int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v400 = v396
	goto L105
L104:
	;
	v400 = l1
	goto L105
L105:
	;
	v401 = int32(-1)
	v402 = int32(0)
	v405 = F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m, v394, v400, v401, v234, v402, v402, v401)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L40
	} else {
		goto L106
	}
L106:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 68, 4))) = v234
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 80, 4))) = v407
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+int32(50))), 0, 4)))
	v413 = int32(16)
	v416 = int32(-16711936)
	v418 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 76, 4))) = int32(base.Ui32((v412^base.I32_rotr(v412, v413))&v416)>>(uint(v418)%32)) ^ base.I32_rotr(v412, v418)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 62, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 72, 4))) = int32(base.Ui32((v424^base.I32_rotr(v424, v413))&v416)>>(uint(v418)%32)) ^ base.I32_rotr(v424, v418)
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 52, 4)))
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 1))))
	v439 = v437 | int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 1))) = uint8(v439)
	v442 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v446 = v389
	goto L107
L107:
	;
	v463 = base.AtomicRmwCmpxchg32(m, v394, int32(92), v446, v446+int32(1))
	if v446 != v463 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v469 = v467 & int32(-536870912)
	if v469 != 0 {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	if base.Ui32(v463) < base.Ui32(int32(536870912)) {
		v446 = v463
		goto L107
	} else {
		goto L112
	}
L110:
	;
	v467 = v446
	goto L111
L111:
	;
	goto L108
L112:
	;
	v467 = v463
	goto L111
L113:
	;
	if v469 != int32(536870912) {
		goto L36
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v476 = int32(0)
	v478 = int32(18739492)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739492, 0, 4)))
	v481 = v394 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739492, 0, 4))) = v481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 24, 4))) = int32(18739488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 28, 4))) = v479
	v490 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v493 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 40, 8))) = v490 + v493&int64(8589934591)
	goto L119
L116:
	;
	v472 = F__ZN11fil_space_t19acquire_and_prepareEv(m, v394)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L40
	} else {
		goto L117
	}
L117:
	;
	if v472 == int32(0) {
		goto L36
	} else {
		goto L118
	}
L118:
	;
	goto L115
L119:
	;
	if v293&int32(65536) == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4)))
	v516 = F__Z16os_file_get_sizei(m, v515)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L40
	} else {
		goto L125
	}
L121:
	;
	v502 = int32(0)
	if base.B2i32(v295 != v502)&base.B2i32(v293&int32(224) != v502) == v502 {
		v514 = v502
		goto L120
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4)))
	v514 = int32(0)
	goto L120
L124:
	;
	goto L123
L125:
	;
	if v516 == int64(-1) {
		goto L37
	} else {
		goto L126
	}
L126:
	;
	if v295 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v539 = base.I64_div_u_s(v516, base.I64_extend_i32_u(v537))
	v540 = base.I32_wrap_i64(v539)
	if base.Ui32(v540) <= base.Ui32(v234) {
		goto L37
	} else {
		goto L134
	}
L128:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293&int32(15)<<(uint(int32(2))%32)+int32(16874108))), 0, 4)))
	v537 = v526
	goto L127
L129:
	;
	goto L130
L130:
	;
	v531 = int32(base.Ui32(v293)>>(uint(int32(1))%32)) & int32(7)
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v531 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v535 = int32(512) << (uint(v531) % 32)
	goto L133
L132:
	;
	v535 = v534
	goto L133
L133:
	;
	v537 = v535
	goto L127
L134:
	;
	v542 = int32(18739396)
	v543 = F___pthread_mutex_lock(m, v542)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4))) = v540
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 64, 4))) = v540
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v394, int32(88), 4))), uint32(v540))
	v549 = F___pthread_mutex_unlock(m, v542)
	mBase = m.M
	goto L16
L135:
	;
	return int32(0)
L136:
	;
	{
		m.ExcTag = uint32(v567)
		m.ExcVals[0] = uint64(v568)
		m.ExcPending = 1
	}
	goto L135
L137:
	;
	v605 = F__Z16os_file_set_sizePKciyb(m, v577, v578, base.I64_extend_i32_u(v600*v234&int32(-4096)), v514)
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L135
	} else {
		goto L145
	}
L138:
	;
	v583 = v293&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v583) {
		v600 = int32(0)
		goto L137
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v593 = int32(base.Ui32(v293)>>(uint(int32(1))%32)) & int32(7)
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v593 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583<<(uint(int32(2))%32))), 16874120, 4)))
	v600 = v588
	goto L137
L142:
	;
	v597 = int32(512) << (uint(v593) % 32)
	goto L144
L143:
	;
	v597 = v596
	goto L144
L144:
	;
	v600 = v597
	goto L137
L145:
	;
	if v605 != 0 {
		goto L16
	} else {
		goto L146
	}
L146:
	;
	v609 = base.AtomicRmwSub32(m, v394, int32(92), int32(1))
	goto L36
L147:
	;
	v631 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v203, int32(164), 4))), uint32(v631))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v203, int32(156), 4))), uint32(v631))
	v637 = int32(3)
	v639 = base.AtomicRmwSub32(m, v203, int32(32), v637)
	if v639 == v637 {
		goto L35
	} else {
		goto L148
	}
L148:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v203+int32(32))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L135
	} else {
		goto L149
	}
L149:
	;
	goto L35
L150:
	;
	goto L17
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 732, 4))) = int32(8919296)
	goto L152
L152:
	;
	v695 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v689, v20+int32(732))
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	F__ZN2ib5errorD2Ev(m, v689)
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L135
	} else {
		goto L161
	}
L154:
	;
	v717 = int32(m.ExcTag)
	v718 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F__ZN2ib5errorD2Ev(m, v689)
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L135
	} else {
		goto L160
	}
L155:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v700 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v695, v697+int32(16))
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 732, 4))) = int32(8910709)
	v706 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v700, v20+int32(732))
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L154
	} else {
		goto L157
	}
L157:
	;
	v708 = F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m, v706, l1)
	mBase = m.M
	v709 = m.ExcPending
	if v709 != 0 {
		goto L154
	} else {
		goto L158
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 732, 4))) = int32(8911146)
	v714 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v708, v20+int32(732))
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L154
	} else {
		goto L159
	}
L159:
	;
	goto L153
L160:
	;
	{
		m.ExcTag = uint32(v717)
		m.ExcVals[0] = uint64(v718)
		m.ExcPending = 1
	}
	goto L135
L161:
	;
	v764 = int32(0)
	goto L15
L162:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v754 = int32(255)
	base.AtomicStore32_8(m, v753, int32(24), v754)
	F__ZN5mtr_tD2Ev(m, v101)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L135
	} else {
		goto L166
	}
L163:
	;
	v738 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v203, int32(164), 4))), uint32(v738))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v203, int32(156), 4))), uint32(v738))
	v744 = int32(3)
	v746 = base.AtomicRmwSub32(m, v203, int32(32), v744)
	if v746 == v744 {
		goto L162
	} else {
		goto L164
	}
L164:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v203+int32(32))
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L135
	} else {
		goto L165
	}
L165:
	;
	goto L162
L166:
	;
	v764 = v394
	goto L15
}
