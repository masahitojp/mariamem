package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wildcmp_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_mb_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_utf8mb3_general_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v402 int32
	_ = v402
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v522 int32
	_ = v522
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v607 int32
	_ = v607
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v655 int32
	_ = v655
	var v677 int32
	_ = v677
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v741 int32
	_ = v741
	var v754 int32
	_ = v754
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v771 int32
	_ = v771
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v811 int32
	_ = v811
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966744, 0, 4)))
	if v26 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(16)
	return v811
L2:
	;
	if l3 != l4 {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v29 = m.T0[v26].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v29 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v811 = int32(1)
	goto L1
L7:
	;
	if v42 == l4 {
		goto L74
	} else {
		goto L75
	}
L8:
	;
	v40 = l1
	v42 = l3
	goto L11
L9:
	;
	v315 = l1
	goto L10
L10:
	;
	v811 = base.B2i32(v315 != l2)
	goto L1
L11:
	;
	if base.Ui32(l4) <= base.Ui32(v42) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v315 = v312
	goto L10
L13:
	;
	v811 = int32(1)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v63 = v61 & int32(255)
	if int32(0) <= v61 {
		v118 = v63
		v122 = int32(1)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v118
	if l7 == v118 {
		goto L7
	} else {
		goto L29
	}
L17:
	;
	v67 = int32(1)
	if base.Ui32(v61) < base.Ui32(int32(-62)) {
		v811 = v67
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v61) <= base.Ui32(int32(-33)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(l4) < base.Ui32(v42+int32(2)) {
		v811 = v67
		goto L1
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v61) {
		v811 = v67
		goto L1
	} else {
		goto L24
	}
L22:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	v79 = (v75 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v79) {
		v811 = v67
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v118 = v63<<(uint(int32(6))%32)&int32(1984) | v79
	v122 = int32(2)
	goto L16
L24:
	;
	if base.Ui32(l4) < base.Ui32(v42+int32(3)) {
		v811 = v67
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	if int32(-65) < v93 {
		v811 = v67
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v96 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	if int32(-65) < v96 {
		v811 = v67
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if base.B2i32(v61 == int32(-32))&base.B2i32(base.Ui32(v93) < base.Ui32(int32(-96))) != 0 {
		v811 = v67
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v104 = int32(63)
	v118 = v96&v104 | (v63<<(uint(int32(12))%32)&int32(61440) | v93&v104<<(uint(int32(6))%32))
	v122 = int32(3)
	goto L16
L29:
	;
	v126 = v42 + v122
	v128 = base.B2i32(l5 != v118) | base.B2i32(base.Ui32(l4) <= base.Ui32(v126))
	if v128 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v133 = v131 & int32(255)
	if int32(0) <= v131 {
		v188 = v133
		v192 = int32(1)
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v195 = v126
	v197 = v118
	goto L32
L32:
	;
	if base.Ui32(l2) <= base.Ui32(v40) {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v188
	v195 = v126 + v192
	v197 = v188
	goto L32
L34:
	;
	v137 = int32(1)
	if base.Ui32(v131) < base.Ui32(int32(-62)) {
		v811 = v137
		goto L1
	} else {
		goto L35
	}
L35:
	;
	if base.Ui32(v131) <= base.Ui32(int32(-33)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if base.Ui32(l4) < base.Ui32(v126+int32(2)) {
		v811 = v137
		goto L1
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v131) {
		v811 = v137
		goto L1
	} else {
		goto L41
	}
L39:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1, 1))))
	v149 = (v145 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v149) {
		v811 = v137
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v188 = v133<<(uint(int32(6))%32)&int32(1984) | v149
	v192 = int32(2)
	goto L33
L41:
	;
	if base.Ui32(l4) < base.Ui32(v126+int32(3)) {
		v811 = v137
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1, 1))))
	if int32(-65) < v163 {
		v811 = v137
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v166 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 2, 1))))
	if int32(-65) < v166 {
		v811 = v137
		goto L1
	} else {
		goto L44
	}
L44:
	;
	if base.B2i32(v131 == int32(-32))&base.B2i32(base.Ui32(v163) < base.Ui32(int32(-96))) != 0 {
		v811 = v137
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v174 = int32(63)
	v188 = v166&v174 | (v133<<(uint(int32(12))%32)&int32(61440) | v163&v174<<(uint(int32(6))%32))
	v192 = int32(3)
	goto L33
L46:
	;
	v811 = int32(1)
	goto L1
L47:
	;
	goto L48
L48:
	;
	v203 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v205 = v203 & int32(255)
	if int32(0) <= v203 {
		v261 = v205
		v264 = int32(1)
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v128&base.B2i32(l6 == v197) != 0 {
		goto L62
	} else {
		goto L63
	}
L50:
	;
	v209 = int32(1)
	if base.Ui32(v203) < base.Ui32(int32(-62)) {
		v811 = v209
		goto L1
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(v203) <= base.Ui32(int32(-33)) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if base.Ui32(l2) < base.Ui32(v40+int32(2)) {
		v811 = v209
		goto L1
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v203) {
		v811 = v209
		goto L1
	} else {
		goto L57
	}
L55:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	v221 = (v217 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v221) {
		v811 = v209
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v261 = v205<<(uint(int32(6))%32)&int32(1984) | v221
	v264 = int32(2)
	goto L49
L57:
	;
	if base.Ui32(l2) < base.Ui32(v40+int32(3)) {
		v811 = v209
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	if int32(-65) < v235 {
		v811 = v209
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	if int32(-65) < v238 {
		v811 = v209
		goto L1
	} else {
		goto L60
	}
L60:
	;
	if base.B2i32(v203 == int32(-32))&base.B2i32(base.Ui32(v235) < base.Ui32(int32(-96))) != 0 {
		v811 = v209
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v246 = int32(63)
	v261 = v238&v246 | (v205<<(uint(int32(12))%32)&int32(61440) | v235&v246<<(uint(int32(6))%32))
	v264 = int32(3)
	goto L49
L62:
	;
	v312 = v40 + v264
	if v195 != l4 {
		v40 = v312
		v42 = v195
		goto L11
	} else {
		goto L73
	}
L63:
	;
	v267 = int32(65533)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	if base.Ui32(v270) < base.Ui32(v261) {
		v288 = v267
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if base.Ui32(v270) < base.Ui32(v197) {
		v305 = v267
		goto L67
	} else {
		goto L68
	}
L65:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(base.Ui32(v261)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v278 == int32(0) {
		v288 = v261
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v261&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v288 = v286
	goto L64
L67:
	;
	if v305 == v288 {
		goto L62
	} else {
		goto L72
	}
L68:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(base.Ui32(v197)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v296 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v305 = v197
	goto L67
L70:
	;
	goto L71
L71:
	;
	v304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v197&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v305 = v304
	goto L67
L72:
	;
	v811 = int32(1)
	goto L1
L73:
	;
	goto L12
L74:
	;
	v811 = int32(0)
	goto L1
L75:
	;
	goto L76
L76:
	;
	v338 = v40
	v340 = v42
	goto L78
L77:
	;
	if v338 == l2 {
		goto L121
	} else {
		goto L122
	}
L78:
	;
	if base.Ui32(l4) <= base.Ui32(v340) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v811 = int32(0)
	goto L1
L80:
	;
	v811 = int32(1)
	goto L1
L81:
	;
	goto L82
L82:
	;
	v359 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v361 = v359 & int32(255)
	if int32(0) <= v359 {
		v416 = v361
		v420 = int32(1)
		goto L83
	} else {
		goto L84
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v416
	if l7 == v416 {
		goto L96
	} else {
		goto L97
	}
L84:
	;
	v365 = int32(1)
	if base.Ui32(v359) < base.Ui32(int32(-62)) {
		v811 = v365
		goto L1
	} else {
		goto L85
	}
L85:
	;
	if base.Ui32(v359) <= base.Ui32(int32(-33)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	if base.Ui32(l4) < base.Ui32(v340+int32(2)) {
		v811 = v365
		goto L1
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v359) {
		v811 = v365
		goto L1
	} else {
		goto L91
	}
L89:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 1))))
	v377 = (v373 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v377) {
		v811 = v365
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v416 = v361<<(uint(int32(6))%32)&int32(1984) | v377
	v420 = int32(2)
	goto L83
L91:
	;
	if base.Ui32(l4) < base.Ui32(v340+int32(3)) {
		v811 = v365
		goto L1
	} else {
		goto L92
	}
L92:
	;
	v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 1))))
	if int32(-65) < v391 {
		v811 = v365
		goto L1
	} else {
		goto L93
	}
L93:
	;
	v394 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 2, 1))))
	if int32(-65) < v394 {
		v811 = v365
		goto L1
	} else {
		goto L94
	}
L94:
	;
	if base.B2i32(v359 == int32(-32))&base.B2i32(base.Ui32(v391) < base.Ui32(int32(-96))) != 0 {
		v811 = v365
		goto L1
	} else {
		goto L95
	}
L95:
	;
	v402 = int32(63)
	v416 = v394&v402 | (v361<<(uint(int32(12))%32)&int32(61440) | v391&v402<<(uint(int32(6))%32))
	v420 = int32(3)
	goto L83
L96:
	;
	v423 = v340 + v420
	if v423 != l4 {
		v340 = v423
		goto L78
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if l6 != v416 {
		goto L77
	} else {
		goto L100
	}
L99:
	;
	v811 = int32(0)
	goto L1
L100:
	;
	if base.Ui32(l2) <= base.Ui32(v338) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v811 = int32(1)
	goto L1
L102:
	;
	goto L103
L103:
	;
	v429 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	if int32(0) <= v429 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v465 = v340 + v420
	if v465 != l4 {
		v338 = v338 + v461
		v340 = v465
		goto L78
	} else {
		goto L120
	}
L105:
	;
	v461 = int32(1)
	goto L104
L106:
	;
	goto L107
L107:
	;
	v433 = int32(1)
	if base.Ui32(v429) < base.Ui32(int32(-62)) {
		v811 = v433
		goto L1
	} else {
		goto L108
	}
L108:
	;
	if base.Ui32(v429) <= base.Ui32(int32(-33)) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	if base.Ui32(l2) < base.Ui32(v338+int32(2)) {
		v811 = v433
		goto L1
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v429) {
		v811 = v433
		goto L1
	} else {
		goto L114
	}
L112:
	;
	v441 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
	if int32(-64) <= v441 {
		v811 = v433
		goto L1
	} else {
		goto L113
	}
L113:
	;
	v461 = int32(2)
	goto L104
L114:
	;
	if base.Ui32(l2) < base.Ui32(v338+int32(3)) {
		v811 = v433
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v450 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
	if int32(-65) < v450 {
		v811 = v433
		goto L1
	} else {
		goto L116
	}
L116:
	;
	v453 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 2, 1))))
	if int32(-65) < v453 {
		v811 = v433
		goto L1
	} else {
		goto L117
	}
L117:
	;
	v456 = int32(3)
	if v429 != int32(-32) {
		v461 = v456
		goto L104
	} else {
		goto L118
	}
L118:
	;
	if base.Ui32(v450) < base.Ui32(int32(-96)) {
		v811 = v433
		goto L1
	} else {
		goto L119
	}
L119:
	;
	v461 = v456
	goto L104
L120:
	;
	goto L79
L121:
	;
	v811 = int32(-1)
	goto L1
L122:
	;
	goto L123
L123:
	;
	v470 = int32(1)
	v473 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v340) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	if v549 <= int32(0) {
		v811 = v470
		goto L1
	} else {
		goto L146
	}
L125:
	;
	v549 = int32(-101)
	goto L124
L126:
	;
	goto L127
L127:
	;
	v478 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v480 = v478 & int32(255)
	if int32(0) <= v478 {
		v537 = v480
		v538 = int32(1)
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v549 = v543
	goto L124
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4))) = v537
	v543 = v538
	goto L128
