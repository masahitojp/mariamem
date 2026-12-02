package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__210moneypunctIcLb0EE13do_pos_formatEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(67109634)
	return
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7compareEmmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	if l4 != int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v11 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v14 = v10
	goto L7
L6:
	;
	v14 = v11
	goto L7
L7:
	;
	if base.Ui32(l1) <= base.Ui32(v14) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	return int32(0)
L10:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L11:
	;
	v25 = v22
	goto L13
L12:
	;
	v25 = l0
	goto L13
L13:
	;
	v27 = v14 - l1
	if base.Ui32(v27) < base.Ui32(l2) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v29 = v27
	goto L16
L15:
	;
	v29 = l2
	goto L16
L16:
	;
	if base.Ui32(l4) < base.Ui32(v29) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v31 = l4
	goto L19
L18:
	;
	v31 = v29
	goto L19
L19:
	;
	v32 = int32(0)
	if v31 == v32 {
		v56 = v32
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v56 != 0 {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	goto L20
L22:
	;
	v37 = v25 + l1
	v38 = l3
	v39 = v31
	goto L23
L23:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v43 == v44 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v56 = v43 - v44
	goto L21
L25:
	;
	v46 = int32(1)
	v51 = v39 - v46
	if v51 != 0 {
		v37 = v37 + v46
		v38 = v38 + v46
		v39 = v51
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
	v56 = v32
	goto L21
L29:
	;
	v62 = v56
	goto L31
L30:
	;
	v62 = base.B2i32(base.Ui32(l4) < base.Ui32(v29)) - base.B2i32(base.Ui32(v29) < base.Ui32(l4))
	goto L31
L31:
	;
	return v62
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7compareEmmRKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v12 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, int32(8519347))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L42
	} else {
		goto L44
	}
L2:
	;
	v15 = v11
	goto L4
L3:
	;
	v15 = v12
	goto L4
L4:
	;
	if base.Ui32(l1) <= base.Ui32(v15) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 11, 1))))
	v20 = base.B2i32(v18 < int32(0))
	if v18 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, int32(8519347))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L42
	} else {
		goto L43
	}
L8:
	;
	v21 = v17
	goto L10
L9:
	;
	v21 = v18
	goto L10
L10:
	;
	if base.Ui32(v21) < base.Ui32(l4) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 < int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	return v72
L13:
	;
	v26 = v23
	goto L15
L14:
	;
	v26 = l0
	goto L15
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v18 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v29 = v28
	goto L18
L17:
	;
	v29 = l3
	goto L18
L18:
	;
	v31 = v21 - l4
	if base.Ui32(v31) < base.Ui32(l5) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v33 = v31
	goto L21
L20:
	;
	v33 = l5
	goto L21
L21:
	;
	v34 = v15 - l1
	if base.Ui32(v34) < base.Ui32(l2) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v36 = v34
	goto L24
L23:
	;
	v36 = l2
	goto L24
L24:
	;
	if base.Ui32(v33) < base.Ui32(v36) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v38 = v33
	goto L27
L26:
	;
	v38 = v36
	goto L27
