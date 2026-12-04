package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wildcmp_utf8mb3_general_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_utf8mb3_general_as_ci_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_utf8mb3_general_as_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v398 int32
	_ = v398
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v603 int32
	_ = v603
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v651 int32
	_ = v651
	var v672 int32
	_ = v672
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v735 int32
	_ = v735
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v763 int32
	_ = v763
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v804 int32
	_ = v804
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968920, 0, 4)))
	if v25 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(16)
	return v804
L2:
	;
	if l3 != l4 {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v28 = m.T0[v25].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v28 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v804 = int32(1)
	goto L1
L7:
	;
	if v41 == l4 {
		goto L72
	} else {
		goto L73
	}
L8:
	;
	v39 = l1
	v41 = l3
	goto L11
L9:
	;
	v313 = l1
	goto L10
L10:
	;
	v804 = base.B2i32(v313 != l2)
	goto L1
L11:
	;
	if base.Ui32(l4) <= base.Ui32(v41) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v313 = v310
	goto L10
L13:
	;
	v804 = int32(1)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	v61 = v59 & int32(255)
	if int32(0) <= v59 {
		v115 = v61
		v120 = int32(1)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v115
	if l7 == v115 {
		goto L7
	} else {
		goto L29
	}
L17:
	;
	v65 = int32(1)
	if base.Ui32(v59) < base.Ui32(int32(-62)) {
		v804 = v65
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v59) <= base.Ui32(int32(-33)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(l4) < base.Ui32(v41+int32(2)) {
		v804 = v65
		goto L1
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v59) {
		v804 = v65
		goto L1
	} else {
		goto L24
	}
L22:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	v77 = (v73 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v77) {
		v804 = v65
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v115 = v61<<(uint(int32(6))%32)&int32(1984) | v77
	v120 = int32(2)
	goto L16
L24:
	;
	if base.Ui32(l4) < base.Ui32(v41+int32(3)) {
		v804 = v65
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	if int32(-65) < v91 {
		v804 = v65
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	if int32(-65) < v94 {
		v804 = v65
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if base.B2i32(v59 == int32(-32))&base.B2i32(base.Ui32(v91) < base.Ui32(int32(-96))) != 0 {
		v804 = v65
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v102 = int32(63)
	v115 = v94&v102 | (v61<<(uint(int32(12))%32)&int32(61440) | v91&v102<<(uint(int32(6))%32))
	v120 = int32(3)
	goto L16
L29:
	;
	v124 = v41 + v120
	v126 = base.B2i32(l5 != v115) | base.B2i32(base.Ui32(l4) <= base.Ui32(v124))
	if v126 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v131 = v129 & int32(255)
	if int32(0) <= v129 {
		v185 = v131
		v190 = int32(1)
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v193 = v124
	v194 = v115
	goto L32
L32:
	;
	if base.Ui32(l2) <= base.Ui32(v39) {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v185
	v193 = v124 + v190
	v194 = v185
	goto L32
L34:
	;
	v135 = int32(1)
	if base.Ui32(v129) < base.Ui32(int32(-62)) {
		v804 = v135
		goto L1
	} else {
		goto L35
	}
L35:
	;
	if base.Ui32(v129) <= base.Ui32(int32(-33)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if base.Ui32(l4) < base.Ui32(v124+int32(2)) {
		v804 = v135
		goto L1
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v129) {
		v804 = v135
		goto L1
	} else {
		goto L41
	}
L39:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
	v147 = (v143 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v147) {
		v804 = v135
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v185 = v131<<(uint(int32(6))%32)&int32(1984) | v147
	v190 = int32(2)
	goto L33
L41:
	;
	if base.Ui32(l4) < base.Ui32(v124+int32(3)) {
		v804 = v135
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v161 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
	if int32(-65) < v161 {
		v804 = v135
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v164 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
	if int32(-65) < v164 {
		v804 = v135
		goto L1
	} else {
		goto L44
	}
L44:
	;
	if base.B2i32(v129 == int32(-32))&base.B2i32(base.Ui32(v161) < base.Ui32(int32(-96))) != 0 {
		v804 = v135
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v172 = int32(63)
	v185 = v164&v172 | (v131<<(uint(int32(12))%32)&int32(61440) | v161&v172<<(uint(int32(6))%32))
	v190 = int32(3)
	goto L33
L46:
	;
	v804 = int32(1)
	goto L1
L47:
	;
	goto L48
L48:
	;
	v201 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v203 = v201 & int32(255)
	if int32(0) <= v201 {
		v257 = v203
		v262 = int32(1)
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v126&base.B2i32(l6 == v194) != 0 {
		goto L62
	} else {
		goto L63
	}
L50:
	;
	v207 = int32(1)
	if base.Ui32(v201) < base.Ui32(int32(-62)) {
		v804 = v207
		goto L1
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(v201) <= base.Ui32(int32(-33)) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if base.Ui32(l2) < base.Ui32(v39+int32(2)) {
		v804 = v207
		goto L1
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v201) {
		v804 = v207
		goto L1
	} else {
		goto L57
	}
L55:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	v219 = (v215 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v219) {
		v804 = v207
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v257 = v203<<(uint(int32(6))%32)&int32(1984) | v219
	v262 = int32(2)
	goto L49
L57:
	;
	if base.Ui32(l2) < base.Ui32(v39+int32(3)) {
		v804 = v207
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if int32(-65) < v233 {
		v804 = v207
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v236 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
	if int32(-65) < v236 {
		v804 = v207
		goto L1
	} else {
		goto L60
	}
L60:
	;
	if base.B2i32(v201 == int32(-32))&base.B2i32(base.Ui32(v233) < base.Ui32(int32(-96))) != 0 {
		v804 = v207
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v244 = int32(63)
	v257 = v236&v244 | (v203<<(uint(int32(12))%32)&int32(61440) | v233&v244<<(uint(int32(6))%32))
	v262 = int32(3)
	goto L49
L62:
	;
	v310 = v39 + v262
	if v193 != l4 {
		v39 = v310
		v41 = v193
		goto L11
	} else {
		goto L71
	}
L63:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if base.Ui32(v266) < base.Ui32(v257) {
		v283 = v257
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if base.Ui32(v266) < base.Ui32(v194) {
		v301 = v194
		goto L67
	} else {
		goto L68
	}
L65:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(base.Ui32(v257)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v274 == int32(0) {
		v283 = v257
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v257&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v283 = v282
	goto L64
L67:
	;
	if v301 == v283 {
		goto L62
	} else {
		goto L70
	}
L68:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+int32(base.Ui32(v194)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v292 == int32(0) {
		v301 = v194
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292+v194&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v301 = v300
	goto L67
L70:
	;
	v804 = int32(1)
	goto L1
L71:
	;
	goto L12
L72:
	;
	v804 = int32(0)
	goto L1
L73:
	;
	goto L74
L74:
	;
	v335 = v39
	v337 = v41
	goto L76
L75:
	;
	if v335 == l2 {
		goto L119
	} else {
		goto L120
	}
L76:
	;
	if base.Ui32(l4) <= base.Ui32(v337) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v804 = int32(0)
	goto L1
L78:
	;
	v804 = int32(1)
	goto L1
L79:
	;
	goto L80
L80:
	;
	v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	v357 = v355 & int32(255)
	if int32(0) <= v355 {
		v411 = v357
		v416 = int32(1)
		goto L81
	} else {
		goto L82
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v411
	if l7 == v411 {
		goto L94
	} else {
		goto L95
	}
L82:
	;
	v361 = int32(1)
	if base.Ui32(v355) < base.Ui32(int32(-62)) {
		v804 = v361
		goto L1
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v355) <= base.Ui32(int32(-33)) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	if base.Ui32(l4) < base.Ui32(v337+int32(2)) {
		v804 = v361
		goto L1
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v355) {
		v804 = v361
		goto L1
	} else {
		goto L89
	}
L87:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	v373 = (v369 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v373) {
		v804 = v361
		goto L1
	} else {
		goto L88
	}
L88:
	;
	v411 = v357<<(uint(int32(6))%32)&int32(1984) | v373
	v416 = int32(2)
	goto L81
L89:
	;
	if base.Ui32(l4) < base.Ui32(v337+int32(3)) {
		v804 = v361
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v387 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	if int32(-65) < v387 {
		v804 = v361
		goto L1
	} else {
		goto L91
	}
L91:
	;
	v390 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 2, 1))))
	if int32(-65) < v390 {
		v804 = v361
		goto L1
	} else {
		goto L92
	}
L92:
	;
	if base.B2i32(v355 == int32(-32))&base.B2i32(base.Ui32(v387) < base.Ui32(int32(-96))) != 0 {
		v804 = v361
		goto L1
	} else {
		goto L93
	}
L93:
	;
	v398 = int32(63)
	v411 = v390&v398 | (v357<<(uint(int32(12))%32)&int32(61440) | v387&v398<<(uint(int32(6))%32))
	v416 = int32(3)
	goto L81
L94:
	;
	v419 = v337 + v416
	if v419 != l4 {
		v337 = v419
		goto L76
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	if l6 != v411 {
		goto L75
	} else {
		goto L98
	}
L97:
	;
	v804 = int32(0)
	goto L1
L98:
	;
	if base.Ui32(l2) <= base.Ui32(v335) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v804 = int32(1)
	goto L1
L100:
	;
	goto L101
L101:
	;
	v425 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	if int32(0) <= v425 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v461 = v337 + v416
	if v461 != l4 {
		v335 = v335 + v457
		v337 = v461
		goto L76
	} else {
		goto L118
	}
L103:
	;
	v457 = int32(1)
	goto L102
L104:
	;
	goto L105
L105:
	;
	v429 = int32(1)
	if base.Ui32(v425) < base.Ui32(int32(-62)) {
		v804 = v429
		goto L1
	} else {
		goto L106
	}
L106:
	;
	if base.Ui32(v425) <= base.Ui32(int32(-33)) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	if base.Ui32(l2) < base.Ui32(v335+int32(2)) {
		v804 = v429
		goto L1
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v425) {
		v804 = v429
		goto L1
	} else {
		goto L112
	}
L110:
	;
	v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 1, 1))))
	if int32(-64) <= v437 {
		v804 = v429
		goto L1
	} else {
		goto L111
	}
L111:
	;
	v457 = int32(2)
	goto L102
L112:
	;
	if base.Ui32(l2) < base.Ui32(v335+int32(3)) {
		v804 = v429
		goto L1
	} else {
		goto L113
	}
L113:
	;
	v446 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 1, 1))))
	if int32(-65) < v446 {
		v804 = v429
		goto L1
	} else {
		goto L114
	}
L114:
	;
	v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 2, 1))))
	if int32(-65) < v449 {
		v804 = v429
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v452 = int32(3)
	if v425 != int32(-32) {
		v457 = v452
		goto L102
	} else {
		goto L116
	}
L116:
	;
	if base.Ui32(v446) < base.Ui32(int32(-96)) {
		v804 = v429
		goto L1
	} else {
		goto L117
	}
L117:
	;
	v457 = v452
	goto L102
L118:
	;
	goto L77
L119:
	;
	v804 = int32(-1)
	goto L1
L120:
	;
	goto L121
L121:
	;
	v466 = int32(1)
	v469 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v337) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	if v545 <= int32(0) {
		v804 = v466
		goto L1
	} else {
		goto L144
	}
L123:
	;
	v545 = int32(-101)
	goto L122
L124:
	;
	goto L125
L125:
	;
	v474 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	v476 = v474 & int32(255)
	if int32(0) <= v474 {
		v533 = v476
		v534 = int32(1)
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v545 = v539
	goto L122
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(12))), 0, 4))) = v533
	v539 = v534
	goto L126
L128:
	;
	if base.Ui32(v474) < base.Ui32(int32(-62)) {
		v539 = v469
		goto L126
	} else {
		goto L129
	}
L129:
	;
	if base.Ui32(v474) <= base.Ui32(int32(-33)) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	if base.Ui32(l4) < base.Ui32(v337+int32(2)) {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	goto L132
L132:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v474) {
		v539 = v469
		goto L126
	} else {
		goto L137
	}
L133:
	;
	v545 = int32(-102)
	goto L122
L134:
	;
	goto L135
L135:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	v492 = (v488 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v492) {
		v539 = v469
		goto L126
	} else {
		goto L136
	}
L136:
	;
	v533 = v476<<(uint(int32(6))%32)&int32(1984) | v492
	v534 = int32(2)
	goto L127
L137:
	;
	if base.Ui32(l4) < base.Ui32(v337+int32(3)) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v545 = int32(-103)
	goto L122
L139:
	;
	goto L140
L140:
	;
	v507 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	if int32(-65) < v507 {
		v539 = v469
		goto L126
	} else {
		goto L141
	}
L141:
	;
	v510 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 2, 1))))
	if int32(-65) < v510 {
		v539 = v469
		goto L126
	} else {
		goto L142
	}
L142:
	;
	if base.B2i32(v474 == int32(-32))&base.B2i32(base.Ui32(v507) < base.Ui32(int32(-96))) != 0 {
		v539 = v469
		goto L126
	} else {
		goto L143
	}
L143:
	;
	v518 = int32(63)
	v533 = v510&v518 | (v476<<(uint(int32(12))%32)&int32(61440) | v507&v518<<(uint(int32(6))%32))
	v534 = int32(3)
	goto L127
L144:
	;
	v548 = v337 + v545
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v549 != l5 {
		v636 = v549
		v637 = v548
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v651 = v335
	goto L171
L146:
	;
	if base.Ui32(l4) <= base.Ui32(v548) {
		v636 = v549
		v637 = v548
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v554 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v548) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v630 <= int32(0) {
		v804 = v466
		goto L1
	} else {
		goto L170
	}
L149:
	;
	v630 = int32(-101)
	goto L148
L150:
	;
	goto L151
L151:
	;
	v559 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	v561 = v559 & int32(255)
	if int32(0) <= v559 {
		v618 = v561
		v619 = int32(1)
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v630 = v624
	goto L148
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(12))), 0, 4))) = v618
	v624 = v619
	goto L152
L154:
	;
	if base.Ui32(v559) < base.Ui32(int32(-62)) {
		v624 = v554
		goto L152
	} else {
		goto L155
	}
L155:
	;
	if base.Ui32(v559) <= base.Ui32(int32(-33)) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	if base.Ui32(l4) < base.Ui32(v548+int32(2)) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	goto L158
L158:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v559) {
		v624 = v554
		goto L152
	} else {
		goto L163
	}
L159:
	;
	v630 = int32(-102)
	goto L148
L160:
	;
	goto L161
L161:
	;
	v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 1, 1))))
	v577 = (v573 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v577) {
		v624 = v554
		goto L152
	} else {
		goto L162
	}
