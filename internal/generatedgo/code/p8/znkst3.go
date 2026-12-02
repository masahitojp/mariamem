package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__210__time_put8__do_putEPcRS1_PK2tmcc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v5 = l4
	v6 = l5
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 13, 1))) = uint8(v5)
	v16 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v16)
	if v6 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v5)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 13, 1))) = uint8(v6)
	} else {
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = F___strftime_l(m, l1, v20-l1, v10+int32(12), l3, v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v25 + l1
		m.G0 = v10 + int32(16)
		return
	}
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE2atEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v7 = base.B2i32(v5 < int32(0))
	if v5 < int32(0) {
		v8 = v4
	} else {
		v8 = v5
	}
	if base.Ui32(v8) <= base.Ui32(l1) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v5 < int32(0) {
			v17 = v16
		} else {
			v17 = l0
		}
		return l1<<(uint(int32(2))%32) + v17
	}
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE4copyEPwmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v8 < int32(0) {
		v11 = v7
	} else {
		v11 = v8
	}
	if base.Ui32(l3) <= base.Ui32(v11) {
		v13 = v11 - l3
		if base.Ui32(v13) < base.Ui32(l2) {
			v15 = v13
		} else {
			v15 = l2
		}
		if v15 == int32(0) {
		} else {
			v19 = v15 << (uint(int32(2)) % 32)
			if v19 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v8 < int32(0) {
					v27 = v24
				} else {
					v27 = l0
				}
				base.MemoryCopy(m, l1, l3<<(uint(int32(2))%32)+v27, v19)
			}
		}
		return v15
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5rfindEPKwmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v15 = base.B2i32(v13 < int32(0))
	if v13 < int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = v12
	goto L3
L2:
	;
	v16 = l0
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 < int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v18 = v17
	goto L6
L5:
	;
	v18 = v13
	goto L6
L6:
	;
	if base.Ui32(v18) < base.Ui32(l2) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v20 = v18
	goto L9
L8:
	;
	v20 = l2
	goto L9
L9:
	;
	if base.Ui32(l3) < base.Ui32(v18-v20) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v24 = v20 + l3
	goto L12
L11:
	;
	v24 = v18
	goto L12
L12:
	;
	v27 = v16 + v24<<(uint(int32(2))%32)
	if l3 == int32(0) {
		v84 = v27
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v93 = (v84 - v16) >> (uint(int32(2)) % 32)
	if v27 == v84 {
		goto L31
	} else {
		goto L32
	}
L14:
	;
	if v24 == int32(0) {
		v84 = v27
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v35 = v16
	v40 = v27
	goto L16
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v34 == v46 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v84 = v40
	goto L13
L18:
	;
	v51 = int32(4)
	goto L21
L19:
	;
	goto L20
L20:
	;
	v77 = v35 + int32(4)
	if v77 != v27 {
		v35 = v77
		goto L16
	} else {
		goto L30
	}
L21:
	;
	if v51 == l3<<(uint(int32(2))%32) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v74 = v35 + int32(4)
	if v74 != v27 {
		v35 = v74
		v40 = v70
		goto L16
	} else {
		goto L29
	}
L23:
	;
	goto L22
L24:
	;
	v70 = v35
	goto L23
L25:
	;
	goto L26
L26:
	;
	v61 = v35 + v51
	if v61 == v27 {
		v84 = v40
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 4)))
	if v66 == v67 {
		v51 = v51 + int32(4)
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v70 = v40
	goto L23
L29:
	;
	v84 = v70
	goto L13
L30:
	;
	goto L17
L31:
	;
	v95 = int32(-1)
	goto L33
L32:
	;
	v95 = v93
	goto L33
L33:
	;
	if l3 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v96 = v95
	goto L36
L35:
	;
	v96 = v93
	goto L36
L36:
	;
	return v96
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7compareEPKw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	v7 = m.G0
	v11 = int32(0)
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	if v20 == int32(-1) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v15 = v11 + int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v11)), 0, 4)))
	if v16 != 0 {
		v11 = v15
		goto L3
	} else {
		goto L5
	}
L4:
	;
	v20 = (v15 - int32(4)) >> (uint(int32(2)) % 32)
	goto L2
L5:
	;
	goto L4
L6:
	;
	goto L9
L7:
	;
	goto L8
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v34 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L1
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	return v75
L16:
	;
	v37 = v33
	goto L18
L17:
	;
	v37 = v34
	goto L18
L18:
	;
	if base.Ui32(v20) < base.Ui32(v37) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v39 = v20
	goto L21
L20:
	;
	v39 = v37
	goto L21
L21:
	;
	if v39 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v34 < int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v75 = base.B2i32(base.Ui32(v20) < base.Ui32(v37)) - base.B2i32(base.Ui32(v37) < base.Ui32(v20))
	goto L15
L25:
	;
	v43 = v40
	goto L27
L26:
	;
	v43 = l0
	goto L27
L27:
	;
	v44 = int32(0)
	if v39 == v44 {
		v68 = v44
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v68 != 0 {
		v75 = v68
		goto L15
	} else {
		goto L37
	}
L29:
	;
	goto L28
L30:
	;
	v49 = v43
	v50 = l1
	v51 = v39
	goto L31
L31:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v55 == v56 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v68 = v55 - v56
	goto L29
L33:
	;
	v58 = int32(4)
	v63 = v51 - int32(1)
	if v63 != 0 {
		v49 = v49 + v58
		v50 = v50 + v58
		v51 = v63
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
	v68 = v44
	goto L29
L37:
	;
	goto L24
}
func F__ZNKSt3__212ctype_bynameIcE10do_tolowerEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v6 = l1 & int32(255)
	if base.Ui32(v6-int32(65)) < base.Ui32(int32(26)) {
		v13 = v6 | int32(32)
	} else {
		v13 = v6
	}
	return base.I32_extend8_s(v13)
}
func F__ZNKSt3__212ctype_bynameIwE10do_tolowerEw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = F_casemap(m, l1, int32(0))
	mBase = m.M
	return v6
}
func F__ZNKSt3__214__codecvt_utf8IDiE13do_max_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(4)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v4&v3 != 0 {
		v7 = int32(7)
	} else {
		v7 = v3
	}
	return v7
}
func F__ZNKSt3__214__codecvt_utf8IwE5do_inER11__mbstate_tPKcS5_RS5_PwS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v225 int32
	_ = v225
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = v11 + int32(12)
	v16 = v11 + int32(8)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if l3-l2 < int32(3) {
		v44 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v243
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v245
	m.G0 = v11 + int32(16)
	return v242
L2:
	;
	if base.Ui32(v44) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if v18&int32(4) == int32(0) {
		v44 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v32 != int32(239) {
		v44 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v35 != int32(187) {
		v44 = l2
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v38 != int32(191) {
		v44 = l2
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v42 = l2 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v42
	v44 = v42
	goto L2
L8:
	;
	v242 = v225
	goto L1
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v47 = v44
	v50 = v46
	goto L12
L10:
	;
	goto L11
L11:
	;
	v225 = int32(0)
	goto L8
L12:
	;
	v59 = int32(1)
	if base.Ui32(l6) <= base.Ui32(v50) {
		v225 = v59
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v63 = v61 & int32(255)
	if int32(0) <= v61 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v194
	v199 = v47 + v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v199
	v202 = v50 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v202
	if base.Ui32(v199) < base.Ui32(l3) {
		v47 = v199
		v50 = v202
		goto L12
	} else {
		goto L65
	}
L16:
	;
	if base.Ui32(v63) <= base.Ui32(v17) {
		v194 = v63
		v197 = int32(1)
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v61) < base.Ui32(int32(-62)) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v242 = int32(2)
	goto L1
L20:
	;
	v242 = int32(2)
	goto L1
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(v61) <= base.Ui32(int32(-33)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if l3-v47 < int32(2) {
		v225 = v59
		goto L8
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v61) <= base.Ui32(int32(-17)) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v77 = int32(2)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1, 1))))
	if v78&int32(192) != int32(128) {
		v225 = v77
		goto L8
	} else {
		goto L27
	}
L27:
	;
	v90 = v78&int32(63) | v63<<(uint(int32(6))%32)&int32(1984)
	if base.Ui32(v90) <= base.Ui32(v17) {
		v194 = v90
		v197 = int32(2)
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v225 = v77
	goto L8
L29:
	;
	v94 = l3 - v47
	if v94 < int32(2) {
		v225 = v59
		goto L8
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v61) {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1, 1))))
	switch v63 - int32(224) {
	case 0:
		goto L36
	default:
		goto L34
	case 13:
		goto L35
	}
L33:
	;
	if v94 == int32(2) {
		v225 = v59
		goto L8
	} else {
		goto L40
	}
L34:
	;
	if v97 <= int32(-65) {
		goto L33
	} else {
		goto L39
	}
L35:
	;
	if v97 < int32(-96) {
		goto L33
	} else {
		goto L38
	}
L36:
	;
	if v97&int32(-32) == int32(-96) {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v242 = int32(2)
	goto L1
L38:
	;
	v242 = int32(2)
	goto L1
L39:
	;
	v242 = int32(2)
	goto L1
L40:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 1))))
	if v113&int32(192) != int32(128) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v242 = int32(2)
	goto L1
L42:
	;
	goto L43
L43:
	;
	v120 = int32(63)
	v131 = v113&v120 | (v63<<(uint(int32(12))%32)&int32(61440) | v97&v120<<(uint(int32(6))%32))
	if base.Ui32(v17) < base.Ui32(v131) {
		v225 = int32(2)
		goto L8
	} else {
		goto L44
	}
L44:
	;
	v194 = v131
	v197 = int32(3)
	goto L15
L45:
	;
	v242 = int32(2)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v137 = l3 - v47
	if v137 < int32(2) {
		v225 = v59
		goto L8
	} else {
		goto L48
	}
L48:
	;
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1, 1))))
	switch v63 - int32(240) {
	case 0:
		goto L52
	default:
		goto L50
	case 4:
		goto L51
	}
L49:
	;
	if v137 == int32(2) {
		v225 = v59
		goto L8
	} else {
		goto L56
	}
L50:
	;
	if v140 <= int32(-65) {
		goto L49
	} else {
		goto L55
	}
L51:
	;
	if v140 < int32(-112) {
		goto L49
	} else {
		goto L54
	}
L52:
	;
	if base.Ui32((v140+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v242 = int32(2)
	goto L1
L54:
	;
	v242 = int32(2)
	goto L1
L55:
	;
	v242 = int32(2)
	goto L1
L56:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 1))))
	if v158&int32(192) != int32(128) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v242 = int32(2)
	goto L1
L58:
	;
	goto L59
L59:
	;
	if v137 == int32(3) {
		v225 = v59
		goto L8
	} else {
		goto L60
	}
L60:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3, 1))))
	if v166&int32(192) != int32(128) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v242 = int32(2)
	goto L1
L62:
	;
	goto L63
L63:
	;
	v173 = int32(63)
	v189 = v166&v173 | (v158<<(uint(int32(6))%32)&int32(4032) | (v63<<(uint(int32(18))%32)&int32(1835008) | v140&v173<<(uint(int32(12))%32)))
	if base.Ui32(v17) < base.Ui32(v189) {
		v225 = int32(2)
		goto L8
	} else {
		goto L64
	}
L64:
	;
	v194 = v189
	v197 = int32(4)
	goto L15
L65:
	;
	goto L13
}
func F__ZNKSt3__214__codecvt_utf8IwE6do_outER11__mbstate_tPKwS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = v11 + int32(12)
	v16 = v11 + int32(8)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if v18&int32(2) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v209
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v211
	m.G0 = v11 + int32(16)
	return v208