L27:
	;
	v39 = int32(0)
	if v38 == v39 {
		v63 = v39
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v63 != 0 {
		v72 = v63
		goto L12
	} else {
		goto L37
	}
L29:
	;
	goto L28
L30:
	;
	v44 = v26 + l1
	v45 = v29 + l4
	v46 = v38
	goto L31
L31:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v50 == v51 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v63 = v50 - v51
	goto L29
L33:
	;
	v53 = int32(1)
	v58 = v46 - v53
	if v58 != 0 {
		v44 = v44 + v53
		v45 = v45 + v53
		v46 = v58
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
	v63 = v39
	goto L29
L37:
	;
	if v36 == v33 {
		v72 = int32(0)
		goto L12
	} else {
		goto L38
	}
L38:
	;
	if base.Ui32(v36) < base.Ui32(v33) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v71 = int32(-1)
	goto L41
L40:
	;
	v71 = int32(1)
	goto L41
L41:
	;
	v72 = v71
	goto L12
L42:
	;
	return int32(0)
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE13find_first_ofEPKwmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	v9 = int32(-1)
	if l3 == int32(0) {
		v69 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v69
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v15 = base.B2i32(v13 < int32(0))
	if v13 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v16 = v12
	goto L5
L4:
	;
	v16 = v13
	goto L5
L5:
	;
	if base.Ui32(v16) <= base.Ui32(l2) {
		v69 = v9
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v13 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v21 = v20
	goto L9
L8:
	;
	v21 = l0
	goto L9
L9:
	;
	v22 = int32(2)
	v27 = v21 + v16<<(uint(v22)%32)
	v30 = v21 + l2<<(uint(v22)%32)
	goto L11
L10:
	;
	if v55 == v27 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v37 = l1
	v40 = l3 << (uint(int32(2)) % 32)
	goto L13
L12:
	;
	v55 = v27
	goto L10
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v36 == v45 {
		v55 = v30
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v52 = v30 + int32(4)
	if v52 != v27 {
		v30 = v52
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v47 = int32(4)
	v50 = v40 - v47
	if v50 != 0 {
		v37 = v37 + v47
		v40 = v50
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	goto L12
L18:
	;
	v62 = int32(-1)
	goto L20
L19:
	;
	v62 = (v55 - v21) >> (uint(int32(2)) % 32)
	goto L20
L20:
	;
	v69 = v62
	goto L1
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5rfindEwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	v7 = int32(-1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v11 = base.B2i32(v9 < int32(0))
	if v9 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v45
L2:
	;
	v12 = v8
	goto L4
L3:
	;
	v12 = v9
	goto L4
L4:
	;
	if v12 == int32(0) {
		v45 = v7
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if base.Ui32(l2) < base.Ui32(v12) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v18 = l2 + int32(1)
	goto L8
L7:
	;
	v18 = v12
	goto L8
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v22 = v21
	goto L11
L10:
	;
	v22 = l0
	goto L11
L11:
	;
	v27 = v18 << (uint(int32(2)) % 32)
	goto L12
L12:
	;
	if v27 == int32(0) {
		v45 = v7
		goto L1
	} else {
		goto L14
	}
L13:
	;
	v45 = v35 >> (uint(int32(2)) % 32)
	goto L1
L14:
	;
	v35 = v27 - int32(4)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+(v22-int32(4)))), 0, 4)))
	if v36 != l1 {
		v27 = v35
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
}
func F__ZNKSt3__212ctype_bynameIwE8do_widenEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v8 != 0 {
		if v8 == int32(-1) {
			v16 = int32(18769992)
		} else {
			v16 = v8
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v16
	} else {
	}
	v18 = int32(-1)
	if v11 != 0 {
		v20 = v11
	} else {
		v20 = v18
	}
	if v20 == int32(18769992) {
		v23 = v18
	} else {
		v23 = v20
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v23
	v27 = l1 & int32(255)
	if base.Ui32(int32(128)) <= base.Ui32(v27) {
		v30 = int32(-1)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
		if v36 != 0 {
			v37 = v30
		} else {
			v37 = base.I32_extend8_s(l1) & int32(57343)
		}
		if l1 == int32(-1) {
			v40 = v30
		} else {
			v40 = v37
		}
		v41 = v40
	} else {
		v41 = v27
	}
	if v23 != 0 {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
		if v23 != 0 {
			if v23 == int32(-1) {
				v52 = int32(18769992)
			} else {
				v52 = v23
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v52
		} else {
		}
	} else {
	}
	m.G0 = v6 + int32(16)
	return v41
}
func F__ZNKSt3__212ctype_bynameIwE9do_narrowEwc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v68 int32
	_ = v68
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v10 != 0 {
		if v10 == int32(-1) {
			v18 = int32(18769992)
		} else {
			v18 = v10
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v18
	} else {
	}
	v20 = int32(-1)
	if v13 != 0 {
		v22 = v13
	} else {
		v22 = v20
	}
	if v22 == int32(18769992) {
		v25 = v20
	} else {
		v25 = v22
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v25
	if base.Ui32(int32(128)) <= base.Ui32(l1) {
		v29 = int32(-1)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
		if v34 != 0 {
			v35 = v29
		} else {
			v35 = l1 & int32(255)
		}
		if l1&int32(-128) != int32(57216) {
			v40 = v29
		} else {
			v40 = v35
		}
		v41 = v40
	} else {
		v41 = l1
	}
	if v25 != 0 {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
		if v25 != 0 {
			if v25 == int32(-1) {
				v52 = int32(18769992)
			} else {
				v52 = v25
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v52
		} else {
		}
	} else {
	}
	m.G0 = v8 + int32(16)
	if v41 == int32(-1) {
		v68 = l2
	} else {
		v68 = v41
	}
	return base.I32_extend8_s(v68)
}
func F__ZNKSt3__214__codecvt_utf8IDsE5do_inER11__mbstate_tPKcS5_RS5_PDsS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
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
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	if l3-l2 < int32(3) {
		v33 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v33) < base.Ui32(l3) {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15&int32(4) == int32(0) {
		v33 = l2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != int32(239) {
		v33 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v23 != int32(187) {
		v33 = l2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v28 == int32(191) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v31 = int32(3)
	goto L8
L7:
	;
	v31 = int32(0)
	goto L8
L8:
	;
	v33 = l2 + v31
	goto L1
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v149
	return v148
L10:
	;
	v35 = int32(1)
	if base.Ui32(l6) <= base.Ui32(l5) {
		v148 = v35
		v149 = v33
		v152 = l5
		goto L9
	} else {
		goto L13
	}
L11:
	;
	v137 = v33
	v140 = l5
	goto L12
L12:
	;
	v148 = int32(0)
	v149 = v137
	v152 = v140
	goto L9
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v40 = v33
	v43 = l5
	goto L14
L14:
	;
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v51 = v49 & int32(255)
	if int32(0) <= v49 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v137 = v128
	v140 = v43 + int32(2)
	goto L12
L16:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))) = uint16(v124)
	v128 = v40 + v126
	if base.Ui32(v128) < base.Ui32(l3) {
		goto L54
	} else {
		goto L55
	}
L17:
	;
	if base.Ui32(v37) < base.Ui32(v51) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v49) < base.Ui32(int32(-62)) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L21:
	;
	goto L22
L22:
	;
	v124 = v49
	v126 = int32(1)
	goto L16
L23:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v49) <= base.Ui32(int32(-33)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if l3-v40 < int32(2) {
		v148 = v35
		v149 = v40
		v152 = v43
		goto L9
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v49) {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	if v65&int32(192) != int32(128) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L31:
	;
	goto L32
L32:
	;
	v77 = v65&int32(63) | v51<<(uint(int32(6))%32)&int32(1984)
	if base.Ui32(v37) < base.Ui32(v77) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L34:
	;
	goto L35
L35:
	;
	v124 = v77
	v126 = int32(2)
	goto L16
L36:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L37:
	;
	goto L38
L38:
	;
	v84 = l3 - v40
	if v84 < int32(2) {
		v148 = v35
		v149 = v40
		v152 = v43
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	switch v51 - int32(224) {
	case 0:
		goto L43
	default:
		goto L41
	case 13:
		goto L42
	}
L40:
	;
	if v84 == int32(2) {
		v148 = v35
		v149 = v40
		v152 = v43
		goto L9
	} else {
		goto L47
	}
L41:
	;
	if v87 <= int32(-65) {
		goto L40
	} else {
		goto L46
	}
L42:
	;
	if v87 < int32(-96) {
		goto L40
	} else {
		goto L45
	}
L43:
	;
	if v87&int32(-32) == int32(-96) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L45:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L46:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L47:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	if v103&int32(192) != int32(128) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L49:
	;
	goto L50
L50:
	;
	v109 = int32(63)
	v118 = v103&v109 | (v87&v109<<(uint(int32(6))%32) | v51<<(uint(int32(12))%32))
	if base.Ui32(v37) < base.Ui32(v118&int32(65535)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v148 = int32(2)
	v149 = v40
	v152 = v43
	goto L9
L52:
	;
	goto L53
L53:
	;
	v124 = v118
	v126 = int32(3)
	goto L16
L54:
	;
	v131 = v43 + int32(2)
	if base.Ui32(l6) <= base.Ui32(v131) {
		v148 = v35
		v149 = v128
		v152 = v131
		goto L9
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	goto L15
L57:
	;
	v40 = v128
	v43 = v131
	goto L14
}
func F__ZNKSt3__214__codecvt_utf8IwE13do_max_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(4)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v4&v3 != 0 {
		v7 = int32(7)
	} else {
		v7 = v3
	}
	return v7
}
func F__ZNKSt3__215__codecvt_utf16IDiLb0EE5do_inER11__mbstate_tPKcS5_RS5_PDiS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	if l3-l2 < int32(2) {
		v32 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = l3 - int32(1)
	if base.Ui32(v34) <= base.Ui32(v32) {
		v104 = v32
		v107 = l5
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v17&int32(4) == int32(0) {
		v32 = l2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v22 != int32(254) {
		v32 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v27 == int32(255) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v30 = int32(2)
	goto L7
L6:
	;
	v30 = int32(0)
	goto L7
L7:
	;
	v32 = l2 + v30
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v118
	return v124
L9:
	;
	v118 = v104
	v121 = v107
	v124 = base.B2i32(base.Ui32(v104) < base.Ui32(l3))
	goto L8
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v39 = v32
	v42 = l5
	goto L11
L11:
	;
	if base.Ui32(l6) <= base.Ui32(v42) {
		v104 = v39
		v107 = v42
		goto L9
	} else {
		goto L13
	}
L12:
	;
	v104 = v100
	v107 = v99
	goto L9
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v53 = v51 << (uint(int32(8)) % 32)
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	v55 = v53 | v54
	v56 = int32(2)
	v58 = v53 & int32(64512)
	if v58 != int32(55296) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v94
	v99 = v42 + int32(4)
	v100 = v95 + v39
	if base.Ui32(v100) < base.Ui32(v34) {
		v39 = v100
		v42 = v99
		goto L11
	} else {
		goto L25
	}
L15:
	;
	if v58 == int32(56320) {
		v118 = v39
		v121 = v42
		v124 = v56
		goto L8
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if l3-v39 < int32(4) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	if base.Ui32(v55) <= base.Ui32(v36) {
		v94 = v55
		v95 = int32(2)
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v118 = v39
	v121 = v42
	v124 = v56
	goto L8
L20:
	;
	v118 = v39
	v121 = v42
	v124 = int32(1)
	goto L8
L21:
	;
	goto L22
L22:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
	if v69&int32(252) != int32(220) {
		v118 = v39
		v121 = v42
		v124 = v56
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v75 = int32(10)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 1))))
	v92 = v55<<(uint(v75)%32)&int32(983040) | v54<<(uint(v75)%32)&int32(64512) | (v84 | v69<<(uint(int32(8))%32)&int32(768)) + int32(65536)
	if base.Ui32(v36) < base.Ui32(v92) {
		v118 = v39
		v121 = v42
		v124 = v56
		goto L8
	} else {
		goto L24
	}
L24:
	;
	v94 = v92
	v95 = int32(4)
	goto L14
L25:
	;
	goto L12
}
func F__ZNKSt3__215__codecvt_utf16IwLb0EE6do_outER11__mbstate_tPKwS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v13&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v95
	return v94
L2:
	;
	if l6-l5 < int32(2) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v24 = l5
	goto L4
L4:
	;
	v25 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		v94 = v25
		v95 = l2
		v98 = v24
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v94 = int32(1)
	v95 = l2
	v98 = l5
	goto L1
L6:
	;
	goto L7
L7:
	;
	v20 = int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v20)
	v24 = l5 + int32(2)
	goto L4
L8:
	;
	v29 = l2
	v32 = v24
	goto L9
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if base.Ui32(v12) < base.Ui32(v38) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v94 = v25
	v95 = v91
	v98 = v89
	goto L1
L11:
	;
	v94 = int32(2)
	v95 = v29
	v98 = v32
	goto L1
L12:
	;
	goto L13
L13:
	;
	if v38&int32(-2048) == int32(55296) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v94 = int32(2)
	v95 = v29
	v98 = v32
	goto L1
L15:
	;
	goto L16
L16:
	;
	v46 = l6 - v32
	if base.Ui32(v38) <= base.Ui32(int32(65535)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v38)
	v89 = v86 + int32(1)
	v91 = v29 + int32(4)
	if base.Ui32(v91) < base.Ui32(l3) {
		v29 = v91
		v32 = v89
		goto L9
	} else {
		goto L27
	}
L18:
	;
	if v46 < int32(2) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if v46 < int32(4) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v94 = int32(1)
	v95 = v29
	v98 = v32
	goto L1
L22:
	;
	goto L23
L23:
	;
	v53 = int32(base.Ui32(v38) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v53)
	v86 = v32 + int32(1)
	goto L17
L24:
	;
	v94 = int32(1)
	v95 = v29
	v98 = v32
	goto L1
L25:
	;
	goto L26
L26:
	;
	v60 = int32(8)
	v62 = int32(3)
	v65 = int32(base.Ui32(v38)>>(uint(v60)%32))&v62 | int32(220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))) = uint8(v65)
	v68 = int32(base.Ui32(v38) >> (uint(int32(10)) % 32))
	v72 = v68&int32(1984) + int32(16320)
	v75 = v72 | v68&int32(63)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v75)
	v80 = int32(base.Ui32(v72)>>(uint(v60)%32)) | int32(216)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v80)
	v86 = v32 + v62
	goto L17
L27:
	;
	goto L10
}
func F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v7&int32(16) != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		if base.Ui32(v10) < base.Ui32(v11) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v11
			v14 = v11
		} else {
			v14 = v10
		}
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v16 = v14 - v15
		if base.Ui32(int32(2147483640)) <= base.Ui32(v16) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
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
			if base.Ui32(v16) <= base.Ui32(int32(10)) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v16)
				v33 = l0
				if v14 == v15 {
				} else {
					if v16 == int32(0) {
					} else {
						base.MemoryCopy(m, v33, v15, v16)
					}
				}
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v16)), 0, 1))) = uint8(v41)
				return
			} else {
				v23 = v16 | int32(7)
				v26 = F__Znwm(m, v23+int32(1))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v23 - int32(2147483647)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
					v33 = v26
					if v14 == v15 {
					} else {
						if v16 == int32(0) {
						} else {
							base.MemoryCopy(m, v33, v15, v16)
						}
					}
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v16)), 0, 1))) = uint8(v41)
					return
				}
			}
		}
	} else {
		if v7&int32(8) != 0 {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v47 = v45 - v46
			if base.Ui32(int32(2147483640)) <= base.Ui32(v47) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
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
				if base.Ui32(v47) <= base.Ui32(int32(10)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v47)
					v64 = l0
					if v46 == v45 {
					} else {
						if v47 == int32(0) {
						} else {
							base.MemoryCopy(m, v64, v46, v47)
						}
					}
					v72 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v47)), 0, 1))) = uint8(v72)
					return
				} else {
					v54 = v47 | int32(7)
					v57 = F__Znwm(m, v54+int32(1))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v54 - int32(2147483647)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v47
						v64 = v57
						if v46 == v45 {
						} else {
							if v47 == int32(0) {
							} else {
								base.MemoryCopy(m, v64, v46, v47)
							}
						}
						v72 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v47)), 0, 1))) = uint8(v72)
						return
					}
				}
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = int32(0)
			return
		}
	}
}
func F__ZNKSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3__XEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(532)
}
func F__ZNKSt3__217bad_function_call4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8575784)
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE11do_groupingEv(m *base.Module, l0 int32, l1 int32) {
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
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 23, 1))))
	if int32(0) <= v3 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(12))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(20))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v14
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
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
func F__ZNKSt3__217moneypunct_bynameIcLb0EE16do_negative_signEv(m *base.Module, l0 int32, l1 int32) {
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
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 59, 1))))
	if int32(0) <= v3 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(48))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(56))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v14
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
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
func F__ZNKSt3__219__iostream_category7messageEi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v22 int64
	_ = v22
	var v27 int64
	_ = v27
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	if l2 != int32(1) {
		F__ZNKSt3__212__do_message7messageEi(m, l0, l2)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			return
		}
	} else {
		v9 = F__Znwm(m, int32(40))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223371865056083933)
			v14 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 35, 1))) = uint8(v14)
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8520227, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v17
			v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8520235, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 8))) = v22
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8520243, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 8))) = v27
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8520251, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(24))), 0, 8))) = v32
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8520258, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(31))), 0, 4))) = v37
			return
		}
	}
}
func F__ZNKSt3__220__codecvt_utf8_utf16IDiE5do_inER11__mbstate_tPKcS5_RS5_PDiS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v135 int32
	_ = v135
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
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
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
	v238 = v229 + int32(4)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v63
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v92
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
	v135 = v117&v124 | (v63<<(uint(int32(12))%32)&int32(61440) | v101&v124<<(uint(int32(6))%32))
	if base.Ui32(v17) < base.Ui32(v135) {
		v266 = int32(2)
		goto L8
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v135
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
	if l6-v51 < int32(5) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v185&int32(960) | v183 | int32(56320)
	v206 = int32(4)
	v211 = v145 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(base.Ui32(v164)>>(uint(v206)%32))&int32(3) | (v211&int32(192) | v193<<(uint(int32(8))%32) | v211&int32(60)) + int32(-64) | int32(55296)
	v229 = v51 + v206
	v236 = v206
	goto L18
L70:
	;
	goto L13
}
func F__ZNKSt3__220__codecvt_utf8_utf16IDsE6do_outER11__mbstate_tPKDsS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if v18&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v297
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v299
	m.G0 = v11 + int32(16)
	return v296
