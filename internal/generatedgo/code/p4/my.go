package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_aes_crypt_finish(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			v12 = v7
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				return v12
			}
		}
	} else {
		v12 = int32(-101)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F_my_char_weight_put(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v501 int32
	_ = v501
	v8 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	if l3 == v8 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(16)
	return base.I32_extend8_s(v501)
L2:
	;
	v23 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v23
	v501 = base.B2i32(l6 != v23)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l6 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v488 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 2))) = uint16(v488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v473
	v501 = v482
	goto L1
L6:
	;
	v473 = int32(0)
	v474 = l2
	v482 = v8
	goto L5
L7:
	;
	goto L8
L8:
	;
	v31 = l3 - int32(1)
	v38 = int32(0)
	v39 = l2
	v42 = l5
	v43 = l6
	v47 = v8
	goto L9
L9:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v43) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v473 = v453
	v474 = v454
	v482 = v471
	goto L5
L11:
	;
	v419 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 2))))
	if v419 == int32(0) {
		v453 = v38
		v454 = v39
		v459 = v419
		goto L92
	} else {
		goto L93
	}
L12:
	;
	v405 = v383 + int32(24)
	v408 = v43 - v389
	v418 = v42 + v389<<(uint(int32(2))%32)
	goto L11
L13:
	;
	v65 = v43 << (uint(int32(2)) % 32)
	v66 = v43
	goto L16
L14:
	;
	goto L15
L15:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v228) < base.Ui32(v227) {
		goto L57
	} else {
		goto L58
	}
L16:
	;
	if base.Ui32(int32(6)) < base.Ui32(v66) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v207 = int32(1)
	v208 = v66 - v207
	if base.Ui32(v207) < base.Ui32(v208) {
		v65 = v65 - int32(4)
		v66 = v208
		goto L16
	} else {
		goto L55
	}
L19:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v75 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v81 = v78 + v75*int32(60)
	v83 = v66 << (uint(int32(2)) % 32)
	if v66 == int32(6) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v89 = v78
	goto L24
L22:
	;
	goto L23
L23:
	;
	v139 = v78
	goto L39
L24:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(58))), 0, 1))))
	if v104 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v134 = v89 + int32(60)
	if base.Ui32(v134) < base.Ui32(v81) {
		v89 = v134
		goto L24
	} else {
		goto L38
	}
L27:
	;
	v105 = int32(0)
	if v83 == v105 {
		v129 = v105
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v129 != 0 {
		goto L26
	} else {
		goto L37
	}
L29:
	;
	goto L28
L30:
	;
	v110 = v89
	v111 = v42
	v112 = v83
	goto L31
L31:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if v116 == v117 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v129 = v116 - v117
	goto L29
L33:
	;
	v119 = int32(1)
	v124 = v112 - v119
	if v124 != 0 {
		v110 = v110 + v119
		v111 = v111 + v119
		v112 = v124
		goto L31
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	v129 = v105
	goto L29
L37:
	;
	v383 = v89
	v389 = int32(6)
	goto L12
L38:
	;
	goto L18
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v65)), 0, 4)))
	if v153 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L18
L41:
	;
	v187 = v139 + int32(60)
	if base.Ui32(v187) < base.Ui32(v81) {
		v139 = v187
		goto L39
	} else {
		goto L54
	}
L42:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(58))), 0, 1))))
	if v156 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v157 = int32(0)
	if v83 == v157 {
		v181 = v157
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v181 == int32(0) {
		v383 = v139
		v389 = v66
		goto L12
	} else {
		goto L53
	}
L45:
	;
	goto L44
L46:
	;
	v162 = v139
	v163 = v42
	v164 = v83
	goto L47
L47:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v168 == v169 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v181 = v168 - v169
	goto L45
L49:
	;
	v171 = int32(1)
	v176 = v164 - v171
	if v176 != 0 {
		v162 = v162 + v171
		v163 = v163 + v171
		v164 = v176
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	goto L48
L52:
	;
	v181 = v157
	goto L45
L53:
	;
	goto L41
L54:
	;
	goto L40
L55:
	;
	goto L17
L56:
	;
	v405 = v375
	v408 = v43 - int32(1)
	v418 = v42 + int32(4)
	goto L11
L57:
	;
	v250 = int32(0)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	switch v252 {
	case 0:
		goto L64
	case 1:
		v365 = int32(32)
		v366 = v250
		goto L60
	case 2:
		goto L63
	default:
		goto L62
	}
L58:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v232 = int32(base.Ui32(v227) >> (uint(int32(8)) % 32))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+v232<<(uint(int32(2))%32))), 0, 4)))
	if v236 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v232)), 0, 1))))
	v375 = v236 + v241*(v227&int32(255))<<(uint(int32(1))%32)
	goto L56
L60:
	;
	v367 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 14, 2))) = uint16(v367)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 2))) = uint16(v366)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10, 2))) = uint16(v365)
	v375 = v19 + int32(10)
	goto L56
L61:
	;
	v365 = int32(base.Ui32(v227)>>(uint(int32(15))%32)) | int32(-1216)
	v366 = v227 | int32(-32768)
	goto L60
L62:
	;
	v365 = int32(1)
	v366 = v250
	goto L60
L63:
	;
	v365 = int32(2)
	v366 = v250
	goto L60
L64:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v253) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261<<(uint(int32(1))%32))), 13654136, 2))))
	v365 = int32(64321)
	v366 = v354 | int32(-32768)
	goto L60
L66:
	;
	if base.Ui32(v227-int32(19968)) < base.Ui32(int32(20992)) {
		goto L61
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(v227-int32(19968)) < base.Ui32(int32(20902)) {
		goto L86
	} else {
		goto L87
	}
L69:
	;
	v261 = v227 - int32(64014)
	if base.B2i32(base.Ui32(v261) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v261)%32))&int32(1)) != 0 {
		goto L65
	} else {
		goto L70
	}
L70:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v227, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if base.B2i32(v227&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v227-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L72:
	;
	v365 = int32(base.Ui32(v227)>>(uint(int32(15))%32)) - int32(1152)
	v366 = v227 | int32(-32768)
	goto L60
L73:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v227-int32(183970)) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v227-int32(191457)) {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	if base.Ui32(v227-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v365 = int32(64256)
	v366 = v227 + int32(4096) | int32(-32768)
	goto L60
L78:
	;
	goto L79
L79:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v227-int32(111360)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v365 = int32(64257)
	v366 = v227 + int32(20112) | int32(-32768)
	goto L60
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v227-int32(101632)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v365 = int32(64258)
	v366 = v227 + int32(29952) | int32(-32768)
	goto L60
L84:
	;
	goto L85
L85:
	;
	v365 = int32(base.Ui32(v227)>>(uint(int32(15))%32)) - int32(1088)
	v366 = v227 | int32(-32768)
	goto L60
L86:
	;
	v342 = int32(-1216)
	goto L88
L87:
	;
	v342 = int32(-1088)
	goto L88
L88:
	;
	if base.Ui32(v227-int32(13312)) < base.Ui32(int32(6582)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v347 = int32(-1152)
	goto L91
L90:
	;
	v347 = v342
	goto L91
L91:
	;
	v365 = int32(base.Ui32(v227)>>(uint(int32(15))%32)) + v347
	v366 = v227 | int32(-32768)
	goto L60
L92:
	;
	if v459 != 0 {
		goto L99
	} else {
		goto L100
	}
L93:
	;
	if base.Ui32(v31) <= base.Ui32(v38) {
		v453 = v38
		v454 = v39
		v459 = v419
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v426 = v38
	v427 = v39
	v428 = v405 + int32(2)
	v432 = v419
	goto L95
L95:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 2))) = uint16(v432)
	v443 = v426 + int32(1)
	v445 = v427 + int32(2)
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 2))))
	if v446 == int32(0) {
		v453 = v443
		v454 = v445
		v459 = v446
		goto L92
	} else {
		goto L97
	}
L96:
	;
	v453 = v443
	v454 = v445
	v459 = v446
	goto L92
L97:
	;
	if base.Ui32(v443) < base.Ui32(v31) {
		v426 = v443
		v427 = v445
		v428 = v428 + int32(2)
		v432 = v446
		goto L95
	} else {
		goto L98
	}
L98:
	;
	goto L96
L99:
	;
	v469 = int32(1)
	goto L101
L100:
	;
	v469 = v47
	goto L101
L101:
	;
	if v453 == v31 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v471 = v469
	goto L104
L103:
	;
	v471 = v47
	goto L104
L104:
	;
	if v408 != 0 {
		v38 = v453
		v39 = v454
		v42 = v418
		v43 = v408
		v47 = v471
		goto L9
	} else {
		goto L105
	}
L105:
	;
	goto L10
}
func F_my_charpos_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = l3
	v11 = l1
	goto L4
L2:
	;
	v32 = l1
	goto L3
L3:
	;
	return v32 - l1
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, l0, v11, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v32 = v25
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	if v15 <= int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return l2 + int32(2) - l1
L9:
	;
	goto L10