L2:
	;
	v208 = v199
	goto L1
L3:
	;
	if l6-l5 < int32(3) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v45 = l2
	goto L5
L5:
	;
	if base.Ui32(v45) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v208 = int32(1)
	goto L1
L7:
	;
	goto L8
L8:
	;
	v27 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5 + v27
	v30 = int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v30)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v32 + v27
	v36 = int32(187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v36)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v38 + v27
	v42 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v45 = v44
	goto L5
L9:
	;
	v47 = v45
	goto L12
L10:
	;
	goto L11
L11:
	;
	v199 = int32(0)
	goto L2
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if base.Ui32(v17) < base.Ui32(v55) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v208 = int32(2)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if v55&int32(-2048) == int32(55296) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v208 = int32(2)
	goto L1
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v55) <= base.Ui32(int32(127)) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v179 = v177 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v179
	if base.Ui32(v179) < base.Ui32(l3) {
		v47 = v179
		goto L12
	} else {
		goto L40
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v66 <= int32(0) {
		v199 = int32(1)
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v55) <= base.Ui32(int32(2047)) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v66 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v55)
	goto L20
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v76 < int32(2) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v99 = l6 - v98
	if base.Ui32(v55) <= base.Ui32(int32(65535)) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v208 = int32(1)
	goto L1
L29:
	;
	goto L30
L30:
	;
	v81 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v76 + v81
	v87 = int32(base.Ui32(v55)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v87)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v89 + v81
	v96 = v55&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v96)
	goto L20
L31:
	;
	if v99 < int32(3) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	if v99 < int32(4) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v208 = int32(1)
	goto L1
L35:
	;
	goto L36
L36:
	;
	v105 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v98 + v105
	v111 = int32(base.Ui32(v55)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v111)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v113 + v105
	v119 = int32(63)
	v121 = int32(128)
	v122 = int32(base.Ui32(v55)>>(uint(int32(6))%32))&v119 | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v122)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v124 + v105
	v131 = v55&v119 | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v131)
	goto L20
L37:
	;
	v208 = int32(1)
	goto L1
L38:
	;
	goto L39
L39:
	;
	v136 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v98 + v136
	v142 = int32(base.Ui32(v55)>>(uint(int32(18))%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v142)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v144 + v136
	v150 = int32(63)
	v152 = int32(128)
	v153 = int32(base.Ui32(v55)>>(uint(int32(12))%32))&v150 | v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v153)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v155 + v136
	v164 = int32(base.Ui32(v55)>>(uint(int32(6))%32))&v150 | v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v164)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v166 + v136
	v173 = v55&v150 | v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))) = uint8(v173)
	goto L20
L40:
	;
	goto L13
}
func F__ZNKSt3__215__codecvt_utf16IDsLb0EE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	if l3-l2 < int32(2) {
		v26 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l4 == int32(0) {
		v63 = v26
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v11&int32(4) == int32(0) {
		v26 = l2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v16 != int32(254) {
		v26 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v21 == int32(255) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v24 = int32(2)
	goto L7
L6:
	;
	v24 = int32(0)
	goto L7
L7:
	;
	v26 = l2 + v24
	goto L1
L8:
	;
	return v63 - l2
L9:
	;
	v30 = l3 - int32(1)
	if base.Ui32(v30) <= base.Ui32(v26) {
		v63 = v26
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v35 = v26
	v37 = int32(1)
	goto L11
L11:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v41&int32(248) == int32(216) {
		v63 = v35
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v63 = v54
	goto L8
L13:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	v51 = v48 | v41<<(uint(int32(8))%32)
	if base.Ui32(v51) <= base.Ui32(v32) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v53 = int32(2)
	goto L16
L15:
	;
	v53 = int32(0)
	goto L16
L16:
	;
	v54 = v35 + v53
	if base.Ui32(v32) < base.Ui32(v51) {
		v63 = v54
		goto L8
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v30) <= base.Ui32(v54) {
		v63 = v54
		goto L8
	} else {
		goto L18
	}
L18:
	;
	if base.B2i32(base.Ui32(l4) <= base.Ui32(v37)) == int32(0) {
		v35 = v54
		v37 = v37 + int32(1)
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
}
func F__ZNKSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13do_date_orderEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v329 int32
	_ = v329
	var v342 int32
	_ = v342
	v3 = l0 + int32(12)
	v4 = int32(0)
	v11 = l0 + int32(520)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 508, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 512, 4)))
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 519, 1))))
	v16 = base.B2i32(v14 < v4)
	if v14 < v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v342
L2:
	;
	if v14 < v4 {
		goto L19
	} else {
		goto L20
	}
L3:
	;
	v17 = v13
	goto L5
L4:
	;
	v17 = v14
	goto L5
L5:
	;
	if v17 == int32(0) {
		v38 = v4
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if v14 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v22 = v12
	goto L9
L8:
	;
	v22 = v11
	goto L9
L9:
	;
	v24 = v4
	goto L10
L10:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v22)), 0, 1))))
	if v31 == int32(37) {
		v38 = v24
		goto L2
	} else {
		goto L12
	}
L11:
	;
	v38 = v17
	goto L2
L12:
	;
	v35 = v24 + int32(1)
	if v17 != v35 {
		v24 = v35
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v342 = v329
	goto L1
L15:
	;
	v329 = int32(0)
	goto L14
L16:
	;
	v243 = v38 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v243) {
		v263 = v243
		goto L94
	} else {
		goto L95
	}
L17:
	;
	v165 = v38 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v165) {
		v185 = v165
		goto L65
	} else {
		goto L66
	}
L18:
	;
	v52 = v38 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v52) {
		v72 = v52
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v44 = v12
	goto L21
L20:
	;
	v44 = v11
	goto L21
L21:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v38+int32(1))), 0, 1))))
	switch v48 - int32(89) {
	case 0, 32:
		goto L18
	default:
		goto L15
	case 11:
		goto L16
	case 20:
		goto L17
	}
L22:
	;
	if v17 == v72 {
		goto L15
	} else {
		goto L31
	}
L23:
	;
	if v14 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v56 = v12
	goto L26
L25:
	;
	v56 = v11
	goto L26
L26:
	;
	v58 = v52
	goto L27
L27:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v56)), 0, 1))))
	if v65 == int32(37) {
		v72 = v58
		goto L22
	} else {
		goto L29
	}
L28:
	;
	goto L15
L29:
	;
	v69 = v58 + int32(1)
	if v17 != v69 {
		v58 = v69
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	if v14 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v127 = v72 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v127) {
		v147 = v127
		goto L51
	} else {
		goto L52
	}
L33:
	;
	v89 = v72 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v89) {
		v109 = v89
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v81 = v12
	goto L36
L35:
	;
	v81 = v11
	goto L36
L36:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v72+int32(1))), 0, 1))))
	switch v85 - int32(100) {
	case 0:
		goto L32
	default:
		goto L15
	case 9:
		goto L33
	}
L37:
	;
	if v17 == v109 {
		goto L15
	} else {
		goto L46
	}
L38:
	;
	if v14 < int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v93 = v12
	goto L41
L40:
	;
	v93 = v11
	goto L41
L41:
	;
	v95 = v89
	goto L42
L42:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v93)), 0, 1))))
	if v102 == int32(37) {
		v109 = v95
		goto L37
	} else {
		goto L44
	}
L43:
	;
	goto L15
L44:
	;
	v106 = v95 + int32(1)
	if v17 != v106 {
		v95 = v106
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	if v14 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v118 = v12
	goto L49
L48:
	;
	v118 = v11
	goto L49
L49:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v109+int32(1))), 0, 1))))
	if v122 != int32(100) {
		goto L15
	} else {
		goto L50
	}
L50:
	;
	v342 = int32(3)
	goto L1
L51:
	;
	if v17 == v147 {
		goto L15
	} else {
		goto L60
	}
L52:
	;
	if v14 < int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v131 = v12
	goto L55
L54:
	;
	v131 = v11
	goto L55
L55:
	;
	v133 = v127
	goto L56
L56:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v131)), 0, 1))))
	if v140 == int32(37) {
		v147 = v133
		goto L51
	} else {
		goto L58
	}
L57:
	;
	goto L15
L58:
	;
	v144 = v133 + int32(1)
	if v17 != v144 {
		v133 = v144
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	if v14 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v156 = v12
	goto L63
L62:
	;
	v156 = v11
	goto L63
L63:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v147+int32(1))), 0, 1))))
	if v160 != int32(109) {
		goto L15
	} else {
		goto L64
	}
L64:
	;
	v342 = int32(4)
	goto L1
L65:
	;
	if v17 == v185 {
		goto L15
	} else {
		goto L74
	}
L66:
	;
	if v14 < int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v169 = v12
	goto L69
L68:
	;
	v169 = v11
	goto L69
L69:
	;
	v171 = v165
	goto L70
L70:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v169)), 0, 1))))
	if v178 == int32(37) {
		v185 = v171
		goto L65
	} else {
		goto L72
	}
L71:
	;
	goto L15
L72:
	;
	v182 = v171 + int32(1)
	if v17 != v182 {
		v171 = v182
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	if v14 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v194 = v12
	goto L77
L76:
	;
	v194 = v11
	goto L77
L77:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+v185+int32(1))), 0, 1))))
	if v198 != int32(100) {
		goto L15
	} else {
		goto L78
	}
L78:
	;
	v202 = v185 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v202) {
		v223 = v202
		goto L79
	} else {
		goto L80
	}
L79:
	;
	if v17 == v223 {
		goto L15
	} else {
		goto L88
	}
L80:
	;
	if v14 < int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v206 = v12
	goto L83
L82:
	;
	v206 = v11
	goto L83
L83:
	;
	v209 = v202
	goto L84
L84:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v209)), 0, 1))))
	if v215 == int32(37) {
		v223 = v209
		goto L79
	} else {
		goto L86
	}
L85:
	;
	goto L15
L86:
	;
	v219 = v209 + int32(1)
	if v17 != v219 {
		v209 = v219
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v229 = int32(2)
	if v14 < int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v234 = v12
	goto L91
L90:
	;
	v234 = v11
	goto L91
L91:
	;
	v235 = v223 + int32(1) + v234
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
	if v236 == int32(121) {
		v329 = v229
		goto L14
	} else {
		goto L92
	}
L92:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
	if v239 != int32(89) {
		goto L15
	} else {
		goto L93
	}
L93:
	;
	v329 = v229
	goto L14
L94:
	;
	if v17 == v263 {
		goto L15
	} else {
		goto L103
	}
L95:
	;
	if v14 < int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v247 = v12
	goto L98
L97:
	;
	v247 = v11
	goto L98
L98:
	;
	v249 = v243
	goto L99
L99:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+v247)), 0, 1))))
	if v256 == int32(37) {
		v263 = v249
		goto L94
	} else {
		goto L101
	}
L100:
	;
	goto L15
L101:
	;
	v260 = v249 + int32(1)
	if v17 != v260 {
		v249 = v260
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	if v14 < int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v272 = v12
	goto L106
L105:
	;
	v272 = v11
	goto L106
L106:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+v263+int32(1))), 0, 1))))
	if v276 != int32(109) {
		goto L15
	} else {
		goto L107
	}
L107:
	;
	v280 = v263 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v280) {
		v301 = v280
		goto L108
	} else {
		goto L109
	}
L108:
	;
	if v17 == v301 {
		goto L15
	} else {
		goto L117
	}
L109:
	;
	if v14 < int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v284 = v12
	goto L112
L111:
	;
	v284 = v11
	goto L112
