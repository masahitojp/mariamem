package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__210__time_put8__do_putEPwRS1_PK2tmcc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v84 int32
	_ = v84
	v5 = l4
	v6 = l5
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(128)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))) = uint8(v7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 9, 1))) = uint8(v5)
	v16 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v16)
	if v6 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 1))) = uint8(v5)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 9, 1))) = uint8(v6)
	} else {
	}
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = F___strftime_l(m, v10+int32(16), int32(100), v10+int32(8), l3, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
		if v34 != 0 {
			if v34 == int32(-1) {
				v42 = int32(18772168)
			} else {
				v42 = v34
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v42
		} else {
		}
		v44 = int32(-1)
		if v37 != 0 {
			v46 = v37
		} else {
			v46 = v44
		}
		if v46 == int32(18772168) {
			v49 = v44
		} else {
			v49 = v46
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4))) = v49
		v58 = F_mbsrtowcs(m, l1, v10+int32(4), (v33-l1)>>(uint(int32(2))%32), v10+int32(8))
		mBase = m.M
		if v49 != 0 {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
			if v49 != 0 {
				if v49 == int32(-1) {
					v69 = int32(18772168)
				} else {
					v69 = v49
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v69
			} else {
			}
		} else {
		}
		if v58 == int32(-1) {
			F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8670892))
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l1 + v58<<(uint(int32(2))%32)
			m.G0 = v10 + int32(128)
			return
		}
	}
}
func F__ZNKSt3__212ctype_bynameIcE10do_tolowerEPcPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	if l1 != l2 {
		v8 = l1
		for {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if base.Ui32(v12-int32(65)) < base.Ui32(int32(26)) {
				v20 = v12 | int32(32)
			} else {
				v20 = v12
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v20)
			v23 = v8 + int32(1)
			if v23 != l2 {
				v8 = v23
				continue
			} else {
				break
			}
			break
		}
		v26 = v23
	} else {
		v26 = l1
	}
	return v26
}
func F__ZNKSt3__212ctype_bynameIcE10do_toupperEPcPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	if l1 != l2 {
		v8 = l1
		for {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if base.Ui32(v12-int32(97)) < base.Ui32(int32(26)) {
				v20 = v12 & int32(95)
			} else {
				v20 = v12
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v20)
			v23 = v8 + int32(1)
			if v23 != l2 {
				v8 = v23
				continue
			} else {
				break
			}
			break
		}
		v26 = v23
	} else {
		v26 = l1
	}
	return v26
}
func F__ZNKSt3__214__codecvt_utf8IDiE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v139 int32
	_ = v139
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l3-l2 < int32(3) {
		v33 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v172 - l2
L2:
	;
	if base.Ui32(l3) <= base.Ui32(v33) {
		v172 = v33
		goto L10
	} else {
		goto L11
	}
L3:
	;
	if v7&int32(4) == int32(0) {
		v33 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != int32(239) {
		v33 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v23 != int32(187) {
		v33 = l2
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v28 == int32(191) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v31 = int32(3)
	goto L9
L8:
	;
	v31 = int32(0)
	goto L9
L9:
	;
	v33 = l2 + v31
	goto L2
L10:
	;
	goto L1
L11:
	;
	if l4 == int32(0) {
		v172 = v33
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v43 = v33
	v46 = int32(1)
	goto L13
L13:
	;
	v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	v50 = v48 & int32(255)
	if int32(0) <= v48 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v172 = v162
	goto L10
L15:
	;
	v162 = v161 + v43
	if base.Ui32(l3) <= base.Ui32(v162) {
		v172 = v162
		goto L10
	} else {
		goto L52
	}
L16:
	;
	if base.Ui32(v6) < base.Ui32(v50) {
		v172 = v43
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v48) < base.Ui32(int32(-62)) {
		v172 = v43
		goto L10
	} else {
		goto L20
	}
L19:
	;
	v161 = int32(1)
	goto L15
L20:
	;
	if base.Ui32(v48) <= base.Ui32(int32(-33)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if l3-v43 < int32(2) {
		v172 = v43
		goto L10
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v48) <= base.Ui32(int32(-17)) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	if v62&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v6) < base.Ui32(v62&int32(63)|v50<<(uint(int32(6))%32)&int32(1984)) {
		v172 = v43
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v161 = int32(2)
	goto L15
L27:
	;
	if l3-v43 < int32(3) {
		v172 = v43
		goto L10
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v48) {
		v172 = v43
		goto L10
	} else {
		goto L40
	}
L30:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	switch v50 - int32(224) {
	case 0:
		goto L34
	default:
		goto L32
	case 13:
		goto L33
	}
L31:
	;
	if v81&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L38
	}
L32:
	;
	if int32(-65) < v82 {
		v172 = v43
		goto L10
	} else {
		goto L37
	}
L33:
	;
	if v82 < int32(-96) {
		goto L31
	} else {
		goto L36
	}
L34:
	;
	if v82&int32(-32) == int32(-96) {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v172 = v43
	goto L10
L36:
	;
	v172 = v43
	goto L10
L37:
	;
	goto L31
L38:
	;
	v97 = int32(63)
	if base.Ui32(v6) < base.Ui32(v81&v97|(v50<<(uint(int32(12))%32)&int32(61440)|v82&v97<<(uint(int32(6))%32))) {
		v172 = v43
		goto L10
	} else {
		goto L39
	}
L39:
	;
	v161 = int32(3)
	goto L15
L40:
	;
	if l3-v43 < int32(4) {
		v172 = v43
		goto L10
	} else {
		goto L41
	}
L41:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	switch v50 - int32(240) {
	case 0:
		goto L45
	default:
		goto L43
	case 4:
		goto L44
	}
L42:
	;
	if v117&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L49
	}
L43:
	;
	if int32(-65) < v118 {
		v172 = v43
		goto L10
	} else {
		goto L48
	}
L44:
	;
	if v118 < int32(-112) {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	if base.Ui32((v118+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v172 = v43
	goto L10
L47:
	;
	v172 = v43
	goto L10
L48:
	;
	goto L42
L49:
	;
	if v116&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v139 = int32(63)
	if base.Ui32(v6) < base.Ui32(v116&v139|(v117<<(uint(int32(6))%32)&int32(4032)|(v50<<(uint(int32(18))%32)&int32(1835008)|v118&v139<<(uint(int32(12))%32)))) {
		v172 = v43
		goto L10
	} else {
		goto L51
	}
L51:
	;
	v161 = int32(4)
	goto L15
L52:
	;
	if base.Ui32(v46) < base.Ui32(l4) {
		v43 = v162
		v46 = v46 + int32(1)
		goto L13
	} else {
		goto L53
	}
L53:
	;
	goto L14
}
func F__ZNKSt3__214__codecvt_utf8IDsE6do_outER11__mbstate_tPKDsS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v12&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v102
	return v101
L2:
	;
	if l6-l5 < int32(3) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v25 = l5
	goto L4
L4:
	;
	v26 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		v101 = v26
		v102 = l2
		v105 = v25
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v101 = int32(1)
	v102 = l2
	v105 = l5
	goto L1
L6:
	;
	goto L7
L7:
	;
	v19 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 1))) = uint8(v19)
	v21 = int32(48111)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v21)
	v25 = l5 + int32(3)
	goto L4
L8:
	;
	v30 = l2
	v33 = v25
	goto L9
L9:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	if base.Ui32(v11) < base.Ui32(v38) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v101 = v26
	v102 = v98
	v105 = v96
	goto L1
L11:
	;
	v101 = int32(2)
	v102 = v30
	v105 = v33
	goto L1
L12:
	;
	goto L13
L13:
	;
	if v38&int32(63488) == int32(55296) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v101 = int32(2)
	v102 = v30
	v105 = v33
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v38) <= base.Ui32(int32(127)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v98 = v30 + int32(2)
	if base.Ui32(v98) < base.Ui32(l3) {
		v30 = v98
		v33 = v96
		goto L9
	} else {
		goto L33
	}
L18:
	;
	if l6-v33 <= int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v55 = l6 - v33
	if base.Ui32(v38) <= base.Ui32(int32(2047)) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v101 = int32(1)
	v102 = v30
	v105 = v33
	goto L1
L22:
	;
	goto L23
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v38)
	v96 = v33 + int32(1)
	goto L17
L24:
	;
	if v55 < int32(2) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	if v55 < int32(3) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v101 = int32(1)
	v102 = v30
	v105 = v33
	goto L1
L28:
	;
	goto L29
L29:
	;
	v64 = v38&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1, 1))) = uint8(v64)
	v69 = int32(base.Ui32(v38)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v69)
	v96 = v33 + int32(2)
	goto L17
L30:
	;
	v101 = int32(1)
	v102 = v30
	v105 = v33
	goto L1
L31:
	;
	goto L32
L32:
	;
	v76 = int32(63)
	v78 = int32(128)
	v79 = v38&v76 | v78
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2, 1))) = uint8(v79)
	v84 = int32(base.Ui32(v38)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v84)
	v91 = int32(base.Ui32(v38)>>(uint(int32(6))%32))&v76 | v78
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1, 1))) = uint8(v91)
	v96 = v33 + int32(3)
	goto L17