L130:
	;
	if base.Ui32(v478) < base.Ui32(int32(-62)) {
		v543 = v473
		goto L128
	} else {
		goto L131
	}
L131:
	;
	if base.Ui32(v478) <= base.Ui32(int32(-33)) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	if base.Ui32(l4) < base.Ui32(v340+int32(2)) {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	goto L134
L134:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v478) {
		v543 = v473
		goto L128
	} else {
		goto L139
	}
L135:
	;
	v549 = int32(-102)
	goto L124
L136:
	;
	goto L137
L137:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 1))))
	v496 = (v492 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v496) {
		v543 = v473
		goto L128
	} else {
		goto L138
	}
L138:
	;
	v537 = v480<<(uint(int32(6))%32)&int32(1984) | v496
	v538 = int32(2)
	goto L129
L139:
	;
	if base.Ui32(l4) < base.Ui32(v340+int32(3)) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v549 = int32(-103)
	goto L124
L141:
	;
	goto L142
L142:
	;
	v511 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 1))))
	if int32(-65) < v511 {
		v543 = v473
		goto L128
	} else {
		goto L143
	}
L143:
	;
	v514 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 2, 1))))
	if int32(-65) < v514 {
		v543 = v473
		goto L128
	} else {
		goto L144
	}
L144:
	;
	if base.B2i32(v478 == int32(-32))&base.B2i32(base.Ui32(v511) < base.Ui32(int32(-96))) != 0 {
		v543 = v473
		goto L128
	} else {
		goto L145
	}