L112:
	;
	v287 = v280
	goto L113
L113:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+v287)), 0, 1))))
	if v293 == int32(37) {
		v301 = v287
		goto L108
	} else {
		goto L115
	}
L114:
	;
	goto L15
L115:
	;
	v297 = v287 + int32(1)
	if v17 != v297 {
		v287 = v297
		goto L113
	} else {
		goto L116
	}
L116:
	;
	goto L114
L117:
	;
	v307 = int32(1)
	if v14 < int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v312 = v12
	goto L120
L119:
	;
	v312 = v11
	goto L120
L120:
	;
	v313 = v301 + v307 + v312
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	if v314 == int32(121) {
		v329 = v307
		goto L14
	} else {
		goto L121
	}
L121:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	if v317 == int32(89) {
		v329 = v307
		goto L14
	} else {
		goto L122
	}
L122:
	;
	goto L15
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE13do_neg_formatEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
	return
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE16do_decimal_pointEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	return v2
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE16do_positive_signEv(m *base.Module, l0 int32, l1 int32) {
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
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 47, 1))))
	if int32(0) <= v3 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(44))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v14
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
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
func F__ZNKSt3__217moneypunct_bynameIwLb0EE11do_groupingEv(m *base.Module, l0 int32, l1 int32) {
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
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 27, 1))))
	if int32(0) <= v3 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(24))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v14
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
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
func F__ZNKSt3__217moneypunct_bynameIwLb0EE13do_neg_formatEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
	return
}
func F__ZNKSt3__220__move_backward_implINS_17_ClassicAlgPolicyEEclB8ne200100INS_16__deque_iteratorIPhPS5_RS5_PS6_lLl0EEES9_TnNS_9enable_ifIXsr23__is_segmented_iteratorIT_EE5valueEiE4typeELi0EEENS_4pairISB_T0_EESB_SB_SF_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v146 int64
	_ = v146
	var v155 int32
	_ = v155
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int64
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v236 int64
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v309 int64
	_ = v309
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
			v309 = v23
		} else {
			v25 = base.I32_wrap_i64(v19)
			v30 = base.I32_wrap_i64(v23)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
			v33 = v31
			v34 = base.I32_wrap_i64(v16)
			v35 = base.I32_wrap_i64(int64(base.Ui64(v23) >> (uint(int64(32)) % 64)))
			v36 = v30
			for {
				v46 = int32(2)
				v47 = (v34 - v25) >> (uint(v46) % 32)
				v50 = (v35 - v33) >> (uint(v46) % 32)
				if v47 < v50 {
					v52 = v47
				} else {
					v52 = v50
				}
				v54 = v52 << (uint(int32(2)) % 32)
				v55 = v35 - v54
				v56 = v34 - v54
				if v54 == int32(0) {
				} else {
					if v54 == int32(0) {
					} else {
						base.MemoryCopy(m, v55, v56, v54)
					}
				}
				if v56 == v25 {
					break
				} else {
					v78 = v36 - int32(4)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
					v33 = v79
					v34 = v56
					v35 = v79 + int32(4096)
					v36 = v78
					continue
				}
				break
			}
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			if v63+int32(4096) == v55 {
				v68 = v36 + int32(4)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
				v70 = v69
				v71 = v68
			} else {
				v70 = v55
				v71 = v36
			}
			v309 = base.I64_extend_i32_u(v71) | base.I64_extend_i32_u(v70)<<(uint(int64(32))%64)
		}
	} else {
		v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v84 = base.I32_wrap_i64(v16)
		if v83 != v84 {
			v89 = base.I32_wrap_i64(v82)
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
			v92 = v90
			v93 = v84
			v94 = base.I32_wrap_i64(int64(base.Ui64(v82) >> (uint(int64(32)) % 64)))
			v95 = v89
			for {
				v105 = int32(2)
				v106 = (v93 - v83) >> (uint(v105) % 32)
				v109 = (v94 - v92) >> (uint(v105) % 32)
				if v106 < v109 {
					v111 = v106
				} else {
					v111 = v109
				}
				v113 = v111 << (uint(int32(2)) % 32)
				v114 = v94 - v113
				v115 = v93 - v113
				if v113 == int32(0) {
				} else {
					if v113 == int32(0) {
					} else {
						base.MemoryCopy(m, v114, v115, v113)
					}
				}
				if v115 == v83 {
					break
				} else {
					v137 = v95 - int32(4)
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
					v92 = v138
					v93 = v115
					v94 = v138 + int32(4096)
					v95 = v137
					continue
				}
				break
			}
			v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
			if v122+int32(4096) == v114 {
				v127 = v95 + int32(4)
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
				v129 = v128
				v130 = v127
			} else {
				v129 = v114
				v130 = v95
			}
			v146 = base.I64_extend_i32_u(v130) | base.I64_extend_i32_u(v129)<<(uint(int64(32))%64)
		} else {
			v146 = v82
		}
		v155 = v21 - int32(4)
		if v20 != v155 {
			v162 = v146
			v164 = v155
			for {
				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
				v176 = base.I32_wrap_i64(v162)
				v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
				v179 = v177
				v180 = v170 + int32(4096)
				v181 = base.I32_wrap_i64(int64(base.Ui64(v162) >> (uint(int64(32)) % 64)))
				v182 = v176
				for {
					v192 = int32(2)
					v193 = (v180 - v170) >> (uint(v192) % 32)
					v196 = (v181 - v179) >> (uint(v192) % 32)
					if v193 < v196 {
						v198 = v193
					} else {
						v198 = v196
					}
					v200 = v198 << (uint(int32(2)) % 32)
					v201 = v181 - v200
					v202 = v180 - v200
					if v200 == int32(0) {
					} else {
						if v200 == int32(0) {
						} else {
							base.MemoryCopy(m, v201, v202, v200)
						}
					}
					if v202 == v170 {
						break
					} else {
						v227 = v182 - int32(4)
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
						v179 = v228
						v180 = v202
						v181 = v228 + int32(4096)
						v182 = v227
						continue
					}
					break
				}
				v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
				if v209+int32(4096) == v201 {
					v214 = v182 + int32(4)
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
					v216 = v215
					v217 = v214
				} else {
					v216 = v201
					v217 = v182
				}
				v222 = base.I64_extend_i32_u(v217) | base.I64_extend_i32_u(v216)<<(uint(int64(32))%64)
				v224 = v164 - int32(4)
				if v224 != v20 {
					v162 = v222
					v164 = v224
					continue
				} else {
					break
				}
				break
			}
			v236 = v222
			v238 = v224
		} else {
			v236 = v146
			v238 = v155
		}
		v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
		v246 = v244 + int32(4096)
		v247 = base.I32_wrap_i64(v19)
		if v246 == v247 {
			v309 = v236
		} else {
			v252 = base.I32_wrap_i64(v236)
			v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
			v255 = v253
			v256 = v246
			v257 = base.I32_wrap_i64(int64(base.Ui64(v236) >> (uint(int64(32)) % 64)))
			v258 = v252
			for {
				v268 = int32(2)
				v269 = (v256 - v247) >> (uint(v268) % 32)
				v272 = (v257 - v255) >> (uint(v268) % 32)
				if v269 < v272 {
					v274 = v269
				} else {
					v274 = v272
				}
				v276 = v274 << (uint(int32(2)) % 32)
				v277 = v257 - v276
				v278 = v256 - v276
				if v276 == int32(0) {
				} else {
					if v276 == int32(0) {
					} else {
						base.MemoryCopy(m, v277, v278, v276)
					}
				}
				if v278 == v247 {
					break
				} else {
					v300 = v258 - int32(4)
					v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
					v255 = v301
					v256 = v278
					v257 = v301 + int32(4096)
					v258 = v300
					continue
				}
				break
			}
			v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
			if v285+int32(4096) == v277 {
				v290 = v258 + int32(4)
				v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
				v292 = v291
				v293 = v290
			} else {
				v292 = v277
				v293 = v258
			}
			v309 = base.I64_extend_i32_u(v293) | base.I64_extend_i32_u(v292)<<(uint(int64(32))%64)
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v309
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v14
	return
}
func F__ZNKSt3__220__time_get_c_storageIwE3__XEv(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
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
	v5 = base.AtomicLoad32_8u(m, int32(27462692), int32(0))
	if v5&int32(1) != 0 {
		return int32(27462680)
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27462692))
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				return int32(27462680)
			} else {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m, int32(27462680), int32(16501560))
				v18 = m.ExcPending
				if v18 != 0 {
					v19 = int32(m.ExcTag)
					v20 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v2
					F___cxa_guard_abort(m, int32(27462692))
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
					F___cxa_atexit(m, int32(6979))
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						F___cxa_guard_release(m, int32(27462692))
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return int32(27462680)
						}
					}
				}
			}
		}
	}
}
func F__ZNKSt3__220__time_get_c_storageIwE3__cEv(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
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
	v5 = base.AtomicLoad32_8u(m, int32(27462724), int32(0))
	if v5&int32(1) != 0 {
		return int32(27462712)
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27462724))
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				return int32(27462712)
			} else {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m, int32(27462712), int32(16501596))
				v18 = m.ExcPending
				if v18 != 0 {
					v19 = int32(m.ExcTag)
					v20 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v2
					F___cxa_guard_abort(m, int32(27462724))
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
					F___cxa_atexit(m, int32(6981))
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						F___cxa_guard_release(m, int32(27462724))
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return int32(27462712)
						}
					}
				}
			}
		}
	}
}
func F__ZNKSt3__223__system_error_category23default_error_conditionEi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18126556)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	return
}
func F__ZNKSt3__224__generic_error_category4nameEv(m *base.Module, l0 int32) int32 {
	return int32(8699282)
}
func F__ZNKSt3__224__generic_error_category7messageEi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v5 int32
	_ = v5
	F__ZNKSt3__212__do_message7messageEi(m, l0, l2)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F__ZNKSt3__25ctypeIcE9do_narrowEPKcS3_cPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	if l1 == l2 {
		return l1
	} else {
		v12 = (l2 - l1) & int32(3)
		if v12 == int32(0) {
			v33 = l1
			v37 = l4
		} else {
			v15 = l1
			v19 = l4
			v20 = v12
			for {
				v22 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
				if v22 < int32(0) {
					v25 = l3
				} else {
					v25 = v22
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v25)
				v27 = int32(1)
				v28 = v19 + v27
				v30 = v15 + v27
				v32 = v20 - v27
				if v32 != 0 {
					v15 = v30
					v19 = v28
					v20 = v32
					continue
				} else {
					break
				}
				break
			}
			v33 = v30
			v37 = v28
		}
		if base.Ui32(l1-l2) <= base.Ui32(int32(-4)) {
			v43 = v33
			v47 = v37
			for {
				v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
				if v50 < int32(0) {
					v53 = l3
				} else {
					v53 = v50
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v53)
				v55 = int32(1)
				v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v55)), 0, 1))))
				if v59 < int32(0) {
					v62 = l3
				} else {
					v62 = v59
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v55)), 0, 1))) = uint8(v62)
				v64 = int32(2)
				v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v64)), 0, 1))))
				if v68 < int32(0) {
					v71 = l3
				} else {
					v71 = v68
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v64)), 0, 1))) = uint8(v71)
				v73 = int32(3)
				v77 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v73)), 0, 1))))
				if v77 < int32(0) {
					v80 = l3
				} else {
					v80 = v77
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v73)), 0, 1))) = uint8(v80)
				v82 = int32(4)
				v85 = v43 + v82
				if v85 != l2 {
					v43 = v85
					v47 = v47 + v82
					continue
				} else {
					break
				}
				break
			}
			v87 = v85
		} else {
			v87 = v33
		}
		return v87
	}
}
func F__ZNKSt3__25ctypeIwE10do_tolowerEw(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.Ui32(l1) <= base.Ui32(int32(127)) {
		v6 = m.G0
		v9 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
		if v9&int32(1) != 0 {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
			if base.Ui32(l1-int32(65)) < base.Ui32(int32(26)) {
				v44 = l1 + int32(32)
			} else {
				v44 = l1
			}
			v47 = v44
			return v47
		} else {
			v13 = F___cxa_guard_acquire(m, int32(27462348))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
					if base.Ui32(l1-int32(65)) < base.Ui32(int32(26)) {
						v44 = l1 + int32(32)
					} else {
						v44 = l1
					}
					v47 = v44
					return v47
				} else {
					v20 = F___newlocale(m, int32(8796173))
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						v22 = int32(m.ExcTag)
						v23 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						F___cxa_guard_abort(m, int32(27462348))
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
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v20
						F___cxa_guard_release(m, int32(27462348))
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
							if base.Ui32(l1-int32(65)) < base.Ui32(int32(26)) {
								v44 = l1 + int32(32)
							} else {
								v44 = l1
							}
							v47 = v44
							return v47
						}
					}
				}
			}
		}
	} else {
		v47 = l1
		return v47
	}
}
func F__ZNKSt3__27codecvtIDsc11__mbstate_tE6do_outERS1_PKDsS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v283 int32
	_ = v283
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = v11 + int32(12)
	v16 = v11 + int32(8)
	v17 = int32(1114111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	goto L3
L1:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v297
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v299
	m.G0 = v11 + int32(16)
	return v296
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(l2) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v296 = v283
	goto L1
L9:
	;
	v50 = l2
	goto L12
L10:
	;
	goto L11
L11:
	;
	v283 = int32(0)
	goto L8
L12:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	if base.Ui32(v17) < base.Ui32(v60) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v296 = int32(2)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v60) <= base.Ui32(int32(127)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v262 = v260 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v262
	if base.Ui32(v262) < base.Ui32(l3) {
		v50 = v262
		goto L12
	} else {
		goto L51
	}
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v66 <= int32(0) {
		v283 = int32(1)
		goto L8
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v60) <= base.Ui32(int32(2047)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v66 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v60)
	goto L17
L22:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v76 < int32(2) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v60) <= base.Ui32(int32(55295)) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v296 = int32(1)
	goto L1