L33:
	;
	goto L10
}
func F__ZNKSt3__214__codecvt_utf8IwE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v139 int32
	_ = v139
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l3-l2 < int32(3) {
		v33 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v172 - l2
L2:
	;
	if base.Ui32(l3) <= base.Ui32(v33) {
		v172 = v33
		goto L10
	} else {
		goto L11
	}
L3:
	;
	if v7&int32(4) == int32(0) {
		v33 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != int32(239) {
		v33 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v23 != int32(187) {
		v33 = l2
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v28 == int32(191) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v31 = int32(3)
	goto L9
L8:
	;
	v31 = int32(0)
	goto L9
L9:
	;
	v33 = l2 + v31
	goto L2
L10:
	;
	goto L1
L11:
	;
	if l4 == int32(0) {
		v172 = v33
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v43 = v33
	v46 = int32(1)
	goto L13
L13:
	;
	v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	v50 = v48 & int32(255)
	if int32(0) <= v48 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v172 = v162
	goto L10
L15:
	;
	v162 = v161 + v43
	if base.Ui32(l3) <= base.Ui32(v162) {
		v172 = v162
		goto L10
	} else {
		goto L52
	}
L16:
	;
	if base.Ui32(v6) < base.Ui32(v50) {
		v172 = v43
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v48) < base.Ui32(int32(-62)) {
		v172 = v43
		goto L10
	} else {
		goto L20
	}
L19:
	;
	v161 = int32(1)
	goto L15
L20:
	;
	if base.Ui32(v48) <= base.Ui32(int32(-33)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if l3-v43 < int32(2) {
		v172 = v43
		goto L10
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v48) <= base.Ui32(int32(-17)) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	if v62&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v6) < base.Ui32(v62&int32(63)|v50<<(uint(int32(6))%32)&int32(1984)) {
		v172 = v43
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v161 = int32(2)
	goto L15
L27:
	;
	if l3-v43 < int32(3) {
		v172 = v43
		goto L10
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v48) {
		v172 = v43
		goto L10
	} else {
		goto L40
	}
L30:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	switch v50 - int32(224) {
	case 0:
		goto L34
	default:
		goto L32
	case 13:
		goto L33
	}
L31:
	;
	if v81&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L38
	}
L32:
	;
	if int32(-65) < v82 {
		v172 = v43
		goto L10
	} else {
		goto L37
	}
L33:
	;
	if v82 < int32(-96) {
		goto L31
	} else {
		goto L36
	}
L34:
	;
	if v82&int32(-32) == int32(-96) {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v172 = v43
	goto L10
L36:
	;
	v172 = v43
	goto L10
L37:
	;
	goto L31
L38:
	;
	v97 = int32(63)
	if base.Ui32(v6) < base.Ui32(v81&v97|(v50<<(uint(int32(12))%32)&int32(61440)|v82&v97<<(uint(int32(6))%32))) {
		v172 = v43
		goto L10
	} else {
		goto L39
	}
L39:
	;
	v161 = int32(3)
	goto L15
L40:
	;
	if l3-v43 < int32(4) {
		v172 = v43
		goto L10
	} else {
		goto L41
	}
L41:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	switch v50 - int32(240) {
	case 0:
		goto L45
	default:
		goto L43
	case 4:
		goto L44
	}
L42:
	;
	if v117&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L49
	}
L43:
	;
	if int32(-65) < v118 {
		v172 = v43
		goto L10
	} else {
		goto L48
	}
L44:
	;
	if v118 < int32(-112) {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	if base.Ui32((v118+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v172 = v43
	goto L10
L47:
	;
	v172 = v43
	goto L10
L48:
	;
	goto L42
L49:
	;
	if v116&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v139 = int32(63)
	if base.Ui32(v6) < base.Ui32(v116&v139|(v117<<(uint(int32(6))%32)&int32(4032)|(v50<<(uint(int32(18))%32)&int32(1835008)|v118&v139<<(uint(int32(12))%32)))) {
		v172 = v43
		goto L10
	} else {
		goto L51
	}
L51:
	;
	v161 = int32(4)
	goto L15
L52:
	;
	if base.Ui32(v46) < base.Ui32(l4) {
		v43 = v162
		v46 = v46 + int32(1)
		goto L13
	} else {
		goto L53
	}
L53:
	;
	goto L14
}
func F__ZNKSt3__215error_condition7messageEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
	m.T0[v6].(func(*base.Module, int32, int32, int32))(m, l0, v3, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE14do_curr_symbolEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 35, 1))))
	if int32(0) <= v3 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(24))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v14
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, l0, v16, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE14do_frac_digitsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	return v2
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE16do_thousands_sepEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
	return v2
}
func F__ZNKSt3__217moneypunct_bynameIwLb0EE14do_frac_digitsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	return v2
}
func F__ZNKSt3__220__codecvt_utf8_utf16IDsE5do_inER11__mbstate_tPKcS5_RS5_PDsS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v266 int32
	_ = v266
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = v11 + int32(12)
	v16 = v11 + int32(8)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if l3-l2 < int32(3) {
		v45 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v286
	m.G0 = v11 + int32(16)
	return v283
L2:
	;
	if base.Ui32(v45) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if v18&int32(4) == int32(0) {
		v45 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v33 != int32(239) {
		v45 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v36 != int32(187) {
		v45 = l2
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v39 != int32(191) {
		v45 = l2
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v43 = l2 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v43
	v45 = v43
	goto L2
L8:
	;
	v283 = v266
	goto L1
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v48 = v45
	v51 = v47
	goto L12
L10:
	;
	goto L11
L11:
	;
	v266 = int32(0)
	goto L8
L12:
	;
	v61 = int32(1)
	if base.Ui32(l6) <= base.Ui32(v51) {
		v266 = v61
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if base.Ui32(v17) < base.Ui32(v63) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v283 = int32(2)
	goto L1
L16:
	;
	goto L17
L17:
	;
	if int32(0) <= base.I32_extend8_s(v63) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v238 = v229 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v238
	v240 = v48 + v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v240
	if base.Ui32(v240) < base.Ui32(l3) {
		v48 = v240
		v51 = v238
		goto L12
	} else {
		goto L70
	}
L19:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v63)
	v229 = v51
	v236 = int32(1)
	goto L18
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v63) < base.Ui32(int32(194)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v283 = int32(2)
	goto L1
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v63) <= base.Ui32(int32(223)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if l3-v48 < int32(2) {
		v266 = v61
		goto L8
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v63) <= base.Ui32(int32(239)) {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	if v79&int32(192) != int32(128) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v283 = int32(2)
	goto L1
L30:
	;
	goto L31
L31:
	;
	v92 = v79&int32(63) | v63<<(uint(int32(6))%32)&int32(1984)
	if base.Ui32(v17) < base.Ui32(v92) {
		v266 = int32(2)
		goto L8
	} else {
		goto L32
	}
L32:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v92)
	v229 = v51
	v236 = int32(2)
	goto L18
L33:
	;
	v98 = l3 - v48
	if v98 < int32(2) {
		v266 = v61
		goto L8
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(int32(244)) < base.Ui32(v63) {
		goto L49
	} else {
		goto L50
	}
L36:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	switch v63 - int32(224) {
	case 0:
		goto L40
	default:
		goto L38
	case 13:
		goto L39
	}
L37:
	;
	if v98 == int32(2) {
		v266 = v61
		goto L8
	} else {
		goto L44
	}
L38:
	;
	if v101 <= int32(-65) {
		goto L37
	} else {
		goto L43
	}
L39:
	;
	if v101 < int32(-96) {
		goto L37
	} else {
		goto L42
	}
L40:
	;
	if v101&int32(-32) == int32(-96) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v283 = int32(2)
	goto L1
L42:
	;
	v283 = int32(2)
	goto L1
L43:
	;
	v283 = int32(2)
	goto L1
L44:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2, 1))))
	if v117&int32(192) != int32(128) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v283 = int32(2)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v124 = int32(63)
	v133 = v117&v124 | (v101&v124<<(uint(int32(6))%32) | v63<<(uint(int32(12))%32))
	if base.Ui32(v17) < base.Ui32(v133&int32(65535)) {
		v266 = int32(2)
		goto L8
	} else {
		goto L48
	}
L48:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v133)
	v229 = v51
	v236 = int32(3)
	goto L18
L49:
	;
	v283 = int32(2)
	goto L1
L50:
	;
	goto L51
L51:
	;
	v142 = l3 - v48
	if v142 < int32(2) {
		v266 = v61
		goto L8
	} else {
		goto L52
	}
L52:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	v146 = base.I32_extend8_s(v145)
	switch v63 - int32(240) {
	case 0:
		goto L56
	default:
		goto L54
	case 4:
		goto L55
	}
L53:
	;
	if v142 == int32(2) {
		v266 = v61
		goto L8
	} else {
		goto L60
	}
L54:
	;
	if v146 <= int32(-65) {
		goto L53
	} else {
		goto L59
	}
L55:
	;
	if v146 < int32(-112) {
		goto L53
	} else {
		goto L58
	}
L56:
	;
	if base.Ui32((v146+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v283 = int32(2)
	goto L1
L58:
	;
	v283 = int32(2)
	goto L1
L59:
	;
	v283 = int32(2)
	goto L1
L60:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2, 1))))
	if v164&int32(192) != int32(128) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v283 = int32(2)
	goto L1
L62:
	;
	goto L63
L63:
	;
	if v142 == int32(3) {
		v266 = v61
		goto L8
	} else {
		goto L64
	}
L64:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 3, 1))))
	if v172&int32(192) != int32(128) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v283 = int32(2)
	goto L1
L66:
	;
	goto L67
L67:
	;
	if l6-v51 < int32(3) {
		v266 = v61
		goto L8
	} else {
		goto L68
	}
L68:
	;
	v183 = v172 & int32(63)
	v185 = v164 << (uint(int32(6)) % 32)
	v193 = v63 & int32(7)
	if base.Ui32(v17) < base.Ui32(v183|(v185&int32(4032)|(v145<<(uint(int32(12))%32)&int32(258048)|v193<<(uint(int32(18))%32)))) {
		v266 = int32(2)
		goto L8
	} else {
		goto L69
	}
L69:
	;
	v204 = v183 | v185&int32(960) | int32(56320)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v204)
	v206 = int32(4)
	v210 = int32(2)
	v211 = v145 << (uint(v210) % 32)
	v224 = int32(base.Ui32(v164)>>(uint(v206)%32))&int32(3) | (v211&int32(192) | v193<<(uint(int32(8))%32) | v211&int32(60)) + int32(16320) | int32(55296)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v224)
	v229 = v51 + v210
	v236 = v206
	goto L18