L162:
	;
	v618 = v561<<(uint(int32(6))%32)&int32(1984) | v577
	v619 = int32(2)
	goto L153
L163:
	;
	if base.Ui32(l4) < base.Ui32(v548+int32(3)) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v630 = int32(-103)
	goto L148
L165:
	;
	goto L166
L166:
	;
	v592 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 1, 1))))
	if int32(-65) < v592 {
		v624 = v554
		goto L152
	} else {
		goto L167
	}
L167:
	;
	v595 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 2, 1))))
	if int32(-65) < v595 {
		v624 = v554
		goto L152
	} else {
		goto L168
	}
L168:
	;
	if base.B2i32(v559 == int32(-32))&base.B2i32(base.Ui32(v592) < base.Ui32(int32(-96))) != 0 {
		v624 = v554
		goto L152
	} else {
		goto L169
	}
L169:
	;
	v603 = int32(63)
	v618 = v595&v603 | (v561<<(uint(int32(12))%32)&int32(61440) | v592&v603<<(uint(int32(6))%32))
	v619 = int32(3)
	goto L153
L170:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v636 = v634
	v637 = v630 + v548
	goto L145
L171:
	;
	if v651 == l2 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	v804 = v788
	goto L1
L173:
	;
	v804 = int32(-1)
	goto L1