L10:
	;
	v25 = v11 + v15
	v27 = v10 - int32(1)
	if v27 != 0 {
		v10 = v27
		v11 = v25
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L5
}
func F_my_close(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18894988, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v15) <= base.Ui32(l0) {
		v33 = v3
	} else {
		v18 = l0 << (uint(int32(3)) % 32)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
		v21 = v18 + v20
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
		if v22 == int32(0) {
			v33 = v3
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v26 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v26
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v18)), 4, 4))) = v26
			v33 = v25
		}
	}
	v36 = F___wrap_close(m, l0)
	mBase = m.M
	if v36 == int32(0) {
		if v33 != 0 {
			F_my_free(m, v33)
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return int32(0)
			} else {
				v75 = base.AtomicRmwAdd32(m, int32(0), int32(18894996), int32(-1))
				m.G0 = v10 + int32(16)
				return v36
			}
		} else {
			v75 = base.AtomicRmwAdd32(m, int32(0), int32(18894996), int32(-1))
			m.G0 = v10 + int32(16)
			return v36
		}
	} else {
		v39 = m.G1
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
		v41 = m.G1
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v40
		if l1&int32(24) != 0 {
			v49 = int32(0)
		} else {
			v49 = v13
		}
		v50 = v49 | l1
		if v50&int32(24) == int32(0) {
			if v33 != 0 {
				F_my_free(m, v33)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v75 = base.AtomicRmwAdd32(m, int32(0), int32(18894996), int32(-1))
					m.G0 = v10 + int32(16)
					return v36
				}
			} else {
				v75 = base.AtomicRmwAdd32(m, int32(0), int32(18894996), int32(-1))
				m.G0 = v10 + int32(16)
				return v36
			}
		} else {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v33
			v58 = int32(4)
			F_my_error(m, v58, v50&int32(1088)|v58, v10)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return int32(0)
			} else {
				if v33 != 0 {
					F_my_free(m, v33)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						v75 = base.AtomicRmwAdd32(m, int32(0), int32(18894996), int32(-1))
						m.G0 = v10 + int32(16)
						return v36
					}
				} else {
					v75 = base.AtomicRmwAdd32(m, int32(0), int32(18894996), int32(-1))
					m.G0 = v10 + int32(16)
					return v36
				}
			}
		}
	}
}
func F_my_collation_get_by_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v101 int32
	_ = v101
	v7 = m.G0
	v9 = v7 - int32(544)
	m.G0 = v9
	F___pthread_once(m)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = F_get_collation_number(m, l1, l2)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v17)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(663)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(664)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(665)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(666)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(667)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521856, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v30
			if v15 != 0 {
				v32 = F_get_internal_charset(m, l0, v15, l2)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = v32
					if l2&int32(16) == int32(0) {
						m.G0 = v9 + int32(544)
						return v34
					} else {
						if v34 != 0 {
							m.G0 = v9 + int32(544)
							return v34
						} else {
							v40 = v9 + int32(16)
							v43 = m.G0
							v45 = v43 - int32(48)
							m.G0 = v45
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919280, 0, 4)))
							if v48 != 0 {
								v50 = F_strmake(m, v40, v48, int32(511))
								mBase = m.M
							} else {
								v52 = F_test_if_hard_path(m, int32(8630498))
								mBase = m.M
								if v52 == int32(0) {
									v57 = F_is_prefix(m, int32(8630498), int32(8573876))
									mBase = m.M
									if v57 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(16))), 0, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = int32(8826264)
										v76 = int32(8827215)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = v76
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = int32(8630498)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v76
										v83 = F_strxmov(m, v40, int32(8573876), v45)
										mBase = m.M
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4))) = int32(8826264)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = int32(8827215)
										v69 = F_strxmov(m, v40, int32(8630498), v45+int32(32))
										mBase = m.M
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4))) = int32(8826264)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = int32(8827215)
									v69 = F_strxmov(m, v40, int32(8630498), v45+int32(32))
									mBase = m.M
								}
							}
							v84 = F_convert_dirname(m, v40, v40)
							mBase = m.M
							m.G0 = v45 + int32(48)
							v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8574979, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 2))) = uint16(v89)
							v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8574971, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8))) = v92
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
							F_my_error(m, int32(28), int32(4), v9)
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(544)
								return v34
							}
						}
					}
				}
			} else {
				v34 = int32(0)
				if l2&int32(16) == int32(0) {
					m.G0 = v9 + int32(544)
					return v34
				} else {
					if v34 != 0 {
						m.G0 = v9 + int32(544)
						return v34
					} else {
						v40 = v9 + int32(16)
						v43 = m.G0
						v45 = v43 - int32(48)
						m.G0 = v45
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919280, 0, 4)))
						if v48 != 0 {
							v50 = F_strmake(m, v40, v48, int32(511))
							mBase = m.M
						} else {
							v52 = F_test_if_hard_path(m, int32(8630498))
							mBase = m.M
							if v52 == int32(0) {
								v57 = F_is_prefix(m, int32(8630498), int32(8573876))
								mBase = m.M
								if v57 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(16))), 0, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = int32(8826264)
									v76 = int32(8827215)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = v76
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = int32(8630498)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v76
									v83 = F_strxmov(m, v40, int32(8573876), v45)
									mBase = m.M
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4))) = int32(8826264)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = int32(8827215)
									v69 = F_strxmov(m, v40, int32(8630498), v45+int32(32))
									mBase = m.M
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4))) = int32(8826264)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = int32(8827215)
								v69 = F_strxmov(m, v40, int32(8630498), v45+int32(32))
								mBase = m.M
							}
						}
						v84 = F_convert_dirname(m, v40, v40)
						mBase = m.M
						m.G0 = v45 + int32(48)
						v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8574979, 0, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 2))) = uint16(v89)
						v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8574971, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8))) = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
						F_my_error(m, int32(28), int32(4), v9)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int32(0)
						} else {
							m.G0 = v9 + int32(544)
							return v34
						}
					}
				}
			}
		}
	}
}
func F_my_copy(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(4432)
	m.G0 = v12
	if l2&int32(128) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = F_my_stat(m, l1, v12+int32(48), int32(0))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v28 = v4
	v29 = v4
	goto L3
L3:
	;
	v30 = int32(-1)
	v32 = F_my_open(m, l0, int32(67108864), l2)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	v23 = int32(0)
	v28 = base.B2i32(v19 != v23)
	v29 = base.B2i32(v19 == v23)
	goto L3
L6:
	;
	m.G0 = v12 + int32(4432)
	return v168
L7:
	;
	if v32 < int32(0) {
		v168 = v30
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v38 = F_my_stat(m, l0, v12+int32(192), l2)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v160 = F_my_close(m, v32, l2)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L63
	}
L10:
	;
	if v38 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v42 = m.G1
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = m.G1
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(368))), 0, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	if v28 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v43
	goto L9
L15:
	;
	base.MemoryCopy(m, v12+int32(192), v12+int32(48), int32(144))
	goto L17
L16:
	;
	goto L17
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 216, 4)))
	if l2&int32(2048) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v60 = int32(268451840)
	goto L20
L19:
	;
	v60 = int32(268468224)
	goto L20
L20:
	;
	v61 = F_my_create(m, l1, v55, v60, l2)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	if v61 < int32(0) {
		goto L9
	} else {
		goto L22
	}
L22:
	;
	goto L24
L23:
	;
	v157 = F_my_delete(m, l1, l2)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L4
	} else {
		goto L62
	}
L24:
	;
	v79 = F_my_read(m, v32, v12+int32(336), int32(4096), l2)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L4
	} else {
		goto L29
	}
L25:
	;
	v151 = F_my_close(m, v32, l2)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L4
	} else {
		goto L60
	}
L26:
	;
	goto L25
L27:
	;
	v147 = F_my_write(m, v61, v12+int32(336), v79, l2|int32(4))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L4
	} else {
		goto L58
	}
L28:
	;
	if l2&int32(4096) != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	switch v79 + int32(1) {
	case 0:
		goto L26
	case 1:
		goto L28
	default:
		goto L27
	}
L30:
	;
	v85 = F_my_sync(m, v61, l2)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v87 = F_my_close(m, v32, l2)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	if v85 != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v89 = F_my_close(m, v61, l2)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v91 = v87 | v89
	if v91|v29 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if v91 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 216, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 220, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 4)))
	v99 = int32(1)
	v105 = base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v98+v99|(v97+v99)))
	if base.Ui32(int32(2)) <= base.Ui32(v98+v99|(v97+v99)) {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	v95 = int32(-1)
	goto L42
L41:
	;
	v95 = int32(0)
	goto L42
L42:
	;
	v168 = v95
	goto L6
L43:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v98+v99|(v97+v99)) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v106 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(52)
	goto L46
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	v112 = m.G1
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = m.G1
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(368))), 0, 4)))
	goto L50
L48:
	;
	goto L49
L49:
	;
	v132 = int32(0)
	if l2&int32(64) == v132 {
		v168 = v132
		goto L6
	} else {
		goto L56
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v113
	if l2&int32(16) != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l1
	F_my_error(m, int32(35), int32(4), v12)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L4
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if l2&int32(8) != 0 {
		goto L23
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	goto L49
L56:
	;
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v137
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v139
	F_utime(m, l1, v12+int32(32))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L4
	} else {
		goto L57
	}
L57:
	;
	v168 = v132
	goto L6
L58:
	;
	if v147 == int32(0) {
		goto L24
	} else {
		goto L59
	}
L59:
	;
	goto L26
L60:
	;
	v153 = F_my_close(m, v61, l2)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L4
	} else {
		goto L61
	}
L61:
	;
	goto L23
L62:
	;
	v168 = v30
	goto L6
L63:
	;
	v168 = v30
	goto L6
}
func F_my_dirend(m *base.Module, l0 int32) {
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	if l0 != 0 {
		F_delete_dynamic(m, l0+int32(8))
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			F_free_root(m, l0+int32(36), int32(0))
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				F_my_free(m, l0)
				v12 = m.ExcPending
				if v12 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v6 = m.G0
	v8 = v6 - int32(544)
	m.G0 = v8
	v14 = int32(18493872)
	goto L4
L1:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129060, 0, 4)))
	m.T0[v54].(func(*base.Module, int32, int32, int32))(m, l0, v8+int32(16), l1)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L9
	} else {
		goto L15
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 540, 4))) = l2
	v48 = F_my_vsnprintf_ex(m, int32(18485088), v8+int32(16), int32(512), v31, l2)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L9
	} else {
		goto L14
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l0
	v41 = F_my_snprintf(m, v8+int32(16), int32(512), int32(8696334), v8)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L9
	} else {
		goto L13
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v16 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if base.Ui32(l0) < base.Ui32(v21) {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if base.Ui32(v19) < base.Ui32(l0) {
		v14 = v16
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+(l0-v26)<<(uint(int32(2))%32))), 0, 4)))
	if v31 == int32(0) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v34 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	goto L3
L13:
	;
	goto L1
L14:
	;
	goto L1
L15:
	;
	m.G0 = v8 + int32(544)
	return
}
func F_my_fill_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, v12+int32(4), v12+int32(14))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		if l2 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			v27 = l1 + l2
			v29 = l1 + int32(4)
			if base.Ui32(v29) < base.Ui32(v27) {
				v31 = v27
			} else {
				v31 = v29
			}
			v32 = l1 ^ int32(-1) + v31
			if base.Ui32(v32) < base.Ui32(int32(12)) {
				v61 = l1
				v70 = v61
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v24
					v81 = v70 + int32(4)
					if base.Ui32(v81) < base.Ui32(v27) {
						v70 = v81
						continue
					} else {
						break
					}
					break
				}
			} else {
				v35 = int32(2)
				v38 = int32(base.Ui32(v32)>>(uint(v35)%32)) + int32(1)
				v40 = v38 & int32(2147483644)
				v44, v44__h = base.Simd_p_i32x4_splat(v24)
				v46 = l1
				v47 = v40
				for {
					base.Simd_p_v128_store(m, v46, int32(0), v44, v44__h)
					v59 = v47 - int32(4)
					if v59 != 0 {
						v46 = v46 + int32(16)
						v47 = v59
						continue
					} else {
						break
					}
					break
				}
				if v40 == v38 {
				} else {
					v61 = l1 + v40<<(uint(v35)%32)
					v70 = v61
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v24
						v81 = v70 + int32(4)
						if base.Ui32(v81) < base.Ui32(v27) {
							v70 = v81
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
		m.G0 = v12 + int32(16)
		return
	}
}
func F_my_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l2
	v13 = m.G0
	v14 = int32(1024)
	v15 = v13 - v14
	m.G0 = v15
	v19 = F_my_vsnprintf_ex(m, int32(18522012), v15, v14, l1, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(1024)
	m.G0 = v10 + int32(16)
	return
L2:
	;
	return
L3:
	;
	if base.Ui32(v19) <= base.Ui32(int32(1022)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v23 = F_fputs(m, v15, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v25 = int32(2048)
	v28 = F_my_malloc(m, v25, int32(8))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L1
L8:
	;
	if v28 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v35 = v25
	v36 = v28
	goto L10
L10:
	;
	v40 = F_my_vsnprintf_ex(m, int32(18522012), v36, v35, l1, l2)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L2
	} else {
		goto L12
	}
L11:
	;
	v54 = F_fputs(m, v36, l0)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L2
	} else {
		goto L20
	}
L12:
	;
	if base.Ui32(v35-int32(1)) <= base.Ui32(v40) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	F_my_free(m, v36)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L11
L16:
	;
	if v35 < int32(0) {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v50 = v35 << (uint(int32(1)) % 32)
	v52 = F_my_malloc(m, v50, int32(8))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	if v52 != 0 {
		v35 = v50
		v36 = v52
		goto L10
	} else {
		goto L19
	}
L19:
	;
	goto L1
L20:
	;
	F_my_free(m, v36)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	goto L1
}
func F_my_get_err_msg(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v2 = int32(0)
	v6 = int32(18493872)
	goto L2
L1:
	;
	return v32
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v8 == int32(0) {
		v32 = v2
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if base.Ui32(l0) < base.Ui32(v13) {
		v32 = v2
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if base.Ui32(v11) < base.Ui32(l0) {
		v6 = v8
		goto L2
	} else {
		goto L5
	}
L5:
	;
	goto L3
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+(l0-v20)<<(uint(int32(2))%32))), 0, 4)))
	if v25 == int32(0) {
		v32 = v2
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v30 = v25
	goto L12
L11:
	;
	v30 = int32(0)
	goto L12
L12:
	;
	v32 = v30
	goto L1
}
func F_my_getcputime(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v30 int64
	_ = v30
	var v35 int32
	_ = v35
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	v3 = m.G0
	v4 = int32(16)
	v5 = v3 - v4
	m.G0 = v5
	v11 = m.G0
	v13 = v11 - v4
	m.G0 = v13
	v18 = F___wasi_clock_time_get(m, int32(3), int64(1), v13+int32(8))
	mBase = m.M
	if v18 != 0 {
		v19 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v18
		v35 = int32(-1)
	} else {
		v22 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = v22
		v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
		v25 = int64(1000000000)
		v26 = base.I64_div_u_s(v24, v25)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8))) = v26
		v30 = v24 - v26*v25
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = uint32(v30)
		v35 = v22
	}
	m.G0 = v13 + int32(16)
	if v35 == int32(0) {
		v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8)))
		v44 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))))
		v46 = base.I64_div_u_s(v44, int64(100))
		v48 = v41*int64(10000000) + v46
	} else {
		v48 = int64(0)
	}
	m.G0 = v5 + int32(16)
	return v48
}
func F_my_hrtime(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v48 int64
	_ = v48
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	v12 = m.G0
	v14 = v12 - v5
	m.G0 = v14
	v19 = F___wasi_clock_time_get(m, int32(0), int64(1), v14+int32(8))
	mBase = m.M
	if v19 != 0 {
		v20 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v19
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(0)
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
		v26 = int64(1000000000)
		v27 = base.I64_div_u_s(v25, v26)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
		v31 = v25 - v27*v26
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = uint32(v31)
	}
	m.G0 = v14 + int32(16)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
	v41 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))))
	m.G0 = v6 + int32(16)
	v48 = base.I64_div_u_s(v41, int64(1000))
	return v40*int64(1000000) + v48
}
func F_my_instr_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v123 int32
	_ = v123
	v8 = int32(0)
	if base.Ui32(l2) < base.Ui32(l4) {
		v123 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v123
L2:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+l5)), 0, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+l5)), 0, 4))) = v103
	v123 = v107
	goto L1