L2:
	;
	if l6-l5 < int32(3) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v47 = l2
	goto L4
L4:
	;
	if base.Ui32(v47) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v296 = int32(1)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v29 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5 + v29
	v32 = int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v34 + v29
	v38 = int32(187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v38)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v40 + v29
	v44 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v44)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v47 = v46
	goto L4
L8:
	;
	v296 = v283
	goto L1
L9:
	;
	v50 = v47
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
func F__ZNKSt3__220__time_get_c_storageIcE3__XEv(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = base.AtomicLoad32_8u(m, int32(27462676), int32(0))
	if v4&int32(1) != 0 {
		return int32(18554276)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27462676))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(18554276)
			} else {
				F___cxa_atexit(m, int32(6978))
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					F___cxa_guard_release(m, int32(27462676))
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						return int32(18554276)
					}
				}
			}
		}
	}
}
func F__ZNKSt3__220__time_get_c_storageIcE3__xEv(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = base.AtomicLoad32_8u(m, int32(27462656), int32(0))
	if v4&int32(1) != 0 {
		return int32(18554264)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27462656))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(18554264)
			} else {
				F___cxa_atexit(m, int32(6976))
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					F___cxa_guard_release(m, int32(27462656))
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						return int32(18554264)
					}
				}
			}
		}
	}
}
func F__ZNKSt3__25ctypeIcE10do_toupperEPcPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	if l1 != l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v10 = l1
	goto L4
L2:
	;
	v66 = l1
	goto L3
L3:
	;
	return v66
L4:
	;
	v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	if int32(0) <= v15 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v66 = v63
	goto L3
L6:
	;
	v20 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v20&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v60 = v15
	goto L8
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v60)
	v63 = v10 + int32(1)
	if v63 != l2 {
		v10 = v63
		goto L4
	} else {
		goto L24
	}
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	goto L20
L10:
	;
	v24 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v24 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L14
L14:
	;
	v31 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v31
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L11
	} else {
		goto L19
	}
L16:
	;
	v33 = int32(m.ExcTag)
	v34 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	{
		m.ExcTag = uint32(v33)
		m.ExcVals[0] = uint64(v34)
		m.ExcPending = 1
	}
	goto L11
L19:
	;
	goto L9