L145:
	;
	v522 = int32(63)
	v537 = v514&v522 | (v480<<(uint(int32(12))%32)&int32(61440) | v511&v522<<(uint(int32(6))%32))
	v538 = int32(3)
	goto L129
L146:
	;
	v552 = v340 + v549
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v553 != l5 {
		v640 = v553
		v641 = v552
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v642 = int32(1)
	v655 = v338
	goto L173
L148:
	;
	if base.Ui32(l4) <= base.Ui32(v552) {
		v640 = v553
		v641 = v552
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v558 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v552) {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	if v634 <= int32(0) {
		v811 = v470
		goto L1
	} else {
		goto L172
	}
L151:
	;
	v634 = int32(-101)
	goto L150
L152:
	;
	goto L153
L153:
	;
	v563 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 1))))
	v565 = v563 & int32(255)
	if int32(0) <= v563 {
		v622 = v565
		v623 = int32(1)
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v634 = v628
	goto L150
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4))) = v622
	v628 = v623
	goto L154
L156:
	;
	if base.Ui32(v563) < base.Ui32(int32(-62)) {
		v628 = v558
		goto L154
	} else {
		goto L157
	}
L157:
	;
	if base.Ui32(v563) <= base.Ui32(int32(-33)) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	if base.Ui32(l4) < base.Ui32(v552+int32(2)) {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	goto L160
L160:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v563) {
		v628 = v558
		goto L154
	} else {
		goto L165
	}