L4:
	;
	if l6 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v28 = l2 - l4 + int32(1)
	if v28 == int32(0) {
		v123 = v8
		goto L1
	} else {
		goto L10
	}
L7:
	;
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v19
	v101 = v19
	v102 = int32(4)
	v103 = v19
	v107 = int32(1)
	v110 = int32(8)
	goto L3
L10:
	;
	v31 = l1 + v28
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v33 = l1
	goto L11
L11:
	;
	v45 = v33 + int32(1)
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v32 != v46 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v83 = int32(2)
	if l6 == int32(0) {
		v123 = v83
		goto L1
	} else {
		goto L26
	}
L13:
	;
	if v45 == v31 {
		v123 = v8
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if l4 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v33 = v45
	goto L11
L17:
	;
	goto L12
L18:
	;
	v54 = int32(1)
	goto L19
L19:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v54)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+l3)), 0, 1))))
	if v64 == v66 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v45 != v31 {
		v33 = v45
		goto L11
	} else {
		goto L25
	}
L21:
	;
	v69 = v54 + int32(1)
	if v69 != l4 {
		v54 = v69
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	goto L17
L25:
	;
	v123 = v8
	goto L1
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v90 = v45 + (l1 ^ int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v90
	if l6 == int32(1) {
		v123 = v83
		goto L1
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v90
	v101 = v90 + l4
	v102 = int32(16)
	v103 = l4
	v107 = v83
	v110 = int32(20)
	goto L3
}
func F_my_like_range_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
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
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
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
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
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
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = l6 + l8
	v26 = l6 + l7
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v28 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(l6) < base.Ui32(v27) {
		v271 = l7
		v273 = l8
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v37 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v35 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v36 = v28 + int32(12)
	goto L7
L6:
	;
	v36 = int32(0)
	goto L7
L7:
	;
	v37 = v36
	goto L1
L8:
	;
	m.G0 = v23 + int32(16)
	return v332
L9:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v304 = base.I32_rem_u_s(l6, v303)
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 52, 4)))
	m.T0[v309].(func(*base.Module, int32, int32, int32, int32))(m, l0, v295, v26-(v304+v295), v307)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L19
	} else {
		goto L81
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v271 - l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v273 - l8
	v295 = v271
	v297 = v273
	goto L9
L11:
	;
	v39 = l1 + l2
	v40 = base.I32_div_u_s(l6, v27)
	v42 = l1
	v43 = v40
	v53 = l7
	v55 = l8
	goto L12
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v42, v39)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v271 = v253
	v273 = v256
	goto L10
L14:
	;
	v258 = v251 - int32(1)
	if v258 != 0 {
		v42 = v250
		v43 = v258
		v53 = v253
		v55 = v256
		goto L12
	} else {
		goto L80
	}
L15:
	;
	if l4 == v74 {
		goto L33
	} else {
		goto L34
	}
L16:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v89, v53, v26)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L19
	} else {
		goto L29
	}
L17:
	;
	v88 = v73 + v80
	goto L16
L18:
	;
	v332 = int32(1)
	goto L8
L19:
	;
	return int32(0)
L20:
	;
	if v65 <= int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v65 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v73 = v42 + v65
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v74 != l3 {
		goto L15
	} else {
		goto L25
	}
L24:
	;
	v271 = v53
	v273 = v55
	goto L10
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v73, v39)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	if int32(0) < v80 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	if v80 != 0 {
		v88 = v73
		goto L16
	} else {
		goto L28
	}
L28:
	;
	goto L18
L29:
	;
	if v92 <= int32(0) {
		v271 = v53
		v273 = v55
		goto L10
	} else {
		goto L30
	}
L30:
	;
	v96 = v92 + v53
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 24, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v97, v55, v25)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	if v100 <= int32(0) {
		v271 = v96
		v273 = v55
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v250 = v88
	v251 = v43
	v253 = v96
	v256 = v100 + v55
	goto L14
L33:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v106, v53, v26)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L19
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if l5 == v74 {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	if v109 <= int32(0) {
		v271 = v53
		v273 = v55
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v113 = v109 + v53
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v114, v55, v25)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L19
	} else {
		goto L38
	}
L38:
	;
	if v117 <= int32(0) {
		v271 = v113
		v273 = v55
		goto L10
	} else {
		goto L39
	}
L39:
	;
	v250 = v73
	v251 = v43
	v253 = v113
	v256 = v117 + v55
	goto L14
L40:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v124&int32(131088) != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if v37 == int32(0) {
		v228 = v73
		v229 = v43
		v231 = v53
		v232 = v55
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v127 = v53 - l7
	goto L45
L44:
	;
	v127 = l6
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = l6
	v295 = v53
	v297 = v55
	goto L9
L46:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 4)))
	v237 = m.T0[v236].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v234, v231, v26)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L19
	} else {
		goto L76
	}
L47:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v74&int32(4095))), 0, 1))))
	goto L48
L48:
	;
	if v136&int32(1) == int32(0) {
		v228 = v73
		v229 = v43
		v231 = v53
		v232 = v55
		goto L46
	} else {
		goto L49
	}
L49:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
	v145 = m.T0[v144].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(8), v73, v39)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L19
	} else {
		goto L50
	}
L50:
	;
	if v145 <= int32(0) {
		v228 = v73
		v229 = v43
		v231 = v53
		v232 = v55
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v149 == l4 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4)))
	v210 = m.T0[v209].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v207, v53, v26)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L19
	} else {
		goto L72
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = l6
	v295 = v53
	v297 = v55
	goto L9
L54:
	;
	if l5 == v149 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v149&int32(4095))), 0, 1))))
	goto L56
L56:
	;
	if v156&int32(2) == int32(0) {
		v228 = v73
		v229 = v43
		v231 = v53
		v232 = v55
		goto L46
	} else {
		goto L57
	}
L57:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v164 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v196 == int32(0) {
		v228 = v73
		v229 = v43
		v231 = v53
		v232 = v55
		goto L46
	} else {
		goto L69
	}
L59:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v169 = v165
	goto L62
L60:
	;
	goto L61
L61:
	;
	v196 = int32(0)
	goto L58
L62:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v173 != v161 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	v185 = v169 + int32(60)
	if base.Ui32(v185) < base.Ui32(v165+v164*int32(60)) {
		v169 = v185
		goto L62
	} else {
		goto L68
	}
L65:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(4))), 0, 4)))
	if v177 != v162 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(8))), 0, 4)))
	if v181 != 0 {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v196 = v169 + int32(24)
	goto L58
L68:
	;
	goto L63
L69:
	;
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 2))))
	if v199 == int32(0) {
		v228 = v73
		v229 = v43
		v231 = v53
		v232 = v55
		goto L46
	} else {
		goto L70
	}
L70:
	;
	if v43 != int32(1) {
		goto L52
	} else {
		goto L71
	}
L71:
	;
	goto L53
L72:
	;
	if v210 <= int32(0) {
		v271 = v53
		v273 = v55
		goto L10
	} else {
		goto L73
	}
L73:
	;
	v214 = v210 + v53
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 24, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v215, v55, v25)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L19
	} else {
		goto L74
	}
L74:
	;
	if v218 <= int32(0) {
		v271 = v214
		v273 = v55
		goto L10
	} else {
		goto L75
	}
L75:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v225
	v228 = v73 + v145
	v229 = v43 - int32(1)
	v231 = v214
	v232 = v218 + v55
	goto L46
L76:
	;
	if v237 <= int32(0) {
		v271 = v231
		v273 = v232
		goto L10
	} else {
		goto L77
	}
L77:
	;
	v241 = v237 + v231
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 24, 4)))
	v245 = m.T0[v244].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v242, v232, v25)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L19
	} else {
		goto L78
	}
L78:
	;
	if v245 <= int32(0) {
		v271 = v241
		v273 = v232
		goto L10
	} else {
		goto L79
	}
L79:
	;
	v250 = v228
	v251 = v229
	v253 = v241
	v256 = v245 + v232
	goto L14
L80:
	;
	goto L13
L81:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 52, 4)))
	m.T0[v316].(func(*base.Module, int32, int32, int32, int32))(m, l0, v297, v25-(v304+v297), v314)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L19
	} else {
		goto L82
	}
L82:
	;
	v319 = int32(0)
	if v304 == v319 {
		v332 = v319
		goto L8
	} else {
		goto L83
	}
L83:
	;
	v322 = int32(0)
	v323 = base.B2i32(v304 == v322)
	if v323 == v322 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	base.MemoryFill(m, v26-v304, int32(0), v304)
	goto L86
L85:
	;
	goto L86
L86:
	;
	if v304 == v322 {
		v332 = v319
		goto L8
	} else {
		goto L87
	}
L87:
	;
	base.MemoryFill(m, v25-v304, int32(0), v304)
	v332 = v319
	goto L8
}
func F_my_like_range_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v426 int32
	_ = v426
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v455 int32
	_ = v455
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v528, v528__h uint64
	_, _ = v528, v528__h
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v574 int32
	_ = v574
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v650 int32
	_ = v650
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v751 int32
	_ = v751
	var v768 int32
	_ = v768
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	v26 = m.G0
	v28 = v26 - int32(16)
	m.G0 = v28
	v30 = l6 + l7
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v32 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l2 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v41 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	if v39 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v40 = v32 + int32(12)
	goto L7
L6:
	;
	v40 = int32(0)
	goto L7
L7:
	;
	v41 = v40
	goto L1
L8:
	;
	m.G0 = v28 + int32(16)
	return int32(0)
L9:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v510&int32(131088) != 0 {
		goto L84
	} else {
		goto L85
	}
L10:
	;
	v492 = v469 - l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v492
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v492
	if v469 == v30 {
		goto L8
	} else {
		goto L79
	}
L11:
	;
	v469 = l7
	v475 = l8
	goto L10
L12:
	;
	goto L13
L13:
	;
	v44 = l6 + l8
	v45 = l1 + l2
	v46 = base.I32_div_u_s(l6, v31)
	v50 = l1
	v51 = l7
	v57 = l8
	v65 = v46
	goto L14
L14:
	;
	if v51 == v30 {
		v469 = v51
		v475 = v57
		goto L10
	} else {
		goto L16
	}
L15:
	;
	v469 = v441
	v475 = v447
	goto L10
