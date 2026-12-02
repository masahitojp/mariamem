package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	if l0 == l5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v329
L2:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v14 != int32(1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l0 != l6 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	return int32(-1)
L6:
	;
	goto L7
L7:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v19)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v22 + int32(1)
	v26 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v26)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
	if v29 < v19 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v32 = v28
	goto L10
L9:
	;
	v32 = v29
	goto L10
L10:
	;
	if v32 == int32(0) {
		v329 = v19
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
	if int32(159) < v35-l8 {
		v329 = v19
		goto L1
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v35 + int32(4)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v42
	return int32(0)
L13:
	;
	v75 = int32(28)
	if l11&int32(3) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
	if v48 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v51 = v47
	goto L17
L16:
	;
	v51 = v48
	goto L17
L17:
	;
	if v51 == int32(0) {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v54 != int32(1) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(-1)
L20:
	;
	goto L21
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
	if int32(159) < v59-l8 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	goto L24
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v59 + int32(4)
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v70
	return v70
L25:
	;
	if v222 != 0 {
		goto L59
	} else {
		goto L60
	}
L26:
	;
	v222 = int32(0)
	goto L25
L27:
	;
	v200 = v192
	v201 = v193
	goto L53
L28:
	;
	if v147 == int32(0) {
		goto L26
	} else {
		goto L44
	}
L29:
	;
	v145 = l11
	v146 = v75
	v147 = int32(1)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11)), 0, 1))))
	if v87 == l0&int32(255) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v192 = l11
	v193 = v75
	goto L27
L33:
	;
	goto L34
L34:
	;
	v92 = int32(27)
	v96 = l11 + int32(1)
	if v96&int32(3) == int32(0) {
		v145 = v96
		v146 = v92
		v147 = int32(1)
		goto L28
	} else {
		goto L35
	}
L35:
	;
	goto L36
L36:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v103 == l0&int32(255) {
		v192 = v96
		v193 = v92
		goto L27
	} else {
		goto L37
	}
L37:
	;
	v108 = int32(26)
	v112 = l11 + int32(2)
	if v112&int32(3) == int32(0) {
		v145 = v112
		v146 = v108
		v147 = int32(1)
		goto L28
	} else {
		goto L38
	}
L38:
	;
	goto L39
L39:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v119 == l0&int32(255) {
		v192 = v112
		v193 = v108
		goto L27
	} else {
		goto L40
	}
L40:
	;
	v123 = int32(3)
	v124 = int32(25)
	v128 = l11 + v123
	if v128&v123 == int32(0) {
		v145 = v128
		v146 = v124
		v147 = int32(1)
		goto L28
	} else {
		goto L41
	}
L41:
	;
	goto L42
L42:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if v135 == l0&int32(255) {
		v192 = v128
		v193 = v124
		goto L27
	} else {
		goto L43
	}
L43:
	;
	v145 = l11 + int32(4)
	v146 = int32(24)
	v147 = int32(1)
	goto L28
L44:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
	if v150 == l0&int32(255) {
		v184 = v145
		v185 = v146
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if v185 == int32(0) {
		goto L26
	} else {
		goto L52
	}
L46:
	;
	if base.Ui32(v146) < base.Ui32(int32(4)) {
		v184 = v145
		v185 = v146
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v163 = v145
	v164 = v146
	goto L48
L48:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v168 = v167 ^ l0&int32(255)*int32(16843009)
	v171 = int32(-2139062144)
	if (int32(16843008)-v168|v168)&v171 != v171 {
		v192 = v163
		v193 = v164
		goto L27
	} else {
		goto L50
	}
L49:
	;
	v184 = v176
	v185 = v178
	goto L45
L50:
	;
	v175 = int32(4)
	v176 = v163 + v175
	v178 = v164 - v175
	if base.Ui32(int32(3)) < base.Ui32(v178) {
		v163 = v176
		v164 = v178
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v192 = v184
	v193 = v185
	goto L27
L53:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if l0&int32(255) == v203 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L26
L55:
	;
	v222 = v200
	goto L25
L56:
	;
	goto L57
L57:
	;
	v205 = int32(1)
	v208 = v201 - v205
	if v208 != 0 {
		v200 = v200 + v205
		v201 = v208
		goto L53
	} else {
		goto L58
	}
L58:
	;
	goto L54
L59:
	;
	v225 = v222
	goto L61
L60:
	;
	v225 = l11 + int32(28)
	goto L61
L61:
	;
	v226 = v225 - l11
	if int32(27) < v226 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	return int32(-1)
L63:
	;
	goto L64
L64:
	;
	v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(16499664))), 0, 1))))
	switch v226&int32(-2) - int32(22) {
	case 0:
		goto L66
	default:
		goto L65
	case 2:
		goto L67
	}
L65:
	;
	if base.Ui32(v233-int32(97)) < base.Ui32(int32(26)) {
		goto L82
	} else {
		goto L83
	}
L66:
	;
	v267 = int32(80)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v267)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v269 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))) = uint8(v233)
	return int32(0)
L67:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if l3 != v238 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v243 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238-int32(1))), 0, 1))))
	if base.Ui32(v243-int32(97)) < base.Ui32(int32(26)) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v238 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v233)
	return int32(0)
L71:
	;
	v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if base.Ui32(v251-int32(97)) < base.Ui32(int32(26)) {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	v250 = v243 & int32(95)
	goto L74
L73:
	;
	v250 = v243
	goto L74
L74:
	;
	goto L71
L75:
	;
	if v250 != v258 {
		v329 = int32(-1)
		goto L1
	} else {
		goto L79
	}
L76:
	;
	v258 = v251 & int32(95)
	goto L78
L77:
	;
	v258 = v251
	goto L78
L78:
	;
	goto L75
L79:
	;
	goto L70
L80:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v315 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v233)
	v320 = int32(0)
	if int32(21) < v226 {
		v329 = v320
		goto L1
	} else {
		goto L96
	}