L26:
	;
	goto L27
L27:
	;
	v81 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v76 + v81
	v87 = int32(base.Ui32(v60)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v87)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v89 + v81
	v96 = v60&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v96)
	goto L17
L28:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v100 < int32(3) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v60) <= base.Ui32(int32(56319)) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v296 = int32(1)
	goto L1
L32:
	;
	goto L33
L33:
	;
	v105 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v100 + v105
	v111 = int32(base.Ui32(v60)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v111)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v113 + v105
	v119 = int32(63)
	v121 = int32(128)
	v122 = int32(base.Ui32(v60)>>(uint(int32(6))%32))&v119 | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v122)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v124 + v105
	v131 = v60&v119 | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v131)
	goto L17
L34:
	;
	v135 = int32(1)
	if l3-v50 < int32(3) {
		v283 = v135
		goto L8
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(v60) < base.Ui32(int32(57344)) {
		goto L45
	} else {
		goto L46
	}
L37:
	;
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 2))))
	if v139&int32(64512) != int32(56320) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v296 = int32(2)
	goto L1
L39:
	;
	goto L40
L40:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v145 < int32(4) {
		v283 = v135
		goto L8
	} else {
		goto L41
	}
L41:
	;
	v151 = int32(10)
	v156 = v60 & int32(960)
	if base.Ui32(v17) < base.Ui32(v139&int32(1023)|(v60<<(uint(v151)%32)&int32(64512)|v156<<(uint(v151)%32))+int32(65536)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v296 = int32(2)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v165 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v50 + v165
	v168 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v145 + v168
	v171 = int32(6)
	v174 = int32(base.Ui32(v156)>>(uint(v171)%32)) + v168
	v178 = int32(base.Ui32(v174)>>(uint(v165)%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))) = uint8(v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v180 + v168
	v184 = int32(4)
	v186 = int32(48)
	v190 = int32(15)
	v193 = int32(128)
	v194 = v174<<(uint(v184)%32)&v186 | int32(base.Ui32(v60)>>(uint(v165)%32))&v190 | v193
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v194)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v196 + v168
	v210 = int32(base.Ui32(v139)>>(uint(v171)%32))&v190 | v60<<(uint(v184)%32)&v186 | v193
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v210)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v212 + v168
	v219 = v139&int32(63) | v193
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v219)
	goto L17
L45:
	;
	v296 = int32(2)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v224 < int32(3) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v296 = int32(1)
	goto L1
L49:
	;
	goto L50
L50:
	;
	v229 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v224 + v229
	v235 = int32(base.Ui32(v60)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))) = uint8(v235)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v237 + v229
	v244 = int32(base.Ui32(v60)>>(uint(int32(6))%32)) & int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v244)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v246 + v229
	v253 = v60&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v253)
	goto L17
L51:
	;
	goto L13
}
func F__ZNKSt3__27codecvtIcc11__mbstate_tE10do_unshiftERS1_PcS4_RS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2
	return int32(3)
}
func F__ZNKSt3__27codecvtIwc11__mbstate_tE10do_unshiftERS1_PcS4_RS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v33 int32
	_ = v33
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v14 != 0 {
		if v14 == int32(-1) {
			v22 = int32(18769992)
		} else {
			v22 = v14
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v22
	} else {
	}
	v24 = int32(-1)
	if v17 != 0 {
		v26 = v17
	} else {
		v26 = v24
	}
	if v26 == int32(18769992) {
		v29 = v24
	} else {
		v29 = v26
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v29
	v32 = v11 + int32(8)
	v33 = int32(0)
	if v32 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v33)
		v126 = int32(1)
	} else {
		v126 = int32(1)
	}
	if v29 != 0 {
		v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
		if v29 != 0 {
			if v29 == int32(-1) {
				v137 = int32(18769992)
			} else {
				v137 = v29
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v137
		} else {
		}
	} else {
	}
	v148 = int32(2)
	if base.Ui32(v126+int32(1)) < base.Ui32(v148) {
		v252 = v148
	} else {
		v153 = int32(1)
		v155 = v126 - v153
		v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if base.Ui32(l3-v156) < base.Ui32(v155) {
			v252 = v153
		} else {
			v159 = int32(0)
			if v155 == v159 {
				v252 = v159
			} else {
				v165 = v155 & int32(3)
				if v165 == int32(0) {
					v195 = v11 + int32(8)
					v199 = v155
				} else {
					v175 = v165
					v177 = v11 + int32(8)
					for {
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v184 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v183 + v184
						v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))) = uint8(v187)
						v190 = v177 + v184
						v192 = v175 - v184
						if v192 != 0 {
							v175 = v192
							v177 = v190
							continue
						} else {
							break
						}
						break
					}
					v195 = v190
					v199 = v165 ^ int32(-1) + v126
				}
				if base.Ui32(v126-int32(2)) < base.Ui32(int32(3)) {
					v252 = v159
				} else {
					v205 = v195
					v209 = v199
					for {
						v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v213 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v212 + v213
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v211)
						v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v213)), 0, 1))))
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v220 + v213
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))) = uint8(v219)
						v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(2))), 0, 1))))
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228 + v213
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v227)
						v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(3))), 0, 1))))
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v236 + v213
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v235)
						v241 = int32(4)
						v244 = v209 - v241
						if v244 != 0 {
							v205 = v205 + v241
							v209 = v244
							continue
						} else {
							break
						}
						break
					}
					v252 = v159
				}
			}
		}
	}
	m.G0 = v11 + int32(16)
	return v252
}
func F__ZNKSt3__27collateIwE10do_compareEPKwS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	if l3 != l4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v37
L2:
	;
	v10 = l1
	v12 = l3
	goto L5
L3:
	;
	v30 = l1
	goto L4
L4:
	;
	v37 = base.B2i32(v30 != l2)
	goto L1
L5:
	;
	v16 = int32(-1)
	if v10 == l2 {
		v37 = v16
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v30 = v25
	goto L4
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v18 < v19 {
		v37 = v16
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v19 < v18 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(1)
L10:
	;
	goto L11
L11:
	;
	v24 = int32(4)
	v25 = v10 + v24
	v27 = v12 + v24
	if v27 != l4 {
		v10 = v25
		v12 = v27
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L6
}
func F__ZNKSt3__27collateIwE7do_hashEPKwS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v4 = int32(0)
	if l1 != l2 {
		v7 = v4
		v8 = l1
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v12 = int32(4)
			v14 = v11 + v7<<(uint(v12)%32)
			v16 = v14 & int32(-268435456)
			v20 = int32(base.Ui32(v16)>>(uint(int32(24))%32)) | v16 ^ v14
			v22 = v8 + v12
			if v22 != l2 {
				v7 = v20
				v8 = v22
				continue
			} else {
				break
			}
			break
		}
		v24 = v20
	} else {
		v24 = v4
	}
	return v24
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v543 int64
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v560 int64
	_ = v560
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v587 int64
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v604 int64
	_ = v604
	v12 = m.G0
	v14 = v12 - int32(224)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v18 = v16 & int32(74)
	switch v18 {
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
	F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc(m, v14+int32(208), l3, v14+int32(223))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v25 = int32(10)
	goto L1
L3:
	;
	if v18 == int32(64) {
		v25 = int32(8)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v25 = int32(0)
	goto L1
L5:
	;
	v25 = int32(16)
	goto L1
L6:
	;
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(200))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 8))) = int64(0)
	goto L11
L9:
	;
	v572 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v572 < int32(0) {
		goto L190
	} else {
		goto L191
	}
L10:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v567 | int32(2)
	goto L9
L11:
	;
	v44 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), int32(10), int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v500^base.B2i32(v511 == int32(-1)) != 0 {
		goto L9
	} else {
		goto L189
	}
L13:
	;
	v524 = int32(m.ExcTag)
	v525 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v528 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v528 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v49 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v52 = v46
	goto L17
L16:
	;
	v52 = v14 + int32(192)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
	v60 = l1
	v61 = l2
	v62 = v52
	goto L18
L18:
	;
	if v60 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v317 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v317 < int32(0) {
		goto L118
	} else {
		goto L119
	}
L20:
	;
	if v61 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v86 = int32(1)
	v87 = int32(0)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v74 != v75 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v86 = int32(0)
	v87 = v60
	goto L20
L25:
	;
	goto L26
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 36, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v84 = base.B2i32(v81 == int32(-1))
	if v81 == int32(-1) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v85 = int32(0)
	goto L30
L29:
	;
	v85 = v60
	goto L30
L30:
	;
	v86 = v84
	v87 = v85
	goto L20