L16:
	;
	if v65 == int32(0) {
		v469 = v51
		v475 = v57
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if l3&int32(255) == v77 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 88, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32, int32) int32)(m, l0, v89, v45)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v80 = v50 + int32(1)
	if v80 != v45 {
		v89 = v80
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if v77 == l4&int32(255) {
		goto L9
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v77 == l5&int32(255) {
		goto L9
	} else {
		goto L24
	}
L24:
	;
	v89 = v50
	goto L18
L25:
	;
	if v440 != v45 {
		v50 = v440
		v51 = v441
		v57 = v447
		v65 = v455 - int32(1)
		goto L14
	} else {
		goto L78
	}
L26:
	;
	v440 = v415
	v441 = v417
	v447 = v426
	v455 = v65
	goto L25
L27:
	;
	v285 = v271 & int32(3)
	if v285 != 0 {
		goto L68
	} else {
		goto L69
	}
L28:
	;
	v258 = v89
	v260 = v51
	v269 = v57
	v271 = v92
	goto L27
L29:
	;
	return int32(0)
L30:
	;
	if int32(2) <= v92 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32(v45) < base.Ui32(v89+v92) {
		v469 = v51
		v475 = v57
		goto L10
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if v41 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L34:
	;
	if base.Ui32(v30) < base.Ui32(v51+v92) {
		v469 = v51
		v475 = v57
		goto L10
	} else {
		goto L35
	}
L35:
	;
	if base.Ui32(v92) < base.Ui32(int32(16)) {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v57-v51) {
		goto L28
	} else {
		goto L37
	}
L37:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v89-v57) {
		goto L28
	} else {
		goto L38
	}
L38:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v89-v51) {
		goto L28
	} else {
		goto L39
	}
L39:
	;
	v116 = v92 & int32(2147483632)
	v117 = v57 + v116
	v118 = v51 + v116
	v119 = v89 + v116
	v122 = v51
	v128 = v57
	v131 = v89
	v143 = v116
	goto L40
L40:
	;
	v145 = int32(0)
	base.Simd_p_fx624(m, v131, v128, v122)
	v151 = int32(16)
	v158 = v143 - v151
	if v158 != 0 {
		v122 = v122 + v151
		v128 = v128 + v151
		v131 = v131 + v151
		v143 = v158
		goto L40
	} else {
		goto L42
	}
L41:
	;
	if v92 != v116 {
		v258 = v119
		v260 = v118
		v269 = v117
		v271 = v92 & int32(15)
		goto L27
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v415 = v119
	v417 = v118
	v426 = v117
	goto L26
L44:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v248)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v248)
	v251 = int32(1)
	v440 = v243 + v251
	v441 = v244 + v251
	v447 = v245 + v251
	v455 = v247
	goto L25
L45:
	;
	v243 = v89
	v244 = v51
	v245 = v57
	v247 = v65
	goto L44
L46:
	;
	v163 = v89 + int32(1)
	if base.Ui32(v45) <= base.Ui32(v163) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v165&int32(4095))), 0, 1))))
	goto L48
L48:
	;
	if v170&int32(1) == int32(0) {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v175 == l4&int32(255) {
		goto L9
	} else {
		goto L50
	}
L50:
	;
	if v175 == l5&int32(255) {
		goto L9
	} else {
		goto L51
	}
L51:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v175&int32(4095))), 0, 1))))
	goto L52
L52:
	;
	if v186&int32(2) == int32(0) {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v192 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1, 1))))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v194 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v226 == int32(0) {
		goto L45
	} else {
		goto L65
	}
L55:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v199 = v195
	goto L58
L56:
	;
	goto L57
L57:
	;
	v226 = int32(0)
	goto L54
L58:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	if v203 != v191 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	v215 = v199 + int32(60)
	if base.Ui32(v215) < base.Ui32(v195+v194*int32(60)) {
		v199 = v215
		goto L58
	} else {
		goto L64
	}
L61:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(4))), 0, 4)))
	if v207 != v192 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(8))), 0, 4)))
	if v211 != 0 {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v226 = v199 + int32(24)
	goto L54
L64:
	;
	goto L59
L65:
	;
	if v65 == int32(1) {
		goto L9
	} else {
		goto L66
	}
L66:
	;
	v232 = v51 + int32(1)
	if base.Ui32(v30) <= base.Ui32(v232) {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v234)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v234)
	v237 = int32(1)
	v243 = v163
	v244 = v232
	v245 = v57 + v237
	v247 = v65 - v237
	goto L44
L68:
	;
	v289 = v258
	v291 = v260
	v296 = v285
	v300 = v269
	goto L71
L69:
	;
	v325 = v258
	v327 = v260
	v336 = v269
	v338 = v271
	goto L70
L70:
	;
	if base.Ui32(v271-int32(1)) < base.Ui32(int32(3)) {
		v415 = v325
		v417 = v327
		v426 = v336
		goto L26
	} else {
		goto L74
	}
L71:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))) = uint8(v313)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))) = uint8(v313)
	v316 = int32(1)
	v317 = v291 + v316
	v319 = v300 + v316
	v321 = v289 + v316
	v323 = v296 - v316
	if v323 != 0 {
		v289 = v321
		v291 = v317
		v296 = v323
		v300 = v319
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v325 = v321
	v327 = v317
	v336 = v319
	v338 = v271 & int32(-4)
	goto L70
L73:
	;
	goto L72
L74:
	;
	v352 = v325
	v353 = v327
	v359 = v336
	v365 = v338
	goto L75
L75:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v376)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v376)
	v379 = int32(1)
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+v379)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+v379)), 0, 1))) = uint8(v383)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v379)), 0, 1))) = uint8(v383)
	v388 = int32(2)
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+v388)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+v388)), 0, 1))) = uint8(v392)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v388)), 0, 1))) = uint8(v392)
	v397 = int32(3)
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+v397)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+v397)), 0, 1))) = uint8(v401)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v397)), 0, 1))) = uint8(v401)
	v406 = int32(4)
	v407 = v359 + v406
	v409 = v352 + v406
	v411 = v353 + v406
	v413 = v365 - v406
	if v413 != 0 {
		v352 = v409
		v353 = v411
		v359 = v407
		v365 = v413
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v440 = v409
	v441 = v411
	v447 = v407
	v455 = v65
	goto L25
L77:
	;
	goto L76
L78:
	;
	goto L15
L79:
	;
	v496 = v30 - v469
	v497 = int32(0)
	v498 = base.B2i32(v496 == v497)
	if v498 == v497 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	base.MemoryFill(m, v475, int32(32), v496)
	goto L82
L81:
	;
	goto L82
L82:
	;
	if v496 == v497 {
		goto L8
	} else {
		goto L83
	}
L83:
	;
	base.MemoryFill(m, v469, int32(32), v496)
	goto L8
L84:
	;
	v513 = v51 - l7
	goto L86
L85:
	;
	v513 = l6
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v513
	v516 = l0 + int32(92)
	v517 = v30 - v51
	if base.Ui32(v517) < base.Ui32(int32(16)) {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = l6
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 100, 4)))
	v740 = m.T0[v739].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v733, v28+int32(6), v28+int32(16))
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L29
	} else {
		goto L109
	}
L88:
	;
	v589 = (v30 - v574) & int32(7)
	if v589 != 0 {
		goto L99
	} else {
		goto L100
	}
L89:
	;
	v574 = v51
	goto L88
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(l0+int32(96)) <= base.Ui32(v51) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v525 = v517 & int32(-4)
	v528, v528__h = base.Simd_p_v128_load8_splat(m, v516, int32(0))
	v530 = v525
	v531 = v51
	goto L95
L93:
	;
	if base.Ui32(v30) <= base.Ui32(v516) {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v574 = v51
	goto L88
L95:
	;
	v554 = int32(0)
	base.Simd_p_v128_store32_lane(m, v531, v554, v554, v528, v528__h)
	v557 = int32(4)
	v560 = v530 - v557
	if v560 != 0 {
		v530 = v560
		v531 = v531 + v557
		goto L95
	} else {
		goto L97
	}
L96:
	;
	if v517 == v525 {
		goto L87
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	v574 = v51 + v525
	goto L88
L99:
	;
	v591 = v574
	v592 = v589
	goto L102
L100:
	;
	v622 = v574
	goto L101
L101:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v574-v30) {
		goto L87
	} else {
		goto L105
	}
L102:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 1))) = uint8(v615)
	v617 = int32(1)
	v618 = v591 + v617
	v620 = v592 - v617
	if v620 != 0 {
		v591 = v618
		v592 = v620
		goto L102
	} else {
		goto L104
	}
L103:
	;
	v622 = v618
	goto L101
L104:
	;
	goto L103
L105:
	;
	v650 = v622
	goto L106
L106:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 1))) = uint8(v674)
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(1))), 0, 1))) = uint8(v678)
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(2))), 0, 1))) = uint8(v682)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(3))), 0, 1))) = uint8(v686)
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(4))), 0, 1))) = uint8(v690)
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(5))), 0, 1))) = uint8(v694)
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(6))), 0, 1))) = uint8(v698)
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(7))), 0, 1))) = uint8(v702)
	v705 = v650 + int32(8)
	if v705 != v30 {
		v650 = v705
		goto L106
	} else {
		goto L108
	}
L107:
	;
	goto L87
L108:
	;
	goto L107
L109:
	;
	v742 = base.I32_extend8_s(v740)
	v751 = v57
	goto L110
L110:
	;
	v768 = v742 + v751
	if base.Ui32(v768) <= base.Ui32(v44) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L8
L112:
	;
	if base.Ui32(v779) < base.Ui32(v44) {
		v751 = v779
		goto L110
	} else {
		goto L117
	}
L113:
	;
	if v742 == int32(0) {
		v779 = v768
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v775 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 1))) = uint8(v775)
	v779 = v751 + int32(1)
	goto L112
L116:
	;
	base.MemoryCopy(m, v751, v28+int32(6), v742)
	v779 = v768
	goto L112
L117:
	;
	goto L111
}
func F_my_load_defaults(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v477 int32
	_ = v477
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v565 int32
	_ = v565
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v620 int32
	_ = v620
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v728 int32
	_ = v728
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v770 int32
	_ = v770
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v816 int32
	_ = v816
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v895 int32
	_ = v895
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v969 int32
	_ = v969
	var v975 int32
	_ = v975
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1011 int32
	_ = v1011
	var v1015 int32
	_ = v1015
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1049 int32
	_ = v1049
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1065 int32
	_ = v1065
	var v1074 int32
	_ = v1074
	var v1079 int32
	_ = v1079
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1159 int32
	_ = v1159
	var v1162, v1162__h uint64
	_, _ = v1162, v1162__h
	var v1166, v1166__h uint64
	_, _ = v1166, v1166__h
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1189 int32
	_ = v1189
	var v1193 int32
	_ = v1193
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1208 int32
	_ = v1208
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1230 int32
	_ = v1230
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1265 int32
	_ = v1265
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(144)
	m.G0 = v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895584, 0, 4)))
	F_init_alloc_root(m, v20, v17+int32(80), int32(4096), v6, v6)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v30 = m.G0
	v32 = v30 - int32(512)
	m.G0 = v32
	v35 = v17 + int32(80)
	v37 = F_alloc_root(m, v35, int32(32))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v37 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v39, v39__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v37, int32(16), v39, v39__h)
	base.Simd_p_v128_store(m, v37, int32(0), v39, v39__h)
	v47 = F_normalize_dirname(m, v32, int32(8826916))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	v382 = int32(0)
	goto L6
L6:
	;
	m.G0 = v32 + int32(512)
	if v382 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L7:
	;
	v49 = F_strmake_root(m, v35, v32, v47)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v49 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v55 == int32(0) {
		v69 = v37
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v97 = int32(1)
	goto L11
L11:
	;
	v99 = F_normalize_dirname(m, v32, int32(8826741))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L28
	}
L12:
	;
	v97 = int32(0)
	goto L11
L13:
	;
	if base.Ui32(v69) < base.Ui32(v37+int32(28)) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v59 = v37
	v61 = v55
	goto L15