L81:
	;
	v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v282 != v283 {
		goto L80
	} else {
		goto L85
	}
L82:
	;
	v282 = v233 & int32(95)
	goto L84
L83:
	;
	v282 = v233
	goto L84
L84:
	;
	goto L81
L85:
	;
	if base.Ui32(v282-int32(65)) < base.Ui32(int32(26)) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v291)
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v293 != int32(1) {
		goto L80
	} else {
		goto L90
	}
L87:
	;
	v291 = v282 | int32(32)
	goto L89
L88:
	;
	v291 = v282
	goto L89
L89:
	;
	goto L86
L90:
	;
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v296)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v299 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
	if v299 < v296 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v302 = v298
	goto L93
L92:
	;
	v302 = v299
	goto L93
L93:
	;
	if v302 == int32(0) {
		goto L80
	} else {
		goto L94
	}
L94:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
	if int32(159) < v305-l8 {
		goto L80
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v305 + int32(4)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = v312
	goto L80
L96:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v323 + int32(1)
	v329 = v320
	goto L1
}
func F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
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
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__26localeC1ERKS0_(m, v10, l1+int32(28))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(27462536)
	v20 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
	if v20 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v10+int32(8), int32(6967))
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			v111 = int32(m.ExcTag)
			v112 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v115 = F__ZNSt3__26localeD1Ev(m, v10)
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
			} else {
				{
					m.ExcTag = uint32(v111)
					m.ExcVals[0] = uint64(v112)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
			v38 = v36 - int32(1)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			if base.Ui32(v38) < base.Ui32((v39-v40)>>(uint(int32(2))%32)) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v38<<(uint(int32(2))%32))), 0, 4)))
				if v48 != 0 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
					v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, int32(16499664), int32(16499692), l2)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						v111 = int32(m.ExcTag)
						v112 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v115 = F__ZNSt3__26localeD1Ev(m, v10)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
						} else {
							{
								m.ExcTag = uint32(v111)
								m.ExcVals[0] = uint64(v112)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						v59 = int32(27462592)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
						v63 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(0), 4)))))
						if v63 != int32(-1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(12)
							F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462592), v10+int32(8), int32(6967))
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								v111 = int32(m.ExcTag)
								v112 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v115 = F__ZNSt3__26localeD1Ev(m, v10)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
								} else {
									{
										m.ExcTag = uint32(v111)
										m.ExcVals[0] = uint64(v112)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
								v81 = v79 - int32(1)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
								if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
									if v91 != 0 {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
										v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
											v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v111 = int32(m.ExcTag)
												v112 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v111)
														m.ExcVals[0] = uint64(v112)
														m.ExcPending = 1
													}
												}
												return
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v102)
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
												m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													v111 = int32(m.ExcTag)
													v112 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v115 = F__ZNSt3__26localeD1Ev(m, v10)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
													} else {
														{
															m.ExcTag = uint32(v111)
															m.ExcVals[0] = uint64(v112)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v118 = F__ZNSt3__26localeD1Ev(m, v10)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return
													} else {
														m.G0 = v10 + int32(16)
														return
													}
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
							v81 = v79 - int32(1)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
							if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
								if v91 != 0 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
									v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
										v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v102)
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
											m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												v111 = int32(m.ExcTag)
												v112 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v111)
														m.ExcVals[0] = uint64(v112)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v118 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													return
												} else {
													m.G0 = v10 + int32(16)
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						v111 = int32(m.ExcTag)
						v112 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v115 = F__ZNSt3__26localeD1Ev(m, v10)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
						} else {
							{
								m.ExcTag = uint32(v111)
								m.ExcVals[0] = uint64(v112)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					v111 = int32(m.ExcTag)
					v112 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__26localeD1Ev(m, v10)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
		v38 = v36 - int32(1)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
		if base.Ui32(v38) < base.Ui32((v39-v40)>>(uint(int32(2))%32)) {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v38<<(uint(int32(2))%32))), 0, 4)))
			if v48 != 0 {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
				v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, int32(16499664), int32(16499692), l2)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					v111 = int32(m.ExcTag)
					v112 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__26localeD1Ev(m, v10)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v59 = int32(27462592)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
					v63 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(0), 4)))))
					if v63 != int32(-1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(12)
						F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462592), v10+int32(8), int32(6967))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							v111 = int32(m.ExcTag)
							v112 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__26localeD1Ev(m, v10)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v111)
									m.ExcVals[0] = uint64(v112)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
							v81 = v79 - int32(1)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
							if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
								if v91 != 0 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
									v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
										v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v102)
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
											m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												v111 = int32(m.ExcTag)
												v112 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v111)
														m.ExcVals[0] = uint64(v112)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v118 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													return
												} else {
													m.G0 = v10 + int32(16)
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
						v81 = v79 - int32(1)
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
						if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
							if v91 != 0 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
								v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
									v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v102)
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
										m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v118 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return
											} else {
												m.G0 = v10 + int32(16)
												return
											}
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						} else {
							F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								v111 = int32(m.ExcTag)
								v112 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v115 = F__ZNSt3__26localeD1Ev(m, v10)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
								} else {
									{
										m.ExcTag = uint32(v111)
										m.ExcVals[0] = uint64(v112)
										m.ExcPending = 1
									}
								}
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					v111 = int32(m.ExcTag)
					v112 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__26localeD1Ev(m, v10)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				v111 = int32(m.ExcTag)
				v112 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v115 = F__ZNSt3__26localeD1Ev(m, v10)
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
				} else {
					{
						m.ExcTag = uint32(v111)
						m.ExcVals[0] = uint64(v112)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