L70:
	;
	goto L13
}
func F__ZNKSt3__220__codecvt_utf8_utf16IDsE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v61 int32
	_ = v61
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v143 int32
	_ = v143
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l3-l2 < int32(3) {
		v33 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v179 - l2
L2:
	;
	if base.Ui32(l3) <= base.Ui32(v33) {
		v179 = v33
		goto L10
	} else {
		goto L11
	}
L3:
	;
	if v7&int32(4) == int32(0) {
		v33 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != int32(239) {
		v33 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v23 != int32(187) {
		v33 = l2
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v28 == int32(191) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v31 = int32(3)
	goto L9
L8:
	;
	v31 = int32(0)
	goto L9
L9:
	;
	v33 = l2 + v31
	goto L2
L10:
	;
	goto L1
L11:
	;
	if l4 == int32(0) {
		v179 = v33
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v42 = v33
	v44 = int32(0)
	goto L13
L13:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if base.Ui32(v6) < base.Ui32(v47) {
		v179 = v42
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v179 = v169
	goto L10
L15:
	;
	if int32(0) <= base.I32_extend8_s(v47) {
		v166 = v44
		v169 = v42 + int32(1)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(l3) <= base.Ui32(v169) {
		v179 = v169
		goto L10
	} else {
		goto L51
	}
L17:
	;
	if base.Ui32(v47) < base.Ui32(int32(194)) {
		v179 = v42
		goto L10
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v47) <= base.Ui32(int32(223)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if l3-v42 < int32(2) {
		v179 = v42
		goto L10
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v47) <= base.Ui32(int32(239)) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	if v61&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v6) < base.Ui32(v61&int32(63)|v47<<(uint(int32(6))%32)&int32(1984)) {
		v179 = v42
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v166 = v44
	v169 = v42 + int32(2)
	goto L16
L25:
	;
	if l3-v42 < int32(3) {
		v179 = v42
		goto L10
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(244)) < base.Ui32(v47) {
		v179 = v42
		goto L10
	} else {
		goto L38
	}
L28:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	switch v47 - int32(224) {
	case 0:
		goto L32
	default:
		goto L30
	case 13:
		goto L31
	}
L29:
	;
	if v81&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L36
	}
L30:
	;
	if int32(-65) < v82 {
		v179 = v42
		goto L10
	} else {
		goto L35
	}
L31:
	;
	if v82 < int32(-96) {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	if v82&int32(-32) == int32(-96) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v179 = v42
	goto L10
L34:
	;
	v179 = v42
	goto L10
L35:
	;
	goto L29
L36:
	;
	v97 = int32(63)
	if base.Ui32(v6) < base.Ui32(v81&v97|(v47<<(uint(int32(12))%32)&int32(61440)|v82&v97<<(uint(int32(6))%32))) {
		v179 = v42
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v166 = v44
	v169 = v42 + int32(3)
	goto L16
L38:
	;
	if l3-v42 < int32(4) {
		v179 = v42
		goto L10
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(l4-v44) < base.Ui32(int32(2)) {
		v179 = v42
		goto L10
	} else {
		goto L40
	}
L40:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 1))))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	switch v47 - int32(240) {
	case 0:
		goto L44
	default:
		goto L42
	case 4:
		goto L43
	}
L41:
	;
	if v121&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L48
	}
L42:
	;
	if int32(-65) < v122 {
		v179 = v42
		goto L10
	} else {
		goto L47
	}
L43:
	;
	if v122 < int32(-112) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	if base.Ui32((v122+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v179 = v42
	goto L10
L46:
	;
	v179 = v42
	goto L10
L47:
	;
	goto L41
L48:
	;
	if v120&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L49
	}
L49:
	;
	v143 = int32(63)
	if base.Ui32(v6) < base.Ui32(v120&v143|(v121<<(uint(int32(6))%32)&int32(4032)|(v47<<(uint(int32(18))%32)&int32(1835008)|v122&v143<<(uint(int32(12))%32)))) {
		v179 = v42
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v166 = v44 + int32(1)
	v169 = v42 + int32(4)
	goto L16
L51:
	;
	v172 = v166 + int32(1)
	if base.Ui32(v172) < base.Ui32(l4) {
		v42 = v169
		v44 = v172
		goto L13
	} else {
		goto L52
	}
L52:
	;
	goto L14
}
func F__ZNKSt3__220__move_backward_implINS_17_ClassicAlgPolicyEEclB8ne200100INS_16__deque_iteratorIhPhRhPS5_lLl0EEES8_TnNS_9enable_ifIXsr23__is_segmented_iteratorIT_EE5valueEiE4typeELi0EEENS_4pairISA_T0_EESA_SA_SE_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int64
	_ = v134
	var v143 int32
	_ = v143
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int64
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int64
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v285 int64
	_ = v285
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v15 = int64(32)
	v16 = int64(base.Ui64(v14) >> (uint(v15) % 64))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v19 = int64(base.Ui64(v17) >> (uint(v15) % 64))
	v20 = base.I32_wrap_i64(v17)
	v21 = base.I32_wrap_i64(v14)
	if v20 == v21 {
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		if v16 == v19 {
			v285 = v23
		} else {
			v25 = base.I32_wrap_i64(v19)
			v30 = base.I32_wrap_i64(v23)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
			v33 = v31
			v34 = base.I32_wrap_i64(v16)
			v35 = base.I32_wrap_i64(int64(base.Ui64(v23) >> (uint(int64(32)) % 64)))
			v36 = v30
			for {
				v45 = v34 - v25
				v46 = v35 - v33
				if v45 < v46 {
					v48 = v45
				} else {
					v48 = v46
				}
				v49 = v35 - v48
				v50 = v34 - v48
				if v48 == int32(0) {
				} else {
					if v48 == int32(0) {
					} else {
						base.MemoryCopy(m, v49, v50, v48)
					}
				}
				if v50 == v25 {
					break
				} else {
					v72 = v36 - int32(4)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v33 = v73
					v34 = v50
					v35 = v73 + int32(4096)
					v36 = v72
					continue
				}
				break
			}
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			if v57+int32(4096) == v49 {
				v62 = v36 + int32(4)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
				v64 = v63
				v65 = v62
			} else {
				v64 = v49
				v65 = v36
			}
			v285 = base.I64_extend_i32_u(v65) | base.I64_extend_i32_u(v64)<<(uint(int64(32))%64)
		}
	} else {
		v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v78 = base.I32_wrap_i64(v16)
		if v77 != v78 {
			v83 = base.I32_wrap_i64(v76)
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
			v86 = v84
			v87 = v78
			v88 = base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(32)) % 64)))
			v89 = v83
			for {
				v98 = v87 - v77
				v99 = v88 - v86
				if v98 < v99 {
					v101 = v98
				} else {
					v101 = v99
				}
				v102 = v88 - v101
				v103 = v87 - v101
				if v101 == int32(0) {
				} else {
					if v101 == int32(0) {
					} else {
						base.MemoryCopy(m, v102, v103, v101)
					}
				}
				if v103 == v77 {
					break
				} else {
					v125 = v89 - int32(4)
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
					v86 = v126
					v87 = v103
					v88 = v126 + int32(4096)
					v89 = v125
					continue
				}
				break
			}
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
			if v110+int32(4096) == v102 {
				v115 = v89 + int32(4)
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
				v117 = v116
				v118 = v115
			} else {
				v117 = v102
				v118 = v89
			}
			v134 = base.I64_extend_i32_u(v118) | base.I64_extend_i32_u(v117)<<(uint(int64(32))%64)
		} else {
			v134 = v76
		}
		v143 = v21 - int32(4)
		if v20 != v143 {
			v150 = v134
			v152 = v143
			for {
				v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
				v164 = base.I32_wrap_i64(v150)
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
				v167 = v165
				v168 = v158 + int32(4096)
				v169 = base.I32_wrap_i64(int64(base.Ui64(v150) >> (uint(int64(32)) % 64)))
				v170 = v164
				for {
					v179 = v168 - v158
					v180 = v169 - v167
					if v179 < v180 {
						v182 = v179
					} else {
						v182 = v180
					}
					v183 = v169 - v182
					v184 = v168 - v182
					if v182 == int32(0) {
					} else {
						if v182 == int32(0) {
						} else {
							base.MemoryCopy(m, v183, v184, v182)
						}
					}
					if v184 == v158 {
						break
					} else {
						v209 = v170 - int32(4)
						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
						v167 = v210
						v168 = v184
						v169 = v210 + int32(4096)
						v170 = v209
						continue
					}
					break
				}
				v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
				if v191+int32(4096) == v183 {
					v196 = v170 + int32(4)
					v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
					v198 = v197
					v199 = v196
				} else {
					v198 = v183
					v199 = v170
				}
				v204 = base.I64_extend_i32_u(v199) | base.I64_extend_i32_u(v198)<<(uint(int64(32))%64)
				v206 = v152 - int32(4)
				if v206 != v20 {
					v150 = v204
					v152 = v206
					continue
				} else {
					break
				}
				break
			}
			v218 = v204
			v220 = v206
		} else {
			v218 = v134
			v220 = v143
		}
		v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
		v228 = v226 + int32(4096)
		v229 = base.I32_wrap_i64(v19)
		if v228 == v229 {
			v285 = v218
		} else {
			v234 = base.I32_wrap_i64(v218)
			v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
			v237 = v235
			v238 = v228
			v239 = base.I32_wrap_i64(int64(base.Ui64(v218) >> (uint(int64(32)) % 64)))
			v240 = v234
			for {
				v249 = v238 - v229
				v250 = v239 - v237
				if v249 < v250 {
					v252 = v249
				} else {
					v252 = v250
				}
				v253 = v239 - v252
				v254 = v238 - v252
				if v252 == int32(0) {
				} else {
					if v252 == int32(0) {
					} else {
						base.MemoryCopy(m, v253, v254, v252)
					}
				}
				if v254 == v229 {
					break
				} else {
					v276 = v240 - int32(4)
					v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
					v237 = v277
					v238 = v254
					v239 = v277 + int32(4096)
					v240 = v276
					continue
				}
				break
			}
			v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
			if v261+int32(4096) == v253 {
				v266 = v240 + int32(4)
				v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
				v268 = v267
				v269 = v266
			} else {
				v268 = v253
				v269 = v240
			}
			v285 = base.I64_extend_i32_u(v269) | base.I64_extend_i32_u(v268)<<(uint(int64(32))%64)
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v285
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v14
	return
}
func F__ZNKSt3__220__time_get_c_storageIcE3__rEv(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v2 = m.G0
	v5 = base.AtomicLoad32_8u(m, int32(27464916), int32(0))
	if v5&int32(1) != 0 {
		return int32(27464904)
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27464916))
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				return int32(27464904)
			} else {
				v17 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, int32(27464904), int32(8541486))
				v18 = m.ExcPending
				if v18 != 0 {
					v19 = int32(m.ExcTag)
					v20 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v2
					F___cxa_guard_abort(m, int32(27464916))
					v25 = m.ExcPending
					if v25 != 0 {
					} else {
						{
							m.ExcTag = uint32(v19)
							m.ExcVals[0] = uint64(v20)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					F___cxa_atexit(m, int32(6982))
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						F___cxa_guard_release(m, int32(27464916))
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return int32(27464904)
						}
					}
				}
			}
		}
	}
}
func F__ZNKSt3__223__future_error_category4nameEv(m *base.Module, l0 int32) int32 {
	return int32(8627335)
}
func F__ZNKSt3__25ctypeIcE10do_tolowerEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	if int32(0) <= l1 {
		v6 = m.G0
		v9 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
		if v9&int32(1) != 0 {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
			if base.Ui32(l1-int32(65)) < base.Ui32(int32(26)) {
				v44 = l1 + int32(32)
			} else {
				v44 = l1
			}
			v47 = v44
			return base.I32_extend8_s(v47)
		} else {
			v13 = F___cxa_guard_acquire(m, int32(27464524))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
					if base.Ui32(l1-int32(65)) < base.Ui32(int32(26)) {
						v44 = l1 + int32(32)
					} else {
						v44 = l1
					}
					v47 = v44
					return base.I32_extend8_s(v47)
				} else {
					v20 = F___newlocale(m, int32(8796641))
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						v22 = int32(m.ExcTag)
						v23 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						F___cxa_guard_abort(m, int32(27464524))
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
						} else {
							{
								m.ExcTag = uint32(v22)
								m.ExcVals[0] = uint64(v23)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v20
						F___cxa_guard_release(m, int32(27464524))
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
							if base.Ui32(l1-int32(65)) < base.Ui32(int32(26)) {
								v44 = l1 + int32(32)
							} else {
								v44 = l1
							}
							v47 = v44
							return base.I32_extend8_s(v47)
						}
					}
				}
			}
		}
	} else {
		v47 = l1
		return base.I32_extend8_s(v47)
	}
}
func F__ZNKSt3__25ctypeIcE10do_toupperEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	if int32(0) <= l1 {
		v6 = m.G0
		v9 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
		if v9&int32(1) != 0 {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
			if base.Ui32(l1-int32(97)) < base.Ui32(int32(26)) {
				v44 = l1 - int32(32)
			} else {
				v44 = l1
			}
			v47 = v44
			return base.I32_extend8_s(v47)
		} else {
			v13 = F___cxa_guard_acquire(m, int32(27464524))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
					if base.Ui32(l1-int32(97)) < base.Ui32(int32(26)) {
						v44 = l1 - int32(32)
					} else {
						v44 = l1
					}
					v47 = v44
					return base.I32_extend8_s(v47)
				} else {
					v20 = F___newlocale(m, int32(8796641))
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						v22 = int32(m.ExcTag)
						v23 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						F___cxa_guard_abort(m, int32(27464524))
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
						} else {
							{
								m.ExcTag = uint32(v22)
								m.ExcVals[0] = uint64(v23)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v20
						F___cxa_guard_release(m, int32(27464524))
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
							if base.Ui32(l1-int32(97)) < base.Ui32(int32(26)) {
								v44 = l1 - int32(32)
							} else {
								v44 = l1
							}
							v47 = v44
							return base.I32_extend8_s(v47)
						}
					}
				}
			}
		}
	} else {
		v47 = l1
		return base.I32_extend8_s(v47)
	}
}
func F__ZNKSt3__25ctypeIcE9do_narrowEcc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	if l1 < int32(0) {
		v6 = l2
	} else {
		v6 = l1
	}
	return v6
}
func F__ZNKSt3__25ctypeIwE9do_narrowEwc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	if base.Ui32(l1) < base.Ui32(int32(128)) {
		v6 = l1
	} else {
		v6 = l2
	}
	return base.I32_extend8_s(v6)
}
func F__ZNKSt3__27codecvtIDsc11__mbstate_tE9do_lengthERS1_PKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v61 int32
	_ = v61
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v143 int32
	_ = v143
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	v6 = int32(1114111)
	if l3-l2 < int32(3) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v179 - l2
L2:
	;
	if base.Ui32(l3) <= base.Ui32(l2) {
		v179 = l2
		goto L10
	} else {
		goto L11
	}
L3:
	;
	goto L2
L10:
	;
	goto L1