L31:
	;
	goto L19
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v111 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v90 = int32(0)
	if v86 == v90 {
		v107 = v90
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	if v93 != v94 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v311 = v90
	v312 = v62
	goto L31
L37:
	;
	if v86 == int32(0) {
		v311 = v61
		v312 = v62
		goto L31
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L13
	} else {
		goto L41
	}
L40:
	;
	v107 = v61
	goto L32
L41:
	;
	v104 = base.B2i32(v101 == int32(-1))
	if v101 == int32(-1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v105 = int32(0)
	goto L44
L43:
	;
	v105 = v61
	goto L44
L44:
	;
	if v86 == v104 {
		v311 = v105
		v312 = v62
		goto L31
	} else {
		goto L45
	}
L45:
	;
	v107 = v105
	goto L32
L46:
	;
	v114 = v110
	goto L48
L47:
	;
	v114 = v111
	goto L48
L48:
	;
	if v109 == v62+v114 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if int32(0) < v114 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v181 = v62
	goto L51
L51:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v184 == v185 {
		goto L80
	} else {
		goto L81
	}
L52:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v144 = v140&int32(2147483647) - int32(1)
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	v148 = base.B2i32(v146 < int32(0))
	if v146 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L53:
	;
	v122 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v114, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L13
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v125 = v114 << (uint(int32(1)) % 32)
	if v111 < int32(0) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L52
L57:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v135)), 0, 1))) = uint8(v137)
	goto L52
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v125
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v135 = v129
	goto L57
L59:
	;
	goto L60
L60:
	;
	v131 = v125 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v131)
	v135 = v14 + int32(192)
	goto L57
L61:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v174 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v174 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L62:
	;
	v149 = v144
	goto L64
L63:
	;
	v149 = int32(10)
	goto L64
L64:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	if v146 < int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v151 = v150
	goto L67
L66:
	;
	v151 = v146
	goto L67
L67:
	;
	if base.Ui32(v151) < base.Ui32(v149) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v157 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v149-v151, int32(0))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L13
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	if v146 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L61
L72:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v149)), 0, 1))) = uint8(v169)
	goto L61
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v144
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v167 = v162
	goto L72
L74:
	;
	goto L75
L75:
	;
	v163 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v163)
	v167 = v14 + int32(192)
	goto L72
L76:
	;
	v177 = v171
	goto L78
L77:
	;
	v177 = v14 + int32(192)
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v177 + v114
	v181 = v177
	goto L51
L79:
	;
	v193 = base.I32_extend8_s(v192)
	v195 = v14 + int32(188)
	v197 = v14 + int32(8)
	v198 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 223, 1))))
	v200 = v14 + int32(208)
	v204 = v14 + int32(12)
	v205 = int32(16499664)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	if v208 != v181 {
		goto L86
	} else {
		goto L87
	}
L80:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L13
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	v192 = v191
	goto L79
L83:
	;
	v192 = v189
	goto L79
L84:
	;
	if v299 != 0 {
		v311 = v107
		v312 = v181
		goto L31
	} else {
		goto L112
	}
L85:
	;
	v292 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v292
	v299 = v292
	goto L84
L86:
	;
	if v193 != v198 {
		goto L93
	} else {
		goto L94
	}
L87:
	;
	v211 = v193 & int32(255)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499664, 24, 1))))
	if v211 == v212 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v218 = int32(43)
	goto L90
L89:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499664, 25, 1))))
	if v211 != v215 {
		goto L86
	} else {
		goto L91
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v218)
	goto L85
L91:
	;
	v218 = int32(45)
	goto L90
L92:
	;
	v299 = v287
	goto L84
L93:
	;
	v243 = int32(-1)
	v245 = F_memchr(m, v205, v193, int32(26))
	mBase = m.M
	if v245 != 0 {
		goto L100
	} else {
		goto L101
	}
L94:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
	v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 11, 1))))
	if v226 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v229 = v225
	goto L97
L96:
	;
	v229 = v226
	goto L97
L97:
	;
	if v229 == int32(0) {
		goto L93
	} else {
		goto L98
	}
L98:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	if int32(159) < v233-(v14+int32(16)) {
		v287 = int32(0)
		goto L92
	} else {
		goto L99
	}
L99:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v233 + int32(4)
	goto L85
L100:
	;
	v248 = v245
	goto L102
L101:
	;
	v248 = int32(16499690)
	goto L102
L102:
	;
	v249 = v248 - v205
	if int32(23) < v249 {
		v287 = v243
		goto L92
	} else {
		goto L103
	}
L103:
	;
	switch v25 - int32(8) {
	case 0, 2:
		goto L105
	default:
		goto L104
	case 8:
		goto L106
	}
L104:
	;
	v274 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + v274
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(16499664))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v279)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v281 + v274
	v287 = int32(0)
	goto L92
L105:
	;
	if v25 <= v249 {
		v287 = v243
		goto L92
	} else {
		goto L111
	}
L106:
	;
	if v249 < int32(22) {
		goto L104
	} else {
		goto L107
	}
L107:
	;
	if v181 == v208 {
		v287 = v243
		goto L92
	} else {
		goto L108
	}
L108:
	;
	if int32(2) < v208-v181 {
		v287 = v243
		goto L92
	} else {
		goto L109
	}
L109:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208-int32(1))), 0, 1))))
	if v262 != int32(48) {
		v287 = v243
		goto L92
	} else {
		goto L110
	}
L110:
	;
	v265 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + int32(1)
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16499664, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v270)
	v299 = v265
	goto L84
L111:
	;
	goto L104
L112:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v300 == v301 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 40, 4)))
	v305 = m.T0[v304].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L13
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v300 + int32(1)
	v60 = v87
	v61 = v107
	v62 = v181
	goto L18
L116:
	;
	v60 = v87
	v61 = v107
	v62 = v181
	goto L18
L117:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v336 = F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji(m, v312, v335, l4, v25)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L13
	} else {
		goto L123
	}
L118:
	;
	v320 = v316
	goto L120
L119:
	;
	v320 = v317
	goto L120
L120:
	;
	if v320 == int32(0) {
		goto L117
	} else {
		goto L121
	}
L121:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if int32(159) < v323-(v14+int32(16)) {
		goto L117
	} else {
		goto L122
	}
L122:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v323 + int32(4)
	goto L117
L123:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v336
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v340-(v14+int32(16)) < int32(5) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if v87 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L125:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v347 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v347 < int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v350 = v346
	goto L128
L127:
	;
	v350 = v347
	goto L128
L128:
	;
	if v350 == int32(0) {
		goto L124
	} else {
		goto L129
	}
L129:
	;
	v354 = v340 - int32(4)
	if v14+int32(16) == v340 {
		v384 = v347
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v400 = base.B2i32(base.I32_extend8_s(v384) < int32(0))
	if base.I32_extend8_s(v384) < int32(0) {
		goto L136
	} else {
		goto L137
	}
L131:
	;
	if base.Ui32(v354) <= base.Ui32(v14+int32(16)) {
		v384 = v347
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v363 = v354
	v366 = v14 + int32(16)
	goto L133
L133:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4))) = v374
	v378 = int32(4)
	v379 = v366 + v378
	v381 = v363 - v378
	if base.Ui32(v379) < base.Ui32(v381) {
		v363 = v381
		v366 = v379
		goto L133
	} else {
		goto L135
	}
L134:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	v384 = v383
	goto L130
L135:
	;
	goto L134
L136:
	;
	v401 = v395
	goto L138
L137:
	;
	v401 = v14 + int32(208)
	goto L138
L138:
	;
	if base.Ui32(v14+int32(16)) < base.Ui32(v354) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L124
L140:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	if base.I32_extend8_s(v384) < int32(0) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v442 = v401
	goto L142
L142:
	;
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v450-int32(1))&int32(255)) {
		goto L124
	} else {
		goto L153
	}
L143:
	;
	v408 = v405
	goto L145
L144:
	;
	v408 = v384 & int32(255)
	goto L145
L145:
	;
	v412 = v14 + int32(16)
	v415 = v401
	goto L146
L146:
	;
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	if base.Ui32((v423-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v442 = v435
	goto L142
L148:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v430 != v423 {
		goto L139
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v435 = v415 + base.B2i32(int32(1) < v401+v408-v415)
	v437 = v412 + int32(4)
	if base.Ui32(v437) < base.Ui32(v354) {
		v412 = v437
		v415 = v435
		goto L146
	} else {
		goto L152
	}
L151:
	;
	goto L150
L152:
	;
	goto L147
L153:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	if base.Ui32(v457-int32(1)) < base.Ui32(v450) {
		goto L124
	} else {
		goto L154
	}
L154:
	;
	goto L139
L155:
	;
	if v311 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L156:
	;
	v500 = int32(1)
	v501 = int32(0)
	goto L155
L157:
	;
	goto L158
L158:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v488 != v489 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v500 = int32(0)
	v501 = v87
	goto L155
L160:
	;
	goto L161
L161:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 36, 4)))
	v495 = m.T0[v494].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L13
	} else {
		goto L162
	}
L162:
	;
	v498 = base.B2i32(v495 == int32(-1))
	if v495 == int32(-1) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v499 = int32(0)
	goto L165
L164:
	;
	v499 = v87
	goto L165
L165:
	;
	v500 = v498
	v501 = v499
	goto L155
L166:
	;
	if v500 != 0 {
		goto L10
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	if v504 != v505 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	goto L9
L170:
	;
	if v500 == int32(0) {
		goto L10
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 36, 4)))
	v511 = m.T0[v510].(func(*base.Module, int32) int32)(m, v311)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L13
	} else {
		goto L174
	}
L173:
	;
	goto L9
L174:
	;
	goto L12
L175:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v532 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	goto L177
L177:
	;
	v545 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v545 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	goto L177
L179:
	;
	F_dlfree(m, v532)
	mBase = m.M
	goto L178
L180:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v536 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v540 = F_malloc_usable_size(m, v532)
	mBase = m.M
	v543 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v540))
	goto L179
L182:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v549 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	{
		m.ExcTag = uint32(v524)
		m.ExcVals[0] = uint64(v525)
		m.ExcPending = 1
	}
	goto L7
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v549)
	mBase = m.M
	goto L185
L187:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v553 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v557 = F_malloc_usable_size(m, v549)
	mBase = m.M
	v560 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v557))
	goto L186
L189:
	;
	goto L10
L190:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v576 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L191:
	;
	goto L192
L192:
	;
	v589 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v589 < int32(0) {
		goto L197
	} else {
		goto L198
	}
L193:
	;
	goto L192
L194:
	;
	F_dlfree(m, v576)
	mBase = m.M
	goto L193
L195:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v580 == int32(0) {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	v584 = F_malloc_usable_size(m, v576)
	mBase = m.M
	v587 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v584))
	goto L194
L197:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v593 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	goto L199
L199:
	;
	m.G0 = v14 + int32(224)
	return v501
L200:
	;
	goto L199
L201:
	;
	F_dlfree(m, v593)
	mBase = m.M
	goto L200
L202:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v597 == int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v601 = F_malloc_usable_size(m, v593)
	mBase = m.M
	v604 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v601))
	goto L201
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v543 int64
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v560 int64
	_ = v560
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v587 int64
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v604 int64
	_ = v604
	v12 = m.G0
	v14 = v12 - int32(224)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v18 = v16 & int32(74)
	switch v18 {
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
	F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc(m, v14+int32(208), l3, v14+int32(223))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v25 = int32(10)
	goto L1
L3:
	;
	if v18 == int32(64) {
		v25 = int32(8)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v25 = int32(0)
	goto L1
L5:
	;
	v25 = int32(16)
	goto L1
L6:
	;
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(200))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 8))) = int64(0)
	goto L11
L9:
	;
	v572 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v572 < int32(0) {
		goto L190
	} else {
		goto L191
	}
L10:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v567 | int32(2)
	goto L9
L11:
	;
	v44 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), int32(10), int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v500^base.B2i32(v511 == int32(-1)) != 0 {
		goto L9
	} else {
		goto L189
	}
L13:
	;
	v524 = int32(m.ExcTag)
	v525 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v528 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v528 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v49 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v52 = v46
	goto L17