L20:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	if base.Ui32(v15-int32(97)) < base.Ui32(int32(26)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v56 = v53 - int32(32)
	goto L23
L22:
	;
	v56 = v53
	goto L23
L23:
	;
	v60 = v56
	goto L8
L24:
	;
	goto L5
}
func F__ZNKSt3__25ctypeIwE10do_scan_isEmPKwS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	if l2 == l3 {
		v22 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v22
L2:
	;
	v8 = l2
	goto L3
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if base.Ui32(v10) <= base.Ui32(int32(127)) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v22 = v18
	goto L1
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32))), 16500128, 4)))
	if v15&l1 != 0 {
		v22 = v8
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v18 = v8 + int32(4)
	if v18 != l3 {
		v8 = v18
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	goto L4
}
func F__ZNKSt3__25ctypeIwE5do_isEPKwS3_Pm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	if l1 != l2 {
		v8 = l1
		v10 = l3
		for {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			if base.Ui32(v13) <= base.Ui32(int32(127)) {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13<<(uint(int32(2))%32))), 16500128, 4)))
				v19 = v18
			} else {
				v19 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v19
			v21 = int32(4)
			v24 = v8 + v21
			if v24 != l2 {
				v8 = v24
				v10 = v10 + v21
				continue
			} else {
				break
			}
			break
		}
		v27 = v24
	} else {
		v27 = l1
	}
	return v27
}
func F__ZNKSt3__26locale9has_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l1
	v12 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4)))))
	if v12 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v7 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, l1, v7+int32(8), int32(6967))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v30 = v28 - int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			if base.Ui32(v30) < base.Ui32((v31-v32)>>(uint(int32(2))%32)) {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v30<<(uint(int32(2))%32))), 0, 4)))
				v43 = base.B2i32(v40 != int32(0))
			} else {
				v43 = v3
			}
			m.G0 = v7 + int32(16)
			return v43
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v30 = v28 - int32(1)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
		if base.Ui32(v30) < base.Ui32((v31-v32)>>(uint(int32(2))%32)) {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v30<<(uint(int32(2))%32))), 0, 4)))
			v43 = base.B2i32(v40 != int32(0))
		} else {
			v43 = v3
		}
		m.G0 = v7 + int32(16)
		return v43
	}
}
func F__ZNKSt3__26locale9use_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = l1
	v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4)))))
	if v11 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v6 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v6 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, l1, v6+int32(8), int32(6967))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v29 = v27 - int32(1)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			if base.Ui32(v29) < base.Ui32((v30-v31)>>(uint(int32(2))%32)) {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v29<<(uint(int32(2))%32))), 0, 4)))
				if v39 != 0 {
					m.G0 = v6 + int32(16)
					return v39
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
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
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v29 = v27 - int32(1)
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		if base.Ui32(v29) < base.Ui32((v30-v31)>>(uint(int32(2))%32)) {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v29<<(uint(int32(2))%32))), 0, 4)))
			if v39 != 0 {
				m.G0 = v6 + int32(16)
				return v39
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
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
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNKSt3__27codecvtIDic11__mbstate_tE5do_inERS1_PKcS5_RS5_PDiS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	v17 = int32(1114111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if l3-l2 < int32(3) {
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
	if base.Ui32(l2) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	goto L2
L8:
	;
	v242 = v225
	goto L1
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v47 = l2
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
func F__ZNKSt3__27codecvtIDsc11__mbstate_tE5do_inERS1_PKcS5_RS5_PDsS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	v17 = int32(1114111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if l3-l2 < int32(3) {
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
	if base.Ui32(l2) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	goto L2
L8:
	;
	v283 = v266
	goto L1
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v48 = l2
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
func F__ZNKSt3__27codecvtIwc11__mbstate_tE6do_outERS1_PKwS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v637 int32
	_ = v637
	var v643 int32
	_ = v643
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v780 int32
	_ = v780
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v807 int32
	_ = v807
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v840 int32
	_ = v840
	var v875 int32
	_ = v875
	v19 = m.G0
	v21 = v19 - int32(32)
	m.G0 = v21
	v23 = base.B2i32(l3 == l2)
	if l3 == l2 {
		v56 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = l5
	if l3 == l2 {
		v840 = l2
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v32 = l2
	goto L3
L3:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v42 == int32(0) {
		v56 = v32
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v56 = l3
	goto L1
L5:
	;
	v46 = v32 + int32(4)
	if v46 != l3 {
		v32 = v46
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	m.G0 = v21 + int32(32)
	return v875
L8:
	;
	v875 = base.B2i32(v840 != l3)
	goto L7
L9:
	;
	if l5 == l6 {
		v840 = l2
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v71 = l2
	v74 = l5
	v77 = v56
	goto L11
L11:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v89 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v840 = v820
	goto L8
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v104
	goto L26
L14:
	;
	if v89 == int32(-1) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v99 = int32(-1)
	if v92 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v97 = int32(18769992)
	goto L19
L18:
	;
	v97 = v89
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v97
	goto L16
L20:
	;
	v101 = v92
	goto L22
L21:
	;
	v101 = v99
	goto L22
L22:
	;
	if v101 == int32(18769992) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v104 = v99
	goto L25
L24:
	;
	v104 = v101
	goto L25
L25:
	;
	goto L13
L26:
	;
	v108 = (v77 - v71) >> (uint(int32(2)) % 32)
	v110 = int32(0)
	v111 = m.G0
	v113 = v111 - int32(16)
	m.G0 = v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v115 == v110 {
		v274 = v74
		v277 = v115
		v279 = v110
		goto L29
	} else {
		goto L30
	}
L27:
	;
	if v104 != 0 {
		goto L80
	} else {
		goto L81
	}
L29:
	;
	if v274 != 0 {
		goto L77
	} else {
		goto L78
	}
L30:
	;
	if v108 == int32(0) {
		v274 = v74
		v277 = v115
		v279 = v110
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v74 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v121 = l6 - v74
	goto L34
L33:
	;
	v121 = int32(0)
	goto L34
L34:
	;
	v132 = v74
	v135 = v115
	v136 = v121
	v137 = v110
	v138 = v108
	goto L35
L35:
	;
	if base.Ui32(v136) < base.Ui32(int32(4)) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v274 = v254
	v277 = v261
	v279 = v259
	goto L29
L37:
	;
	v144 = v113 + int32(12)
	goto L39
L38:
	;
	v144 = v132
	goto L39
L39:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v144 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v238 == int32(-1) {
		goto L63
	} else {
		goto L64
	}
L41:
	;
	if base.Ui32(v145) <= base.Ui32(int32(127)) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v237 = int32(1)
	goto L43
L43:
	;
	v238 = v237
	goto L40
L44:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v145)
	v238 = int32(1)
	goto L40
L45:
	;
	goto L46
L46:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v151 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v237 = int32(-1)
	goto L43
L48:
	;
	if v145&int32(-128) != int32(57216) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v145) <= base.Ui32(int32(2047)) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v158 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = int32(25)
	goto L47
L52:
	;
	goto L53
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v145)
	v238 = int32(1)
	goto L40
L54:
	;
	v168 = v145&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 1, 1))) = uint8(v168)
	v173 = int32(base.Ui32(v145)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v173)
	v238 = int32(2)
	goto L40
L55:
	;
	goto L56
L56:
	;
	if base.B2i32(v145&int32(-8192) != int32(57344))&base.B2i32(base.Ui32(int32(55296)) <= base.Ui32(v145)) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v185 = int32(63)
	v187 = int32(128)
	v188 = v145&v185 | v187
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 2, 1))) = uint8(v188)
	v193 = int32(base.Ui32(v145)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v193)
	v200 = int32(base.Ui32(v145)>>(uint(int32(6))%32))&v185 | v187
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 1, 1))) = uint8(v200)
	v238 = int32(3)
	goto L40
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v145-int32(65536)) <= base.Ui32(int32(1048575)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v207 = int32(63)
	v209 = int32(128)
	v210 = v145&v207 | v209
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 3, 1))) = uint8(v210)
	v215 = int32(base.Ui32(v145)>>(uint(int32(18))%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v215)
	v222 = int32(base.Ui32(v145)>>(uint(int32(6))%32))&v207 | v209
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 2, 1))) = uint8(v222)
	v229 = int32(base.Ui32(v145)>>(uint(int32(12))%32))&v207 | v209
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 1, 1))) = uint8(v229)
	v238 = int32(4)
	goto L40