L11:
	;
	if l4 == int32(0) {
		v179 = l2
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v42 = l2
	v44 = int32(0)
	goto L13
L13:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if base.Ui32(v6) < base.Ui32(v47) {
		v179 = v42
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v179 = v169
	goto L10
L15:
	;
	if int32(0) <= base.I32_extend8_s(v47) {
		v166 = v44
		v169 = v42 + int32(1)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(l3) <= base.Ui32(v169) {
		v179 = v169
		goto L10
	} else {
		goto L51
	}
L17:
	;
	if base.Ui32(v47) < base.Ui32(int32(194)) {
		v179 = v42
		goto L10
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v47) <= base.Ui32(int32(223)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if l3-v42 < int32(2) {
		v179 = v42
		goto L10
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v47) <= base.Ui32(int32(239)) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	if v61&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v6) < base.Ui32(v61&int32(63)|v47<<(uint(int32(6))%32)&int32(1984)) {
		v179 = v42
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v166 = v44
	v169 = v42 + int32(2)
	goto L16
L25:
	;
	if l3-v42 < int32(3) {
		v179 = v42
		goto L10
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(244)) < base.Ui32(v47) {
		v179 = v42
		goto L10
	} else {
		goto L38
	}
L28:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	switch v47 - int32(224) {
	case 0:
		goto L32
	default:
		goto L30
	case 13:
		goto L31
	}
L29:
	;
	if v81&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L36
	}
L30:
	;
	if int32(-65) < v82 {
		v179 = v42
		goto L10
	} else {
		goto L35
	}
L31:
	;
	if v82 < int32(-96) {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	if v82&int32(-32) == int32(-96) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v179 = v42
	goto L10
L34:
	;
	v179 = v42
	goto L10
L35:
	;
	goto L29
L36:
	;
	v97 = int32(63)
	if base.Ui32(v6) < base.Ui32(v81&v97|(v47<<(uint(int32(12))%32)&int32(61440)|v82&v97<<(uint(int32(6))%32))) {
		v179 = v42
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v166 = v44
	v169 = v42 + int32(3)
	goto L16
L38:
	;
	if l3-v42 < int32(4) {
		v179 = v42
		goto L10
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(l4-v44) < base.Ui32(int32(2)) {
		v179 = v42
		goto L10
	} else {
		goto L40
	}
L40:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 1))))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	switch v47 - int32(240) {
	case 0:
		goto L44
	default:
		goto L42
	case 4:
		goto L43
	}
L41:
	;
	if v121&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L48
	}
L42:
	;
	if int32(-65) < v122 {
		v179 = v42
		goto L10
	} else {
		goto L47
	}
L43:
	;
	if v122 < int32(-112) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	if base.Ui32((v122+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v179 = v42
	goto L10
L46:
	;
	v179 = v42
	goto L10
L47:
	;
	goto L41
L48:
	;
	if v120&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L49
	}
L49:
	;
	v143 = int32(63)
	if base.Ui32(v6) < base.Ui32(v120&v143|(v121<<(uint(int32(6))%32)&int32(4032)|(v47<<(uint(int32(18))%32)&int32(1835008)|v122&v143<<(uint(int32(12))%32)))) {
		v179 = v42
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v166 = v44 + int32(1)
	v169 = v42 + int32(4)
	goto L16
L51:
	;
	v172 = v166 + int32(1)
	if base.Ui32(v172) < base.Ui32(l4) {
		v42 = v169
		v44 = v172
		goto L13
	} else {
		goto L52
	}
L52:
	;
	goto L14
}
func F__ZNKSt3__27codecvtIwc11__mbstate_tE11do_encodingEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v211 int32
	_ = v211
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v9 != 0 {
		if v9 == int32(-1) {
			v17 = int32(18772168)
		} else {
			v17 = v9
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v17
	} else {
	}
	v19 = int32(-1)
	if v12 != 0 {
		v21 = v12
	} else {
		v21 = v19
	}
	if v21 == int32(18772168) {
		v24 = v19
	} else {
		v24 = v21
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v24
	if v24 != 0 {
		v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
		if v24 != 0 {
			if v24 == int32(-1) {
				v146 = int32(18772168)
			} else {
				v146 = v24
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v146
		} else {
		}
	} else {
	}
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v159 == int32(0) {
		v211 = int32(1)
	} else {
		v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
		if v159 != 0 {
			if v159 == int32(-1) {
				v169 = int32(18772168)
			} else {
				v169 = v159
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v169
		} else {
		}
		v171 = int32(-1)
		if v164 != 0 {
			v173 = v164
		} else {
			v173 = v171
		}
		if v173 == int32(18772168) {
			v176 = v171
		} else {
			v176 = v173
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v176
		v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772168, 0, 4)))
		if v181 != 0 {
			v182 = int32(4)
		} else {
			v182 = int32(1)
		}
		if v176 != 0 {
			v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
			if v176 != 0 {
				if v176 == int32(-1) {
					v196 = int32(18772168)
				} else {
					v196 = v176
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v196
			} else {
			}
		} else {
		}
		v211 = base.B2i32(v182 == int32(1))
	}
	m.G0 = v7 + int32(16)
	return v211
}
func F__ZNKSt3__27collateIcE12do_transformEPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	v7 = l3 - l2
	if base.Ui32(v7) < base.Ui32(int32(2147483640)) {
		if base.Ui32(v7) <= base.Ui32(int32(10)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v7)
			v24 = l0
			if l2 == l3 {
			} else {
				if v7 == int32(0) {
				} else {
					base.MemoryCopy(m, v24, l2, v7)
				}
			}
			v32 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v7)), 0, 1))) = uint8(v32)
			return
		} else {
			v14 = v7 | int32(7)
			v17 = F__Znwm(m, v14+int32(1))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v14 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v7
				v24 = v17
				if l2 == l3 {
				} else {
					if v7 == int32(0) {
					} else {
						base.MemoryCopy(m, v24, l2, v7)
					}
				}
				v32 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v7)), 0, 1))) = uint8(v32)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNKSt3__27collateIcE7do_hashEPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	if l1 == l2 {
		return int32(0)
	} else {
		v9 = l2 - l1
		v11 = v9 & int32(3)
		if base.Ui32(int32(-4)) < base.Ui32(l1-l2) {
			v72 = l1
			v73 = int32(0)
		} else {
			v19 = v9 & int32(-4)
			v20 = l1
			v21 = int32(0)
			for {
				v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(3))), 0, 1))))
				v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(2))), 0, 1))))
				v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(1))), 0, 1))))
				v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
				v34 = int32(4)
				v36 = v33 + v21<<(uint(v34)%32)
				v37 = int32(24)
				v39 = int32(240)
				v44 = v32 + (int32(base.Ui32(v36)>>(uint(v37)%32))&v39^v36)<<(uint(v34)%32)
				v52 = v29 + (int32(base.Ui32(v44)>>(uint(v37)%32))&v39^v44)<<(uint(v34)%32)
				v60 = v26 + (int32(base.Ui32(v52)>>(uint(v37)%32))&v39^v52)<<(uint(v34)%32)
				v62 = v60 & int32(-268435456)
				v66 = int32(base.Ui32(v62)>>(uint(v37)%32)) | v62 ^ v60
				v68 = v20 + v34
				v70 = v19 - v34
				if v70 != 0 {
					v19 = v70
					v20 = v68
					v21 = v66
					continue
				} else {
					break
				}
				break
			}
			v72 = v68
			v73 = v66
		}
		if v11 != 0 {
			v77 = v72
			v78 = v73
			v79 = v11
			for {
				v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
				v84 = v81 + v78<<(uint(int32(4))%32)
				v86 = v84 & int32(-268435456)
				v90 = int32(base.Ui32(v86)>>(uint(int32(24))%32)) | v86 ^ v84
				v91 = int32(1)
				v94 = v79 - v91
				if v94 != 0 {
					v77 = v77 + v91
					v78 = v90
					v79 = v94
					continue
				} else {
					break
				}
				break
			}
			v97 = v90
		} else {
			v97 = v73
		}
		return v97
	}
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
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
	var v91 int32
	_ = v91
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
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v457 int32
	_ = v457
	var v464 int32
	_ = v464
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v533 int32
	_ = v533
	var v534 int64
	_ = v534
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v552 int64
	_ = v552
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int64
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v598 int64
	_ = v598
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v615 int64
	_ = v615
	v13 = m.G0
	v15 = v13 - int32(320)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v19 = v17 & int32(74)
	switch v19 {
	case 0:
		goto L4
	case 1, 2, 3, 4, 5, 6, 7:
		goto L2
	case 8:
		goto L5
	default:
		goto L3
	}
L1:
	;
	v29 = F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m, l0, l3, v15+int32(208))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v26 = int32(10)
	goto L1
L3:
	;
	if v19 == int32(64) {
		v26 = int32(8)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v26 = int32(0)
	goto L1
L5:
	;
	v26 = int32(16)
	goto L1
L6:
	;
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m, v15+int32(196), l3, v15+int32(316))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(192))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 8))) = int64(0)
	goto L14
L10:
	;
	v583 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v583 < int32(0) {
		goto L192
	} else {
		goto L193
	}
L11:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v578 | int32(2)
	goto L10
L12:
	;
	if base.B2i32(v573 == int32(-1))^v510 != 0 {
		goto L10
	} else {
		goto L191
	}
L13:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	v573 = v572
	goto L12
L14:
	;
	v49 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), int32(10), int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v533 = int32(m.ExcTag)
	v534 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v537 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v537 < int32(0) {
		goto L177
	} else {
		goto L178
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v54 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v57 = v51
	goto L20
L19:
	;
	v57 = v15 + int32(184)
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v15 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	v65 = l1
	v66 = l2
	v67 = v57
	goto L21
L21:
	;
	if v65 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	v320 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v320 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L23:
	;
	if v66 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L24:
	;
	v93 = int32(1)
	v94 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if v81 == v82 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v91 = base.B2i32(v89 == int32(-1))
	if v89 == int32(-1) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L16
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v89 = v88
	goto L27
L31:
	;
	v89 = v86
	goto L27
L32:
	;
	v92 = int32(0)
	goto L34
L33:
	;
	v92 = v65
	goto L34
L34:
	;
	v93 = v91
	v94 = v92
	goto L23
L35:
	;
	goto L22
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v118 < int32(0) {
		goto L50
	} else {
		goto L51
	}
L37:
	;
	v97 = int32(0)
	if v93 == v97 {
		v114 = v97
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	if v101 == v102 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v314 = v97
	v315 = v67
	goto L35
L41:
	;
	v111 = base.B2i32(v109 == int32(-1))
	if v109 == int32(-1) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 36, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v66)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L16
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v109 = v108
	goto L41
L45:
	;
	v109 = v106
	goto L41
L46:
	;
	v112 = int32(0)
	goto L48
L47:
	;
	v112 = v66
	goto L48
L48:
	;
	if v93 == v111 {
		v314 = v112
		v315 = v67
		goto L35
	} else {
		goto L49
	}
L49:
	;
	v114 = v112
	goto L36
L50:
	;
	v121 = v117
	goto L52
L51:
	;
	v121 = v118
	goto L52
L52:
	;
	if v116 == v67+v121 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if int32(0) < v121 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v188 = v67
	goto L55
L55:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v191 == v192 {
		goto L84
	} else {
		goto L85
	}
L56:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v151 = v147&int32(2147483647) - int32(1)
	v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	v155 = base.B2i32(v153 < int32(0))
	if v153 < int32(0) {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	v129 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), v121, int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L16
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v132 = v121 << (uint(int32(1)) % 32)
	if v118 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L56
L61:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v132)), 0, 1))) = uint8(v144)
	goto L56
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4))) = v132
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v142 = v136
	goto L61
L63:
	;
	goto L64
L64:
	;
	v138 = v132 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))) = uint8(v138)
	v142 = v15 + int32(184)
	goto L61
L65:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v181 < int32(0) {
		goto L80
	} else {
		goto L81
	}
L66:
	;
	v156 = v151
	goto L68
L67:
	;
	v156 = int32(10)
	goto L68
L68:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
	if v153 < int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v158 = v157
	goto L71
L70:
	;
	v158 = v153
	goto L71
L71:
	;
	if base.Ui32(v158) < base.Ui32(v156) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v164 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), v156-v158, int32(0))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L16
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	if v153 < int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L65
L76:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v156)), 0, 1))) = uint8(v176)
	goto L65
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4))) = v151
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v174 = v169
	goto L76
L78:
	;
	goto L79
L79:
	;
	v170 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))) = uint8(v170)
	v174 = v15 + int32(184)
	goto L76
L80:
	;
	v184 = v178
	goto L82
L81:
	;
	v184 = v15 + int32(184)
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v184 + v121
	v188 = v184
	goto L55
L83:
	;
	v201 = v15 + int32(180)
	v203 = v15 + int32(8)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 316, 4)))
	v206 = v15 + int32(196)
	v210 = v15 + int32(12)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v212 != v188 {
		goto L90
	} else {
		goto L91
	}
L84:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 36, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L16
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v199 = v198
	goto L83
L87:
	;
	v199 = v196
	goto L83
L88:
	;
	if v302 != 0 {
		v314 = v114
		v315 = v188
		goto L35
	} else {
		goto L116
	}
L89:
	;
	v296 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v296
	v302 = v296
	goto L88
L90:
	;
	if v199 != v204 {
		goto L97
	} else {
		goto L98
	}
L91:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 96, 4)))
	if v214 == v199 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v220 = int32(43)
	goto L94
L93:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 4)))
	if v199 != v217 {
		goto L90
	} else {
		goto L95
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v212 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v220)
	goto L89
L95:
	;
	v220 = int32(45)
	goto L94
L96:
	;
	v302 = v292
	goto L88
L97:
	;
	v244 = int32(-1)
	v246 = F_wmemchr(m, v29, v199, int32(26))
	mBase = m.M
	if v246 != 0 {
		goto L104
	} else {
		goto L105
	}
L98:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v227 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))))
	if v227 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v230 = v226
	goto L101
L100:
	;
	v230 = v227
	goto L101
L101:
	;
	if v230 == int32(0) {
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	if int32(159) < v234-(v15+int32(16)) {
		v292 = int32(0)
		goto L96
	} else {
		goto L103
	}
L103:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v234 + int32(4)
	goto L89
L104:
	;
	v249 = v246
	goto L106
L105:
	;
	v249 = v29 + int32(104)
	goto L106
L106:
	;
	v252 = (v249 - v29) >> (uint(int32(2)) % 32)
	if int32(23) < v252 {
		v292 = v244
		goto L96
	} else {
		goto L107
	}
L107:
	;
	switch v26 - int32(8) {
	case 0, 2:
		goto L109
	default:
		goto L108
	case 8:
		goto L110
	}
L108:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v279 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v278 + v279
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(16501840))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v284)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v286 + v279
	v292 = int32(0)
	goto L96
L109:
	;
	if v26 <= v252 {
		v292 = v244
		goto L96
	} else {
		goto L115
	}
L110:
	;
	if v252 < int32(22) {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v259 == v188 {
		v292 = v244
		goto L96
	} else {
		goto L112
	}
L112:
	;
	if int32(2) < v259-v188 {
		v292 = v244
		goto L96
	} else {
		goto L113
	}
L113:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259-int32(1))), 0, 1))))
	if v266 != int32(48) {
		v292 = v244
		goto L96
	} else {
		goto L114
	}
L114:
	;
	v269 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v259 + int32(1)
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16501840, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v274)
	v302 = v269
	goto L88
L115:
	;
	goto L108
L116:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v303 == v304 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 40, 4)))
	v308 = m.T0[v307].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L16
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4))) = v303 + int32(4)
	v65 = v94
	v66 = v114
	v67 = v188
	goto L21
L120:
	;
	v65 = v94
	v66 = v114
	v67 = v188
	goto L21
L121:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
	v339 = F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji(m, v315, v338, l4, v26)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L16
	} else {
		goto L127
	}
L122:
	;
	v323 = v319
	goto L124
L123:
	;
	v323 = v320
	goto L124
L124:
	;
	if v323 == int32(0) {
		goto L121
	} else {
		goto L125
	}
L125:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if int32(159) < v326-(v15+int32(16)) {
		goto L121
	} else {
		goto L126
	}
L126:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v326 + int32(4)
	goto L121
L127:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v339
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v343-(v15+int32(16)) < int32(5) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	if v94 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L129:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	v350 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v350 < int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v353 = v349
	goto L132
L131:
	;
	v353 = v350
	goto L132
L132:
	;
	if v353 == int32(0) {
		goto L128
	} else {
		goto L133
	}