L15:
	;
	v62 = F_strcmp(m, v61, v49)
	mBase = m.M
	if v62 == int32(0) {
		v69 = v59
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v69 = v66
	goto L13
L17:
	;
	v66 = v59 + int32(4)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v67 != 0 {
		v59 = v66
		v61 = v67
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v73 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	goto L12
L22:
	;
	v75 = v69
	v76 = v73
	goto L25
L23:
	;
	v85 = v69
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v49
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v76
	v80 = v75 + int32(4)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(8))), 0, 4)))
	if v83 != 0 {
		v75 = v80
		v76 = v83
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v85 = v80
	goto L24
L27:
	;
	goto L26
L28:
	;
	v101 = F_strmake_root(m, v35, v32, v99)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if v101 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v107 == int32(0) {
		v121 = v37
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v150 = int32(1)
	goto L32
L32:
	;
	v151 = v150 + v97
	v153 = F_getenv(m, int32(8777238))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L50
	}
L33:
	;
	v150 = int32(0)
	goto L32
L34:
	;
	if base.Ui32(v121) < base.Ui32(v37+int32(28)) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v111 = v37
	v113 = v107
	goto L36
L36:
	;
	v114 = F_strcmp(m, v113, v101)
	mBase = m.M
	if v114 == int32(0) {
		v121 = v111
		goto L34
	} else {
		goto L38
	}
L37:
	;
	v121 = v118
	goto L34
L38:
	;
	v118 = v111 + int32(4)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v119 != 0 {
		v111 = v118
		v113 = v119
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	if v125 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	goto L33
L43:
	;
	v127 = v121
	v128 = v125
	goto L46
L44:
	;
	v137 = v121
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v101
	goto L42
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v128
	v132 = v127 + int32(4)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(8))), 0, 4)))
	if v135 != 0 {
		v127 = v132
		v128 = v135
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v137 = v132
	goto L45
L48:
	;
	goto L47
L49:
	;
	v270 = F_normalize_dirname(m, v32, int32(8953159))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L1
	} else {
		goto L98
	}
L50:
	;
	if v153 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v155 = F_normalize_dirname(m, v32, v153)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L1
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v209 = F_getenv(m, int32(8777227))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L1
	} else {
		goto L75
	}
L54:
	;
	v157 = F_strmake_root(m, v35, v32, v155)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	if v157 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v267 = v151 + int32(1)
	goto L49
L57:
	;
	goto L58
L58:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v167 == int32(0) {
		v181 = v37
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v267 = v151
	goto L49
L60:
	;
	if base.Ui32(v181) < base.Ui32(v37+int32(28)) {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v171 = v37
	v173 = v167
	goto L62
L62:
	;
	v174 = F_strcmp(m, v173, v157)
	mBase = m.M
	if v174 == int32(0) {
		v181 = v171
		goto L60
	} else {
		goto L64
	}
L63:
	;
	v181 = v178
	goto L60
L64:
	;
	v178 = v171 + int32(4)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	if v179 != 0 {
		v171 = v178
		v173 = v179
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4)))
	if v185 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	goto L59
L69:
	;
	v187 = v181
	v188 = v185
	goto L72
L70:
	;
	v197 = v181
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v157
	goto L68
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v188
	v192 = v187 + int32(4)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(8))), 0, 4)))
	if v195 != 0 {
		v187 = v192
		v188 = v195
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v197 = v192
	goto L71
L74:
	;
	goto L73
L75:
	;
	if v209 == int32(0) {
		v267 = v151
		goto L49
	} else {
		goto L76
	}
L76:
	;
	v213 = F_normalize_dirname(m, v32, v209)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v215 = F_strmake_root(m, v35, v32, v213)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L78
	}
L78:
	;
	if v215 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v221 == int32(0) {
		v235 = v37
		goto L83
	} else {
		goto L84
	}
L80:
	;
	v264 = int32(1)
	goto L81
L81:
	;
	v267 = v264 + v151
	goto L49
L82:
	;
	v264 = int32(0)
	goto L81
L83:
	;
	if base.Ui32(v235) < base.Ui32(v37+int32(28)) {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	v225 = v37
	v227 = v221
	goto L85
L85:
	;
	v228 = F_strcmp(m, v227, v215)
	mBase = m.M
	if v228 == int32(0) {
		v235 = v225
		goto L83
	} else {
		goto L87
	}
L86:
	;
	v235 = v232
	goto L83
L87:
	;
	v232 = v225 + int32(4)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v233 != 0 {
		v225 = v232
		v227 = v233
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	if v239 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	goto L82
L92:
	;
	v241 = v235
	v242 = v239
	goto L95
L93:
	;
	v251 = v235
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = v215
	goto L91
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v242
	v246 = v241 + int32(4)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(8))), 0, 4)))
	if v249 != 0 {
		v241 = v246
		v242 = v249
		goto L95
	} else {
		goto L97
	}
L96:
	;
	v251 = v246
	goto L94
L97:
	;
	goto L96
L98:
	;
	v272 = F_strmake_root(m, v35, v32, v270)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L1
	} else {
		goto L99
	}
L99:
	;
	if v272 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v278 == int32(0) {
		v292 = v37
		goto L104
	} else {
		goto L105
	}
L101:
	;
	v321 = int32(1)
	goto L102
L102:
	;
	v324 = F_normalize_dirname(m, v32, int32(8826261))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L1
	} else {
		goto L119
	}
L103:
	;
	v321 = int32(0)
	goto L102
L104:
	;
	if base.Ui32(v292) < base.Ui32(v37+int32(28)) {
		goto L110
	} else {
		goto L111
	}
L105:
	;
	v282 = v37
	v284 = v278
	goto L106
L106:
	;
	v285 = F_strcmp(m, v284, v272)
	mBase = m.M
	if v285 == int32(0) {
		v292 = v282
		goto L104
	} else {
		goto L108
	}
L107:
	;
	v292 = v289
	goto L104
L108:
	;
	v289 = v282 + int32(4)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	if v290 != 0 {
		v282 = v289
		v284 = v290
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4)))
	if v296 != 0 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	goto L103
L113:
	;
	v298 = v292
	v299 = v296
	goto L116
L114:
	;
	v308 = v292
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4))) = v272
	goto L112
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v299
	v303 = v298 + int32(4)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+int32(8))), 0, 4)))
	if v306 != 0 {
		v298 = v303
		v299 = v306
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v308 = v303
	goto L115
L118:
	;
	goto L117
L119:
	;
	v326 = F_strmake_root(m, v35, v32, v324)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L1
	} else {
		goto L120
	}
L120:
	;
	if v326 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v332 == int32(0) {
		v346 = v37
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v375 = int32(1)
	goto L123
L123:
	;
	if v267+v321|v375 != 0 {
		goto L140
	} else {
		goto L141
	}
L124:
	;
	v375 = int32(0)
	goto L123
L125:
	;
	if base.Ui32(v346) < base.Ui32(v37+int32(28)) {
		goto L131
	} else {
		goto L132
	}
L126:
	;
	v336 = v37
	v338 = v332
	goto L127
L127:
	;
	v339 = F_strcmp(m, v338, v326)
	mBase = m.M
	if v339 == int32(0) {
		v346 = v336
		goto L125
	} else {
		goto L129
	}
L128:
	;
	v346 = v343
	goto L125
L129:
	;
	v343 = v336 + int32(4)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	if v344 != 0 {
		v336 = v343
		v338 = v344
		goto L127
	} else {
		goto L130
	}
L130:
	;
	goto L128
L131:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
	if v350 != 0 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L133
L133:
	;
	goto L124
L134:
	;
	v352 = v346
	v353 = v350
	goto L137
L135:
	;
	v362 = v346
	goto L136
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v326
	goto L133
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v353
	v357 = v352 + int32(4)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(8))), 0, 4)))
	if v360 != 0 {
		v352 = v357
		v353 = v360
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v362 = v357
	goto L136
L139:
	;
	goto L138
L140:
	;
	v377 = int32(0)
	goto L142
L141:
	;
	v377 = v37
	goto L142
L142:
	;
	v382 = v377
	goto L6
L143:
	;
	m.G0 = v17 + int32(144)
	return v1265
L144:
	;
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v1254 = F_fwrite(m, int32(8938759), int32(50), int32(1), v1253)
	mBase = m.M
	v1255 = m.ExcPending
	if v1255 != 0 {
		goto L1
	} else {
		goto L341
	}
L145:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v390 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998428, 0, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998420, 0, 4))) = v390
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999456, 0, 1))) = uint8(v390)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18998417, 0, 1))) = uint8(v390)
	v405 = v388 + int32(4)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	if v406 == v390 {
		v620 = v405
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 4)))
	if v628 != 0 {
		goto L200
	} else {
		goto L201
	}
L147:
	;
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8463806, 0, 1))))
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	if v413 == int32(0) {
		v436 = v412
		v437 = v413
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4)))
	if v572 == int32(0) {
		v620 = v565
		goto L146
	} else {
		goto L190
	}
L149:
	;
	if v437-v436 != 0 {
		goto L157
	} else {
		goto L158
	}
L150:
	;
	goto L149
L151:
	;
	if v412 != v413 {
		v436 = v412
		v437 = v413
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v421 = v406 + int32(1)
	v422 = int32(8463807)
	goto L153
L153:
	;
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	if v426 == int32(0) {
		v436 = v425
		v437 = v426
		goto L150
	} else {
		goto L155
	}
L154:
	;
	v436 = v425
	v437 = v426
	goto L150
L155:
	;
	v429 = int32(1)
	if v425 == v426 {
		v421 = v421 + v429
		v422 = v422 + v429
		goto L153
	} else {
		goto L156
	}
L156:
	;
	goto L154
L157:
	;
	v444 = v406
	v446 = v405
	goto L160
L158:
	;
	goto L159
L159:
	;
	v554 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18998417, 0, 1))) = uint8(v554)
	v565 = v388 + int32(8)
	goto L148
L160:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998420, 0, 4)))
	if v454 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4))) = v547 + v545
	v551 = v446 + int32(4)
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4)))
	if v552 != 0 {
		v444 = v552
		v446 = v551
		goto L160
	} else {
		goto L189
	}
L163:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998428, 0, 4)))
	if v484 != 0 {
		goto L172
	} else {
		goto L173
	}
L164:
	;
	v460 = v444
	v461 = int32(8802064)
	goto L167
L165:
	;
	if v477 == int32(0) {
		goto L163
	} else {
		goto L171
	}
L166:
	;
	goto L165
L167:
	;
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	if v465 == int32(0) {
		v477 = int32(1)
		goto L166
	} else {
		goto L169
	}
L168:
	;
	v477 = int32(0)
	goto L166
L169:
	;
	v468 = int32(1)
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	if v465 == v470 {
		v460 = v460 + v468
		v461 = v461 + v468
		goto L167
	} else {
		goto L170
	}
L170:
	;
	goto L168
L171:
	;
	v545 = int32(16)
	v546 = int32(18998420)
	goto L162
L172:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 4)))
	if v515 != 0 {
		v565 = v446
		goto L148
	} else {
		goto L181
	}
L173:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v491 = v485
	v492 = int32(8802081)
	goto L176
L174:
	;
	if v508 == int32(0) {
		goto L172
	} else {
		goto L180
	}
L175:
	;
	goto L174
L176:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))))
	if v496 == int32(0) {
		v508 = int32(1)
		goto L175
	} else {
		goto L178
	}
L177:
	;
	v508 = int32(0)
	goto L175
L178:
	;
	v499 = int32(1)
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 1))))
	if v496 == v501 {
		v491 = v491 + v499
		v492 = v492 + v499
		goto L176
	} else {
		goto L179
	}
L179:
	;
	goto L177
L180:
	;
	v545 = int32(22)
	v546 = int32(18998428)
	goto L162
L181:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v522 = v516
	v523 = int32(8801616)
	goto L184
L182:
	;
	if v539 == int32(0) {
		v565 = v446
		goto L148
	} else {
		goto L188
	}
L183:
	;
	goto L182
L184:
	;
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))))
	if v527 == int32(0) {
		v539 = int32(1)
		goto L183
	} else {
		goto L186
	}
L185:
	;
	v539 = int32(0)
	goto L183
L186:
	;
	v530 = int32(1)
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 1))))
	if v527 == v532 {
		v522 = v522 + v530
		v523 = v523 + v530
		goto L184
	} else {
		goto L187
	}
L187:
	;
	goto L185
L188:
	;
	v545 = int32(24)
	v546 = int32(18998424)
	goto L162
L189:
	;
	v620 = v551
	goto L146