L61:
	;
	goto L62
L62:
	;
	v232 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = int32(25)
	goto L47
L63:
	;
	v274 = v132
	v277 = v135
	v279 = int32(-1)
	goto L29
L64:
	;
	goto L65
L65:
	;
	if v132 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	if base.Ui32(int32(3)) < base.Ui32(v136) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v253 = v136
	v254 = int32(0)
	goto L68
L68:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v255 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	v253 = v136 - v238
	v254 = v132 + v238
	goto L68
L70:
	;
	if base.Ui32(v136) < base.Ui32(v238) {
		v274 = v132
		v277 = v135
		v279 = v137
		goto L29
	} else {
		goto L71
	}
L71:
	;
	if v238 == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	base.MemoryCopy(m, v132, v113+int32(12), v238)
	goto L69
L73:
	;
	v274 = v254
	v277 = int32(0)
	v279 = v137
	goto L29
L74:
	;
	goto L75
L75:
	;
	v259 = v238 + v137
	v261 = v135 + int32(4)
	v263 = v138 - int32(1)
	if v263 != 0 {
		v132 = v254
		v135 = v261
		v136 = v253
		v137 = v259
		v138 = v263
		goto L35
	} else {
		goto L76
	}
L76:
	;
	goto L36
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v277
	goto L79
L78:
	;
	goto L79
L79:
	;
	m.G0 = v113 + int32(16)
	goto L27
L80:
	;
	goto L83
L81:
	;
	goto L82
L82:
	;
	switch v279 + int32(1) {
	case 0:
		goto L101
	case 1:
		goto L100
	default:
		goto L99
	}
L83:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v104 != 0 {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L82
L86:
	;
	goto L84
L87:
	;
	if v104 == int32(-1) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L89
L89:
	;
	goto L93
L90:
	;
	v296 = int32(18769992)
	goto L92
L91:
	;
	v296 = v104
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v296
	goto L89
L93:
	;
	goto L95
L95:
	;
	goto L96
L96:
	;
	goto L98
L98:
	;
	goto L86
L99:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v493 = v492 + v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v493
	if v493 != l6 {
		goto L168
	} else {
		goto L169
	}
L100:
	;
	v875 = int32(1)
	goto L7
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v74
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v71 == v310 {
		v473 = v71
		goto L102
	} else {
		goto L103
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v473
	v875 = int32(2)
	goto L7
L103:
	;
	v314 = v71
	v317 = v74
	goto L104
L104:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v331 != 0 {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	v473 = v468
	goto L102
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v346
	goto L119
L107:
	;
	if v331 == int32(-1) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	v341 = int32(-1)
	if v334 != 0 {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	v339 = int32(18769992)
	goto L112
L111:
	;
	v339 = v331
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v339
	goto L109
L113:
	;
	v343 = v334
	goto L115
L114:
	;
	v343 = v341
	goto L115
L115:
	;
	if v343 == int32(18769992) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v346 = v341
	goto L118
L117:
	;
	v346 = v343
	goto L118
L118:
	;
	goto L106
L119:
	;
	if v317 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	if v346 != 0 {
		goto L145
	} else {
		goto L146
	}
L122:
	;
	goto L120
L123:
	;
	if base.Ui32(v330) <= base.Ui32(int32(127)) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v439 = int32(1)
	goto L125
L125:
	;
	v440 = v439
	goto L122
L126:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v330)
	v440 = int32(1)
	goto L122
L127:
	;
	goto L128
L128:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v353 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v439 = int32(-1)
	goto L125
L130:
	;
	if v330&int32(-128) != int32(57216) {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	goto L132
L132:
	;
	if base.Ui32(v330) <= base.Ui32(int32(2047)) {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	v360 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4))) = int32(25)
	goto L129
L134:
	;
	goto L135
L135:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v330)
	v440 = int32(1)
	goto L122
L136:
	;
	v370 = v330&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 1, 1))) = uint8(v370)
	v375 = int32(base.Ui32(v330)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v375)
	v440 = int32(2)
	goto L122
L137:
	;
	goto L138
L138:
	;
	if base.B2i32(v330&int32(-8192) != int32(57344))&base.B2i32(base.Ui32(int32(55296)) <= base.Ui32(v330)) == int32(0) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v387 = int32(63)
	v389 = int32(128)
	v390 = v330&v387 | v389
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 2, 1))) = uint8(v390)
	v395 = int32(base.Ui32(v330)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v395)
	v402 = int32(base.Ui32(v330)>>(uint(int32(6))%32))&v387 | v389
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 1, 1))) = uint8(v402)
	v440 = int32(3)
	goto L122
L140:
	;
	goto L141
L141:
	;
	if base.Ui32(v330-int32(65536)) <= base.Ui32(int32(1048575)) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v409 = int32(63)
	v411 = int32(128)
	v412 = v330&v409 | v411
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 3, 1))) = uint8(v412)
	v417 = int32(base.Ui32(v330)>>(uint(int32(18))%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v417)
	v424 = int32(base.Ui32(v330)>>(uint(int32(6))%32))&v409 | v411
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 2, 1))) = uint8(v424)
	v431 = int32(base.Ui32(v330)>>(uint(int32(12))%32))&v409 | v411
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 1, 1))) = uint8(v431)
	v440 = int32(4)
	goto L122
L143:
	;
	goto L144
L144:
	;
	v434 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4))) = int32(25)
	goto L129
L145:
	;
	goto L148
L146:
	;
	goto L147
L147:
	;
	if v440 == int32(-1) {
		v473 = v314
		goto L102
	} else {
		goto L164
	}
L148:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v346 != 0 {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	goto L147
L151:
	;
	goto L149
L152:
	;
	if v346 == int32(-1) {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	goto L154
L154:
	;
	goto L158
L155:
	;
	v451 = int32(18769992)
	goto L157
L156:
	;
	v451 = v346
	goto L157
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v451
	goto L154
L158:
	;
	goto L160
L160:
	;
	goto L161
L161:
	;
	goto L163
L163:
	;
	goto L151
L164:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v465 = v464 + v440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v465
	v468 = v314 + int32(4)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v468 != v469 {
		v314 = v468
		v317 = v465
		goto L104
	} else {
		goto L165
	}
L165:
	;
	goto L105
L166:
	;
	if v820 == l3 {
		v840 = v820
		goto L8
	} else {
		goto L255
	}
L167:
	;
	if v513 != 0 {
		goto L213
	} else {
		goto L214
	}
L168:
	;
	if l3 == v77 {
		goto L171
	} else {
		goto L172
	}
L169:
	;
	goto L170
L170:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v840 = v614
	goto L8
L171:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v820 = v497
	v823 = v493
	v826 = l3
	goto L166
L172:
	;
	goto L173
L173:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v498 != 0 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v513
	goto L187
L175:
	;
	if v498 == int32(-1) {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	goto L177
L177:
	;
	v508 = int32(-1)
	if v501 != 0 {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	v506 = int32(18769992)
	goto L180
L179:
	;
	v506 = v498
	goto L180
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v506
	goto L177
L181:
	;
	v510 = v501
	goto L183
L182:
	;
	v510 = v508
	goto L183
L183:
	;
	if v510 == int32(18769992) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v513 = v508
	goto L186
L185:
	;
	v513 = v510
	goto L186
L186:
	;
	goto L174
L187:
	;
	v516 = v21 + int32(12)
	v517 = int32(0)
	if v516 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	goto L167
L191:
	;
	goto L194
L192:
	;
	goto L193
L193:
	;
	v610 = int32(1)
	goto L190
L194:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))) = uint8(v517)
	v610 = int32(1)
	goto L190
L213:
	;
	goto L216
L214:
	;
	goto L215
L215:
	;
	if v610 == int32(-1) {
		v875 = int32(2)
		goto L7
	} else {
		goto L232
	}
L216:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v513 != 0 {
		goto L220
	} else {
		goto L221
	}
L217:
	;
	goto L215
L219:
	;
	goto L217
L220:
	;
	if v513 == int32(-1) {
		goto L223
	} else {
		goto L224
	}
L221:
	;
	goto L222
L222:
	;
	goto L226
L223:
	;
	v622 = int32(18769992)
	goto L225
L224:
	;
	v622 = v513
	goto L225
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v622
	goto L222
L226:
	;
	goto L228
L228:
	;
	goto L229
L229:
	;
	goto L231
L231:
	;
	goto L219
L232:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	if base.Ui32(l6-v637) < base.Ui32(v610) {
		v875 = int32(1)
		goto L7
	} else {
		goto L233
	}
L233:
	;
	if v610 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v772 = v770 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v772
	if v772 == l3 {
		v807 = l3
		goto L247
	} else {
		goto L248
	}
L235:
	;
	v643 = v610 & int32(3)
	if v643 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	if base.Ui32(v610) < base.Ui32(int32(4)) {
		goto L234
	} else {
		goto L243
	}
L237:
	;
	v688 = v21 + int32(12)
	v691 = v610
	goto L236
L238:
	;
	goto L239
L239:
	;
	v654 = v643
	v660 = v21 + int32(12)
	goto L240
L240:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v671 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v670 + v671
	v674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 1))) = uint8(v674)
	v677 = v660 + v671
	v679 = v654 - v671
	if v679 != 0 {
		v654 = v679
		v660 = v677
		goto L240
	} else {
		goto L242
	}