L133:
	;
	v357 = v343 - int32(4)
	if v15+int32(16) == v343 {
		v388 = v350
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	v405 = base.B2i32(base.I32_extend8_s(v388) < int32(0))
	if base.I32_extend8_s(v388) < int32(0) {
		goto L140
	} else {
		goto L141
	}
L135:
	;
	if base.Ui32(v357) <= base.Ui32(v15+int32(16)) {
		v388 = v350
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v366 = v357
	v369 = v15 + int32(16)
	goto L137
L137:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v378
	v382 = int32(4)
	v383 = v369 + v382
	v385 = v366 - v382
	if base.Ui32(v383) < base.Ui32(v385) {
		v366 = v385
		v369 = v383
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	v388 = v387
	goto L134
L139:
	;
	goto L138
L140:
	;
	v406 = v400
	goto L142
L141:
	;
	v406 = v15 + int32(196)
	goto L142
L142:
	;
	if base.Ui32(v15+int32(16)) < base.Ui32(v357) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L128
L144:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	if base.I32_extend8_s(v388) < int32(0) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v448 = v406
	goto L146
L146:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v457-int32(1))&int32(255)) {
		goto L128
	} else {
		goto L157
	}
L147:
	;
	v413 = v410
	goto L149
L148:
	;
	v413 = v388 & int32(255)
	goto L149
L149:
	;
	v417 = v15 + int32(16)
	v420 = v406
	goto L150
L150:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 1))))
	if base.Ui32((v429-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v448 = v441
	goto L146
L152:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if v436 != v429 {
		goto L143
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v441 = v420 + base.B2i32(int32(1) < v406+v413-v420)
	v443 = v417 + int32(4)
	if base.Ui32(v443) < base.Ui32(v357) {
		v417 = v443
		v420 = v441
		goto L150
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	goto L151
L157:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if base.Ui32(v464-int32(1)) < base.Ui32(v457) {
		goto L128
	} else {
		goto L158
	}
L158:
	;
	goto L143
L159:
	;
	if v314 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L160:
	;
	v510 = int32(1)
	v511 = int32(0)
	goto L159
L161:
	;
	goto L162
L162:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v498 == v499 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v508 = base.B2i32(v506 == int32(-1))
	if v506 == int32(-1) {
		goto L168
	} else {
		goto L169
	}
L164:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 36, 4)))
	v503 = m.T0[v502].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L16
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v506 = v505
	goto L163
L167:
	;
	v506 = v503
	goto L163
L168:
	;
	v509 = int32(0)
	goto L170
L169:
	;
	v509 = v94
	goto L170
L170:
	;
	v510 = v508
	v511 = v509
	goto L159
L171:
	;
	if v510 != 0 {
		goto L11
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 16, 4)))
	if v514 != v515 {
		goto L13
	} else {
		goto L175
	}
L174:
	;
	goto L10
L175:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 36, 4)))
	v519 = m.T0[v518].(func(*base.Module, int32) int32)(m, v314)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L16
	} else {
		goto L176
	}
L176:
	;
	v573 = v519
	goto L12
L177:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	if v541 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	goto L179
L179:
	;
	v554 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v554 < int32(0) {
		goto L184
	} else {
		goto L185
	}
L180:
	;
	goto L179
L181:
	;
	F_dlfree(m, v541)
	mBase = m.M
	goto L180
L182:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v545 == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v549 = F_malloc_usable_size(m, v541)
	mBase = m.M
	v552 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v549))
	goto L181
L184:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	if v558 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	goto L186
L186:
	;
	{
		m.ExcTag = uint32(v533)
		m.ExcVals[0] = uint64(v534)
		m.ExcPending = 1
	}
	goto L7
L187:
	;
	goto L186
L188:
	;
	F_dlfree(m, v558)
	mBase = m.M
	goto L187
L189:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v562 == int32(0) {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v566 = F_malloc_usable_size(m, v558)
	mBase = m.M
	v569 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v566))
	goto L188
L191:
	;
	goto L11
L192:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	if v587 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L193:
	;
	goto L194
L194:
	;
	v600 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v600 < int32(0) {
		goto L199
	} else {
		goto L200
	}
L195:
	;
	goto L194
L196:
	;
	F_dlfree(m, v587)
	mBase = m.M
	goto L195
L197:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v591 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v595 = F_malloc_usable_size(m, v587)
	mBase = m.M
	v598 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v595))
	goto L196
L199:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	if v604 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L200:
	;
	goto L201
L201:
	;
	m.G0 = v15 + int32(320)
	return v511
L202:
	;
	goto L201
L203:
	;
	F_dlfree(m, v604)
	mBase = m.M
	goto L202
L204:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v608 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v612 = F_malloc_usable_size(m, v604)
	mBase = m.M
	v615 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v612))
	goto L203
}
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8))) = int64(37)
	v19 = v10 + int32(-8) | int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v20&int32(2048) == int32(0) {
		v37 = v19
	} else {
		v26 = v20 & int32(74)
		if v26 == int32(8) {
			v37 = v19
		} else {
			if v26 == int32(64) {
				v37 = v19
			} else {
				v31 = int32(43)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 57, 1))) = uint8(v31)
				v37 = v10 + int32(-8) | int32(2)
			}
		}
	}
	if v20&int32(512) != 0 {
		v41 = int32(35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v41)
		v45 = v37 + int32(1)
	} else {
		v45 = v37
	}
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v46 != 0 {
		v54 = l5 + int32(1)
		v55 = v45
		v56 = v46
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v56)
			v59 = int32(1)
			v60 = v55 + v59
			v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
			if v61 != 0 {
				v54 = v54 + v59
				v55 = v60
				v56 = v61
				continue
			} else {
				break
			}
			break
		}
		v70 = v60
	} else {
		v70 = v45
	}
	v75 = v20 & int32(74)
	if v75 == int32(64) {
		v86 = int32(111)
	} else {
		if v20&int32(16384) != 0 {
			v82 = int32(88)
		} else {
			v82 = int32(120)
		}
		if v75 == int32(8) {
			v86 = v82
		} else {
			v86 = int32(100)
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v86)
	v90 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v90&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
		v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v10+int32(-21), int32(13), v122, v10+int32(-8), v12)
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
			return int32(0)
		} else {
			v129 = v125 + (v10 + int32(-21))
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v130&int32(176) - int32(16) {
			case 0:
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 43, 1))))
				switch v135 - int32(43) {
				case 0, 2:
					v154 = v10 + int32(-20)
				default:
					if v125 < int32(2) {
						v154 = v10 + int32(-21)
					} else {
						if v135 != int32(48) {
							v154 = v10 + int32(-21)
						} else {
							v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))))
							if v144|int32(32) != int32(120) {
								v154 = v10 + int32(-21)
							} else {
								v154 = v10 + int32(-19)
							}
						}
					}
				}
			default:
				v154 = v10 + int32(-21)
			case 16:
				v154 = v129
			}
			v159 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(-60), l2+int32(28))
			mBase = m.M
			F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v10+int32(-21), v154, v129, v10+int32(-48), v10+int32(-52), v10+int32(-56), v10+int32(-60))
			mBase = m.M
			v171 = m.ExcPending
			if v171 != 0 {
				v172 = int32(m.ExcTag)
				v173 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v178 = F__ZNSt3__26localeD1Ev(m, v10+int32(-60))
				mBase = m.M
				v179 = m.ExcPending
				if v179 != 0 {
				} else {
					{
						m.ExcTag = uint32(v172)
						m.ExcVals[0] = uint64(v173)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v183 = F__ZNSt3__26localeD1Ev(m, v10+int32(-60))
				mBase = m.M
				v184 = m.ExcPending
				if v184 != 0 {
					return int32(0)
				} else {
					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
					v189 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v10+int32(-48), v187, v188, l2, l3)
					mBase = m.M
					v190 = m.ExcPending
					if v190 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 - int32(-64)
						return v189
					}
				}
			}
		}
	} else {
		v94 = F___cxa_guard_acquire(m, int32(27464524))
		mBase = m.M
		v97 = m.ExcPending
		if v97 != 0 {
			return int32(0)
		} else {
			if v94 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
				v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v10+int32(-21), int32(13), v122, v10+int32(-8), v12)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return int32(0)
				} else {
					v129 = v125 + (v10 + int32(-21))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v130&int32(176) - int32(16) {
					case 0:
						v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 43, 1))))
						switch v135 - int32(43) {
						case 0, 2:
							v154 = v10 + int32(-20)
						default:
							if v125 < int32(2) {
								v154 = v10 + int32(-21)
							} else {
								if v135 != int32(48) {
									v154 = v10 + int32(-21)
								} else {
									v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))))
									if v144|int32(32) != int32(120) {
										v154 = v10 + int32(-21)
									} else {
										v154 = v10 + int32(-19)
									}
								}
							}
						}
					default:
						v154 = v10 + int32(-21)
					case 16:
						v154 = v129
					}
					v159 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(-60), l2+int32(28))
					mBase = m.M
					F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v10+int32(-21), v154, v129, v10+int32(-48), v10+int32(-52), v10+int32(-56), v10+int32(-60))
					mBase = m.M
					v171 = m.ExcPending
					if v171 != 0 {
						v172 = int32(m.ExcTag)
						v173 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v178 = F__ZNSt3__26localeD1Ev(m, v10+int32(-60))
						mBase = m.M
						v179 = m.ExcPending
						if v179 != 0 {
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v183 = F__ZNSt3__26localeD1Ev(m, v10+int32(-60))
						mBase = m.M
						v184 = m.ExcPending
						if v184 != 0 {
							return int32(0)
						} else {
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							v189 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v10+int32(-48), v187, v188, l2, l3)
							mBase = m.M
							v190 = m.ExcPending
							if v190 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 - int32(-64)
								return v189
							}
						}
					}
				}
			} else {
				v101 = F___newlocale(m, int32(8796641))
				mBase = m.M
				v102 = m.ExcPending
				if v102 != 0 {
					v103 = int32(m.ExcTag)
					v104 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F___cxa_guard_abort(m, int32(27464524))
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
					} else {
						{
							m.ExcTag = uint32(v103)
							m.ExcVals[0] = uint64(v104)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v101
					F___cxa_guard_release(m, int32(27464524))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
						v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v10+int32(-21), int32(13), v122, v10+int32(-8), v12)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							v129 = v125 + (v10 + int32(-21))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v130&int32(176) - int32(16) {
							case 0:
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 43, 1))))
								switch v135 - int32(43) {
								case 0, 2:
									v154 = v10 + int32(-20)
								default:
									if v125 < int32(2) {
										v154 = v10 + int32(-21)
									} else {
										if v135 != int32(48) {
											v154 = v10 + int32(-21)
										} else {
											v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))))
											if v144|int32(32) != int32(120) {
												v154 = v10 + int32(-21)
											} else {
												v154 = v10 + int32(-19)
											}
										}
									}
								}
							default:
								v154 = v10 + int32(-21)
							case 16:
								v154 = v129
							}
							v159 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(-60), l2+int32(28))
							mBase = m.M
							F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v10+int32(-21), v154, v129, v10+int32(-48), v10+int32(-52), v10+int32(-56), v10+int32(-60))
							mBase = m.M
							v171 = m.ExcPending
							if v171 != 0 {
								v172 = int32(m.ExcTag)
								v173 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v178 = F__ZNSt3__26localeD1Ev(m, v10+int32(-60))
								mBase = m.M
								v179 = m.ExcPending
								if v179 != 0 {
								} else {
									{
										m.ExcTag = uint32(v172)
										m.ExcVals[0] = uint64(v173)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v183 = F__ZNSt3__26localeD1Ev(m, v10+int32(-60))
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
									v189 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v10+int32(-48), v187, v188, l2, l3)
									mBase = m.M
									v190 = m.ExcPending
									if v190 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 - int32(-64)
										return v189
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
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v322 int32
	_ = v322
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int64
	_ = v371
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v384 int64
	_ = v384
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v407 int64
	_ = v407
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v422 int64
	_ = v422
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int64
	_ = v434
	v13 = m.G0
	v15 = v13 - int32(224)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 8))) = int64(37)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v19&int32(2048) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 217, 1))) = uint8(v22)
	v32 = v15 + int32(216) | int32(2)
	goto L3
L2:
	;
	v32 = v15 + int32(216) | int32(1)
	goto L3
L3:
	;
	if v19&int32(1024) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = int32(35)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v35)
	v39 = v32 + int32(1)
	goto L6
L5:
	;
	v39 = v32
	goto L6
L6:
	;
	v40 = int32(260)
	v41 = v19 & v40
	if v41 != v40 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v44 = int32(10798)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v44)
	v48 = v39 + int32(2)
	goto L9
L8:
	;
	v48 = v39
	goto L9
L9:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	if v49 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v52 = v49
	v58 = l6 + int32(1)
	v60 = v48
	goto L13
L11:
	;
	v78 = v48
	goto L12