L16:
	;
	v52 = v14 + int32(192)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
	v60 = l1
	v61 = l2
	v62 = v52
	goto L18
L18:
	;
	if v60 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v317 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v317 < int32(0) {
		goto L118
	} else {
		goto L119
	}
L20:
	;
	if v61 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v86 = int32(1)
	v87 = int32(0)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v74 != v75 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v86 = int32(0)
	v87 = v60
	goto L20
L25:
	;
	goto L26
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 36, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v84 = base.B2i32(v81 == int32(-1))
	if v81 == int32(-1) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v85 = int32(0)
	goto L30
L29:
	;
	v85 = v60
	goto L30
L30:
	;
	v86 = v84
	v87 = v85
	goto L20
L31:
	;
	goto L19
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v111 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v90 = int32(0)
	if v86 == v90 {
		v107 = v90
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	if v93 != v94 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v311 = v90
	v312 = v62
	goto L31
L37:
	;
	if v86 == int32(0) {
		v311 = v61
		v312 = v62
		goto L31
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L13
	} else {
		goto L41
	}
L40:
	;
	v107 = v61
	goto L32
L41:
	;
	v104 = base.B2i32(v101 == int32(-1))
	if v101 == int32(-1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v105 = int32(0)
	goto L44
L43:
	;
	v105 = v61
	goto L44
L44:
	;
	if v86 == v104 {
		v311 = v105
		v312 = v62
		goto L31
	} else {
		goto L45
	}
L45:
	;
	v107 = v105
	goto L32
L46:
	;
	v114 = v110
	goto L48
L47:
	;
	v114 = v111
	goto L48
L48:
	;
	if v109 == v62+v114 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if int32(0) < v114 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v181 = v62
	goto L51
L51:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v184 == v185 {
		goto L80
	} else {
		goto L81
	}
L52:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v144 = v140&int32(2147483647) - int32(1)
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	v148 = base.B2i32(v146 < int32(0))
	if v146 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L53:
	;
	v122 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v114, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L13
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v125 = v114 << (uint(int32(1)) % 32)
	if v111 < int32(0) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L52
L57:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v135)), 0, 1))) = uint8(v137)
	goto L52
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v125
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v135 = v129
	goto L57
L59:
	;
	goto L60
L60:
	;
	v131 = v125 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v131)
	v135 = v14 + int32(192)
	goto L57
L61:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v174 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v174 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L62:
	;
	v149 = v144
	goto L64
L63:
	;
	v149 = int32(10)
	goto L64
L64:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	if v146 < int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v151 = v150
	goto L67
L66:
	;
	v151 = v146
	goto L67
L67:
	;
	if base.Ui32(v151) < base.Ui32(v149) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v157 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v149-v151, int32(0))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L13
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	if v146 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L61
L72:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v149)), 0, 1))) = uint8(v169)
	goto L61
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v144
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v167 = v162
	goto L72
L74:
	;
	goto L75
L75:
	;
	v163 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v163)
	v167 = v14 + int32(192)
	goto L72
L76:
	;
	v177 = v171
	goto L78
L77:
	;
	v177 = v14 + int32(192)
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v177 + v114
	v181 = v177
	goto L51
L79:
	;
	v193 = base.I32_extend8_s(v192)
	v195 = v14 + int32(188)
	v197 = v14 + int32(8)
	v198 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 223, 1))))
	v200 = v14 + int32(208)
	v204 = v14 + int32(12)
	v205 = int32(16499664)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	if v208 != v181 {
		goto L86
	} else {
		goto L87
	}
L80:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L13
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	v192 = v191
	goto L79
L83:
	;
	v192 = v189
	goto L79
L84:
	;
	if v299 != 0 {
		v311 = v107
		v312 = v181
		goto L31
	} else {
		goto L112
	}
L85:
	;
	v292 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v292
	v299 = v292
	goto L84
L86:
	;
	if v193 != v198 {
		goto L93
	} else {
		goto L94
	}
L87:
	;
	v211 = v193 & int32(255)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499664, 24, 1))))
	if v211 == v212 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v218 = int32(43)
	goto L90
L89:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499664, 25, 1))))
	if v211 != v215 {
		goto L86
	} else {
		goto L91
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v218)
	goto L85
L91:
	;
	v218 = int32(45)
	goto L90
L92:
	;
	v299 = v287
	goto L84
L93:
	;
	v243 = int32(-1)
	v245 = F_memchr(m, v205, v193, int32(26))
	mBase = m.M
	if v245 != 0 {
		goto L100
	} else {
		goto L101
	}
L94:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
	v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 11, 1))))
	if v226 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v229 = v225
	goto L97
L96:
	;
	v229 = v226
	goto L97
L97:
	;
	if v229 == int32(0) {
		goto L93
	} else {
		goto L98
	}
L98:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	if int32(159) < v233-(v14+int32(16)) {
		v287 = int32(0)
		goto L92
	} else {
		goto L99
	}
L99:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v233 + int32(4)
	goto L85
L100:
	;
	v248 = v245
	goto L102
L101:
	;
	v248 = int32(16499690)
	goto L102
L102:
	;
	v249 = v248 - v205
	if int32(23) < v249 {
		v287 = v243
		goto L92
	} else {
		goto L103
	}
L103:
	;
	switch v25 - int32(8) {
	case 0, 2:
		goto L105
	default:
		goto L104
	case 8:
		goto L106
	}
L104:
	;
	v274 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + v274
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(16499664))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v279)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v281 + v274
	v287 = int32(0)
	goto L92
L105:
	;
	if v25 <= v249 {
		v287 = v243
		goto L92
	} else {
		goto L111
	}
L106:
	;
	if v249 < int32(22) {
		goto L104
	} else {
		goto L107
	}
L107:
	;
	if v181 == v208 {
		v287 = v243
		goto L92
	} else {
		goto L108
	}
L108:
	;
	if int32(2) < v208-v181 {
		v287 = v243
		goto L92
	} else {
		goto L109
	}
L109:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208-int32(1))), 0, 1))))
	if v262 != int32(48) {
		v287 = v243
		goto L92
	} else {
		goto L110
	}
L110:
	;
	v265 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + int32(1)
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16499664, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v270)
	v299 = v265
	goto L84
L111:
	;
	goto L104
L112:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v300 == v301 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 40, 4)))
	v305 = m.T0[v304].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L13
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v300 + int32(1)
	v60 = v87
	v61 = v107
	v62 = v181
	goto L18
L116:
	;
	v60 = v87
	v61 = v107
	v62 = v181
	goto L18
L117:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v336 = F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji(m, v312, v335, l4, v25)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L13
	} else {
		goto L123
	}
L118:
	;
	v320 = v316
	goto L120
L119:
	;
	v320 = v317
	goto L120
L120:
	;
	if v320 == int32(0) {
		goto L117
	} else {
		goto L121
	}
L121:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if int32(159) < v323-(v14+int32(16)) {
		goto L117
	} else {
		goto L122
	}
L122:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v323 + int32(4)
	goto L117
L123:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v336)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v340-(v14+int32(16)) < int32(5) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if v87 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L125:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v347 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v347 < int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v350 = v346
	goto L128
L127:
	;
	v350 = v347
	goto L128
L128:
	;
	if v350 == int32(0) {
		goto L124
	} else {
		goto L129
	}
L129:
	;
	v354 = v340 - int32(4)
	if v14+int32(16) == v340 {
		v384 = v347
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v400 = base.B2i32(base.I32_extend8_s(v384) < int32(0))
	if base.I32_extend8_s(v384) < int32(0) {
		goto L136
	} else {
		goto L137
	}
L131:
	;
	if base.Ui32(v354) <= base.Ui32(v14+int32(16)) {
		v384 = v347
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v363 = v354
	v366 = v14 + int32(16)
	goto L133
L133:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4))) = v374
	v378 = int32(4)
	v379 = v366 + v378
	v381 = v363 - v378
	if base.Ui32(v379) < base.Ui32(v381) {
		v363 = v381
		v366 = v379
		goto L133
	} else {
		goto L135
	}
L134:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	v384 = v383
	goto L130
L135:
	;
	goto L134
L136:
	;
	v401 = v395
	goto L138
L137:
	;
	v401 = v14 + int32(208)
	goto L138
L138:
	;
	if base.Ui32(v14+int32(16)) < base.Ui32(v354) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L124
L140:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	if base.I32_extend8_s(v384) < int32(0) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v442 = v401
	goto L142
L142:
	;
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v450-int32(1))&int32(255)) {
		goto L124
	} else {
		goto L153
	}
L143:
	;
	v408 = v405
	goto L145
L144:
	;
	v408 = v384 & int32(255)
	goto L145
L145:
	;
	v412 = v14 + int32(16)
	v415 = v401
	goto L146
L146:
	;
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	if base.Ui32((v423-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v442 = v435
	goto L142
L148:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v430 != v423 {
		goto L139
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v435 = v415 + base.B2i32(int32(1) < v401+v408-v415)
	v437 = v412 + int32(4)
	if base.Ui32(v437) < base.Ui32(v354) {
		v412 = v437
		v415 = v435
		goto L146
	} else {
		goto L152
	}
L151:
	;
	goto L150
L152:
	;
	goto L147
L153:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	if base.Ui32(v457-int32(1)) < base.Ui32(v450) {
		goto L124
	} else {
		goto L154
	}
L154:
	;
	goto L139
L155:
	;
	if v311 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L156:
	;
	v500 = int32(1)
	v501 = int32(0)
	goto L155
L157:
	;
	goto L158
L158:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v488 != v489 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v500 = int32(0)
	v501 = v87
	goto L155
L160:
	;
	goto L161
L161:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 36, 4)))
	v495 = m.T0[v494].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L13
	} else {
		goto L162
	}
L162:
	;
	v498 = base.B2i32(v495 == int32(-1))
	if v495 == int32(-1) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v499 = int32(0)
	goto L165
L164:
	;
	v499 = v87
	goto L165
L165:
	;
	v500 = v498
	v501 = v499
	goto L155
L166:
	;
	if v500 != 0 {
		goto L10
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	if v504 != v505 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	goto L9
L170:
	;
	if v500 == int32(0) {
		goto L10
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 36, 4)))
	v511 = m.T0[v510].(func(*base.Module, int32) int32)(m, v311)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L13
	} else {
		goto L174
	}
L173:
	;
	goto L9
L174:
	;
	goto L12
L175:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v532 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	goto L177
L177:
	;
	v545 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v545 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	goto L177
L179:
	;
	F_dlfree(m, v532)
	mBase = m.M
	goto L178
L180:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v536 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v540 = F_malloc_usable_size(m, v532)
	mBase = m.M
	v543 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v540))
	goto L179
L182:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v549 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	{
		m.ExcTag = uint32(v524)
		m.ExcVals[0] = uint64(v525)
		m.ExcPending = 1
	}
	goto L7
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v549)
	mBase = m.M
	goto L185
L187:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v553 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v557 = F_malloc_usable_size(m, v549)
	mBase = m.M
	v560 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v557))
	goto L186
L189:
	;
	goto L10
L190:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v576 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L191:
	;
	goto L192
L192:
	;
	v589 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v589 < int32(0) {
		goto L197
	} else {
		goto L198
	}
L193:
	;
	goto L192
L194:
	;
	F_dlfree(m, v576)
	mBase = m.M
	goto L193
L195:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v580 == int32(0) {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	v584 = F_malloc_usable_size(m, v576)
	mBase = m.M
	v587 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v584))
	goto L194
L197:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v593 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	goto L199
L199:
	;
	m.G0 = v14 + int32(224)
	return v501
L200:
	;
	goto L199