L241:
	;
	v688 = v677
	v691 = v610 & int32(-4)
	goto L236
L242:
	;
	goto L241
L243:
	;
	v708 = v688
	v711 = v691
	goto L244
L244:
	;
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 1))))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v720 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v719 + v720
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 1))) = uint8(v718)
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v720)), 0, 1))))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v727 + v720
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 1))) = uint8(v726)
	v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+int32(2))), 0, 1))))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v735 + v720
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 1))) = uint8(v734)
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+int32(3))), 0, 1))))
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v743 + v720
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 1))) = uint8(v742)
	v748 = int32(4)
	v751 = v711 - v748
	if v751 != 0 {
		v708 = v708 + v748
		v711 = v751
		goto L244
	} else {
		goto L246
	}
L245:
	;
	goto L234
L246:
	;
	goto L245
L247:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v820 = v772
	v823 = v817
	v826 = v807
	goto L166
L248:
	;
	v780 = v772
	goto L249
L249:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4)))
	if v793 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v807 = l3
	goto L247
L251:
	;
	v807 = v780
	goto L247
L252:
	;
	goto L253
L253:
	;
	v797 = v780 + int32(4)
	if v797 != l3 {
		v780 = v797
		goto L249
	} else {
		goto L254
	}
L254:
	;
	goto L250
L255:
	;
	if v823 != l6 {
		v71 = v820
		v74 = v823
		v77 = v826
		goto L11
	} else {
		goto L256
	}