L12:
	;
	v83 = v19 & int32(16384)
	goto L17
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v52)
	v65 = int32(1)
	v66 = v60 + v65
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v67 != 0 {
		v52 = v67
		v58 = v58 + v65
		v60 = v66
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v78 = v66
	goto L12
L15:
	;
	goto L14
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	if v41 != int32(256) {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	if v336 != 0 {
		goto L152
	} else {
		goto L153
	}
L19:
	;
	v393 = int32(m.ExcTag)
	v394 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v388 != 0 {
		goto L144
	} else {
		goto L145
	}
L20:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4)))
	v298 = v297 + v294
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	switch v299&int32(176) - int32(16) {
	case 0:
		goto L107
	default:
		goto L106
	case 16:
		v322 = v298
		goto L105
	}
L21:
	;
	if v288 == int32(-1) {
		goto L101
	} else {
		goto L102
	}
L22:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(80))), 0, 8))) = l4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(88))), 0, 8))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v219
	goto L85
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v116
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L84
	}
L24:
	;
	if v83 != 0 {
		goto L52
	} else {
		goto L53
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v15 + int32(176)
	v104 = int32(0)
	v107 = base.AtomicLoad32_8u(m, int32(27464524), v104)
	if v107&int32(1) != 0 {
		goto L22
	} else {
		goto L41
	}
L26:
	;
	if v41 == int32(260) {
		goto L24
	} else {
		goto L37
	}
L27:
	;
	if v41 != int32(4) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if v83 != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if v83 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v90 = int32(70)
	goto L33
L32:
	;
	v90 = int32(102)
	goto L33
L33:
	;
	v99 = v90
	goto L25
L34:
	;
	v93 = int32(69)
	goto L36
L35:
	;
	v93 = int32(101)
	goto L36
L36:
	;
	v99 = v93
	goto L25
L37:
	;
	if v83 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v98 = int32(71)
	goto L40
L39:
	;
	v98 = int32(103)
	goto L40
L40:
	;
	v99 = v98
	goto L25
L41:
	;
	v111 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L42
	}
L42:
	;
	if v111 == int32(0) {
		goto L22
	} else {
		goto L43
	}
L43:
	;
	goto L44
L44:
	;
	v116 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v118 = int32(m.ExcTag)
	v119 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L48
	}
L47:
	;
	goto L23
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v118)
		m.ExcVals[0] = uint64(v119)
		m.ExcPending = 1
	}
	goto L51
L51:
	;
	v388 = v104
	goto L19
L52:
	;
	v128 = int32(65)
	goto L54
L53:
	;
	v128 = int32(97)
	goto L54
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v15 + int32(176)
	v133 = int32(0)
	v136 = base.AtomicLoad32_8u(m, int32(27464524), v133)
	if v136&int32(1) != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = l4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = l5
	goto L68
L56:
	;
	v140 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L57
	}
L57:
	;
	if v140 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L59
L59:
	;
	v145 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v145
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L67
	}
L61:
	;
	v147 = int32(m.ExcTag)
	v148 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	goto L64
L64:
	;
	{
		m.ExcTag = uint32(v147)
		m.ExcVals[0] = uint64(v148)
		m.ExcPending = 1
	}
	goto L66
L66:
	;
	v388 = v133
	goto L19
L67:
	;
	goto L55
L68:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	v172 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v15+int32(176), int32(30), v167, v15+int32(216), v15+int32(16))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v172 <= int32(29) {
		v294 = v172
		v295 = v133
		goto L20
	} else {
		goto L72
	}
L70:
	;
	v388 = v133
	goto L19
L71:
	;
	goto L69
L72:
	;
	v178 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v178&int32(1) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = l5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = l4
	v211 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v15+int32(172), v204, v15+int32(216), v15)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L83
	}
L74:
	;
	v182 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L75
	}
L75:
	;
	if v182 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L77
L77:
	;
	v187 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v187
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L82
	}
L79:
	;
	v189 = int32(m.ExcTag)
	v190 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	{
		m.ExcTag = uint32(v189)
		m.ExcVals[0] = uint64(v190)
		m.ExcPending = 1
	}
	v388 = v133
	goto L19
L82:
	;
	goto L73
L83:
	;
	v286 = v133
	v288 = v211
	goto L21
L84:
	;
	goto L22
L85:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	v236 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v15+int32(176), int32(30), v231, v15+int32(216), v15-int32(-64))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v236 <= int32(29) {
		v294 = v236
		v295 = v104
		goto L20
	} else {
		goto L89
	}
L87:
	;
	v388 = v104
	goto L19
L88:
	;
	goto L86
L89:
	;
	v242 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v242&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(56))), 0, 8))) = l5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(48))), 0, 8))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v269
	v283 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v15+int32(172), v268, v15+int32(216), v15+int32(32))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L100
	}
L91:
	;
	v246 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L92
	}
L92:
	;
	if v246 == int32(0) {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L94
L94:
	;
	v251 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v251
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L99
	}
L96:
	;
	v253 = int32(m.ExcTag)
	v254 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L98
	}
L97:
	;
	goto L95
L98:
	;
	{
		m.ExcTag = uint32(v253)
		m.ExcVals[0] = uint64(v254)
		m.ExcPending = 1
	}
	v388 = v104
	goto L19
L99:
	;
	goto L90
L100:
	;
	v286 = v104
	v288 = v283
	goto L21
L101:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		v388 = v286
		goto L19
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4)))
	v294 = v288
	v295 = v293
	goto L20
L104:
	;
	goto L16
L105:
	;
	goto L113
L106:
	;
	v322 = v297
	goto L105
L107:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	switch v304 - int32(43) {
	case 0, 2:
		goto L109
	default:
		goto L108
	}
L108:
	;
	if v294 < int32(2) {
		goto L106
	} else {
		goto L110
	}
L109:
	;
	v322 = v297 + int32(1)
	goto L105
L110:
	;
	if v304 != int32(48) {
		goto L106
	} else {
		goto L111
	}
L111:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 1, 1))))
	if v313|int32(32) != int32(120) {
		goto L106
	} else {
		goto L112
	}
L112:
	;
	v322 = v297 + int32(2)
	goto L105
L113:
	;
	if v15+int32(176) == v297 {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L18
L115:
	;
	v370 = int32(m.ExcTag)
	v371 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v368 != 0 {
		goto L137
	} else {
		goto L138
	}
L116:
	;
	v342 = F__ZNSt3__26localeC1ERKS0_(m, v15+int32(100), l2+int32(28))
	mBase = m.M
	goto L123
L117:
	;
	v336 = int32(0)
	v337 = v15 + int32(112)
	goto L116
L118:
	;
	goto L119
L119:
	;
	v331 = F___wrap_malloc(m, v294<<(uint(int32(1))%32))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		v368 = v294
		goto L115
	} else {
		goto L120
	}
L120:
	;
	if v331 != 0 {
		v336 = v331
		v337 = v331
		goto L116
	} else {
		goto L121
	}
L121:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		v368 = int32(0)
		goto L115
	} else {
		goto L122
	}
L122:
	;
	goto L16
L123:
	;
	goto L124
L124:
	;
	F__ZNSt3__29__num_putIcE23__widen_and_group_floatEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v297, v322, v298, v337, v15+int32(108), v15+int32(104), v15+int32(100))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	goto L132
L126:
	;
	v351 = int32(m.ExcTag)
	v352 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	goto L128
L127:
	;
	goto L125
L128:
	;
	v357 = F__ZNSt3__26localeD1Ev(m, v15+int32(100))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	{
		m.ExcTag = uint32(v351)
		m.ExcVals[0] = uint64(v352)
		m.ExcPending = 1
	}
	v368 = v336
	goto L115
L130:
	;
	v368 = v336
	goto L115
L131:
	;
	goto L129
L132:
	;
	v362 = F__ZNSt3__26localeD1Ev(m, v15+int32(100))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
	v366 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v337, v364, v365, l2, l3)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		v368 = v336
		goto L115
	} else {
		goto L136
	}
L134:
	;
	v368 = v336
	goto L115
L135:
	;
	goto L133
L136:
	;
	goto L114
L137:
	;
	if v368 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	goto L139
L139:
	;
	{
		m.ExcTag = uint32(v370)
		m.ExcVals[0] = uint64(v371)
		m.ExcPending = 1
	}
	v388 = v295
	goto L19
L140:
	;
	goto L139
L141:
	;
	F_dlfree(m, v368)
	mBase = m.M
	goto L140
L142:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v377 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v381 = F_malloc_usable_size(m, v368)
	mBase = m.M
	v384 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v381))
	goto L141
L144:
	;
	if v388 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L145:
	;
	goto L146
L146:
	;
	{
		m.ExcTag = uint32(v393)
		m.ExcVals[0] = uint64(v394)
		m.ExcPending = 1
	}
	goto L151
L147:
	;
	goto L146
L148:
	;
	F_dlfree(m, v388)
	mBase = m.M
	goto L147
L149:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v400 == int32(0) {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v404 = F_malloc_usable_size(m, v388)
	mBase = m.M
	v407 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v404))
	goto L148
L151:
	;
	return int32(0)
L152:
	;
	if v336 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	goto L154
L154:
	;
	if v295 != 0 {
		goto L159
	} else {
		goto L160
	}
L155:
	;
	goto L154
L156:
	;
	F_dlfree(m, v336)
	mBase = m.M
	goto L155
L157:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v415 == int32(0) {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v419 = F_malloc_usable_size(m, v336)
	mBase = m.M
	v422 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v419))
	goto L156
L159:
	;
	if v295 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	goto L161
L161:
	;
	m.G0 = v15 + int32(224)
	return v366
L162:
	;
	goto L161
L163:
	;
	F_dlfree(m, v295)
	mBase = m.M
	goto L162