L201:
	;
	F_dlfree(m, v593)
	mBase = m.M
	goto L200
L202:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v597 == int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v601 = F_malloc_usable_size(m, v593)
	mBase = m.M
	v604 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v601))
	goto L201
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIeEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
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
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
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
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v297 int64
	_ = v297
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v491 int32
	_ = v491
	var v492 int64
	_ = v492
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v510 int64
	_ = v510
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v527 int64
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v556 int64
	_ = v556
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v573 int64
	_ = v573
	v13 = m.G0
	v15 = v13 - int32(352)
	m.G0 = v15
	F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_(m, v15+int32(220), l3, v15+int32(240), v15+int32(236), v15+int32(232))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(216))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 8))) = int64(0)
	goto L7
L3:
	;
	v541 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v541 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L4:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v536 | int32(2)
	goto L3
L5:
	;
	if base.B2i32(v531 == int32(-1))^v468 != 0 {
		goto L3
	} else {
		goto L174
	}
L6:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4)))
	v531 = v530
	goto L5
L7:
	;
	v39 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(208), int32(10), int32(0))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v491 = int32(m.ExcTag)
	v492 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v495 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v495 < int32(0) {
		goto L160
	} else {
		goto L161
	}
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v44 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v47 = v41
	goto L13
L12:
	;
	v47 = v15 + int32(208)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v15 + int32(32)
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v52
	v54 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))) = uint8(v54)
	v56 = int32(69)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 22, 1))) = uint8(v56)
	v59 = v52
	v60 = l1
	v61 = l2
	v62 = v47
	goto L14
L14:
	;
	if v60 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
	v270 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 231, 1))))
	if v270 < int32(0) {
		goto L104
	} else {
		goto L105
	}
L16:
	;
	if v61 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L17:
	;
	v88 = int32(1)
	v89 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v76 == v77 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v86 = base.B2i32(v84 == int32(-1))
	if v84 == int32(-1) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 36, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L9
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v84 = v83
	goto L20
L24:
	;
	v84 = v81
	goto L20
L25:
	;
	v87 = int32(0)
	goto L27
L26:
	;
	v87 = v60
	goto L27
L27:
	;
	v88 = v86
	v89 = v87
	goto L16
L28:
	;
	goto L15
L29:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4)))
	v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v113 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L30:
	;
	v92 = int32(0)
	if v88 == v92 {
		v109 = v92
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	if v96 == v97 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v263 = v92
	v264 = v62
	goto L28
L34:
	;
	v106 = base.B2i32(v104 == int32(-1))
	if v104 == int32(-1) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L9
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v104 = v103
	goto L34
L38:
	;
	v104 = v101
	goto L34
L39:
	;
	v107 = int32(0)
	goto L41
L40:
	;
	v107 = v61
	goto L41
L41:
	;
	if v88 == v106 {
		v263 = v107
		v264 = v62
		goto L28
	} else {
		goto L42
	}
L42:
	;
	v109 = v107
	goto L29
L43:
	;
	v116 = v112
	goto L45
L44:
	;
	v116 = v113
	goto L45
L45:
	;
	if v111 == v62+v116 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if int32(0) < v116 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v182 = v62
	goto L48
L48:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if v186 == v187 {
		goto L77
	} else {
		goto L78
	}
L49:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
	v146 = v142&int32(2147483647) - int32(1)
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	v150 = base.B2i32(v148 < int32(0))
	if v148 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v124 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(208), v116, int32(0))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L9
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v127 = v116 << (uint(int32(1)) % 32)
	if v113 < int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L49
L54:
	;
	v139 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v137)), 0, 1))) = uint8(v139)
	goto L49
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4))) = v127
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v137 = v131
	goto L54
L56:
	;
	goto L57
L57:
	;
	v133 = v127 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))) = uint8(v133)
	v137 = v15 + int32(208)
	goto L54
L58:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v176 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v176 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L59:
	;
	v151 = v146
	goto L61
L60:
	;
	v151 = int32(10)
	goto L61
L61:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4)))
	if v148 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v153 = v152
	goto L64
L63:
	;
	v153 = v148
	goto L64
L64:
	;
	if base.Ui32(v153) < base.Ui32(v151) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v159 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(208), v151-v153, int32(0))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L9
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if v148 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L58
L69:
	;
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v151)), 0, 1))) = uint8(v171)
	goto L58
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4))) = v146
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v169 = v164
	goto L69
L71:
	;
	goto L72
L72:
	;
	v165 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))) = uint8(v165)
	v169 = v15 + int32(208)
	goto L69
L73:
	;
	v179 = v173
	goto L75
L74:
	;
	v179 = v15 + int32(208)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4))) = v179 + v116
	v182 = v179
	goto L48
L76:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 236, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 4)))
	v213 = F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw(m, v194, v15+int32(23), v15+int32(22), v182, v15+int32(204), v201, v202, v15+int32(220), v15+int32(32), v15+int32(28), v15+int32(24), v15+int32(240))
	mBase = m.M
	if v213 != 0 {
		v263 = v109
		v264 = v182
		goto L28
	} else {
		goto L81
	}
L77:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 36, 4)))
	v191 = m.T0[v190].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L9
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v194 = v193
	goto L76
L80:
	;
	v194 = v191
	goto L76
L81:
	;
	if v59&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if v252 == v253 {
		goto L99
	} else {
		goto L100
	}
L83:
	;
	v248 = int32(1)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v217 = int32(0)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v219 = v218 - v182
	if v219 <= v217 {
		v248 = v217
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v224 = v222 - int32(43)
	switch v224 {
	case 0, 2:
		goto L87
	default:
		goto L88
	}
L87:
	;
	if v219 == int32(1) {
		v248 = v217
		goto L82
	} else {
		goto L93
	}
L88:
	;
	if v222 == int32(46) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v248 = int32(1)
	goto L82
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(int32(10)) <= base.Ui32((v222-int32(48))&int32(255)) {
		v263 = v109
		v264 = v182
		goto L28
	} else {
		goto L92
	}
L92:
	;
	v248 = int32(1)
	goto L82
L93:
	;
	switch v224 {
	case 0, 2:
		goto L94
	default:
		v248 = v217
		goto L82
	}
L94:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 1))))
	if v237 == int32(46) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v248 = int32(1)
	goto L82
L96:
	;
	goto L97
L97:
	;
	if base.Ui32(int32(9)) < base.Ui32((v237-int32(48))&int32(255)) {
		v263 = v109
		v264 = v182
		goto L28
	} else {
		goto L98
	}
L98:
	;
	v248 = int32(1)
	goto L82
L99:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 40, 4)))
	v257 = m.T0[v256].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L9
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4))) = v252 + int32(4)
	v59 = v248
	v60 = v89
	v61 = v109
	v62 = v182
	goto L14
L102:
	;
	v59 = v248
	v60 = v89
	v61 = v109
	v62 = v182
	goto L14
L103:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	F__ZNSt3__215__num_get_floatB8ne200100IeEET_PKcS3_Rj(m, v15, v264, v293, l4)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L9
	} else {
		goto L110
	}
L104:
	;
	v273 = v269
	goto L106
L105:
	;
	v273 = v270
	goto L106
L106:
	;
	if v273 == int32(0) {
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))))
	if v276&int32(1) == int32(0) {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if int32(159) < v281-(v15+int32(32)) {
		goto L103
	} else {
		goto L109
	}
L109:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v281 + int32(4)
	goto L103
L110:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v297
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 8))) = v296
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if v301-(v15+int32(32)) < int32(5) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if v89 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L112:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
	v308 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 231, 1))))
	if v308 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v311 = v307
	goto L115
L114:
	;
	v311 = v308
	goto L115
L115:
	;
	if v311 == int32(0) {
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v315 = v301 - int32(4)
	if v15+int32(32) == v301 {
		v346 = v308
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
	v363 = base.B2i32(base.I32_extend8_s(v346) < int32(0))
	if base.I32_extend8_s(v346) < int32(0) {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	if base.Ui32(v315) <= base.Ui32(v15+int32(32)) {
		v346 = v308
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v324 = v315
	v327 = v15 + int32(32)
	goto L120
L120:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4))) = v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4))) = v336
	v340 = int32(4)
	v341 = v327 + v340
	v343 = v324 - v340
	if base.Ui32(v341) < base.Ui32(v343) {
		v324 = v343
		v327 = v341
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 231, 1))))
	v346 = v345
	goto L117
L122:
	;
	goto L121
L123:
	;
	v364 = v358
	goto L125
L124:
	;
	v364 = v15 + int32(220)
	goto L125
L125:
	;
	if base.Ui32(v15+int32(32)) < base.Ui32(v315) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L111
L127:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
	if base.I32_extend8_s(v346) < int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v406 = v364
	goto L129
L129:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v415-int32(1))&int32(255)) {
		goto L111
	} else {
		goto L140
	}
L130:
	;
	v371 = v368
	goto L132
L131:
	;
	v371 = v346 & int32(255)
	goto L132
L132:
	;
	v375 = v15 + int32(32)
	v378 = v364
	goto L133
L133:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	if base.Ui32((v387-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v406 = v399
	goto L129
L135:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	if v394 != v387 {
		goto L126
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v399 = v378 + base.B2i32(int32(1) < v364+v371-v378)
	v401 = v375 + int32(4)
	if base.Ui32(v401) < base.Ui32(v315) {
		v375 = v401
		v378 = v399
		goto L133
	} else {
		goto L139
	}
L138:
	;
	goto L137
L139:
	;
	goto L134
L140:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	if base.Ui32(v422-int32(1)) < base.Ui32(v415) {
		goto L111
	} else {
		goto L141
	}
L141:
	;
	goto L126
L142:
	;
	if v263 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L143:
	;
	v468 = int32(1)
	v469 = int32(0)
	goto L142
L144:
	;
	goto L145
L145:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if v456 == v457 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v466 = base.B2i32(v464 == int32(-1))
	if v464 == int32(-1) {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 36, 4)))
	v461 = m.T0[v460].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L9
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	v464 = v463
	goto L146
L150:
	;
	v464 = v461
	goto L146
L151:
	;
	v467 = int32(0)
	goto L153
L152:
	;
	v467 = v89
	goto L153
L153:
	;
	v468 = v466
	v469 = v467
	goto L142
L154:
	;
	if v468 != 0 {
		goto L4
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 16, 4)))
	if v472 != v473 {
		goto L6
	} else {
		goto L158
	}
L157:
	;
	goto L3
L158:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 36, 4)))
	v477 = m.T0[v476].(func(*base.Module, int32) int32)(m, v263)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L9
	} else {
		goto L159
	}
L159:
	;
	v531 = v477
	goto L5
L160:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	if v499 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	goto L162
L162:
	;
	v512 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 231, 1))))
	if v512 < int32(0) {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	goto L162
L164:
	;
	F_dlfree(m, v499)
	mBase = m.M
	goto L163
L165:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v503 == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v507 = F_malloc_usable_size(m, v499)
	mBase = m.M
	v510 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v507))
	goto L164
L167:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
	if v516 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	goto L169
L169:
	;
	{
		m.ExcTag = uint32(v491)
		m.ExcVals[0] = uint64(v492)
		m.ExcPending = 1
	}
	goto L1
L170:
	;
	goto L169
L171:
	;
	F_dlfree(m, v516)
	mBase = m.M
	goto L170
L172:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v520 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v524 = F_malloc_usable_size(m, v516)
	mBase = m.M
	v527 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v524))
	goto L171
L174:
	;
	goto L4
L175:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	if v545 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	goto L177
L177:
	;
	v558 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 231, 1))))
	if v558 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	goto L177