L190:
	;
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8463789, 0, 1))))
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 1))))
	if v579 == int32(0) {
		v602 = v578
		v603 = v579
		goto L192
	} else {
		goto L193
	}
L191:
	;
	if v603-v602 != 0 {
		v620 = v565
		goto L146
	} else {
		goto L199
	}
L192:
	;
	goto L191
L193:
	;
	if v578 != v579 {
		v602 = v578
		v603 = v579
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v587 = v572 + int32(1)
	v588 = int32(8463790)
	goto L195
L195:
	;
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 1))))
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 1))))
	if v592 == int32(0) {
		v602 = v591
		v603 = v592
		goto L192
	} else {
		goto L197
	}
L196:
	;
	v602 = v591
	v603 = v592
	goto L192
L197:
	;
	v595 = int32(1)
	if v591 == v592 {
		v587 = v587 + v595
		v588 = v588 + v595
		goto L195
	} else {
		goto L198
	}
L198:
	;
	goto L196
L199:
	;
	v606 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999456, 0, 1))) = uint8(v606)
	v609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18998416, 0, 1))) = uint8(v609)
	v620 = v565 + int32(4)
	goto L146
L200:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998428, 0, 4)))
	if v641 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L201:
	;
	v631 = F_getenv(m, int32(8720445))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L1
	} else {
		goto L202
	}
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 4))) = v631
	if v631 != 0 {
		goto L200
	} else {
		goto L203
	}
L203:
	;
	v636 = F_getenv(m, int32(8720426))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L1
	} else {
		goto L204
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 4))) = v636
	goto L200
L205:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998420, 0, 4)))
	if v653 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L206:
	;
	if v641 == int32(18998944) {
		goto L205
	} else {
		goto L207
	}
L207:
	;
	v647 = F_my_realpath(m, int32(18998944), v641)
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L1
	} else {
		goto L208
	}
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998428, 0, 4))) = int32(18998944)
	goto L205
L209:
	;
	v666 = (v620 - v388) >> (uint(int32(2)) % 32)
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895584, 0, 4)))
	v672 = int32(0)
	v676 = F_init_dynamic_array2(m, v668, v17+int32(116), int32(4), v672, int32(1024), v672, v672)
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L1
	} else {
		goto L213
	}
L210:
	;
	if v653 == int32(18998432) {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v659 = F_my_realpath(m, int32(18998432), v653)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L1
	} else {
		goto L212
	}
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998420, 0, 4))) = int32(18998432)
	goto L209
L213:
	;
	if v676 != 0 {
		goto L144
	} else {
		goto L214
	}
L214:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v681 = F_insert_dynamic(m, v17+int32(116), v680)
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L1
	} else {
		goto L215
	}
L215:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v683 - v666
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v686 + v666<<(uint(int32(2))%32)
	v692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18998417, 0, 1))))
	if v692 != 0 {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4)))
	v1103 = F_alloc_root(m, v17+int32(80), (v1096+v1097)<<(uint(int32(2))%32)+int32(48))
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L1
	} else {
		goto L313
	}
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4))) = int32(8463811)
	v695 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v695
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = l1
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v698 == v695 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v17 + int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v17 + int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = v17 + int32(80)
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 4)))
	if v751 != 0 {
		goto L226
	} else {
		goto L227
	}
L219:
	;
	v728 = int32(4)
	goto L218
L220:
	;
	goto L221
L221:
	;
	v702 = int32(4)
	v706 = v702
	v710 = l1 + v702
	v714 = v6
	goto L222
L222:
	;
	v720 = v706 + int32(8)
	v722 = v714 + int32(1)
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4)))
	if v723 != 0 {
		v706 = v720
		v710 = v710 + int32(4)
		v714 = v722
		goto L222
	} else {
		goto L224
	}
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v722
	v728 = v720
	goto L218
L224:
	;
	goto L223
L225:
	;
	F_delete_dynamic(m, v17+int32(116))
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L1
	} else {
		goto L311
	}
L226:
	;
	v752 = F_strlen(m, v751)
	mBase = m.M
	v755 = F_alloc_root(m, v17+int32(80), v728)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L1
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998420, 0, 4)))
	if v847 != 0 {
		goto L250
	} else {
		goto L251
	}
L229:
	;
	if v755 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v1065 = int32(2)
	goto L225
L231:
	;
	goto L232
L232:
	;
	v760 = int32(0)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	if v761 != 0 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v763 = v752 + int32(1)
	v770 = v760
	v778 = v6
	goto L236
L234:
	;
	v816 = v760
	goto L235
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v816
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = v755
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+v816<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L228
L236:
	;
	v779 = v770 + v755
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v770)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 4))) = v782
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v785 = F_strlen(m, v782)
	mBase = m.M
	v787 = F_alloc_root(m, v784, v785+v763)
	mBase = m.M
	v788 = m.ExcPending
	if v788 != 0 {
		goto L1
	} else {
		goto L238
	}
L237:
	;
	v816 = v807 << (uint(int32(1)) % 32)
	goto L235
L238:
	;
	if v787 == int32(0) {
		v1065 = int32(2)
		goto L225
	} else {
		goto L239
	}
L239:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+(v770+v791<<(uint(int32(2))%32)))), 0, 4))) = v787
	if v785 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 4)))
	base.MemoryCopy(m, v787, v797, v785)
	goto L242
L241:
	;
	goto L242
L242:
	;
	if v763 != 0 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 4)))
	base.MemoryCopy(m, v785+v787, v801, v763)
	goto L245
L244:
	;
	goto L245
L245:
	;
	v806 = v778 + int32(1)
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	if base.Ui32(v806) < base.Ui32(v807) {
		v770 = v770 + int32(4)
		v778 = v806
		goto L236
	} else {
		goto L246
	}
L246:
	;
	goto L237
L247:
	;
	v1049 = int32(1)
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v1055 = F_fwrite(m, int32(8938759), int32(50), v1049, v1054)
	mBase = m.M
	v1056 = m.ExcPending
	if v1056 != 0 {
		goto L1
	} else {
		goto L310
	}
L248:
	;
	v997 = F_strrchr(m, l0, int32(47))
	mBase = m.M
	if v997 != 0 {
		goto L295
	} else {
		goto L296
	}
L249:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v984
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v991 = F_fprintf(m, v987, int32(8936031), v17+int32(32))
	mBase = m.M
	v992 = m.ExcPending
	if v992 != 0 {
		goto L1
	} else {
		goto L293
	}
L250:
	;
	v850 = int32(8953159)
	v853 = F_search_default_file_with_ext(m, v17+int32(48), v850, v850, v847, int32(0))
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L1
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	v866 = l0
	v867 = l0 - int32(1)
	goto L257
L253:
	;
	if v853 < int32(0) {
		goto L247
	} else {
		goto L254
	}
L254:
	;
	if v853 == int32(0) {
		goto L216
	} else {
		goto L255
	}
L255:
	;
	v975 = int32(18998420)
	goto L249
L256:
	;
	if v867-l0+int32(1) != 0 {
		goto L248
	} else {
		goto L264
	}
L257:
	;
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 1))))
	if v869 != int32(47) {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	v866 = v866 + int32(1)
	v867 = v875
	goto L257
L260:
	;
	if v869 != 0 {
		v875 = v867
		goto L259
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	v875 = v866
	goto L259
L263:
	;
	goto L256
L264:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	if v878 == int32(0) {
		goto L216
	} else {
		goto L265
	}
L265:
	;
	v886 = v382
	v890 = v878
	goto L266
L266:
	;
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 1))))
	if v895 != 0 {
		goto L269
	} else {
		goto L270
	}
L267:
	;
	goto L216
L268:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 4, 4)))
	if v969 != 0 {
		v886 = v886 + int32(4)
		v890 = v969
		goto L266
	} else {
		goto L292
	}
L269:
	;
	v900 = F_strrchr(m, l0, int32(47))
	mBase = m.M
	if v900 != 0 {
		goto L273
	} else {
		goto L274
	}
L270:
	;
	goto L271
L271:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998428, 0, 4)))
	if v938 == int32(0) {
		goto L268
	} else {
		goto L288
	}
L272:
	;
	v906 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 1))))
	if v906 != 0 {
		goto L279
	} else {
		goto L280
	}
L273:
	;
	v901 = v900
	goto L275
L274:
	;
	v901 = l0
	goto L275
L275:
	;
	v903 = F_strchr(m, v901, int32(46))
	mBase = m.M
	if v903 != 0 {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v905 = v903
	goto L278
L277:
	;
	v904 = F_strend(m, v901)
	mBase = m.M
	v905 = v904
	goto L278
L278:
	;
	goto L272
L279:
	;
	v907 = int32(15995968)
	goto L281
L280:
	;
	v907 = int32(15995940)
	goto L281
L281:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 0, 4)))
	if v908 == int32(0) {
		goto L268
	} else {
		goto L282
	}
L282:
	;
	v914 = v907 + int32(4)
	v918 = v908
	goto L283
L283:
	;
	v930 = F_search_default_file_with_ext(m, v17+int32(48), v890, v918, l0, int32(0))
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L1
	} else {
		goto L285
	}
L284:
	;
	goto L268
L285:
	;
	if v930 < int32(0) {
		goto L247
	} else {
		goto L286
	}
L286:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 0, 4)))
	if v934 != 0 {
		v914 = v914 + int32(4)
		v918 = v934
		goto L283
	} else {
		goto L287
	}
L287:
	;
	goto L284
L288:
	;
	v943 = int32(8953159)
	v946 = F_search_default_file_with_ext(m, v17+int32(48), v943, v943, v938, int32(0))
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L1
	} else {
		goto L289
	}
L289:
	;
	if v946 < int32(0) {
		goto L247
	} else {
		goto L290
	}
L290:
	;
	if v946 == int32(0) {
		goto L268
	} else {
		goto L291
	}
L291:
	;
	v975 = int32(18998428)
	goto L249
L292:
	;
	goto L267
L293:
	;
	goto L247
L294:
	;
	v1003 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 0, 1))))
	if v1003 != 0 {
		goto L301
	} else {
		goto L302
	}
L295:
	;
	v998 = v997
	goto L297
L296:
	;
	v998 = l0
	goto L297
L297:
	;
	v1000 = F_strchr(m, v998, int32(46))
	mBase = m.M
	if v1000 != 0 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1002 = v1000
	goto L300
L299:
	;
	v1001 = F_strend(m, v998)
	mBase = m.M
	v1002 = v1001
	goto L300
L300:
	;
	goto L294
L301:
	;
	v1004 = int32(15995968)
	goto L303
L302:
	;
	v1004 = int32(15995940)
	goto L303
L303:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 4)))
	if v1005 == int32(0) {
		goto L216
	} else {
		goto L304
	}
L304:
	;
	v1011 = v1004 + int32(4)
	v1015 = v1005
	goto L305
L305:
	;
	v1026 = int32(0)
	v1028 = F_search_default_file_with_ext(m, v17+int32(48), v1026, v1015, l0, v1026)
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L1
	} else {
		goto L307
	}
L306:
	;
	goto L216
L307:
	;
	if v1028 < int32(0) {
		goto L247
	} else {
		goto L308
	}
L308:
	;
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4)))
	if v1032 != 0 {
		v1011 = v1011 + int32(4)
		v1015 = v1032
		goto L305
	} else {
		goto L309
	}
L309:
	;
	goto L306
L310:
	;
	v1065 = v1049
	goto L225
L311:
	;
	F_free_root(m, v17+int32(80), int32(0))
	mBase = m.M
	v1079 = m.ExcPending
	if v1079 != 0 {
		goto L1
	} else {
		goto L312
	}
L312:
	;
	v1265 = v1065
	goto L143
L313:
	;
	if v1103 == int32(0) {
		goto L144
	} else {
		goto L314
	}
L314:
	;
	v1108 = v1103 + int32(36)
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4)))
	v1111 = v1109 << (uint(int32(2)) % 32)
	if v1111 != 0 {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
	base.MemoryCopy(m, v1108, v1112, v1111)
	goto L317
L316:
	;
	goto L317
L317:
	;
	v1116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18998416, 0, 1))))
	if v1116 != 0 {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1117 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4))) = v1109 + v1117
	v1120 = int32(2)
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541952, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108+v1109<<(uint(v1120)%32))), 0, 4))) = v1124
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4))) = v1126 + v1117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108+v1126<<(uint(v1120)%32))), 0, 4))) = int32(8953159)
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4)))
	v1136 = v1135
	goto L320