L164:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v427 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v431 = F_malloc_usable_size(m, v295)
	mBase = m.M
	v434 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v431))
	goto L163
}
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_RNS_8ios_baseEcPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	v16 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v16&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
		v50 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12-int32(-64), int32(20), v48, int32(8541495), v12)
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			v54 = v50 + (v12 - int32(-64))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v55&int32(176) - int32(16) {
			case 0:
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 1))))
				switch v60 - int32(43) {
				case 0, 2:
					v83 = v12 - int32(-64) | int32(1)
				default:
					if v50 < int32(2) {
						v83 = v12 - int32(-64)
					} else {
						if v60 != int32(48) {
							v83 = v12 - int32(-64)
						} else {
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 65, 1))))
							if v71|int32(32) != int32(120) {
								v83 = v12 - int32(-64)
							} else {
								v83 = v12 - int32(-64) | int32(2)
							}
						}
					}
				}
			default:
				v83 = v12 - int32(-64)
			case 16:
				v83 = v54
			}
			v88 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(12), l2+int32(28))
			mBase = m.M
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(27464712)
			v94 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464712), int32(0), 4)))))
			if v94 != int32(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v12 + int32(84)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v12 + int32(92)
				F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464712), v12+int32(88), int32(6967))
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					v128 = int32(m.ExcTag)
					v129 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
					mBase = m.M
					v135 = m.ExcPending
					if v135 != 0 {
					} else {
						{
							m.ExcTag = uint32(v128)
							m.ExcVals[0] = uint64(v129)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
					v112 = v110 - int32(1)
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
					if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
						if v122 != 0 {
							v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								return int32(0)
							} else {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
								v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12-int32(-64), v54, v12+int32(16))
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return int32(0)
								} else {
									v150 = v12 + int32(16)
									v153 = v150 + v50
									if v83 == v54 {
										v159 = v153
									} else {
										v159 = v83 - v12 + v12 - int32(48)
									}
									v160 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v159, v153, l2, l3)
									mBase = m.M
									v161 = m.ExcPending
									if v161 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(96)
										return v160
									}
								}
							}
						} else {
							F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
							mBase = m.M
							v125 = m.ExcPending
							if v125 != 0 {
								v128 = int32(m.ExcTag)
								v129 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
								} else {
									{
										m.ExcTag = uint32(v128)
										m.ExcVals[0] = uint64(v129)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					} else {
						F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
						mBase = m.M
						v125 = m.ExcPending
						if v125 != 0 {
							v128 = int32(m.ExcTag)
							v129 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
							} else {
								{
									m.ExcTag = uint32(v128)
									m.ExcVals[0] = uint64(v129)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			} else {
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
				v112 = v110 - int32(1)
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
				if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
					if v122 != 0 {
						v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
							return int32(0)
						} else {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
							v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12-int32(-64), v54, v12+int32(16))
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return int32(0)
							} else {
								v150 = v12 + int32(16)
								v153 = v150 + v50
								if v83 == v54 {
									v159 = v153
								} else {
									v159 = v83 - v12 + v12 - int32(48)
								}
								v160 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v159, v153, l2, l3)
								mBase = m.M
								v161 = m.ExcPending
								if v161 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(96)
									return v160
								}
							}
						}
					} else {
						F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
						mBase = m.M
						v125 = m.ExcPending
						if v125 != 0 {
							v128 = int32(m.ExcTag)
							v129 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
							} else {
								{
									m.ExcTag = uint32(v128)
									m.ExcVals[0] = uint64(v129)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v125 = m.ExcPending
					if v125 != 0 {
						v128 = int32(m.ExcTag)
						v129 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
						} else {
							{
								m.ExcTag = uint32(v128)
								m.ExcVals[0] = uint64(v129)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		}
	} else {
		v20 = F___cxa_guard_acquire(m, int32(27464524))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
				v50 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12-int32(-64), int32(20), v48, int32(8541495), v12)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v54 = v50 + (v12 - int32(-64))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v55&int32(176) - int32(16) {
					case 0:
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 1))))
						switch v60 - int32(43) {
						case 0, 2:
							v83 = v12 - int32(-64) | int32(1)
						default:
							if v50 < int32(2) {
								v83 = v12 - int32(-64)
							} else {
								if v60 != int32(48) {
									v83 = v12 - int32(-64)
								} else {
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 65, 1))))
									if v71|int32(32) != int32(120) {
										v83 = v12 - int32(-64)
									} else {
										v83 = v12 - int32(-64) | int32(2)
									}
								}
							}
						}
					default:
						v83 = v12 - int32(-64)
					case 16:
						v83 = v54
					}
					v88 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(12), l2+int32(28))
					mBase = m.M
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(27464712)
					v94 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464712), int32(0), 4)))))
					if v94 != int32(-1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v12 + int32(84)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v12 + int32(92)
						F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464712), v12+int32(88), int32(6967))
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							v128 = int32(m.ExcTag)
							v129 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
							} else {
								{
									m.ExcTag = uint32(v128)
									m.ExcVals[0] = uint64(v129)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
							v112 = v110 - int32(1)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
							if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
								if v122 != 0 {
									v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
										return int32(0)
									} else {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
										v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12-int32(-64), v54, v12+int32(16))
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return int32(0)
										} else {
											v150 = v12 + int32(16)
											v153 = v150 + v50
											if v83 == v54 {
												v159 = v153
											} else {
												v159 = v83 - v12 + v12 - int32(48)
											}
											v160 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v159, v153, l2, l3)
											mBase = m.M
											v161 = m.ExcPending
											if v161 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(96)
												return v160
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
										v128 = int32(m.ExcTag)
										v129 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
										} else {
											{
												m.ExcTag = uint32(v128)
												m.ExcVals[0] = uint64(v129)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									v128 = int32(m.ExcTag)
									v129 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
									} else {
										{
											m.ExcTag = uint32(v128)
											m.ExcVals[0] = uint64(v129)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					} else {
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
						v112 = v110 - int32(1)
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
						if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
							if v122 != 0 {
								v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									return int32(0)
								} else {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
									v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12-int32(-64), v54, v12+int32(16))
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return int32(0)
									} else {
										v150 = v12 + int32(16)
										v153 = v150 + v50
										if v83 == v54 {
											v159 = v153
										} else {
											v159 = v83 - v12 + v12 - int32(48)
										}
										v160 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v159, v153, l2, l3)
										mBase = m.M
										v161 = m.ExcPending
										if v161 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(96)
											return v160
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									v128 = int32(m.ExcTag)
									v129 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
									} else {
										{
											m.ExcTag = uint32(v128)
											m.ExcVals[0] = uint64(v129)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						} else {
							F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
							mBase = m.M
							v125 = m.ExcPending
							if v125 != 0 {
								v128 = int32(m.ExcTag)
								v129 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
								} else {
									{
										m.ExcTag = uint32(v128)
										m.ExcVals[0] = uint64(v129)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			} else {
				v27 = F___newlocale(m, int32(8796641))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					v29 = int32(m.ExcTag)
					v30 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F___cxa_guard_abort(m, int32(27464524))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
					} else {
						{
							m.ExcTag = uint32(v29)
							m.ExcVals[0] = uint64(v30)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v27
					F___cxa_guard_release(m, int32(27464524))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
						v50 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12-int32(-64), int32(20), v48, int32(8541495), v12)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v54 = v50 + (v12 - int32(-64))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v55&int32(176) - int32(16) {
							case 0:
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 1))))
								switch v60 - int32(43) {
								case 0, 2:
									v83 = v12 - int32(-64) | int32(1)
								default:
									if v50 < int32(2) {
										v83 = v12 - int32(-64)
									} else {
										if v60 != int32(48) {
											v83 = v12 - int32(-64)
										} else {
											v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 65, 1))))
											if v71|int32(32) != int32(120) {
												v83 = v12 - int32(-64)
											} else {
												v83 = v12 - int32(-64) | int32(2)
											}
										}
									}
								}
							default:
								v83 = v12 - int32(-64)
							case 16:
								v83 = v54
							}
							v88 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(12), l2+int32(28))
							mBase = m.M
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(27464712)
							v94 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464712), int32(0), 4)))))
							if v94 != int32(-1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v12 + int32(84)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v12 + int32(92)
								F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464712), v12+int32(88), int32(6967))
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									v128 = int32(m.ExcTag)
									v129 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
									} else {
										{
											m.ExcTag = uint32(v128)
											m.ExcVals[0] = uint64(v129)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
									v112 = v110 - int32(1)
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
									if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
										if v122 != 0 {
											v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
												return int32(0)
											} else {
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
												v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
												v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12-int32(-64), v54, v12+int32(16))
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
													return int32(0)
												} else {
													v150 = v12 + int32(16)
													v153 = v150 + v50
													if v83 == v54 {
														v159 = v153
													} else {
														v159 = v83 - v12 + v12 - int32(48)
													}
													v160 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v159, v153, l2, l3)
													mBase = m.M
													v161 = m.ExcPending
													if v161 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(96)
														return v160
													}
												}
											}
										} else {
											F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												v128 = int32(m.ExcTag)
												v129 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
												mBase = m.M
												v135 = m.ExcPending
												if v135 != 0 {
												} else {
													{
														m.ExcTag = uint32(v128)
														m.ExcVals[0] = uint64(v129)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v125 = m.ExcPending
										if v125 != 0 {
											v128 = int32(m.ExcTag)
											v129 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
											} else {
												{
													m.ExcTag = uint32(v128)
													m.ExcVals[0] = uint64(v129)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								}
							} else {
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
								v112 = v110 - int32(1)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
								if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
									if v122 != 0 {
										v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											return int32(0)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
											v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12-int32(-64), v54, v12+int32(16))
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return int32(0)
											} else {
												v150 = v12 + int32(16)
												v153 = v150 + v50
												if v83 == v54 {
													v159 = v153
												} else {
													v159 = v83 - v12 + v12 - int32(48)
												}
												v160 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v159, v153, l2, l3)
												mBase = m.M
												v161 = m.ExcPending
												if v161 != 0 {
													return int32(0)
												} else {
													m.G0 = v12 + int32(96)
													return v160
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v125 = m.ExcPending
										if v125 != 0 {
											v128 = int32(m.ExcTag)
											v129 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
											} else {
												{
													m.ExcTag = uint32(v128)
													m.ExcVals[0] = uint64(v129)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
										v128 = int32(m.ExcTag)
										v129 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
										} else {
											{
												m.ExcTag = uint32(v128)
												m.ExcVals[0] = uint64(v129)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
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
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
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
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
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
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v12&int32(1) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(32)
	return v198
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v27 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(20), l2+int32(28))
	mBase = m.M
	goto L7
L5:
	;
	return int32(0)
L6:
	;
	v198 = v19
	goto L1
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(27464776)
	goto L10
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	v78 = F__ZNSt3__26localeD1Ev(m, v10+int32(20))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L23
	}
L10:
	;
	v33 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464776), int32(0), 4)))))
	if v33 != int32(-1) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v67 = int32(m.ExcTag)
	v68 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v73 = F__ZNSt3__26localeD1Ev(m, v10+int32(20))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L5
	} else {
		goto L22
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v10 + int32(8)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464776), v10+int32(28), int32(6967))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
	v51 = v49 - int32(1)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v51) < base.Ui32((v52-v53)>>(uint(int32(2))%32)) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v51<<(uint(int32(2))%32))), 0, 4)))
	if v61 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L12
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L8
L22:
	;
	{
		m.ExcTag = uint32(v67)
		m.ExcVals[0] = uint64(v68)
		m.ExcPending = 1
	}
	goto L5
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if l4 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v85 = int32(24)
	goto L26
L25:
	;
	v85 = int32(28)
	goto L26
L26:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v85)), 0, 4)))
	m.T0[v87].(func(*base.Module, int32, int32))(m, v10+int32(8), v61)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
	v94 = base.B2i32(v92 < int32(0))
	if v92 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v179 == int32(0) {
		v198 = v176
		goto L1
	} else {
		goto L69
	}
L29:
	;
	v95 = v91
	goto L31
L30:
	;
	v95 = v92
	goto L31
L31:
	;
	if v95 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v176 = l1
	v178 = v90
	v179 = int32(base.Ui32(v92) >> (uint(int32(31)) % 32))
	goto L28
L33:
	;
	goto L34
L34:
	;
	if v92 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v102 = v90
	goto L37
L36:
	;
	v102 = v10 + int32(8)
	goto L37
L37:
	;
	v103 = v102
	v104 = l1
	v105 = v92
	v106 = v90
	v109 = v91
	goto L38
L38:
	;
	if v104 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v176 = v155
	v178 = v157
	v179 = v166
	goto L28
L40:
	;
	v161 = v103 + int32(4)
	v166 = base.B2i32(base.I32_extend8_s(v156) < int32(0))
	if base.I32_extend8_s(v156) < int32(0) {
		goto L62
	} else {
		goto L63
	}
L41:
	;
	v155 = int32(0)
	v156 = v105
	v157 = v106
	v159 = v109
	goto L40
L42:
	;
	goto L43
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 24, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4)))
	if v114 == v115 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v147 != int32(-1) {
		goto L59
	} else {
		goto L60
	}
L45:
	;
	goto L48
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 24, 4))) = v114 + int32(4)
	v147 = v113
	goto L44
L48:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 52, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32) int32)(m, v104, v113)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v121 = int32(m.ExcTag)
	v122 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
	if v125 < int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v147 = v119
	goto L44
L52:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v129 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	{
		m.ExcTag = uint32(v121)
		m.ExcVals[0] = uint64(v122)
		m.ExcPending = 1
	}
	goto L5
L55:
	;
	goto L54
L56:
	;
	F_dlfree(m, v129)
	mBase = m.M
	goto L55
L57:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v133 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v137 = F_malloc_usable_size(m, v129)
	mBase = m.M
	v140 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v137))
	goto L56
L59:
	;
	v151 = v104
	goto L61
L60:
	;
	v151 = int32(0)
	goto L61
L61:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
	v155 = v151
	v156 = v154
	v157 = v153
	v159 = v152
	goto L40
L62:
	;
	v167 = v157
	goto L64
L63:
	;
	v167 = v10 + int32(8)
	goto L64
L64:
	;
	if base.I32_extend8_s(v156) < int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v170 = v159
	goto L67
L66:
	;
	v170 = v156 & int32(255)
	goto L67
L67:
	;
	if v161 != v167+v170<<(uint(int32(2))%32) {
		v103 = v161
		v104 = v155
		v105 = v156
		v106 = v157
		v109 = v159
		goto L38
	} else {
		goto L68
	}
L68:
	;
	goto L39
L69:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v178 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v198 = v176
	goto L1
L71:
	;
	F_dlfree(m, v178)
	mBase = m.M
	goto L70