L161:
	;
	v634 = int32(-102)
	goto L150
L162:
	;
	goto L163
L163:
	;
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 1, 1))))
	v581 = (v577 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v581) {
		v628 = v558
		goto L154
	} else {
		goto L164
	}
L164:
	;
	v622 = v565<<(uint(int32(6))%32)&int32(1984) | v581
	v623 = int32(2)
	goto L155
L165:
	;
	if base.Ui32(l4) < base.Ui32(v552+int32(3)) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v634 = int32(-103)
	goto L150
L167:
	;
	goto L168
L168:
	;
	v596 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 1, 1))))
	if int32(-65) < v596 {
		v628 = v558
		goto L154
	} else {
		goto L169
	}
L169:
	;
	v599 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 2, 1))))
	if int32(-65) < v599 {
		v628 = v558
		goto L154
	} else {
		goto L170
	}
L170:
	;
	if base.B2i32(v563 == int32(-32))&base.B2i32(base.Ui32(v596) < base.Ui32(int32(-96))) != 0 {
		v628 = v558
		goto L154
	} else {
		goto L171
	}
L171:
	;
	v607 = int32(63)
	v622 = v599&v607 | (v565<<(uint(int32(12))%32)&int32(61440) | v596&v607<<(uint(int32(6))%32))
	v623 = int32(3)
	goto L155