L256:
	;
	goto L12
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v339 int32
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
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(16499664))), 0, 1))))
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
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16499664, 1))))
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
	v339 = F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji(m, v315, v338, l4, v26)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v339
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
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v545 == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v549 = F_malloc_usable_size(m, v541)
	mBase = m.M
	v552 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v549))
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
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v562 == int32(0) {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v566 = F_malloc_usable_size(m, v558)
	mBase = m.M
	v569 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v566))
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
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v591 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v595 = F_malloc_usable_size(m, v587)
	mBase = m.M
	v598 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v595))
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
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v608 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v612 = F_malloc_usable_size(m, v604)
	mBase = m.M
	v615 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v612))
	goto L203
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEwT_PKc(m, l0, l1, l2, l3, l4, int32(8951523))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE10__get_yearERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(4))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
		if v10&int32(4) == int32(0) {
			if base.Ui32(v8) < base.Ui32(int32(100)) {
				v21 = v8 + int32(1900)
			} else {
				v21 = v8
			}
			if v8 < int32(69) {
				v24 = v8 + int32(2000)
			} else {
				v24 = v21
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24 - int32(1900)
		} else {
		}
		return
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE11do_get_timeES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v8 = m.G0
	v9 = int32(16)
	v10 = v8 - v9
	m.G0 = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(5991258982297782309)
	v18 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, l1, l2, l3, l4, l5, v10+int32(8), v10+v9)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		m.G0 = v10 + int32(16)
		return v18
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_12_hourERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
		if base.Ui32(int32(11)) < base.Ui32(v8-int32(1)) {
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
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__get_weekdaynameERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
		v16 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, l2, l3, v11, v11+int32(168), l5, l4, int32(0))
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjP2tmcc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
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
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v157 int64
	_ = v157
	var v162 int64
	_ = v162
	var v165 int64
	_ = v165
	var v168 int64
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int64
	_ = v179
	var v184 int64
	_ = v184
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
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
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v323 int32
	_ = v323
	var v328 int64
	_ = v328
	var v333 int64
	_ = v333
	var v338 int64
	_ = v338
	var v341 int64
	_ = v341
	var v344 int64
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v358 int64
	_ = v358
	var v361 int64
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v386 int64
	_ = v386
	var v391 int64
	_ = v391
	var v394 int64
	_ = v394
	var v397 int64
	_ = v397
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v490 int32
	_ = v490
	var v497 int32
	_ = v497
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = l1
	v21 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(-16), l3+int32(28))
	mBase = m.M
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = int32(27462528)
	v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
	if v27 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v10 + int32(-8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v12
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v10+int32(-4), int32(6967))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			v59 = int32(m.ExcTag)
			v60 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			v65 = F__ZNSt3__26localeD1Ev(m, v10+int32(-16))
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
			} else {
				{
					m.ExcTag = uint32(v59)
					m.ExcVals[0] = uint64(v60)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
			v43 = v41 - int32(1)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			if base.Ui32(v43) < base.Ui32((v44-v45)>>(uint(int32(2))%32)) {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v43<<(uint(int32(2))%32))), 0, 4)))
				if v53 != 0 {
					v72 = F__ZNSt3__26localeD1Ev(m, v10+int32(-16))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						switch l6 - int32(37) {
						case 0:
							F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIwEE(m, l0, v10+int32(-12), l2, l4, v53)
							mBase = m.M
							v479 = m.ExcPending
							if v479 != 0 {
								return int32(0)
							} else {
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						default:
							v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v480 | int32(4)
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						case 28, 60:
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
							v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v87 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(-12), l2, v82, v82+int32(168), v53, l4, int32(0))
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									v89 = v87 - v82
									if int32(167) < v89 {
									} else {
										v93 = base.I32_div_s(v89, int32(12))
										v95 = base.I32_rem_s(v93, int32(7))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v95
									}
									v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
									v497 = v490
									m.G0 = v12 - int32(-64)
									return v497
								}
							}
						case 29, 61, 67:
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
							v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								v108 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(-12), l2, v103, v103+int32(288), v53, l4, int32(0))
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									return int32(0)
								} else {
									v110 = v108 - v103
									if int32(287) < v110 {
									} else {
										v113 = int32(12)
										v114 = base.I32_div_s(v110, v113)
										v116 = base.I32_rem_s(v114, v113)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v116
									}
									v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
									v497 = v490
									m.G0 = v12 - int32(-64)
									return v497
								}
							}
						case 31:
							v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499752, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v157
							v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499744, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v162
							v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499736, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v165
							v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499728, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v168
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v173 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v170, l2, l3, l4, l5, v12, v10+int32(-32))
							mBase = m.M
							v174 = m.ExcPending
							if v174 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v173
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 33:
							v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499784, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v179
							v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499776, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v184
							v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499768, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v187
							v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499760, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v190
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v195 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v192, l2, l3, l4, l5, v12, v10+int32(-32))
							mBase = m.M
							v196 = m.ExcPending
							if v196 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v195
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 35:
							v201 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
							mBase = m.M
							v202 = m.ExcPending
							if v202 != 0 {
								return int32(0)
							} else {
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(23) < v201 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
								} else {
									if v203&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v201
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 36:
							v215 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
							mBase = m.M
							v216 = m.ExcPending
							if v216 != 0 {
								return int32(0)
							} else {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if base.Ui32(int32(11)) < base.Ui32(v215-int32(1)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
								} else {
									if v217&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v215
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 40:
							v261 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
							mBase = m.M
							v262 = m.ExcPending
							if v262 != 0 {
								return int32(0)
							} else {
								v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(59) < v261 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v263 | int32(4)
								} else {
									if v263&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v263 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v261
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 45:
							v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499856, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4))) = v355
							v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499848, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v358
							v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499840, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v361
							v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v366 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v363, l2, l3, l4, l5, v12, v10+int32(-44))
							mBase = m.M
							v367 = m.ExcPending
							if v367 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v366
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 46:
							v372 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
							mBase = m.M
							v373 = m.ExcPending
							if v373 != 0 {
								return int32(0)
							} else {
								v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(60) < v372 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v374 | int32(4)
								} else {
									if v374&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v374 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v372
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 47:
							v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499896, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v386
							v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499888, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v391
							v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499880, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v394
							v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499872, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v397
							v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v402 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v399, l2, l3, l4, l5, v12, v10+int32(-32))
							mBase = m.M
							v403 = m.ExcPending
							if v403 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v402
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 51:
							v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4)))
							v428 = m.T0[v427].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v429 = m.ExcPending
							if v429 != 0 {
								return int32(0)
							} else {
								v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
								v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 11, 1))))
								v434 = base.B2i32(v432 < int32(0))
								if v432 < int32(0) {
									v435 = v431
								} else {
									v435 = v428
								}
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 4, 4)))
								if v432 < int32(0) {
									v437 = v436
								} else {
									v437 = v432
								}
								v441 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v430, l2, l3, l4, l5, v435, v435+v437<<(uint(int32(2))%32))
								mBase = m.M
								v442 = m.ExcPending
								if v442 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v441
									v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
									v497 = v490
									m.G0 = v12 - int32(-64)
									return v497
								}
							}
						case 52:
							v468 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(4))
							mBase = m.M
							v469 = m.ExcPending
							if v469 != 0 {
								return int32(0)
							} else {
								v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
								if v470&int32(4) != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v468 - int32(1900)
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 62:
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
							v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
								v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 11, 1))))
								v128 = base.B2i32(v126 < int32(0))
								if v126 < int32(0) {
									v129 = v125
								} else {
									v129 = v122
								}
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
								if v126 < int32(0) {
									v131 = v130
								} else {
									v131 = v126
								}
								v135 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v124, l2, l3, l4, l5, v129, v129+v131<<(uint(int32(2))%32))
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v135
									v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
									v497 = v490
									m.G0 = v12 - int32(-64)
									return v497
								}
							}
						case 63, 64:
							v141 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if base.Ui32(int32(30)) < base.Ui32(v141-int32(1)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v143 | int32(4)
								} else {
									if v143&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v143 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v141
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 69:
							v231 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(3))
							mBase = m.M
							v232 = m.ExcPending
							if v232 != 0 {
								return int32(0)
							} else {
								v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(365) < v231 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
								} else {
									if v233&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v231
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 72:
							v245 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
							mBase = m.M
							v246 = m.ExcPending
							if v246 != 0 {
								return int32(0)
							} else {
								v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v249 = v245 - int32(1)
								if base.Ui32(int32(11)) < base.Ui32(v249) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v247 | int32(4)
								} else {
									if v247&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v247 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v249
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 73, 79:
							F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIwEE(m, l0, v10+int32(-12), l2, l4, v53)
							mBase = m.M
							v275 = m.ExcPending
							if v275 != 0 {
								return int32(0)
							} else {
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 75:
							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
							v280 = m.T0[v279].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v281 = m.ExcPending
							if v281 != 0 {
								return int32(0)
							} else {
								v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 4)))
								v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 11, 1))))
								if v283 < int32(0) {
									v286 = v282
								} else {
									v286 = v283
								}
								v287 = int32(0)
								v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 16, 4)))
								v289 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 23, 1))))
								if v289 < v287 {
									v292 = v288
								} else {
									v292 = v289
								}
								if v286 == v287-v292 {
									v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v295 | int32(4)
									v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
									v497 = v490
									m.G0 = v12 - int32(-64)
									return v497
								} else {
									v304 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(-12), l2, v280, v280+int32(24), v53, l4, int32(0))
									mBase = m.M
									v305 = m.ExcPending
									if v305 != 0 {
										return int32(0)
									} else {
										v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
										if v280 != v304 {
											if v304-v280 != int32(12) {
											} else {
												if int32(11) < v306 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v306 + int32(12)
												}
											}
										} else {
											if v306 != int32(12) {
												if v304-v280 != int32(12) {
												} else {
													if int32(11) < v306 {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v306 + int32(12)
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
											}
										}
										v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
										v497 = v490
										m.G0 = v12 - int32(-64)
										return v497
									}
								}
							}
						case 77:
							v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499832, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-24))), 0, 4))) = v323
							v328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499824, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-32))), 0, 8))) = v328
							v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499816, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v333
							v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499808, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v338
							v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499800, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v341
							v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499792, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v344
							v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v349 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v346, l2, l3, l4, l5, v12, v10+int32(-20))
							mBase = m.M
							v350 = m.ExcPending
							if v350 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v349
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 82:
							v408 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(1))
							mBase = m.M
							v409 = m.ExcPending
							if v409 != 0 {
								return int32(0)
							} else {
								v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(6) < v408 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v410 | int32(4)
								} else {
									if v410&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v410 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v408
									}
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 83:
							v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4)))
							v422 = m.T0[v421].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v419, l2, l3, l4, l5)
							mBase = m.M
							v423 = m.ExcPending
							if v423 != 0 {
								return int32(0)
							} else {
								v497 = v422
								m.G0 = v12 - int32(-64)
								return v497
							}
						case 84:
							v447 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(4))
							mBase = m.M
							v448 = m.ExcPending
							if v448 != 0 {
								return int32(0)
							} else {
								v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
								if v449&int32(4) != 0 {
								} else {
									if base.Ui32(v447) < base.Ui32(int32(100)) {
										v458 = v447 + int32(1900)
									} else {
										v458 = v447
									}
									if v447 < int32(69) {
										v461 = v447 + int32(2000)
									} else {
										v461 = v458
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v461 - int32(1900)
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						v59 = int32(m.ExcTag)
						v60 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v65 = F__ZNSt3__26localeD1Ev(m, v10+int32(-16))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
						} else {
							{
								m.ExcTag = uint32(v59)
								m.ExcVals[0] = uint64(v60)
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
				v56 = m.ExcPending
				if v56 != 0 {
					v59 = int32(m.ExcTag)
					v60 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v65 = F__ZNSt3__26localeD1Ev(m, v10+int32(-16))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
					} else {
						{
							m.ExcTag = uint32(v59)
							m.ExcVals[0] = uint64(v60)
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
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
		v43 = v41 - int32(1)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
		if base.Ui32(v43) < base.Ui32((v44-v45)>>(uint(int32(2))%32)) {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v43<<(uint(int32(2))%32))), 0, 4)))
			if v53 != 0 {
				v72 = F__ZNSt3__26localeD1Ev(m, v10+int32(-16))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					switch l6 - int32(37) {
					case 0:
						F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIwEE(m, l0, v10+int32(-12), l2, l4, v53)
						mBase = m.M
						v479 = m.ExcPending
						if v479 != 0 {
							return int32(0)
						} else {
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					default:
						v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v480 | int32(4)
						v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
						v497 = v490
						m.G0 = v12 - int32(-64)
						return v497
					case 28, 60:
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
						v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v87 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(-12), l2, v82, v82+int32(168), v53, l4, int32(0))
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								v89 = v87 - v82
								if int32(167) < v89 {
								} else {
									v93 = base.I32_div_s(v89, int32(12))
									v95 = base.I32_rem_s(v93, int32(7))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v95
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						}
					case 29, 61, 67:
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
						v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							v108 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(-12), l2, v103, v103+int32(288), v53, l4, int32(0))
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return int32(0)
							} else {
								v110 = v108 - v103
								if int32(287) < v110 {
								} else {
									v113 = int32(12)
									v114 = base.I32_div_s(v110, v113)
									v116 = base.I32_rem_s(v114, v113)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v116
								}
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						}
					case 31:
						v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499752, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v157
						v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499744, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v162
						v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499736, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v165
						v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499728, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v168
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
						v173 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v170, l2, l3, l4, l5, v12, v10+int32(-32))
						mBase = m.M
						v174 = m.ExcPending
						if v174 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v173
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 33:
						v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499784, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v179
						v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499776, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v184
						v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499768, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v187
						v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499760, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v190
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
						v195 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v192, l2, l3, l4, l5, v12, v10+int32(-32))
						mBase = m.M
						v196 = m.ExcPending
						if v196 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v195
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 35:
						v201 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
						mBase = m.M
						v202 = m.ExcPending
						if v202 != 0 {
							return int32(0)
						} else {
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(23) < v201 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
							} else {
								if v203&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v201
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 36:
						v215 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
						mBase = m.M
						v216 = m.ExcPending
						if v216 != 0 {
							return int32(0)
						} else {
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if base.Ui32(int32(11)) < base.Ui32(v215-int32(1)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
							} else {
								if v217&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v215
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 40:
						v261 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
						mBase = m.M
						v262 = m.ExcPending
						if v262 != 0 {
							return int32(0)
						} else {
							v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(59) < v261 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v263 | int32(4)
							} else {
								if v263&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v263 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v261
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 45:
						v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499856, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4))) = v355
						v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499848, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v358
						v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499840, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v361
						v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
						v366 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v363, l2, l3, l4, l5, v12, v10+int32(-44))
						mBase = m.M
						v367 = m.ExcPending
						if v367 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v366
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 46:
						v372 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
						mBase = m.M
						v373 = m.ExcPending
						if v373 != 0 {
							return int32(0)
						} else {
							v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(60) < v372 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v374 | int32(4)
							} else {
								if v374&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v374 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v372
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 47:
						v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499896, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v386
						v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499888, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v391
						v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499880, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v394
						v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499872, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v397
						v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
						v402 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v399, l2, l3, l4, l5, v12, v10+int32(-32))
						mBase = m.M
						v403 = m.ExcPending
						if v403 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v402
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 51:
						v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4)))
						v428 = m.T0[v427].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v429 = m.ExcPending
						if v429 != 0 {
							return int32(0)
						} else {
							v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
							v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 11, 1))))
							v434 = base.B2i32(v432 < int32(0))
							if v432 < int32(0) {
								v435 = v431
							} else {
								v435 = v428
							}
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 4, 4)))
							if v432 < int32(0) {
								v437 = v436
							} else {
								v437 = v432
							}
							v441 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v430, l2, l3, l4, l5, v435, v435+v437<<(uint(int32(2))%32))
							mBase = m.M
							v442 = m.ExcPending
							if v442 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v441
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						}
					case 52:
						v468 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(4))
						mBase = m.M
						v469 = m.ExcPending
						if v469 != 0 {
							return int32(0)
						} else {
							v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
							if v470&int32(4) != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v468 - int32(1900)
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 62:
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
						v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return int32(0)
						} else {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
							v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 11, 1))))
							v128 = base.B2i32(v126 < int32(0))
							if v126 < int32(0) {
								v129 = v125
							} else {
								v129 = v122
							}
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
							if v126 < int32(0) {
								v131 = v130
							} else {
								v131 = v126
							}
							v135 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v124, l2, l3, l4, l5, v129, v129+v131<<(uint(int32(2))%32))
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v135
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							}
						}
					case 63, 64:
						v141 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							return int32(0)
						} else {
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if base.Ui32(int32(30)) < base.Ui32(v141-int32(1)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v143 | int32(4)
							} else {
								if v143&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v143 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v141
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 69:
						v231 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(3))
						mBase = m.M
						v232 = m.ExcPending
						if v232 != 0 {
							return int32(0)
						} else {
							v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(365) < v231 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
							} else {
								if v233&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v231
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 72:
						v245 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(2))
						mBase = m.M
						v246 = m.ExcPending
						if v246 != 0 {
							return int32(0)
						} else {
							v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v249 = v245 - int32(1)
							if base.Ui32(int32(11)) < base.Ui32(v249) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v247 | int32(4)
							} else {
								if v247&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v247 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v249
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 73, 79:
						F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIwEE(m, l0, v10+int32(-12), l2, l4, v53)
						mBase = m.M
						v275 = m.ExcPending
						if v275 != 0 {
							return int32(0)
						} else {
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 75:
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
						v280 = m.T0[v279].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v281 = m.ExcPending
						if v281 != 0 {
							return int32(0)
						} else {
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 4)))
							v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 11, 1))))
							if v283 < int32(0) {
								v286 = v282
							} else {
								v286 = v283
							}
							v287 = int32(0)
							v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 16, 4)))
							v289 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 23, 1))))
							if v289 < v287 {
								v292 = v288
							} else {
								v292 = v289
							}
							if v286 == v287-v292 {
								v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v295 | int32(4)
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
								v497 = v490
								m.G0 = v12 - int32(-64)
								return v497
							} else {
								v304 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(-12), l2, v280, v280+int32(24), v53, l4, int32(0))
								mBase = m.M
								v305 = m.ExcPending
								if v305 != 0 {
									return int32(0)
								} else {
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
									if v280 != v304 {
										if v304-v280 != int32(12) {
										} else {
											if int32(11) < v306 {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v306 + int32(12)
											}
										}
									} else {
										if v306 != int32(12) {
											if v304-v280 != int32(12) {
											} else {
												if int32(11) < v306 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v306 + int32(12)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
										}
									}
									v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
									v497 = v490
									m.G0 = v12 - int32(-64)
									return v497
								}
							}
						}
					case 77:
						v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499832, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-24))), 0, 4))) = v323
						v328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499824, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-32))), 0, 8))) = v328
						v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499816, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-40))), 0, 8))) = v333
						v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499808, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 8))) = v338
						v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499800, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v341
						v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499792, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v344
						v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
						v349 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, v346, l2, l3, l4, l5, v12, v10+int32(-20))
						mBase = m.M
						v350 = m.ExcPending
						if v350 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v349
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 82:
						v408 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(1))
						mBase = m.M
						v409 = m.ExcPending
						if v409 != 0 {
							return int32(0)
						} else {
							v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(6) < v408 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v410 | int32(4)
							} else {
								if v410&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v410 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v408
								}
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 83:
						v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
						v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4)))
						v422 = m.T0[v421].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v419, l2, l3, l4, l5)
						mBase = m.M
						v423 = m.ExcPending
						if v423 != 0 {
							return int32(0)
						} else {
							v497 = v422
							m.G0 = v12 - int32(-64)
							return v497
						}
					case 84:
						v447 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v10+int32(-12), l2, l4, v53, int32(4))
						mBase = m.M
						v448 = m.ExcPending
						if v448 != 0 {
							return int32(0)
						} else {
							v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
							if v449&int32(4) != 0 {
							} else {
								if base.Ui32(v447) < base.Ui32(int32(100)) {
									v458 = v447 + int32(1900)
								} else {
									v458 = v447
								}
								if v447 < int32(69) {
									v461 = v447 + int32(2000)
								} else {
									v461 = v458
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v461 - int32(1900)
							}
							v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
							v497 = v490
							m.G0 = v12 - int32(-64)
							return v497
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					v59 = int32(m.ExcTag)
					v60 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v65 = F__ZNSt3__26localeD1Ev(m, v10+int32(-16))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
					} else {
						{
							m.ExcTag = uint32(v59)
							m.ExcVals[0] = uint64(v60)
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
			v56 = m.ExcPending
			if v56 != 0 {
				v59 = int32(m.ExcTag)
				v60 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v65 = F__ZNSt3__26localeD1Ev(m, v10+int32(-16))
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
				} else {
					{
						m.ExcTag = uint32(v59)
						m.ExcVals[0] = uint64(v60)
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