L179:
	;
	F_dlfree(m, v545)
	mBase = m.M
	goto L178
L180:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v549 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v553 = F_malloc_usable_size(m, v545)
	mBase = m.M
	v556 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v553))
	goto L179
L182:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
	if v562 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	m.G0 = v15 + int32(352)
	return v469
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v562)
	mBase = m.M
	goto L185
L187:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v566 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v570 = F_malloc_usable_size(m, v562)
	mBase = m.M
	v573 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v570))
	goto L186
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIeEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	v10 = m.G0
	v12 = v10 - int32(256)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 248, 8))) = int64(37)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v16&int32(512) != 0 {
		v19 = int32(35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 249, 1))) = uint8(v19)
		v29 = v12 + int32(248) | int32(2)
	} else {
		v29 = v12 + int32(248) | int32(1)
	}
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v30 != 0 {
		v38 = l5 + int32(1)
		v39 = v29
		v40 = v30
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v40)
			v43 = int32(1)
			v44 = v39 + v43
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			if v45 != 0 {
				v38 = v38 + v43
				v39 = v44
				v40 = v45
				continue
			} else {
				break
			}
			break
		}
		v54 = v44
	} else {
		v54 = v29
	}
	v59 = v16 & int32(74)
	if v59 == int32(64) {
		v70 = int32(111)
	} else {
		if v16&int32(16384) != 0 {
			v66 = int32(88)
		} else {
			v66 = int32(120)
		}
		if v59 == int32(8) {
			v70 = v66
		} else {
			v70 = int32(117)
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v70)
	v74 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v74&int32(1) != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(224), int32(24), v106, v12+int32(248), v12)
		mBase = m.M
		v110 = m.ExcPending
		if v110 != 0 {
			return int32(0)
		} else {
			v113 = v109 + (v12 + int32(224))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v114&int32(176) - int32(16) {
			case 0:
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 1))))
				switch v119 - int32(43) {
				case 0, 2:
					v142 = v12 + int32(224) | int32(1)
				default:
					if v109 < int32(2) {
						v142 = v12 + int32(224)
					} else {
						if v119 != int32(48) {
							v142 = v12 + int32(224)
						} else {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 225, 1))))
							if v130|int32(32) != int32(120) {
								v142 = v12 + int32(224)
							} else {
								v142 = v12 + int32(224) | int32(2)
							}
						}
					}
				}
			default:
				v142 = v12 + int32(224)
			case 16:
				v142 = v113
			}
			v147 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
			mBase = m.M
			F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(224), v142, v113, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
			mBase = m.M
			v159 = m.ExcPending
			if v159 != 0 {
				v160 = int32(m.ExcTag)
				v161 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v166 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
				mBase = m.M
				v167 = m.ExcPending
				if v167 != 0 {
				} else {
					{
						m.ExcTag = uint32(v160)
						m.ExcVals[0] = uint64(v161)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v171 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
				mBase = m.M
				v172 = m.ExcPending
				if v172 != 0 {
					return int32(0)
				} else {
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					v177 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v175, v176, l2, l3)
					mBase = m.M
					v178 = m.ExcPending
					if v178 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(256)
						return v177
					}
				}
			}
		}
	} else {
		v78 = F___cxa_guard_acquire(m, int32(27462348))
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
			return int32(0)
		} else {
			if v78 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(224), int32(24), v106, v12+int32(248), v12)
				mBase = m.M
				v110 = m.ExcPending
				if v110 != 0 {
					return int32(0)
				} else {
					v113 = v109 + (v12 + int32(224))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v114&int32(176) - int32(16) {
					case 0:
						v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 1))))
						switch v119 - int32(43) {
						case 0, 2:
							v142 = v12 + int32(224) | int32(1)
						default:
							if v109 < int32(2) {
								v142 = v12 + int32(224)
							} else {
								if v119 != int32(48) {
									v142 = v12 + int32(224)
								} else {
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 225, 1))))
									if v130|int32(32) != int32(120) {
										v142 = v12 + int32(224)
									} else {
										v142 = v12 + int32(224) | int32(2)
									}
								}
							}
						}
					default:
						v142 = v12 + int32(224)
					case 16:
						v142 = v113
					}
					v147 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
					mBase = m.M
					F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(224), v142, v113, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
					mBase = m.M
					v159 = m.ExcPending
					if v159 != 0 {
						v160 = int32(m.ExcTag)
						v161 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v166 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
						mBase = m.M
						v167 = m.ExcPending
						if v167 != 0 {
						} else {
							{
								m.ExcTag = uint32(v160)
								m.ExcVals[0] = uint64(v161)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v171 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return int32(0)
						} else {
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
							v177 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v175, v176, l2, l3)
							mBase = m.M
							v178 = m.ExcPending
							if v178 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(256)
								return v177
							}
						}
					}
				}
			} else {
				v85 = F___newlocale(m, int32(8796173))
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					v87 = int32(m.ExcTag)
					v88 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F___cxa_guard_abort(m, int32(27462348))
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
					} else {
						{
							m.ExcTag = uint32(v87)
							m.ExcVals[0] = uint64(v88)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v85
					F___cxa_guard_release(m, int32(27462348))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(224), int32(24), v106, v12+int32(248), v12)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							v113 = v109 + (v12 + int32(224))
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v114&int32(176) - int32(16) {
							case 0:
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 1))))
								switch v119 - int32(43) {
								case 0, 2:
									v142 = v12 + int32(224) | int32(1)
								default:
									if v109 < int32(2) {
										v142 = v12 + int32(224)
									} else {
										if v119 != int32(48) {
											v142 = v12 + int32(224)
										} else {
											v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 225, 1))))
											if v130|int32(32) != int32(120) {
												v142 = v12 + int32(224)
											} else {
												v142 = v12 + int32(224) | int32(2)
											}
										}
									}
								}
							default:
								v142 = v12 + int32(224)
							case 16:
								v142 = v113
							}
							v147 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
							mBase = m.M
							F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(224), v142, v113, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								v160 = int32(m.ExcTag)
								v161 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v166 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
								mBase = m.M
								v167 = m.ExcPending
								if v167 != 0 {
								} else {
									{
										m.ExcTag = uint32(v160)
										m.ExcVals[0] = uint64(v161)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v171 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return int32(0)
								} else {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
									v177 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v175, v176, l2, l3)
									mBase = m.M
									v178 = m.ExcPending
									if v178 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(256)
										return v177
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
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100ImEES4_S4_RNS_8ios_baseEwT_PKc(m, l0, l1, l2, l3, l4, int32(8578850))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__28ios_base6getlocEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v5
	if v5 != int32(27462352) {
		v11 = base.AtomicRmwAdd32(m, v5, int32(4), int32(1))
	} else {
	}
	return
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE11__get_am_pmERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			v34 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, l2, l3, v12, v12+int32(24), l5, l4, int32(0))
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
func F__ZNKSt3__28time_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE3putES4_RNS_8ios_baseEcPK2tmPKcSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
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
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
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
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v21 = F__ZNSt3__26localeC1ERKS0_(m, v17, l2+int32(28))
	mBase = m.M
	goto L1
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(27462536)
	goto L4
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	v70 = F__ZNSt3__26localeD1Ev(m, v17)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L16
	} else {
		goto L18
	}
L4:
	;
	v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
	if v27 != int32(-1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v61 = int32(m.ExcTag)
	v62 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v65 = F__ZNSt3__26localeD1Ev(m, v17)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v17 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v17 + int32(12)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v17+int32(8), int32(6967))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
	v45 = v43 - int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if base.Ui32(v45) < base.Ui32((v46-v47)>>(uint(int32(2))%32)) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L9
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45<<(uint(int32(2))%32))), 0, 4)))
	if v55 != 0 {
		goto L3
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
	v58 = m.ExcPending
	if v58 != 0 {
		goto L6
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
	return int32(0)
L17:
	;
	{
		m.ExcTag = uint32(v61)
		m.ExcVals[0] = uint64(v62)
		m.ExcPending = 1
	}
	goto L16
L18:
	;
	if l5 == l6 {
		v209 = l1
		goto L19
	} else {
		goto L20
	}
L19:
	;
	m.G0 = v17 + int32(16)
	return v209
L20:
	;
	v74 = l1
	v78 = l5
	goto L21
L21:
	;
	v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 36, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32) int32)(m, v55, v87, int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L16
	} else {
		goto L24
	}
L22:
	;
	v209 = v200
	goto L19
L23:
	;
	v206 = v201 + int32(1)
	if v206 != l6 {
		v74 = v200
		v78 = v206
		goto L21
	} else {
		goto L72
	}
L24:
	;
	if v91 == int32(37) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v96 = v78 + int32(1)
	if l6 == v96 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v178 = int32(0)
	if v74 == v178 {
		v199 = v178
		goto L63
	} else {
		goto L64
	}
L28:
	;
	if v74 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v117 = int32(0)
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 36, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32, int32, int32) int32)(m, v55, v118, v117)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L16
	} else {
		goto L41
	}
L31:
	;
	v209 = int32(0)
	goto L19
L32:
	;
	goto L33
L33:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v102 != v103 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v102 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v101)
	v209 = v74
	goto L19
L35:
	;
	goto L36
L36:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 52, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32, int32) int32)(m, v74, v101)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L16
	} else {
		goto L37
	}
L37:
	;
	if v112 != int32(-1) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v116 = v74
	goto L40
L39:
	;
	v116 = int32(0)
	goto L40
L40:
	;
	v209 = v116
	goto L19
L41:
	;
	switch v122&int32(255) - int32(69) {
	case 0, 10:
		goto L43
	default:
		v170 = v96
		v171 = v117
		v172 = v122
		goto L42
	}
L42:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 12, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v74, l2, l3, l4, v172, v171)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L16
	} else {
		goto L62
	}
L43:
	;
	v129 = v78 + int32(2)
	if l6 == v129 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v131 = int32(0)
	if v74 == v131 {
		v209 = v131
		goto L19
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v164 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 36, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32, int32) int32)(m, v55, v164, int32(0))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L16
	} else {
		goto L61
	}
L47:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v135 != v136 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v149 != v150 {
		goto L54
	} else {
		goto L55
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v135 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v134)
	goto L48
L50:
	;
	goto L51
L51:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 52, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32, int32) int32)(m, v74, v134)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L16
	} else {
		goto L52
	}
L52:
	;
	if v144 == int32(-1) {
		v209 = v131
		goto L19
	} else {
		goto L53
	}
L53:
	;
	goto L48
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v149 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v148)
	v209 = v74
	goto L19
L55:
	;
	goto L56
L56:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 52, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32, int32) int32)(m, v74, v148)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L16
	} else {
		goto L57
	}
L57:
	;
	if v159 != int32(-1) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v163 = v74
	goto L60
L59:
	;
	v163 = int32(0)
	goto L60
L60:
	;
	v209 = v163
	goto L19
L61:
	;
	v170 = v129
	v171 = v122
	v172 = v168
	goto L42
L62:
	;
	v200 = v176
	v201 = v170
	goto L23
L63:
	;
	v200 = v199
	v201 = v78
	goto L23
L64:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v182 != v183 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v182 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v181)
	v199 = v74
	goto L63
L66:
	;
	goto L67
L67:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 52, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int32) int32)(m, v74, v181)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L16
	} else {
		goto L68
	}
L68:
	;
	if v192 != int32(-1) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v196 = v74
	goto L71
L70:
	;
	v196 = int32(0)
	goto L71
L71:
	;
	v199 = v196
	goto L63
L72:
	;
	goto L22
}