L319:
	;
	v1136 = v1109
	goto L320
L320:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v1137 != 0 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1139 = v1137 << (uint(int32(2)) % 32)
	if v1139 != 0 {
		goto L324
	} else {
		goto L325
	}
L322:
	;
	v1147 = int32(0)
	v1148 = v1136
	goto L323
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1147 + v1148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1108
	v1152 = int32(0)
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108+v1153<<(uint(int32(2))%32))), 0, 4))) = v1152
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 32, 4))) = v1159
	base.Simd_p_fx639(m, v17, v1103)
	F_delete_dynamic(m, v17+int32(116))
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		goto L1
	} else {
		goto L327
	}
L324:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	base.MemoryCopy(m, v1108+v1136<<(uint(int32(2))%32), v1143, v1139)
	goto L326
L325:
	;
	goto L326
L326:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4)))
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1147 = v1146
	v1148 = v1145
	goto L323
L327:
	;
	v1174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999456, 0, 1))))
	if v1174 != 0 {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v1176
	F_printf(m, int32(8946921), v17+int32(16))
	mBase = m.M
	v1182 = m.ExcPending
	if v1182 != 0 {
		goto L1
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	if l4 == int32(0) {
		v1265 = v1152
		goto L143
	} else {
		goto L340
	}
L331:
	;
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if int32(2) <= v1183 {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	v1189 = int32(1)
	v1193 = int32(4)
	goto L335
L333:
	;
	goto L334
L334:
	;
	F_putchar(m)
	mBase = m.M
	v1230 = m.ExcPending
	if v1230 != 0 {
		goto L1
	} else {
		goto L339
	}
L335:
	;
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202+v1193)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v1204
	F_printf(m, int32(8919308), v17)
	mBase = m.M
	v1208 = m.ExcPending
	if v1208 != 0 {
		goto L1
	} else {
		goto L337
	}
L336:
	;
	goto L334
L337:
	;
	v1212 = v1189 + int32(1)
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v1212 < v1213 {
		v1189 = v1212
		v1193 = v1193 + int32(4)
		goto L335
	} else {
		goto L338
	}
L338:
	;
	goto L336
L339:
	;
	v1265 = int32(4)
	goto L143
L340:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v382
	v1265 = v1152
	goto L143
L341:
	;
	v1265 = int32(2)
	goto L143
}
func F_my_numcells_mb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if base.Ui32(l1) < base.Ui32(l2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = l1
	v17 = v4
	goto L4
L2:
	;
	v68 = v4
	goto L3
L3:
	;
	m.G0 = v11 + int32(16)
	return v68
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(12), v15, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v68 = v60
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	if v26 <= int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v60 = v17
	v63 = v15 + int32(1)
	goto L10
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if base.Ui32(int32(65536)) <= base.Ui32(v34) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	if base.Ui32(v63) < base.Ui32(l2) {
		v15 = v63
		v17 = v60
		goto L4
	} else {
		goto L18
	}
L11:
	;
	v60 = v17 + v55 + int32(1)
	v63 = v15 + v26
	goto L10
L12:
	;
	v55 = base.B2i32(base.Ui32(v34-int32(131072)) < base.Ui32(int32(131070)))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v44 = int32(base.Ui32(v34)>>(uint(int32(5))%32)) & int32(134217720)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 13654196, 4)))
	if v45 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v34&int32(255))), 0, 1))))
	v55 = v49
	goto L11
L16:
	;
	goto L17
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(13654192))), 0, 4)))
	v55 = v52
	goto L11
L18:
	;
	goto L5
}
func F_my_numchars_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return int32(base.Ui32(l2-l1) >> (uint(int32(1)) % 32))
}
func F_my_once_alloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v16 = (l0 + int32(7)) & int32(-8)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895520, 0, 4)))
	if v18 == v3 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v123
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4))) = v100 - v16
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	v112 = v102 + (v110 - v100)
	if l1&int32(32) == int32(0) {
		v123 = v112
		goto L1
	} else {
		goto L31
	}
L3:
	;
	v48 = v16 + int32(16)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129056, 0, 4)))
	if base.Ui32(v50) < base.Ui32(v48) {
		goto L16
	} else {
		goto L17
	}
L4:
	;
	v42 = int32(18895520)
	v46 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v23 = v18
	v25 = v3
	goto L7
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if base.Ui32(v16) <= base.Ui32(v31) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v42 = v23
	v46 = v34 << (uint(int32(2)) % 32)
	goto L3
L9:
	;
	v100 = v31
	v102 = v23
	goto L2
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v25) < base.Ui32(v31) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v34 = v31
	goto L14
L13:
	;
	v34 = v25
	goto L14
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v35 != 0 {
		v23 = v35
		v25 = v34
		goto L7
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	v52 = v48
	goto L18
L17:
	;
	v52 = v50
	goto L18
L18:
	;
	if base.Ui32(v46) < base.Ui32(v50) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v54 = v52
	goto L21
L20:
	;
	v54 = v48
	goto L21
L21:
	;
	v55 = F___wrap_malloc(m, v54)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	if v55 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v61 = m.G1
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = m.G1
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(368))), 0, 4)))
	goto L27
L25:
	;
	goto L26
L26:
	;
	v78 = int32(0)
	v79 = base.I64_extend_i32_u(v54)
	v81 = base.AtomicRmwAdd64(m, v78, int32(18919072), v79)
	v82 = int32(18895524)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895524, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895524, 0, 4))) = v84 + v54
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
	m.T0[v89].(func(*base.Module, int64, int32))(m, v79, v78)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L22
	} else {
		goto L30
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v62
	v68 = int32(0)
	if l1&int32(24) == v68 {
		v123 = v68
		goto L1
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v54
	F_my_error(m, int32(5), int32(4100), v11)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v123 = v68
	goto L1
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v54 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v55
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v100 = v99
	v102 = v55
	goto L2
L31:
	;
	if v16 == int32(0) {
		v123 = v112
		goto L1
	} else {
		goto L32
	}
L32:
	;
	base.MemoryFill(m, v112, int32(0), v16)
	v123 = v112
	goto L1
}
func F_my_open_parent_dir_nosymlinks(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(528)
	m.G0 = v13
	goto L4
L1:
	;
	m.G0 = v13 + int32(528)
	return v144
L2:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v37 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	goto L2
L4:
	;
	v19 = v13
	v20 = l0
	v21 = int32(513)
	goto L5
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v23)
	if v23 == int32(0) {
		v33 = v19
		goto L3
	} else {
		goto L7
	}
L6:
	;
	v33 = v28
	goto L3
L7:
	;
	v27 = int32(1)
	v28 = v19 + v27
	v32 = v21 - v27
	if v32 != 0 {
		v19 = v28
		v20 = v20 + v27
		v21 = v32
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v38 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(37)
	v144 = v3
	goto L1
L10:
	;
	goto L11
L11:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v41 == int32(47) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v44 = int32(-1)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if v45 == int32(47) {
		v115 = v44
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	v139 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(44)
	v144 = v3
	goto L1
L15:
	;
	v135 = int32(0)
	if v128 < v135 {
		v144 = v135
		goto L1
	} else {
		goto L43
	}
L16:
	;
	v122 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(44)
	v128 = v115
	goto L15
L17:
	;
	v52 = v13
	v53 = v44
	v57 = v45
	v58 = v13 | int32(1)
	goto L18
L18:
	;
	v64 = v58 + int32(1)
	v69 = v57
	goto L20
L19:
	;
	v115 = v100
	goto L16
L20:
	;
	if v69 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64-int32(1))), 0, 1))) = uint8(v81)
	v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	if v83 == int32(46) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L21
L23:
	;
	if v69 == int32(47) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v64 = v64 + int32(1)
	v69 = v76
	goto L20
L25:
	;
	v115 = v53
	goto L16
L26:
	;
	goto L27
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(2))), 0, 1))))
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	if v88|(v89^int32(11822)) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v115 = v53
	goto L16
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v33) <= base.Ui32(v64) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v53
	v144 = l0 + (v52 - v13)
	goto L1
L32:
	;
	goto L33
L33:
	;
	v100 = F_openat(m, v53, v52, int32(1224736768))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return int32(0)
L35:
	;
	if v100 < int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v128 = v53
	goto L15
L37:
	;
	goto L38
L38:
	;
	if int32(0) <= v53 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v108 = F___wrap_close(m, v53)
	mBase = m.M
	goto L41
L40:
	;
	goto L41
L41:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	if v109 != int32(47) {
		v52 = v64
		v53 = v100
		v57 = v109
		v58 = v64
		goto L18
	} else {
		goto L42
	}
L42:
	;
	goto L19