L72:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v188 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v192 = F_malloc_usable_size(m, v178)
	mBase = m.M
	v195 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v192))
	goto L71
}
func F__ZNKSt3__28numpunctIwE12do_falsenameEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v12 int64
	_ = v12
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	v4 = F__Znwm(m, int32(24))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223372011084972027)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 20, 4))) = int32(0)
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16503596, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = v12
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16503604, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(8))), 0, 8))) = v17
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16503612, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(16))), 0, 4))) = v22
		return
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE11__get_am_pmERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0+int32(8))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
		v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))))
		if v15 < int32(0) {
			v18 = v14
		} else {
			v18 = v15
		}
		v19 = int32(0)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
		v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 23, 1))))
		if v21 < v19 {
			v24 = v20
		} else {
			v24 = v21
		}
		if v18 == v19-v24 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v27 | int32(4)
			return
		} else {
			v34 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, l2, l3, v12, v12+int32(24), l5, l4, int32(0))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v12 != v34 {
					if v34-v12 != int32(12) {
					} else {
						if int32(11) < v36 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v36 + int32(12)
						}
					}
					return
				} else {
					if v36 != int32(12) {
						if v34-v12 != int32(12) {
						} else {
							if int32(11) < v36 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v36 + int32(12)
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
						return
					}
				}
			}
		}
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE12__get_secondERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if int32(60) < v8 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
			return
		} else {
			if v10&int32(4) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
				return
			}
		}
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE14do_get_weekdayES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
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
	var v93 int32
	_ = v93
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = l1
	v17 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), l3+int32(28))
	mBase = m.M
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(27464712)
	v23 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464712), int32(0), 4)))))
	if v23 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v10 + int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 + int32(28)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464712), v10+int32(24), int32(6967))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			v57 = int32(m.ExcTag)
			v58 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
			} else {
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
			v41 = v39 - int32(1)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
			if base.Ui32(v41) < base.Ui32((v42-v43)>>(uint(int32(2))%32)) {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41<<(uint(int32(2))%32))), 0, 4)))
				if v51 != 0 {
					v70 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(168), v51, l4, int32(0))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v85 = v83 - v78
								if v85 <= int32(167) {
									v89 = base.I32_div_s(v85, int32(12))
									v91 = base.I32_rem_s(v89, int32(7))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v91
								} else {
								}
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
								m.G0 = v10 + int32(32)
								return v93
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
		v41 = v39 - int32(1)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
		if base.Ui32(v41) < base.Ui32((v42-v43)>>(uint(int32(2))%32)) {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41<<(uint(int32(2))%32))), 0, 4)))
			if v51 != 0 {
				v70 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
					v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0+int32(8))
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(168), v51, l4, int32(0))
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							v85 = v83 - v78
							if v85 <= int32(167) {
								v89 = base.I32_div_s(v85, int32(12))
								v91 = base.I32_rem_s(v89, int32(7))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v91
							} else {
							}
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							m.G0 = v10 + int32(32)
							return v93
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__get_weekdaynameERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0+int32(8))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v16 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, l2, l3, v11, v11+int32(168), l5, l4, int32(0))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = v16 - v11
			if v18 <= int32(167) {
				v22 = base.I32_div_s(v18, int32(12))
				v24 = base.I32_rem_s(v22, int32(7))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
			} else {
			}
			return
		}
	}
}
func F__ZNKSt3__28time_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_RNS_8ios_baseEcPK2tmcc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	v6 = l5
	v7 = l6
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	v12 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 111, 1))) = uint8(v12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 110, 1))) = uint8(v7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 109, 1))) = uint8(v6)
	v16 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 1))) = uint8(v16)
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 110, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 109, 1))) = uint8(v7)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v24 = F___strftime_l(m, v10, int32(100), v10+int32(108), l4, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = l1
	v32 = v24
	v33 = v10
	goto L9
L7:
	;
	v62 = l1
	goto L8
L8:
	;
	m.G0 = v10 + int32(112)
	return v62
L9:
	;
	v35 = int32(0)
	if v29 == v35 {
		v56 = v35
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v62 = v56
	goto L8
L11:
	;
	v57 = int32(1)
	v60 = v32 - v57
	if v60 != 0 {
		v29 = v56
		v32 = v60
		v33 = v33 + v57
		goto L9
	} else {
		goto L20
	}
L12:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	if v39 != v40 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v39 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v38)
	v56 = v29
	goto L11
L14:
	;
	goto L15
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v29, v38)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	if v49 != int32(-1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v53 = v29
	goto L19
L18:
	;
	v53 = int32(0)
	goto L19
L19:
	;
	v56 = v53
	goto L11
L20:
	;
	goto L10
}
func F__ZNKSt3__29__num_getIcE10__do_widenERNS_8ios_baseEPc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return int32(16501840)
}
func F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F__ZNSt3__26localeC1ERKS0_(m, v7, l1+int32(28))
	mBase = m.M
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(27464704)
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464704), int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v7 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v7+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v57 = int32(m.ExcTag)
			v58 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v61 = F__ZNSt3__26localeD1Ev(m, v7)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
			} else {
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
			v35 = v33 - int32(1)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
			if base.Ui32(v35) < base.Ui32((v36-v37)>>(uint(int32(2))%32)) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v35<<(uint(int32(2))%32))), 0, 4)))
				if v45 != 0 {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
					v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32) int32)(m, v45, int32(16501840), int32(16501866), l2)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v61 = F__ZNSt3__26localeD1Ev(m, v7)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v66 = F__ZNSt3__26localeD1Ev(m, v7)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							m.G0 = v7 + int32(16)
							return l2
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v61 = F__ZNSt3__26localeD1Ev(m, v7)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v61 = F__ZNSt3__26localeD1Ev(m, v7)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
		v35 = v33 - int32(1)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
		if base.Ui32(v35) < base.Ui32((v36-v37)>>(uint(int32(2))%32)) {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v35<<(uint(int32(2))%32))), 0, 4)))
			if v45 != 0 {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
				v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32) int32)(m, v45, int32(16501840), int32(16501866), l2)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v61 = F__ZNSt3__26localeD1Ev(m, v7)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v66 = F__ZNSt3__26localeD1Ev(m, v7)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						m.G0 = v7 + int32(16)
						return l2
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v61 = F__ZNSt3__26localeD1Ev(m, v7)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v61 = F__ZNSt3__26localeD1Ev(m, v7)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNKSt3__29money_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_bRNS_8ios_baseEwRKNS_12basic_stringIwS3_NS_9allocatorIwEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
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
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int64
	_ = v214
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int64
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v260 int64
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v277 int64
	_ = v277
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v310 int64
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int64
	_ = v327
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v344 int64
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int64
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	v14 = m.G0
	v16 = v14 - int32(496)
	m.G0 = v16
	v22 = F__ZNSt3__26localeC1ERKS0_(m, v16+int32(492), l3+int32(28))
	mBase = m.M
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 448, 4))) = int32(27464704)
	goto L3
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	v28 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464704), int32(0), 4)))))
	if v28 != int32(-1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v167 != 0 {
		goto L92
	} else {
		goto L93
	}
L5:
	;
	v289 = int32(m.ExcTag)
	v290 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v295 = F__ZNSt3__26localeD1Ev(m, v16+int32(492))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L90
	} else {
		goto L91
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v16 + int32(448)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 464, 4))) = v16 + int32(16)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v16+int32(464), int32(6967))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
	v46 = v44 - int32(1)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if base.Ui32(v46) < base.Ui32((v47-v48)>>(uint(int32(2))%32)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L8
L10:
	;
	v60 = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 11, 1))))
	if v62 < v60 {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v46<<(uint(int32(2))%32))), 0, 4)))
	if v56 != 0 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L2
L16:
	;
	v65 = v61
	goto L18
L17:
	;
	v65 = v62
	goto L18
L18:
	;
	if v65 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v62 < int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v77 = v60
	goto L21
L21:
	;
	v80 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(472))), 0, 4))) = v80
	v82 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 464, 8))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(456))), 0, 4))) = v80
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 448, 8))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(440))), 0, 4))) = v80
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 432, 8))) = v82
	goto L26
L22:
	;
	v69 = v66
	goto L24
L23:
	;
	v69 = l5
	goto L24
L24:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 44, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32) int32)(m, v56, int32(45))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v77 = base.B2i32(v70 == v74)
	goto L21
L26:
	;
	F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri(m, l2, v77, v16+int32(492), v16+int32(488), v16+int32(484), v16+int32(480), v16+int32(464), v16+int32(448), v16+int32(432), v16+int32(428))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L4
L28:
	;
	v224 = int32(m.ExcTag)
	v225 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v228 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 443, 1))))
	if v228 < int32(0) {
		goto L69
	} else {
		goto L70
	}
L29:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 11, 1))))
	if v115 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v157 = int32(0)
	goto L49
L31:
	;
	v118 = v114
	goto L33
L32:
	;
	v118 = v115
	goto L33
L33:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 428, 4)))
	if v119 < v118 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 436, 4)))
	v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 443, 1))))
	if v126 < int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 436, 4)))
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 443, 1))))
	if v140 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	v129 = v125
	goto L39
L38:
	;
	v129 = v126
	goto L39
L39:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 452, 4)))
	v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 459, 1))))
	if v132 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v135 = v131
	goto L42
L41:
	;
	v135 = v132
	goto L42
L42:
	;
	v154 = v119 + (v118-v119)<<(uint(int32(1))%32) + v129 + v135 + int32(1)
	goto L30
L43:
	;
	v143 = v139
	goto L45
L44:
	;
	v143 = v140
	goto L45
L45:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 452, 4)))
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 459, 1))))
	if v146 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v149 = v145
	goto L48
L47:
	;
	v149 = v146
	goto L48
L48:
	;
	v154 = v119 + v143 + v149 + int32(2)
	goto L30
L49:
	;
	if base.Ui32(v154) < base.Ui32(int32(101)) {
		v167 = v157
		v168 = v16 + int32(16)
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L27
L51:
	;
	v200 = int32(m.ExcTag)
	v201 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	if v198 != 0 {
		goto L62
	} else {
		goto L63
	}
L52:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v115 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v162 = F___wrap_malloc(m, v154<<(uint(int32(2))%32))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		v198 = v157
		goto L51
	} else {
		goto L54
	}
L54:
	;
	if v162 != 0 {
		v167 = v162
		v168 = v162
		goto L52
	} else {
		goto L55
	}
L55:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		v198 = int32(0)
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L2
L57:
	;
	v177 = v174
	goto L59
L58:
	;
	v177 = l5
	goto L59
L59:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 484, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 480, 4)))
	F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i(m, v168, v16+int32(12), v16+int32(8), v173, v177, v177+v118<<(uint(int32(2))%32), v56, v77, v16+int32(488), v183, v184, v16+int32(464), v16+int32(448), v16+int32(432), v119)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		v198 = v167
		goto L51
	} else {
		goto L60
	}
L60:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v195 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v168, v193, v194, l3, l4)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		v198 = v167
		goto L51
	} else {
		goto L61
	}
L61:
	;
	goto L50
L62:
	;
	if v198 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	goto L64
L64:
	;
	{
		m.ExcTag = uint32(v200)
		m.ExcVals[0] = uint64(v201)
		m.ExcPending = 1
	}
	goto L28
L65:
	;
	goto L64
L66:
	;
	F_dlfree(m, v198)
	mBase = m.M
	goto L65
L67:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v207 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v211 = F_malloc_usable_size(m, v198)
	mBase = m.M
	v214 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v211))
	goto L66
L69:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 440, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 432, 4)))
	if v232 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	goto L71
L71:
	;
	v245 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 459, 1))))
	if v245 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	goto L71
L73:
	;
	F_dlfree(m, v232)
	mBase = m.M
	goto L72
L74:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v236 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v240 = F_malloc_usable_size(m, v232)
	mBase = m.M
	v243 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v240))
	goto L73
L76:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 456, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 448, 4)))
	if v249 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	v262 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 475, 1))))
	if v262 < int32(0) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	goto L78
L80:
	;
	F_dlfree(m, v249)
	mBase = m.M
	goto L79
L81:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v253 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v257 = F_malloc_usable_size(m, v249)
	mBase = m.M
	v260 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v257))
	goto L80
L83:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 472, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 464, 4)))
	if v266 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	{
		m.ExcTag = uint32(v224)
		m.ExcVals[0] = uint64(v225)
		m.ExcPending = 1
	}
	goto L5
L86:
	;
	goto L85
L87:
	;
	F_dlfree(m, v266)
	mBase = m.M
	goto L86
L88:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v270 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v274 = F_malloc_usable_size(m, v266)
	mBase = m.M
	v277 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v274))
	goto L87
L90:
	;
	return int32(0)
L91:
	;
	{
		m.ExcTag = uint32(v289)
		m.ExcVals[0] = uint64(v290)
		m.ExcPending = 1
	}
	goto L90
L92:
	;
	if v167 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	goto L94
L94:
	;
	v312 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 443, 1))))
	if v312 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	goto L94
L96:
	;
	F_dlfree(m, v167)
	mBase = m.M
	goto L95
L97:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v303 == int32(0) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v307 = F_malloc_usable_size(m, v167)
	mBase = m.M
	v310 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v307))
	goto L96
L99:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 440, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 432, 4)))
	if v316 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	goto L101
L101:
	;
	v329 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 459, 1))))
	if v329 < int32(0) {
		goto L106
	} else {
		goto L107
	}
L102:
	;
	goto L101
L103:
	;
	F_dlfree(m, v316)
	mBase = m.M
	goto L102
L104:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v320 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v324 = F_malloc_usable_size(m, v316)
	mBase = m.M
	v327 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v324))
	goto L103
L106:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 456, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 448, 4)))
	if v333 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	goto L108
L108:
	;
	v346 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 475, 1))))
	if v346 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	goto L108
L110:
	;
	F_dlfree(m, v333)
	mBase = m.M
	goto L109
L111:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v337 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v341 = F_malloc_usable_size(m, v333)
	mBase = m.M
	v344 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v341))
	goto L110
L113:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 472, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 464, 4)))
	if v350 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L115
L115:
	;
	v365 = F__ZNSt3__26localeD1Ev(m, v16+int32(492))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L90
	} else {
		goto L120
	}
L116:
	;
	goto L115
L117:
	;
	F_dlfree(m, v350)
	mBase = m.M
	goto L116
L118:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v354 == int32(0) {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v358 = F_malloc_usable_size(m, v350)
	mBase = m.M
	v361 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v358))
	goto L117
L120:
	;
	m.G0 = v16 + int32(496)
	return v195
}