L172:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v640 = v638
	v641 = v634 + v552
	goto L147
L173:
	;
	if v655 == l2 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	v811 = v796
	goto L1
L175:
	;
	v811 = int32(-1)
	goto L1
L176:
	;
	goto L177
L177:
	;
	v677 = v655
	goto L179
L178:
	;
	v796 = F_my_wildcmp_utf8mb3_general_ci_impl(m, l0, v792, l2, v641, l4, l5, l6, l7, l8+v642)
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L4
	} else {
		goto L205
	}
L179:
	;
	if base.Ui32(l2) <= base.Ui32(v677) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v811 = int32(-1)
	goto L1
L181:
	;
	v811 = int32(1)
	goto L1
L182:
	;
	goto L183
L183:
	;
	v698 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 1))))
	v700 = v698 & int32(255)
	if int32(0) <= v698 {
		v754 = v700
		v759 = int32(1)
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v760 = int32(65533)
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 4)))
	if base.Ui32(v763) < base.Ui32(v754) {
		v781 = v760
		goto L197
	} else {
		goto L198
	}
L185:
	;
	v704 = int32(1)
	if base.Ui32(v698) < base.Ui32(int32(-62)) {
		v811 = v704
		goto L1
	} else {
		goto L186
	}
L186:
	;
	if base.Ui32(v698) <= base.Ui32(int32(-33)) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	if base.Ui32(l2) < base.Ui32(v677+int32(2)) {
		v811 = v704
		goto L1
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v698) {
		v811 = v704
		goto L1
	} else {
		goto L192
	}
L190:
	;
	v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 1, 1))))
	v716 = (v712 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v716) {
		v811 = v704
		goto L1
	} else {
		goto L191
	}
L191:
	;
	v754 = v700<<(uint(int32(6))%32)&int32(1984) | v716
	v759 = int32(2)
	goto L184
L192:
	;
	if base.Ui32(l2) < base.Ui32(v677+int32(3)) {
		v811 = v704
		goto L1
	} else {
		goto L193
	}
L193:
	;
	v730 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 1, 1))))
	if int32(-65) < v730 {
		v811 = v704
		goto L1
	} else {
		goto L194
	}
L194:
	;
	v733 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 2, 1))))
	if int32(-65) < v733 {
		v811 = v704
		goto L1
	} else {
		goto L195
	}
L195:
	;
	if base.B2i32(v698 == int32(-32))&base.B2i32(base.Ui32(v730) < base.Ui32(int32(-96))) != 0 {
		v811 = v704
		goto L1
	} else {
		goto L196
	}
L196:
	;
	v741 = int32(63)
	v754 = v733&v741 | (v700<<(uint(int32(12))%32)&int32(61440) | v730&v741<<(uint(int32(6))%32))
	v759 = int32(3)
	goto L184
L197:
	;
	if base.Ui32(v763) < base.Ui32(v640) {
		v791 = v760
		goto L200
	} else {
		goto L201
	}
L198:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 8, 4)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765+int32(base.Ui32(v754)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v771 == int32(0) {
		v781 = v754
		goto L197
	} else {
		goto L199
	}
L199:
	;
	v779 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771+v754&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v781 = v779
	goto L197
L200:
	;
	v792 = v677 + v759
	if v781 == v791 {
		goto L178
	} else {
		goto L203
	}
L201:
	;
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 8, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783+int32(base.Ui32(v640)>>(uint(int32(8))%32))<<(uint(int32(2))%32))), 0, 4)))
	if v785 == int32(0) {
		v791 = v640
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785+v640&int32(255)<<(uint(v642)%32))), 0, 2))))
	v791 = v789
	goto L200
L203:
	;
	if v792 != l2 {
		v677 = v792
		goto L179
	} else {
		goto L204
	}
L204:
	;
	goto L180
L205:
	;
	if int32(0) < v796 {
		v655 = v792
		goto L173
	} else {
		goto L206
	}
L206:
	;
	goto L174
}