L43:
	;
	v138 = F___wrap_close(m, v128)
	mBase = m.M
	v144 = v135
	goto L1
}
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F_rename(m, l0, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			v50 = int32(0)
			m.G0 = v9 + int32(16)
			return v50
		} else {
			v17 = m.G1
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			if v18 == int32(44) {
				v22 = F_access(m, l0, int32(0))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					if v22 != 0 {
						v26 = v24
					} else {
						v26 = int32(54)
					}
					v27 = v26
					v28 = m.G1
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v27
					v33 = int32(-1)
					if l2&int32(24) == int32(0) {
						v50 = v33
						m.G0 = v9 + int32(16)
						return v50
					} else {
						v38 = m.G1
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
						F_my_error(m, int32(7), int32(4), v9)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							v50 = v33
							m.G0 = v9 + int32(16)
							return v50
						}
					}
				}
			} else {
				v27 = v18
				v28 = m.G1
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v27
				v33 = int32(-1)
				if l2&int32(24) == int32(0) {
					v50 = v33
					m.G0 = v9 + int32(16)
					return v50
				} else {
					v38 = m.G1
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
					F_my_error(m, int32(7), int32(4), v9)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						v50 = v33
						m.G0 = v9 + int32(16)
						return v50
					}
				}
			}
		}
	}
}
func F_my_sha384_multi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74 int32
	_ = v74
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v78 int32
	_ = v78
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v97, v97__h uint64
	_, _ = v97, v97__h
	v5 = m.G0
	v7 = v5 - int32(240)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = l1
	v11 = v7 + int32(8)
	if v11 == int32(0) {
	} else {
		v15, v15__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, v11, int32(48), v15, v15__h)
		v18, v18__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, v11, int32(32), v18, v18__h)
		v21, v21__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, v11, int32(16), v21, v21__h)
		v24, v24__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v25 = int32(0)
		base.Simd_p_v128_store(m, v11, v25, v24, v24__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 4))) = v25
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 216, 4))) = v25
		v31, v31__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v11, int32(200), v31, v31__h)
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = v36 + int32(4)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v40 != 0 {
		v42 = v36
		v44 = v40
		for {
			v45 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = v42 + v45
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
			v51 = F_wc_Sha512Update(m, v7+v45, v44, v50)
			mBase = m.M
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = v52 + int32(4)
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
			if v56 != 0 {
				v42 = v52
				v44 = v56
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v62 = v7 + int32(8)
	if v62 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v69 = F_Sha512Final(m, v62)
			mBase = m.M
			if v69 != 0 {
			} else {
				v70 = int32(32)
				v74 = int32(16)
				v78 = int32(0)
				v82, v82__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
				v85, v85__h = 0x67332667ffc00b31, 0x8eb44a8768581511
				v88, v88__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
				v91, v91__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
				base.Simd_p_fx290(m, v62, l0, v82, v82__h, v85, v85__h, v88, v88__h, v91, v91__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 192, 4))) = v78
				v97, v97__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v62, int32(200), v97, v97__h)
			}
		}
	}
	m.G0 = v7 + int32(240)
	return
}
func F_my_sha512_context_size(m *base.Module) int32 {
	return int32(224)
}
func F_my_space_sleep(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v3 = m.G0
	v4 = int32(16)
	v5 = v3 - v4
	m.G0 = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8))) = base.I64_extend_i32_u(l0)
	v11 = F_clock_nanosleep(m, v5)
	mBase = m.M
	m.G0 = v5 + v4
	return
}
func F_my_store_ptr(m *base.Module, l0 int32, l1 int32, l2 int64) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v25 int32
	_ = v25
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	v3 = l2
	switch l1 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v3)
		return
	case 1:
		v155 = base.I32_wrap_i64(v3)
		v156 = int32(8)
		v162 = v155<<(uint(v156)%32) | int32(base.Ui32(v155&int32(65280))>>(uint(v156)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v162)
		return
	case 2:
		v144 = int64(base.Ui64(v3) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v144)
		v146 = base.I32_wrap_i64(v3)
		v147 = int32(8)
		v153 = v146<<(uint(v147)%32) | int32(base.Ui32(v146&int32(65280))>>(uint(v147)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v153)
		return
	case 3:
		v126 = base.I32_wrap_i64(v3)
		v140 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v126) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v126)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v126)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v126)
		base.Simd_p_v128_store32_lane(m, l0, v140, v140, __sv1, __sv1__h)
		return
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v3)
		v110 = base.I32_wrap_i64(v3)
		v123 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v3) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v110)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v110)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v110)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, l0, v123, v123, __sv5, __sv5__h)
		return
	case 5:
		v76 = base.I32_wrap_i64(v3)
		v77 = int32(8)
		v83 = v76<<(uint(v77)%32) | int32(base.Ui32(v76&int32(65280))>>(uint(v77)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v83)
		v102 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v3) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v3)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v76)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v76)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, l0, v102, v102, __sv9, __sv9__h)
		return
	case 6:
		v44 = int64(base.Ui64(v3) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v44)
		v46 = base.I32_wrap_i64(v3)
		v47 = int32(8)
		v53 = v46<<(uint(v47)%32) | int32(base.Ui32(v46&int32(65280))>>(uint(v47)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 2))) = uint16(v53)
		v73 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v3) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v3)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v3)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v46)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, l0, v73, v73, __sv13, __sv13__h)
		return
	case 7:
		v25 = base.I32_wrap_i64(v3)
		v40 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v3) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v3)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v3)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v3)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v25)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v25)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v25)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v25)
		base.Simd_p_v128_store64_lane(m, l0, v40, v40, __sv17, __sv17__h)
		return
	default:
		return
	}
}
func F_my_strdup(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = F_strlen(m, l0)
	v6 = v4 + int32(1)
	v7 = F_my_malloc(m, v6, l1)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(0) {
		} else {
			if v6 == int32(0) {
			} else {
				base.MemoryCopy(m, v7, l0, v6)
			}
		}
		return v7
	}
}
func F_my_strnxfrmlen_simple(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(1)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(v4) <= base.Ui32(v3) {
		v7 = v3
	} else {
		v7 = v4
	}
	return v7 * l1
}
func F_my_strnxfrmlen_unicode(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v5 = int32(1)
	v7 = base.I32_div_u_s(l1+v3-v5, v3)
	return v7 << (uint(v5) % 32)
}
func F_my_strxfrm_pad_desc_and_reverse_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186, v186__h uint64
	_, _ = v186, v186__h
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	v8 = int32(0)
	if l5 == v8 {
		v31 = l3
		v34 = v8
	} else {
		if l6&int32(64) == int32(0) {
			v31 = l3
			v34 = v8
		} else {
			v21 = l4 - l3
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v23 = v22 * l5
			v24 = base.B2i32(base.Ui32(v21) < base.Ui32(v23))
			if base.Ui32(v21) < base.Ui32(v23) {
				v25 = v21
			} else {
				v25 = v23
			}
			if v25 == int32(0) {
				v31 = l3
				v34 = v24
			} else {
				if v25 != 0 {
					base.MemoryFill(m, l3, int32(0), v25)
				} else {
				}
				v31 = l3 + v25
				v34 = v24
			}
		}
	}
	v36 = l6 & int32(65536)
	if l6&int32(256) != 0 {
		if v36 != 0 {
			v40 = v31 - int32(1)
			if base.Ui32(v40) < base.Ui32(l2) {
			} else {
				v47 = l2
				v49 = v40
				for {
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
					v58 = int32(-1)
					v59 = v57 ^ v58
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v59)
					v62 = v56 ^ v58
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v62)
					v64 = int32(1)
					v65 = v47 + v64
					v67 = v49 - v64
					if base.Ui32(v65) <= base.Ui32(v67) {
						v47 = v65
						v49 = v67
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(v31) <= base.Ui32(l2) {
			} else {
				v70 = v31 - l2
				if base.Ui32(int32(16)) <= base.Ui32(v70) {
					v74 = v70 & int32(-16)
					v77 = v74
					v81 = l2
					for {
						v90 = int32(0)
						base.Simd_p_fx3(m, v81)
						v95 = int32(16)
						v98 = v77 - v95
						if v98 != 0 {
							v77 = v98
							v81 = v81 + v95
							continue
						} else {
							break
						}
						break
					}
					if v70 == v74 {
					} else {
						v107 = l2 + v74
						v121 = v107
						for {
							v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
							v130 = v128 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v130)
							v133 = v121 + int32(1)
							if v133 != v31 {
								v121 = v133
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v107 = l2
					v121 = v107
					for {
						v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
						v130 = v128 ^ int32(-1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v130)
						v133 = v121 + int32(1)
						if v133 != v31 {
							v121 = v133
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
	} else {
		if v36 == int32(0) {
		} else {
			v138 = v31 - int32(1)
			if base.Ui32(v138) <= base.Ui32(l2) {
			} else {
				v143 = v31 - int32(2)
				v145 = l2 + int32(1)
				if base.Ui32(v145) < base.Ui32(v143) {
					v147 = v143
				} else {
					v147 = v145
				}
				v148 = l2 ^ int32(-1) + v147
				v150 = base.B2i32(v148 != int32(0))
				v152 = int32(1)
				v154 = int32(base.Ui32(v148-v150)>>(uint(v152)%32)) + v150
				v156 = v154 + v152
				if base.Ui32(v156) < base.Ui32(int32(32)) {
					v209 = l2
					v211 = v138
					v223 = v209
					v225 = v211
					for {
						v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
						v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v233)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v232)
						v236 = int32(1)
						v237 = v223 + v236
						v239 = v225 - v236
						if base.Ui32(v237) < base.Ui32(v239) {
							v223 = v237
							v225 = v239
							continue
						} else {
							break
						}
						break
					}
				} else {
					if base.Ui32(v31) <= base.Ui32(l2) {
						v168 = v156 & int32(-16)
						v172 = v31 - int32(16)
						v179 = l2
						v180 = v168
						for {
							v185 = int32(0)
							v189, v189__h = 0x8090a0b0c0d0e0f, 0x1020304050607
							v186, v186__h, v188, v188__h, v190, v190__h, v194, v194__h = base.Simd_p_fx6(m, v172, v185, v179, v189, v189__h)
							v197 = int32(16)
							v202 = v180 - v197
							if v202 != 0 {
								v172 = v172 - v197
								v179 = v179 + v197
								v180 = v202
								continue
							} else {
								break
							}
							break
						}
						if v168 == v156 {
						} else {
							v209 = l2 + v168
							v211 = v138 - v168
							v223 = v209
							v225 = v211
							for {
								v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
								v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v233)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v232)
								v236 = int32(1)
								v237 = v223 + v236
								v239 = v225 - v236
								if base.Ui32(v237) < base.Ui32(v239) {
									v223 = v237
									v225 = v239
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(v154+v145) <= base.Ui32(v31+(v154^int32(-1))) {
							v168 = v156 & int32(-16)
							v172 = v31 - int32(16)
							v179 = l2
							v180 = v168
							for {
								v185 = int32(0)
								v189, v189__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v186, v186__h, v188, v188__h, v190, v190__h, v194, v194__h = base.Simd_p_fx6(m, v172, v185, v179, v189, v189__h)
								v197 = int32(16)
								v202 = v180 - v197
								if v202 != 0 {
									v172 = v172 - v197
									v179 = v179 + v197
									v180 = v202
									continue
								} else {
									break
								}
								break
							}
							if v168 == v156 {
							} else {
								v209 = l2 + v168
								v211 = v138 - v168
								v223 = v209
								v225 = v211
								for {
									v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
									v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v233)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v232)
									v236 = int32(1)
									v237 = v223 + v236
									v239 = v225 - v236
									if base.Ui32(v237) < base.Ui32(v239) {
										v223 = v237
										v225 = v239
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v209 = l2
							v211 = v138
							v223 = v209
							v225 = v211
							for {
								v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
								v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v233)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v232)
								v236 = int32(1)
								v237 = v223 + v236
								v239 = v225 - v236
								if base.Ui32(v237) < base.Ui32(v239) {
									v223 = v237
									v225 = v239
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
	}
	if l6&int32(128) == int32(0) {
		v263 = v31
	} else {
		if base.Ui32(l4) <= base.Ui32(v31) {
			v263 = v31
		} else {
			v260 = l4 - v31
			if v260 != 0 {
				base.MemoryFill(m, v31, int32(0), v260)
			} else {
			}
			v263 = l4
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v263 - l2
	return
}
func F_my_ucs2_uni(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	if base.Ui32(l2+int32(2)) <= base.Ui32(l3) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9 | v10<<(uint(int32(8))%32)
		v16 = int32(2)
	} else {
		v16 = int32(-102)
	}
	return v16
}
func F_my_uni_utf16le(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = l1
	if base.B2i32(v2&int32(-8192) != int32(57344))&base.B2i32(base.Ui32(int32(55296)) <= base.Ui32(v2)) == int32(0) {
		if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
			return int32(-102)
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v2)
			return int32(2)
		}
	} else {
		if base.Ui32(v2-int32(1114112)) < base.Ui32(int32(-1048577)) {
			return int32(0)
		} else {
			if base.Ui32(l3) < base.Ui32(l2+int32(4)) {
				return int32(-104)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v2<<(uint(int32(16))%32)&int32(67043328) | (int32(base.Ui32(v2)>>(uint(int32(10))%32))+int32(960))&int32(1023) | int32(-603924480)
				return int32(4)
			}
		}
	}
}
func F_my_uni_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	v2 = l1
	if base.Ui32(v2) <= base.Ui32(int32(127)) {
		if base.Ui32(l3) <= base.Ui32(l2) {
			return int32(-101)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		}
	} else {
		if base.Ui32(v2) <= base.Ui32(int32(2047)) {
			if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
				return int32(-102)
			} else {
				v23 = v2&int32(63) | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v23)
				v28 = int32(base.Ui32(v2)>>(uint(int32(6))%32)) | int32(192)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v28)
				return int32(2)
			}
		} else {
			if base.Ui32(int32(65535)) < base.Ui32(v2) {
				return int32(0)
			} else {
				if base.Ui32(l3) < base.Ui32(l2+int32(3)) {
					return int32(-103)
				} else {
					v41 = int32(63)
					v43 = int32(128)
					v44 = v2&v41 | v43
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v44)
					v49 = int32(base.Ui32(v2)>>(uint(int32(12))%32)) | int32(224)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v49)
					v56 = int32(base.Ui32(v2)>>(uint(int32(6))%32))&v41 | v43
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v56)
					return int32(3)
				}
			}
		}
	}
}
func F_my_virtual_mem_commit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	if l0 == int32(0) {
		v10 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v10
		v16 = F___wrap_posix_memalign(m, v6+int32(12), int32(4096), l1)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 != 0 {
				v31 = v10
				m.G0 = v6 + int32(16)
				return v31
			} else {
				if l1 != 0 {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
					base.MemoryFill(m, v20, int32(0), l1)
				} else {
				}
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v24 = v23
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
				m.T0[v28].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(l1), int32(0))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = v24
					m.G0 = v6 + int32(16)
					return v31
				}
			}
		}
	} else {
		v24 = l0
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
		m.T0[v28].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(l1), int32(0))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = v24
			m.G0 = v6 + int32(16)
			return v31
		}
	}
}