L174:
	;
	goto L175
L175:
	;
	v672 = v651
	goto L177
L176:
	;
	v788 = F_my_wildcmp_utf8mb3_general_as_ci_impl(m, l0, v784, l2, v637, l4, l5, l6, l7, l8+int32(1))
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L4
	} else {
		goto L203
	}
L177:
	;
	if base.Ui32(l2) <= base.Ui32(v672) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v804 = int32(-1)
	goto L1
L179:
	;
	v804 = int32(1)
	goto L1
L180:
	;
	goto L181
L181:
	;
	v692 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 1))))
	v694 = v692 & int32(255)
	if int32(0) <= v692 {
		v748 = v694
		v753 = int32(1)
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4)))
	if base.Ui32(v755) < base.Ui32(v748) {
		v772 = v748
		goto L195
	} else {
		goto L196
	}
L183:
	;
	v698 = int32(1)
	if base.Ui32(v692) < base.Ui32(int32(-62)) {
		v804 = v698
		goto L1
	} else {
		goto L184
	}
L184:
	;
	if base.Ui32(v692) <= base.Ui32(int32(-33)) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	if base.Ui32(l2) < base.Ui32(v672+int32(2)) {
		v804 = v698
		goto L1
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v692) {
		v804 = v698
		goto L1
	} else {
		goto L190
	}
