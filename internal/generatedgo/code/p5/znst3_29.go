package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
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
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	if l0 == l5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v192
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
		v192 = v19
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
	if int32(159) < v35-l8 {
		v192 = v19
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
	goto L26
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
	if v92 != 0 {
		goto L35
	} else {
		goto L36
	}
L26:
	;
	v76 = l11
	v78 = int32(28)
	goto L29
L28:
	;
	v92 = int32(0)
	goto L25
L29:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if l0 == v79 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	v92 = v76
	goto L25
L32:
	;
	goto L33
L33:
	;
	v84 = v78 - int32(1)
	if v84 != 0 {
		v76 = v76 + int32(4)
		v78 = v84
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v95 = v92
	goto L37
L36:
	;
	v95 = l11 + int32(112)
	goto L37
L37:
	;
	v96 = v95 - l11
	v98 = v96 >> (uint(int32(2)) % 32)
	if int32(27) < v98 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	return int32(-1)
L39:
	;
	goto L40
L40:
	;
	v105 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(16499664))), 0, 1))))
	switch v96&int32(-5) - int32(88) {
	case 0:
		goto L43
	default:
		goto L42
	case 8:
		goto L44
	}
L41:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v180 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v105)
	v185 = int32(0)
	if int32(21) < v98 {
		v192 = v185
		goto L1
	} else {
		goto L72
	}
L42:
	;
	if base.Ui32(v105-int32(97)) < base.Ui32(int32(26)) {
		goto L58
	} else {
		goto L59
	}
L43:
	;
	v139 = int32(80)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v139)
	goto L41
L44:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if l3 != v110 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(1))), 0, 1))))
	if base.Ui32(v115-int32(97)) < base.Ui32(int32(26)) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v110 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v105)
	return int32(0)
L48:
	;
	v123 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if base.Ui32(v123-int32(97)) < base.Ui32(int32(26)) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v122 = v115 & int32(95)
	goto L51
L50:
	;
	v122 = v115
	goto L51
L51:
	;
	goto L48
L52:
	;
	if v122 != v130 {
		v192 = int32(-1)
		goto L1
	} else {
		goto L56
	}
L53:
	;
	v130 = v123 & int32(95)
	goto L55
L54:
	;
	v130 = v123
	goto L55
L55:
	;
	goto L52
L56:
	;
	goto L47
L57:
	;
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v147 != v148 {
		goto L41
	} else {
		goto L61
	}
L58:
	;
	v147 = v105 & int32(95)
	goto L60
L59:
	;
	v147 = v105
	goto L60
L60:
	;
	goto L57
L61:
	;
	if base.Ui32(v147-int32(65)) < base.Ui32(int32(26)) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v156)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v158 != int32(1) {
		goto L41
	} else {
		goto L66
	}
L63:
	;
	v156 = v147 | int32(32)
	goto L65
L64:
	;
	v156 = v147
	goto L65
L65:
	;
	goto L62
L66:
	;
	v161 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v161)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v164 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
	if v164 < v161 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v167 = v163
	goto L69
L68:
	;
	v167 = v164
	goto L69
L69:
	;
	if v167 == int32(0) {
		goto L41
	} else {
		goto L70
	}
L70:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
	if int32(159) < v170-l8 {
		goto L41
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v170 + int32(4)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v177
	goto L41
L72:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v188 + int32(1)
	v192 = v185
	goto L1
}