L188:
	;
	v706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 1, 1))))
	v710 = (v706 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v710) {
		v804 = v698
		goto L1
	} else {
		goto L189
	}
L189:
	;
	v748 = v694<<(uint(int32(6))%32)&int32(1984) | v710
	v753 = int32(2)
	goto L182
L190:
	;
	if base.Ui32(l2) < base.Ui32(v672+int32(3)) {
		v804 = v698
		goto L1
	} else {
		goto L191
	}
L191:
	;
	v724 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 1, 1))))
	if int32(-65) < v724 {
		v804 = v698
		goto L1
	} else {
		goto L192
	}
L192:
	;
	v727 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 2, 1))))
	if int32(-65) < v727 {
		v804 = v698
		goto L1
	} else {
		goto L193
	}
L193:
	;
	if base.B2i32(v692 == int32(-32))&base.B2i32(base.Ui32(v724) < base.Ui32(int32(-96))) != 0 {
		v804 = v698
		goto L1
	} else {
		goto L194
	}
L194:
	;
	v735 = int32(63)
	v748 = v727&v735 | (v694<<(uint(int32(12))%32)&int32(61440) | v724&v735<<(uint(int32(6))%32))
	v753 = int32(3)
	goto L182
L195:
	;
	if base.Ui32(v755) < base.Ui32(v636) {
		v782 = v636
		goto L198
	} else {
		goto L199
	}
L196:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 4, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757+int32(base.Ui32(v748)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v763 == int32(0) {
		v772 = v748
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763+v748&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v772 = v771
	goto L195
L198:
	;
	v784 = v672 + v753
	if v772 == v782 {
		goto L176
	} else {
		goto L201
	}
L199:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 4, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+int32(base.Ui32(v636)>>(uint(int32(8))%32))<<(uint(int32(2))%32))), 0, 4)))
	if v777 == int32(0) {
		v782 = v636
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777+v636&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v782 = v781
	goto L198
L201:
	;
	if v784 != l2 {
		v672 = v784
		goto L177
	} else {
		goto L202
	}
L202:
	;
	goto L178
L203:
	;
	if int32(0) < v788 {
		v651 = v784
		goto L171
	} else {
		goto L204
	}
L204:
	;
	goto L172
}
